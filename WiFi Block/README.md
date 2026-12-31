# WiFi Block

![WiFi Block](render.png)

*A rounded guest Wi-Fi block with flush two-color lettering, a QR code, a sealed NFC sticker pocket, and a rear recess for a coin magnet.*

The face reads **WiFi** and **Scan or Tap** in Fredoka Bold.
Use the QR code to join Wi-Fi.
Use the NFC tag to open a guest page on a compatible phone.

| | |
| --- | --- |
| **Source** | [`wifi_block.scad`](wifi_block.scad) and the example [`wifi_pattern.scad`](wifi_pattern.scad) |
| **STL parts** | [`wifi_block_body.stl`](wifi_block_body.stl) and [`wifi_block_ink.stl`](wifi_block_ink.stl), aligned in print orientation |
| **Generic 3MF** | [`wifi_block.3mf`](wifi_block.3mf), one assembled object with two color parts, no pause |
| **Bambu Studio project** | [`wifi_block_bambu.3mf`](wifi_block_bambu.3mf), with the example QR and the tested 0.4 mm P2S profile and NFC pause |
| **Render configuration** | [`render.conf`](render.conf) |
| **Material** | Two contrasting PLA colors, printed with AMS |
| **Hardware** | One 25 mm NFC sticker and one Ø19.52 × 1.70 mm coin magnet |
| **Quantity** | One block |

## Dimensions

| Feature | Value | Basis |
| --- | ---: | --- |
| Example block | 47.70 × 62.20 × 6.00 mm | Example QR matrix, headings, corner radii, and hardware margins |
| QR grid | 29 × 29 cells, 1.10 mm pitch | Sample guest payload, medium error correction |
| QR light border | At least 4.40 mm on every side | Four modules per [DENSO WAVE QR guidance](https://www.qrcode.com/en/howto/code.html) |
| Color depth | 0.80 mm, flush at the face | Four initial layers at 0.20 mm |
| Rear magnet recess | Ø20.00 × 2.00 mm | User measured Ø19.52 × 1.70 mm, plus 0.24 mm radial and 0.30 mm depth allowance |
| Enclosed NFC pocket | Ø26.00 × 1.00 mm at print Z 2.00–3.00 mm | Same pocket envelope and nominal 2 mm face cover as the FOCUS block |
| Pocket separation | 10.20 mm between their edges in plan | Offsets that place the NFC tag under the header and the magnet at the opposite end |

The face grows if the QR data requires more cells.
The model keeps the cell pitch, light border, and hardware separation instead of shrinking the code.

## Set up the QR and NFC tag

The included QR code is a test pattern for a fictional guest network.
Do not print it expecting it to join your network.
Run [`build-private.sh`](build-private.sh) from this folder in an interactive terminal to build a Bambu project for your own WPA/WPA2 guest network.
It requires Python, `qrencode`, OpenSCAD, `realpath`, and `timeout`.

```sh
./build-private.sh
```

The script prompts for the network name and reads the password without echoing it.
Open `wifi_block_bambu.3mf` from `$HOME/WiFi Block Private` in Bambu Studio.
It uses the included P2S profile and pauses before Z 3.20 mm for the NFC sticker.
For another slicer, the script also creates `wifi_block.3mf` without a pause.
To use a different output location, pass a new directory outside Git, for example `./build-private.sh "$HOME/Guest WiFi Print"`.
The script does not overwrite an existing directory.

The private model and the printed code expose whatever credentials the code contains.
Do not upload, commit, or share a model generated with a password you intend to keep private.

For NFC, write an HTTPS guest-page URL to a writable NFC sticker and test it before inserting it.
An [iPhone can open a supported URL record](https://developer.apple.com/documentation/corenfc/adding-support-for-background-tag-reading); tapping an NFC tag is not a reliable way to join Wi-Fi directly across phones.
Keep the tag writable if you might change the link later.
Make sure the total sticker thickness, including adhesive or any ferrite backing, is under 1.00 mm and verify that it lies flat.

## Print and assemble

1. Open the included Bambu project for a sample print, or open the private Bambu project for your actual network.
2. Set the light body to one AMS slot and the dark lettering and QR code to the other.
   Keep both parts together, decorated face flat on the bed and magnet recess facing upward.
3. Start with a 0.4 mm nozzle, 0.20 mm layers, two walls, 15% infill, and no supports.
   A clean, smooth plate is a useful starting point for the first-layer QR detail.
4. Check the sliced preview for a pause before the first layer that closes the NFC pocket.
   The tested Bambu project pauses before printing the Z 3.20 mm layer.
   Generic 3MF and STL files need the pause added in the slicer.
   Recheck it after changing the printer, layer heights, or orientation.
5. At the pause, place the tested NFC sticker flat inside the pocket and keep it below the next layer.
   Resume to seal it inside.
6. After printing, check the magnet fit, then glue it into the rear recess.
   Verify that it sits flush or slightly below the back face.
7. Test the QR code and scan the NFC tag from the front, near the header.
   Test again with the magnet in place and the block mounted where it will be used.
   Nearby metal can reduce NFC range, including a metal surface behind the whole block.

## Rebuild the model

Use these commands to rebuild the example or regenerate the private exports after changing the model source.
Run them in the directory that contains the source files.

```sh
timeout 60s openscad --hardwarnings --export-format binstl -D 'part="body"' -o wifi_block_body.stl wifi_block.scad &&
  timeout 60s openscad --hardwarnings --export-format binstl -D 'part="ink"' -o wifi_block_ink.stl wifi_block.scad &&
  timeout 15s python -B package_3mf.py
```

`package_3mf.py` keeps the parts aligned and replaces the generic 3MF only after the new archive closes.
To rebuild a private Bambu project as well, pass `--bambu-template` with the path to the original sample `wifi_block_bambu.3mf` in the repository.
The sample must be separate from the output files.
The template always uses the original pause height. If you change the cavity, layer heights, or orientation, check the slice and move the pause as needed.
When using the generic 3MF, add the pause in Bambu Studio or use `--load-custom-gcodes nfc_pause.json` with compatible CLI presets.

The OpenSCAD parameters set label sizes and spacing, QR pitch, body thickness, and hardware fits.
The model narrows lettering that exceeds the available width.
It also reduces the height if the lettering extends beyond its allotted space above or below.
Check the stroke widths in the slicer after enlarging or changing a label.
The QR matrix is generated separately.
If you change the hardware dimensions or the cavity height, recheck the slice, pause, and mounting fit.
Run `timeout 20s python -B check_mesh.py` to validate the included sample design before changing parameters.
The check uses the approved example dimensions and is not a fit test for custom hardware.

To recreate the two-color render, use the view settings in `render.conf` and OpenSCAD preview output.
The repository renderer merges the geometry into one material, so use this command for the color render:

```sh
timeout 45s openscad --hardwarnings --preview --colorscheme=Tomorrow --projection=o --imgsize=1080,900 --autocenter --viewall --camera=0,0,0,25,0,15,0 -o render.png wifi_block.scad
```

## Validation

The body and dark-detail STL meshes are finite and watertight.
The example geometry matches all 841 QR cell centers, preserves the light border, and keeps the two colors flush.
A software decoder read the example Wi-Fi data from the face render.
Bambu Studio 02.09.01.70 reopened and sliced the example Bambu project with both slots and one pause before the Z 3.20 mm layer.
The CLI could not make a plate thumbnail on this machine; the OpenSCAD render is included separately.

A physical test is still needed for first-layer detail, magnet fit and hold, NFC insertion and bridge quality, and QR and NFC reads with the magnet installed on the intended surface.

## License

The block design follows the repository’s [CC BY-NC 4.0 license](../LICENSE).
[Fredoka](https://fonts.google.com/specimen/Fredoka) is provided separately under the [SIL Open Font License 1.1](Fredoka-OFL.txt).
