"""Check the default WiFi Block design and its assembled colors."""

from collections import Counter
from math import hypot, isfinite, pi
from zipfile import ZipFile
from xml.etree import ElementTree as ET
import re

from package_3mf import COUNT, FACE, HERE, PARTS


def inspect_mesh(path):
    data = path.read_bytes()
    count, = COUNT.unpack_from(data, 80)
    assert len(data) == 84 + FACE.size * count
    faces = [tuple(face[i:i + 3] for i in (3, 6, 9)) for face in FACE.iter_unpack(data[84:])]
    assert all(isfinite(value) for face in faces for point in face for value in point)
    assert all(len(set(face)) == 3 for face in faces)
    edges = Counter((a, b) for face in faces for a, b in zip(face, face[1:] + face[:1]))
    assert all(count == 1 and edges[b, a] == 1 for (a, b), count in edges.items()), path.name
    bounds = [(min(axis), max(axis)) for axis in zip(*(p for face in faces for p in face))]
    volume = sum(
        a[0] * (b[1] * c[2] - b[2] * c[1])
        + a[1] * (b[2] * c[0] - b[0] * c[2])
        + a[2] * (b[0] * c[1] - b[1] * c[0])
        for a, b, c in faces
    ) / 6
    assert volume > 0
    print(f"{path.name}: {count} facets, finite closed mesh, {volume:.3f} mm³")
    return faces, bounds, volume


def contains_xy(point, triangle):
    x, y = point
    sides = [
        (b[0] - a[0]) * (y - a[1]) - (b[1] - a[1]) * (x - a[0])
        for a, b in zip(triangle, triangle[1:] + triangle[:1])
    ]
    return min(sides) >= -1e-7 or max(sides) <= 1e-7


def check_qr(ink):
    rows = re.findall(r'"([01]+)"', (HERE / "wifi_pattern.scad").read_text(encoding="utf-8"))
    # Default parameters from wifi_block.scad. Verify centers of every output module.
    n = len(rows)
    pitch = 1.1
    qr_y = -(7 + 1.3 + 4.2 + 2) / 2
    # The finished face is at print Z 0 and flips over for top-view coordinates.
    candidates = [tuple((x, -y, 6 - z) for x, y, z in f) for f in ink if all(abs(p[2]) < 0.001 for p in f)]
    for row, line in enumerate(rows):
        for col, dark in enumerate(line):
            x = (col - (n - 1) / 2) * pitch
            y = qr_y + ((n - 1) / 2 - row) * pitch
            occupied = any(contains_xy((x, y), f) for f in candidates)
            assert occupied == (dark == "1"), f"Wrong module at row {row}, column {col}"
    zone_min = qr_y - (n / 2 + 4) * pitch
    zone_max = qr_y + (n / 2 + 4) * pitch
    symbol = [p for f in candidates for p in f if zone_min <= p[1] <= zone_max]
    assert symbol and max(abs(p[0]) for p in symbol) < n * pitch / 2
    assert max(abs(p[1] - qr_y) for p in symbol) < n * pitch / 2
    assert all(p[1] > zone_min for f in candidates for p in f)
    print(f"{n * n} module centers match the QR matrix; four-module clear margin verified.")


def check_project():
    with ZipFile(HERE / "wifi_block.3mf") as project:
        assert project.testzip() is None
        root = ET.fromstring(project.read("3D/3dmodel.model"))
        settings = ET.fromstring(project.read("Metadata/model_settings.config"))
    assert [i.get("objectid") for i in root.findall(".//{*}item")] == ["4"]
    assert [c.get("objectid") for c in root.findall(".//{*}component")] == ["2", "3"]
    assert [i.get("value") for i in settings.findall(".//metadata[@key='extruder']")] == ["1", "2"]
    print("3MF: one assembled object with two color parts.")


if __name__ == "__main__":
    (body_faces, body, body_vol), (ink_faces, ink, ink_vol) = (inspect_mesh(part[-1]) for part in PARTS)
    for (low, high), target in zip(body, (47.7, 62.2, 6)):
        assert abs(high - low - target) < 0.001
    assert abs(ink[2][0]) < 0.001 and abs(ink[2][1] - 0.8) < 0.001
    assert abs(body[2][0] - ink[2][0]) < 0.001
    for center_y, radius, heights in ((18.1, 10, (4, 6)), (-15.1, 13, (2, 3))):
        for z in heights:
            ring = {(x, y) for face in body_faces for x, y, pz in face
                    if abs(pz - z) < 0.001 and hypot(x, y - center_y) < radius + 0.2}
            assert len(ring) == 96 and all(abs(hypot(x, y - center_y) - radius) < 0.001 for x, y in ring)
    ideal_volume = (47.7 * 62.2 - (4 - pi) * 6 ** 2) * 6 - pi * (10 ** 2 * 2 + 13 ** 2)
    assert abs(body_vol + ink_vol - ideal_volume) < 1.5
    print("Envelope: 47.70 × 62.20 × 6.00 mm; both colors flush at print Z 0.00 mm.")
    print("Rear magnet recess: 20.00 mm diameter and 2.00 mm deep, open toward print +Z.")
    print("NFC cavity: 26.00 mm diameter by 1.00 mm, print Z 2.00–3.00 mm, 10.20 mm from magnet recess in XY.")
    check_qr(ink_faces)
    check_project()
