"""Package aligned meshes for generic slicers or the supplied Bambu profile."""

from argparse import ArgumentParser
import json
from pathlib import Path
from struct import Struct
from tempfile import TemporaryDirectory
from xml.etree import ElementTree as ET
from zipfile import ZIP_DEFLATED, ZipFile


HERE = Path(__file__).resolve().parent
CORE_TYPE = "application/vnd.ms-package.3dmanufacturing-3dmodel+xml"
CORE_NS = "http://schemas.microsoft.com/3dmanufacturing/core/2015/02"
BAMBU_NS = "http://schemas.bambulab.com/package/2021"
PROD_NS = "http://schemas.microsoft.com/3dmanufacturing/production/2015/06"
REL_NS = "http://schemas.openxmlformats.org/package/2006/relationships"
TYPE_NS = "http://schemas.openxmlformats.org/package/2006/content-types"
MODEL_REL = "http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"
MAIN_MODEL = "3D/3dmodel.model"
BAMBU_MESHES = "3D/Objects/object_1.model"
MODEL_SETTINGS = "Metadata/model_settings.config"
PROJECT_SETTINGS = "Metadata/project_settings.config"
PAUSES = "Metadata/custom_gcode_per_layer.xml"
BAMBU_TEMPLATE_MEMBERS = (
    "[Content_Types].xml", MAIN_MODEL, "3D/_rels/3dmodel.model.rels", BAMBU_MESHES,
    PAUSES, PROJECT_SETTINGS, MODEL_SETTINGS, "Metadata/cut_information.xml",
    "Metadata/slice_info.config", "Metadata/filament_sequence.json", "_rels/.rels",
)
IDENTITY = (1, 0, 0, 0, 1, 0, 0, 0, 1)
FACE = Struct("<12fH")
COUNT = Struct("<I")
PARTS = (
    (2, "Light body", "#F2F0E6", HERE / "wifi_block_body.stl"),
    (3, "Dark WiFi and QR", "#141C24", HERE / "wifi_block_ink.stl"),
)


def mesh(resource, file, origin=None):
    data = file.read_bytes()
    count, = COUNT.unpack_from(data, 80)
    if count < 4 or len(data) != 84 + FACE.size * count:
        raise ValueError(f"Expected a nonempty binary STL: {file.name}")
    tag = f"{{{CORE_NS}}}" if origin is not None else ""
    model = ET.SubElement(resource, tag + "mesh")
    vertices = ET.SubElement(model, tag + "vertices")
    triangles = ET.SubElement(model, tag + "triangles")
    indices = {}
    for face in FACE.iter_unpack(data[84:]):
        ids = []
        for i in (3, 6, 9):
            point = face[i:i + 3]
            if point not in indices:
                indices[point] = len(indices)
                local = point if origin is None else (value - shift for value, shift in zip(point, origin))
                ET.SubElement(vertices, tag + "vertex", dict(zip("xyz", map(str, local))))
            ids.append(indices[point])
        ET.SubElement(triangles, tag + "triangle", dict(zip(("v1", "v2", "v3"), map(str, ids))))
    return count


def metadata(parent, key, value):
    ET.SubElement(parent, "metadata", key=key, value=str(value))


def xml_bytes(element):
    return ET.tostring(element, encoding="utf-8", xml_declaration=True)


def write_archive(path, members):
    with TemporaryDirectory(dir=path.parent) as folder:
        staged = Path(folder) / path.name
        with ZipFile(staged, "w", ZIP_DEFLATED) as out:
            for name, data in members.items():
                out.writestr(name, data)
        staged.replace(path)


def package(path):
    main = ET.Element("model", xmlns=CORE_NS, unit="millimeter", attrib={"xmlns:bamboo_slicer": BAMBU_NS})
    ET.SubElement(main, "metadata", name="Title").text = "WiFi Block"
    # Bambu Studio also reads this QName, whose local name does not start with a digit.
    ET.SubElement(main, "metadata", name="bamboo_slicer:Version3mf").text = "1"
    resources = ET.SubElement(main, "resources")
    materials = ET.SubElement(resources, "basematerials", id="1")
    settings = ET.Element("config")
    settings_object = ET.SubElement(settings, "object", id="4")
    metadata(settings_object, "name", "WiFi Block")
    for slot, (obj, name, color, stl) in enumerate(PARTS, start=1):
        ET.SubElement(materials, "base", name=name, displaycolor=color)
        resource = ET.SubElement(resources, "object", id=str(obj), type="model", name=name,
                                 pid="1", pindex=str(slot - 1))
        mesh(resource, stl)
        setting = ET.SubElement(settings_object, "part", id=str(obj), subtype="normal_part")
        metadata(setting, "name", name)
        metadata(setting, "extruder", slot)
    assembled = ET.SubElement(resources, "object", id="4", type="model", name="WiFi Block")
    components = ET.SubElement(assembled, "components")
    for obj, _, _, _ in PARTS:
        ET.SubElement(components, "component", objectid=str(obj))
    ET.SubElement(ET.SubElement(main, "build"), "item", objectid="4",
                  transform="1 0 0 0 1 0 0 0 1 100 100 0")

    rels = ET.Element("Relationships", xmlns=REL_NS)
    ET.SubElement(rels, "Relationship", Id="rel-1", Target="/3D/3dmodel.model", Type=MODEL_REL)
    types = ET.Element("Types", xmlns=TYPE_NS)
    for extension, kind in (
        ("rels", "application/vnd.openxmlformats-package.relationships+xml"),
        ("model", CORE_TYPE), ("config", "application/xml"),
    ):
        ET.SubElement(types, "Default", Extension=extension, ContentType=kind)

    write_archive(path, {
        "[Content_Types].xml": xml_bytes(types), "_rels/.rels": xml_bytes(rels),
        MAIN_MODEL: xml_bytes(main), MODEL_SETTINGS: xml_bytes(settings),
    })


def verify_template_pause(members):
    profile = json.loads(members[PROJECT_SETTINGS])
    pause = ET.fromstring(members[PAUSES])
    plates = pause.findall("./plate/plate_info")
    layers = pause.findall("./plate/layer")
    if (profile.get("printer_settings_id") != "Bambu Lab P2S 0.4 nozzle"
            or any(float(profile.get(key, 0)) != 0.2 for key in ("layer_height", "initial_layer_print_height"))
            or [plate.get("id") for plate in plates] != ["1"]
            or [(float(layer.get("top_z", 0)), layer.get("type"), layer.get("gcode"))
                for layer in layers] != [(3.2, "1", "M400 U1")]):
        raise ValueError("Use the supplied WiFi Block P2S project with its Z 3.20 mm pause.")


def package_bambu(template, path):
    # Start from the unsliced sample so the active plate, two slots, and pause stay intact.
    with ZipFile(template) as source:
        members = {name: source.read(name) for name in BAMBU_TEMPLATE_MEMBERS}
    verify_template_pause(members)
    main = ET.fromstring(members[MAIN_MODEL])
    meshes = ET.fromstring(members[BAMBU_MESHES])
    settings = ET.fromstring(members[MODEL_SETTINGS])
    components = main.findall(".//{*}component")
    if [component.get("objectid") for component in components] != ["1", "2"]:
        raise ValueError("Expected the supplied template's light body and dark detail parts.")

    total = 0
    for component, (_, _, _, stl) in zip(components, PARTS):
        uid = component.get("objectid")
        transform = tuple(map(float, component.get("transform", "").split()))
        if len(transform) != 12 or transform[:9] != IDENTITY:
            raise ValueError("Expected translation-only parts in the Bambu template.")
        obj = meshes.find(f".//{{*}}object[@id='{uid}']")
        obj.remove(obj.find(f"{{{CORE_NS}}}mesh"))
        # Undo the template's part translation to keep the new STL vertices aligned on the bed.
        count = mesh(obj, stl, origin=transform[9:])
        settings.find(f"./object/part[@id='{uid}']/mesh_stat").set("face_count", str(count))
        total += count
    settings.find("./object/metadata[@face_count]").set("face_count", str(total))

    ET.register_namespace("", CORE_NS)
    ET.register_namespace("p", PROD_NS)
    meshes.set("xmlns:BambuStudio", BAMBU_NS)
    members[BAMBU_MESHES] = xml_bytes(meshes)
    members[MODEL_SETTINGS] = xml_bytes(settings)
    write_archive(path, members)


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("--bambu-template", type=Path, help="also build a Bambu project from the supplied sample")
    args = parser.parse_args()
    generic = HERE / "wifi_block.3mf"
    native = HERE / "wifi_block_bambu.3mf"
    if args.bambu_template is not None and args.bambu_template.resolve() in (native.resolve(), generic.resolve()):
        parser.error("The Bambu template must be separate from the output files.")
    package(generic)
    if args.bambu_template is not None:
        package_bambu(args.bambu_template, native)


if __name__ == "__main__":
    main()
