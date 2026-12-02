# improv/moonlake/omnipositor/encoder

rg search terms: HEVC encoder, ffmpeg pipe, VideoToolbox, hvc1 tag, BT.709,
stream rgba frames, Encoder, New, Config, Stats, MaxFrames, MaxPixels,
finalization timeout

**What it is.** Streams top-down RGBA frames to a caller-chosen ffmpeg
executable and asks for VideoToolbox HEVC Main with an hvc1 tag, BT.709
metadata and TV range. It does not mux audio. Frame count and size are
checked against `MaxFrames` and `MaxPixels` first.

**Where it sits.** Imported by `omnipositor/cmd/omnipositor`. It imports no
slayer package. Not to be confused with `interfaces/movie`, the general
film writer.

**Start reading at.** `README.md` for the limits; `encoder.go`.

**Notes.** Its README records that the specification's claim of three
24-frame GOPs in 72 frames conflicts with its 48-frame GOP requirement.
