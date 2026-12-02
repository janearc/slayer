# cmd/convert-jlens

rg search terms: jacobian lens, jlens, convert verb, safetensors, pickle, zip member, metadataHash, lensContract, tensor offsets, repackage

**What it is.** A command that repackages one pinned Jacobian lens (a model-analysis artifact held as a zip) into a tensor file without executing pickle. It reads the zip members as bytes with a size limit (`readMember`), checks them against a pinned contract (`lensContract`: a metadata hash, a layer count and a width), and writes the converted file. One verb, `convert`.

**Where it sits.** A main package; nothing imports it, and it imports no slayer package. It has no tie to the renderer; it exists for the language-model side of the repository. Not to be confused with `cmd/refine-human`, which also uses a model but records edit attempts.

**Start reading at.** `main.go`: `convert` for the conversion, `lensContract` for what is pinned.

**Notes.** What the lens is used for, and by which package: unclear, nothing in the repository imports this command.
