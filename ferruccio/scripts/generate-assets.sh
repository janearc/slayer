#!/bin/sh
# Refresh the frontend's embedded producer contracts and their checksums.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
assets="$root/ferruccio/internal/assets"
tmp=$(mktemp -d "$assets/.contracts.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM

cp "$root/catalogue/menu.schema.json" "$tmp/catalogue-menu.schema.json"
cp "$root/catalogue/plan.schema.json" "$tmp/catalogue.schema.json"
cp "$root/set/ecosystem-v2.schema.json" "$root/set/ecosystem.schema.json" "$tmp/"
cp "$root/job/job.schema.json" "$tmp/"
cp "$root/catalogue/menu.yaml" "$tmp/catalogue-menu.yaml"
cp "$root/manufacture/saucer-choices.yaml" "$tmp/native-larson.yaml"
cp "$root/manufacture/saucer-landed.yaml" "$tmp/native-larson-landed.yaml"
cp "$root/manufacture/human-scale.yaml" "$tmp/native-human.yaml"
cp "$root/job/presets.yaml" "$tmp/job-presets.yaml"

(
    cd "$tmp"
    shasum -a 256 catalogue-menu.schema.json catalogue.schema.json \
        ecosystem-v2.schema.json ecosystem.schema.json job.schema.json \
        catalogue-menu.yaml
    cd "$assets"
    shasum -a 256 titan-colour.jpg titan.jpg venus.jpg CormorantGaramond-Regular.ttf
    cd "$tmp"
    shasum -a 256 native-larson.yaml native-larson-landed.yaml native-human.yaml job-presets.yaml
) > "$tmp/SHA256SUMS"

for file in "$tmp"/*; do
    target="$assets/${file##*/}"
    if ! cmp -s "$file" "$target"; then
        mv "$file" "$target"
    fi
done
