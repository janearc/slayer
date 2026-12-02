# azazel/internal/locking

rg search terms: file lock, nonblocking lock, flock, held busy failed, transaction lock, release lock, borrow a file, exclusive lock

**What it is.** A nonblocking exclusive lock on a file handle the caller already owns. It answers held, busy or failed, keeps the refusal cause, and can release the lock while leaving the file open. A zero result is unknown and never grants permission to start work.

**Where it sits.** Darwin only: both source files are `_darwin.go`. Nothing imports it (rg for the import path across the clone found none). `azazel/internal/budget` has its own `transaction_darwin.go`; whether it was meant to use this package is unclear.

**Start reading at.** `README.md` for the contract; `local_darwin.go` for the lock; `release_darwin.go` for release.

**Notes.** Imported by nothing, and has no source file on other platforms. Possibly dead or not yet wired in. Tests use real files, with fixtures in `testdata/locking.yaml`.
