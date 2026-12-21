# LED Matrix Enclosure

![LED Matrix Enclosure](render.png)

*A one-piece, open-front shell that slips over an LED matrix, with space intended for a Raspberry Pi and wiring behind it.*

The front is fully open and the back is solid.
The model has no lid, mounts, vents, or cable cutouts.

| | |
| --- | --- |
| **Source** | [`led_matrix_enclosure.scad`](led_matrix_enclosure.scad) |
| **STL** | [`led_matrix_enclosure.stl`](led_matrix_enclosure.stl) |
| **Render configuration** | [`render.conf`](render.conf) |
| **Hardware** | None |
| **Material** | PETG as a starting point. Verify temperatures with the intended electronics before sustained use. |
| **Print notes** | Print one, with the flat back on the bed and the opening facing up. Start with a 0.4 mm nozzle, 0.20 mm layers, 5 wall loops, and 100% infill for the thin back. No supports. |

## Dimensions

| Dimension | Value | Basis |
| --- | --- | --- |
| Clear cavity (width × height × depth) | 191.77 × 96.52 × 57.15 mm | User-specified 7.55 × 3.80 × 2.25 in, with no added fit allowance |
| Outside (width × height × depth) | 196.57 × 101.32 × 59.55 mm | Cavity plus walls and back |
| Walls and back | 2.40 mm each | Adjustable design defaults |

The cavity dimensions, wall thickness, and back thickness are independent parameters at the top of the OpenSCAD source.
Changing wall or back thickness changes the outside dimensions, not the clear cavity.

## Validation and fit

The default OpenSCAD model exported successfully.
The STL is one watertight shell with the specified cavity, outside dimensions, and wall and back thicknesses verified within 0.001 mm.
Its signed volume is 128,199.98 mm³.

Check that the slicer's usable build volume accommodates the outside dimensions and any brim.
Test-print to check the slip-over fit before a full print. With no added clearance, printer error or first-layer expansion can affect fit.
Test actual electronics and connector clearance, power cable routing, and temperatures with the intended hardware.
There is no dedicated cable exit, so check routing before sliding the shell over the matrix.
No slicer preview, test print, or powered hardware test has been performed.

## License

[![License: CC BY-NC 4.0](https://img.shields.io/badge/License-CC%20BY--NC%204.0-lightgrey.svg)](https://creativecommons.org/licenses/by-nc/4.0/)

CC BY-NC 4.0 — see [LICENSE](../LICENSE).
