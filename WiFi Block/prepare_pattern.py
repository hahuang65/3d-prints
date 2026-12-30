"""Prepare the example pattern or a private OpenSCAD copy for a WPA guest network."""

from getpass import getpass
from pathlib import Path
from shutil import copyfile
from subprocess import run
import sys


HERE = Path(__file__).resolve().parent
EXAMPLE = "WIFI:T:WPA;S:ExampleGuest;P:example-only;;"


def escape_wifi(field):
    return "".join("\\" + char if char in '\\;,:"' else char for char in field)


def pattern_source(payload):
    result = run(
        ["qrencode", "-l", "M", "-m", "0", "-t", "ASCII", "-o", "-"],
        input=payload.encode("utf-8"), capture_output=True, check=True, timeout=10,
    )
    lines = result.stdout.decode("ascii").splitlines()
    assert lines and all(len(line) == len(lines) * 2 for line in lines), "Unexpected QR dimensions"
    assert all(set(line) <= {" ", "#"} for line in lines), "Unexpected QR characters"
    rows = ["".join("1" if char == "#" else "0" for char in line[::2]) for line in lines]
    return "// QR module matrix. A real network pattern exposes its credentials.\nwifi_rows = [\n" + ",\n".join(
        f'    "{row}"' for row in rows
    ) + "\n];\n"


def prepare_private(destination):
    if not sys.stdin.isatty():
        raise SystemExit("Run private mode from an interactive terminal.")
    if destination.exists() or any((parent / ".git").exists() for parent in destination.parents):
        raise SystemExit("Choose a new private directory outside the Git checkout.")
    ssid = input("Guest network name (SSID): ")
    password = getpass("Guest WPA/WPA2 password: ")
    if not ssid or not password:
        raise SystemExit("Both a network name and a password are required.")
    payload = f"WIFI:T:WPA;S:{escape_wifi(ssid)};P:{escape_wifi(password)};;"
    pattern = pattern_source(payload)
    destination.mkdir(mode=0o700)
    for name in ("wifi_block.scad", "Fredoka-Bold.ttf", "Fredoka-OFL.txt", "package_3mf.py", "nfc_pause.json"):
        copyfile(HERE / name, destination / name)
    (destination / "wifi_pattern.scad").write_text(pattern, encoding="utf-8")
    print(f"Private CAD source saved in {destination}. The QR itself contains the credentials.")


if __name__ == "__main__":
    if sys.argv[1:] == ["--example"]:
        (HERE / "wifi_pattern.scad").write_text(pattern_source(EXAMPLE), encoding="utf-8")
    elif len(sys.argv) == 3 and sys.argv[1] == "--private-dir":
        prepare_private(Path(sys.argv[2]).expanduser().resolve())
    else:
        raise SystemExit("Use --example or --private-dir with a new directory path.")
