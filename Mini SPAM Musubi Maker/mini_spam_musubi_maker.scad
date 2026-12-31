// Mini SPAM Musubi Maker. Dimensions are in millimetres unless noted.
// Export individual, bed-oriented STLs with part="single", "triple", or "press".
// Flip each printed mold so the tapered edge faces down in use.
part = "layout"; // [layout, single, triple, press, fit]

/* [Rice footprint] */
// User-measured full slice in inches. Two crosscuts divide its length into thirds.
slice_length_in = 3.75;
slice_width_in = 1.90;
rice_inset = 1.0; // Per side of the nominal topping rectangle. Prototype value.
cavity_radius = 3.5; // Rounded corners. Check the end pieces of a real slice.

/* [Mold geometry] */
mold_height = 24;
mold_wall = 2.4;
triple_web = 2.4; // Shared wall between adjacent cavities.
edge_height = 4; // Taper height above the straight body in print orientation.
edge_setback = 0.8; // Per wall face. Leaves a 0.8 mm edge with 2.4 mm walls.

/* [Press geometry] */
press_clearance = 0.35; // Per side. Check slide fit on a test print.
press_plate_height = 4;
grip_length = 34;
grip_thickness = 7;
grip_height = 30; // Above the plate.
grip_top_radius = 5; // Upper corners of the grip, viewed along its thickness.

/* [Hidden] */
mm_per_in = 25.4;
topping_count = 3;
cavity_length = slice_width_in * mm_per_in - 2 * rice_inset;
cavity_width = slice_length_in * mm_per_in / topping_count - 2 * rice_inset;
cavity_pitch = cavity_width + triple_web;
press_length = cavity_length - 2 * press_clearance;
press_width = cavity_width - 2 * press_clearance;
press_radius = cavity_radius - press_clearance;
boolean_overlap = 0.2;
arc_segments = 16;

assert(rice_inset >= edge_setback,
    "The cutting-edge opening must not exceed the nominal topping footprint.");
assert(2 * cavity_radius < min(cavity_length, cavity_width),
    "The rounded cavity must fit inside the inset topping footprint.");
assert(press_clearance > 0 && press_radius > 0,
    "Press clearance must be positive and smaller than the cavity radius.");
assert(edge_height > 0 && edge_height < mold_height,
    "The edge taper must leave a straight mold body.");
assert(edge_setback > 0 && 2 * edge_setback < min(mold_wall, triple_web),
    "The edge taper must leave material in the outer walls and dividers.");
assert(press_plate_height > boolean_overlap && grip_length > 0 && grip_thickness > 0
    && grip_fits_plate(),
    "The press plate must support the entire grip.");
assert(grip_top_radius > 0 && 2 * grip_top_radius < grip_length && grip_top_radius < grip_height,
    "The grip must have a flat top and straight sides below the rounded corners.");
assert(press_plate_height + grip_height > mold_height,
    "The grip must remain above the rim when the press reaches the bottom.");

function rounded_outline(length, width, radius) = [
    for (corner = [0 : 3], step = [0 : arc_segments])
        let(
            angle = 90 * (corner + step / arc_segments),
            cx = (length / 2 - radius) * (corner == 0 || corner == 3 ? 1 : -1),
            cy = (width / 2 - radius) * (corner < 2 ? 1 : -1)
        )
        [cx + radius * cos(angle), cy + radius * sin(angle)]
];

// Both outlines are symmetric about X and Y, so one grip corner is enough.
function grip_fits_plate() = let(
    outline = rounded_outline(press_length, press_width, press_radius),
    corner = [grip_length / 2, grip_thickness / 2]
) min([for (i = [0 : len(outline) - 1])
    let(a = outline[i], b = outline[(i + 1) % len(outline)])
    cross(b - a, corner - a)
]) >= 0;

// Join corresponding outline points to make a continuous taper, not steps.
module loft(outlines, heights) {
    n = len(outlines[0]);
    last = len(heights) - 1;
    caps = [[for (i = [0 : n - 1]) i], [for (i = [n - 1 : -1 : 0]) last * n + i]];
    sides = [
        for (layer = [0 : last - 1], i = [0 : n - 1])
            let(a = layer * n + i, b = layer * n + (i + 1) % n)
            each [[a, a + n, b + n], [a, b + n, b]]
    ];
    polyhedron(
        points = [for (layer = [0 : last], p = outlines[layer]) [p.x, p.y, heights[layer]]],
        faces = concat(caps, sides)
    );
}

module tapered_solid(length, width, radius, is_cavity = false) {
    shoulder = mold_height - edge_height;
    delta = is_cavity ? edge_setback : -edge_setback;
    body = rounded_outline(length, width, radius);
    tip = rounded_outline(length + 2 * delta, width + 2 * delta, radius + delta);

    // Extend the subtractive solid through both ends of the mold.
    if (is_cavity)
        loft([body, body, tip, tip], [-boolean_overlap, shoulder, mold_height,
            mold_height + boolean_overlap]);
    else
        loft([body, body, tip], [0, shoulder, mold_height]);
}

module mold(cavities) {
    difference() {
        tapered_solid(cavity_length + 2 * mold_wall,
            cavity_width + (cavities - 1) * cavity_pitch + 2 * mold_wall,
            cavity_radius + mold_wall);
        // The cavities run along Y, the short axis of each rice block.
        for (i = [0 : cavities - 1])
            translate([0, (i - (cavities - 1) / 2) * cavity_pitch, 0])
                tapered_solid(cavity_length, cavity_width, cavity_radius, is_cavity = true);
    }
}

module grip_profile() {
    half_grip = grip_length / 2;
    shoulder = grip_height - grip_top_radius;

    upper_corners = [
        for (corner = [0 : 1], step = [0 : arc_segments])
            let(angle = 90 * (corner + step / arc_segments),
                center_x = (half_grip - grip_top_radius) * (corner == 0 ? 1 : -1))
            [center_x + grip_top_radius * cos(angle), shoulder + grip_top_radius * sin(angle)]
    ];
    polygon(concat([[-half_grip, -boolean_overlap], [half_grip, -boolean_overlap]], upper_corners));
}

module press() {
    union() {
        linear_extrude(height = press_plate_height)
            polygon(rounded_outline(press_length, press_width, press_radius));
        // Overlap the plate so the grip and plate export as one solid.
        translate([0, 0, press_plate_height])
            rotate([90, 0, 0])
                linear_extrude(height = grip_thickness, center = true)
                    grip_profile();
    }
}

module display_mold(cavities, in_use) {
    if (in_use)
        translate([0, 0, mold_height])
            rotate([180, 0, 0])
                mold(cavities);
    else
        mold(cavities);
}

// These scenes are for viewing only. Export printable parts individually.
module layout(seated = false) {
    preview_gap = 12;
    mold_length = cavity_length + 2 * mold_wall;
    front_y = -(mold_length + preview_gap);
    front_x = (cavity_width + 2 * mold_wall + preview_gap) / 2;

    rotate([0, 0, 90])
        display_mold(topping_count, in_use = seated);
    translate([-front_x, front_y, 0])
        rotate([0, 0, 90])
            display_mold(1, in_use = seated);
    translate(seated ? [0, 0, mold_height * 0.55] : [front_x, front_y, 0])
        rotate([0, 0, 90])
            press();
}

if (part == "single")
    mold(1);
else if (part == "triple")
    mold(topping_count);
else if (part == "press")
    press();
else if (part == "layout" || part == "fit")
    layout(seated = part == "fit");
else
    assert(false, "Select layout, single, triple, press, or fit.");
