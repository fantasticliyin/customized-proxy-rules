# Native rule publication

## Scope and triggers

Keep `.github/workflows/native-rules.yml` push paths aligned with `nativeInputs` in
`tools/rule-patcher/native/publish.go`. The stale-build check compares those paths
with remote main. GeoData push filters, workflow checksums and Go input hashes
scope rule files to `rules/geosite` and `rules/geoip`.

## Signatures

From the repository root, validate with `go -C tools/rule-patcher run ./native`.
The main-branch job passes `-publish-sha "$GITHUB_SHA"` after integration tests.
The publish command requires a clean input tree and the checked-out commit SHA.

## Contracts

Read both directories under `rules/native/`. Preserve Mihomo `.list` bytes and
compile sing-box `.json` into `.srs`. Keep the core directory and topic in the
output. Copy the optional regular `rules/native/README.md` to the snapshot root
only when at least one rule set exists. Exclude the README from the rule count.
Publish one complete validated snapshot to `refs/heads/native-rules` with
an explicit lease. Verify the resulting remote commit even if push reports an error.

## Validation and errors

| Condition | Result |
| --- | --- |
| Only placeholders, or unchanged output tree | Success, preserve remote state |
| Missing core directory, invalid file or rejected rule | Fail before updating the ref |
| Stale inputs or concurrent change to the target | Reject the update |

## Cases

- Valid single-core input publishes that core alone.
- Removing a topic from a nonempty snapshot drops its output.
- Removing every topic preserves the last snapshot.
- A valid line followed by `BAD-RULE,foo` fails the whole build.

## Tests

Run `NATIVE_INTEGRATION=1 go -C tools/rule-patcher test -count=1 ./native/...`.
Use the locked cores and a temporary bare remote. Assert the output paths, preserved
bytes, decoded fields and unchanged refs on failure. Run `TestGeoDataInputHashes`
in `cmd/rule-patcher` to compare workflow and Go hashes.

## Common validation mistakes

Mihomo file-provider config tests can succeed with invalid rows. Exercise the
inline Classical parser and inspect warnings even on exit 0. sing-box can round-trip
an invalid regular expression. Run `sing-box check` against a local binary rule set
to exercise the matcher.
