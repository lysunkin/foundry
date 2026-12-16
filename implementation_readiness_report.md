# Stage 9: Implementation Readiness Test

**Target:** `docs/DEVELOPMENT_SPEC.md`, DetailedRange lines 485-735 (§10 Roadmap, §11 Stretch goals)
**Context:** `AGENTS.md`, `README.md`
**Mode:** uninterrupted, single pass
**Reviewers:**
- `egm-implementation-readiness` (implementation-readiness-standard): first run failed with an API billing error; retry completed.
- `egm-codebase-details` (implementation-readiness-standard): first run failed with an API billing error; retry completed.
- `egm-style` (no standard): completed.

**Failed Reviewers:** none after retry.

**Verdict:** FAIL (both technical reviewers). R8-R12 are one-paragraph intents with no file list, schema, API contract, phases or test plan. S1-S4 are more detailed but rely on routes the router cannot serve, an index that does not exist, and "verified" claims no test backs.

Evidence limit (codebase reviewer): nothing was executed. Statements about helm, cosign, oras, trivy, SQLite VACUUM/FTS5 behavior and distribution/distribution come from model knowledge and are marked *verify*. FTS5 being compiled into `modernc.org/sqlite@v1.61.1` was confirmed from the module source.

---

## Implementation readiness (egm-implementation-readiness): 6 Blocker, 10 Major, 4 Nit

### Cross-cutting
- **IR-1 Blocker (L530-548, L565-735).** No open item has a file list, per-file steps, phases with buildable checkpoints, or a named test plan. R8-R12 have no acceptance criteria, although L487 says each item does. *Fix:* add Files / Phases (schema → service → handler → UI/CLI, each passing `make check`) / Tests / Acceptance to every item.
- **IR-2 Blocker (L630, L727).** `/api/repos/{name}/manifests/{ref}/size` and `/…/referrers` cannot be routed. `route.match` rejects a tail containing `/` (`routing.go:46-48`), so the request falls through to the DELETE-only catch-all and gets 405. A `/size` suffix route would add new shadowing (§4 L146-148). *Fix:* a marker-plus-suffix route kind with tests, or flat `/api/size/*` and `/api/referrers/*` paths.
- **IR-3 Major (L562-563).** R9 depends on R8, and S2 depends on `manifest_blobs` from S1. *Fix:* split out the reference table as its own item and state the order.

### R8 Referrers
- **IR-4 Blocker (L530; design at L701-706).** Undecided:
  - accepting a missing subject (today D6 rejects unknown children, `repository.go:241-249`);
  - per-repo scope;
  - 200 with an empty index for an unknown subject;
  - the `OCI-Filters-Applied` header;
  - invalid-digest status;
  - pagination;
  - descriptor fields with the `artifactType` fallback;
  - the `003_referrers.sql` DDL, index and backfill (`json_extract`);
  - `manifestDoc` fields;
  - `/referrers/` route placement.

  *Fix:* move L702-706 into R8 and decide each point.
- **IR-5 Major.** No acceptance criteria. *Fix:* remove `SUITE_SKIP` (`conformance.sh:25-27`) and the README L400-401 and spec L442 notes; the full suite passes with auth off and on; `oras discover` lists an artifact.

### R9 GC policy
- **IR-6 Blocker (L533).** Deleting untagged manifests breaks multi-arch pushes. Platform manifests are pushed untagged before their index, so GC in between makes the index PUT fail D6. *Fix:* a manifest grace period; "referenced by an index" means same repository; fixed-point vs. single pass; dry-run rules; a `deleted_manifests` field; a metric; deletion inside the `gcLock` write section before mark.
- **IR-7 Major (L535).** `-gc-interval` default and env var, run at startup, overlap handling (`TryLock`), goroutine owner and shutdown (AGENTS §3.6), metrics label, and API/CLI parameters are all undefined.

### R10 Blob links
- **IR-8 Major (L538-541).** Stale R1 wording, and no authorization item. Missing: DDL, which operations insert links, mount semantics, 404 for unlinked blobs (changes §5.2 L176), per-repo D5, backfill and orphan handling, GC interaction, doc updates.

### R11 Content negotiation
- **IR-9 Major (L543-545).** Missing: `Accept` parsing (lists, `*/*`, q-values), behavior with no header, the type-satisfaction matrix, the no-conversion rule, HEAD parity, `/api` impact, schema 1 and manifest list cases, tests.

### R12 Online backup
- **IR-10 Blocker (L547-548).** `regctl` is HTTP-only (§2 L53), but `VACUUM INTO` runs in the server. rsync breaks zero-dependency. No ordering rule: snapshot the DB first, then copy blobs under `gcLock.RLock`. No restore procedure; README L330-331 needs an update.

### S1-S4
- **IR-11 Major (S1 L580-581).** `manifest_blobs` has no DDL, migration number, backfill, or decision on GC switching to it.
- **IR-12 Major (S1 L571-584).** Undefined: trigram minimum of 3 characters, hex-shaped names, substring vs. prefix, whether the cap of 50 is per group or total and pagination, ordering, bad-input errors, FTS DDL and triggers, CLI flags and output, the p95 measurement harness.
- **IR-13 Major (S2 L611-627).** Undefined: whether the same digest in another repository counts as shared, the mismatch flag shape, index `platforms` and `total`, schema 1 handling, the repo-level API, units; the acceptance needs `-gc-grace 0`.
- **IR-14 Blocker (S3 L651-666).** Undefined: `scan_jobs` DDL, `scan_results` retention, compression, retry and backoff and per-scan timeout, flag names, env vars and defaults, pull address when `-addr` is not loopback, credential mechanism (L665 is stale), recovery of stuck `running` jobs, severity mapping, `/api/scan/*` routing.
- **IR-15 Major (S3 L678-681).** The acceptance needs network for the Trivy DB, which AGENTS §3.12 bans for tests. *Fix:* a separate CI job with pinned Trivy and an offline DB.
- **IR-16 Major (S4 L707-719).** Undefined: kind storage, in-toto types, the precedence rule, the hidden-tag rule, recursive delete (no FK possible; use a recursive CTE in the `DeleteManifest` transaction), whether tag-only deletes cascade, and config-blob size limit and parsing location for the Helm page.
- **IR-17 Major (S4 L730-735).** Clients are not pinned (crane is pinned at v0.22.1). Missing: plain-HTTP flags, CI key-pair setup, auth-on runs, `-gc-grace 0`.

### Stale text
- **IR-18 Nit:** L540-541 R1 wording.
- **IR-19 Nit:** L665 "Once R1 lands".
- **IR-20 Nit:** L554-560, the MVP gate appears met; say so, or say whether skipped referrers block it. (See the Stage 8 C1 conflict: open defects mean it is not met.)
- **IR-21 Nit:** R1-R7 Done items are labelled correctly; no action.

---

## Codebase details (egm-codebase-details): 3 Blocker, 13 Major, 8 Nit

### Blockers
- **CB-B1 (L630, L727) = IR-2.** Evidence: `routing.go:47`, `api.go:30-40`. A naive `/size` suffix would take `x/manifests/latest` as the repository name.
- **CB-B2 (L577-579). The digest prefix query is not indexed on `manifests`.** The PK is `(repository_id, digest)` (`002_repo_scoped_manifests.sql:16`), so a range on `digest` scans the table. *Fix:* `CREATE INDEX idx_manifests_digest ON manifests(digest)`; upper bound `prefix || 'g'` (incrementing the last hex character breaks on `f`); prepend `sha256:` and lowercase input.
- **CB-B3 (L580-581, L621). `manifest_blobs` filled via `ParseManifest` would let GC delete live blobs.** `ParseManifest` returns nothing for schema 1 (`manifest.go:60-61`) and drops foreign layers (`:83`). GC today uses `extractDigests` (`:102-125`), which includes both. *Fix:* fill the table from the `extractDigests` set with a `kind` column; add a GC regression test.

### Majors
- **CB-M1 (R8) ≈ IR-4.**
  - The migration runner is `.sql`-only (`db.go:56-95`), and an upgrade test is needed next to `TestMigration002_UpgradesExistingData`.
  - `descriptor`/`manifestDoc` (`manifest.go:13-39`) lack `Size`, `ArtifactType`, `Annotations`, `Subject`; extend them, don't add a parser.
  - Subjects must skip the D6 check (*verify* OCI 1.1).
  - Response content type is `application/vnd.oci.image.index.v1+json`.
  - Route goes in `registry.go:51-74`, validated with `digestParam` (`:157`).
  - `metrics.v2Route` (`metrics.go:155-168`) would label it `v2_other`.
- **CB-M2 (L688-691).** "Current state (verified)" has no test: grep finds no `helm.config|empty.v1|subject|artifactType|referrers` in `*.go`. It also conflates cosign tag mode and OCI 1.1 mode (*verify*). *Fix:* add integration tests or say "expected".
- **CB-M3 (L707-712).** Kind detection misses tag-mode cosign (`simplesigning` layer, `dsse.envelope` for `.att`) (*verify*). *Fix:* add layer-type and tag-suffix rules as an ordered table.
- **CB-M4 (L696, L731-733).** `cosign tree` probably works today via tags; `cosign sign` uses tags unless OCI 1.1 mode is on (*verify*). Plain-HTTP flags are missing; no pinned versions; `conformance.yml:22` has only suite, crane and docker.
- **CB-M5 (L714).** Recursive delete: no FK is possible, and `DeleteManifest` is a single DELETE (`repository.go:314-327`). Specify a CTE, cycle handling, and `gcLock` interaction. Check whether v1.1.1 suite teardown deletes referrers after the subject and expects 202.
- **CB-M6 (R9) ≈ IR-6/IR-7.** Also: `GCResult` (`gc.go:30-37`), `regctl` (`main.go:196-203`), `gc_result.html` and metrics need changes; scheduled GC must use the instrumented collector (`server.go:72-82`) and stop on the shutdown context (`main.go:141-159`). `upsertManifest` does not refresh `created_at` on conflict (`repository.go:272-279`).
- **CB-M7 (R10) ≈ IR-8.** `deleteBlob` is global (`registry.go:191-215`); the mount ignores `from` (`:238-252`); D5 checks global `blobs` (`repository.go:232-240`); `SaveBlob` takes no repository (`:164`).
- **CB-M8 (R11) ≈ IR-9.** `getManifest` (`registry.go:530-559`) ignores `Accept` and sets no `Vary: Accept`.
- **CB-M9 (R12) ≈ IR-10.** With `MaxOpenConns=1` (`db.go:27`), `VACUUM INTO` blocks all requests. Reuse `AllDigests`/`Get`; `VACUUM INTO` refuses an existing target file. *Fix:* `POST /api/backup` limited to a configured `-backup-dir`.
- **CB-M10 (S1 L582-584).** FTS5 is confirmed compiled in. `tags` has no INTEGER PRIMARY KEY, so an external-content FTS keyed on rowid can be renumbered by VACUUM (*verify*). `upsertTag` uses `ON CONFLICT DO UPDATE` (`repository.go:343-351`), so UPDATE triggers are needed; CASCADE deletes need testing. *Fix:* a self-contained FTS table with UNINDEXED columns; triggers, backfill, and a short-query test.
- **CB-M11 (S1 L590).** Live search results would swap API JSON into the page, which §6.4 L288-289 forbids. *Fix:* a `GET /ui/search` HTML fragment and a `WebMetadata` method (`stores.go:50-54`).
- **CB-M12 (S2 L613-614, L634-637) ≈ IR-13.** The same digest in two repositories gives two rows (D1), so each layer counts as shared with itself. Duplicate layers are double-counted. Default grace (`gc.go:159-166`) breaks the acceptance. `descriptor` lacks `Size`; a missing `blobs` row needs a defined outcome. Reuse `humanBytes` (`regctl/main.go:308`).
- **CB-M13 (S3) ≈ IR-14.** Scans fail with `-auth-anonymous-pull=false` (`handlers/auth.go:59`). Also decide the credential env vars (*verify* `TRIVY_USERNAME`/`TRIVY_PASSWORD`), whether `PutManifest` enqueues inside its transaction, and which kinds are `unsupported`.

### Nits
- **CB-N1 (L555-560):** say who verifies the gate.
- **CB-N2 (L536):** R9 should state "depends on R8".
- **CB-N3 (L595):** p95 needs a `testing.B` harness.
- **CB-N4 (L634-635):** multi-platform `nginx` returns an index; use a single platform.
- **CB-N5 (L722):** `WebHandler` has no blob store (`web.go:17-22`).
- **CB-N6 (L726):** `ListTags` join and `model.Tag` changes needed (`repository.go:354-376`, `model.go:30-36`).
- **CB-N7:** `manifest.go:93` rejects an index with `manifests: []` and a `subject`.
- **CB-N8:** no Create/Modify/Delete file markers anywhere.

### Reuse
`descriptor`/`manifestDoc`/`extractDigests`; `nameRouter`/`route`; `registryError`/`jsonResponse`/`digestParam`/`referenceParam`; `GCOptions`/`GCResult`/`gcLock`/`Collector`/`InstrumentCollector`; the migration upgrade-test pattern; `AllDigests`/`Get`; `humanBytes`/`apiDo`/`splitRef`; the `conformance.sh` mode structure.

---

## Style (egm-style): 0 Blocker, 20 Major, 13 Nit

### §10 Roadmap
- **ST-1 Major (L487):** "Each item lists its acceptance criteria" is false. → "Open items are ordered by priority…" and add *Accept:* to R8-R12.
- **ST-2 Major (L489-528):** "Original item" text conflicts with what was built (R1's token auth and CSRF options). → one line per done item; move the history to a changelog.
- **ST-3 Nit:** "Done (November 2026; see §x)" repeated seven times.
- **ST-4 Nit (L522-523):** "should abort early" is vague.
- **ST-5 Major (L535-536, L713-715):** "alive", "live subject" and "live and die" are undefined. → "whose `subject` manifest still exists in the database".
- **ST-6 Major (R9):** no defaults, no acceptance. → `-gc-delete-untagged` (default false), `-gc-interval` (default 0) with *Accept*.
- **ST-7 Major (R10):** subjective and stale. → rewrite with *Accept:* "GET of an unlinked blob → 404 `BLOB_UNKNOWN`".
- **ST-8 Major (R11):** client ability is not observable. → state the rule in terms of the `Accept` header, with an *Accept* example.
- **ST-9 Major (R12):** who runs rsync is unclear; no acceptance. → `regctl backup <dir>` …; *Accept:* a backup taken during a push restores and passes conformance.
- **ST-10 Nit:** contractions at L545, 548, 696, 697.

### §11 gate and dependencies
- **ST-11 Major (L554-560):** the gate is written as future, and "suite passing" overstates (referrers are skipped). → rewrite as a status line with the remaining condition.
- **ST-12 Major (L562-563):** the S3 size-display dependency is unsupported.
- **ST-13 Nit:** *Accept:* vs. **Acceptance:** labels.

### S1
- **ST-14 Major (L572-573):** match semantics ambiguous; 3-character minimum.
- **ST-15 Major (L577):** behavior for hex-shaped names.
- **ST-16 Major (L582-583):** "confirmed available" has no evidence and does not cover trigram.
- **ST-17 Major (L585):** cap is not named; per type or total.
- **ST-18 Major (L594-595):** p95 has no method or hardware.

### S2
- **ST-19 Nit (L599):** informal goal.
- **ST-20 Nit (L607):** "users conflate these".
- **ST-21 Major (L613-614):** shared defined as layers, not bytes; "could free" vs. exact acceptance.
- **ST-22 Nit (L616-618):** "v1" undefined; speculation.
- **ST-23 Major (L622-623):** how a mismatch is "flagged" is not said.
- **ST-24 Nit (L626-627):** conversational aside.
- **ST-25 Major (L630, L632):** no units; `platforms:[…]` placeholder; decimal vs. binary.
- **ST-26 Major (L634-635):** unpinned multi-platform `nginx`.

### S3
- **ST-27 Nit (L644-646):** unquantified; coined phrase "single-lean-binary".
- **ST-28 Nit (L648-649):** Trivy server-mode speculation.
- **ST-29 Major (L659-660):** schedule vs. change detection mixed; "e.g. daily".
- **ST-30 Major (L661-662):** "worst" is undefined.
- **ST-31 Major (L665-666):** stale R1 reference.
- **ST-32 Major (L675-676):** `-severity` list vs. "at or above threshold" contradict.
- **ST-33 Major (L678-681):** unpinned alpine; "never lost silently"; retry limit unstated.

### S4
- **ST-34 Nit (L685-686):** "first-class" buzzword.
- **ST-35 Major (L688-691):** "verified" without evidence (= CB-M2).
- **ST-36 Nit (L698):** "clutter" and "meaningless".
- **ST-37 Major (L702-706 vs L530-531):** relocate the R8 design into R8.
- **ST-38 Major (L707-712):** in-toto media type missing.
- **ST-39 Nit (L728):** SBOM → S3 speculation.
- **ST-40 Major (L730):** "real client in CI, see R7" implies infrastructure that does not exist for helm, cosign and oras.
