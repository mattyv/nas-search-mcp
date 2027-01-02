# Decisions log

This log records accepted choices, provisional choices, and their reasons. **Accepted** means chosen; **provisional** means chosen for a pilot and still subject to validation; **deferred** means not implemented. Acceptance does not imply that every requirement is complete.

When a material choice changes, add an entry that explains the context, decision, consequence, and available evidence. Preserve superseded choices and link them to their replacements. This public log records product and technical decisions, not private deployment details or operational history.

Evidence should point to reproducible tests, Dafny proofs, CI checks, or clearly labeled synthetic/development benchmarks. Measure the target device privately before making deployment or performance claims.

## D001 — Run the service on the target NAS

**Status:** Accepted

The target is a Synology DS220+ with an Intel Celeron J4025 and 2 GB RAM. The service, index, extraction, and embeddings should run on this device without hardware upgrades or a second machine. This constrains memory, concurrency, and model size; small-pilot results cannot establish full-library performance.

## D002 — Build a focused custom service

**Status:** Accepted

No evaluated product met the combined hardware, search, and MCP requirements. A focused implementation gives control over resource use and verification, with the consequence that the project owns ongoing maintenance.

## D003 — Use Dafny, TDD, and parallel work

**Status:** Accepted

Use compiled Dafny for application logic where practical, test behavior changes before implementation, and delegate independent tasks when useful. Use Go and Python for protocol, database, operating-system, extraction, and model adapters where Dafny is impractical. Prove the core's specified properties and test adapters separately; do not describe the entire system as formally verified. See [AGENTS.md](../AGENTS.md), [core](../core/), and [core tests](../core_tests/).

## D004 — Use SQLite FTS5 and sqlite-vec

**Status:** Accepted

Use one SQLite database for metadata, chunks, keyword search, and vectors. This keeps deployment small. Exact vector scans trade simplicity for increasing latency as collections grow; revisit the index after measuring real workloads.

## D005 — Use free local embeddings by default

**Status:** Accepted for text; provisional for photos

Use BGE-small English embeddings for documents/code and optional CLIP vision/text embeddings for photos. Paid APIs must not be required for ordinary search. Initial model downloads need internet access; cached models process content locally. Assistant providers may receive passages returned by search.

## D006 — Serialize extraction and model workers

**Status:** Provisional

Use serialized CPU workers and small batches to limit peak memory. Avoid keeping text and photo models resident together. This reduces concurrent memory demand but adds model-loading overhead; validate compatibility on the target hardware.

## D007 — Expose read-only, authenticated MCP tools

**Status:** Accepted

Require authentication for MCP requests, keep original files read-only, and store writable index/model data separately. A health endpoint reports process health only. Support local bearer-token clients and an optional separate OAuth listener. Client and cloud connectivity need validation independently of server compatibility. See [client setup](../docs/clients.md).

## D008 — Limit searchable sources and begin with a pilot

**Status:** Accepted

Mount only source folders authorized by the owner, verify their physical paths during deployment, and begin with a small pilot. Skip unsupported formats, hidden/dependency/build directories, symlinks, known backup folders, and oversized files. All-format search is an aspiration, not current coverage. See [coverage](../README.md#coverage-and-limits).

## D009 — Scan periodically and replace changed index entries

**Status:** Accepted

Scan at startup and periodically. Use content fingerprints to detect changes, replace per-file entries transactionally, and remove deleted files after a successful walk. Search reflects completed scans, not immediate filesystem changes; watchers and whole-library scalability testing are deferred.

## D010 — Preserve existing network access

**Status:** Accepted

Preserve the owner's existing work Tailscale connection, routing, and local-LAN access. Do not change accounts or exit nodes to make the service work. Configure remote access separately and test it without disrupting other services.

## D011 — Bound container resources

**Status:** Accepted

Configure a 1 GiB aggregate memory limit, no additional swap allowance, and one-CPU affinity for the target environment. Retain a read-only root filesystem, read-only source mounts, dropped capabilities, and no-new-privileges. These settings bound use but do not promise performance or guarantee that every model fits.

## D012 — Verify and publish through CI

**Status:** Accepted

CI verifies Dafny, checks generated code, runs Go and Python tests, and builds the container. Publish an image only after successful verification. Pin dependencies and retain generated Go so container builds do not require Dafny.

## D013 — Report progress and preserve measurement evidence

**Status:** Accepted

State the scope and uncertainty of estimates. Distinguish development measurements from target-device measurements, preserve reproducible evidence, and do not extrapolate pilot measurements into whole-library guarantees.

## D014 — Install clients without shell token exports

**Status:** Accepted

Provide client and NAS installers. Keep bearer tokens in protected files, preserve existing client settings, make replacements explicit, retain backups, and test rollback. The stdio bridge serves this stateless MCP service; it is not a general bridge for every MCP transport feature.

## D015 — Read complete documents and retrieve originals

**Status:** Accepted

Provide bounded `read_document` continuation batches and `fetch_file` byte batches with source-version checks. Retain the source-size limit and distinguish OCR text from original bytes. Use free English OCR for PDFs when needed. OCR is a parser adapter, not a guarantee of complete or accurate text. Client attachment support varies.

## D016 — Hide obsolete browse paths and reject blocking file types

**Status:** Accepted

Filter browse results through root-confined opens and reject files replaced by blocking special files before reading. Bound candidate queries. Tests cover the regressions; Python extraction still requires separate concurrent-replacement protections.

## D017 — Retry unusable PDF text layers with OCR

**Status:** Accepted

Allow callers to force OCR for PDFs and retry suspicious embedded text when OCR is enabled. Preserve embedded text if OCR gives no useful replacement. The quality check is a heuristic; OCR can recover printed words but does not interpret sheet music. Expose scan stage and current-file diagnostics without presenting them as a completion estimate.

## D018 — Save originals through a client-local tool

**Status:** Accepted

Expose `download_file` through the stdio bridge. Save on the bridge host, require an absolute path in an existing directory, refuse overwrites, and use private temporary files with atomic publication and source-version checks. This writes on the client computer; the NAS remains read-only and local writes use the bridge user's permissions.

## D019 — Isolate photo-search experiments

**Status:** Accepted pilot approach; target fit and search quality provisional

Reuse local CLIP models through an isolated photo-only pilot with its own data directory and read-only source. Preserve the document service and index. Measure memory, indexing time, model failures, and descriptive quality before expanding. Image search does not provide face recognition or photo OCR. Development smoke tests do not establish target-device compatibility.

## D020 — Retain embedding models for a configurable idle period

**Status:** Accepted

Retain a serialized worker for five idle minutes by default, configurable through `NAS_MODEL_KEEPALIVE_MINUTES`; zero disables reuse. Keep one model resident at a time and release it before switching model types or extracting documents. This can reduce repeated load time but may increase memory residency; target-device benefits remain unvalidated.

## D021 — Add a separate OAuth connector

**Status:** Accepted

Keep the bearer-token listener private and provide a separate OAuth listener for Claude web/mobile. Use PKCE, password verification, explicit consent, CSRF protection, bounded sessions/tokens/requests, and revocation. Limit file access to explicitly configured folders and reject symlinks. OAuth and filesystem adapters are tested Go code outside the Dafny proof boundary.

## D022 — Show originals through expiring links

**Status:** Accepted

Offer links only when a link origin is configured. Bind each random link to one path and source version, expire it, enforce size/rate/concurrency limits, and serve only safe inline MIME types. Links avoid sending full originals through the model but require careful browser and filesystem handling. The initial capability-link-only public access was superseded by D030.

## D023 — Request checked main upgrades through MCP

**Status:** Accepted; superseded in part by D030

Expose optional upgrade tools to authenticated clients. Keep Docker and root execution outside the search container; use a fixed-action queue and a protected host worker. The worker verifies the exact current commit before installing its pinned image. Enabling upgrades grants the capability to every authenticated client, so disclose it and keep it disabled when clients need search-only access. Rollback covers image/configuration, not database schemas.

## D024 — Resume interrupted protected setup

**Status:** Accepted

Create protected host state rather than trusting a user-writable deployment tree. Resume only when trusted ancestors, root-owned settings, worker, and queue are complete. Preserve saved configuration; default setup refuses an existing protected target. The host worker does not self-update and requires separate administrator maintenance.

## D025 — Preserve active connector settings during upgrades

**Status:** Accepted

Discover the active Compose directory when no source is specified, preserve explicit overrides, and verify OAuth metadata and anonymous MCP challenges when OAuth is configured. Provide a root-only repair path with a private backup and rollback. These Docker, filesystem, and HTTP operations are adapters outside the proof boundary.

## D026 — Preserve access restrictions and writable-mount separation

**Status:** Accepted

Keep empty/missing allowlists deny-all, authorize only deliberately selected roots, and require source roots to be disjoint from writable index and queue directories. Neutralize inherited environment overrides so the settings validated are the settings deployed. Preserve LAN access while configuring bind addresses.

## D027 — Isolate login failures and request budgets

**Status:** Accepted

Track password failures per bounded login session rather than globally. Separate anonymous OAuth admission from authenticated MCP budgets, validate credentials before charging the authenticated budget, and honor cancellation while waiting. This reduces one source of starvation but cannot guarantee availability under sustained resource attacks.

After iPhone reconnects still failed on the first call, a regression reproduced authenticated request bursts exhausting a shared protocol budget. The accepted fix charges only tool calls and invalid methods against a per-token 5/s, burst-60 budget; initialize, ping, tool discovery, and notifications are exempt. The user confirmed an iPhone status call and search worked without 429 after release. These rate and identity checks are tested Go adapters outside the Dafny proof boundary.

## D028 — Keep the host worker alive after malformed requests

**Status:** Accepted

Reject symlinks, special files, oversized requests, and invalid JSON without following targets or terminating the worker. Quarantine malformed directories opaquely rather than traversing untrusted contents. This improves resilience; a queue writer can still cause availability problems. Worker fixes require a separate administrator update.

Regression tests reproduced worker termination and unsafe cleanup before the fix. The current runner adds separate installed and target commits, timestamps, and a fixed failure reason; it rejects duplicate deployment settings before attempting an upgrade. Replacing the root-owned runner requires an idle queue, a checked candidate, a private backup, and restart verification. Its update tests failed before the two-second stability and safe-log checks and passed afterward. A published image alone does not update a running host worker.

## D029 — Enable photo search without rebuilding document content

**Status:** Accepted; target-device performance provisional

Track photo-vector state per image so changing `NAS_PHOTOS` re-indexes photos without reprocessing documents. Keep text-model and source-root changes subject to the existing index rules. Decode HEIC/HEIF with a small upright model input. Photo search remains optional because resource use and quality depend on the target workload.

The owner chose a full authorized photo source. Its path and scope live only in protected NAS settings; enabling the setting did not restart the service. A development benchmark found peak photo-indexing memory below the 1 GiB container limit and ranked the expected image first for 17 of 18 test queries. That does not establish indexing time or memory headroom for the full collection on the NAS. Earlier photo-only pilot remains available for a smaller measurement.

## D030 — Require owner sign-in for public links and upgrades

**Status:** Accepted

Public upgrade requests return a short-lived approval link. Fresh browser OAuth sign-in and an explicit approval click queue the fixed upgrade; the password never goes through model arguments. Public file links require separate browser OAuth sign-in scoped to each link. Browser grants use a distinct resource and are checked for revocation on every request. Private bearer clients retain their existing behavior. This supersedes D023's tool-description-only confirmation and D022's unauthenticated public links. The OAuth and browser handlers are tested Go adapters outside the Dafny proof boundary.

Browser integration tests cover authorization, target binding, revocation, forged approvals, CSRF, cross-origin requests, expiry, and replay. The Go race suite passes locally. Public NAS behavior remains unvalidated until this version is deployed.

## D031 — Keep deployment identity outside the public checkout

**Status:** Accepted; public history rewritten 2026-10-16

Use generic paths, folder labels, and network examples in tracked configuration, tests, and documentation. Keep actual source paths, public issuer, numeric user, and credentials in the root-only NAS settings. Preserve the existing logical folder label privately during the migration so the index does not need rebuilding. The owner chose to keep the repository public so credential-free verified upgrades remain available. Current checkout scans and installer tests support the new generic configuration; old public commits require a separately reviewed history rewrite. Rewriting Git history changes commit IDs and does not erase third-party caches or forks.

**2026-10-16 history rewrite:** With the owner's approval, every branch was rewritten to replace the Tailscale hostname, tailnet and public addresses, Tailscale user ID, physical source paths, personal folder label, DSM user ID, VPN handoff reference, a personal document anecdote and a course name with generic values, then force-pushed with leases on the previous commits. A scan of all rewritten commits and messages found none of those values; no credentials had been committed. The rewritten main differs from the previous main only in a renamed test folder; Dafny verification, the Go race suite and 207 Python tests pass on it. Limits: GitHub keeps the closed pull requests' original commits, which only GitHub Support can remove; the `v0.1.0` tag still points to an original commit because the session could not update tags; existing clones must be reset to the new history.

## D032 — Register only an explicit ChatGPT callback

**Status:** Provisional; live ChatGPT connection unvalidated

The ChatGPT plugin builder can use the existing pre-registered OAuth client, but its callback differs from Claude's. Accept one exact ChatGPT callback only when its URL is set in private deployment settings. Keep authorization-code PKCE and the existing protected-resource challenge; do not add open dynamic registration merely to satisfy the builder's DCR option. This adds a second trusted redirect to the same public client ID, so the owner must review that exact callback before deployment. Configuration and OAuth tests establish local behavior; live sign-in and tool calls remain to be checked.

## D033 — Measure file-fetch latency without logging file identity

**Status:** Provisional; diagnostic release not deployed

An active full-library scan caused high disk wait, and one public MCP request took about three minutes, but current logs do not identify its tool or slow step. Add timing for file open, stat, MIME detection, range read, and final stat without logging paths, content, versions, or credentials. This distinguishes filesystem delay from transport delay before changing scan pacing. The local regression test checks timing fields and log privacy; actual target-device latency remains unmeasured with this change.

## D034 — Reserve public MCP capacity for control calls

**Status:** Accepted locally; NAS deployment unvalidated

The public connector returned `work_busy` while two long requests occupied both admission slots; this blocked `upgrade_status` and `upgrade_from_main` even though neither needs the model worker. Keep the total active limit at two, with one slot for ordinary work and one for MCP setup, `index_status`, and upgrade calls. Classify only bounded, parsed JSON-RPC requests after OAuth and body-size checks. The control slot guarantees admission under ordinary-work saturation, not completion when the NAS disk or database is slow. A regression test holds normal work open and confirms those calls proceed; the previous implementation failed that test.

## D035 — Pace file checks during full scans

**Status:** Accepted locally; target-device latency unvalidated

Pause before each authorized, supported file is read during a scan, including unchanged files. The Synology container defaults to two seconds per file; a private setting can change it or set zero to disable pacing. This reduces bursts of source reads, snapshots, and hashing that coincide with slow connector responses on a 2 GB NAS. The wait respects cancellation and does not hold the model worker gate. It preserves already indexed files when a scan stops during a wait, and does not promote an incomplete extraction revision. At two seconds, 10,000 eligible files add about 5½ hours to a complete scan. The choice favors connector availability over freshness; only target-device measurement can establish whether it resolves the public HTTPS failures. The timer and filesystem behavior are operating-system adapters outside Dafny verification.

## D036 — Accept a bounded OAuth display-language hint

**Status:** Accepted locally; live ChatGPT sign-in unvalidated

ChatGPT may add the standard `ui_locales` authorization parameter. The strict OAuth parameter list previously rejected the request before login. Accept one value of at most 128 bytes and ignore it because the login page is English-only. Keep exact redirect, resource, client, scope, and PKCE checks, and reject unknown parameters. A ChatGPT-style authorization and token-flow test failed before the change and passed after it; live connector sign-in still needs confirmation. This OAuth adapter is outside Dafny verification.

## D037 — Upload documents through a fresh browser session

**Status:** Superseded by D040; original behavior deployed, successful browser upload unvalidated

Offer an optional `upload_document` MCP tool that creates a short-lived, single-use browser upload page. Require a fresh OAuth browser sign-in, then an explicit file selection and upload click. Accept one PDF, TXT, Markdown, or DOCX file up to 32 MiB. Store it only in a dedicated `Documents/Uploads` directory mounted writable; keep all existing source mounts read-only. Queue targeted indexing after publication, and let the periodic full scan recover when targeted indexing cannot run. Keep the feature disabled by default and require private deployment settings to identify the verified folder and enable it.

This gives MCP users a controlled path to add documents without asking an assistant to handle the file or a password. It adds a writable location inside the authorized Documents tree and requires browser reachability of the OAuth issuer. ChatGPT's documented file handoff provides a temporary `download_url` without a guaranteed host, so server-side fetching would introduce an unbounded SSRF target; the owner chose the browser page for both ChatGPT and Claude pending a separate design. A bounded queue indexes new files without waiting for a full paced walk. A queue overflow, extraction error, or canceled scan can leave indexing until a later full pass. Implementation evidence is in `internal/upload` tests, `cmd/nas-search/upload_page_test.go`, `cmd/nas-search/upload_integration_test.go`, `internal/app/upload_index_test.go`, and `tests_install/test_nas_installer.py`; live NAS permissions, browser sign-in, and indexing freshness still require deployment validation. Upload storage, HTTP handling, filesystem checks, and index adapters are Go code outside Dafny verification; only the separately specified core properties are proved.

The NAS now advertises the upload tool, but Claude grouped it under read-only tools because its annotation described the link-creation call rather than the write flow it starts. Classify it as a non-destructive write action so clients can require approval, while retaining fresh browser sign-in and an explicit upload click. The annotation regression failed before this change and passed afterward. Keep per-call approval as the default for sensitive documents; batch approval is a separate product decision.

## D038 — List direct child folders from authorized roots

**Status:** Accepted locally; NAS deployment behavior pending

Provide a read-only `list_folders` tool for live folder navigation. Each call lists only direct child folders and returns at most 100 results; bound both elapsed time and entries examined. Show empty directories. Default to deny access unless the requested path is within an owner-authorized root, and omit hidden folders, excluded folders, and symlinks. Keep `find_files` for query-based matching of live file paths and `browse` for indexed files.

Folder navigation helps users discover sources and empty locations without pretending that the content index is a complete directory listing. Live filesystem access avoids waiting for indexing, while direct-child and resource limits keep each request focused on a small amount of work. Root confinement and filtering preserve the existing source-access boundary. Tests first failed because the application method and MCP tool did not exist, then passed with the new behavior. The focused and full Go suites and installer Python tests pass locally. The tool implementation, its limits, and path checks are filesystem adapters outside Dafny verification; target-NAS behavior remains unvalidated.

## D039 — Preserve browser origin and independent sign-in sessions

**Status:** Accepted locally; live Safari upload unvalidated

Set the upload form's referrer policy to `strict-origin`. Under the [Fetch standard](https://fetch.spec.whatwg.org/#append-a-request-origin-header), the prior `no-referrer` policy makes ordinary form POSTs send `Origin: null`, while the upload handler correctly requires the issuer origin. `strict-origin` sends only the site origin, not the private upload URL. Keep rejecting missing, null, or foreign origins and keep the browser session, CSRF, size, type, and single-use checks. Give each OAuth login page a cookie name derived from its random session, so another login page cannot overwrite or delete that page's cookie. Keep the same five-minute expiry and exact cookie/session comparison.

This restores ordinary browser uploads without accepting cross-site posts and makes concurrent connector or browser sign-ins independent. The upload header and interleaved-login regressions failed before the changes and passed afterward. HTTP header and cookie handling remain unverified Go adapters; live Safari submission and target-NAS deployment still need confirmation.

## D040 — Accept any regular file in browser uploads

**Status:** Accepted, locally tested, and user-reported live browser upload

Allow one regular file of any type, including photos and extensionless files, up to 32 MiB in the dedicated `Documents/Uploads` directory. Keep the existing short-lived single-use link, fresh OAuth browser sign-in, explicit upload click, and no-overwrite behavior. Retain content validation for PDF, TXT, Markdown, and DOCX, including rejection of malformed files in those formats. Other types can be stored and found by filename, but content indexing remains limited to supported formats. Photo visual indexing continues to follow the existing photo-search setting. This replaces D037's upload type allowlist while preserving its access and publication safeguards.

This lets users add originals that the content index cannot process and makes them discoverable by filename without implying that every file can be searched by contents. Existing scanner validation protects supported document formats, while the size limit and isolated writable folder bound the upload path. The new file-type test failed before implementation and passed afterward; the browser flow also accepts a photo in local tests. A duplicate-name regression failed before the clearer conflict response and passed afterward. The owner subsequently reported a successful live file save. Upload storage, type checks, filesystem access, and indexing are Go adapters outside Dafny verification. D041 adds an optional broader placement mode; this fixed-folder mode remains the default.

## D041 — Offer indexed-source upload destinations through an isolated writer

**Status:** Provisional; local tests passed, NAS deployment unvalidated

The owner wants the assistant to choose an upload destination inside any folder already available through the configured searchable sources. Define “indexed destination” as an existing, authorized folder under a source root, including empty folders; the index stores files rather than a complete folder inventory. The assistant supplies a logical relative folder path from `browse_folders`. The MCP tool binds that path to a short-lived grant, and the fresh OAuth browser page displays the destination before the owner chooses a file and clicks Upload. The submitted form cannot change the destination. Recheck authorization at submission and in a separate writer process. An allowlisted folder's navigation ancestors do not grant upload placement. Denied, hidden, excluded, missing, and symlink folders remain unavailable. Publishing a file must not replace an existing name; moving and deleting files remain out of scope.

Keep the search/extraction container's source mounts read-only. An optional small writer container receives writable mounts only for the configured source roots and listens on a private Unix socket with no network interface. This broadens write exposure compared with D040's one-folder mount. A compromised writer could alter originals within its writable mounts despite the append-only upload API; this residual risk and the owner-confirmed destination justify keeping the mode opt-in. The container UID must have write permission in a chosen destination; the installer will not change source-folder permissions. Existing fixed-folder uploads remain available when this mode is off. Go filesystem and protocol adapters are tested but not formally verified; Dafny's relative-path predicate covers lexical validity only.

The destination-authorization test first failed because the method was absent, then passed. Writer policy, one-active-upload, and health tests also failed before their behavior was implemented, then passed. Installer tests first exposed the missing isolated-writer mount and overlapping-source preflight checks, then passed. The changed-package Go race suite, full installer suite, and Dafny build passed locally. CI and NAS behavior remain unvalidated.

## D042 — Recover host dependencies after reboot and network loss

**Status:** Accepted; adapter tests and required deployment checks apply

Container restart policies do not cover a late tunnel device or a VPN that becomes
healthy after the initial dependency wait. Provide a root boot and scheduled
recovery check for the explicitly identified VPN/Tailscale stack, search service,
upgrade worker and optional Photos broker. Restore only the standard tunnel
device, let the VPN perform its own connection retries and start its dependent
Tailscale service after health succeeds. Preserve account state, unrelated services,
images, credentials and original data. Limit automatic container interventions to
three per subsystem per rolling hour. A healthy service is not restarted.

Use protected root installations, exact project/service identities and independent
subsystem checks. Search recovery and upgrades share a deployment lock inherited
by the installer child; a crashed parent does not release exclusion while its
installer remains alive. Identify workers by root credentials, exact arguments
and process start identity before maintenance. Do not use persistent status as a
lock. Keep partial setup diagnostics for inspection. Daemon liveness is distinct
from backend readiness; scheduled checks do not establish client egress or prove
reboot/outage recovery without an authorized target-device test. OS/process/Docker
adapters remain tested, not formally proved. See [recovery](../docs/nas-recovery.md).

## D043 — Reuse Synology Photos People albums through a restricted host broker

**Status:** Accepted and locally implemented; combined CI and deployment validation pending

Prefer existing Synology Photos names, person assignments and thumbnails for
named-person lookup, avoiding a second recognition model on the 2 GB NAS. Retain
descriptive CLIP search as a separate optional feature and preserve its current
setting. Add optional MCP people lookup, person-assigned photo/video metadata and
small JPEG previews. Do not expose album mutations, database access, original
paths or public sharing links.

Go communicates over a private Unix HTTP socket; the container mounts only its
run directory read-only. The isolated upload writer does not receive this socket.
The root broker accepts only fixed read operations, typed bounded IDs and paging,
and a local account frozen from private app settings. Requests cannot choose an
account, API, method, command, path or credential. Account identity and physical
paths stay in private deployment settings. A new account is not assumed to inherit
another user's personal People library. Shared Space is outside this first scope.

Require an explicit whole Photos grant and reject any denied Photos subtree.
Compiled Dafny policy proves grant/deny requirements, denial monotonicity and
integer bounds. The host independently rereads root-private scope settings before
data requests, including after revocation. Native results must explicitly contain
the requested person. Preview reads repeat that membership check, require typed
matching photo/unit IDs and ready metadata, and return only bounded JPEG data.
Bound image dimensions before decoding and re-encode previews without embedded
metadata before returning them to MCP clients.
Face-group cover identifiers are not photo identifiers. Saved face assignments
may be incomplete or wrong; assistants must not infer identity from the preview.

Native probes establish personal People listing, explicit photo membership and
JPEG thumbnail delivery on Photos 1.9.1. The root CLI can emit successful CGI
content followed by wrapper error117; accept only the observed framed combination
and reject ambiguous/HTML responses. Temporary preview bytes stay private and are
removed after the response. Setup coordinates with upgrades, preserves environment
and source/index state, checks authenticated MCP access, and attempts prior-state
rollback. Reboot, resource use and final client display remain deployment checks.

Tests first reproduced missing tools, unsafe bounds, redirects/oversized replies,
denied-scope broker access, incorrect person membership, malformed previews,
wrapper handling, and bool/float identity aliases. Tests also cover actual Unix
HTTP, setup rollback and worker resume. Independent review found no critical
issue in those boundaries. The proof does not cover mutexes, Unicode matching,
JSON/HTTP, peer credentials, native permissions, processes, Synology responses or
JPEG decoding; those remain tested adapters. Original image data and credentials
are not test fixtures. Combined-main verification follows separately. See
[Photos setup](../docs/synology-photos.md).

Combined-current-main local verification passes 332 Python tests plus two
subtests. Eight real-Compose contracts await CI. Dafny rebuild verifies 48 combined
obligations with zero errors and executable tests; the Go race suite covers the
existing upload/approval/OAuth behavior alongside Photos. A native preview probe
confirmed bounded JPEG delivery. Final installed MCP access and client display
remain deployment checks.

## Open decisions

- When measured indexing time and latency justify expanding to larger source collections.
- Whether photo inference fits beside other workloads on the target device.
- Which additional formats, OCR languages, archives, and backups fit the resource budget.
- Which remote-access and ChatGPT cloud-connectivity routes to validate.
- Whether collection scale justifies a different vector index.


## D044 — Require owner opt-in when Photos setup widens access

Status: accepted.

The first NAS setup stopped before deployment because the existing allowlist did
not satisfy the full Photos policy. The native People API cannot enforce our
photo subfolder exclusions. Setup therefore keeps its default refusal and adds
`--grant-photos-access` as an explicit owner request to allow the whole Personal
Photos library. The flag preserves every existing denial and all other grants;
a Photos root or subtree denial still blocks setup. This extends D043 without
weakening its request-time policy.

The candidate grant becomes visible before the host readiness probe, whose
request-time policy reads the private settings. A failure before container
installation restores the original settings without restarting the healthy
service. Later failures use the existing image and settings rollback.

Evidence: three meaningful opt-in success tests first failed with the original
full-scope refusal, then passed after implementation. The helper tests also
cover denied subfolders, default refusal, dry runs, raw settings preservation,
readiness policy, and early and late rollback. The OS/settings adapter is tested,
not formally proved; the existing compiled Dafny grant/deny policy is unchanged.


## D045 — Support bounded registration for fresh OAuth MCP clients

Status: accepted; live ChatGPT reconnect validation pending.

A fresh MCP SDK client reproduced the connection failure: protected MCP returned
401, resource and authorization discovery returned 200, then `/register` returned
404 before the password page. Saved connections could continue using the
pre-registered client. The Photos upgrade did not change the OAuth handler, and
the NAS comparison confirmed its saved login settings were preserved. This
evidence identifies a fresh-client interoperability gap; it does not prove which
request caused the ChatGPT UI spinner.

Add advertised public-client registration for supported callback destinations,
with exact per-client callback binding, owner password consent, S256 PKCE and
`files:read`. Preserve existing pre-registered clients and isolate first-party
browser actions. Registration itself grants no file access and performs no
remote metadata fetch. Request size, callback count, pending lifetime, rate and
registry capacity are bounded; owner-authorized registrations persist until revocation so token expiry does
not break a saved connection. Unapproved registrations expire after fifteen
minutes. Anonymous requests can still temporarily exhaust
new-client capacity. Revoking all access removes registrations too.

The compiled Dafny policy proves required validation conditions and capacity
bounds. URL parsing, HTTP, SQLite transactions, cryptography and client UI remain
tested adapters outside the proof. A real Python MCP SDK regression failed at
registration with the old implementation before the fix was written, then passed
registration, password consent, PKCE exchange and authenticated access after the
fix. Validation: full Go race tests, 347 Python tests plus two subtests, and 54
combined Dafny verification obligations passed; eight local Compose checks were
skipped for CI. Independent review also checked wrong-password handling, client
and callback binding, browser-action isolation, old-database revocation and
reauthentication after all tokens expire.

## D046 — Reduce indexing and search cost on the DS220+

Status: provisional; measured in development only, NAS measurements pending.

A review of the hot paths found that each five-minute scan copied and hashed
every eligible file even when nothing changed, that each indexed file paid an
interpreter start plus an embedding-model reload because extraction killed the
resident worker, that the semantic query re-parsed the query vector from JSON
for every stored vector and joined every row before ranking, and that the
container was pinned to one of the two Celeron J4025 cores. An approximate
vector index was considered and rejected: an exact scan of a few hundred
thousand 384-float vectors fits this device, and the cost was in the query shape,
not the algorithm. D004 stands.

Decisions:

- **Skip unchanged files by size and modification time.** Stamps live in their own
  `stamps` table (superseded: a `stamp` column on `files`, see D047). A file whose
  stamp and photo flavour match the stored row is skipped without a copy or hash;
  otherwise the SHA-256 path runs as before and the stamp is refreshed. Files
  without a stamp are hashed once. This trusts size plus mtime as a change
  signal, which a same-size, same-mtime rewrite would defeat; `NAS_SCAN_FILE_DELAY_SECONDS`
  stays at its default until scan contention is measured again. The skip rule and
  the photo fingerprint flavour are Dafny functions (`CanSkipUnchanged`,
  `IndexedFingerprint`) with a proved property: skipping agrees with what the
  hash path would decide for the same bytes.
- **Extract through the resident worker.** When model keepalive is on, `extract`
  and `read_document` reuse the warm Python process, and the text model stays
  loaded. The worker reports its peak RSS and is recycled above
  `NAS_WORKER_MAX_RSS_MIB` (default 600), checked only after extraction replies so
  a photo run keeps CLIP resident and the first extraction afterwards recycles the
  process once. Embedding batches are passed to the model whole.
- **Run the vector query as a two-stage KNN.** Vectors are stored and queried as
  float32 blobs, the vec0 KNN path ranks on the vector table alone, and only the
  top rows are joined to `chunks` and prefix-filtered. New tables use the cosine
  metric; older tables keep L2 and the store converts the distance, which is
  identical for normalised embeddings. A narrow prefix in a large index can
  return fewer than the requested semantic hits. Prefix filters use index ranges,
  new FTS5 tables are external-content, and search checks file existence only for
  the ranked page. Existing keyword tables keep their format (superseded: an
  on-open rebuild, see D047).
- **Use both cores with low CPU shares.** Compose defaults to `NAS_CPUSET=0-1`
  and `NAS_CPU_SHARES=512`; DSM keeps priority under contention. `NAS_CPUSET=0`
  restores single-core pinning. Existing `.env` files keep their value.

Apart from the two core functions above, this is adapter code outside the Dafny
core. Evidence: 58 verification obligations and the executable core tests pass; new Go tests for stamp skipping, warm-session extraction, KNN
ordering and legacy migrations, new installer and compose tests, and query plans
showing the `files` primary key and chunk rowid lookups in use. Nothing here has
been timed on the NAS; measure scan duration, search latency and DSM
responsiveness before treating the gains as real.

## D047 — Keep the index usable by the previous release

Status: accepted.

The first NAS upgrade to the D046 build failed and rolled back. The installer log is
discarded by design, so the cause is inferred, not observed. On open, that build
rebuilt the whole keyword index and added a `stamp` column before the HTTP listener
started. The installer allowed about fifteen seconds for health before rolling back.
A rebuild of 100,000 passages took 1.5 seconds on a fast development server. A
J4025 with spinning disks and a larger index can plausibly exceed the window.

The rollback exposed a second defect. The installer restores the previous program
but not the database. The previous release writes file rows without naming columns,
so an added column makes every one of its re-index writes fail. A test reproduced
this before the fix.

Decisions:

- **Schema changes stay readable and writable by the previous release.** Add tables,
  never columns, and never rewrite an existing table on startup. Stamps move to a
  separate `stamps` table, which the previous release ignores. Existing keyword tables
  keep their format. Only new databases get the external-content table. Both formats
  work for both releases.
- **The installer waits about two minutes for the new service to answer** before
  rolling back, instead of three short tries.

Consequences: existing installs keep the larger keyword table until the index is
rebuilt in a new data directory. A database left half-migrated by the failed upgrade
still works with this release.

Evidence: new store tests run the previous release's own writes against fresh,
previous-release and half-migrated databases. The first failed before the fix with
"table files has 5 columns but 4 values were supplied". A new installer test shows a
start that answers on the twenty-first health check now succeeds. It failed before
the wait was extended. Go, Python and Dafny checks pass.

## D048 — Add shared memory, a private editor, passkeys and Jev review

Status: provisional; built and tested in development, not yet tried on the NAS, in a
real browser, with a real passkey, or against the live Jev API.

Claude web, desktop and mobile, ChatGPT and local CLIs should share project context:
what happened, where work stands, and what the owner has decided. The design is in
[shared-memory design](../docs/shared-memory-design.md); its section 0 lists the
choices below.

Decisions:

- **Journal first.** Journal entries are append-only history. Checkpoints are versioned
  snapshots of where a project stands. Memories are curated statements derived from
  entries. A memory is current only when accepted.
- **Chat-first capture.** The assistant writes when asked, and opens context at the start
  of a conversation because the owner's Claude instructions say so. No client hooks.
- **Separate container.** `nas-memory` owns `memory.sqlite3` on its own mount and has no
  access to searchable folders. The search process reaches it through a private socket
  in `<index>/memory-ipc`, as the upload writer does. Memory is off by default.
- **Assistants never confirm.** Anything an assistant writes is unverified, proposed or a
  candidate. Assistants may only dispute a memory, may not supersede an entry the owner
  confirmed, and may not write checkpoint entries through the journal. Accepting,
  rejecting, retracting and forgetting happen only in the editor. The `memory_forget`
  tool returns a link to the item in the editor and erases nothing. (Superseded during
  review: forgetting from a chat through a browser approval page on the public connector
  and directly on the LAN connector. Injected text could have driven both, so they were
  removed.)
- **The socket never trusts its caller.** The search container also runs document
  extractors, so a compromised extractor could reach the memory socket. The socket treats
  every caller as an assistant, ignores claims to be the owner, and refuses to forget.
  The editor reaches the store in-process, inside the memory container.
- **Private editor.** The editor is served only on the tailnet through `tailscale serve`,
  bound to `127.0.0.1` on the NAS, and the memory container sits on its own Compose
  network so the search container cannot reach it. Tailscale's login header identifies
  the owner, so there is no editor password; requests that arrive through Funnel are
  refused. Any process on the NAS host that can reach `127.0.0.1:8083` could present the
  header, so the host itself is trusted. POSTs need an exact Origin match. It installs to
  a phone's home screen, keeps unsent notes on the device, and keeps at most 30 recently
  viewed pages for offline reading, for up to 7 days.
- **Passkeys on the public side.** The public OAuth sign-in asks for a passkey after the
  password. `NAS_OAUTH_PASSKEYS` defaults to `enroll`: sign-in offers enrollment until the
  first passkey exists, then always asks for one. `required` forces enrollment; `off`
  disables passkeys. An IP-address issuer defaults to `off` because passkeys need a host
  name. Recovery is the host-only `reset-passkeys` command. Until the first passkey is
  registered, anyone with the password can register one, so register promptly. After a
  rollback to an earlier release, sign-in returns to password only, because that release
  ignores the passkey tables.
- **Jev gates, it does not extract.** TypeSafe's Jev scores whether an entry records
  something the owner decided or confirmed, and suggests a category. Scores at or above
  `NAS_MEMORY_ACCEPT_AT` are accepted, at or below `NAS_MEMORY_REJECT_AT` rejected, and
  the rest wait for review. Unscored candidates always wait. Only entries in
  `NAS_JEV_SCOPES` are sent (`none` sends nothing), and the owner's own entries never
  are. While Jev is unavailable, entries that need it wait and everything else proceeds.
- **No embeddings yet.** Memory and journal search are full-text. Vector search is
  deferred until measured need.

Verified core: scope visibility and boundaries, the memory status set and lifecycle
(terminal states are final), assistant limits (dispute only, no confirming, no
superseding the owner's confirmations, no checkpoint entries), socket methods (never
forget), checkpoint versions, context packing (bounded, ordered, everything kept when it
fits, the first item kept whenever it fits) and budget bounds, which project-less
memories join a context, review routing (unscored goes to review), the
external-classification gate (the owner's entries never leave), forget orphaning,
corrections, passkey modes, defaults, steps and removal (a registered passkey is always
asked for outside `off`; `required` keeps one), passkey sign counts and capacity, and
editor access. Packing does not prove the greedy choice is optimal beyond those
properties.

Accepted adapter-level rules, recorded rather than proved: the priority order of a
context package and its 14-day window for recent entries are written in the store's
queries; the editor's "edit and accept" proposes the edited memory and then rejects the
original in two steps, so a failure between them leaves both visible for the owner to
resolve; secret redaction is a pattern list that keeps commit SHAs, digests, URLs and
paths but can miss unusual secrets. Unverified adapters: SQLite storage and FTS,
the socket client and server, MCP tool handling, the editor's HTTP and JavaScript, the
WebAuthn library and ceremonies, the Jev HTTP client, secret redaction, input-format
checks, Compose and the installer.

Schema: `memory.sqlite3` is new; every table has an `extra` JSON column so later fields
need no new columns. Checkpoints are keyed by scope, project and version, and retry keys
are unique per scope, so one scope cannot detect or block another's entries. `oauth.sqlite3` gains two tables only (`oauth_passkeys`,
`oauth_passkey_flows`); the previous release ignores them.

Dependency: `github.com/go-webauthn/webauthn` v0.18.0, pinned because later releases
need Go 1.26 and the image builds with Go 1.25.

Delivery: the verified rules and the shared contract were written first; six parallel
agents built the store and socket, the MCP tools and forget approval, the editor,
passkeys, the Jev client and consolidation, and deployment, each test-first within its
own files. Decision rules the agents left inline were moved into the core during
integration. Integration wiring was written before its tests: end-to-end tests run two
assistants against the real store over the real socket.

Review: three independent reviews checked security, correctness and these project rules.
They found an assistant could un-confirm the owner's entries; the socket trusted callers'
claims to be the owner; forgetting from a chat could be driven by injected text; small
cross-scope leaks through checkpoints, retry keys and forgetting; redaction erased commit
SHAs, URLs and paths; a reject threshold of 0 was silently ignored; tool limits disagreed
with the store; consolidation stalled while Jev was down; the IP-issuer passkey default
never ran under Compose; and several decisions were inline. Each was reproduced with a
failing test and fixed by three parallel agents, with the new rules added to the core
first. Validation after fixes: 93 Dafny obligations and the executable core tests, all Go
packages with `sqlite_fts5`, the race detector on the memory, socket, consolidation,
editor and OAuth packages, and 420 Python tests (the bridge test that also fails on main
excepted). A final review confirmed each finding fixed and found three more,
fixed test-first where testable: an assistant's dispute with suggested wording was always
refused (the wording now travels in the reason), saving a checkpoint without a scope used
the default scope instead of the project's, and the editor's outbox retried refused notes
forever (now only network failures, timeouts and rate limits retry; this change has no
browser test). The socket no longer contains forget handlers at all.

Limits: no automatic capture of chats; keyword search only; nothing measured on the NAS;
the editor's offline behaviour and passkey pages are untested in real browsers.

## D049 — Let browsers send the origin on same-site form posts

Status: accepted; fixes a defect found on the NAS.

Registering the first passkey failed after the fingerprint step with `invalid_request`.
The passkey pages and the notes app told browsers `Referrer-Policy: no-referrer`. Under
the Fetch standard a form submission from such a page carries `Origin: null`, and these
pages require the real origin to stop cross-site posts. Script requests are unaffected,
which is why fetching passkey options worked and the final form post did not. Every form
in the notes app had the same fault. Tests set the Origin header themselves, so they did
not behave like a browser.

Decision: pages that host forms send `Referrer-Policy: same-origin`, which gives no
referrer to other sites and lets same-site form posts carry the real origin. The Origin
checks are unchanged, so `null` and other origins are still refused. A passkey step the
NAS cannot match to a live sign-in now shows a short page that says to start again,
instead of JSON.

Evidence: the passkey test fixture now sends the Origin a browser would, based on the
hosting page's policy; with the old header 17 passkey tests failed, and with the fix all
pass. A notes-app test submits forms with the browser-accurate origin and failed before
the fix; another confirms `null`, foreign and missing origins are still refused.
## D050 — Back up memory with a consistent copy

Status: accepted; untested on the NAS until the first scheduled run.

The memory database is the only copy of the owner's journal and decisions, and the
owner's offsite backup copies files nightly. Copying a live SQLite database can capture a
torn write. The `memory-backup` command writes a copy with SQLite's `VACUUM INTO`, which
reads one consistent snapshot while the service runs, writes it under a temporary name,
makes it private and renames it into a `backups` folder beside the database. It keeps
the newest copies, 7 by default and 1 to 90 by `NAS_MEMORY_BACKUP_KEEP`; which copies to
keep is a verified rule that proves the newest copy always survives. Pruning only touches
files named like backups. The owner schedules the command in DSM before the offsite
backup and points that backup at the `backups` folder.

Evidence: a store test makes nine daily copies and checks that the newest seven remain,
the copy opens with the data, no temporary file is left, the file is private and other
files are untouched; a command test covers the folder and retention setting.

## D051 — Add another passkey with an invite made on the NAS

Status: accepted; untested on the NAS until the owner adds a device.

Adding a passkey needed a sign-in with an existing passkey, so a new device (a Linux
laptop, a hardware key) could only be added from the Mac that holds the first one. The
`passkey-invite` command, run over SSH on the NAS, now prints a one-time code that lasts
15 minutes and replaces any earlier code. At the passkey step of a sign-in, after the
password, the code turns that sign-in into registering a new passkey. Shell access to
the NAS is the owner check, the same one `reset-passkeys` already relies on. A
shared one-time code was preferred over an authenticator app or recovery codes. Those
would add a second, weaker way to sign in. This adds only another passkey.

Verified rules: what step an invite unlocks (it turns "prove a passkey" into "register
one" and is proved never to complete a sign-in by itself or offer Skip), when an invite
is usable (unused and unexpired), and its 1 to 60 minute lifetime. Codes are 100 random
bits and stored only as hashes. A wrong, used or expired code counts against the sign-in
attempt limit. Invites live in a new `oauth_passkey_invites` table; no existing table
changes, and `reset-passkeys` clears invites too. After a rollback the previous release
ignores the table.

Evidence: tests first failed to build, then pass. They show that an invite adds a
second passkey without the first and both then sign in, that Skip is refused after an
invite, that a replaced or spent invite fails, that an expired or wrong code fails and
counts as an attempt, that codes are stored hashed and reset clears them, and that typed
codes ignore case and spacing.

## D052 — Allow the current OAuth callback in the sign-in form policy

Status: accepted locally; NAS deployment and affected-device sign-in unvalidated.

The owner reported Mac and iPhone sign-ins stopping at “Checking the passkey…” while
Linux worked. That message appears after the device returns a credential, immediately
before the final form submission. Sign-in pages allowed forms only to the NAS origin,
but successful submission redirects to the client's callback. Browsers can apply that
restriction to redirects too; WebKit has a [regression test for this behavior](https://github.com/WebKit/WebKit/blob/main/LayoutTests/http/tests/security/contentSecurityPolicy/form-action-redirect-with-correct-blocked-uri.html).
This is a confirmed defect and a likely explanation of the report, not a diagnosis from
the affected devices' browser logs.

Password, passkey enrollment, assertion, retry, and invite pages now allow the origin of
only the callback already validated for that sign-in, alongside the NAS origin. No
wildcards or lists of unrelated clients are added. Script and network requests remain
same-origin. Exact callback validation, password and passkey checks, cookies, expiry,
and single-use authorization codes are unchanged. Passkey management and error pages
retain their existing policy. The form policy permits the callback origin rather than
its path because browsers ignore path restrictions when following redirects; the OAuth
server still checks and uses the exact callback URI. Header composition is a browser
protocol adapter outside Dafny verification; no core decision rules changed.

Evidence: new tests failed before implementation for Claude, ChatGPT, and registered
loopback clients, including retry and invite pages. A local isolated headless Chrome
check submitted a same-origin form followed by a cross-origin 303: the previous policy
blocked callback arrival, and the corrected policy allowed it. This check used a local
callback, not a live Claude account. An onward callback redirect to another origin may
still be blocked and requires live browser validation. Why the client needed a new
sign-in was not established, and token lifetimes were not changed.

Validation: focused regressions and all 82 OAuth tests pass with `sqlite_fts5` and the
race detector. `scripts/build-core.sh` verified 97 declarations with no errors, passed
its executable tests, and regenerated identical core output. The OAuth deployment
Python tests passed (4); the fresh-client interoperability test was skipped because
this machine lacks `mcp.client.auth`. The installed macOS 27 SDK did not link with the
available toolchain, so Go checks used the installed macOS 26.5 SDK. No container build,
release CI, NAS deployment, or actual Mac/iPhone passkey ceremony was performed.

## D053 — Make lasting-memory suggestions explicit and visible

Status: accepted; local implementation, release checks pending. NAS deployment held at the owner's request.

The owner found memory review burdensome and silent: assistant-written journal
observations, decisions, corrections and notes automatically became candidates, but
assistants did not explain the extra review work. A read-only sample confirmed unscored
candidates made from dated research and activity summaries. The previous consolidator
copied a title and the first 400 body characters, which could omit qualifications.

Only an explicit journal entry of type `memory` now proposes a lasting memory. Other
entry types remain searchable journal records without creating review work or calling
the external classifier. The complete title, limited to 200 characters by existing
validation, is the proposed statement. The full body remains supporting evidence in
the journal; it is never spliced or truncated into the statement. Owner-written explicit
memory entries retain their existing attested treatment. Assistant suggestions retain
the existing confidence thresholds and owner-only acceptance rules; an assistant cannot
confirm its own statement. Ordinary owner notes also stay in the journal unless the
owner chooses the new memory type.

Journal saves return a verified outcome: journal-only, newly nominated suggestion, or
already saved. Human-readable messages and editor links tell assistants to disclose new
suggestions and disputes in their reply. A new suggestion is unconfirmed and automatic
screening may still be pending; the response does not invent a final review decision.
Idempotent retries do not announce a new suggestion or assume an old one's current
status. The dispute result keeps its existing memory fields and adds a message and link.
Third-party assistants can ignore tool guidance, so this is an explicit reporting
contract, not a guarantee about their final prose or an out-of-band notification service.

Existing candidates, accepted memories, disputes and journal entries are preserved.
Review describes optional suggestions and keeps disputes visibly marked. Dismissing a
suggestion uses the existing rejection action and leaves journal records intact. No bulk
acceptance, deletion, semantic deduplication, extra model dependency or schema migration
is added. Previous releases can read the database after rollback but do not recognize
`memory` as a type to promote; newer clients must reconnect to refresh tool guidance.

The Timeline project filter is now a dropdown populated from projects visible to the
owner. It includes All projects and retains the day, pagination and bookmarked selection.

Evidence: new regressions failed before implementation for routine entries creating
review work, explicit memory nomination, silent save/dispute results, and the Timeline
filter. Dafny specifies that only explicit memory entries propose memories and that
save outcomes distinguish new suggestions from retries. HTTP, model, SQLite and browser
adapters remain outside formal verification. No live memory records were changed.

Local validation: `scripts/build-core.sh` verified 99 declarations with no errors,
passed executable core tests, and regenerated compiled output. The affected Go suites
(memory, consolidation, policy, editor, socket API and MCP command integration) passed
with `sqlite_fts5`; race checks passed on all affected packages. Installer/Compose Python
tests passed 106 cases, with 9 Docker-dependent checks deferred to CI. The explicit
nomination rule replaces the automatic candidate selection used by D048; its other
trust and classification decisions remain in force. Live assistant replies and device
UI behavior await deployment; no upgrade was queued.

## D054 — Let authenticated MCP searches wait through brief model contention

**Date:** 2026-11-17 · **Status:** Accepted; release verification and live NAS validation pending

Authenticated searches previously received HTTP 429 after fifteen seconds waiting for the work slot. A regression held one search open and reproduced this rejection at 15.01 seconds. Let authenticated `/mcp` requests wait up to two minutes, or until client cancellation, while retaining the existing one-work/one-control execution slots, 100-request admission cap, 64 KiB body limit, per-authentication rate allowance and protocol exemptions. Anonymous and browser routes retain their fifteen-second admission wait. Status and upgrade calls retain the separate control slot. This changes waiting time, not model concurrency or NAS resource settings.

The release checkout initially lagged published main. Its proposed two-active/eight-waiting replacement was not integrated: current main already has bounded waiting, separate control capacity and per-authentication budgets. The release applies only the longer authenticated wait to current main, preserving newer sign-in, memory and upload behavior. Unrelated local Nord recovery notes stay outside this release.

The long-wait test failed before implementation and passed afterward. Cancellation after slots free, status availability and finite-timeout/retry-header tests provide additional regression coverage; these were added after implementation and are not TDD evidence. An extended wait can still end with 429 if work remains busy for two minutes, and a client or proxy may cancel sooner. No live rejection logs establish the cause of every reported failure, so this is a reproduced contention fix, not a confirmed resolution of the live incident. HTTP timers, contexts and channels remain unverified adapters outside the Dafny proof boundary; no pure application rule or database schema changes are introduced.

Release preparation: `scripts/build-core.sh` verified 99 declarations with zero errors, passed executable tests and regenerated output without a diff. Local Python checks passed 413 tests and two subtests; nine Docker-dependent cases require CI. The focused public-route suite passed, including the sixteen-second regression. Exact-commit Go race checks, Compose validation, container build and publication gate the release. Publication does not queue or install a NAS upgrade, and does not update the existing privileged host worker.

## D055 — Control a Dreame robot vacuum through an isolated broker

**Date:** 2026-11-19 · **Status:** Accepted; live NAS and vacuum validation pending

The owner wants to check on and run their Dreame robot vacuum from their assistants, including remotely. Reuse Tasshack's MIT-licensed `dreame-vacuum` protocol library, pinned by commit and fetched at image build, rather than writing a vendor protocol client. Use only its standalone `dreame` package; Home Assistant is not involved.

Run it in an optional `nas-vacuum` container (profile `vacuum`, off by default) with its own Python environment, its own network for vendor-cloud access, no published ports, no source or index mounts, a read-only root, dropped capabilities and a 384 MiB default memory cap. The main service reaches it only through a socket in an installer-created 700 directory under the index folder. Remote access reuses the existing authenticated MCP listeners; no new listener or credential flow is added.

Expose three tools: `vacuum_status` and `vacuum_rooms` (read-only) and `vacuum_control`. This is the first MCP tool that acts on the physical world; it is limited to start, pause, stop, dock, locate and room cleaning. The verified core decides what may be forwarded: `ValidVacuumCommand` accepts only the six actions, requires room cleaning to name 1-32 distinct rooms that the vacuum itself reported, 1-3 passes and suction from -1 (keep) to 3, and requires other actions to carry no room, pass or suction arguments. Lemmas prove unknown actions and unknown rooms are always rejected, and that an empty room list permits no room cleaning. The Go adapter fetches the room list before every room-cleaning command and checks the command in the core before forwarding.

Outside the proof boundary: the broker's mapping onto the vendor library, choosing among several vacuums on one account (configured ID, else the only one), vendor sign-in, cloud transport and the vacuum's own behaviour. The broker validates request shape but trusts the main service for policy.

Consequences: vacuum control depends on the vendor cloud; Xiaomi accounts that require captcha or 2FA cannot sign in headlessly; vendor credentials live in the private `.env`; status can lag by about a minute; the image grows by the vacuum environment. No database schema changes.

Evidence: Dafny tests for the new rules failed with unresolved identifiers before implementation and passed afterward (`scripts/build-core.sh`: 106 core declarations verified, executable tests pass). Go policy, client and MCP-tool tests, Python broker tests and installer tests were each written first and failed before implementation. A smoke run against the real library with invalid credentials found and fixed a missing-attribute crash on Dreamehome sign-in failure. Importing the library measured about 170 MiB peak RSS on a development machine; DS220+ memory use and real vacuum control remain unmeasured.

## D056 — Keep the vacuum password in a mounted file

**Date:** 2026-11-19 · **Status:** Accepted; supersedes D055's password handling

D055 passed the vendor password from `.env` to the vacuum container as an environment variable, which also exposed it through `docker inspect` and the container's process environment. Store it instead in a `dreame_password` file in the install folder, mounted into the vacuum container alone as a Compose file secret at `/run/secrets/dreame_password`. The installer requires the file when the vacuum is on, rejects a symlink, an empty file, or a `DREAME_PASSWORD` left in `.env`, then makes the file owned by the service user with mode 400. The broker reads only the file.

Alternatives: an external secrets manager would need another service or a cloud dependency on a 2 GB NAS and still a stored unlock key on the device; deferred. Storing the vendor refresh token instead of the password would avoid keeping the password at all, but the token rotates at every sign-in and its lifetime is unknown without a real account; deferred until the basic integration is validated.

Consequences: the password is still a plaintext file readable by NAS root and the service user; recovery scripts that copy only `.env` leave it behind, and the installer then stops with a clear message. Evidence: broker, installer and Compose contract tests for the file were written first and failed before implementation.

## D057 — Extend vacuum tools to everyday app features

**Date:** 2026-11-19 · **Status:** Accepted; live vacuum validation pending

The owner asked for every everyday feature of the vendor app. Add read-only `vacuum_details` (parts wear, base station, current settings), `vacuum_history` (recent runs) and `vacuum_map` (a re-encoded PNG); add room boxes and map bounds to `vacuum_rooms`; extend `vacuum_control` with zone cleaning, spot cleaning, emptying the dustbin, and washing, drying or stopping drying the mops; and add `vacuum_settings` for cleaning mode, suction, mop wetness, volume, do-not-disturb, child lock, carpet handling, and per-room mode, suction, wetness and passes.

Still excluded: manual remote driving (needs a live control loop), the camera (privacy), map editing and firmware updates (hard to undo), and schedules (the library can only delete them).

The verified core decides what is forwarded. New rules: base-station actions take no arguments; `VacuumTargetsMatch` lets each action carry only its own kind of target; `ValidVacuumZones` accepts 1-5 zones, each inside the saved map's bounds with sides of at least 300 units; `ValidVacuumSpot` keeps the point inside the bounds; `ValidVacuumSetting` accepts only listed settings within their ranges, with per-room settings naming a reported room and whole-vacuum settings naming none; `ValidVacuumHistoryLimit` bounds history to 1-20 runs. Lemmas prove zones never leave the map, unknown settings are rejected, and per-room settings never target an unknown room. The Go adapter fetches rooms and bounds before every aimed command or per-room setting.

Outside the proof boundary: turning setting names into indexes, mapping indexes onto the library's per-model encodings (for example dry/moist/wet onto a 1-32 wetness scale), rendering the map, and the vacuum's own behaviour. The adapter re-encodes map pictures so only pixels reach the assistant.

Evidence: Dafny tests for the zone, spot, setting and target rules, and Go client, tool and broker tests, were written first and failed before implementation; the history-limit rule's test was added with its implementation. A check against the pinned library confirmed every called method, status field and capability flag exists, and caught that room boxes must use the millimetre `x0..y1` fields rather than map-grid `coords`. The real renderer produced a PNG with peak RSS of about 106 MiB in isolation; memory with a real map on the NAS is unmeasured.

## D058 — Protect the vendor account and keep vacuum calls responsive

**Date:** 2026-11-19 · **Status:** Accepted

The first live deployment found three problems. The broker retried a rejected sign-in every ten minutes, while Dreame locks an account after five wrong passwords. Vacuum tool calls shared the public listener's single search lane, so they waited behind slow searches and timed out in the assistant. And a slow broker held a call for up to 45 seconds, close to the assistant's own 60-second tool timeout.

The broker now distinguishes a rejected sign-in (the library's credential failure flag) from other sign-in failures. It stops retrying a rejected sign-in until the service restarts and reports that plainly; network failures still retry with backoff. The public listener gives `vacuum_` tool calls their own one-call lane, so indexing and searches cannot delay them and a slow vacuum cannot delay status or upgrade checks. The Go client gives read calls 20 seconds and acting calls or map pictures 40 seconds, then returns a "busy, try again" error.

These are adapter scheduling and transport choices, not application rules; the verified core is unchanged. Evidence: broker, admission and client tests for each behaviour were written first and failed before implementation. Live evidence: the deployed broker's log showed "user password not match" with two attempts remaining, and two `vacuum_status` calls timed out while the NAS re-indexed after an upgrade.

## D059 — Add driving and obstacle photos, as the original integration has

**Date:** 2026-11-19 · **Status:** Accepted; live validation pending. Supersedes D057's exclusion of manual driving and the camera.

The owner asked to wrap the whole integration, and D057 had left out manual driving and the camera on the implementer's judgment. The owner's goal is to check something at home remotely: drive the vacuum there and see what is there. Add `vacuum_control` `go_to` (drive to a map point without cleaning), `vacuum_drive` (one remote-control step), `vacuum_obstacles` and `vacuum_obstacle_photo` (the photos the vacuum takes of obstacles it avoids). Obstacle tools are on by default, as in the original, with `NAS_VACUUM_CAMERA=false` to hide them.

Not possible with the pinned library: live video, and photos on request. The library defines a take-photo property but never uses it, and has no code to fetch such a photo; on-demand photos need trial on the owner's vacuum before they can be offered.

Verified core rules: `ValidVacuumGoTo` keeps the point inside the saved map and carries no passes or suction; `VacuumTargetsMatch` now requires a point for `go_to`; `ValidVacuumMove` bounds a step to the vendor's limits (turn -360 to 360, speed -600 to 600) and refuses a step that does nothing; `ValidVacuumObstacle` fetches photos only for obstacles the vacuum reported with a photo. Lemmas prove go-to never leaves the map and unknown obstacles are refused. Photos are re-encoded so only pixels reach the assistant.

Evidence: Dafny, Go and broker tests for each rule and tool were written first and failed before implementation. A check against the pinned library confirmed `go_to`, `remote_control_move_step`, `obstacle_image` and the obstacle fields. Not yet tried on the owner's vacuum.

## D060 — Track coverage of the original integration explicitly

**Date:** 2026-11-19 · **Status:** Accepted

The owner kept finding original features missing, because earlier batches were chosen piece by piece. Keep a full inventory of the original's 45 services and its settings and buttons in `docs/vacuum-coverage.md`, each marked available, planned (with its batch), or left out with a reason. This batch adds app shortcuts (list, start, rename, delete), checked by `ValidVacuumShortcut`: only a listed shortcut, and a 1-32 character name for renames only. Remaining batches: B, every setting and button generically from what the vacuum reports; C, map and room management; D, map editing and patrol paths. Left out: voice-pack install and restore-from-file (they need files on a host that does not exist here), and the raw property and action services (they bypass every check).

Evidence: shortcut rule, client, tool and broker tests were written first and failed before implementation; the library's shortcut calls were checked against the pinned version.

## D061 — Read the original's tables for settings and buttons; edit the map element by element

**Date:** 2026-11-19 · **Status:** Accepted; live validation pending

Rather than hand-wrap about 190 settings and buttons, the broker parses the pinned integration's switch, select, number, time and button tables with `ast` (no Home Assistant import) from files shipped beside the library in the image, so the catalogue tracks the library version. It writes each setting the way the original does: the vacuum's own `set_<name>` command when it has one, otherwise the library's `set_property`, with the original's named exceptions (stain avoidance, camera light, cleaning sequence, zone-based self-clean). Per-room settings use the room tables and `set_segment_<name>`. The vacuum reports which settings, buttons, maps, rooms, shortcuts and map elements exist on this model; the verified core accepts only those, with allowed values (`ValidVacuumOption`, `ValidVacuumButton`, `ValidVacuumMapAction`, `ValidVacuumRoomAction`, `ValidVacuumRoomOption`).

Map editing replaces one kind of element at a time. The library clears any kind left out of a combined call (restricted zones, thresholds), so the broker always resends the current items of the other kinds; tests cover each combination. `ValidVacuumMapEdit` keeps every item inside the saved map with the right shape (positive-size boxes, lines with distinct ends, points), at most 30 per kind and exactly one router point; `ValidVacuumPath` bounds patrol paths to 1-20 in-map points.

Left out: furniture placement, structural walls and doors, carpet types and per-carpet cleaning (undocumented numeric codes whose misuse could corrupt the map), voice-pack install and restore-from-file (need files on a host that does not exist here), and the raw property/action services (bypass every check). Live video and photos on request are not in the original either.

Evidence: every new rule, client method, tool and broker path had a failing test before implementation; a check against the pinned library confirmed every method, enum, status field, map field and capability flag used, and that all 118 settings and 31 buttons resolve.

## D062 — Push vacuum notices through ntfy

**Date:** 2026-11-19 · **Status:** Accepted; live validation pending

The main service polls the vacuum broker every 30 seconds and pushes a notice to an ntfy topic when a cleaning job finishes, a new error appears, or a part's remaining life drops below 10%. ntfy needs no account, has free iPhone and Android apps, and works over the NAS's existing outbound internet; no inbound port opens. The decisions "did a job just finish", "is this a new error", and "did this part just cross the threshold" are pure rules in the verified core (`VacuumJobFinished`, `VacuumNewError`, `VacuumPartWorn`), with a proof that a steady reading never repeats a notice. The first reading after startup only sets a baseline, so restarts do not resend old events.

The topic name is the only secret, so the server refuses topics shorter than 16 characters. Notices go through the public ntfy.sh unless `NAS_VACUUM_NTFY_URL` points at a self-hosted server. Notifications are off unless a topic is set.

Evidence: core expect-tests, Go tests for the notifier (sends exactly three notices across a scripted day, nothing when the vacuum is unreachable), the ntfy sender (title header, body, topic validation) and startup configuration were each red before implementation.

## D063 — Keep Hunch components in the optional shared memory service

**Status** Accepted for implementation. Mobile discovery and target-device performance remain unvalidated.

Reuse the existing authenticated MCP connection, exact memory scopes, SQLite backup and private socket. Assistants can resume a problem from a small component without loading a transcript. Add tables for revisions, heads and dependencies so earlier releases can open the same database. Hunch records stay outside automatic context and approval flows. They accumulate until a retention feature is added. Existing notes controls do not erase them.

The store rejects conflicting writes and dependency cycles. It marks downstream results stale in the same transaction. Binary evidence uses a stable batch ID and a uniform Beta prior. Bounded binary experiment planning runs in the search process on a consistent pair of saved inputs. Fixed-point arithmetic makes comparisons deterministic on the 64-bit target at the cost of rounding very small differences.

Dafny verifies count properties, minimum selection and the worst-case endpoint rule. JSON conversion, graph updates in SQLite, floating-point entropy and client transport rely on adapter tests. See the Hunch tests in internal/memory, internal/memoryapi, internal/hunch and cmd/nas-search.

## D064 — Review Hunch in the private editor and make planner checks repeatable

**Status** Accepted for implementation. Physical phone behavior and NAS performance remain unvalidated.

Extend D063 with an online Hunch tab behind the existing owner and origin checks. Keep records out of offline caches and reserve correction, verification and deletion for the owner. Use typed confirmation, current versions and dependency checks to protect shared work. Preserve a digest and last version after erasure to reject stale writes after recreation. Backups and historical references can outlive a deletion.

Use explicit scratch keys for independent examples and expire them on access after 24 hours without writes. Preserve earlier keys by requiring an expiry marker. Bound atomic batches to twelve writes to reduce client calls. A single reported HTTP 429 gives insufficient evidence to change rate limits.

The live deployment example showed that greater information gain can yield lower decision value. Publish schemas, report field paths and replay the example without a store. Dafny checks the expected decision, batch and access rules, expiry and deletion conditions. Go tests exercise JSON parsing, SQLite transactions, stale propagation, retries, owner routes and socket isolation. Browser behavior relies on client testing.

## D065 — Require owner approval for MCP upgrades and check release provenance

**Status** Accepted for implementation. Existing host workers and repository settings need separate updates.

Replace direct bearer queuing with the same fresh browser approval used for OAuth. Without the browser listener, requests fail closed. This costs one extra approval on private clients. A person with a search credential alone cannot queue an upgrade through MCP. Dafny verifies the preparation predicate. HTTP tests exercise both transports and the owner confirmation.

Use the repository owner's GitHub account ID, same-repository pull requests and one squash commit on main. Check the workflow actor and triggering account before publication. The standalone DSM worker checks GitHub metadata before downloading candidate code, including a merged owner pull request and successful owner-triggered verification and publication. It cannot depend on the candidate's compiled policy. Missing metadata or GitHub errors can delay upgrades. These account checks allow unsigned commits and do not establish who typed the code. No historical commits are changed.

Pin actions and base images, limit CI permissions and refresh deliberately. Default external memory classification and vacuum obstacle access to off. Preserve explicit settings during upgrades. The local summary emits selected settings without disclosing tokens or paths. See tests_install/test_build_pins.py, test_upgrade_host.py, test_security_summary.py, the Compose tests and the MCP approval integration tests.

## D066 — Verify complete commit ancestry before publishing

**Status** Accepted for implementation. Extends D065. Installation of the standalone DSM worker remains a separate owner action.

A single head check cannot account for earlier commits or the original commits behind a squash. Walk the parent graph from a fixed SHA, require the original root and the v0.2.2 baseline, and check both GitHub attribution fields. Retain nine exact historical Claude commit IDs to preserve published history. Never extend this exception to new commits. Permit GitHub web-flow as committer for owner-authored changes.

Check original PR lists for the baseline and each later squash in CI and the release command. Use the same history adapter in the standalone host worker. It runs without candidate binaries or the Go runtime. GitHub metadata and pagination are covered by adapter tests in tests_install. The cost is extra read calls and a fail-closed release if GitHub cannot supply evidence. Account attribution accepts unsigned commits and cannot prove personal authorship.

## D067 — Let MCP request Hunch cleanup while keeping deletion private

**Status** Accepted for implementation. Browser routing on a physical NAS remains to be verified.

The assistant can preview an exact key or a literal folder prefix and request a short-lived link. Fresh OAuth sign-in opens a separate, one-use review in the private Tailscale editor. This requires access to both listeners. The owner reviews the live selection and types the exact target. The memory socket cannot review, confirm or apply a deletion. No public handler receives deletion authority.

Bind the request to the exact scope, selector, current versions, revision counts and dependency links. Limit previews to 50 keys and 200 distinct directed links to bound work on the NAS. Reject oversized selections without truncation. Recompute the digest and check external consumers in the same SQLite transaction as erasure. Preserve D064 audit markers and existing backups. Preview does not trigger unrelated scratch cleanup.

Dafny checks selection, size limits, approval eligibility and dependency rules. Adapter tests cover authenticated routing, private owner checks, escaping, replay, expiry, changing selections, transaction rollback and scope isolation. A loopback test exercises MCP through OAuth and the memory socket to a simulated owner request.

## D068 — Finish sign-in before opening the private Hunch editor

**Status** Accepted for implementation. Claude on iPhone needs live verification.

A browser can enforce the sign-in form's destination restriction across redirects. A two-port Chromium test reproduced a blocked navigation with the original redirect chain. The browser stayed on the sign-in page. A separate link reached the review page in the same test.

End Hunch sign-in with a page that links to the validated, session-bound approval path. The extra tap starts a new navigation without widening the destinations allowed for password or passkey submission. Keep the private review token in the redirect header, preserve the five-minute limits and require typed owner confirmation. Other sign-in destinations keep their existing redirects.

Enable the sign-in passkey button only after its handler is ready. Hide the previous error on retry and avoid claiming every invalid response has expired.

## D069 — Keep active local MCP sessions signed in

**Status** Accepted for implementation. Live NAS validation remains pending.

Previously, every replacement refresh token inherited the deadline set seven days after consent. Active users had to sign in weekly. Give a successful renewal another seven days when the dynamic registration has exactly one HTTP callback on `127.0.0.1` or `::1`. This covers local Claude Code helpers. Hosted, mixed and preconfigured clients keep their fixed deadline.

A client that keeps renewing can stay signed in indefinitely. The callback identifies a registration type and does not prove device identity. A stolen current credential could also sustain access. Keep ten-minute access tokens, single-use rotation, owner revocation and the original expiry on consumed credentials. Replay while a consumed credential is retained revokes the family. Once it expires, reuse fails without revoking newer credentials. The existing grant limit and cleanup still apply. No schema changes are needed.

`TestRegisteredRefreshDeadline` failed for both loopback addresses before the change and passed afterward. It also checks hosted expiry and refusal after inactivity. Dafny proves the deadline rule in `OAuthRefreshExpiry`. Go tests exercise the unverified URL, clock, HTTP and database adapters.

## D070 — Share timer and manual replacement decisions with Android

**Status** Provisional until both builds run on the Tab S6.

Include the RoutineClock module in the core so Go uses the existing generation path. Translate only that module for Android to keep unrelated NAS policies off the tablet. Pin the source and Dafny 4.11.0 runtime in the tablet build. Changes require updating the source digest and running both adapters against the same examples.

Use integer milliseconds and round up only for display. Manual starts require the current revision. A running activity also requires explicit confirmation. The caller supplies running state independently of the deadline so a paused activity can remain protected. This predicate does not apply a command, authenticate a confirmation or make the eventual write atomic.

With zero and always-allow placeholders, `.tools/dafny/dafny verify core/RoutineClock.dfy` failed three postconditions. With the rules implemented, four obligations verified with zero errors. `scripts/build-core.sh` passed and `go test -tags sqlite_fts5 ./internal/policy -run TestClockVectors` passed nine shared examples. The Kotlin JVM test passed the same examples. Physical device validation is pending.

## D071 — Resolve overlapping routines on the NAS and share timed commands

**Status** Accepted for the rule layer. Both Android variants from D070 subsequently passed on the reference tablet. Storage, parent authorization and calendar imports remain separate integration work.

Resolve already dated, half-open intervals using seven priorities, from weekday through temporary intervention. Use the original activity and deadline after an override expires. Idle gaps have no source. Reject overlapping inputs at the same priority instead of relying on insertion order. This tie policy is provisional. The resolver scans small windows and checks pairs of entries. Measure larger calendars before deploying on the NAS.

For local timed starts and extensions, the caller supplies the next hard cutoff and the fixed durations or essential minima of the steps before it, in milliseconds. A timer ending at the cutoff has no room to extend. A request that exceeds the available time returns the largest feasible offer and leaves the entire timer unchanged. A separate request can accept that offer. Apply requires a fresh revision and a positive command ID. Successful changes append that ID and advance the revision once. Keeping applied IDs across restarts and committing atomically are responsibilities of the eventual journal. A confirmation flag represents an already authenticated choice.

### Evidence

- With placeholders, `.tools/dafny/dafny verify core/RoutineClock.dfy` failed four preparation and extension contracts, then five command contracts. The completed module verifies nine obligations, including replay. Invalid histories initially changed the timer in `go test -tags sqlite_fts5 ./internal/policy -run 'TestClockCommands/.*History'`. Both cases now reject the command.
- `.tools/dafny/dafny verify core/RoutineSchedule.dfy` first rejected four placeholder results and later an incomplete disjointness proof. Eleven obligations now verify, including termination, unique selection independent of input order, isolation, positive segments and non-overlap.
- In an isolated copy, a deliberately broken replacement predicate passed the old explicit file list with 168 verified. Verifying every module caught the error. `scripts/build-core.sh` now checks all top-level core files and reports 188 verified with zero errors before translation. The executable core suite passed.
- `go test -count=1 -race -tags sqlite_fts5 ./internal/policy` passed with real generated Go. The fixtures cover nine countdown and permission examples and 21 timed commands including replay. NAS-only examples cover all seven priorities, nested overrides, gaps, touching endpoints, reversed input order and rejection of invalid schedules.

## D072 — Preserve exact paused time and suppress late chimes

**Status** Accepted for the shared local timer rules. Lifecycle persistence and sound playback require separate Android checks.

Pausing keeps the remaining milliseconds so a partial minute is never rounded up on resume. Nonpositive durations and unrepresentable resume deadlines return the current instant. Expiry completes the timer or advances an authorized queue at the deadline. Only a newly consumed expiry can request a sound. The caller records that transition once. The pure rule permits sound only when enabled, outside quiet hours and within the first 15 seconds after the deadline. This uses the same interval as the completion display to avoid sounding old timers after a restart.

Use minutes of local civil time for quiet hours. The start is inclusive and the end is exclusive. A later start than end spans midnight. Equal endpoints disable the interval. Callers must supply valid local minutes and handle time-zone conversion.

With placeholders, `.tools/dafny/dafny verify core/RoutineClock.dfy` failed all five new postconditions. With the implementation it verified 14 obligations without errors. `scripts/build-core.sh` verified 193 obligations in the complete source check, passed the executable tests and regenerated Go. `go test -count=1 -race -tags sqlite_fts5 ./internal/policy` passed, including the 14 shared lifecycle examples in `TestClockLifecycle`. These cover the last millisecond, both quiet-hour boundaries, overnight quiet, the chime cutoff and integer limits.

## D073 — Keep family clock controls separate from private memory

**Status** Accepted for local testing. Deployment and tablet sync remain unvalidated.

Two parents need equal control over a shared routine. The memory editor allows one owner and caches pages for offline reading. Reuse its server-rendered form pattern and private proxy identity check on a dedicated origin. Keep memory routes, credentials, service worker and storage separate. Only a trusted proxy can supply a parent identity. The disposable Mac demo simulates a parent and uses a fresh database. It has no NAS connection.

Each accepted change appends a complete snapshot and command receipt to one SQLite table. An immediate transaction serializes the revision check and write across processes. A successful retry returns the original applied revision and the latest snapshot. Reusing an ID with a changed payload fails. Rejected requests do not reserve IDs. Each expiry consumes one revision. Reads and writes catch up elapsed steps at their scheduled boundaries. There is no background notifier. A queue holds up to 64 steps. Fixed deadlines need a positive interval after the preceding activity. A replacement that would invalidate the queue fails without changing the routine.

The snapshot per event trades disk space for simple recovery. Measure growth and decide on retention and receipt preservation before deployment. The current web channel uses a shared device label per parent. Enrolled tablets will need separate device credentials. Do not configure this process to use a memory or index database.

**Evidence**

- Placeholder Dafny functions failed the three command checks and two interval checks. Accepting every duration and queue length then failed two additional postconditions. `scripts/build-core.sh` verified 197 obligations, ran the core executable tests and regenerated Go. Proofs cover command eligibility, replay classification, valid intervals and bounds. They do not cover SQLite, HTTP, identity forwarding or the queue traversal.
- `go test -race -count=1 -tags sqlite_fts5 ./internal/policy ./internal/routine ./internal/routineweb ./cmd/routine-clock` passed. Initial stubs failed five storage tests, six HTTP groups and two command integration tests. A missing preview label and an out-of-range duration produced two further failing examples before correction.
- Scripted HTTP tests cover denied identities, wrong origins, malformed forms and errors. Temporary SQLite tests use the real generated rules, concurrent writers, forced insert failure, restart and late expiry. The HTTP integration exercises both parents with simulated proxy headers. The browser preview confirmed that queueing breakfast preserves the running dressing timer.
- The six build-pin tests passed. The storage and web packages have had no live proxy, tablet or NAS deployment test.

## D074 — Give displays a read-only view of one routine

**Status** Accepted for local integration. Per-device enrollment and revocation remain pending.

GET /v1/display returns the revision, server time, current name and deadline, and next name. Exclude parent identities, device IDs, receipts and later activities. Keep device reads separate from parent authorization. The disposable demo uses a public test value. The private service disables the route unless an operator supplies a separate credential. The preview supports one shared display credential, so replacing it affects every reader.

The endpoint uses the same transactional snapshot and generated expiry rules as the parent page. No new scheduling rules were required. Four test groups failed against the missing endpoint and placeholder. Then `go test -race -count=1 -tags sqlite_fts5 ./internal/routinedisplay ./cmd/routine-clock ./internal/routineweb ./internal/routine` passed with temporary SQLite storage, exact JSON, queued expiry, invalid and duplicate credentials, rejected writes and simulated HTTP identities. This does not validate a live proxy.

## D075 — Reconcile a pending tablet timer in the disposable preview

**Status** Accepted for local testing. No live command route or device enrollment.

Only the demo exposes tablet review and command requests. The preview command credential differs from the read-only display credential. Both are public test values. A new random instance identifier keeps a pending edit from crossing into a fresh demo after a port is reused. Parent review includes the initiator and start time. The child display omits both. The tablet submits a fixed deadline so reconnecting cannot restart the full duration. Queuing keeps that deadline too. If the remaining slot is too short the store rejects the request.

The shared rule discards an expired intent, waits offline and requires review for an unknown or changed revision or an unconfirmed conflict. For a request whose acknowledgement was lost, retry the identical ID, payload and original revision against the same instance. The existing transaction checks for a receipt first and rejects a stale new write.

- The initial offline postcondition failed with 14 other obligations verified. The completed routine module passed 15. The full core build passed 198 with zero errors and regenerated Go. The Go placeholder failed 11 of 14 shared cases before the generated adapter passed all 14.
- The first HTTP tests failed on missing routes and instance validation. The production isolation test was corrected to expect the existing denial response. The race suite for routinecommand, routine-clock, policy, routine, routineweb and routinedisplay exercises the real store, replay, stale confirmations, expiry and instance isolation. No live credentials or household records are involved.

## D076 — Plan a school morning from its departure time

**Status** Accepted for local preview. No deployment.

Parents share reusable templates and seven days of Hong Kong local time. The planner has its own revision so a future edit leaves an outstanding manual timer confirmation valid. A single SQLite transaction saves the plan and any immediate timer change. A running step is protected. After a manual timer or queue ends, the next read resolves the current scheduled interval at its original deadline. Date exceptions override only the interval they cover. A day off covers the whole day.

The parent can explicitly refresh the [1823 holiday list](https://www.1823.gov.hk/en/hong-kong-public-holidays-ical). Fetch outside the write lock and check the revision again inside. Keep the previous list if retrieval fails. School closures and personal calendars are separate.

- The initial Dafny implementations failed three planning obligations and two activation obligations. `scripts/build-core.sh` then verified 206 with zero errors. The generated Go adapter passed all four previously failing groups under `go test -count=1 -tags sqlite_fts5 ./internal/policy -run '^Test(Plan|PrepareRoutine|RoutineDay)'`.
- `go test -count=1 -tags sqlite_fts5 ./internal/routine` first rejected saves in six planner examples. Five HTTP groups under `./internal/routineweb` failed on the missing route. A real SQLite round trip caught the example overwriting an existing template. All passed with the implementation. Further checks cover midnight, rollback and a stale refresh.
- Four feed test groups failed before parsing was implemented. `go test -race -count=1 -tags sqlite_fts5 ./internal/hkcalendar ./internal/routine ./internal/routineweb ./cmd/routine-clock` passed across the package runs. The calendar fixtures include simulated failures. Separately, `HKCALENDAR_LIVE=1 go test -count=1 -tags sqlite_fts5 -run '^TestLive1823$' -v ./internal/hkcalendar` retrieved 51 dates. The demo also imported 51 via the parent form.

## D077 — Isolate clock MCP controls in the disposable preview

**Status** Accepted for local testing only.

Use the existing MCP Go SDK and the same clock store as the parent page. A separate opt-in bearer credential grants access only to the demo clock. Keep memory tools and persistent services separate. All edits carry a fixed preview actor, so this does not establish individual parent identities. Each demo signs conflict receipts with a fresh key. Receipts bind the command and revision while allowing the parent to choose replace or queue. The store still rechecks the revision. A receipt records a returned conflict, not proof of human consent. A trusted client must ask the parent.

- `go test -tags sqlite_fts5 -count=1 ./cmd/routine-clock -run TestClockMCP` first failed on forbidden initialization. Later tests caught missing planner registration and a forwarded request reaching the transport. All passed after routing and access checks. Real HTTP and SQLite cover stale review, changed duration, duplicate delivery, concurrent writes, deadline preservation, cross-demo rejection and two display clients.
- In `internal/routinemcp`, `go test -tags sqlite_fts5 -count=1 planner.go planner_test.go` failed three groups against placeholders and passed after registration and field mapping. The SDK client exercised real SQLite with a simulated holiday response.
- `go test -race -tags sqlite_fts5 ./...` passed with the local integration environment. The clock command and MCP package also passed three race runs and go vet. Six build pin tests passed. `scripts/build-core.sh` verified 206 core obligations and passed executable checks without changing generated code. These proofs cover the existing scheduling rules. Transport, validation and client decisions remain outside the proofs.
- A separate disposable process listed all six tools, imported 51 public dates from the live 1823 feed and showed an attributed breakfast timer on the parent page. No external assistant, physical display pair, live NAS or family data was used. Before deployment, test individual parent authentication and revocation, real client confirmation prompts and two independently enrolled displays.

## D078 — Resolve seven local dates for disconnected display testing

**Status** Accepted for the Mac and Android debug preview only.

Keep recurrence, holiday handling and queue projection on the service. Read both revisions under one SQLite transaction, then expand the captured plan outside the lock. The display receives ordered half-open intervals, with an exclusive horizon at Hong Kong midnight after the seventh date. A rolling seven-date view can cover less than 168 hours. Both command review and offline display use the same random demo instance. Display replies exclude parent identity. A response exceeding 2 MiB fails as a whole.

- `dafny verify core/RoutineClock.dfy` initially reported two failed postconditions and 15 verified. Both interval predicates now verify. `scripts/build-core.sh` passed 208 obligations and the executable checks. The Go stubs failed 15 comparisons before `go test -count=1 -tags sqlite_fts5 ./internal/policy -run '^TestClockOfflineSlots$'` passed the same 14 rows used on Android.
- `go test -count=1 -tags sqlite_fts5 ./internal/routine -run TestOffline` failed three examples on an empty forecast. Real SQLite now covers an active step, a manual queue, restoration at the original deadline, a day off and the final midnight.
- `go test -count=1 -tags sqlite_fts5 ./internal/routinedisplay ./cmd/routine-clock -run 'TestOffline|TestNoPartialOffline'` failed four groups before routing. Race tests passed for the real demo and SQLite, including credential separation and origin handling. An oversized reader fixture exercised the response limit.
- Device persistence, elapsed-time anchoring and HTTP delivery are outside the proofs. Test real hardware reboot recovery and performance on the NAS before enabling a persistent endpoint.

## D079 — Restore an unexpired display week after an emulator reboot

**Status** Accepted for debug preview. Supersedes D078's same-boot restriction for automatic-time devices.

Use the server observation plus elapsed time within a boot. After a higher Android boot count, permit the automatic wall clock only when the inferred boot instant is at least the saved observation and the week is still valid. Unknown or decreasing boot counts, inconsistent elapsed times and expired observations require a fresh connection. Save the new elapsed-time anchor before showing the recovered step. The rule bounds the supplied estimate. It cannot prove the tablet clock is correct or launch the app.

- `dafny verify core/RoutineClock.dfy` failed one postcondition with the unavailable-time placeholder and passed all 18 after implementation. `scripts/build-core.sh` verified 209 and passed executable checks. Six build-pin tests passed.
- `go test -count=1 -tags sqlite_fts5 ./internal/policy -run '^TestClockCacheTime$'` initially reported six mismatches. Generated Go and Java passed the same 20 examples, including the exclusive cutoff and integer boundaries. Clock package race checks and policy vet passed.
- The disconnected Android emulator advanced from boot count 2 to 3. After explicit relaunch, the cached dressing timer resumed and advanced to breakfast without the server. Physical device provisioning and automatic launch remain untested.

## D080 — Keep reviewed school breaks separate from public holidays

**Status** Accepted for the local preview. Refresh requires parent action.

The [AISHK calendar](https://www.aishk.edu.hk/about-aishk/calendar) publishes colour-coded PDFs. The 2026 document dated 30 October 2025 and [2027 revision dated 9 December 2026](https://www.aishk.edu.hk/userfiles/aishkmvc/01-About-AISHK/2027%20School%20Calendar%20revised.pdf) were inspected visually. Extracting text alone misses staff days. Store general no-class ranges as reviewed data and check the page links and both document digests before accepting them. Request only fixed school URLs. The importer has a ten-second budget, a one MiB limit per response and no redirects. If a link or byte changes, check the revised calendar grid and dates before updating the approved inputs. No PDF files are committed.

School and public holidays have separate maps and per-rule flags. Parent exceptions remain separate. Date-specific rules can restore a particular step on a break. The general pupil start is used because year-specific orientations vary. A running step blocks disruptive refreshes. Download outside the write transaction and check the current planner revision before saving.

- The initial SchoolRoutineDay proof failed one obligation and its Go stub failed two examples. The core verified 210 obligations, and all 13 school policy examples passed. The proof covers selection given flags and dates. It cannot validate calendar transcription.
- `go test -count=1 -tags sqlite_fts5 ./internal/aishk` initially failed on missing dates and source checks. A further failing example caught duplicate school labels. Fixture tests cover source changes, redirects and response limits. `AISHK_LIVE=1 go test -race -count=1 -tags sqlite_fts5 ./internal/aishk` verified 216 calendar dates across both years.
- `go test -count=1 -tags sqlite_fts5 ./internal/routine -run TestSchool` initially rejected all three school changes. Web and MCP tests first showed missing controls, flags and tool. Race-enabled tests then passed across these packages with temporary SQLite and simulated calendar responses.
- In a disposable local service the MCP client refreshed both live sources and a parent exception was the only activity in the offline week. Separately the web form imported 216 school and 51 public dates. The Android emulator saved the seven-day break with no scheduled steps. No persistent calendar service was used.

## D081 — Let parents select individual calendar occurrences

**Status** Local preview. The authenticated service can use an externally supplied read-only access token. Live Google account access and token renewal remain untested.

The disposable service ignores Google configuration and uses fictional events. The authenticated parent page lists candidates on demand and rechecks key and time before saving a selection. Fetch outside SQLite's writer lock. Check the planner revision and current eligibility inside it. Save a fixed occurrence separately from holiday maps and parent date rules. Removing an import works without the source. Keep titles, account IDs and credentials out of the journal and child display. Importing is an explicit copy, so upstream changes require another parent decision.

Use the existing school-holiday priority for an imported day off and custom-week priority for a timed selection. Explicit date exceptions and manual interventions retain priority. Use Hong Kong date boundaries with exclusive ends. This intentionally lets a timed selection run on a day off.

- `dafny verify core/Core.dfy --filter-symbol Calendar` went from two failed obligations to three verified. The priority proof in RoutineSchedule failed before implementation. `scripts/build-core.sh` verified 216 with zero errors and passed executable checks. The matching Go boundary tests failed six cases before passing 25 examples, then a separate priority example went from red to green.
- `go test -count=1 -tags sqlite_fts5 ./internal/googleevents` initially failed three groups on the placeholder. Mocked transport tests cover paging, time zones, scoped keys, redirects, failure atomicity and a bounded retry window. An additional failing budget test led to a six-second limit to leave time for an error page.
- `go test -count=1 -tags sqlite_fts5 ./internal/routine ./cmd/routine-clock -run 'TestCalendar|TestGoogleConfiguration'` exposed missing selections, disabled demo data and a missing MCP tool. Four web groups initially returned 404. Race tests and vet passed with real temporary SQLite, the SDK client, HTTP handlers and a simulated Google transport. A separate integration test verified parent authentication before fetching and kept private titles off the display.
- A local demo with the public holiday and school feeds saved one fictional activity via the calendar form. The Android emulator cached only the selected label and interval. This does not verify a real Google login or physical device sync.

## D082 — Follow selected calendar occurrences with parent consent

**Status** Local preview. Extends D081. Existing imports stay fixed. The private service checks every 15 minutes with a valid access token. The fictional demo refreshes manually. No live account or NAS deployment was used.

A missing occurrence can have moved outside the query window. Only an explicit cancellation may remove a followed copy. An ambiguous change requires review of the whole batch. Fetch before locking, then recheck the planner revision and protect running steps inside the transaction. A parent can freeze a copy without fetching. Save the chosen label across moves. Keep automatic check status in memory and journal only changes.

- `dafny verify core/Core.dfy --filter-symbol Calendar` went from two failed obligations to five verified. `scripts/build-core.sh` verified 218, passed executable checks and verified 187 production obligations. Six Python build-pin tests passed.
- `go test -tags sqlite_fts5 ./internal/policy -run '^TestCalendar(Tracked|Update)$'` failed tracking and five action cases before the generated bridge passed. Simulated Google responses exposed missing cancellation handling. Web tests first failed on missing controls and rejected follow requests.
- `go test -count=1 -tags sqlite_fts5 ./internal/routine ./cmd/routine-clock -run 'TestFollow|TestCalendarMCPFollow'` initially rejected refreshes and then missed a simulated automatic move. Passed after wiring refresh and the watcher. Real temporary SQLite covers no partial edits, stale revisions, parent overrides, overlap rejection and active-step protection.
- The loopback demo loaded public and school dates, followed a fictional swimming lesson, refreshed, froze and followed again. The emulator cached revision 7 with only the selected activity label and times. A short-lived token still needs external renewal.

## D083 — Enroll individual tablets for private clock sync

**Status** Implemented locally. Live proxy trust, Synology compatibility, recovery rehearsal and production MCP access remain open.

Use separate read and command credentials for each device. Load a private file at startup and reject shared keys or unsafe permissions. Keep the legacy display credential read-only. The additive SQLite singleton gives a stable database identity. Scope the wire identity to each configured device so a mixed credential pair cannot pass verification. Use existing revision and receipt rules. No scheduling rule changed.

The clock container has a separate data directory, non-root user and loopback listener. Host networking requires trusting all local callers of the listener because the parent page relies on identity headers from the private proxy. Do not expose the listener to untrusted callers.

- `go test -count=1 -tags sqlite_fts5 ./cmd/routine-clock -run TestPrivateTablet` first returned 403 for offline reads and accepted invalid config. A later test found mixed device credentials could pass pairing. Both passed after per-device routing and scoping. TestLoopbackPort rejected the old fixed address for ephemeral integration tests.
- `go test -tags sqlite_fts5 ./internal/routine -run TestSyncInstance` first failed restart, concurrency and cancellation. Ten race-enabled repetitions passed using real SQLite. Command tests first failed against the demo handler, then passed device isolation, restart and receipt replay. The full Go race suite passed, then focused clock race and vet checks passed after port and device changes.
- Two static container checks failed before the files existed. Eight container and pin checks passed with pytest. No Docker build or live deployment was performed.
- A JVM test used the persistent process, temporary SQLite and a local TLS proxy. A separate emulator paired, cold-started offline showing the current activity and reconnected through a temporary certificate trusted only in a disposable test build. No physical device or live account participated.

## D084 — Offer TV time as a one-off activity

**Status** Local. The parent page provides an editable 15-minute TV timer through the existing start form. Keep ordinary conflict handling. No recurring rule or scheduling change.

The focused TestTVTimeQuickOption and TestParentScreen checks initially failed because the shortcut and command ID were absent. The full routineweb suite passed with and without race detection. The adapter test uses a fake. On the disposable Go service with temporary SQLite, a second request for 20 minutes returned Keep, Replace and Queue without changing the first deadline or revision. The Android emulator showed the first countdown.

## D085 — Install the clock separately and update enrolled instances with the NAS release

**Status** Locally rehearsed on ARM. Native Intel CI and the first NAS installation remain deployment gates.

Publish a SHA-specific clock tag in the existing package before publishing the main image. Only the initial setup creates private settings, tablet keys and a dedicated Serve route. The existing upgrade worker can invoke the clock installer only when enrolled. Keep search healthy when a separate clock update fails and record clock.status independently. Never treat MCP search upgrade success as proof the clock updated. The default initial parent is the existing editor owner.

- Initial installer cases failed for image validation, configuration and rollback. Hook and workflow examples failed before integration. Setup first lacked its script. A subsequent red check exposed rejection of unrelated Funnel ports. Setup still refuses any occupation of the clock port.
- Backup tests first lacked the tool. Real WAL and fresh-file restore tests now pass, including refusal to overwrite and invalid schema cleanup. The combined clock, build pin, upgrade and installer pytest selection passed 180 tests and two subtests.
- The Intel compiler crashed under local emulation. The native ARM image built and ran in a separate local VM. A rehearsal with a local image in place of registry pull exercised the real Docker and HTTP adapters, replacement, backup, restore and a deliberately failed health check. The previous container ID resumed and served the private clock again. Proxy checks used doubles. No production settings or tablet credentials are in the repository.

## D086 — Authorize weekly clock planning through the NAS connector

**Status** Accepted for the private trial. Extends D077 and D085. Live NAS verification is pending.

Parents need recurring schedules through the existing connector. Enrolled installations share a dedicated Unix socket with the OAuth service. The clock alone opens its database. The search container receives a read-only directory mount with no tablet credentials. A fresh connector sign-in discloses schedule access and records consent for that grant family in an additive table. Older grants, browser actions and the private file token cannot call the planner. Approved clients can read the week and edit templates and rules. They cannot use the socket to control active timers or refresh external calendars. Reconnect the connector to grant access. The public URL of the NAS connector stays the same.

Keep the existing planner revision checks, SQLite journal and verified scheduling rules. Authentication, socket permissions and HTML forms are adapter tests outside the proofs. The parent page now labels the end of any routine as its finish time and restores incomplete rows with an explanation.

- Before implementation, the registration test found zero tools, the OAuth test lacked a consent option, and three installer tests failed on missing mounts and a linked directory. The planner regression lost the submitted rows and the view test lacked Finish time.
- After implementation, the focused Go tests and 25 clock installer tests passed. The socket integration uses real SQLite and an MCP client, checks seven evening occurrences, rejects a stale change and verifies the actor. Denial is tested separately. Installer tests simulate Docker. The listener lifecycle test covers a real local socket.
- Run scripts/build-core.sh, TMPDIR=/tmp go test -race -tags sqlite_fts5 ./... and python3 -m pytest tests_install/test_clock*.py. The shorter temporary path fits macOS Unix socket limits. Verification and generated core tests passed without generated changes.

## D087 — Allow one-off clock commands with fresh consent

**Status** Accepted for the private trial. Extends D086. Live deployment and tablet checks are pending.

Parents can ask for TV time or a departure countdown without editing the week. Reuse the clock socket and SQLite journal so connected displays see the same commands. Require fresh consent for live status, start and adjustment. Keep planner-only grants unchanged across refreshes. Confirm replacement or queuing against the original proposal and check the live revision at commit.

Duration timers can be extended within a day of their start. Fixed deadlines stay fixed. Reject conflicts with later scheduled steps and bound schedule checks to a 65-day horizon including the queue to limit NAS work. A refused extension currently offers no shorter duration. Cancelling a one-off advances the queue or resumes the schedule.

- Initially registration returned three tools, the gateway rejected timer calls as unknown, and the adjustment example returned invalid instead of applied.
- Run scripts/build-core.sh for the Dafny decision rules and generated executable tests. Verification passed. The proofs exclude the socket, consent, time parsing and storage adapters.
- Run TMPDIR=/tmp go test -race -tags sqlite_fts5 ./... and python3 -m pytest -q tests_install/test_clock*.py tests_install/test_oauth*.py. Focused Go tests passed with a real Unix socket, MCP client and temporary SQLite database. Tests cover replay, permission denial, Hong Kong deadlines, stale changes, conflicts and display snapshots. The 30 installer and OAuth tests passed using simulated installation dependencies.

## D088 — Keep clock commands responsive during search

**Status** Accepted for the private trial. Live verification pending.

The six clock calls shared a single worker with search. A slow search could hold a clock request until a client disconnected or the server returned HTTP 429. The observed live errors did not identify which limit fired. Isolate the six named calls on one worker, keeping authentication, per-client budgets and the shared queue cap intact. Bound the local socket exchange to eight seconds and each HTTP request to four seconds, including SDK cleanup. A lost response can still mean a write committed. Read the clock before deciding what to do and preserve command IDs on retries.

The change affects HTTP transport only. No scheduling decisions changed. Before the fix, blocked search delayed clock status and a blocked clock delayed search. A silent Unix socket took 25 seconds to release a call with a 15-second caller deadline. All three examples passed after the change with TMPDIR=/tmp go test -race -tags sqlite_fts5 ./cmd/nas-search ./internal/routinemcp -run 'TestPublic|TestSlowClockDoes|TestUnresponsiveSocket|TestRemotePlanner|TestOneOff'. These tests use controlled slow handlers and a local socket. scripts/build-core.sh passed without generated changes. The clock and OAuth Python suites passed 30 tests.

## D089 — Renew private clock calendar access on the NAS

**Status:** Provisional pending a live Google connection.

Short-lived credentials made followed events stop updating. Use desktop browser consent with PKCE and a single-use loopback callback. Only a trusted parent can send the read-only grant to the private clock. Check the selected calendar before replacing the previous connection. Keep renewal credentials separate from the planner journal and its SQLite backups. Disconnect preserves saved activities. Both parents can read the selected calendar on the private page. Scheduling rules remain unchanged.

The private route first returned 404 for both connection and foreign-origin requests. The desktop helper accepted a second callback and ambiguous fields, waited after denial and accepted missing or broader scopes. A malformed rotated refresh token replaced the previous grant. The regression checks now pass with `TMPDIR=/tmp go test -race -tags sqlite_fts5 ./cmd/clock-calendar-connect ./cmd/routine-clock ./internal/googleevents`. They use simulated Google responses, real temporary files and SQLite. Live consent, NAS operation and device sync remain unverified for this feature.

## D090 — Distribute tablet builds through the private clock

**Status:** Provisional pending live tablet testing.

Signing stays on the original Mac. A parent can mirror a verified private release to the clock using the existing Tailscale identity. This avoids distributing GitHub credentials. The NAS checks the upload digest and replaces one private file atomically. The Android adapter checks the signing identity and version separately. The parent chooses when to install. These are transport and storage changes. Scheduling rules remain unchanged.

With `TMPDIR=/tmp go test -tags sqlite_fts5 ./cmd/routine-clock -run 'TestTabletUpdate|TestParentDownloadsUpdate|TestUpdateAtomic'`, the upload initially returned 404, parent download returned 405 and overflow and tablet POST were accepted. The corrected handlers passed the full Go race suite with temporary SQLite and concurrent reads. `scripts/build-core.sh` verified the unchanged core. The clock and OAuth Python checks passed 30 tests. No live delivery or silent installation is assumed.

## D091 — Optional push-to-talk and parent sign-in

**Status** Provisional pending a live parent re-login and physical tablet check.

Keep CLI credentials on the NAS. A private parent page brokers short-lived sign-ins scoped to the initiating parent. Either authorized parent can replace the shared CLI account. Voice starts disabled. Codex Luna at low effort is first choice with optional Claude Haiku fallback. Only the clock writes a timer. It checks revision, settings, activity and schedule conflicts. See [setup and privacy](../docs/clock-voice.md).

The Voice proofs initially failed five obligations. scripts/build-core.sh then verified the core and regenerated Go. The voice overlap example initially applied a conflicting timer. The private page initially returned 404. Revocation initially allowed a second provider and restart left Codex cold. These regressions passed under the Go race suite with sqlite_fts5. The worker and clock installation checks passed 38 Python examples including simulated CLI responses. A separate NAS trial interpreted a sample TV request with warm Codex in 4.7 seconds. Claude exceeded five seconds once. No household timer or sign-in changed during that trial. Proofs cover policy, not speech accuracy, provider behavior or transport.

## D092 — Allow for slow voice providers

The live NAS can exceed five seconds during startup. Allow 20 seconds per interpretation and 22 seconds per worker request. Extend only voice response deadlines to accommodate both attempts. Keep provider selection, single application, sign-in and normal clock polling behavior unchanged. A stalled primary may delay fallback.

A simulated 5.5-second reply returned 504 and the transport test observed six-second attempts before the change. The 14 Python voice tests, Go race suite with sqlite_fts5 and scripts/build-core.sh then passed. These are transport limits. No shared scheduling rule changed.

## D093 — Keep recent voice requests on the NAS

A missing tablet confirmation can mean a timeout, disconnection, stale request or provider failure. Store the last 30 requests including transcripts for both authorized parents in a separate owner-only file, outside the clock database. Record outcomes and durations without recording audio or account traffic. Replace the history atomically and let timer operations continue when storage fails. This is diagnostic metadata and does not change scheduling policy.

TestVoiceClock initially found no history file or request details. The regression exercises real temporary SQLite and HTTP with simulated providers, restart, fallback after timeout, HTML escaping, private permissions, eviction and an unavailable history path.

## D094 — Limit clock voice control to two vacuum actions

Accepted. A parent can opt in to whole-floor cleaning and docking for anyone holding a paired tablet. A disabled switch is the default. The model supplies an action and the verified rule independently requires matching device and action words, a bounded vocabulary and empty parameters. Some phrasings will need a second try. Speech recognition can still mishear a speaker.

The clock has a dedicated socket for two empty POST requests. It never receives the vendor password or the general broker socket. A durable unique command ID is claimed before dispatch without changing timer revisions. A crash after claiming may lose the request. We prefer an unconfirmed result over repeating physical movement. A new spoken request gets a new ID.

The VoiceVacuum postconditions initially failed against an empty result. scripts/build-core.sh then passed verification and executable checks. TestVoiceVacuum initially requested timer clarification for a clean command. It now exercises parent opt-in, rejection, replay after reopen and uncertain delivery using SQLite and a simulated endpoint. TestClockVacuumBridge uses the actual client and a simulated vendor broker. Worker and installer tests cover both provider formats and socket isolation. An isolated NAS interpreter recognized start and dock, clarified negation and a room request, and kept a timed vacuuming request as a timer. No robot movement was tested.

## D095 — Offer full vacuum control on paired clocks

Extend D094 with a second parent opt-in. Preserve limited mode and the dedicated socket. The model proposes a typed request. Only the NAS vacuum adapter can send it to the vendor. The expanded prompt is reserved for explicit vacuum requests. Every paired speaker has the same rights. Confirmation is a check against mistakes, not authentication. Pending operations are single-use, in memory, tied to credential and revision and expire after 30 seconds. The clock describes full map-element replacements by type and count. The original arguments remain unchanged.

Dafny verify on core/Core.dfy initially reported seven failed obligations for permissions, confirmation and room resolution. scripts/build-core.sh passed with 232, 1 and 201 verified and executable checks green. TestRobotVoiceBoundary caught a missing resume verb. TestRobotMapPrompt caught empty or unclear replacement prompts. Both passed after correction. The clock tests first saw a missing prompt flag and clarification, the bridge returned 404, read replies were empty and the worker rejected expanded input with 400. Targeted Go race tests with sqlite_fts5 for both commands and python3 -B -m unittest tests_worker.test_clock_voice passed after implementation. These use real SQLite, simulated vendor responses and stubbed CLIs. No physical vacuum action was used for verification.

An isolated NAS cold start took 27.8 seconds to classify a room request. The expanded attempt now allows 30 seconds with a combined interpretation cap of 40 seconds. A battery question produced boolean field selectors for a parameterless read. The adapter accepts those known selectors and requests the fixed status response. Both examples failed before correction in tests_worker.test_clock_voice.

Repeated live model responses confused the battery action and tool. Common battery questions now select only the status read locally under the same permission gates. TestVoiceVacuum returned 503 with the interpreter unavailable and TestRobotMapWords rejected no-go zones. Both passed after correction with the targeted Go race tests for Robot and Voice. scripts/build-core.sh passed again with 234, 1 and 203 verified. The no and go or mop exception requires an immediately following zone or zones.

## D096 — Match speech to the vacuum's current names

An active timer exposed a misleading clarification when the provider missed a saved shortcut. With full control, use a private read-only name lookup and preserve the original transcript. Give the interpreter bounded vocabulary as untrusted user data. Match unique, plainly spoken shortcut names locally and keep spoken confirmation. A room or shortcut inferred without an explicit device can only request room cleaning or shortcut start. The existing bridge still resolves names at dispatch. The lookup caches names for a minute to limit latency, so recent changes may take time to appear. The voice settings describe the additional data shared with the provider.

TestVoiceVacuum reproduced the running-timer reply with real SQLite and a simulated vacuum. The vocabulary bridge tests first saw 404 and then a missing room list. The worker initially rejected the vocabulary field. Targeted Go race tests with sqlite_fts5 for Voice, Robot, ClockVacuum and Vacuum and python3 -B -m unittest tests_worker.test_clock_voice passed after implementation. scripts/build-core.sh reported 238, 1 and 207 verified with executable checks passing. An isolated NAS interpreter with a simulated TV timer identified one room, two rooms and a paraphrased shortcut, and clarified ambiguous and negated input. No real vacuum action was sent.

## D097 — Choose a model per voice provider

Parents can select a stronger model independently for Codex and Claude, including fallback and parent tests. Existing settings without model fields retain Luna and Haiku with low effort. New installations start with voice disabled and Sonnet Medium first, with Luna as fallback. The verified policy and the separate worker boundary reject unknown or mismatched models. Codex discards a prepared thread when the choice changes and checks the model before sending the transcript. Install the worker first so old clock requests still work during rollout.

TestVoiceModelChoices initially found missing options and accepted a mismatched model. Three worker examples initially returned 400. After implementation, go test -race -count=1 -tags sqlite_fts5 ./cmd/routine-clock -run Voice and python3 -B -m unittest tests_worker.test_clock_voice passed with simulated providers. scripts/build-core.sh passed with 239, 1 and 208 verified and executable checks passing.

Sonnet Medium first failed TestVoiceModelChoices and TestVoiceModelNewInstall and returned 400 in test_model_sonnet_medium. After adding the fixed preset, the same proof and Go commands passed, along with all 28 worker tests. Isolated live Sonnet Medium samples took 26 and 6 seconds on a busy NAS with an extended diagnostic deadline. Cold starts can exceed the normal 20-second window.

## D098 — Direct Claude API presets for paired clocks

Accepted. Repeated CLI startup timeouts led to a direct Messages API option, selected explicitly because it uses account credit. The NAS keeps the key off tablets, validates the returned intent and keeps existing scheduling and vacuum permissions. The separate, authenticated worker owns a user-only key file. Parent forms can replace or remove the key but cannot display it. Local storage checks do not establish API access. Deploy the compatible worker before the server. Existing choices keep using their original providers until a parent changes them.

TestVoiceAPIKey first failed on missing presets and rejected key actions. The four worker API examples returned 404. With the implementation, targeted Go voice race tests and simulated worker examples passed. scripts/build-core.sh reported 241, 1 and 210 verified with executable checks passing. The model list and key requirement are verified. Network transport, filesystem permissions and model responses are outside that proof. An isolated NAS benchmark with six synthetic requests returned expected actions and durations in 1.08–1.44 seconds. This is a small sample and excludes speech and tablet latency.

## D099 — Five-minute displays for untimed planner steps

Accepted. A parent can save 0 minutes for Stories or another template step. Display it for five minutes without announcing time left. Trailing cues start at the scheduled finish so the preceding activities stay put. Earlier cues each occupy five minutes within the routine. The complete display must fit inside the local day. The planner, MCP and offline clock carry the untimed flag. Update tablets to build 16 before using zero steps because earlier clients show a countdown. No schema migration is required. Replace saved zeros with positive minutes or remove them before manually downgrading to a planner that rejects zero.

The policy, SQLite, planner, MCP and display examples initially rejected zero. TestVoiceUntimedStories initially announced five minutes left. After the change, scripts/build-core.sh passed with 248, 1 and 217 verified and executable checks passing. Proofs cover displayed lengths, contiguity, end anchoring and day bounds. Go checks with sqlite_fts5 covered TestDisplayRoutine, TestUntimedStories, TestStoriesDisplayWindow, Untimed planner and MCP cases and TestVoiceUntimedStories. These exercise local adapters with temporary databases and simulated times. python3 -B -m unittest tests_worker.test_clock_voice passed 32 tests with simulated providers. Live deployment and tablet playback require separate checks.
