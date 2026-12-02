# vaults/authoring

rg search terms: authoring document, vaults yaml, yaz, DecodeYAML, DecodeYAZ, EncodeYAZ, Construction, Document, Entity, Pin, Generator, Recipe, InlineAsset, ResolveAsset, schema.json, construction.schema.json

**What it is.** Reads and writes the vaults authoring documents. A version 1 `Document` gives one world a scene asset, named camera selectors, authored entities, pins and generator specifications. A version 2 `Construction` document has its own codec. Both come as YAML or as a single gzip-compressed `.yaz`; the codec checks inline asset bytes and size limits.

**Where it sits.** Imported by `vaults/inspect`, `door` and `vaults/caprica`. It leans on `vaults`. Not to be confused with `vaults/caprica`, which turns a document into scopes and a frame query.

**Start reading at.** `README.md` for the format; `document.go` for the types; `codec.go` for reading and writing; `construction.go` for version 2; `schema.json` and `construction.schema.json` for the schemas.
