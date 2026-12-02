# Vaults authoring

A version 1 authoring document gives one world a scene asset, named camera
selectors, authored entities, pins, and generator specifications. See the
[Caprica example](../../testdata/caprica-binary/vaults-authoring.yaml) for
system transfer, underwater, city, flock and crown views of the same
existing populated set. Its
[companion .yaz](../../testdata/caprica-binary/vaults-authoring.yaz) contains the
same authoring values.

- `world` identifies the authored world and provides the implicit root.
  A camera's `name` selects a camera in the scene asset. Its optional
  `anchor` gives the ordered entity keys from root to its query scope.
  An omitted or empty path addresses the root. Optional `dependencies`
  name additional authored entities, such as the footing under the city.
- Each entity has a unique authored key and kind. An optional `parent`
  selects another authored entity, giving a hierarchy beneath the root.
  An optional `scale` labels the entity's tier in the scale ladder.
  An optional `selector` identifies a corresponding record in the scene.
  An optional `asset` points to external source data for the entity.
  Caprica's city asset documents its placement provenance. The populated
  set uses the first placement from the six-city basin trial.
- Each pin names one key in the entity map. The pin records the authored
  reference. Its runtime meaning belongs to the adapter.
- Each generator records a kind and implementation version. Its optional
  `parent` selects an authored entity. `seed` and `count` are optional
  unsigned 64-bit and 32-bit integers respectively. An explicit zero is
  retained. An optional `spec` points to external configuration or source
  data. Caprica's three school specs declare 200 generated fish each. The
  scene asset supplies the existing bounded viewing tank used in the example.

## Scale ladder

The ladder orders scopes from broadest to finest. The figures are
approximate resolution reference points. An entity's tier label supplies
no scene dimensions or rendering precision guarantee. A hierarchy can skip
tiers or nest entities at the same tier, as with a moon orbiting a moon.

| Tier | Reference resolution |
| --- | --- |
| Universe | 10⁹ ly |
| Supercluster | 100 Mpc–1 Gpc |
| LocalCluster | 10 Mpc |
| Galaxy | 100 kpc–1 Mpc |
| StellarNeighborhood | 1 kpc |
| LocallyBoundSystem | 1 AU unresolved or 1,000 km resolved |
| PlanetaryBody | 1 km |
| Terrestrial | 10 m |
| Locale | 1 m |
| Parque | 10 cm |
| Sitcom | 1 cm |
| Ronin | 1 mm |

## Assets and encoding

Scene, entity asset and generator spec paths use clean slash-separated
components. In external mode these are relative to the directory containing
the authoring file. Preserve that layout when moving the file. Supply an
`os.Root` for that directory to `Document.OpenAsset`.

The optional `assets` mapping switches the document to an inline virtual
file tree and must contain at least one asset. Each key is a virtual path
and each value records UTF-8 `text` or binary `base64` plus the lowercase `sha256` of the original bytes. An omitted payload represents an empty asset. The codec verifies the digest of the decoded contents. It checks
content integrity, while authenticity depends on where the authoring file
came from. Each asset is limited to 2 MiB, all decoded assets to 4 MiB, and
each virtual path to 4,096 bytes. Inline asset lookups have no disk fallback.
`ResolveAsset` interprets nested references relative to the referring
virtual file and rejects paths that escape the virtual root.

The [inline Caprica example](../../testdata/caprica-binary/vaults-authoring-inline.yaz)
includes the exact populated set, its four neighboring Hatzegopteryx pose
profiles, the sardine profile at its existing virtual repository path,
and the city provenance file. To regenerate both Caprica companions from
the tracked sources, run:

```sh
SLAYER_REBUILD_CAPRICA_YAZ=1 game test -- ./vaults/authoring -run '^TestCapricaInlineFixture$'
```

A .yaz contains exactly one gzip member and one UTF-8 YAML document.
Use `DecodeYAML` or `DecodeYAZ`
to read a stream and `EncodeYAML` or `EncodeYAZ` to write one. Encoding
preserves document values, sorts map keys, uses a fixed field order, and
drops comments and formatting. Gzip output omits time, name and comment.
Repeated encoding of the same values with the same Go and YAML-library
versions produces identical bytes. Size limits are 8 MiB expanded and 8,256 KiB compressed. A record map can contain up to 1,024 entries.
Readers reject further gzip members, trailing gzip data, multiple YAML
documents, duplicate and unknown keys, explicit tags, anchors and aliases.
The [JSON Schema](schema.json) describes document shape. The Go reader
also checks cross-references and the stream constraints.

## Drawing a still

```sh
game run slayer -- draw $SLAYER_SETS/caprica-binary/vaults-authoring-inline.yaz \
  --camera underwater --width 96 --height 60 --rays 1 --out /tmp/caprica.png
```

Pass the Vaults view key to `--camera`. Slayer resolves it to the set camera
and stages the complete embedded space world at its authored epoch. The set
provides geometry, animation state and camera media. The Vaults hierarchy,
anchors, dependencies, pins and generators serve the catalogue inspector.
The draw reads the scene and its external model profiles from the bundle.
This draw route supports space worlds with explicit `light: none`. It refuses terrain,
mesh imports, file-based compositions, separately authored planets,
groundless air, HUD themes, set text, scripted recipes and stands.
Space scenes may use local actors or body-attached actors, but may not
mix them. Local gadget assemblies can be catalogued as `gadget` entities;
`group` entities with no selector provide hierarchy without geometry.
This catalogue does not apply its overlays to the scene being rendered.
The catalogue's `OpenGadget` opens an available local gadget entity as a
locket over its recipe revision and provider. A tombstone hides the entity.

The Tidal Basin package, `tidal-basin/tidal-basin.yaz` in slayer-sets,
picks an inline terrestrial set and its named camera with the optional
`cameras.<view>.scene` field. These views use a terrain-backed daylight
world and read binary glTF assets from the inline tree. Slayer checks
the GeoTIFF in its source shelf against the bundled `sources.yaml` pin.

The set notes, `tidal-basin/README.md` in slayer-sets, list the spring
and autumn views and the NinjaFilm fisheye camera.

## Scoped construction documents

[Version 2](construction.schema.json) records a world catalogue through
the `Construction` type and its `EncodeConstructionYAML`,
`DecodeConstructionYAML`, `EncodeConstructionYAZ` and
`DecodeConstructionYAZ` functions. Use the version 1 codec for the
Caprica scene documents above.

Each entity key is its full path beneath the implicit world root. Declare
each parent path and keep child scales equal to or finer than their parents.
Different scopes can reuse a member key. `EntityID` resolves a path to the
same world, parent and member identity Vaults uses. Pins and other references
use these paths. A compact recipe can record a scope, implementation version,
optional seed, count and string parameters. `RecipeSeed` derives a missing
seed using the recipe name, scope and version. Updating the recipe version
changes that derived seed and preserves entity identity.

Wormhole edges and reference distances live outside the containment tree.
Distances are in light-years and may carry evidence. Placement and asset notes
can record information still needed to build an entity. A view names its
anchor and signed observation tick relative to the document's epoch. A
pointing intent can also name its target and choose a direct or wormhole
light path. The format records that request without deciding the emission
event, calculating travel time, orienting a camera or staging a render.
