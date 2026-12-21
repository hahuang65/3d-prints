// LED Matrix Enclosure - one-piece shell, back flat on the bed and front open.
// Dimensions are in millimetres.

/* ===================== CAVITY ===================== */
// User-specified clear inside dimensions (7.55 × 3.80 × 2.25 in).
cavity_width = 191.77;
cavity_height = 96.52;
cavity_depth = 57.15;

/* ====================== SHELL ===================== */
wall_thickness = 2.4;
back_thickness = 2.4;

module led_matrix_enclosure() {
    assert(min(cavity_width, cavity_height, cavity_depth) > 0,
           "Cavity dimensions must be positive.");
    assert(min(wall_thickness, back_thickness) > 0,
           "Wall and back thicknesses must be positive.");

    // Cutting past the front face opens it without adding fit allowance.
    front_cut_overrun = 1;
    difference() {
        cube([cavity_width + 2 * wall_thickness,
              cavity_height + 2 * wall_thickness,
              cavity_depth + back_thickness]);
        translate([wall_thickness, wall_thickness, back_thickness])
            cube([cavity_width, cavity_height, cavity_depth + front_cut_overrun]);
    }
}

led_matrix_enclosure();
