package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/set"
	"github.com/janearc/slayer/sets"
	"golang.org/x/term"
	yaml "gopkg.in/yaml.v3"
	"mvdan.cc/sh/v3/interp"
)

// What rash names and keeps.
const (
	rashCommand = "rash"
	// rashAttempts is how many times a refused set is sent back to the
	// model before rash gives up.
	rashAttempts = 3
	rashFolder   = "rash"
	setFileName  = "rash.yaml"
	pictureName  = "rash.png"
	// stillsName is the folder under the renders home that holds stills.
	stillsName = "frames"
	dateLayout = "2006-01-02"
	exitWord   = "exit"
	schemaKey  = "$schema"
	schemaURL  = "https://github.com/janearc/slayer/schemas/" +
		"ecosystem-v2.json"
	folderMode = 0o755
	fileMode   = 0o644
)

// rashReply is the model's answer: a set and what it left out.
type rashReply struct {
	Set    map[string]any `json:"set"`
	Cannot []string       `json:"cannot_express"`
}

// rashSession is one open rash: a model to ask, a drawer to draw with,
// and where the pictures go and are shown.
type rashSession struct {
	model       Modeller
	readier     Readier
	target      rashTarget
	drawer      Drawer
	instruction string
	renders     string
	out         io.Writer
	terminal    bool
	tmux        bool
	now         func() time.Time
}

// refusal is a request the model could not get past the reader in the
// attempts it was given: the last set and the last error.
type refusal struct {
	set string
	err error
}

// Error says the last error the reader gave.
func (given refusal) Error() string {
	return fmt.Sprintf("refused after %d tries: %v", rashAttempts, given.err)
}

// check is the set text and what was left out, when the model's answer is
// a set the reader accepts and that holds the given stanza unchanged.
// Otherwise it is the set text so far and the error to send back.
func (chat rashSession) check(text string, asked request) (string, []string,
	error) {
	answer, found := answerOf(text)
	if !found {
		return text, nil, errors.New("the answer holds no JSON object " +
			"with a set and cannot_express")
	}
	answer.Set[schemaKey] = schemaURL
	raw, err := yaml.Marshal(answer.Set)
	if err != nil {
		return text, nil, err
	}
	if _, err = set.Read(setFileName, raw); err != nil {
		return string(raw), nil, err
	}
	if err = holdsGiven(answer.Set, asked.given); err != nil {
		return string(raw), nil, err
	}
	return string(raw), answer.Cannot, nil
}

// answerOf is the first JSON object in the model's text that holds a
// set: the model may wrap its answer in words or a fence.
func answerOf(text string) (rashReply, bool) {
	for start := 0; start < len(text); start++ {
		if text[start] != '{' {
			continue
		}
		var answer rashReply
		decoder := json.NewDecoder(strings.NewReader(text[start:]))
		if decoder.Decode(&answer) == nil && answer.Set != nil {
			return answer, true
		}
	}
	return rashReply{}, false
}

// ask is the set for a request, going back to the model with the exact
// error each time the reader or the given stanza refuses it, at most
// rashAttempts times. It says each attempt's verdict and how long the
// model took.
func (chat rashSession) ask(ctx context.Context, asked request) (string,
	[]string, error) {
	prompt := requestText(asked)
	var last string
	var problem error
	for attempt := 1; attempt <= rashAttempts; attempt++ {
		began := chat.now()
		text, err := chat.model.Complete(ctx, chat.instruction, prompt)
		if err != nil {
			return "", nil, err
		}
		var cannot []string
		last, cannot, problem = chat.check(text, asked)
		fmt.Fprintf(chat.out, "Attempt %d, the model took %s: %s\n", attempt,
			chat.now().Sub(began).Round(time.Second), verdict(problem))
		if problem == nil {
			return last, cannot, nil
		}
		prompt = retryText(asked, last, problem.Error())
	}
	return "", nil, refusal{set: last, err: problem}
}

// verdict is what the reader said, in a line.
func verdict(problem error) string {
	if problem == nil {
		return "the reader accepted the set"
	}
	return "refused: " + problem.Error()
}

// ready is nil when the model server answers, or when the hooks crush
// declares for this model have brought it up. Hooks run only when the
// server does not answer, in order; the first to fail ends it. With no
// hook, a server that does not answer is said, by its address.
func (chat rashSession) ready(ctx context.Context) error {
	target := chat.target
	if chat.readier.Answers(ctx, target.endpoint) {
		return nil
	}
	if len(target.hooks) == nothing {
		return fmt.Errorf("the model server at %s does not answer, and "+
			"crush declares no PreModelUse hook for %s/%s to start it",
			target.endpoint, target.provider, target.model)
	}
	for _, hook := range target.hooks {
		fmt.Fprintf(chat.out, "Starting the model server: %s\n",
			hook.displayName())
		err := chat.readier.RunHook(ctx, hook.Command, hook.Timeout,
			target.provider, target.model)
		if err != nil {
			return fmt.Errorf("the PreModelUse hook %q failed, so the "+
				"model server at %s is not up: %v", hook.displayName(),
				target.endpoint, err)
		}
	}
	return nil
}

// handle makes one request: it asks, saves the set, draws it, shows the
// picture and says what could not be expressed. A set that is refused is
// printed with the last error, and nothing is drawn.
func (chat rashSession) handle(ctx context.Context, asked request) error {
	if err := chat.ready(ctx); err != nil {
		fmt.Fprintln(chat.out, "rash:", err)
		return err
	}
	text, cannot, err := chat.ask(ctx, asked)
	if given, refused := err.(refusal); refused {
		fmt.Fprintf(chat.out, "%v\nThe last set:\n%s", given, given.set)
		return given
	}
	if err != nil {
		fmt.Fprintln(chat.out, "rash:", err)
		return err
	}
	picture, err := chat.drawn(ctx, text)
	if err != nil {
		fmt.Fprintln(chat.out, "rash:", err)
		return err
	}
	if err = present(chat.out, picture, chat.terminal, chat.tmux); err != nil {
		return err
	}
	chat.say(cannot)
	return nil
}

// drawn saves the set in a new dated folder under the renders home, next
// to the picture it draws, and gives the picture's path.
func (chat rashSession) drawn(ctx context.Context, text string) (string,
	error) {
	frames := filepath.Join(chat.renders, stillsName)
	if err := os.MkdirAll(frames, folderMode); err != nil {
		return "", err
	}
	date := chat.now().Format(dateLayout)
	folder, err := os.MkdirTemp(frames, date+"-"+rashFolder+"-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(folder, setFileName)
	if err = os.WriteFile(path, []byte(text), fileMode); err != nil {
		return "", err
	}
	picture := filepath.Join(folder, pictureName)
	return picture, chat.drawer.Draw(ctx, path, picture)
}

// say prints what the model said it could not express.
func (chat rashSession) say(cannot []string) {
	if len(cannot) == nothing {
		fmt.Fprintln(chat.out, "Nothing was left out.")
		return
	}
	fmt.Fprintln(chat.out, "Could not express:")
	for _, item := range cannot {
		fmt.Fprintln(chat.out, "  -", item)
	}
}

// prompts reads requests under the prompt until an empty line, exit or
// the end of the input. Each line is a request in words.
func (chat rashSession) prompts(ctx context.Context, read reader,
	prompt string) {
	for {
		line, err := read(prompt)
		line = strings.TrimSpace(line)
		if err != nil || line == "" || line == exitWord {
			return
		}
		asked, err := parseRequest([]string{line}, "")
		if err != nil {
			fmt.Fprintln(chat.out, err)
			continue
		}
		_ = chat.handle(ctx, asked)
	}
}

// rash is the command: with words (and a stanza piped in) it makes one
// request and returns; bare, it opens the rash prompt.
func (inside *shell) rash(ctx context.Context, here interp.HandlerContext,
	args []string) error {
	if hasScene(args) {
		return inside.rashScene(ctx, here, args)
	}
	chat, name, err := inside.openRash(here)
	if err != nil {
		return fail(here, err.Error())
	}
	if len(args) == nothing {
		chat.prompts(ctx, inside.read,
			inside.paint.plain("rash ("+name+")> "))
		return nil
	}
	asked, err := parseRequest(args, pipedText(here.Stdin))
	if err != nil {
		return fail(here, err.Error())
	}
	if chat.handle(ctx, asked) != nil {
		return interp.ExitStatus(statusFailed)
	}
	return nil
}

// pipedText is what was piped to the command, and nothing when its input
// is absent or a terminal.
func pipedText(in io.Reader) string {
	file, isFile := in.(*os.File)
	if in == nil || isFile && term.IsTerminal(int(file.Fd())) {
		return ""
	}
	raw, _ := io.ReadAll(in)
	return string(raw)
}

// openRash is a session for the checkout, the model it asks, from crush's
// configuration, a local provider only.
func (inside *shell) openRash(here interp.HandlerContext) (rashSession,
	string, error) {
	target, err := crushTarget(here.Dir)
	if err != nil {
		return rashSession{}, "", err
	}
	schema, err := loadSchema(inside.root)
	if err != nil {
		return rashSession{}, "", err
	}
	renders := os.Getenv("SLAYER_RENDERS")
	if renders == "" {
		return rashSession{}, "", fmt.Errorf("rash: SLAYER_RENDERS is not " +
			"set; it is where the previews go")
	}
	binary := filepath.Join(inside.root, "bin", slayerCommand)
	if _, err = os.Stat(binary); err != nil {
		return rashSession{}, "", fmt.Errorf("rash: %s", notBuilt)
	}
	instruction := instructionFor(schema, manufacture.KindNames(),
		string(sets.ClayBall()))
	output, isFile := here.Stdout.(*os.File)
	return rashSession{model: newModeller(target), target: target,
		readier: localReadier{directory: here.Dir},
		drawer:  laneDrawer{root: inside.root}, instruction: instruction,
		renders: renders, out: here.Stdout, now: time.Now,
		terminal: isFile && term.IsTerminal(int(output.Fd())),
		tmux:     os.Getenv("TMUX") != ""}, target.model, nil
}
