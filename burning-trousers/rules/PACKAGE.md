# burning-trousers/rules

rg search terms: harness rules, independence, exported doors only, no commit
changes harness and judged code, harness-read note, signed commit, git log
check, INSIDE.md, mechanical commits

**What it is.** Tests that hold the harness to two of its rules: it
reaches slayer only through slayer's exported doors, and no commit
changes the harness and what the harness judges together. A commit
outside both is cleared only by a `harness-read:` note on a line of its
own, with a good git signature from the maintainer's key. The third rule
(the harness works out every answer itself) is in `INSIDE.md`.

**Where it sits.** Test-only: `rules_test.go` and `signed_test.go`, no
other Go; nothing imports it. It reads the harness tree and the git
history from the integration commit forward, so it fails if that history
is rebased.

**Start reading at.** `../INSIDE.md` for the three rules; `rules_test.go`
for the lists of cleared commits; `signed_test.go` for the signature cases.

**Notes.** Test-only, so `go doc` prints no package doc; it is not dead.
