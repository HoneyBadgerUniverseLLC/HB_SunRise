# Security

HB SunRise reads local historical financial archives. It does not require a
network connection, account, or hosted service. The original archive is not
modified.

Report security issues privately to james@amiga-fan.net or through GitHub
private vulnerability reporting if enabled. Do not attach real financial
records to public issues. Use a synthetic or redacted reproduction.

Exports and provenance manifests can contain sensitive information. Keep them
in a private directory. POSIX file modes are restrictive for newly created
exports; Windows access controls depend on the destination filesystem.
Private session mode disables recent-file tracking during that session; it
is not secure erasure.

See [HBSS.md](HBSS.md) and the release qualification record for the scope and
limits of verification. No security certification is claimed.
