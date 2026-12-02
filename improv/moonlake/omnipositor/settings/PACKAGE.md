# improv/moonlake/omnipositor/settings

rg search terms: omnipositor settings, render settings yaml, Settings,
Parse, Read, Frame, Passes, Fire, Beam, Camera, Night, Gates, Output,
OptionalPath, score and cues paths

**What it is.** The settings file for the omnipositor, read from YAML.
`Read` takes a path and `Parse` a reader; both return a `Settings`: the
frame, the score and cues paths, the passes, fire, beams, camera, night,
gates and output. The types carry the yaml keys and the checks on them.

**Where it sits.** Imported by `azazel/engine`,
`improv/moonlake/omnipositor` and its command. It imports no slayer
package. `identity` takes the effective settings as deterministic
bytes, so this is what a frame's key is built from.

**Start reading at.** `settings.go`, the whole package.

**Notes.** None found.
