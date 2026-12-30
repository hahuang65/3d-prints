// Personal lettering remix of Hush - NFC Focus Block by baberim.
// Source geometry: Non-Magnetic Version (Hush_NoMag.3mf), in millimetres.
use <Fredoka-Bold.ttf>

label_text = "FOCUS";
label_font = "Fredoka:style=Bold";
label_width = 34;       // Original engraving spans 34.37 mm.
label_depth = 0.5;      // Measured from the original engraving.
label_spacing = 1.16;   // Keep at least 0.90 mm of material between recesses.
curved_edge_steps = 48;

source_height = 10;     // Measured original block thickness.
fill_size = [36, 8.5];  // Covers the old 34.37 x 7.78 mm engraving, not the bevel.
original_depth = 0.5;
boolean_overlap = 0.1;

assert(label_width > 0 && label_width <= fill_size.x);
assert(label_depth > 0 && label_depth <= original_depth);

module source_block() {
    import("hush_no_mag_source.stl", convexity = 12);
}

module replace_face_text() {
    difference() {
        union() {
            source_block();
            // Fill only the central strip of the face. The NFC pocket starts at print Z 7.
            translate([-fill_size.x / 2, -fill_size.y / 2, -source_height / 2])
                cube([fill_size.x, fill_size.y, original_depth + boolean_overlap]);
        }
        // Mirror in the source frame so the text reads correctly from print +Z.
        translate([0, 0, -source_height / 2 - boolean_overlap])
            linear_extrude(height = label_depth + boolean_overlap)
                mirror([0, 1, 0])
                    resize([label_width, 0], auto = true)
                        text(label_text, size = 10, font = label_font, spacing = label_spacing,
                             halign = "center", valign = "center", $fn = curved_edge_steps);
    }
}

// Preserve the supplied 3MF's print orientation and put the blank face on Z = 0.
translate([0, 0, source_height / 2])
    rotate([180, 0, 90])
        replace_face_text();
