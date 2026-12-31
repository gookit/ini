---
title: Changelog
---

Unreleased changes:

- With `ParseVar` enabled, changing `VarOpen`, `VarClose` or `SectionSep` via `WithOptions`
  after a reset or an empty load now takes effect on the next load.
- `LoadData` stored the caller's section maps directly, and `SetSection`/`NewSection` assigned the passed map, so later `Set`, `Delete` or load changes also modified the caller's map (and every other Ini that loaded it). The sections are copied now; a nil section stays nil. (#151)
- Comments of every loaded source are kept now: `ini` replaced the comment map on each load, so an
  override file dropped the comments of the base file in `WriteTo` output. Comments are merged across
  loads (a later comment for the same key wins), and `Reset`, `Delete` and `DelSection` drop the
  matching comments together with the data.
- With `IgnoreCase`, comments are now stored under the lowercase section/key names like the data, so
  `WriteTo` finds and writes the comments for sections and keys with uppercase letters;
  `Parser.Comments()` returns lowercase keys in this mode too.
- Honor `IgnoreCase` on the first `LoadData` call as well as subsequent calls.
  Loaded section names and keys are now lowercase in `Data()`, `SectionKeys()`
  and `WriteTo()` output. An exact match for the configured default-section
  name keeps its spelling on every load.
  Case-colliding section names and keys are processed in lexical order of their
  original spelling, with later values winning. Caller maps are not modified.
  Loading `Main` again with `DefSection` set to `Main` now updates default
  values instead of adding a separate `[main]` section.
- A section name that holds a line break is rejected when encoding: the header
  ended early, so the rest of the name was read back as a section line of its own
  (the injection of #122, on the section name). `EncodeWith` and `WriteTo` return
  `parser.ErrUnsafeSection` and leave the file untouched.
- A leading UTF-8 BOM is dropped before parsing. `dotenv` drives its own scanner,
  so a `.env` file written with a BOM kept the mark in its first key and the key
  was not found by its name.
- Reading a section with `StringMap`/`Section` resolved `%(name)s` references in the
  stored section itself, so changing the referenced key afterwards (`Set("web.host", ...)`)
  left later reads with the old value. References are resolved into a copy now and the
  stored section keeps them.
- With `IgnoreCase`, a section written through `SetSection`/`NewSection` with keys that collide
  after lowercasing (`PORT` and `port`) kept whichever key map iteration visited last, so the value
  could change on each run. Direct section writes use the same lexical ordering as `LoadData` now
  (later spelling wins, `port` beats `PORT`), and the caller's map is not modified.
- `Reset()` clears the last conversion error now: after an invalid `Int()` conversion, `Error()`
  kept reporting the old error even after `Reset()` and a successful read of new data.
- `Decode`/`MapStruct` with `ParseVar` resolve `%(name)s` references during whole-file binding now,
  like `Get` and `StringMap`; the raw placeholder was bound before.
- With `IgnoreCase` and a custom default section named `Main`, `Set` wrote to `main` while `Get`
  and `Delete` used `Main`. Default-section writes keep the configured name now, as `LoadData` does.
- With `IgnoreCase`, parsing a file without a section name lowercased the default section even when
  a custom `DefSection` (eg. `Main`) was configured, so an unqualified `Get` missed the values.
  The configured default-section name is kept while named sections are still folded.
- With `IgnoreCase` and a mixed-case `DefSection` such as `Main`, the standalone parser now
  decodes default keys into top-level fields in both modes. In full mode, `NoDefSection`
  now flattens those keys instead of nesting them under `main`.
- With a multi-character `SectionSep` (eg. `::`), `formatKey` trimmed individual separator
  characters, so a key ending in a single `:` lost it and could overwrite a different key. It trims
  only complete separators now.
- With `NoDefSection` (which `parser.Decode` always uses), a repeated key in the default section
  lost values when one of its lines had no `[]`: `tags = a` followed by `tags[] = b` gave only
  `a`. A repeated key in the default section now merges the same way as in any other section
  (`tags = a` then `tags = b` still gives `b`).
- `parser.Encode` writes a struct field under its `ini` tag now, like `Decode` reads it, and falls
  back to the `json` tag when there is no `ini` tag. `json:"-"` fields are left out now (previously
  written under the field name), `json:",omitempty"` no longer loses the field, `ini:"-"` and
  `ini:",squash"` work like in `Decode`, and a `time.Time` is written in RFC 3339 form.
- In full mode, `parser.Encode` writes a `map[string]string` section value (`{"server":
  map[string]string{...}}`) as a section like `map[string]any` instead of `server = map[port:8080]`.
- Any map with string keys is written as a section now, not only `map[string]any` and
  `map[string]string`: `map[string]int`, `map[string][]string`, named string key types and struct
  map fields round-trip through `Encode`/`Decode` instead of being written as `map[...]` text.
- A trailing comment on a section header (`[service] ; listening settings`) is accepted and kept as
  the section's comment, which `WriteTo` writes above the header; a section name containing `]` still
  works, and trailing text that is not a comment is still rejected.
- `parser.Encode` wrote floats with `fmt.Sprint`, so a JSON-decoded `1000000` became `1e+06` and
  could not be read back as an integer, and `nil` became `<nil>`. Floats are written with
  `strconv.FormatFloat(..., 'f', -1, bits)` (no exponent) and `nil` as an empty value, including in
  sections and lists; values with a `String()` method keep using it.
