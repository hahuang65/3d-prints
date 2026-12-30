# FOCUS NFC Block

![FOCUS NFC Block](render.png)

*A non-magnetic NFC block with **FOCUS** recessed in Fredoka Bold.*

This personal remix changes the lettering on [Hush – NFC Focus Block](https://makerworld.com/en/models/3102829-hush-nfc-focus-block) by baberim.
The original block shape, enclosed NFC pocket, and print orientation are unchanged.

| | |
| --- | --- |
| **Source** | [`focus_block.scad`](focus_block.scad) with [`hush_no_mag_source.stl`](hush_no_mag_source.stl) and [`Fredoka-Bold.ttf`](Fredoka-Bold.ttf) |
| **STL** | [`focus_block.stl`](focus_block.stl), with the blank face on the bed. STL files do not store the pause. |
| **Bambu Studio project** | [`focus_block.3mf`](focus_block.3mf), with the original P2S profile and NFC insertion pause |
| **Render configuration** | [`render.conf`](render.conf) |
| **Hardware** | One 25 mm diameter NFC sticker. No magnet. |
| **Material** | PLA |
| **Quantity** | One |

## Dimensions

| Feature | Dimension | Basis |
| --- | ---: | --- |
| Overall size | 40.19 × 40.19 × 10.00 mm | Measured original non-magnetic mesh in print orientation |
| NFC pocket | 26.00 mm across × 1.00 mm deep | Original mesh, print Z 7.00–8.00 mm |
| Lettering | 34.00 × 7.12 mm, recessed 0.50 mm | Fredoka Bold at approximately the original label width and at the original recess depth |
| Narrowest gap between letters | 1.08 mm | Measured between adjacent recess boundaries |

## Print and install the sticker

1. Open the 3MF in Bambu Studio or import the STL into your slicer.
2. Print with the blank face flat on the bed and the lettering up.
3. Use PLA, a 0.4 mm nozzle, 0.10 mm layers (0.20 mm first layer), two walls, 15% infill, and no supports as starting settings from the original profile.
4. Check the sliced preview for a pause before the NFC pocket closes.
   In the supplied profile, this is before printing the Z 8.0 mm layer.
   The pocket roof starts at Z 8.1 mm.
   If you use the STL or change the printer, orientation, or layer settings, add or verify the pause in the new preview.
5. At the pause, seat the sticker flat in the pocket.
   Check that the sticker and its adhesive do not protrude before resuming.
6. After printing, check that your phone can scan the sticker through the lettering face.

## Adjust and regenerate

Edit `label_text`, `label_font`, `label_width`, `label_spacing`, or `label_depth` near the top of `focus_block.scad`.
Changing the letters can change the narrowest printable features.
Check the lettering again if you change the size, depth, spacing, or font.

Build the STL from this folder.
The base mesh and font are included.

```sh
timeout 45s openscad --hardwarnings --export-format binstl -o focus_block.stl focus_block.scad
```

Run `timeout 15s python -B mesh_checks.py` to check the approved design.
This check requires five recessed letters at the approved width and depth.
For custom lettering, inspect the new recesses and walls in the rendered model and sliced preview.

The original `Hush_NoMag.3mf` is not bundled.
Use your own copy to rebuild the Bambu project, and substitute its location if it is not in `~/Downloads`.

```sh
timeout 15s python -B bambu_project.py "$HOME/Downloads/Hush_NoMag.3mf"
```

[`bambu_project.py`](bambu_project.py) keeps the original print settings and single NFC pause.
Its output is an unsliced project, not printer-ready G-code.
If you need to extract the original base mesh again, run `timeout 15s python -B mesh_checks.py "$HOME/Downloads/Hush_NoMag.3mf"`.

To regenerate the render, run `timeout 60s ./render.sh "FOCUS NFC Block"` from the repository root.

## Validation

OpenSCAD exported one block with 6,752 triangles and closed, manifold outer and cavity surfaces.
The outer dimensions and all 168 NFC pocket boundary vertices match the supplied mesh within 0.002 mm.
Bambu Studio 02.09.01.70 sliced the P2S project and produced one pause before the Z 8.0 mm layer.
The same machine-end diagnostic appeared when slicing the original and the remix.
Both slices completed.

Software checks do not establish actual sticker fit, pause behavior on your printer, bridge quality, lettering readability, or phone scanning.
Verify those with a test print.

## Attribution and licenses

The base model is baberim’s Hush NFC Focus Block, Non-Magnetic Version, supplied as `Hush_NoMag.3mf`.
The source file identifies the MakerWorld Exclusive License.
This project is a local personal remix and is not covered by the repository’s [CC BY-NC 4.0 license](../LICENSE).
The static Bold instance of [Fredoka](https://fonts.google.com/specimen/Fredoka) is included under the [SIL Open Font License 1.1](Fredoka-OFL.txt).
