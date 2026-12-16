# Stage 6: Comprehension Test

**Target:** `docs/DEVELOPMENT_SPEC.md`. FeatureRange 1-484, DetailedRange 485-735.
**Reviewer:** `egm-comprehension` (Mode: REVIEW, no document standard, no Goldfish context; target only)

### What this proposes
The document specifies Foundry, a single-binary OCI registry for local development and small trusted networks. It covers the binary's guaranteed behaviour, the database and filesystem invariants, and the engineering rules for changing the code. It lists 24 review defects, all marked resolved. The roadmap has R1-R7 done and R8-R12 still open: referrers API, GC policy, per-repository blob links, Accept negotiation and online backup. Once the MVP gate in §11 is met, four product features follow: search (S1), image size analysis (S2), Trivy vulnerability scanning (S3) and first-class OCI artifacts (S4).

### How the existing system works, per this document
`cmd/registry` wires chi handlers for /v2, /api and /ui. Under them sit SQL services backed by SQLite (one connection, WAL mode) and content-addressed blob and upload stores on the filesystem under `data/`. Manifests are scoped to a repository, and blobs are shared across all repositories. Repository names containing `/` are routed by a custom wildcard dispatcher. Validation happens at the HTTP boundary and again in storage. GC marks the blobs that manifests reference and sweeps the rest after a grace period, holding an RWMutex so it cannot run during a manifest write. Optional Basic auth (bcrypt htpasswd, anonymous pull by default), CSRF checks, slog logging, Prometheus metrics, size limits and quotas, and two-phase shutdown that cancels contexts are all in place.

### Findings

1. **Severity:** Major
   **Affected Scope:** §11 dependency statement (line 562) vs. S2 Design (line 621)
   **Discrepancy Description & Rationale:** Line 562 says "S1 and S2 are independent and can start in either order." S2's design (line 621) says its numbers come from "the `manifest_blobs` table from S1", so S2 depends on S1's table. A reader planning the work cannot tell which statement is true, or whether S2 should create that table itself if it ships first.

2. **Severity:** Major
   **Affected Scope:** §10 preamble (line 487) vs. R3, R5-R12 (lines 505-548)
   **Discrepancy Description & Rationale:** Line 487 says "Each item lists its acceptance criteria." Only R1, R2 and R4 have an *Accept:* clause. The open items R8-R12, the ones a new engineer would actually pick up, have none. For example, R10 does not say what reads must be rejected once the link table exists, and R12 does not define a correct backup.

3. **Severity:** Major
   **Affected Scope:** §1 Non-goals (lines 31-32), §6.3 (line 266), R10 (lines 538-541)
   **Discrepancy Description & Rationale:** §1 and §6.3 say there is no per-repository authorization "until R10", which reads as if R10 delivers it. R10 only adds a `repository_blobs` link table, and says it is "required before R1 becomes meaningful for per-repo access control." No roadmap item covers per-repository authorization itself, so it is unclear where it is planned. The sentence also calls R1 a future step although R1 is done.

4. **Severity:** Major
   **Affected Scope:** §5.3 Admin API (line 197), with §4 (lines 133-136), S2 (line 630), S3 (line 671), S4 (line 727)
   **Discrepancy Description & Rationale:** "Unchanged paths (see README)" does not list or link any admin API paths, and "unchanged" refers to an earlier version the reader never sees. §4 lists wildcard prefixes (`/api/repos/*`, `/api/tags/*`, `/api/manifests/*`), but the stretch goals add `/api/repos/{name}/manifests/{ref}/size`, `/api/scan/{name}/{ref}` and `/api/repos/{name}/manifests/{ref}/referrers`. The `{name}` placeholders cannot be read under §4's rules, because names contain `/`, and §4 lets a route have a suffix or a marker but not both. A reader cannot tell how these new paths would be dispatched or how they relate to the existing `/api/manifests/*` routes.

5. **Severity:** Major
   **Affected Scope:** R9 (lines 533-536), S4 gap table (line 699), §10 ordering
   **Discrepancy Description & Rationale:** R9 says it "must not delete referrers whose `subject` is still alive." The only design that stores `subject` is in R8/S4 (`subject_digest` column, lines 702-706). R9 does not list R8 as a prerequisite, though R8 names its own dependents ("Prerequisite for S4"). Nothing stops someone from building R9 first, which would delete untagged signatures, the exact problem S4 warns about.

6. **Severity:** Major
   **Affected Scope:** S2 Definitions and Acceptance (lines 613-614, 634-637)
   **Discrepancy Description & Rationale:** "Unique bytes = what deleting this image could free in GC" leaves three things unclear:
   - "Deleting this image" could mean deleting a tag or deleting a manifest. Per §5.2 and §6.2, deleting a tag leaves the manifest and its blobs alive, so GC frees nothing.
   - Per D1, the same manifest digest can exist in several repositories. Shared bytes are defined over "another manifest in the registry", and it is not said whether the same digest in another repository counts as another manifest.
   - Unique bytes include the config, but shared bytes count only layers. GC also skips blobs younger than the grace period.

   With these open, the acceptance check "unique matches GC's freed bytes" cannot be checked reliably.

7. **Severity:** Major
   **Affected Scope:** §6.6 cancelled Append (lines 336-337)
   **Discrepancy Description & Rationale:** "A cancelled `Append` leaves the session's file in an unknown state relative to its DB offset" stops there. The document does not say what happens next: whether the session is discarded (as §6.8 does for size rejections), whether a later PATCH at the DB offset is trusted, or whether only the PUT digest check catches the problem. A reader cannot tell whether this is handled or a known gap.

8. **Severity:** Nit
   **Affected Scope:** §11 dependency line (line 563), S3 (lines 639-681)
   **Discrepancy Description & Rationale:** "S3 depends on S2's size data only for display" is never explained. The S3 section does not mention size data anywhere.

9. **Severity:** Nit
   **Affected Scope:** S3 Operational constraints (lines 665-666)
   **Discrepancy Description & Rationale:** "Once R1 lands" is stale, since R1 is done. The document also does not say how the scanner would get a credential, given single-role htpasswd and anonymous pull on by default. Separately, `trivy image ... localhost:<port>` assumes the server listens on loopback, but `-addr` can bind it elsewhere.

10. **Severity:** Nit
    **Affected Scope:** S1 Design (lines 577-578)
    **Discrepancy Description & Rationale:** Digests are detected "by shape" (8 or more hex characters). The document does not say what happens without a `type=` parameter when a repository or tag name is itself all hex (for example a tag `deadbeef`): is it searched as a digest only, or as both? The p95 target (line 595) gives no reference hardware.

11. **Severity:** Nit
    **Affected Scope:** §4 Known ambiguity (lines 146-148)
    **Discrepancy Description & Rationale:** The document mentions a `/tags` suffix route under `/api/repos/*` and `/ui/repo/*`, but never lists the routes under those prefixes. A reader cannot check whether other suffixes cause the same shadowing.

12. **Severity:** Nit
    **Affected Scope:** Lines 197, 267, 443 (README references); line 5 and line 209 ("the review", "the original code")
    **Discrepancy Description & Rationale:** The document sends readers to "the README" and a "README note on Docker Desktop" without a link or path. It never explains why binding to all interfaces is needed for Docker Desktop. "The November 2026 review/hardening pass" and "the original code" assume history the reader does not have; §9 covers only part of it.

13. **Severity:** Nit
    **Affected Scope:** §11 MVP definition (lines 555-560)
    **Discrepancy Description & Rationale:** By the document's own record, every gate condition seems met: §9 has no open C or H defects, R1, R2 and R7 are done, and §7/§8 make `make check` the CI gate. The document never says whether the MVP is reached and stretch work may start, and it does not say where open C/H defects would be tracked.

14. **Severity:** Nit
    **Affected Scope:** Header Scope (line 7) and §2 diagram vs. §8 paths (lines 436-441)
    **Discrepancy Description & Rationale:** §2 uses short package names (`handlers`, `services`, `storage`), while §8 uses `internal/registry/storage`, `internal/registry/services` and so on. The mapping can be guessed but is never stated, and `ui`/`web` have no paths at all.

### Verdict
The FeatureRange (sections 1-9) can be paraphrased and its terms are mostly defined; its main gaps are the unlisted admin API paths and the unexplained cancelled-Append state. The DetailedRange (sections 10-11) has the larger problems: the S1/S2 independence claim contradicts S2's design, R9's dependency on R8 is not stated, the R10/authorization wording is confusing, the unique-bytes acceptance criterion is ambiguous, and the open roadmap items lack the acceptance criteria the section promises. None of these is a Blocker, but the Major findings should be fixed before anyone works from sections 10-11.
