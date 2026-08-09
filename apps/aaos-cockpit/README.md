# AegisTrust AAOS cockpit

This Android Studio project is a read-only presentation client for Gateway V2.
It calls `/api/v2/gateway/presentation/snapshot` and never calls Cloud Authority,
Simulator, or a write endpoint. It does not store Cloud tokens, CEKs, or Gateway
private keys. Driving restrictions and terminal status are computed from the
Gateway snapshot contract; the client does not infer success from a local file.

The repository currently has Android SDK platform files but no checked-in Gradle
wrapper or network access to resolve Gradle plugins. The verification script
therefore runs the Go presentation contract and source guards, and records the
Android assemble/lint step as `SKIPPED_EXTERNAL_DEPENDENCY` until a pinned wrapper
is supplied by the build environment.
