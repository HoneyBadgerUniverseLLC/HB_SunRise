# Snap distribution

Development packages target core24 on AMD64 and ARM64. Strict confinement
uses the GNOME desktop extension for GTK and WebKitGTK 4.1. No network
or network-bind interface is requested.

Desktop: `hb-sunrise`. CLI: `hb-sunrise.cli`.
Normal non-hidden home files are accessible. External drives require
the optional removable-media connection:

    sudo snap connect hb-sunrise:removable-media

Hidden directories and files outside permitted locations may not be
accessible. Copy the source to a normal home folder or connected drive.
Use synthetic or explicitly approved archives for tests.

The Snap packages GitHub workflow builds and smoke-tests both architectures.
It uploads artifacts without publishing. For a local Ubuntu 24.04 build:

    sudo snap install snapcraft --classic
    snapcraft pack --platform arm64
    sudo snap install --dangerous ./hb-sunrise_1.3.0-dev_arm64.snap
    hb-sunrise.cli -version
    hb-sunrise

Confirm graphical startup, archive loading, export, original file hash
preservation, and no network interfaces before publishing.

Register the proposed name with the existing publisher account
(`snapcraft register hb-sunrise`). After qualification and maintainer
approval, upload the tested development snaps to edge:

    snapcraft upload --release=edge ./hb-sunrise_1.3.0-dev_arm64.snap

Repeat for AMD64. A numeric Git release tag triggers a separate build with the tag's version
and stable grade. The workflow never uploads to the Store automatically.
Both architecture artifacts must pass the CLI smoke test and local Store
review checks before they are available for download. Local review is not
a guarantee of acceptance. Publish only the qualified, tested revisions
after approval. Do not promote a development-grade build to stable.
The development build is not a qualified release.


## Store listing

- Name: hb-sunrise
- Title: HB SunRise
- Publisher: Honey Badger Universe LLC (existing publisher account)
- Primary category: Finance, if offered by the Store
- Licence: GPL-3.0-or-later
- Source and support: https://github.com/James-HoneyBadger/HB_SunRise
- Icon: snap/gui/hb-sunrise.svg

Summary: Recover historical Microsoft Money financial records.

Description:

HB SunRise is a free, open-source tool for recovering supported Microsoft
Money (.mny and .mbf) archives without requiring Microsoft Money. It is an
archive recovery and preservation utility, not a replacement for a personal
finance application.

Browse accounts and transactions, inspect recovered records, and export
to CSV, TSV, Excel, JSON, QIF and Honey Ledger CSV. The graphical interface
and command-line tool run locally and do not modify the source archive.

Some older formats, password-protected files, investments and other
records are not supported. Validate recovered totals against known records
before relying on them. No subscriptions, cloud accounts or telemetry.

Screenshots must use synthetic data. Show the archive overview, transaction
browser and export/validation views; do not disclose personal records.

Registration and uploads require the publisher's authenticated Store account:
https://dashboard.snapcraft.io/register-snap/

After the name is approved, use the dashboard to upload the exact tested
artifact for each architecture. Start in edge for development builds.
