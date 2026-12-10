# data-model audit — env-profiles — 2026-12-10

- **Staged migrations:** none. No database (architecture-map `migration_tool: ""`); persistence is the YAML file `~/.xme-cli/config.yaml`. Nothing for `implement` to promote.
- **Promote-time hint:** N/A.
- **Convention source:** sad.md §8 (file writes, format versioning, names, normalization), ADR-0003 (location, YAML), root ADR-0004 (YAML + `version` field, kept part). Field shape confirmed with the user: list of profiles, snake_case keys, no timestamps, unknown keys preserved.
- **Convention deviations:** none from the architecture. Divergence still open in docs: CLAUDE.md and architecture-map describe the old config location (tracked in sad §11, due before sdd:review).
- **Drift:** none possible; `internal/config/` contains only `doc.go`.
- **Breaking-change decompositions:** none (new file format).
- **Self-check (adapted, no SQL):** naming consistent (snake_case keys) ✓; reversibility → older-version read-only + upgrade-on-write with notice, newer-version refused untouched ✓; FK indexes N/A (no DB) ✓; convention adherence matches sad §8 / ADR-0003 ✓.
- **TBD:** none.
