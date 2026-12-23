![HB SunRise](hb-classic-banner.svg)

# HB SunRise

Recover and inspect historical Microsoft Money data with the free, open-source HB SunRise standard edition for Windows, macOS and Linux.

## What it does

- Open supported `.mny` data files and `.mbf` backups without modifying the original file.
- Browse recovered accounts and transactions; review validation findings, excluded source rows by structured reason and extraction diagnostics.
- Export to six frozen formats: CSV, TSV, Farthing Register-ready CSV (Honey Ledger-compatible), Excel (.xlsx), JSON and QIF. Reports keep recovered source values, heuristic transfer-receiving matches and calculated per-currency totals distinct; no exchange rates are inferred.
- Write a private provenance sidecar with source/export SHA-256, skipped reasons, decoder counts and transfer-match status.
- Process files locally, offline, without accounts, telemetry or cloud uploads.
- Use the desktop application or the command-line interface for scripted and interactive extraction.

Not every Microsoft Money file, password or record type can be recovered. HB SunRise is an independent project, not affiliated with or endorsed by Microsoft.

## Downloads

[Download the standard edition from GitHub Releases](https://github.com/HoneyBadgerUniverseLLC/HB_SunRise/releases/latest).

The free GPL-licensed GitHub edition and the separate Mac App Store distribution are distinct editions. This repository and its releases document the standard cross-platform application; App Store availability is managed separately.

## Development and license

This repository is the authoritative SunRise development source. [Farthing Register](https://github.com/HoneyBadgerUniverseLLC/Farthing_Register/tree/main/apps/sunrise) incorporates a synchronized copy. All functional changes start here, and the shared Money decoder must remain synchronized.

[Building from source](docs/BUILDING_HB_SUNRISE.md) | [Money file format](docs/MONEY_FILE_FORMAT.md) | [Shared decoder maintenance](docs/MONEY_ENGINE_PARITY.md) | [GPL-3.0-or-later](LICENSE) | [Attribution](NOTICE-HB.md) | [Third-party runtime notices](THIRD-PARTY-NOTICES.txt)
