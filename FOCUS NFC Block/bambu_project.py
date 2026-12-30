"""Build the personal remix with the source Bambu profile and its NFC pause."""

from collections import Counter
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
from xml.etree import ElementTree as ET
from zipfile import ZIP_DEFLATED, ZipFile

from mesh_checks import MODEL_MEMBER, REMIX, triangles


CORE = "http://schemas.microsoft.com/3dmanufacturing/core/2015/02"
PROD = "http://schemas.microsoft.com/3dmanufacturing/production/2015/06"
PAUSES = "Metadata/custom_gcode_per_layer.xml"
MAIN_MODEL = "3D/3dmodel.model"
SETTINGS = "Metadata/model_settings.config"
ROOT_RELS = "_rels/.rels"
REL_NS = "http://schemas.openxmlformats.org/package/2006/relationships"
ATTRIBUTION = "Personal lettering remix of Hush - NFC Focus Block by baberim. See the source model license."


def replace_mesh(model_data):
    root = ET.fromstring(model_data)
    mesh = root.find(".//{*}mesh")
    assert mesh is not None
    mesh.clear()
    vertices = ET.SubElement(mesh, f"{{{CORE}}}vertices")
    facets = ET.SubElement(mesh, f"{{{CORE}}}triangles")
    index = {}
    # Invert the 3MF build transform, leaving the original build item intact.
    for face in triangles(REMIX, lambda x, y, z: (y, x, 5 - z)):
        ids = []
        for point in face:
            if point not in index:
                index[point] = len(index)
                ET.SubElement(vertices, f"{{{CORE}}}vertex", dict(zip("xyz", map(str, point))))
            ids.append(index[point])
        ET.SubElement(facets, f"{{{CORE}}}triangle", dict(zip(("v1", "v2", "v3"), map(str, ids))))
    return root, len(facets)


def update_project(source_3mf, output_3mf):
    # Replace the saved project only after the new ZIP has closed successfully.
    with TemporaryDirectory(dir=output_3mf.parent) as staging_dir:
        staged = Path(staging_dir) / output_3mf.name
        write_project_archive(source_3mf, staged)
        staged.replace(output_3mf)


def write_project_archive(source_3mf, output_3mf):
    ET.register_namespace("", CORE)
    ET.register_namespace("p", PROD)
    with ZipFile(source_3mf) as source, ZipFile(output_3mf, "w", ZIP_DEFLATED) as out:
        mesh_model, face_count = replace_mesh(source.read(MODEL_MEMBER))
        main = ET.fromstring(source.read(MAIN_MODEL))
        for item in main.findall("{*}metadata"):
            name = item.attrib["name"]
            if name in ("Title", "ProfileTitle"):
                item.text = "FOCUS – Non-Magnetic NFC Block"
            elif name in ("Description", "ProfileDescription"):
                item.text = ATTRIBUTION
            elif name in ("DesignerCover", "ProfileCover"):
                item.text = None

        config = ET.fromstring(source.read(SETTINGS))
        for item in config.iter("metadata"):
            key = item.get("key")
            if key == "name":
                item.set("value", "FOCUS.stl")
            elif key == "plater_name":
                item.set("value", "FOCUS – No Magnet")
            elif "face_count" in item.attrib:
                item.set("face_count", str(face_count))
            elif key and key.endswith("_file"):
                item.set("value", "")
        config.find(".//mesh_stat").set("face_count", str(face_count))

        pauses = ET.fromstring(source.read(PAUSES))
        for plate in list(pauses):
            if plate.find("plate_info").get("id") != "1":
                pauses.remove(plate)
        expected = Counter({(8.0, "M400 U1"): 1})
        assert Counter((float(item.get("top_z")), item.get("gcode")) for item in pauses.iter("layer")) == expected

        rels = ET.fromstring(source.read(ROOT_RELS))
        for relationship in list(rels):
            if relationship.get("Target") != f"/{MAIN_MODEL}":
                rels.remove(relationship)
        for filename, xml in {
            MAIN_MODEL: main, MODEL_MEMBER: mesh_model, SETTINGS: config, PAUSES: pauses,
        }.items():
            out.writestr(filename, ET.tostring(xml, encoding="utf-8", xml_declaration=True))
        ET.register_namespace("", REL_NS)
        out.writestr(ROOT_RELS, ET.tostring(rels, encoding="utf-8", xml_declaration=True))
        for filename in (
            "[Content_Types].xml", "3D/_rels/3dmodel.model.rels", "Metadata/project_settings.config",
        ):
            out.writestr(filename, source.read(filename))


if __name__ == "__main__":
    update_project(Path(sys.argv[1]), REMIX.with_suffix(".3mf"))
