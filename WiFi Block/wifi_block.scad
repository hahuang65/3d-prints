// WiFi Block: two coplanar colors, printed together as one object.
use <Fredoka-Bold.ttf>
include <wifi_pattern.scad>

part = "assembled";    // [assembled,body,ink,section]
header = "WiFi";
subtitle = "Scan or Tap";
body_thickness = 6;
corner_radius = 6;
face_margin = 3.5;
header_height = 7;
header_spacing = 1.14;
subtitle_height = 4.2;
subtitle_spacing = 1.10;
line_gap = 1.3;
qr_label_gap = 2;
module_pitch = 1.1;    // Starting point for a 0.4 mm nozzle; verify on the printer.
ink_depth = 0.8;       // Four 0.20 mm layers with the face on the bed.
magnet_diameter = 19.52; // User measurement.
magnet_thickness = 1.70; // User measurement.
magnet_radial_clearance = 0.24; // Starting XY allowance per side.
magnet_depth_allowance = 0.30;  // Room for glue and a slightly recessed fit.
nfc_pocket_diameter = 26; // Same pocket envelope as the non-magnetic FOCUS block.
nfc_pocket_depth = 1;
nfc_face_cover = 2; // Near side of the tag pocket to the printed face, like FOCUS.
hardware_edge_margin = 3;
hardware_separation = 8; // Minimum edge-to-edge gap; not a guarantee against detuning.
corner_relief = 0.045; // Separates dark modules that would otherwise meet at a point.
quiet_modules = 4;     // DENSO WAVE QR sizing guidance: four light modules on each edge.

matrix_size = len(wifi_rows);
quiet_width = (matrix_size + 2 * quiet_modules) * module_pitch;
magnet_pocket_diameter = magnet_diameter + 2 * magnet_radial_clearance;
magnet_pocket_depth = magnet_thickness + magnet_depth_allowance;
width = max(quiet_width + 2 * face_margin, nfc_pocket_diameter + 2 * hardware_edge_margin);
layout_height = quiet_width + 2 * face_margin + header_height + line_gap + subtitle_height + qr_label_gap;
hardware_height = 2 * hardware_edge_margin + magnet_pocket_diameter + hardware_separation + nfc_pocket_diameter;
height = max(layout_height, hardware_height);
qr_y = -height / 2 + face_margin + quiet_width / 2;
header_y = height / 2 - face_margin - header_height / 2;
subtitle_y = header_y - header_height / 2 - line_gap - subtitle_height / 2;
magnet_y = -height / 2 + hardware_edge_margin + magnet_pocket_diameter / 2;
nfc_y = height / 2 - hardware_edge_margin - nfc_pocket_diameter / 2;
boolean_overlap = 0.1;
outline_segments = 64;

assert(matrix_size >= 21 && matrix_size % 4 == 1, "Expected a full-size QR symbol");
assert(min([for (row = wifi_rows) len(row)]) == matrix_size &&
       max([for (row = wifi_rows) len(row)]) == matrix_size, "QR symbol must be square");
assert(module_pitch - 2 * corner_relief >= 0.9, "Dark module width is below 0.90 mm");
assert(corner_relief > 0 && corner_relief < module_pitch / 4);
assert(body_thickness > ink_depth && ink_depth > 0);
assert(magnet_diameter > 0 && magnet_thickness > 0);
assert(magnet_radial_clearance >= 0 && magnet_depth_allowance >= 0);
assert(magnet_pocket_diameter < min(width, height) - 2 * face_margin);
assert(body_thickness - ink_depth - magnet_pocket_depth >= 2, "Keep at least 2 mm of solid material below the magnet pocket");
assert(nfc_pocket_depth > 0 && nfc_face_cover > ink_depth);
assert(body_thickness - nfc_face_cover - nfc_pocket_depth >= 1.5, "Leave material behind the NFC tag");
assert(corner_radius > 0 && corner_radius < min(width, height) / 2);

module outline() {
    offset(r = corner_radius, $fn = outline_segments)
        square([width - 2 * corner_radius, height - 2 * corner_radius], center = true);
}

module qr_ink() {
    translate([0, qr_y])
        offset(delta = -corner_relief)
            union()
                for (row = [0 : matrix_size - 1], col = [0 : matrix_size - 1])
                    if (wifi_rows[row][col] == "1")
                        translate([(col - matrix_size / 2) * module_pitch,
                                   (matrix_size / 2 - row - 1) * module_pitch])
                            square(module_pitch);
}

module fit_label(width_limit, height_limit) {
    // The mirrors center the resize bounds. The box keeps fitting labels from stretching.
    // Put the helpers above Z 0 so the projection keeps only the original lettering.
    projection(cut = true)
        resize([width_limit, height_limit, 0])
            union() {
                linear_extrude(height = 1, center = true) children();
                translate([0, 0, 2]) {
                    mirror([1, 0, 0])
                        linear_extrude(height = 1, center = true) children();
                    mirror([0, 1, 0])
                        linear_extrude(height = 1, center = true) children();
                    cube([width_limit, height_limit, 1], center = true);
                }
            }
}

function label_width_at(y, half_span) =
    let(y_extent = abs(y) + half_span,
        corner_y = max(0, y_extent - (height / 2 - corner_radius)),
        // Stay inside the faceted arc. A full segment angle leaves extra clearance.
        inner_radius = corner_radius * cos(360 / outline_segments),
        arc_x = sqrt(max(0, inner_radius * inner_radius - corner_y * corner_y)))
    width - 2 * max(face_margin, corner_radius - arc_x);

module label(content, label_height, spacing, y) {
    // Leave room for uneven glyph bounds without using up the gaps around the label.
    alignment_slack = max(0, min(0.2, face_margin / 2, line_gap / 4, qr_label_gap / 2));
    half_span = label_height / 2 + alignment_slack;
    translate([0, y])
        fit_label(label_width_at(y, half_span), 2 * half_span)
            resize([0, label_height], auto = true)
                text(content, size = 10, font = "Fredoka:style=Bold", spacing = spacing,
                     halign = "center", valign = "center", $fn = 48);
}

module face_ink() {
    qr_ink();
    label(header, header_height, header_spacing, header_y);
    label(subtitle, subtitle_height, subtitle_spacing, subtitle_y);
}

module ink() {
    translate([0, 0, body_thickness - ink_depth])
        linear_extrude(height = ink_depth)
            face_ink();
}

module body(section = false) {
    difference() {
        linear_extrude(height = body_thickness)
            outline();
        translate([0, 0, body_thickness - ink_depth])
            linear_extrude(height = ink_depth + boolean_overlap)
                face_ink();
        translate([0, magnet_y, -boolean_overlap])
            cylinder(h = magnet_pocket_depth + boolean_overlap, d = magnet_pocket_diameter, $fn = 96);
        translate([0, nfc_y, body_thickness - nfc_face_cover - nfc_pocket_depth])
            cylinder(h = nfc_pocket_depth, d = nfc_pocket_diameter, $fn = 96);
        if (section)
            translate([-width, -height, -boolean_overlap])
                cube([width, 2 * height, body_thickness + 2 * boolean_overlap]);
    }
}

module print_orientation() {
    // Put the two-color face on the bed so the rear recess prints open side up.
    translate([0, 0, body_thickness])
        rotate([180, 0, 0]) children();
}

if (part == "body") {
    print_orientation() body();
} else if (part == "ink") {
    print_orientation() ink();
} else if (part == "section") {
    color([0.95, 0.94, 0.90]) render() body(section = true);
} else {
    assert(part == "assembled", "Choose body, ink, assembled, or section");
    color([0.95, 0.94, 0.90]) render() body();
    color([0.08, 0.11, 0.14]) render() ink();
}
