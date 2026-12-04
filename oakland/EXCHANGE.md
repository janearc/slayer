# Oakland exchange

A YAZ document keeps the editable scene. Export a named view to a
self-contained GLB for other 3D tools.

```sh
slayer vaults export scene.yaz --camera yard --out yard.glb
slayer vaults export scene.yaz --camera yard --object gate-diagonal --out brace.glb
```

The exporter stages the named view and writes its finite, static triangle
geometry in metres. Repeated placements share their local mesh. The file
includes authored names where staging provides them, vertex normals, and
flat base colours. The export uses the renderer's staging frame and carries
its working geometry approximations, including finite water proxies.

Infinite planes, volumes, lighting, cameras, procedural textures, motion
and editable recipes are outside the GLB export. Oakland can read the
emitted geometry and material slots within its usual import limits.
Bindings to native Slayer materials remain explicit.

## NanoVDB

`game build slayer-nanovdb` writes `bin/slayer-nanovdb` with the optional
cgo backend. The backend uses the pinned OpenVDB v14.0.0 NanoVDB headers
and a C++17 compiler. The regular Slayer build still exports GLB.

```sh
bin/slayer-nanovdb vaults export scene.yaz --camera yard \
  --object hay-bale-01 --out bale.nvdb
```

NanoVDB export samples the named continuous voxel carve recipe at its
authored pitch. Recipes with a grounded-cell filter need a different export
path because that filter operates after sampling.

The file uses part-local metres, so the same volume can be placed more
than once. The first format subset is a single uncompressed float level
set with uniform voxel size. The sampled sculpt geometry travels in the
volume. Its paints, scene placements and assembly interfaces belong with
the YAZ.

Import the result using the usual `world.imports` entry with
`file: bale.nvdb` and a native material binding for the `default` slot.

Oakland contours the grid as it reads it. The enclosing set places the
asset in the same way as other Oakland imports. Refer to
[set imports](../set/IMPORTS.md) for the other fields. The current bridge
accepts closed oriented contours that the native solid mesh constructor
supports. Native `.vdb` exchange goes through upstream's optional
`nanovdb_convert` tool.

Third-party license files for distributing the optional binary are in
[the NanoVDB dependency directory](internal/nanovdb/upstream/README.md).
