// The rash loop command: rash --scene FILE [--replay FILE] [WORDS...].
//
// It edits a set file by turns. A copy of the scene goes into a new
// session folder under the renders home, and each turn asks the model
// (a replay file, or else a configured checkpoint) for one small edit of
// that copy, checks it, and draws the result.
//
// With WORDS it takes one turn and returns; without, it opens a prompt,
// where keep, undo, redo, show and log are the session's own words and
// anything else is a request. The first-cut rash, with no --scene, is in
// rash.go and is not touched by this.

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/janearc/slayer/rash/bench"
	"github.com/janearc/slayer/rash/check"
	"github.com/janearc/slayer/rash/edits"
	"github.com/janearc/slayer/rash/setdoc"
	"github.com/janearc/slayer/slayerconfig"
	"golang.org/x/term"
	"mvdan.cc/sh/v3/interp"
)

// The options of the loop command, and the words typed at its prompt.
const (
	sceneOption  = "--scene"
	replayOption = "--replay"
	keepWord     = "keep"
	undoWord     = "undo"
	redoWord     = "redo"
	showWord     = "show"
	logWord      = "log"
)

// The files a session keeps beside the scene, and the pictures it draws.
const (
	// candidateFile is the scene a check is being run on, written by the
	// assessor before slayer reads it.
	candidateFile = "candidate.set.yaml"
	// turnPicture is the picture of the scene a turn gave or gave back.
	turnPicture = "turn-%d.png"
	// beforePicture is the picture of the scene as it was before a turn
	// that was undone.
	beforePicture = "before-%d.png"
	// showPicture is the picture the show word draws, counted from 1.
	showPicture = "show-%d.png"
	// sceneName is the name the scene is read under.
	sceneName = edits.SceneFile
)

// What a turn and a session word print. The indent sets a line under
// the turn's heading.
const (
	indent     = "   "
	handEdited = indent + "the scene file was edited by hand; taken as " +
		"the scene in hand"
	notEdited   = indent + "no edit; the scene is unchanged"
	keptLine    = indent + "kept turn %d"
	undoneLine  = indent + "undid turn %d; the scene is as it was before it"
	redoneLine  = indent + "turn %d is back"
	headingLine = "%d  %s, %s, %s, %.1fs"
	logLine     = "%d  %-4s  %s"
	noRenders   = "rash: SLAYER_RENDERS is not set; it is where the " +
		"previews go"
	noScene = "rash: --scene needs a set file"
)

// loopOptions is what the command line of the loop said.
type loopOptions struct {
	scene  string
	replay string
	words  string
}

// loopInputs is the scene, read and parsed, and what answers the turns.
type loopInputs struct {
	document *setdoc.Document
	answerer *answerer
}

// benchAssessor is the check.Assessor that has slayer assess a scene: it
// writes the scene into the session folder, through the store, and asks
// the bench about that file.
type benchAssessor struct {
	ctx       context.Context
	store     edits.Store
	workbench Bench
	folder    string
}

// loopScreen is where a loop prints: the writer, whether it is a
// terminal and whether that is under tmux, the style of its prompt, and
// the painter of a turn's verdicts, which paints nothing when the loop's
// output is not the shell's own.
type loopScreen struct {
	out      io.Writer
	terminal bool
	tmux     bool
	styled   func(string) string
	paint    painter
}

// rashLoop is one open loop: a session, the bench that draws for it, the
// folder the session lives in and the screen it prints to.
type rashLoop struct {
	loopScreen
	session   *edits.Session
	workbench Bench
	folder    string
	contract  string
	standing  string
	shows     int
}

// hasScene says whether args ask for the loop, by naming a scene.
func hasScene(args []string) bool {
	return slices.Contains(args, sceneOption)
}

// optionValue is the value of the option that opens rest. It refuses an
// option with nothing after it, or an empty value.
func optionValue(rest []string) (string, error) {
	if len(rest) < 2 || rest[1] == "" {
		return "", fmt.Errorf("rash: %s needs a file", rest[0])
	}
	return rest[1], nil
}

// parseLoopOptions reads the options that open args, in either order,
// and takes what follows them as the words of one turn. It refuses an
// option with no value and a command line that names no scene.
func parseLoopOptions(args []string) (*loopOptions, error) {
	options := &loopOptions{}
	targets := map[string]*string{sceneOption: &options.scene,
		replayOption: &options.replay}
	rest := args
	for len(rest) > nothing {
		target, isOption := targets[rest[nothing]]
		if !isOption {
			break
		}
		value, err := optionValue(rest)
		if err != nil {
			return nil, err
		}
		*target, rest = value, rest[2:]
	}
	options.words = strings.Join(rest, " ")
	if options.scene == "" {
		return nil, fmt.Errorf(noScene)
	}
	return options, nil
}

// readInputs reads the scene, chooses what answers the turns (the replay
// file when one is named, else a configured checkpoint, see
// chooseAnswerer) and parses the scene. The settings are the ones the
// start-up read once. A relative name is taken from dir, the shell's own
// place. It refuses a file that will not read, no answerer, and text
// that is not a scene or not a replay.
func readInputs(dir string, options *loopOptions,
	settings slayerconfig.Settings, tools loopTools) (*loopInputs, error) {
	scene, err := os.ReadFile(absolute(dir, options.scene))
	if err != nil {
		return nil, fmt.Errorf("rash: the scene file will not read: %w", err)
	}
	chosen, err := chooseAnswerer(dir, options.replay, settings, tools)
	if err != nil {
		return nil, err
	}
	document, err := setdoc.NewDocument(sceneName, scene)
	if err != nil {
		return nil, err
	}
	return &loopInputs{document: document, answerer: chosen}, nil
}

// ownerName is the team as a part of a folder's name: lower case, with
// each character that is not a letter a to z, a digit or a hyphen made a
// hyphen.
func ownerName(team string) string {
	return strings.Map(func(letter rune) rune {
		switch {
		case letter >= 'a' && letter <= 'z', letter >= '0' && letter <= '9',
			letter == '-':
			return letter
		}
		return '-'
	}, strings.ToLower(team))
}

// folderPrefix is the start of a session folder's name: DATE-OWNER-rash-,
// or DATE-rash- when there is no team.
func folderPrefix(date, team string) string {
	if team == "" {
		return date + "-" + rashFolder + "-"
	}
	return date + "-" + ownerName(team) + "-" + rashFolder + "-"
}

// newSessionFolder makes a new dated folder for a session under the
// stills of the renders home, named for the team when there is one,
// private to its owner (MkdirTemp gives it mode 0700), and gives its
// path.
func newSessionFolder(renders, team string, now func() time.Time) (string,
	error) {
	frames := filepath.Join(renders, stillsName)
	if err := os.MkdirAll(frames, folderMode); err != nil {
		return "", fmt.Errorf("rash: the stills folder could not be "+
			"made: %w", err)
	}
	made, err := os.MkdirTemp(frames, folderPrefix(
		now().Format(dateLayout), team))
	if err != nil {
		return "", fmt.Errorf("rash: the session folder could not be "+
			"made: %w", err)
	}
	return made, nil
}

// Assess writes the scene to the candidate file in the session folder
// and has the bench assess that file.
func (assessor benchAssessor) Assess(document *setdoc.Document) error {
	err := assessor.store.Write(candidateFile, document.Bytes())
	if err != nil {
		return err
	}
	return assessor.workbench.Assess(assessor.ctx,
		filepath.Join(assessor.folder, candidateFile))
}

// newRashLoop is the loop over inputs, kept in folder, printing to screen,
// with the bench to assess and draw by and the reader to check a scene
// reads by. Its contract is loopContract.
func newRashLoop(ctx context.Context, workbench Bench, reader check.Reader,
	inputs *loopInputs, folder string, screen loopScreen) (*rashLoop,
	error) {
	store, err := edits.NewFolder(folder)
	if err != nil {
		return nil, err
	}
	checker, err := check.NewChecker(reader,
		benchAssessor{ctx: ctx, store: store, workbench: workbench,
			folder: folder})
	if err != nil {
		return nil, err
	}
	agreement := loopContract()
	session, err := edits.NewSession(store, inputs.document, agreement,
		inputs.answerer.source, checker, time.Now)
	if err != nil {
		return nil, err
	}
	return &rashLoop{loopScreen: screen, session: session,
		workbench: workbench, folder: folder, contract: agreement.Name(),
		standing: inputs.answerer.standing}, nil
}

// atTerminal says whether out is a terminal.
func atTerminal(out io.Writer) bool {
	file, isFile := out.(*os.File)
	return isFile && term.IsTerminal(int(file.Fd()))
}

// rendersAndBench is the renders home and the slayer built in the
// checkout at root. It refuses when SLAYER_RENDERS is not set and when
// the checkout is not built.
func rendersAndBench(root string) (string, *bench.Slayer, error) {
	renders := os.Getenv("SLAYER_RENDERS")
	if renders == "" {
		return "", nil, fmt.Errorf(noRenders)
	}
	slayer, err := bench.NewSlayer(root, bench.NewExecRunner())
	if err != nil {
		return "", nil, fmt.Errorf("rash: %w", err)
	}
	return renders, slayer, nil
}

// openLoop makes the loop for the options: it reads the settings once,
// then the inputs, finds the renders home and the checkout's slayer, and
// makes the session folder. It prints to the command's standard output.
func (inside *shell) openLoop(ctx context.Context,
	here interp.HandlerContext, options *loopOptions) (*rashLoop, error) {
	settings, _, err := slayerconfig.Read()
	if err != nil {
		return nil, err
	}
	inputs, err := readInputs(here.Dir, options, settings, inside.tools)
	if err != nil {
		return nil, err
	}
	renders, slayer, err := rendersAndBench(inside.root)
	if err != nil {
		return nil, err
	}
	folder, err := newSessionFolder(renders, settings.Team, time.Now)
	if err != nil {
		return nil, err
	}
	screen := loopScreen{out: here.Stdout, terminal: atTerminal(here.Stdout),
		tmux: os.Getenv("TMUX") != "", styled: inside.paint.plain,
		paint: inside.painterFor(here.Stdout)}
	return newRashLoop(ctx, slayer, check.NewSetReader(), inputs, folder,
		screen)
}

// rashScene is the loop command. With words it takes one turn and
// returns, failing when the turn was neither applied nor declined; with
// none it opens the prompt.
func (inside *shell) rashScene(ctx context.Context,
	here interp.HandlerContext, args []string) error {
	options, err := parseLoopOptions(args)
	if err != nil {
		return fail(here, err.Error())
	}
	loop, err := inside.openLoop(ctx, here, options)
	if err != nil {
		return fail(here, err.Error())
	}
	if options.words == "" {
		loop.prompts(ctx, inside.read)
		return nil
	}
	turn, err := loop.turn(ctx, options.words)
	if err != nil {
		return fail(here, err.Error())
	}
	if !turn.Declined() && !turn.Applied() {
		return interp.ExitStatus(statusFailed)
	}
	return nil
}

// turn takes one turn on words and prints it. A scene file a person
// edited is taken first, and said. It gives the turn, or the refusal of
// a turn that could not be taken.
func (loop *rashLoop) turn(ctx context.Context,
	words string) (*edits.Turn, error) {
	edited, err := loop.session.Refresh()
	if err != nil {
		return nil, err
	}
	if edited {
		fmt.Fprintln(loop.out, handEdited)
	}
	turn, err := loop.session.Ask(ctx, words)
	if err != nil {
		return nil, err
	}
	loop.heading(turn)
	loop.outcome(ctx, turn)
	return turn, nil
}

// heading prints the three lines every turn prints: its number, the
// contract, the checkpoint that answered, its standing and the seconds
// it took, then what the turn did and what the checks said.
func (loop *rashLoop) heading(turn *edits.Turn) {
	fmt.Fprintf(loop.out, headingLine+"\n", turn.Number(), loop.contract,
		turn.Checkpoint(), loop.standing, turn.Elapsed().Seconds())
	fmt.Fprintln(loop.out, indent+turn.Line())
	fmt.Fprintln(loop.out, loop.paint.verdicts(indent+turn.Report().Line()))
}

// outcome prints what a turn came to after its heading: the picture of
// an applied turn, and the word that nothing changed for a declined one.
// A turn that did not apply prints nothing more.
func (loop *rashLoop) outcome(ctx context.Context, turn *edits.Turn) {
	switch {
	case turn.Declined():
		fmt.Fprintln(loop.out, notEdited)
	case turn.Applied():
		loop.draw(ctx, fmt.Sprintf(turnPicture, turn.Number()))
	}
}

// draw draws the scene in hand into the named picture in the session
// folder and shows it. A refusal is printed; the scene is no less good
// for a picture that is missing.
func (loop *rashLoop) draw(ctx context.Context, name string) {
	picture := filepath.Join(loop.folder, name)
	err := loop.workbench.Draw(ctx, filepath.Join(loop.folder,
		edits.SceneFile), picture, previewSizeFor(loop.session.Document()))
	if err == nil {
		err = present(loop.out, picture, loop.terminal, loop.tmux)
	}
	if err != nil {
		fmt.Fprintln(loop.out, err)
	}
}

// moved runs act, which changes the word of one turn, and gives the
// number of the turn it changed.
func (loop *rashLoop) moved(act func() error) (int, error) {
	turns := loop.session.Turns()
	before := make([]edits.Word, len(turns))
	for i, turn := range turns {
		before[i] = turn.Word()
	}
	if err := act(); err != nil {
		return nothing, err
	}
	var changed int
	for i, turn := range turns {
		if turn.Word() != before[i] {
			changed = turn.Number()
		}
	}
	return changed, nil
}

// told prints the refusal in err, or else the line made of format and
// number. It says whether there was no refusal.
func (loop *rashLoop) told(err error, format string, number int) bool {
	if err != nil {
		fmt.Fprintln(loop.out, err)
		return false
	}
	fmt.Fprintf(loop.out, format+"\n", number)
	return true
}

// keep records the person's yes and says which turn it was for.
func (loop *rashLoop) keep() {
	number, err := loop.moved(loop.session.Keep)
	loop.told(err, keptLine, number)
}

// undo takes the newest turn back, and draws the scene it leaves.
func (loop *rashLoop) undo(ctx context.Context) {
	number, err := loop.moved(loop.session.Undo)
	if loop.told(err, undoneLine, number) {
		loop.draw(ctx, fmt.Sprintf(beforePicture, number))
	}
}

// redo brings the turn undo took back, and draws the scene it gives.
func (loop *rashLoop) redo(ctx context.Context) {
	number, err := loop.moved(loop.session.Redo)
	if loop.told(err, redoneLine, number) {
		loop.draw(ctx, fmt.Sprintf(turnPicture, number))
	}
}

// show prints where the scene file is, and draws the scene in hand.
func (loop *rashLoop) show(ctx context.Context) {
	fmt.Fprintln(loop.out, filepath.Join(loop.folder, edits.SceneFile))
	loop.shows++
	loop.draw(ctx, fmt.Sprintf(showPicture, loop.shows))
}

// history prints one line for each turn: its number, the word said of
// it, and what it did.
func (loop *rashLoop) history() {
	for _, turn := range loop.session.Turns() {
		fmt.Fprintf(loop.out, logLine+"\n", turn.Number(), turn.Word(),
			turn.Line())
	}
}

// ask takes a turn on a line typed at the prompt, and prints the refusal
// of one that could not be taken.
func (loop *rashLoop) ask(ctx context.Context, line string) {
	if _, err := loop.turn(ctx, line); err != nil {
		fmt.Fprintln(loop.out, err)
	}
}

// command does what one line typed at the prompt says: a word of the
// session's own, or else words for a turn.
func (loop *rashLoop) command(ctx context.Context, line string) {
	switch line {
	case keepWord:
		loop.keep()
	case undoWord:
		loop.undo(ctx)
	case redoWord:
		loop.redo(ctx)
	case showWord:
		loop.show(ctx)
	case logWord:
		loop.history()
	default:
		loop.ask(ctx, line)
	}
}

// prompt is "rash> " until a turn has been taken and "rash (CONTRACT)> "
// after it, in the shell's style.
func (loop *rashLoop) prompt() string {
	if len(loop.session.Turns()) == nothing {
		return loop.styled("rash> ")
	}
	return loop.styled("rash (" + loop.contract + ")> ")
}

// prompts reads lines under the prompt and does what each says, until an
// empty line, exit or the end of the input.
func (loop *rashLoop) prompts(ctx context.Context, read reader) {
	for {
		line, err := read(loop.prompt())
		line = strings.TrimSpace(line)
		if err != nil || line == "" || line == exitWord {
			return
		}
		loop.command(ctx, line)
	}
}
