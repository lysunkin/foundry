# Consolidated Review Report: `docs/DEVELOPMENT_SPEC.md`

**Date:** 2026-11-24
**Mode:** uninterrupted full flow (Stages 5 → 6 → 7 → 8 → 9)
**Split:** FeatureRange 1-484 (§1-§9), DetailedRange 485-735 (§10-§11). There is no standard implementation-plan heading; the user chose to split at §10 Roadmap.
**Goldfish context:** `AGENTS.md`, `README.md`. The R7 conformance-suite URL (L527) was left out at the user's request.
**Document state:** unedited during the review. All line numbers refer to the original file.

**Stage reports:**
| Stage | Report | Reviewers |
|---|---|---|
| 5 | [zoom_out_report.md](zoom_out_report.md) | zoom-out (ZO), inventive-catalyst (IC) |
| 6 | [comprehension_report.md](comprehension_report.md) | comprehension (C6) |
| 7 | [critic_report.md](critic_report.md) | design (D), structural (S), style (Y) |
| 8 | [intermediate_zoom_out_report.md](intermediate_zoom_out_report.md) | zoom-out (E/R/C IDs) |
| 9 | [implementation_readiness_report.md](implementation_readiness_report.md) | implementation-readiness (IR), codebase-details (CB), style (ST) |

**Failed reviewers:** none. In Stage 9, `egm-implementation-readiness` and `egm-codebase-details` stopped on an API billing error the first time; each completed on its single retry.

**Code-verified by the orchestrator:**
- A1: `deleteBlob` (`internal/registry/handlers/registry.go:191-215`) ignores `name`, has no reference check, and takes no `gcLock`.
- A4: there is no `flock` in `internal/` or `cmd/`.
- A13: `server.go:122` intentionally leaves `ReadTimeout`/`WriteTimeout` unset.

The remaining code citations come from reviewers. Two reviewers independently confirmed most of them (see the matrix).

---

## Bottom line

1. **§1-§9 describe the current system well, but three statements are false in code.**
   - `DELETE blob` is global and can corrupt images in every repository (A1).
   - The file and the DB row can disagree about whether a blob exists (A2).
   - The GC grace period does not protect deduplicated re-uploads or mounts (A3).

   These are bugs, not doc gaps. Under AGENTS.md §1.5 each needs a fix and a regression test. The spec should log them in §9 as open defects. While they are open, the §11 MVP gate is **not met** (A10).
2. **§10-§11 are not implementable as written.** Both technical reviewers rated them FAIL: no file lists, schemas, API contracts, phases or test plans, and several designs conflict with the existing router, schema or architecture.
3. **Do not apply the feature-spec template wholesale.** Stage 8 judged that a full Alternatives section, a Risks register with IDs, and a Problem Statement would add about 150-200 lines of template compliance to a living spec. The essential edits are about 40-60 lines. This report follows the Stage 8 reductions, which lowered three Stage 7 Blockers to Major.

---

## Prioritized action items

### 🔴 Blocker

| # | Action | Lines | Notes |
|---|---|---|---|
| A1 | **Fix global `DELETE blob`.** Record it as §9 #25 (C, Open). Recommended: return 405 `UNSUPPORTED` and let GC be the only reclaimer. The alternative is a per-repo, reference-checked delete under `gcLock`. Add the rule as an invariant next to D5, and state the cross-repo blob read policy near L176. | L82, L99, L177, L245 | Code-confirmed. Run `make conformance` before committing: whether suite v1.1.1 accepts 405 has not been checked. |
| A5 | **Make `manifest_blobs` a separate prerequisite item.** Fill it from the `extractDigests` set (schema 1 `fsLayers`, foreign layers, children), not `ParseManifest`; otherwise GC deletes live blobs. Specify the DDL, a `kind` column, the backfill migration and its upgrade test, and whether it becomes GC's only mark source. Fix the L562 independence claim. Do not add it until A2 is fixed. | L562-563, L580-581, L621 | Raised by 5 reviewers. Data-loss risk per CB-B3. |
| A6 | **Specify routing for new admin paths.** `/api/repos/{name}/manifests/{ref}/size`, `/…/referrers` and `/api/scan/{name}/{ref}` cannot be dispatched today (`routing.go:47`). Choose a marker-plus-suffix route kind or flat `/api/size/*`-style paths, and extend the §4 shadowing note. | L630, L671, L727 | Blocks S2, S3 and S4. |
| A7 | **Add a readiness block to each open roadmap item (R8-R12).** Files (Create/Modify), phases each passing `make check`, named tests, and *Accept:* criteria. Move the R8 design out of S4 (L702-706) into R8 and decide: missing-subject acceptance, empty-index 200, `OCI-Filters-Applied`, DDL and backfill, `manifestDoc` fields, route placement. R8 acceptance: remove `SUITE_SKIP`. | L487, L530-548, L702-706 | L487's promise of acceptance criteria is false today. |
| A8 | **R9: prevent deletion of in-flight multi-arch pushes.** Add a manifest grace period (and refresh `created_at` on re-push, `repository.go:272-279`); "referenced by an index" means same repository, transitive. State the R8 dependency. Specify `-gc-interval` defaults, overlap handling, goroutine owner and shutdown, and new `GCResult` fields. | L533-536 | — |
| A9 | **R12: redesign to fit the architecture.** `regctl` is HTTP-only, rsync breaks zero-dependency, and `VACUUM INTO` with one DB connection blocks every request. Choose a documented operator procedure, or `POST /api/backup` limited to `-backup-dir`. Snapshot the DB, then copy blobs under `gcLock.RLock`. Add a restore procedure and update README L330-331. | L547-548, L53 | — |

### 🟡 Major

| # | Action | Lines |
|---|---|---|
| A2 | Record §9 #26 (H, Open): file/row blob-existence split. Make the post-commit `SaveBlob` survive cancellation (`registry.go:310, 461`); state that D5 checks both or name one source of truth; restate L245 as a claim the code guarantees. | L99, L176, L245, L342-344 |
| A3 | Record §9 #27 (H, Open): grace period misses dedup re-uploads and mounts. Fix: `os.Chtimes` on dedup commit and mount. Reword the "residual race" paragraph. | L234, L241-245 |
| A10 | Resolve the MVP gate. With A1-A3 open, the gate is **not met**; do not mark it met. Give §9 a Status column so it works as the open-defect ledger. Move only the "Original item" prose of done R items to a changelog. | L554-560, L451-481, L489-528 |
| A11 | R10 and per-repo authorization. Either drop R10 and mark per-repo authorization and blob scoping out of scope (L31-32, L266), or split R10 (links, with its DDL, insert points, mount semantics, backfill) from a new authorization item. Fix the stale "before R1" text. | L31-32, L266, L538-541 |
| A12 | Add a one-line "why" for contested decisions only: global blobs, `MaxOpenConns=1`, stop-the-world GC, no TLS. No new section. Link or describe the token-server prototype. | L82, L89, L225, L262-265 |
| A13 | Add a short "Known limits" list in §6: GC stalls pushes (uncancellable wait), single DB connection serializes reads (`/readyz` can flip), O(files) startup walk, in-memory mark set, no read/write timeouts (deliberate deviation from AGENTS §3.10, accepted for trusted networks). Keep the existing caveats inline. | §6 |
| A14 | Fix accuracy claims: "zero-dependency" (L20); Goal 2 client list vs. CI coverage plus content discovery (L22-24); "harmless" vs. quota drift (L223); "count equals bytes" → "never lower than" (L394); "pins every fix" (L441); state what `tags` shadowing breaks (L146-148). | L20-24, L146-148, L223, L394, L441 |
| A15 | Describe what actually happens after a cancelled `Append`: the session survives; a later PATCH overwrites from the DB offset; a stale tail makes PUT fail with 400 and destroys the session. | L335-337 |
| A16 | Replace "Unchanged paths (see README)" with a link to `../README.md#admin-api`. Do not duplicate the table. Link the other README references (L267, L443). | L197, L267, L443 |
| A17 | Architecture: add `internal/auth`, `logging` and `metrics` to the diagram, plus a layering rule (`metrics` imports `handlers` and `services`); add `model` to the `services` import list. | L40-71 |
| A18 | S1 search: add `idx_manifests_digest` (the PK does not lead with `digest`); upper bound `prefix || 'g'`; define a minimum query length (trigram needs ≥3), behavior for hex-shaped names, match mode, cap semantics, ordering, FTS DDL with INSERT, UPDATE and CASCADE triggers, and backfill; serve UI results as a `/ui/search` HTML fragment, not JSON; a `testing.B` harness for p95. Consider plain `LIKE` first (YAGNI). | L571-595 |
| A19 | S2 size: define shared as "referenced by a different manifest digest", deduplicated by digest; define unique as "freed after deleting this manifest by digest, with `-gc-grace 0`"; give the mismatch and missing-row output shapes, units, the `platforms` schema, and a pinned single-platform acceptance image; reuse GC mark logic. | L611-637 |
| A20 | S3 Trivy: split into S3a (on-demand) and S3b (queue, rescans, deferred). Specify the scanner credential (L665 is stale; scans fail with anonymous pull off), the pull address from `-addr`, flags and defaults, retry and timeout limits, worker shutdown within the two-phase shutdown, an offline-DB CI job, and a single `-fail-on` threshold. | L639-681 |
| A21 | S4 artifacts: replace "verified" (L688) with integration tests or "expected"; complete the kind-detection table (in-toto, cosign tag-mode layer types, tag suffixes); derive kind on read; specify recursive delete (CTE, cycles, conformance teardown); pin helm, cosign and oras with plain-HTTP flags in `conformance.sh`. | L683-735 |
| A22 | Add the missing dependency statements: R9 after R8; S2 after A5; remove or justify "S3 depends on S2 for display". | L562-563, L536 |
| A23 | Migrations: add one line, "forward-only; stop the server and copy `data/` before upgrading". Rolling-deploy rules do not apply under single-process ownership. | L118-127 |

### 🟢 Nit

| # | Action | Lines |
|---|---|---|
| A4 | Add invariant F4: take an exclusive lock on `data/.lock` at startup and fail fast. Single ownership is stated but not enforced. | L33 |
| A24 | Add a one-sentence ID key (R/S/D/F, §9 numbers) to the introduction. | L9-12 |
| A25 | Add a two-sentence problem statement to §1, or skip. Add a non-goal: no image or Kubernetes packaging. | L16-34 |
| A26 | Define "non-foreign" (L99); "satisfies" instead of "one of" (L102); explain why Docker Desktop needs a non-loopback bind (L267); "handy in tests" → "tests rely on this" (L317). | various |
| A27 | Note that `remote_addr` behind a TLS proxy is the proxy's address. | L259, L473 |
| A28 | Style in §11: define "live subject"; remove speculation (Trivy server mode, SBOM → S3, lazy uncompressed size); use one label (*Accept:*); remove contractions. | §11 |
| A29 | Decide whether to keep accepting schema 1 manifests, which bypass D5 (behavior change; out of scope for a doc pass). | L163 |

### Rejected or deferred (Stage 8 rationale)
- Full Alternatives section (D-B1/S-B1) → reduced to A12.
- Risks register with IDs (D-B3/S-M1) → reduced to A13.
- Measured-scale target → deferred until measured.
- `TAG_INVALID` (D-N3) → rejected: not in OCI Distribution v1.1.
- Trusted-proxy option (D-N6) → rejected, YAGNI; A27 note only.
- Pinning the doc to a SHA (Y-N1/S-N5) → rejected.
- Spelling sweep (Y-N9) → rejected (minimal diffs, AGENTS §2).
- Heading, fence and table nits (S-N1, N4-N7) → rejected.
- Duplicate admin API table (S-M3) → rejected in favor of A16.
- Marking the MVP gate met (ZO-9) → rejected (A10).
- Optional redesigns, not required for this pass:
  - IC-2: lock-free GC;
  - IC-5: `os.Link` commit;
  - IC-6: `Append` truncate and resume;
  - IC-7: read/write pools;
  - IC-8: `/-/` route separator, the candidate answer for A6;
  - IC-9: per-process scanner token, the candidate for A20;
  - IC-11: inject `gcLock`.

---

## Traceability matrix

| Action | Stage 5 | Stage 6 | Stage 7 | Stage 8 | Stage 9 |
|---|---|---|---|---|---|
| A1 | — | — | D-B2 | E1, C3 | CB-M7 |
| A2 | IC-4 | — | D-M3, Y-M6 | E2 | — |
| A3 | IC-1 | — | D-M4 | E3 | — |
| A4 | — | — | D-M5, Y-N4 | E4 | — |
| A5 | ZO-1, ZO-2, IC-3 | #1 | — | C3 | IR-3, IR-11, CB-B3 |
| A6 | IC-8 (candidate) | #4 | — | C4 | IR-2, CB-B1 |
| A7 | — | #2 | — | R5 | IR-1, IR-4, IR-5, CB-M1, CB-N8, ST-1, ST-37 |
| A8 | — | #5 | — | E5 | IR-6, IR-7, CB-M6, CB-N2, ST-6 |
| A9 | ZO-7 | — | — | unchanged | IR-10, CB-M9, ST-9 |
| A10 | ZO-8, ZO-9 | #13 | S-N7 | C1, C2 | IR-20, IR-21, CB-N1, ST-2, ST-3, ST-11 |
| A11 | ZO-6, IC-10 | #3 | S-N2 | §6 more urgent | IR-8, IR-18, CB-M7, ST-7 |
| A12 | IC-2, IC-7, IC-11 | — | D-B1, S-B1 | R1 | — |
| A13 | IC-7 | — | D-B3, S-M1, D-M6 | R2, C5 | — |
| A14 | — | #11 | D-M2, Y-M1, Y-M2, Y-M3, Y-M5, Y-M8, Y-M9 | E7 | — |
| A15 | IC-6 | #7 | D-N5, Y-M7 | E6 | — |
| A16 | — | #4, #12 | S-M3, S-N8, Y-M4 | E9, C4 | — |
| A17 | — | #14 | D-M8, D-N1 | E8 | — |
| A18 | ZO-3 | #10 | — | less urgent | IR-12, CB-B2, CB-M10, CB-M11, CB-N3, ST-14 to ST-18 |
| A19 | ZO-11 | #6 | — | less urgent | IR-13, CB-M12, CB-N4, ST-19 to ST-26 |
| A20 | ZO-4, ZO-5, IC-9 | #9 | — | less urgent | IR-14, IR-15, IR-19, CB-M13, ST-27 to ST-33 |
| A21 | ZO-12 | — | — | less urgent | IR-16, IR-17, CB-M2 to CB-M5, CB-N5 to CB-N7, ST-34 to ST-40 |
| A22 | ZO-10 | #8 | — | E5 | IR-3, ST-12 |
| A23 | — | — | D-M7 | R4 | — |
| A24 | — | — | S-N3 | R6 | — |
| A25 | ZO-14 | — | D-M1, S-M2 | R3 | — |
| A26 | — | #12 | Y-N2, Y-N3, Y-N5, Y-N6, Y-N7, Y-N8 | — | — |
| A27 | — | — | D-N6 | reject → note | — |
| A28 | ZO-13 | — | — | — | ST-5, ST-10, ST-13, ST-22, ST-28, ST-39 |
| A29 | — | — | D-N2 | reject (behavior change) | — |
| Rejected | — | — | D-N3, D-N4*, S-N1, S-N4, S-N5, S-N6, Y-N1, Y-N9 | §4 | — |

\* D-N4 (GC upload expiry does not take the session lock) was not adjudicated by Stage 8. Verify whether `-upload-ttl` makes it unreachable, and treat it as a possible bug if not.

---

## Suggested order of work
1. Code fixes with regression tests for A1, A2 and A3, each as its own `fix:` change. Then add §9 rows #25-#27 and the A10 Status column.
2. The about 40-60-line doc pass on §1-§9: A4, A10-A17, A23-A27.
3. Before starting any R or S item, write its readiness block (A5-A9, A18-A22) and get the spec approved, per AGENTS.md §1.
