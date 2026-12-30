"""Extract the authored mesh and check the printable personal remix."""

from collections import Counter, defaultdict
from math import dist, isfinite
from pathlib import Path
from struct import Struct
import sys
from xml.etree import ElementTree as ET
from zipfile import ZipFile


HERE = Path(__file__).resolve().parent
SOURCE = HERE / "hush_no_mag_source.stl"
REMIX = HERE / "focus_block.stl"
MODEL_MEMBER = "3D/Objects/object_11.model"
STL_FACE = Struct("<12fH")
STL_COUNT = Struct("<I")
TOLERANCE = 0.002


def extract(archive):
    with ZipFile(archive) as source:
        mesh = ET.fromstring(source.read(MODEL_MEMBER))
    vertices = [
        tuple(float(item.attrib[axis]) for axis in "xyz")
        for item in mesh.findall(".//{*}vertex")
    ]
    faces = [
        tuple(int(item.attrib[name]) for name in ("v1", "v2", "v3"))
        for item in mesh.findall(".//{*}triangle")
    ]
    assert len(faces) == 5428, "Expected the supplied non-magnetic Hush mesh"
    with SOURCE.open("wb") as out:
        out.write(bytes(80))
        out.write(STL_COUNT.pack(len(faces)))
        for face in faces:
            out.write(STL_FACE.pack(0, 0, 0, *(x for i in face for x in vertices[i]), 0))


def triangles(path, transform=lambda x, y, z: (x, y, z)):
    stl = path.read_bytes()
    face_count, = STL_COUNT.unpack_from(stl, 80)
    assert len(stl) == 84 + face_count * STL_FACE.size, f"Not a binary STL: {path}"
    for face in STL_FACE.iter_unpack(stl[84:]):
        yield tuple(transform(*face[i:i + 3]) for i in (3, 6, 9))


def bounds(points):
    return [(min(column), max(column)) for column in zip(*points)]


def components(faces):
    by_edge = defaultdict(list)
    edge_direction = Counter()
    for i, face in enumerate(faces):
        assert len(set(face)) == 3, "Degenerate facet"
        for a, b in zip(face, face[1:] + face[:1]):
            edge = tuple(sorted((a, b)))
            by_edge[edge].append(i)
            edge_direction[edge] += 1 if (a, b) == edge else -1
    neighbors = defaultdict(list)
    for adjacent in by_edge.values():
        for a in adjacent:
            neighbors[a].extend(b for b in adjacent if a != b)
    remaining = set(range(len(faces)))
    groups = []
    while remaining:
        queue = [remaining.pop()]
        group = []
        while queue:
            index = queue.pop()
            group.append(faces[index])
            for neighbor in neighbors[index]:
                if neighbor in remaining:
                    remaining.remove(neighbor)
                    queue.append(neighbor)
        groups.append(group)
    return groups, by_edge, edge_direction


def signed_volume(faces):
    return sum(
        a[0] * (b[1] * c[2] - b[2] * c[1])
        + a[1] * (b[2] * c[0] - b[0] * c[2])
        + a[2] * (b[0] * c[1] - b[1] * c[0])
        for a, b, c in faces
    ) / 6


def measure_solid(faces):
    assert all(isfinite(c) for face in faces for point in face for c in point)
    groups, edges, directions = components(faces)
    assert all(len(face_ids) == 2 for face_ids in edges.values()), "Open or non-manifold edges"
    assert not any(directions.values()), "Inconsistent face winding"
    assert len(groups) == 2, "Expected outer body and enclosed NFC cavity"
    outer, pocket = sorted(groups, key=len, reverse=True)
    volume = signed_volume(outer) + signed_volume(pocket)
    assert signed_volume(outer) > 0 > signed_volume(pocket) and volume > 0
    return outer, pocket, volume


def vertices(faces):
    return {point for face in faces for point in face}


def on_plane(point, z):
    return abs(point[2] - z) < TOLERANCE


def near(a, b):
    assert abs(a - b) < TOLERANCE, f"{a} differs from {b}"


def same_points(actual, expected, description):
    for points, reference in ((actual, expected), (expected, actual)):
        assert all(min(dist(point, other) for other in reference) < TOLERANCE for point in points), description


def point_to_segment(point, edge):
    a, b = edge
    dx, dy = b[0] - a[0], b[1] - a[1]
    px, py = point[0] - a[0], point[1] - a[1]
    t = max(0, min(1, (px * dx + py * dy) / (dx * dx + dy * dy)))
    return dist((px, py), (t * dx, t * dy))


def letter_gap(glyphs):
    boundaries = []
    for glyph in glyphs:
        _, edges, _ = components(glyph)
        boundaries.append([edge for edge, owners in edges.items() if len(owners) == 1])
    return min(
        point_to_segment(point, edge)
        for i, outline in enumerate(boundaries)
        for other in boundaries[i + 1:]
        for a, b in ((outline, other), (other, outline))
        for point in {point for segment in a for point in segment}
        for edge in b
    )


def audit(design):
    # This is the same rotation as the original 3MF build item, centered on XY.
    original = list(triangles(SOURCE, lambda x, y, z: (y, x, 5 - z)))
    revised = list(triangles(design))
    original_outer, original_pocket, original_volume = measure_solid(original)
    outer, pocket, volume = measure_solid(revised)
    measured = bounds(vertices(outer))
    for actual, expected in zip(measured, bounds(vertices(original_outer))):
        for a, b in zip(actual, expected):
            near(a, b)
    # Triangulation can change, but the pocket edge vertices and signed volume cannot.
    source_pocket_points = vertices(original_pocket)
    pocket_points = vertices(pocket)
    same_points(pocket_points, source_pocket_points, "Pocket changed")
    near(signed_volume(pocket), signed_volume(original_pocket))
    same_points(
        {point for point in vertices(outer) if point[2] < 9.49},
        {point for point in vertices(original_outer) if point[2] < 9.49},
        "Exterior below the engraving changed",
    )
    letters = [face for face in outer if all(on_plane(point, 9.5) for point in face)]
    glyphs, _, _ = components(letters)
    assert len(glyphs) == 5, f"Expected five recessed glyph floors, found {len(glyphs)}"
    (low_x, high_x), (low_y, high_y), _ = bounds(vertices(letters))
    near(high_y - low_y, 34)
    assert -5 < low_x < high_x < 5 and -18 < low_y < high_y < 18, "Lettering extends beyond face area"
    gap = letter_gap(glyphs)
    assert gap >= 0.90, f"Only {gap:.3f} mm of material between letters; target is 0.90 mm"
    print(f"External envelope (mm): {tuple(round(high - low, 5) for low, high in measured)}")
    print(f"STL: {len(revised)} triangles; outer shell and cavity closed, manifold and oppositely wound")
    print(f"Solid volume (mm³): {volume:.4f} (source {original_volume:.4f})")
    print(f"NFC pocket XYZ bounds (mm): {bounds(pocket_points)}; {len(pocket_points)} matching boundary vertices")
    print(f"Engraving: {len(glyphs)} letters, {high_y - low_y:.4f} × {high_x - low_x:.4f} mm, 0.5 mm deep")
    print(f"Minimum gap between recesses: {gap:.4f} mm (target 0.90 mm)")


if __name__ == "__main__":
    if len(sys.argv) == 2 and sys.argv[1].endswith(".3mf"):
        extract(Path(sys.argv[1]))
    else:
        audit(Path(sys.argv[1]) if len(sys.argv) == 2 else REMIX)
