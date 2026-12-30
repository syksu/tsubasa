# Changelog

This repository is a self-maintained Linux amd64 fork of
[AFK-in-RL/tsubasa](https://github.com/AFK-in-RL/tsubasa). It uses
[semantic versions](https://semver.org) of its own, starting at 1.0.0;
the upstream history is kept at the upstream repository. `-version` prints
both this release and the wire protocol version.

## 1.1.0 — 2026-12-30

- Rebased onto upstream AFK-in-RL/tsubasa **313.90** (wire generation 313;
  upstream states compatibility with 310, 312 and 313 peers).
- Brings in upstream security and reliability fixes through 313.90, including
  the authenticated server-crash fixes, the unauthenticated handshake-memory
  DoS fixes, and the Linux nftables mitigation for CVE-2026-157840.
- Brings in upstream performance and session improvements (mesh networking,
  live server upgrade, long-lived sessions, stream/FEC/crypto optimizations,
  and Linux routing/gateway fixes).
- Kept the self-maintained module path `github.com/syksu/tsubasa`, Linux amd64
  build target and packaging, and removed non-Linux platform source, packaging
  templates, images and contributor/security docs.

## 1.0.0 — 2026-12-27

First self-maintained release.

- Based on upstream tsubasa 312.25 and the commits that followed it.
- Linux amd64 only: removed Windows, macOS, FreeBSD and non-amd64 code, and
  the purego fallback; build, CI and documentation narrowed to match.
- Removed unused packaging templates, images, and contributor/security docs.
- Module path and links moved to github.com/syksu/tsubasa; repository history
  restarted from this snapshot and versioning restarted at v1.0.0.
