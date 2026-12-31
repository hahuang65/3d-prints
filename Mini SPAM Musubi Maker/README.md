# Mini SPAM Musubi Maker

![Individual mold, triple mold, and shared hand press in print orientation](render.png)

*Open-bottom rice molds and one shared hand press for mini musubi made with a crosscut SPAM slice.*

The individual mold shapes one portion, and the triple mold shapes three side by side.
Both molds have a cookie-cutter-style tapered edge, including the two dividers in the triple mold.
Move the same press from cavity to cavity.
There is no separate cutting guide.

| | |
| --- | --- |
| **Source** | [`mini_spam_musubi_maker.scad`](mini_spam_musubi_maker.scad) |
| **Individual mold STL** | [`mini_spam_musubi_maker_single.stl`](mini_spam_musubi_maker_single.stl) |
| **Triple mold STL** | [`mini_spam_musubi_maker_triple.stl`](mini_spam_musubi_maker_triple.stl) |
| **Shared hand press STL** | [`mini_spam_musubi_maker_press.stl`](mini_spam_musubi_maker_press.stl) |
| **Render settings** | [`render.conf`](render.conf) |
| **Quantity** | One press and either three individual molds or one triple mold |
| **Material** | PLA for dry prototype testing |

## Dimensions

| Feature | Size | Source |
| --- | --- | --- |
| Full SPAM slice | 3.75 × 1.90 in (95.25 × 48.26 mm) | User measurement |
| Nominal topping | 1.90 × 1.25 in (48.26 × 31.75 mm) | One third of the original long side, with the short side unchanged |
| Rice cavity | 46.26 × 29.75 mm, 3.50 mm corner radius | Design choice: 1.00 mm inset per side in the straight section |
| Individual mold envelope | 51.06 × 34.55 × 24.00 mm | Computed from the default model |
| Triple mold envelope | 51.06 × 98.85 × 24.00 mm | Computed from the default model |
| Mold walls and dividers | 2.40 mm on straight flats, tapering to 0.80 mm over the last 4.00 mm | Design choice |
| Shared press envelope | 45.56 × 29.05 × 34.00 mm | Computed from the default model |
| Press plate and clearance | 4.00 mm plate thickness and 0.35 mm nominal clearance per side in the straight section | Prototype settings |

The [individual](https://i.etsystatic.com/19079983/r/il/e6f612/8871787902/il_794xN.8871787902_dxrg.jpg) and [triple](https://i.etsystatic.com/19079983/r/il/69f9df/8971595870/il_794xN.8971595870_g9io.jpg) references informed the shapes and the fin grip, not the dimensions.
The original slice's rounded ends may leave less corner coverage on the two end portions than on the center portion.

## Print settings

- Print each mold on its thick rim with the tapered edge pointing up, as oriented in the STL.
- Print the press with the flat plate on the bed and the fin grip pointing up.
- Start with a 0.4 mm nozzle, 0.20 mm layers, two wall loops, about 20% infill, an adaptive-width wall generator, and no supports.
- Check the 0.80 mm lip in your slicer preview, including the triple mold's dividers.
- Print one individual mold and the press first to check the sliding fit before printing the full set.

**Food-contact suitability is not verified.**
Treat the print as a dry prototype.
For a food trial, use a suitable food-contact barrier wherever food could touch the prototype.
Check whether the barrier changes the fit or release, and do not use a barrier that the tapered edge has cut or torn.

## Use

1. Measure along the long side of the SPAM slice and cut across it at one third and two thirds of its length.
   For the default 3.75 in slice, make the cuts at 1.25 and 2.50 in from the same end.
2. Flip the mold so the tapered lip faces down on a flat surface.
3. Fill the cavities with rice and compact each portion with the shared press.
4. Lift an individual mold while holding the rice down with the press.
   With the triple mold, compact all three portions before lifting the frame evenly.
5. Top each rice block with one piece of SPAM and wrap it with nori.

This sequence still needs a physical release test, especially with the triple frame.
No hardware or assembly is required.

## Adjustable parameters

- `slice_length_in` and `slice_width_in` adapt the mold to a different slice.
- `rice_inset` and `cavity_radius` set how much of the topping overhangs the rice.
- `mold_height`, `mold_wall`, and `triple_web` set frame depth and wall thickness.
- `edge_height` and `edge_setback` set the taper height and the lip thickness.
- `press_clearance` sets the nominal gap per side.
  Regenerate the press with the same cavity parameters as the molds.

In OpenSCAD, select `single`, `triple`, or `press` in `part` and export each as an STL.
`layout` and `fit` are display scenes, not printable exports.
Run `./render.sh "Mini SPAM Musubi Maker"` from the repository root to regenerate the overview.

## Validation

OpenSCAD 2021.01 generated three non-empty STLs.
Each has one finite, watertight shell, positive volume, and a bed face at Z = 0.
Mesh checks confirmed the envelopes, the through-openings, the taper and divider thicknesses, and press clearance within 0.002 mm of their targets.
Bambu Studio 02.09.01.70 generated a support-free sample slice with perimeter paths around the two molds' tapered lips.
Use your own printer profile. The sample does not verify any physical print.

Test press fit in all cavities, grip comfort and rigidity, and whether the lip cuts cleanly without flexing or chipping.
Check rice release in both molds and topping coverage with all three actual pieces.
Printer accuracy, durability, cleaning, and food-contact suitability are not established by the digital checks.

## License

The model is licensed under CC BY-NC 4.0. See [LICENSE](../LICENSE).
