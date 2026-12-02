# manufacture/animals/vertebrates/mammals

rg search terms: mammal, AxialHold, Hermite, Span, axial bone binding, spine skin binding, shared mammal construction, cubic hermite

**What it is.** Two small helpers shared by mammal makers: `AxialHold`,
which gives the bones that carry a point along the spine and their
shares (from a list of `Span`), and `Hermite`, a cubic Hermite
interpolation. About 45 lines in two files.

**Where it sits.** Imported by `manufacture`, `mammals/pinnipeds` and
`mammals/whales`. It leans on `bioforms/skeleton`. Not to be confused
with `bioforms/skeleton`, which owns the bones; this only reads
`skeleton.Influence`.

**Start reading at.** `binding.go` for `AxialHold`; `hermite.go`.

**Notes.** The primates package does not use it (not in its import
list).
