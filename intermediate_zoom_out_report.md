# Stage 8: Intermediate Zoom Out

**Target:** `docs/DEVELOPMENT_SPEC.md` (lines 1-735, unedited since Stage 5)
**Context:** `AGENTS.md`, `README.md`, `zoom_out_report.md`, `comprehension_report.md`, `critic_report.md`
**Reviewer:** `egm-zoom-out` (zoom-out-standard)

**Verdict:** changes requested. Adopt about a third of the Stage 6 and 7 proposals, mostly as one-line corrections; reduce or reject the rest.

**Code checks by the reviewer:**
- `deleteBlob` (`handlers/registry.go:191-215`) ignores `name`, has no reference check and takes no `gcLock`.
- `server.go:122-135`: Read/Write timeouts are intentionally unset.
- No `flock` exists anywhere in the Go code.
- `metrics/metrics.go:18-19` imports `handlers` and `services`.
- `registry.go:310` and `:461` call `SaveBlob(r.Context())` after the commit.
- After a cancelled non-limit `Append`, the session is kept. `PutAt` hashes the whole file, so stale bytes past the offset cause `ErrSizeMismatch`: the PUT gets 400 and the session is discarded (`upload.go:66-94`, `blob.go:122-144`).

## 1. Scope and bloat
The Critic applied the feature-spec standard to a living spec, which its structural reviewer also noted. That mismatch drives most of the proposed bloat: an Alternatives section rated Blocker, a Risks table with IDs, a Problem Statement, a migration rollback policy, an admin API table, and formatting nits. Adopted as written, they would add about 150-200 lines and two new ID schemes, while ZO-8 is trying to shrink §9 and §10. The Critic's real value is three code defects (D-B2, D-M3, D-M4). They belong in the spec as open defect rows and corrected invariant wording, and in code as bug fixes with regression tests (AGENTS.md §1.5).

## 2. Essential (adopt)
| ID | Sev | Change | Lines |
|---|---|---|---|
| E1 | Major | D-B2: global `DELETE blob`. Add §9 #25 (C, Open) and a §5.2 rule. Prefer option (b), 405 `UNSUPPORTED` with GC as the only reclaimer: it deletes code and needs no reference index. Verify with `make conformance` first; whether suite v1.1.1 accepts 405 is unchecked. | L177, L99, L245 |
| E2 | Major | D-M3 + IC-4: file and row disagree about whether a blob exists. Add §9 #26 (H, Open). Restate L245 as a claim the code guarantees. Make the post-commit `SaveBlob` survive cancellation (one sentence in §6.6; no code-level detail in the spec). | L99, L176, L245, L342-344 |
| E3 | Major | D-M4 + IC-1: grace period misses dedup re-uploads and mounts. Add §9 #27 (H, Open). Fix with `Chtimes`; reject `last_referenced_at` (needs a migration, and HEAD becomes a DB write). | L234, L241-245 |
| E4 | Nit | D-M5: add invariant F4 and a startup lock file for single `data/` ownership. | L33 |
| E5 | Nit | Stage 6 #5: R9 lists R8 as a prerequisite. | L533-536 |
| E6 | Nit | Stage 6 #7 / D-N5 / Y-M7 / IC-6: describe the actual post-cancel `Append` behavior (session survives; a later PATCH overwrites from the offset; a stale tail makes PUT fail with 400 and the session is destroyed). The truncate fix is optional code work. | L335-337 |
| E7 | Nit | Accuracy fixes: Y-M1 (L20), D-M2/Y-M2 (L22-24, include content discovery), Y-M5 (L223), Y-M8 (L394), Y-M9 (L441), Y-M3 (L146-148). | various |
| E8 | Nit | D-M8: add `auth`, `logging`, `metrics` to the diagram, plus one layering rule. | L40-71 |
| E9 | Nit | Replace "Unchanged paths (see README)" with a link to `../README.md#admin-api`. Reject the duplicate API table (it would drift). | L197, L267, L443 |

## 3. Reduce
- **R1 (D-B1/S-B1, Blocker → Major at most):** no new section. Add a one-line "why" for the contested decisions only: global blobs (L82), `MaxOpenConns=1` (L89), stop-the-world GC (L225), no TLS. Reject "new registry vs. distribution/zot".
- **R2 (D-B3/S-M1):** keep caveats inline. Add one short "Known limits" list in §6: GC stalls pushes, one DB connection, an O(files) startup walk, in-memory mark sets, no read/write timeouts (folds in D-M6 as an accepted limit). Reject the minimum-rate/connection-cap mechanism (YAGNI). Reject a "measured scale" until someone measures it.
- **R3 (D-M1/S-M2):** at most two sentences in §1, or skip.
- **R4 (D-M7):** one line: "forward-only; stop the server and copy `data/` before upgrading". Rolling-deploy rules do not apply under single-process ownership. Reject the automatic DB copy.
- **R5 (Stage 6 #2):** acceptance criteria for open items R8, R9, R11 and R12 only (plus R10 if kept). Do not backfill done items.
- **R6 (S-N3):** one-sentence ID key in the introduction. Reject S-N1, S-N4, S-N5, S-N6 and S-N7.

## 4. Reject
- **D-N3 `TAG_INVALID`:** OCI Distribution v1.1 does not define it (it is from the Docker v2 API). `MANIFEST_INVALID` stands.
- **D-N6 trusted-proxy option:** YAGNI. At most a one-line note.
- **Y-N1/S-N5 pin to a commit SHA:** goes stale on the next commit.
- **Y-N9 spelling sweep:** churn; AGENTS.md §2 asks for minimal diffs.
- **S-N7, Stage 6 #11:** drop. Stage 6 #14 only as one sentence.
- **D-N2 reject schema 1:** a behavior change, not a doc fix; L99 already scopes D5 to schema 2.

## 5. Conflicts between proposals
- **C1 (Blocker for the edit plan): ZO-9 vs. E1-E3.** With open C/H defects, the §11 MVP gate (L557) is **not met**. Do not apply ZO-9. §9 needs a Status column to track open defects (Stage 6 #13).
- **C2 (Major): ZO-8 vs. C1.** Keep §9 as a compact ledger (number, severity, finding, status). Move only the "Original item" prose of done R items to a changelog.
- **C3 (Major): ZO-2 vs. D-B2 option (a), IC-2, IC-4.** A reference index now would add a third source of truth before E2 is fixed. Option (b) keeps `manifest_blobs` a stretch prerequisite.
- **C4 (Nit): S-M3 vs. Stage 6 #4.** The link is enough. Stage 6 #4's `{name}` routing point (L630, L671, L727) becomes an open question for the first S item that adds such a path (IC-8's separator is the candidate answer).
- **C5 (Nit): S-M1 vs. ZO-13.** Locality wins; no risk-ID indirection.

## 6. Change in urgency of Stage 5 findings
- **More urgent:**
  - ZO-6/IC-10 (raised by four reviewers): drop R10, mark per-repo authorization and blob reads out of scope (L31-32, L266), and state the read policy near L176.
  - IC-1/IC-4: confirmed and now E2/E3.
  - ZO-2: as a constraint (C3).
  - IC-7: goes into Known limits only.
- **Less urgent:**
  - ZO-9: reversed.
  - ZO-3, ZO-4, ZO-5/IC-9, ZO-10, ZO-11, ZO-12: stretch work is blocked until E1-E3 close, so make one-line corrections only.
  - IC-2 and IC-11: not needed under option (b).
- **Unchanged:** ZO-7, ZO-13, ZO-14.

## Net edit budget
About 40-60 changed lines. Section structure unchanged.
