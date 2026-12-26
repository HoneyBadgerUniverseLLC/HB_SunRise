# Security

HB SunRise reads local historical financial archives. It does not require a
network connection, account, or hosted service. The original archive is not
modified.

Report security issues privately to james@honeybadgeruniverse.com or through GitHub
private vulnerability reporting if enabled. Do not attach real financial
records to public issues. Use a synthetic or redacted reproduction.

Exports and provenance manifests can contain sensitive information. Keep them
in a private directory. POSIX file modes are restrictive for newly created
exports; Windows access controls depend on the destination filesystem.
Private session mode disables recent-file tracking during that session; it
is not secure erasure.

See [HBSS.md](HBSS.md) and the release qualification record for the scope and
limits of verification. No security certification is claimed.

## Maintenance and reporting policy


This is an independently maintained hobby project. Security reports are
welcome; there is no commercial support agreement or guaranteed response time.

## Reporting

Use GitHub's Security tab → Report a vulnerability to report privately.
Please describe the affected version, impact, reproduction steps and any
workaround. Do not publish credentials, personal records, exploit details
or sensitive logs in public issues. Use synthetic examples where possible.

## Supported versions

Review and fixes focus on the current development branch and latest
maintained release, if any. Older releases are not guaranteed security
updates. Consult the project documentation for verified platforms and limits.

The [Honey Badger Universe security standard](https://github.com/James-HoneyBadger/James-HoneyBadger/blob/main/SECURITY-STANDARD.md)
is the engineering baseline, not a security certification. Project-specific
protections take precedence.
