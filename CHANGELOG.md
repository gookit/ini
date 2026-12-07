---
title: Changelog
---

Unreleased changes:

- Honor `IgnoreCase` on the first `LoadData` call as well as subsequent calls.
  Loaded section names and keys are now lowercase in `Data()`, `SectionKeys()`
  and `WriteTo()` output; the initial load preserves the configured
  default-section name.
  Case-colliding section names and keys are processed in lexical order of their
  original spelling, with later values winning. Caller maps are not modified.
  The existing subsequent-load limitation for uppercase custom default-section
  names is unchanged.
