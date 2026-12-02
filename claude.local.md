# slayer

hi if you are claude, this file will help you understand what's going on.

if you are not claude (or codex or gemini or hi pleased to meet you), this
might help.

# how slayer is built

- we use [`game`](https://github.com/janearc/game).
  - game has [pretty good docs](https://github.com/janearc/game/blob/main/doc/guide.md),
    you can use `--agent-help`

- slayer is built by jane michelle arc with her agent teams, using claude,
  codex, carrie, and crush. the design philosophy is (these are useful for
  reference)
  - [the bookshelf](https://github.com/janearc/bookshelf)
  - [the linters](https://github.com/janearc/libninja)
  - [the common libs](https://github.com/janearc/puzzlemouth)
  - [comment linter](https://github.com/janearc/okapi)

- slayer is large. it's very large. the general principles are thus:
  - slayer is a ray tracer and render kit
  - it is predominantly built around research and we built this to do
    [astronomy](https://github.com/janearc/nilgai/tree/main/searches).
  - slayer uses [celestial](https://github.com/janearc/celestial) for its
    astronomical computation and [celestial-data](https://github.com/janearc/celestial-data)
    to retrieve e.g., maps and weather and stars data.
  - slayer is very picky about its sources and will probably not run for you
    if you do not download, verify, and extract your sources.
    - this is because slayer wants to have accurate rendering.
    - this sometimes makes it a pain to do silly things.
  - we use additional sets and scenes to force slayer to have more thorough
    maths and physics.
  - slayer has no assets, strictly speaking; everything is parametrically
    generated, meaning slayer is (this is a joke) technically a roguelike.
  - `sets` holds only the goldens, the sets slayer's own tests are pinned
    to. every other set, scene, gadget and locket lives in
    [slayer-sets](https://github.com/janearc/slayer-sets), which slayer
    reads through `SLAYER_SETS`. a new yaml goes there, never into slayer.
  - `manufacture` contains the procedural generators
  - `maths` contains the expected
  - `interfaces` is outputs (text, mp4, gif, etc)
  - `fermat` and `burning-trousers` assess the legitimacy and integrity of the
    application independent of the render engine and test suite
  - there are a few specialized packages
    - `arid` contains all the water related things
    - `titan` contains a recursive terrain generator
    - `ninjafilm` contains everyhing related to cameras, lenses, films
    - `bioforms` is for things that are nominally living
    - `typography` does stuff like huds and graffiti
    - `oakland` is the 'port' between external file formats and slayer's
      internals
  - there are some specialized binaries
    - `ferruccio` is a macos native gui named after a guy that made tractors
    - `grissom` is named for a man who died a hero; it is a data visualizer
    - `azazel` is a render queue manager
    - `slayer` is the actual tracer
    - `slash` is the slayer shell
      - `rash` is the render shell
      - `taxa` is the taxonomy browser

# help

i'm not your mom, but you can email me at `jmich@fastmail.nl` for help or you
can submit a ticket at [the slayer ticket queue](https://github.com/janearc/slayer/issues) and i'll do my best to help.
