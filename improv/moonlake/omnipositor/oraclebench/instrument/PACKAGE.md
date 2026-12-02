# improv/moonlake/omnipositor/oraclebench/instrument

rg search terms: instrument a timed run, Plan, Build, Options, Cleanup,
TimingPath, private temporary directory, timing file, executable and
args and env

**What it is.** `Build` makes a `Plan` to run one executable (an absolute
path) with copies of its args and environment. It makes a private
temporary directory (mode 0700) and picks a timing file path inside it,
without creating the file. `Cleanup` removes both, and refuses a nil plan,
one already cleaned, and paths it did not make.

**Where it sits.** Imported by nothing (measured with `rg`). It imports no
slayer package. Sits under `oraclebench`, which does not import it; the
two look meant to go together, but nothing in the code joins them.

**Start reading at.** `instrument.go`, the whole package.

**Notes.** Unreferenced by any Go file; it plans a run but nothing in
this tree runs one.
