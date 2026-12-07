# Skills service notes

Load-bearing details for `internal/services/skills/`: the `anthropic_skill` and `anthropic_skill_version` resources and the `anthropic_skill(s)` / `anthropic_skill_version(s)` data sources (`client.Beta.Skills`, standard API key). The root `CLAUDE.md` still applies; where a note here says "see above" or "see below" and the target is not in this file, it is a section of the root `CLAUDE.md`. Record new details about this service here, not in the root file. The skills beta-shape decoding described under "Anthropic Go SDK pin" in the root `CLAUDE.md` exists because of the skill field names.

**Resources:**
- `anthropic_skill` (`internal/services/skills/skill_resource.go`) — manages skills; like every skills resource and data source it calls `client.Beta.Skills` with the `skills-2025-10-02` header set by the provider and maps the beta shape decoded from `RawJSON()` (`skill_beta_shape.go`, see "Anthropic Go SDK pin" in the root `CLAUDE.md`)
- `anthropic_skill_version` (`internal/services/skills/skill_version_resource.go`) — manages skill versions, addressed by their beta `version` (a Unix-timestamp string, not the `id`)

**Data sources:**
- `anthropic_skill` (`internal/services/skills/skill_data_source.go`) — fetches a single skill
- `anthropic_skills` (`internal/services/skills/skills_data_source.go`) — lists all skills
- `anthropic_skill_version` (`internal/services/skills/skill_version_data_source.go`) — fetches a single skill version
- `anthropic_skill_versions` (`internal/services/skills/skill_versions_data_source.go`) — lists all skill versions

**Bundle files:** both resources pass `files` to `provretry.DeriveBundleRoot` and `provretry.MultipartUpload`, which read only regular files inside the bundle directory (the longest parent the paths share). A listed path that is a symbolic link, lies below a symlinked directory of the bundle, or is a FIFO or another special file fails the apply before any request, on every retry attempt: a link planted in a vendored skill would otherwise upload a file from outside the bundle under an in-bundle name. Neither the bundle directory nor any directory between it and the deepest directory it shares with Terraform's working directory may be a link (a vendored repository can plant one at `vendor/repo/skills`, above the skill it ships): `checkedSpan` computes that span, for a bundle under the working directory or beside it (`../vendor/...`). Directories that also lead to the working directory may be links (a symlinked home, `/tmp` on macOS), and a bundle sharing nothing but the volume root with the working directory is checked at its own directory only. On Windows, a non-link reparse point (OneDrive placeholder, compressed file) is a data file and is accepted (`isPlainFile`). A hard link to a file outside the bundle is not detected. The `files` descriptions say so; the tests are `internal/retry/multipart_links_test.go` and `multipart_fifo_test.go`.
