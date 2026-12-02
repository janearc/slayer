package main

import (
	"fmt"
	"strings"
)

// rulesText is what the model is told it is doing and what slayer can
// and cannot draw.
const rulesText = `You write slayer scene sets. A set is a YAML document, given here as
JSON, that slayer reads and draws as one still picture.

Answer with one JSON object and nothing outside it, of two keys: "set",
the scene set, and "cannot_express", a list of plain sentences naming each thing in the
request that the set cannot say. Slayer draws one still. A thing moves
only through a wake (below); a thing cannot follow a path, a person cannot
be posed, and sound is not drawn. Name what you leave out; do not leave
the list empty to look complete, and do not list what you did express.

Use the manufactory's kinds for things, by these names only, under
scene.set.things, each with a "kind", a "seed" and a "position" (east,
north and up, each {value, unit: m}). A set needs a name, a film, a
camera (scene.cameras, each with a location and an orientation) and light.

Speed is not motion here. A speed decides the wake. A craft on the sea
makes a wake in scene.world.ocean.surface-wake, which takes origin,
heading (clockwise from north, in rad), speed (in m/s), amplitude,
half-width, length, wavelength and foam. Say speeds in m/s: one knot is
0.5144 m/s. When the request gives a speed, put it in the wake's speed,
and set the wake's amplitude, length and foam by the example below, which
is a craft at 15 m/s. Do not list a speed as something you could not say.
`

// wakeExample is a wake block of a recorded set, for a craft at 15 m/s.
const wakeExample = `ocean:
  material: seawater
  middle: [-1500, 0, 0]
  extent: {value: 512, unit: m}
  samples: 257
  motion: scene-clock
  sea:
    wind: {value: 7, unit: m/s}
    fetch: {value: 50000, unit: m}
    depth: {value: 0, unit: m}
    toward: {value: 0, unit: rad}
  seed: 7
  time: {value: 0, unit: s}
  surface-wake:
    origin: [-1545.9, 0.26, 0]
    heading: {value: 1.5708, unit: rad}
    speed: {value: 15, unit: m/s}
    amplitude: {value: 0.4, unit: m}
    half-width: {value: 30, unit: m}
    length: {value: 90, unit: m}
    wavelength: {value: 24, unit: m}
    add-to-spectral-shading: true
    foam:
      coverage: 0.75
      band: 0.2
      reflectance: [0.9, 0.92, 0.94]
      satin: 0.8
      pattern-wavelength: {value: 1, unit: m}
      width-scale: 0.35
`

// thingExample is a manufactured craft placed in a set.
const thingExample = `things:
  alfa:
    kind: alfa-hero
    seed: 1
    position:
      east: {value: -1500, unit: m}
      north: {value: 0, unit: m}
      up: {value: -6.24, unit: m}
    heading: {value: 90, unit: deg}
`

// instructionFor is the instruction a model is given: what it is doing,
// the schema it is held to, the manufactory's kinds, and examples: a
// small whole set and two pieces of a recorded one.
func instructionFor(schema []byte, kinds []string, golden string) string {
	return strings.Join([]string{
		rulesText,
		"The schema of your answer:\n" + string(schema),
		"The manufactory's kinds: " + strings.Join(kinds, ", "),
		"A whole set, a clay ball (draws in a second):\n" + golden,
		"A manufactured craft placed in a set:\n" + thingExample,
		"The ocean of a set, with a wake for a craft at 15 m/s, to go " +
			"under scene.world:\n" + wakeExample,
	}, "\n\n")
}

// requestText is what one request says to the model: the words, and the
// stanza the scene is to be built around and left unchanged.
func requestText(asked request) string {
	text := "Request: " + asked.words
	if asked.words == "" {
		text = "Request: build a scene around the given thing."
	}
	if asked.given != nil {
		text += "\n\nGiven thing. Build the scene around it (water, " +
			"light, camera, setting), put it in the set exactly as " +
			"given, and do not change it:\n" + rendered(asked.given)
	}
	return text
}

// retryText is the request again, with the set the model gave and the
// exact error that refused it.
func retryText(asked request, last, problem string) string {
	return fmt.Sprintf("%s\n\nYour last set was:\n%s\n\nIt was refused "+
		"with this error, exactly:\n%s\n\nAnswer again with one corrected "+
		"set.", requestText(asked), last, problem)
}
