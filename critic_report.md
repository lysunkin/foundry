# Stage 7: Critic Review

**Target:** `docs/DEVELOPMENT_SPEC.md`, FeatureRange lines 1-484 (§1-§9)
**Context:** `AGENTS.md`, `README.md`
**Mode:** uninterrupted, single pass (no review loop)
**Reviewers:** `egm-design` (feature-spec-standard), `egm-structural` (feature-spec-standard), `egm-style` (no standard)

**Orchestrator spot checks:**
- Design B2 is confirmed in `internal/registry/handlers/registry.go:191-215`. `deleteBlob` never uses `name`, does not check for manifest references, and does not take `gcLock`.
- Design M5 is confirmed: there is no `flock`/lock-file code in `internal/` or `cmd/`.
- Design M6 is confirmed: `internal/registry/server.go:122` intentionally leaves `ReadTimeout`/`WriteTimeout` unset.

**Totals:** 4 Blocker (2 overlap → 3 unique), 20 Major, 23 Nit.

---

## Design critic (egm-design): not approvable (3 Blocker, 8 Major, 6 Nit)

### Blockers
**D-B1. No Alternatives Considered (L16-34, L38-71, L216-412).** The only documented rejection is the token server (L262-265), and it argues for Basic without costing the alternative. Decisions with no alternatives listed:
- building a new registry vs. distribution/distribution or zot;
- SQLite `MaxOpenConns=1` vs. a pool or filesystem-only metadata;
- global blobs (L82) vs. per-repo links;
- stop-the-world GC vs. online/incremental GC;
- no TLS;
- a separate upload store vs. temp files in the blob store.

*Fix:* add a "Design decisions and alternatives" section, one row per decision with options, trade-off and reason for rejection. Explain global blobs first, because D-B2 follows from that choice.

**D-B2. `DELETE blob` is global and ignores references and `gcLock` (L82, L99, L177, L225, L244-245). Code-confirmed.** `deleteBlob` ignores `name`.
- One `DELETE /v2/<any>/blobs/<d>` breaks every manifest in every repository that uses the layer. That contradicts L245 ("no corrupt image is ever stored").
- Any authenticated user can break every other repository.
- It reopens the #15 race: a delete between `PutManifest`'s row check and its commit leaves a dangling manifest.
- Blob GET/HEAD likewise serve any blob under any name.

*Fix:* specify either (a) refuse referenced deletes, scope deletes per repo and take `gcLock`, or (b) return 405 `UNSUPPORTED` and leave reclamation to GC. Add the chosen rule as an invariant next to D5, and state the read-scoping policy before R10.

**D-B3. No Risks & Limits section and no stated scale (L89, L222, L225, L229-238, L345, L389-390).**
- GC holds the exclusive `gcLock` across the whole walk, so pushes stall for its full length, and `regctl gc` has no default timeout (L315).
- `MaxOpenConns=1` serialises reads too, so `/readyz` (2s) can flip to not-ready under load.
- `Usage.Init` makes startup O(files).
- The GC mark and candidate sets are held in memory.

*Fix:* add a "Risks and limits" section that collects the scattered caveats and states a measured supported scale with mitigations or explicit acceptance.

### Majors
**D-M1. No problem statement (L16-26).** *Fix:* add users, the pain point, and why `registry:2`/zot don't fit.

**D-M2. Interoperability claim is not backed (L22-24 vs L442-447).** Podman and containerd are uncovered, oras is never tested, and the classic image store is unverified. *Fix:* reduce Goal 2 to what CI verifies, or add round trips.

**D-M3. Two sources of truth for blob existence (L99, L176, L343-344, L245).**
- `finishUpload`/`monolithicPush` commit the file, then call `SaveBlob(r.Context())` (`registry.go:310, 450-461`). A cancellation between the two leaves a file without a row: HEAD returns 200, and every manifest PUT gets `MANIFEST_BLOB_UNKNOWN` until GC.
- The reverse, a row without a file, lets D5 pass for an image that cannot be pulled.

*Fix:* pick one source of truth; have D5 check both; make the `SaveBlob` insert use `WithoutCancel` or run before the rename.

**D-M4. Grace period misses dedup re-uploads and mounts (L178, L234, L241-245).** `commit` keeps the old mtime (`storage/blob.go:156-158`), and a mount touches nothing. *Fix:* `os.Chtimes` on dedup and mount, or add `last_referenced_at`; reword L241-245.

**D-M5. Single `data/` owner is not enforced (L33). Code-confirmed.** A second instance breaks `gcLock`, usage accounting and upload locks. *Fix:* take an exclusive `flock` on `data/.lock` and fail fast; add it as invariant F4.

**D-M6. Undocumented deviation from AGENTS.md §3.10 on timeouts (L278). Code-confirmed.** A slow-body client holds a goroutine, a connection and a session lock indefinitely, and there is no connection cap. *Fix:* record the deviation and either add a minimum transfer rate plus a connection limit, or accept the risk under "small trusted networks".

**D-M7. No migration rollback policy (L118-127)** versus AGENTS.md §3.11. *Fix:* state forward-only with a backup step (an automatic DB copy before pending migrations), or add down-migrations.

**D-M8. Architecture omits `internal/auth`, `logging` and `metrics` (L7, L40-71).** `metrics` imports `handlers` and `services` (`metrics.go:18-19`) without a layering rule allowing it. *Fix:* add the packages and their rules.

### Nits
- **D-N1 (L60):** `services` also imports `model`.
- **D-N2 (L163):** schema 1 manifests are not validated and bypass D5 (`manifest.go:59-61`); justify accepting them or reject them.
- **D-N3 (L159):** an invalid tag on PUT returns `MANIFEST_INVALID`, but OCI defines `TAG_INVALID`; justify or switch.
- **D-N4 (L224, L236):** GC upload expiry does not take `UploadStore.Lock(id)`.
- **D-N5 (L336-337):** the next step after a cancelled `Append` is unspecified.
- **D-N6 (L473):** behind the recommended TLS proxy, `remote_addr` is always the proxy; note it or add a trusted-proxy option.

---

## Structural (egm-structural): does not pass (1 Blocker, 3 Major, 8 Nit)

Mapped structure: one H1, nine numbered H2s, H3s under §3, §5 and §6. No skipped levels, every fence is closed, and every table has a consistent column count.

**S-B1 (Blocker) = D-B1. No Alternatives section.** Additional notes:
- The R1 original item (L494) offered SameSite/token CSRF, but the CSRF choice at L273-277 has no rationale.
- Link the token-server spike (L262-265), or describe it reproducibly.

*Fix:* add `## Alternatives considered` (or §2.1) as a table: Decision | Chosen | Alternatives | Rejection rationale.

**S-M1 (Major) ≈ D-B3. No Risks & Mitigations section.** Callouts are scattered at L146, 242, 264, 337, 345, 401, 267-269, 31-32 and 33/89. *Fix:* a table with ID | Risk | Category | Impact | Mitigation | Tracked by. Replace the inline callouts with "see Risk Kn", and add scalability rows.

**S-M2 (Major) = D-M1. No Problem Statement.** The introduction (L9-12) describes the document, not the problem. *Fix:* add §1.1 Problem in 3-6 sentences.

**S-M3 (Major). §5.3 "Unchanged paths (see README)" (L197).** It hands off the API contract without a link, and "unchanged" has no baseline. *Fix:* add a §5.2-style table for the seven `/api` routes (README L204-212), or link to `../README.md#admin-api`; drop "Unchanged".

**Nits:**
- **S-N1 (L18, 28, 56, 146):** bold pseudo-headings; convert them to numbered H3s.
- **S-N2 (L32, 266):** "(R10)" and "until R10" point to the wrong item; R10 is only a prerequisite.
- **S-N3 (L32, 63, 249, 266, …):** R/D/F identifiers are never explained; add a key to the introduction.
- **S-N4 (L40, 106, 229):** code fences have no language; use ```` ```text ````.
- **S-N5 (L3-7):** empty table header; "November 2026" cannot be checked; add an exact date or SHA.
- **S-N6 (L300-315):** server flags and `regctl` settings are mixed; split the tables and use separate Flag/Env columns with "—".
- **S-N7 (L456-481):** row 24 (H) breaks the severity grouping; state the ordering rule and add a "Found by" column.
- **S-N8 (L197, 443):** README references are plain text; use relative anchor links.

Fit note from the reviewer: this is a living spec for an existing system rather than a pre-implementation feature spec. The feature-spec standard still applies because it was assigned.

---

## Style (egm-style): 0 Blocker, 9 Major, 9 Nit

### Majors
- **Y-M1 (L20-21):** "zero-dependency" overclaims (chi, Prometheus, vendored htmx). → "no external runtime services (embedded SQLite, no separate database, no Node.js)".
- **Y-M2 (L22-24) ≈ D-M2:** the goal lists five clients but CI verifies two; it also omits content discovery, which the suite runs (README L390). → name the categories, then list what is verified and what is unverified.
- **Y-M3 (L146-148):** "Accepted; revisit if it matters" gives the reader nothing to act on. → state the effect (cannot inspect or delete via `/api`/UI; use `/v2`) and "No fix is scheduled."
- **Y-M4 (L197) = S-M3:** "Unchanged paths" assumes a baseline the reader does not have.
- **Y-M5 (L223):** "harmless" contradicts §6.8 Known drift. → note the over-count side effect.
- **Y-M6 (L244-245):** "This is safe" and "no corrupt image is ever stored" are unsupported absolutes, and the distribution/distribution comparison has no source. → rest the claim on D5 and add a link, or drop it. (D-B2 and D-M3 show the claim is also false in code.)
- **Y-M7 (L335-337):** "Cancelled writes are atomic" is followed by a non-atomic `Append` case. → state the exception and what happens to the session.
- **Y-M8 (L394 vs L401-403):** the "count equals bytes on disk" invariant is contradicted nine lines later. → "never lower than; equal except for the drift below".
- **Y-M9 (L441):** "pins every fix from §9" cannot be true for #14, #17, #22 and #23. → list the HTTP-observable fixes it covers.

### Nits
- **Y-N1 (L5):** tie the document to a commit or tag.
- **Y-N2 (L10-12, L28):** "post-MVP" is undefined; "(for now)" hedges.
- **Y-N3 (L25):** "trivially" is filler; "backed up" implies a live backup, but README L330-331 requires stopping the server.
- **Y-N4 (L33):** say whether single ownership is enforced (see D-M5).
- **Y-N5 (L70-71):** "called incorrectly" → "passed unvalidated input".
- **Y-N6 (L99, L102):** "non-foreign" is undefined; a predicate is treated as a set.
- **Y-N7 (L209, L285-286):** review history duplicates §9; trim it.
- **Y-N8 (L262-267, L317):** "spike" → "prototype"; explain why Docker Desktop needs a non-loopback bind; "handy in tests" → "tests rely on this"; add a `docker login` workaround for the classic store.
- **Y-N9:** British and American spelling are mixed (AGENTS.md uses American); contractions appear in a formal spec.

---

## Cross-reviewer overlap
| Theme | Findings |
|---|---|
| No alternatives section | D-B1, S-B1 |
| No risks/limits section | D-B3, S-M1 |
| No problem statement | D-M1, S-M2 |
| §5.3 admin API paths | S-M3, Y-M4 (also Stage 6 #4) |
| Interop claim vs. CI | D-M2, Y-M2 |
| Row/file truth, L245 absolute | D-B2, D-M3, Y-M6 (also Stage 5 IC-4) |
| Grace period gap | D-M4 (also Stage 5 IC-1) |
| Cancelled `Append` | D-N5, Y-M7 (also Stage 5 IC-6, Stage 6 #7) |
| R10 / per-repo authz | S-N2 (also Stage 5 ZO-6/IC-10, Stage 6 #3) |
