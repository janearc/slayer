// Command slash is a small shell for walking a slayer checkout.
//
//	slash [shell] [--dry-run] [--theme NAME]
//	slash colours [--theme NAME]
//
// slash colours prints a sample of each colour the shell highlights with,
// in the theme in force, and exits.
//
// Bare slash at a terminal is slash shell. It opens at the checkout root,
// found by walking up to the directory that holds slayer's go.mod, and
// will not cd above it. Its prompt says where it is and on what branch:
//
//	slash (manufacture rc-v0.1.10) >
//
// On entering a directory it prints the What it is paragraph of that
// directory's PACKAGE.md above the prompt. A directory with Go files and
// no PACKAGE.md says so, so a gap in the docs shows. Beside the shell's
// own commands (ls, cat, grep, head and the rest, run in this process by
// charm.land/turtle) it has:
//
//	what [PATH]       the whole PACKAGE.md of here, or of PATH
//	which-model TERM  the manufactory packages and kinds TERM names
//	which-set TERM    the named scenes, set files and smokes TERM names
//	slayer ARGS...    the checkout's own bin/slayer, from the root
//	pre-flight ARGS... the checkout's Slayer pre-flight verb
//	taxa              enter the taxon view: cd and ls over the manufactory's
//	                  taxa and constructors, ls -l for parameters, ./NAME
//	                  --help, ./NAME --seed N --param value for what a set
//	                  would say to place it; cd .. from its top leaves it
//	taxa NAME ARGS... the same what-if from anywhere, writing only a set
//	                  (and its sketch as comments) to stdout
//	incoming        the upstream, rc-* and recent (incoming-days, default
//	                  7) remote branches HEAD lacks, and whether each
//	                  merges cleanly
//	incoming --all    every remote branch HEAD lacks
//	incoming BRANCH   one branch: its commits and conflicted files
//
// Every few minutes slash runs git fetch in the background and adds to
// the prompt "N behind" (commits the upstream has that HEAD lacks) and
// "M clean to merge", or "stale" when the last fetch failed. It never
// pulls or merges.
//
// Slash shows only what slayer says about itself: PACKAGE.md files, the
// manufactory's kind names, the named scenes, the set files and the
// smokes. It carries no list of its own. When its input is not a terminal
// it prints each prompt and the line it read, so a script leaves a
// transcript that reads as a session.
package main

import (
	"fmt"
	"os"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

// build, built, who and sessions are set by the linker; they say which
// build this is.
var build, built, who, sessions string

var exitProcess = os.Exit

// main runs slash's tool on the command line and exits with its status.
func main() { exitProcess(tool().Run(os.Args[1:], os.Stdout, os.Stderr)) }

// shellPage is the shell verb's page.
const shellPage = `# shell

Opens a shell at the root of the slayer checkout it was started in. The
prompt names the directory and the branch. On entering a directory it
prints that package's PACKAGE.md paragraph, or says there is none.

The commands are the usual ones, run in this process, and what,
which-model, which-set, slayer, pre-flight, incoming and taxa. taxa enters
the taxon view, where cd and ls walk the manufactory's taxa and
constructors, ls -l shows each constructor's parameters, ./NAME --help says
what one takes, and ./NAME --seed N --param value prints the set that would
place it and a sketch of what it makes, drawing nothing. For a small
example draw, run slayer test-slay from the shell.

Every five minutes slash runs git fetch in the background. The prompt then
says "N behind" when the branch's upstream has commits HEAD lacks, "M clean
to merge" for remote branches that would merge into HEAD without conflict,
and "stale" when the last fetch failed or timed out. A remote branch that
is new since the last check is announced once. incoming lists the upstream,
rc-* branches and branches whose tip moved in the last incoming-days days
(default 7, a key in slayer's settings file), not merged into HEAD, with
commits ahead and "merges cleanly" or "conflicts". It ends by saying how
many it left out; incoming --all shows them, and
incoming BRANCH shows one with its commits and conflicted files. Nothing
is pulled, merged or checked out. Several new remote branches are
announced as one line; incoming --all lists them.

At a terminal of 256 colours or more, with NO_COLOR unset, the shell
highlights by role, in the foreground only: the prompt's place, branch,
counts and marker, slash's own status lines and refusals, the folders and
items of ls in a view, and the verdicts of a rash turn. Package notes and
command output stay in the terminal's own ink. slash asks the terminal
once at start-up whether its ground is dark or light; with no answer it
takes dark. --theme chooses roles (the default), plain (no colour),
charmtone-dark or charmtone-light, which paint one ink on one ground. slash
colours prints a sample of each role. Tab completes the first word from
slash's commands and turtle's programs, later words as paths inside the
checkout, and in a view its folders, items and a constructor's --parameters.
--dry-run prints the first notice and prompt and runs nothing.

rash turns words into a slayer set. Piped, it takes a stanza to build the
scene around and leaves it unchanged:

    taxa orca --pose spyhop | rash off svalbard at dawn
    rash "$(taxa orca --pose spyhop)"
    rash a submarine on an arctic sea under a full moon, at 8 knots

Bare, rash opens a prompt (rash (MODEL)> ); an empty line or exit leaves.
A local model writes the set, slayer's reader checks it (a refusal goes
back to the model, three tries at most), and a small preview is drawn
through game lane gpu under SLAYER_RENDERS, shown inline at a kitty or
Ghostty terminal (through tmux passthrough under tmux, with its path), or
as a path when output is not a terminal. What the model could not
express is printed after each draw. The model is crush's: the provider
whose base URL is on 127.0.0.1 or localhost, from crush's configuration,
or from the file named by rash-crush-config in slayer's config. A server
that does not answer is started by the PreModelUse hook that file declares.
`

// themeHelp is the help of the --theme flag of both verbs that take it.
const themeHelp = "theme: roles (default), plain, charmtone-dark or " +
	"charmtone-light"

// tool is slash's tool: the shell verb, run bare at a terminal.
func tool() *pzm.Tool {
	made := pzm.New("slash", "walk a slayer checkout and read what it "+
		"says of itself", pzm.Build(build), pzm.Built(built),
		pzm.Who(who), pzm.Sessions(sessions))
	facts := verb.NewFacts(verb.WritesTree, verb.Changes, verb.ThisMachine,
		verb.Prompt, verb.Light)
	made.Verb("shell", verb.NoShort, "open a shell at the checkout root "+
		"that says what each package is", shellPage, "Example_shell",
		facts, walk, pzm.Value("theme", verb.NoShort, themeHelp))
	reads := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("colours", verb.NoShort, "print a sample of each role's "+
		"colour in the theme in force", coloursPage, "Example_colours",
		reads, showColours, pzm.Value("theme", verb.NoShort, themeHelp))
	made.Bare("shell")
	return made
}

// walk is the shell verb: it finds the checkout and runs the shell in it.
func walk(call pzm.Call) error {
	return walkFrom(call, os.Getwd)
}

// walkFrom is walk with the working directory lookup given, for testing.
func walkFrom(call pzm.Call, directory func() (string, error)) error {
	if len(call.Args()) != nothing {
		return fmt.Errorf("slash: shell takes no arguments")
	}
	start, err := directory()
	if err != nil {
		return err
	}
	root, err := findRoot(start)
	if err != nil {
		return err
	}
	theme, err := namedTheme(call.Value("theme"))
	if err != nil {
		return err
	}
	return keep(call, root, start, theme)
}

// nothing is a count of none.
const nothing = 0
