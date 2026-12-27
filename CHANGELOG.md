# Changelog

This repository is a self-maintained Linux amd64 fork of
[AFK-in-RL/tsubasa](https://github.com/AFK-in-RL/tsubasa), based on upstream
312.25 and the fixes after it. It uses [semantic versions](https://semver.org)
of its own, starting at 1.0.0; the upstream history is kept at the upstream
repository. `-version` prints both this release and the wire protocol version.

## 1.0.0 — 2026-12-27

First self-maintained release.

- Based on upstream tsubasa 312.25 and the commits that followed it.
- Linux amd64 only: removed Windows, macOS, FreeBSD and non-amd64 code, and
  the purego fallback; build, CI and documentation narrowed to match.
- Removed unused packaging templates, images, and contributor/security docs.
- Module path and links moved to github.com/syksu/tsubasa; repository history
  restarted from this snapshot and versioning restarted at v1.0.0.
