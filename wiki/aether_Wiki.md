# SigmaOS-aether Component Wiki

Aether - visual theming app: wallpaper color extraction (median-cut palette) applied as desktop-wide themes (Wails)

## Overview

SigmaOS-aether is a SigmaOS component. **Kind:** component · **Category:** sigmaos

**Provides:** `sigmaos-aether`

**Depends on:** (none)

**License:** GPL-3.0-or-later · **Maturity:** Implemented

## Engineering principles

SigmaOS components follow fleet-wide rules: single responsibility,
fail-fast errors, secure defaults, SOLID/GRASP, DRY/KISS/YAGNI,
AAA + FIRST testing, SigmaOS identity only, GPL-3.0-or-later, and
`#![forbid(unsafe_code)]` outside kernel/driver modules.

## Development & verification

Run the build/test/lint gates before committing:

```sh
make
make test
```

See `AGENTS.md` and `COMPONENT.toml` for the full contract and agent rules.

## See Also

- [Home](Home.md)
- [SigmaOS connector](https://github.com/AaryanSinghChauhan09/SigmaOS) — fleet registry and hub

---

*This page summarizes registry metadata; implementation details are established from the component repository's source, CI, and release evidence.*
