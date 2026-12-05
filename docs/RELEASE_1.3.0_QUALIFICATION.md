# 1.3.0 qualification

Candidate branch: refinement/1.3.0. This is an engineering checkpoint,
not a release approval or HBSS certification.

## Changes

- Bound source reads to regular files and a configurable maximum of 512 MiB.
- Create new CLI export directories and files with restrictive POSIX modes.
  Windows access controls depend on the destination filesystem.
- Preserve the original signed Money value (1/10000 currency units) and
  transaction handle in provenance sidecars. Normalized exports retain their
  existing two-decimal format. Sidecars are sensitive and remain local.
- Refuse ambiguous transfer matches, including multiple outgoing transactions
  claiming a single receiving row. Unique heuristic matches are not proof of
  an exact relationship; compatibility exports can still substitute amounts.
- Use decimal integer strings across the desktop monetary bridge and exact
  integer arithmetic for ledger and per-currency category/payee totals.
  Charting is disabled where precision cannot be represented safely.
- Serialize desktop session operations and protect cancellation/recent state.
- Add optional CLI manifests and desktop manifests, filtered CSV/TSV/JSON
  export, private sessions, persistent text-size settings and muted-light theme.
- Add desktop race tests to CI and macOS UniformTypeIdentifiers linkage.

## Local evidence (Apple silicon, December 4, 2026)

- Root Go tests with race detector and go vet: passed.
- Desktop Go tests with race detector and go vet: passed.
- TypeScript compilation and Vite production build: passed.
- Frontend regression tests: passed (8 tests).
- Offline source check and Git whitespace check: passed.
- Native arm64 production executable: built successfully.
- Maintainer confirmed initial macOS desktop startup and operation; full
  workflow and real-file qualification remain outstanding.
- Echo indirect dependency updated from 4.16.1 to 4.16.3; desktop race tests
  and vet passed afterward. One advisory identifies this as the patched
  version; the other lists no patched version despite a vulnerable range
  ending at 4.16.2. Recheck advisory status before release.
- Snapcraft build and review checks configured for AMD64 and ARM64.
  Installed graphical behavior has not yet been qualified.

## Release gates

- GitHub CI and packaged platform builds must pass on the candidate commit.
- Run the local real-file tests with an explicitly selected private .mny
  archive. No fixture was configured in the development checkout. Compare
  extracted counts, currency totals, known transactions and skipped records
  against reference data obtained from Microsoft Money. Test an .mbf backup
  of the same archive where available. Do not upload financial records.
- Visually accept the desktop at each text-size setting; exercise import,
  cancellation, export, filtered export and private session on actual hardware.
- Maintainer approval before tagging and publishing.

Still unsupported: older 2048-byte Money formats, password-protected files,
investment holdings, reconciliation/opening balances and some other Money
tables. Native builds and synthetic tests do not establish recovery coverage
for every historical file. Source-level offline checks are not a runtime
network audit.
