# Stage 5: Initial Zoom Out Review

**Target:** `docs/DEVELOPMENT_SPEC.md` (lines 1-735)
**Context:** `AGENTS.md`, `README.md` (the R7 conformance-suite URL was left out at the user's request)
**Reviewers:** `egm-zoom-out` (standard: `zoom-out-standard`), `egm-inventive-catalyst` (Mode: REVIEW)

---

## Part A: Zoom Out (egm-zoom-out)

**Context sufficiency:** pass. §1 states the objective. §2-§8 match the code: every named internal symbol exists, and only `services/gc.go` imports `storage`.

**Verdict:** changes requested. §1-§9 (current state) hold up. The problems are in §10 (R10, R12) and §11 (S1-S4): one internal contradiction, speculative machinery sized past the stated goal, and two proposals that do not fit the §2 architecture.

### Major

**ZO-1. S1/S2 independence contradiction (L562, L579-581, L621).** L562 says S1 and S2 are independent; L621 says S2 uses the `manifest_blobs` table from S1. The most important structural change in §11 is buried as a detail of search.
*Change:* make `manifest_blobs` its own prerequisite item; make S1 digest search and S2 depend on it; fix L562.

**ZO-2. `manifest_blobs` creates a second source of truth for blob references (L580-581, L621).** GC marks by re-parsing manifest JSON (`ReferencedBlobDigests` → `extractDigests`, `services/repository.go:449`, `manifest.go:102`), covering schema 1 `fsLayers` and index children. "Also speeds up GC marking" is an unmeasured optimisation. If GC uses JSON and S2 uses the table, they can disagree, and S2's acceptance test (L636-637, "unique matches GC's freed bytes") needs them to agree. No backfill is specified, which violates the §3.4 upgrade-test rule.
*Change:* if added, make the table GC's only mark source and specify the backfill migration (`json_each`), which digests count, and a new invariant (e.g. D9) enforced in `PutManifest`. Otherwise drop the GC claim and compute shared bytes by scanning manifests like GC.

**ZO-3. S1 FTS5 + triggers + 10k/100k p95 target exceed §1 scope (L582-585, L594-595).** §1 targets local dev and small trusted networks. `LIKE` scans are likely adequate (unbenchmarked estimate). The trigram tokenizer cannot match queries shorter than 3 chars (e.g. `v1`), and the spec does not say so. AGENTS.md §3.15 forbids premature optimisation.
*Change:* plain `LIKE`/prefix queries for v1 with a benchmark at realistic size; FTS5 as a follow-up only if the benchmark fails; restate or justify the scale target.

**ZO-4. S3 builds a job system the registry does not need yet (L643-681).** Users can already run `trivy image … localhost:<port>/…` (L647). S3 adds a `scan_jobs` queue, a worker pool, scheduled rescans, retry/backoff, compressed reports, per-platform fan-out and a five-state machine. None of it is covered by §6.6 shutdown or AGENTS.md §3.6 (goroutine owner and shutdown path).
*Change:* split into S3a (on-demand, synchronous or `regctl`-driven; one summary row per digest) and S3b (scan on push, queue, rescans, deferred). If S3b stays, specify worker shutdown within the §6.6 two-phase shutdown.

**ZO-5. S3 scanner credential and address unspecified; L665 stale (L646-648, L665-666).** R1 is done (L489). It has no service-account concept. With `-auth-anonymous-pull=false` the server must hold a plaintext password for its Trivy child, a secret-handling decision (AGENTS.md §3.8, §3.14) the spec omits. `localhost:<port>` fails when `-addr` binds a non-loopback address.
*Change:* specify scanner authentication (internally minted loopback-only credential, required anonymous pull, or direct blob reads) and address derivation; add exec-of-external-binary risk to §6.3.

**ZO-6. R10 serves an unplanned, out-of-scope feature (L30-32, L266, L538-541).** L31 and L266 defer per-repo authorization to R10, but R10 is only a link table. No item delivers authorization, and multi-tenant use is a §1 non-goal. L540 ties it to R1, which is done and single-role by design.
*Change:* either add an explicit per-repo authorization item (R10 as its prerequisite) reconciled with §1, or drop R10 and mark per-repo authz out of scope at L31 and L266.

**ZO-7. R12 online backup conflicts with §2 (L53, L547-548).** §2 says `regctl` talks only to `/api` over HTTP. `VACUUM INTO` plus rsync needs local `data/` access or a server endpoint writing to a client-chosen path, and rsync breaks "zero-dependency". Blobs are immutable and atomically renamed (F1), so copying `blobs/` live is already consistent; only the DB needs `VACUUM INTO`.
*Change:* restate R12 as a documented procedure, or as `POST /api/backup` streaming a DB snapshot; keep `regctl` HTTP-only.

### Nit

**ZO-8. Done roadmap items keep full original plans (L489-528).** R1's original text (bearer token, token challenge, SameSite cookie CSRF) was rejected per §6.3 (L262-265, L273-277). §9 is a change log inside a spec, and no `CHANGELOG.md` exists (AGENTS.md §7).
*Change:* shrink Done items to one-line pointers; move the history to `CHANGELOG.md` or `docs/history.md`.

**ZO-9. §11 MVP gate is met but not marked (L554-560).** *Change:* add "Status: met (November 2026)".

**ZO-10. "S3 depends on S2's size data only for display" (L563) is unsupported.** No S3 interface (L671-676) shows size data. *Change:* remove the claim or show the usage.

**ZO-11. S2 definitions are ambiguous where the acceptance test depends on them (L613-614, L634-637).** It is unclear whether the same digest in another repo counts as "shared" (D1). "Could free" ignores retained untagged manifests (L240) and the grace period.
*Change:* define shared as "referenced by any other (repository, manifest) row"; define unique as "freed by deleting this manifest by digest and running GC after `-gc-grace`"; run the acceptance test with `-gc-grace 0`.

**ZO-12. S4 stores a derivable `kind` (L707-708).** *Change:* store only `subject_digest` and `artifact_type`; compute kind on read.

**ZO-13. Implementation detail in high-level sections (L332-334, L590, L703-706).** Function lists (`serverError`, `apiServerError`, `fail`) and the htmx `hx-trigger` value will drift.
*Change:* state the rule ("all 5xx paths answer 503 when the request context is done"); drop the htmx detail. Keep contract-level rules like L395.

**ZO-14. §1 is silent on container/Kubernetes packaging (L16-34).** AGENTS.md has detailed Docker and Kubernetes rules, but the repo has no Dockerfile or manifests.
*Change:* add a non-goal ("single binary; no image/K8s packaging") or a roadmap item.

### Reuse notes
- S1/S2 should extend `services.ParseManifest` / `manifestDoc` (add `size`, `subject`, `artifactType`) rather than add a second parser.
- S2 unique/shared should reuse GC mark logic so "unique" equals "GC freed" by construction.
- S1 digest-shape detection belongs next to `oci.ValidDigest`.

---

## Part B: Inventive Catalyst (egm-inventive-catalyst, Mode: REVIEW)

False compromises found, so the verdict "No false compromise detected" does not apply. 11 findings: 4 Major, 7 Nit. Code checked: `services/gc.go`, `services/repository.go`, `storage/blob.go`, `storage/upload.go`, `internal/db/db.go`.

### Major

**IC-1. Grace period does not cover the push window (§6.2 L229-245, D5 L99).** The grace clock is the blob's first creation, not its last use. `commit` (`blob.go:157-158`) discards the new temp file and keeps the old mtime. `PutBlob` uses `INSERT OR IGNORE` (`repository.go:165`), so `created_at` never moves. A client re-uploading an old unreferenced blob can lose it to GC before the manifest PUT, even when it behaves correctly. The "residual race" (L242-245) is wider than documented.
*Resolution:* refresh the timestamp on deduplicated commit, blob HEAD and mount (`os.Chtimes` or a `last_seen_at` column), and key grace off "last touched".
*Liabilities:* reads become metadata writes; external mtime changes affect GC; needs a regression test.

**IC-2. Every manifest push stalls behind a whole GC, and the wait cannot be cancelled (§6.1 L225, §6.6 L345-346).** `gcLock` is held exclusively across mark, filesystem walk, sweep and upload expiry (`gc.go:102-103`). The stall grows with registry size, and R9 plans scheduled GC.
*Resolution:* with `manifest_blobs`, delete conditionally per candidate (`DELETE FROM blobs WHERE digest=? AND NOT EXISTS (…manifest_blobs…)`) and remove the file only if a row was removed. SQLite write serialisation plus the existing `PutManifest` row check gives the same safe outcome. `gcLock` shrinks to a GC-only mutex.
*Liabilities:* needs the table and a backfill; one write transaction per candidate; a concurrent dedup re-upload against a file being deleted needs a "touch or recreate" rule and a race test.

**IC-3. Contradiction: S1/S2 independence vs. shared `manifest_blobs` (L562-563 vs L580-581, L620-621).** S4 and R9 also implicitly need reference tracking.
*Resolution:* split out a "reference index" roadmap item (e.g. R13) populated in `PutManifest`, backfilled, and used by GC mark; S1, S2, R9 and S4 depend on it.
*Liabilities:* write cost per push; cascade rules matching D3/D4; migration test per §3.4.

**IC-4. Contradiction: "no corrupt image is ever stored" (L245) vs two sources of blob existence (L176, D5 L99, L342-344).** D5 checks the row (`repository.go:232-239`); reads use the file. GC deletes file then row. A cancelled GC or a failed row delete (`gc.go:179-181`, `continue`) leaves a row without a file until the next GC, and `PutManifest` meanwhile accepts manifests whose layers return 404.
*Resolution:* make the file the D5 source of truth (stat via the blob store in `PutManifest`), or invert the order: conditional row delete first, then file, so the only leftover is a safe orphan file.
*Liabilities:* N stats inside the manifest transaction; or a HEAD may return 200 for a blob `PutManifest` rejects until the next GC.

### Nit

**IC-5. Quota drift on concurrent same-digest commits is a fixable check-then-act race (§6.8 L401-403; `blob.go:157-162`).** *Resolution:* commit with `os.Link` (fails with EEXIST), then remove the source via `removeFile`. *Liabilities:* needs hard-link support; a `Delete` path test.

**IC-6. Aborted `Append` discards the whole session (§6.6 L336-337, §6.8 L408-411; `upload.go:63-94`).** The DB offset is authoritative, and `Append` already seeks to it. *Resolution:* on failure, `Truncate(offset)`, or have `PutAt` hash exactly the offset (`io.LimitReader`); allow resume from `Range`; discard only on max-size rejection. *Liabilities:* quota release on truncate must go through usage accounting; new resume tests.

**IC-7. `MaxOpenConns=1` serialises reads behind writes (L88-89, L222; `db.go:27`).** This loses WAL's concurrent readers and makes `busy_timeout` moot. Long writes or GC queue the UI, the API and `/readyz` (2s, L378), and it works against S1's p95 target. *Resolution:* a 1-connection write pool plus an N-connection `query_only` read pool. *Liabilities:* two handles to wire; snapshot lag; more file descriptors.

**IC-8. `tags`-suffix shadowing (L146-148) is avoidable.** *Resolution:* a separator the name grammar cannot produce (`/api/repos/<name>/-/tags`), which also covers future `/size` and `/referrers`. *Liabilities:* breaking API/UI path change; needs approval, a deprecation alias (AGENTS.md §6) and `regctl` updates.

**IC-9. S3 scanner needs a full-privilege long-lived secret (L663-666 vs L266).** L665 "Once R1 lands" is stale. *Resolution:* a per-process read-only `crypto/rand` token accepted only for GET/HEAD and passed to Trivy via env. *Liabilities:* a second auth path to test and audit-log; scans across restarts must retry.

**IC-10. Contradiction: per-repo authorization "until R10" (L266) but R10 only adds link rows (L538-541).** No item delivers authorization, and the R1 dependency points the wrong way. *Resolution:* split into R10 (links) and a new authorization item depending on it; fix L31-32 and L266.

**IC-11. `services.gcLock` is package-level global state (§2 L63-68 vs §6.1 L225; `gc.go:43`).** This conflicts with AGENTS.md §3.3 and the composition-root rule; two registries in one test process serialise against each other. *Resolution:* inject one lock (or a `gcGate`) from `registry.New` into `RepositoryService` and `NewCollector`. *Liabilities:* one more parameter; a composition-root test to guard against mismatched instances.

---

## Overlap between reviewers
- ZO-1 = IC-3 (S1/S2 independence contradiction; `manifest_blobs` as its own item).
- ZO-5 ≈ IC-9 (S3 scanner credential; stale L665).
- ZO-6 = IC-10 (R10 vs per-repo authorization).
- ZO-2 and IC-2/IC-4 interact: IC-2 and IC-4 depend on `manifest_blobs` being authoritative, which ZO-2 makes a precondition.
