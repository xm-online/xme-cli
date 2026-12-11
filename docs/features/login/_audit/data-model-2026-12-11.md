# data-model audit — login — 2026-12-11

- **Staged migrations:** none. No database (architecture-map `migration_tool: ""`); persistence is the YAML file `~/.xme-cli/config.yaml`. Nothing for `implement` to promote.
- **Promote-time hint:** N/A.
- **Convention source:** sad.md §4 (choice 2), §5, §8 (key rules, clock, file writes); ADR-0001 (key in the entry, credential store retired), ADR-0002 (entry fields `name`, `base_url`, `api_key`, `create_date`, no binding), ADR-0003 (environment key fields); env-profiles data-model (v1 format, unknown-key preservation, snake_case keys, no audit timestamps until now).
- **Convention deviations:** `create_date` is the first timestamp in the file, chosen by the user (spec §1, AC-15), not a house audit-column pattern. Field name `create_date` holds a full RFC 3339 UTC timestamp, not a calendar date (user decision in specify; flagged so readers are not surprised).
- **Drift (code vs this model, expected before implement):** `internal/config/file.go` `Profile` has `Name`, `BaseURL`, `Extra` only, so `api_key` and `create_date` are field-without-code; `Environment` has no `KeySource`/`KeyState`; `CredentialStore`/`NoopCredentialStore` and `Deps.Creds` still exist (to be removed per ADR-0001). All are implementation work for `tasks`, not drift fixes; no `_drift/` files.
- **Breaking-change decompositions:** none needed (optional fields, no version bump). Contract breaks are output-level and accepted in spec §1.
- **Self-check (adapted, no SQL):** naming snake_case like existing keys ✓; reversibility → older release still loads and preserves the new fields, a file with keys never fails to load ✓; FK indexes N/A (no DB) ✓; convention adherence matches sad §8 / ADR-0002 / env-profiles data-model ✓.
- **ER diagram:** structural lint passed (valid cardinality glyphs, `type name` attribute lines); `mmdc` not run (blocked earlier in this session).
- **TBD:** allowed key character set (spec §8, due before `sdd:api login`).
