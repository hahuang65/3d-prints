#!/usr/bin/env bash
set -euo pipefail

usage() {
    printf '%s\n' 'Usage: build-private.sh [new-output-directory]' \
        'Build a private WiFi Block Bambu project with the NFC insertion pause.' \
        'The default output directory is "$HOME/WiFi Block Private".' \
        'Choose a new directory outside Git.'
}

if [[ $# -eq 1 && ( $1 == --help || $1 == -h ) ]]; then
    usage
    exit 0
fi
if [[ $# -gt 1 || ( $# -eq 1 && ( -z $1 || $1 == -* ) ) ]]; then
    usage >&2
    exit 2
fi

for tool in realpath timeout python qrencode openscad; do
    if ! command -v "$tool" >/dev/null; then
        printf 'Required command not found: %s\n' "$tool" >&2
        exit 1
    fi
done

source_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
template="$source_dir/wifi_block_bambu.3mf"
if [[ ! -r "$template" ]]; then
    printf 'Missing Bambu project template: %s\n' "$template" >&2
    exit 1
fi

destination=$(realpath -m -- "${1:-$HOME/WiFi Block Private}")
python -B "$source_dir/prepare_pattern.py" --private-dir "$destination"

build_step() {
    local stage=$1 status
    shift
    "$@" || {
        status=$?
        printf '%s failed (exit %s).\n' "$stage" "$status" >&2
        printf 'The build in %s is incomplete and may contain Wi-Fi credentials.\n' "$destination" >&2
        printf '%s\n' 'After fixing the error, retry with a new output directory.' >&2
        return "$status"
    }
}

build_step 'Opening the output directory' cd -- "$destination"
build_step 'Body STL export' timeout 60s openscad --hardwarnings --export-format binstl \
    -D 'part="body"' -o wifi_block_body.stl wifi_block.scad
build_step 'Ink STL export' timeout 60s openscad --hardwarnings --export-format binstl \
    -D 'part="ink"' -o wifi_block_ink.stl wifi_block.scad
build_step '3MF packaging' timeout 15s python -B package_3mf.py --bambu-template "$template"

printf '\nOpen this file in Bambu Studio: %s\n' "$destination/wifi_block_bambu.3mf"
printf '%s\n' 'The P2S project includes an NFC insertion pause before Z 3.20 mm. Verify it in the sliced preview.'
