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

Repeat for AMD64. The official release requires the release version,
stable grade, both builds and approval before promotion to stable.
The development build is not a qualified release.
