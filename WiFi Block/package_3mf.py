"""Package the two indexed meshes as one aligned, two-part 3MF object."""

from pathlib import Path
from struct import Struct
from tempfile import TemporaryDirectory
from xml.etree import ElementTree as ET
from zipfile import ZIP_DEFLATED, ZipFile


HERE = Path(__file__).resolve().parent
CORE_TYPE = "application/vnd.ms-package.3dmanufacturing-3dmodel+xml"
CORE_NS = "http://schemas.microsoft.com/3dmanufacturing/core/2015/02"
BAMBU_NS = "http://schemas.bambulab.com/package/2021"
REL_NS = "http://schemas.openxmlformats.org/package/2006/relationships"
TYPE_NS = "http://schemas.openxmlformats.org/package/2006/content-types"
MODEL_REL = "http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"
FACE = Struct("<12fH")
COUNT = Struct("<I")
PARTS = (
    (2, "Light body", "#F2F0E6", HERE / "wifi_block_body.stl"),
    (3, "Dark WiFi and QR", "#141C24", HERE / "wifi_block_ink.stl"),
)


def mesh(resource, file):
    data = file.read_bytes()
    count, = COUNT.unpack_from(data, 80)
    if count < 4 or len(data) != 84 + FACE.size * count:
        raise ValueError(f"Expected a nonempty binary STL: {file.name}")
    model = ET.SubElement(resource, "mesh")
    vertices = ET.SubElement(model, "vertices")
    triangles = ET.SubElement(model, "triangles")
    indices = {}
    for face in FACE.iter_unpack(data[84:]):
        ids = []
        for i in (3, 6, 9):
            point = face[i:i + 3]
            if point not in indices:
                indices[point] = len(indices)
                ET.SubElement(vertices, "vertex", dict(zip("xyz", map(str, point))))
            ids.append(indices[point])
        ET.SubElement(triangles, "triangle", dict(zip(("v1", "v2", "v3"), map(str, ids))))


def metadata(parent, key, value):
    ET.SubElement(parent, "metadata", key=key, value=str(value))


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

    with TemporaryDirectory(dir=path.parent) as folder:
        staged = Path(folder) / path.name
        with ZipFile(staged, "w", ZIP_DEFLATED) as out:
            for name, data in (("[Content_Types].xml", types), ("_rels/.rels", rels),
                               ("3D/3dmodel.model", main), ("Metadata/model_settings.config", settings)):
                out.writestr(name, ET.tostring(data, encoding="utf-8", xml_declaration=True))
        staged.replace(path)


if __name__ == "__main__":
    package(HERE / "wifi_block.3mf")
