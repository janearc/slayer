# Open a scene

Play opens on the Larson playground with its working view. A path supplied
on the command line or chosen in **Open…** selects that source instead.
Opening a source or choosing another example does not submit a render.
Large scenes stage in a background helper. A ground scene whose terrain
comes from surveyed data opens as a [scene map](WORKING-VIEW.md#scene-map)
first, because building all its geometry can take a long time.

See [Edit a scene](FIRST-PLAY.md).

A command-line launch can supply `--starter DIR` with `source.yaml`,
`preview.png` and `receipt.json`. Ferruccio checks the source and picture against the receipt before
accepting that picture for the open document. Choose **Solid**, **Edges**, or
**Wireframe** to select objects in the working view. The standard app build opens
the working view without a prepared starter.
