# gadgets/assembly

rg search terms: mechanism, solved mechanism, rigid, attachment, pin,
cylinder role, fit report, FitIssue, local frame, pose, assembly check

**What it is.** Verifies solved mechanisms in their local frame. It
holds the types for attachments, cylinders (with a role such as `Pin`),
a `FitReport` made of `FitIssue`s, and `Rigid`, which tests that a frame
is rigid. It checks fit; it does not make geometry.

**Where it sits.** Used by `manufacture` and `vaults/gadget`. It leans
only on `maths`. Not to be confused with `manufacture`, which builds the
parts it checks.

**Start reading at.** `assembly.go` for the types; `fit.go` for fit
checks; `pose.go`.

**Notes.** None.
