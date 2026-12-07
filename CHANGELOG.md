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
- A section name that holds a line break is rejected when encoding: the header
  ended early, so the rest of the name was read back as a section line of its own
  (the injection of #122, on the section name). `EncodeWith` and `WriteTo` return
  `parser.ErrUnsafeSection` and leave the file untouched.
- A leading UTF-8 BOM is dropped before parsing. `dotenv` drives its own scanner,
  so a `.env` file written with a BOM kept the mark in its first key and the key
  was not found by its name.
