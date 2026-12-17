# Issue register

Authoritative unresolved findings and follow-ups, grouped by primary project. [Roadmap](PLAN.md) and [lifecycle rules](docs/PROJECT_MANAGEMENT.md) define selection, statuses and closure. Severity describes impact; priority describes recommended execution order and does not authorize work. All P1/P2/P3 assignments below are proposals from the 2026-10-14 reorganization; original severities are unchanged.

The 2026-10-08 audit used “unverified” for reported findings not confirmed against source. This reorganization preserves recorded evidence without independently verifying product defects. The P1 provider audit confirmed findings statically; F1–F3b fixed PD1/PD9, PD3–PD8 and U3 within their local scope, while PD2 remains a live gate. See [provider review](docs/validation/provider-deliverability-review.md), [implementation evidence](docs/validation/provider-implementation.md) and [P2 architecture](docs/validation/provider-transport-recommendations.md). Resolved findings are not reopened.

All Microsoft work, including Microsoft 365 and regular/personal Outlook.com, is deferred indefinitely by owner decision on 2026-10-14, until the owner explicitly chooses otherwise. PD2, DAV1–DAV3 and remaining MA4 work are retained unresolved for future development; Microsoft-specific MA1 work is also deferred. Explicit reopening is required before further investigation, implementation or live checks. Existing severity and rollout gates remain in force.

Resolved entries are one-line anchors under [Resolved issues](#resolved-issues), kept for live links; Git history holds their original reports.

## Index

- [SEND — Sending, privacy and compatibility](#send): [MA1](#ma1), [PD2](#pd2), [DAV1](#dav1), [DAV2](#dav2), [DAV3](#dav3), [SD1](#sd1), [SD2](#sd2)
- [API — Provider API activation and migration](#api): [MA4](#ma4)
- [SYNC — Mail synchronization and action reliability](#sync): [SY10](#sy10)
- [MAINT — Maintenance and documentation](#maint): [D2](#d2), [MA12](#ma12), [MA13](#ma13), [MA14](#ma14), [MA17](#ma17), [MA18](#ma18)
- [AI — AI development workflows](#ai): [AI6](#ai6)
- [WAILS — Desktop framework migration assessment](#wails): [WA1](#wa1)
- [UX — Plain-language settings and messages](#ux): [UX3](#ux3), [UX4](#ux4), [UX5](#ux5), [UX6](#ux6), [UX9](#ux9), [UX10](#ux10), [UX11](#ux11), [UX12](#ux12), [UX13](#ux13)

<a id="send"></a>

## SEND — Sending, privacy and compatibility

Project: [SEND](PLAN.md#send).

<a id="ma1"></a>

### MA1 — API Bcc privacy and local size ceiling

- **Owner / milestone:** [SEND](PLAN.md#send) / [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P1 / blocked.
- **Dependencies / gates:** Separate live authorization; provider stripping and size allowance unverified.
- **Resolution criteria:** Authorized controlled Bcc evidence establishes privacy, and the local ceiling is documented or justified; retain failed or unrun rollout gates.
- **Evidence / impact / reproduction:** original recorded finding below; product behavior was not rechecked in this task. Use its named symbol and fixtures when selecting work.

- **MA1 medium** `internal/gmailapi/send.go`, `internal/graphapi/send.go`: API clients add a `Bcc:` header for hidden envelope recipients because both providers read recipients from headers. Provider stripping of that header from delivered copies is undocumented and unverified; a Bcc recipient could be exposed. F4e implemented route activation, but the required separately authorized live Bcc check remains an unsatisfied rollout gate; activation does not establish privacy. Message size limit (25 MiB) is also a local, undocumented ceiling. 2026-10-15 static review ([evidence](docs/validation/send-2.md)): Gmail documents only that recipients are read from To/Cc/Bcc headers; no provider document covers stripping or an API size limit; live cases are specified and unrun. 2026-10-15 live cases 1–4 (Gmail, plus-aliases of the sender): case 3 passed (no `Bcc:` header when the hidden address is also in Cc); cases 1–2 are inconclusive because only the Sent copy exists, which keeps `Bcc:` as expected. Separate-recipient evidence and size case 5 remain unrun. The guard measures `req.Raw` before the added `Bcc:` header and base64url JSON encoding, so a message at the ceiling sends a larger request (34,952,544 JSON bytes with no Bcc); Gmail Help describes Bcc privacy as product behavior, and the discovery document's 35 MiB `mediaUpload.maxSize` covers the upload path Mailven does not use (branch review 2026-10-14).

<a id="pd2"></a>

### PD2 — Existing Microsoft account live compatibility

- **Owner / milestone:** [SEND](PLAN.md#send) / [SEND-3](PLAN.md#send-3).
- **Severity / proposed priority / status:** medium / P1 / deferred.
- **Dependencies / gates:** Explicit account-type evidence and separately authorized live checks; no endpoint migration approval.
- **Resolution criteria:** Recorded endpoint/account-type evidence and authorized compatibility results resolve the gate; any migration is separately scoped.
- **Evidence / impact / reproduction:** original recorded finding below; product behavior was not rechecked in this task. Use its named symbol and fixtures when selecting work.

- **PD2 medium — live compatibility gate** `app/oauth.go`, `internal/credentials/oauth_grants.go`: F1 corrects the setup guides and new personal/work defaults, verified by disposable fixtures and guarded UI checks. Existing Microsoft accounts retain their configured endpoints and unknown account type where no explicit evidence was recorded. Their prior `smtp.office365.com` endpoint can still differ from Outlook.com's published default; actual endpoint failure and migration compatibility remain unverified. Confirm account type and separately authorize live evidence before proposing any existing-account endpoint migration.

<a id="dav1"></a>

### DAV1 — DavMail 7.0.0 classic Graph refresh uses the wrong audience (upstream)

- **Owner / milestone:** [SEND](PLAN.md#send) / [SEND-4](PLAN.md#send-4).
- **Severity / proposed priority / status:** unspecified / P2 / deferred; external gateway defect, not a confirmed Mailven defect.
- **Evidence / reproduction (2026-10-14):** With `O365Graph`, Outlook desktop client ID and `enableOidc=false`, first sign-in enumerates eight folders. Restart loads the stored refresh token but `O365Token.refreshToken()` requests `Settings.getOutlookUrl()` (default Outlook resource), while `O365Authenticator.buildAuthorizeUrl()` requests Graph. Subsequent LIST returns no folders and EXAMINE INBOX fails HTTP 401 `InvalidAuthenticationToken`, “Access token validation failure. Invalid audience.” Pinned upstream source: [7.0.0 O365Token](https://github.com/mguessan/davmail/blob/7.0.0/src/java/davmail/exchange/auth/O365Token.java). [Live evidence](docs/validation/davmail-microsoft365.md).
- **Impact / workaround:** Restart/token renewal can break a working Graph connection. Local experiment sets `davmail.outlookUrl=https://graph.microsoft.com`; restart with the stored refresh token then enumerated eight folders and logged successful Graph refresh. This override is specific to the tested Graph-only configuration; normal expiry-driven renewal subsequently passed; full folder-move convergence remains unverified. No upstream patch or report submitted.
- **Dependencies / closure criteria:** Upstream fix or supported release must request the Graph audience during classic Graph refresh and pass initial sign-in, restart and actual expiry/refresh tests without this override. A local workaround does not close the upstream issue.

<a id="dav2"></a>

### DAV2 — DavMail Graph search false negatives in synthetic messages

- **Owner / milestone:** [SEND](PLAN.md#send) / [SEND-4](PLAN.md#send-4).
- **Severity / proposed priority / status:** unspecified / P3 / deferred; external gateway behavior, cause unverified.
- **Evidence / reproduction (2026-10-14):** A delivered Python-generated synthetic self-mail was visible in webmail. In one fresh gateway IMAP connection, `UID SEARCH HEADER SUBJECT <unique-subject>` returned zero and `UID SEARCH SUBJECT <same-subject>` returned one; BODY.PEEK verified its body/attachment. A later Mailven-generated synthetic message returned one with both searches. Final Sent inventory also omitted that original send with broad SUBJECT `MAILVEN-DAVMAIL-`, while its full unique subject returned the original plus reply. [Experiment evidence](docs/validation/davmail-microsoft365.md).
- **Source / uncertainty:** Pinned 7.0.0 `GraphExchangeSession.HeaderCondition` searches the MAPI `String 0x007D` transport-header property; SUBJECT searches the normal Graph subject field. This explains distinct filter paths, but not whether the first message's transport-header property is absent, formatted differently or indexed later. Fetching one message and successfully searching a different one does not prove a cache repair.
- **Impact / workaround:** Header-search false negatives can invalidate a delivery check. This experiment uses targeted SUBJECT search plus independent webmail/content evidence and never resends an uncertain message. Mailven interoperability is assessed separately.
- **Dependencies / closure criteria:** Controlled same-message comparisons and service-side property evidence identify the cause; a supported gateway release/configuration must return the expected messages for HEADER SUBJECT and broad SUBJECT queries, or its limitation must be explicitly documented upstream. No upstream report submitted.

<a id="dav3"></a>

### DAV3 — Mailven/DavMail move reconciliation stalls on pool acquisition

- **Owner / milestone:** [SEND](PLAN.md#send) / [SEND-4](PLAN.md#send-4).
- **Severity / proposed priority / status:** unspecified / P2 / deferred; failing layer not isolated.
- **Evidence (2026-10-14):** Synthetic Mailven move appeared in the dedicated server destination. Subsequent folder reconciliation stalled, and Mailven logged repeated “Timed out waiting for connection from pool” with a 120000 ms timeout. The local synthetic seed retained a negative temporary UID in the move destination while the message was moved back through webmail. Concurrent UI/background synchronization was present; one probe also received `context canceled`. [Experiment evidence](docs/validation/davmail-microsoft365.md).
- **Relevant code:** `app/actions.go` (`MoveToFolder`), `internal/sync/folders.go`, `internal/sync/messages.go`, `internal/sync/fetch.go` and `internal/imap/pool.go`. Folder sync, body fetch and move operations share the per-account pool (three connections; two-minute waiter timeout). This matches the warning duration but does not identify which operation held a lease.
- **Impact / uncertainty:** Local folder state can remain unconverged during this tested workflow. Neither a Mailven pool leak nor a DavMail deadlock is established. A duplicated read-only verification probe was stopped; earlier timeout evidence predates that duplicate. After Mailven restart, manual-only polling and serialized refresh, the cache still showed the seed in both synthetic folders; a fresh server inventory showed one in the root and none in the destination. Gateway restart restored connectivity but did not remove the stale local copy. Clean reproduction and cause isolation are still needed.
- **Dependencies / closure criteria:** Identify the failing layer using bounded pool/gateway evidence and reproduce a serialized synthetic move in both directions, with no temporary UID left behind, no pool timeout and convergence within the configured observation window. Resolve only after a proved fix or supported configuration; do not weaken concurrency checks to hide the symptom.

<a id="sd1"></a>

### SD1 — Some parent Message-IDs pass the reply filter but block the send

- **Owner / milestone:** [SEND](PLAN.md#send); no milestone yet.
- **Severity / proposed priority / status:** low / P3 / open.
- **Problem:** `replyThreadHeaders` (`app/reply_threading.go`) drops parent IDs only when `smtp.ValidMessageID` rejects them. A non-ASCII ID is accepted by `net/mail`, so the send then requires SMTPUTF8 and fails on a server without it. There is no length limit and folding keeps one word whole, so a very long ID (close to 1000 bytes) fails the 998-byte line check in `ValidateMessage` (`internal/smtp/preflight.go`).
- **Impact:** A reply or forward to such a message cannot be sent, contrary to the intent of dropping unusable parent IDs.
- **Evidence:** static review of `3c88d34` on 2026-11-26; not reproduced with a test or a server.
- **Resolution criteria:** Tests show that non-ASCII and overlong parent IDs are dropped (or safely sent) and the reply still sends.

<a id="sd2"></a>

### SD2 — `ValidMessageID` accepts surrounding whitespace

- **Owner / milestone:** [SEND](PLAN.md#send); no milestone yet.
- **Severity / proposed priority / status:** low / P3 / open.
- **Problem:** `smtp.ValidMessageID` (`internal/smtp/preflight.go`) checks `strings.Fields`, which ignores leading and trailing whitespace, so an ID followed by CR LF is reported valid.
- **Impact:** None known today: its only production caller passes `ensureAngleBrackets` output, which is trimmed first. A new caller could rely on the exported check and write an unsafe header value.
- **Evidence:** static review of `3c88d34` on 2026-11-26; not reproduced with a test.
- **Resolution criteria:** `TestValidMessageID` rejects leading or trailing whitespace, including CR and LF.

<a id="api"></a>

## API — Provider API activation and migration

Project: [API](PLAN.md#api).

<a id="ma4"></a>

### MA4 — Shared mailbox API activation

- **Owner / milestone:** [API](PLAN.md#api) / [API-1](PLAN.md#api-1), proposed [API-6](PLAN.md#api-6).
- **Severity / proposed priority / status:** low / P2 / deferred (local implementation done in API-6; remaining Microsoft work deferred 2026-10-14; live evidence pending).
- **Dependencies / gates:** Recorded live Graph identity, delegation, sender/Sent/Bcc evidence under separate authorization.
- **Resolution criteria:** Shared identity storage and activation are designed and verified before shared migration is offered.
- **Evidence / impact / reproduction:** original recorded finding below; blockers rechecked read-only on 2026-10-14; [design](docs/SHARED_MAILBOX_API_DESIGN.md) documents identity/grant/activation requirements. API-6 implemented identity storage, parent-owned grants and consent locally ([evidence](docs/validation/api-6.md)); activation and migration stay closed by `sharedMailboxLiveVerified=false` until live checks are recorded.

- **MA4 low** `app/api_route.go` `ActivateMailAPIRoute`: shared (delegated) mailbox routes cannot be activated because the Graph shared-mailbox address is not stored and `apiRemote` rejects shared routes. Found in F4e-3; needs shared-mailbox identity storage before a later milestone. F5a left it open: storing the address is not cheap (route schema, Graph delegate flow, read/write clients); shared routes stay unmigratable with that reason.

<a id="sync"></a>

## SYNC — Mail synchronization and action reliability

Project: [SYNC](PLAN.md#sync).

<a id="sy10"></a>

### SY10 — Older Graph mail is not reachable beyond the sync window

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-6](PLAN.md#sync-6); found while assessing partial sync (2026-10-15). Gmail API accounts were covered by [SYNC-5](PLAN.md#sync-5) and IMAP by [SYNC-7](PLAN.md#sync-7).
- **Severity / proposed priority / status:** low / P3 / deferred (the remaining Graph work is deferred with the Microsoft work under [SYNC-6](PLAN.md#sync-6)).
- **Evidence:** the chat search reads only the local store, which holds the sync window. Accounts on the Gmail API route ([SYNC-5](PLAN.md#sync-5)) and IMAP accounts ([SYNC-7](PLAN.md#sync-7)) have "Search the whole mailbox" and "Load older mail", which store and pin older mail ([MAIL_APIS](docs/MAIL_APIS.md)). Graph has no server search and its sync deletes what falls outside the window, so Graph accounts have nothing to offer yet (deferred with the Microsoft work).
- **Resolution criteria:** Graph accounts offer the same search and Load older beyond the window.

<a id="maint"></a>

## MAINT — Maintenance and documentation

Project: [MAINT](PLAN.md#maint).

<a id="d2"></a>

### D2 — TypeScript 7 tooling compatibility

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [D2](PLAN.md#d2).
- **Severity / proposed priority / status:** low / P3 / deferred.
- **Dependencies / gates:** Both tooling peer ranges block upgrade; recheck before proposing it.
- **Resolution criteria:** Both tools accept TypeScript 7 and a separately authorized upgrade passes required frontend checks.
- **Evidence / impact / reproduction:** original recorded finding below; product behavior was not rechecked in this task. Use its named symbol and fixtures when selecting work.

- **D2 low** `frontend/package.json`: TypeScript 7 remains blocked upstream.
  Verified on 2026-10-12 with `npm view <package>@latest version peerDependencies --json`:
  TypeScript 7.0.2 is published, but latest `typescript-eslint` 8.71.1 requires
  `>=4.8.4 <6.1.0` and `svelte-check` 4.7.6 requires `^5.0.0 || ^6.0.0`.
  Both tools are already current here; retain TypeScript ~6.0.3 until both accept 7.
  Recheck using the commands in `CONTRIBUTING.md`.

<a id="ma12"></a>

### MA12 — UI tests load their fakes from the run-mailven skill

- **Owner / milestone:** [MAINT](PLAN.md#maint) / unassigned; found 2026-11-08 by a code review of the per-subject Reply change, verified by reading the code.
- **Severity / proposed priority / status:** low / P3 / open.
- **Resolution criteria:** shared UI test fakes live under `tests/ui/` (or one shared fixtures directory that both the tests and run-mailven use), and the suites no longer read files from `.agents/skills/`.
- **Evidence / impact / reproduction:** `tests/ui/harness.cjs` and the `chat-compose`, `chat-compose-extras`, `chat-composer-card`, `chat-flat` and `chat-presentation` suites read `fake-backend.js`, `screenshot-fakes.js`, `composer-fakes.js` and `pw.js` from `.agents/skills/run-mailven/`. Moving or renaming those agent-skill helpers breaks the test suite at load time.

<a id="ma13"></a>

### MA13 — Wails v2.16.0 has unpatched security advisories

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [W3-S8](PLAN.md#w3-s8) (v3 cutover); found 2026-11-19 while reviewing [the Wails assessment brief](docs/PLAN-migration.md) against official sources. Independent of the [WAILS](PLAN.md#wails) v3 assessment. Fixing it is a dependency upgrade, which the roadmap does not authorize without owner approval.
- **Severity / proposed priority / status:** high (upstream rating of GHSA-r5j2-ghh9-2jqw) / P1 / open. **Owner decision 2026-12-17:** the v2 upgrade is declined; all Wails v2 work is dropped in favour of the [Wails v3 migration](PLAN.md#wails). Released builds keep these advisories until the v3 cutover ships.
- **Evidence / impact:** `go.mod` pins `github.com/wailsapp/wails/v2 v2.16.0`. The [Wails advisories](https://github.com/wailsapp/wails/security/advisories) list v2 < 2.17.0 as affected by GHSA-c8qg-xhgr-798r (high, Windows notification text run as PowerShell), GHSA-qg59-r6hv-pvm6 (high, `wails dev` IPC accepts any origin; dev only), GHSA-cjw4-96p8-36wh (low, `wailsapp/mimetype` fork) and GHSA-3vcq-4frm-47ph (low, templates; CLI only). The advisories list v2 <= 2.17.0 as affected by GHSA-r5j2-ghh9-2jqw (high): on Linux, script in a cross-origin or sandboxed iframe can call bound Go methods, and the advisory notes that `allow-scripts` sandboxing is not sufficient. Mailven shows email HTML in a `sandbox="allow-scripts …"` `srcdoc` iframe (`frontend/src/lib/components/viewer/EmailBody.svelte`). The bluemonday sanitizer (`internal/email/sanitizer.go`) strips email scripts first, so exploitation needs a sanitizer bypass; the advisory fix is a missing defense-in-depth layer. Whether Mailven calls the affected Windows notification path was not checked. 2026-11-19 (W3-M3, unverified): the iframe CSP (`frontend/src/lib/components/viewer/emailBodyIframe.ts:200`) sets `default-src 'self' data:` with no explicit `connect-src`; whether that blocks `fetch` to the bridge from an opaque-origin `srcdoc` is untested, so an explicit `connect-src 'none'` is a candidate defense-in-depth layer. 2026-11-19 ([W3-SP1](PLAN.md#w3-sp1), on Wails v3.1.0 only): with Mailven's sandbox and CSP, `default-src 'self'` did not stop `fetch`/XHR to the bridge, and `connect-src 'none'` stopped script requests but not `<img>`/CSS `url()` subresource loads; the sanitizer keeps relative CSS `url()` and `table background` URLs ([WA1](#wa1)). Whether the v2 bridge accepts such loads was not tested.
- **Resolution criteria:** Mailven ships on Wails v3 ([W3-S8](PLAN.md#w3-s8) cutover) with [WA1](#wa1) resolved, so no released build uses Wails v2. (Superseded criterion, declined 2026-12-17: upgrade Wails v2 to v2.17.1 or later.)

<a id="ma14"></a>

### MA14 — Doc-link checker accepts heading slugs GitHub does not render

- **Owner / milestone:** [MAINT](PLAN.md#maint) / unassigned; found 2026-11-19 by the [W3-M7](PLAN.md#w3-m7) independent review.
- **Severity / proposed priority / status:** low / P3 / open.
- **Evidence / impact:** `tools/project_markdown.py` `slugify` drops punctuation and then collapses runs of whitespace into one hyphen, and `anchors()` registers only that slug (plus explicit `<a id>` anchors). For a heading such as `Assumptions / test environment`, GitHub renders `#assumptions--test-environment`, but the checker registers only `#assumptions-test-environment`: it rejects the correct link and accepts a broken one (headings with ` + `, ` & ` or ` / ` work today only through explicit anchors). A link of the collapsed form passed `tools/check-doc-links.py` yet was broken on GitHub (fixed in `docs/wails-v3/ASSESSMENT.md` with an explicit anchor). Also, run without arguments the checker covers only uncommitted changes, so on a clean tree it checks 0 paths; a baseline doc recorded that as a pass.
- **Resolution criteria:** `slugify` matches GitHub (each space becomes a hyphen, no collapsing), so the checker accepts only slugs GitHub renders (or explicit `<a id>` anchors), a regression test covers a heading with ` / ` and ` + `, any existing links it then reports are fixed, and the no-argument behaviour is either documented in CONTRIBUTING or prints a hint when it checks 0 paths.

<a id="ma17"></a>

### MA17 — bits-ui after 2.19.5 breaks Select trigger names in settings

- **Owner / milestone:** [MAINT](PLAN.md#maint) / unassigned; found 2026-12-17 when Dependabot PR #11 auto-merged bits-ui 2.24.0 before its UI tests finished.
- **Severity / proposed priority / status:** medium / P2 / open (mitigated: bits-ui pinned to 2.19.5).
- **Problem:** with bits-ui 2.24.0, the settings and account dialogs' `Select` trigger buttons have no accessible name (`settings-readability`/`settings-layout` audits report "combobox has no accessible name"), and 14 UI tests that pick options by name time out.
- **Impact / evidence:** `make test-ui` on `main` at `e76e76e` failed 14 of 337 tests in CI; `node tests/ui/run.mjs settings-layout` fails 2 of 10 locally with 2.24.0 and passes 10 of 10 with 2.19.5.
- **Mitigation:** `frontend/package.json` pins `bits-ui` to `2.19.5`, and `.github/dependabot.yml` ignores newer bits-ui versions.
- **Resolution criteria:** label the `Select` triggers so they keep an accessible name on current bits-ui (or bits-ui restores it), `make test-ui` passes on the newer version, and the pin and Dependabot ignore are removed.

<a id="ma18"></a>

### MA18 — TypeScript 7 is blocked by typescript-eslint and svelte-check

- **Owner / milestone:** [MAINT](PLAN.md#maint) / unassigned; found 2026-12-17 when Dependabot PR #9 (TypeScript 6.0.3 → 7.0.2) failed `npm ci` with ERESOLVE.
- **Severity / proposed priority / status:** low / P3 / open (Dependabot ignores TypeScript >= 7).
- **Problem:** TypeScript 7.0 (the Go-native compiler) has no JavaScript compiler API. typescript-eslint 8.76.0 requires `typescript >=4.8.4 <6.1.0`; its experimental tsgo backend needs TypeScript 7.1 as the optional `@typescript/native` peer beside TypeScript 6 (upstream tracking: typescript-eslint#10940). svelte-check 4.8.1 accepts TypeScript `^7.1.0` but not 7.0. Wails is not involved: `vite build` does not run `tsc`.
- **Resolution criteria:** once TypeScript 7.1 is stable, keep TypeScript 6 as `typescript`, add `@typescript/native` (7.1) with typescript-eslint's tsgo backend and svelte-check 4.8+, confirm `npm run check`, `npm run lint` and `make test-ui` pass (including the generated `frontend/wailsjs` bindings), then remove the Dependabot ignore.

<a id="ai"></a>

## AI — AI development workflows

Project: [AI](PLAN.md#ai).

<a id="ai6"></a>

### AI6 — Remaining workflow routing and context evidence

- **Owner / milestone:** [AI](PLAN.md#ai) / [G4](PLAN.md#g4).
- **Severity / proposed priority / status:** unspecified (verification follow-up, not a confirmed defect) / P3 / deferred.
- **Problem / evidence:** broader Claude workflow compliance/routing beyond handoff and comparable context savings remain unverified. [G1–G3 record](docs/validation/shared-skills-g3.md) distinguishes discovery, parsing and runtime evidence; [AI5](docs/validation/shared-handoff-ai5.md) completed bidirectional handoff verification on 2026-10-14. Those results do not establish the remaining G4 claims.
- **Dependencies / closure:** explicit selection on a new branch; configured-host availability, comparable measurements and representative routing trials. Close only with recorded evidence or an explicit decision to retire the claims; do not alter personal CLI settings.

<a id="wails"></a>

## WAILS — Desktop framework migration assessment

Project: [WAILS](PLAN.md#wails).

The 2026-10-14 deferral until a stable Wails v3 release ended when the owner reopened the project on 2026-11-19 (v3.0.0 stable 2026-10-26; v3.1.0 latest); each milestone still needs owner selection. The assessment finished with W3-M7 on 2026-11-19 with a proposed DEFER ([executive decision](docs/wails-v3/ASSESSMENT.md#executive-decision)); its blockers are open research questions, not confirmed defects. On 2026-12-17 the owner rejected DEFER, chose to migrate and dropped all Wails v2 work. The iframe exposure question is shared with [MA13](#ma13).

<a id="wa1"></a>

### WA1 — Mail-iframe content can invoke bound methods on Wails v3.1.0

- **Owner / milestone:** [WAILS](PLAN.md#wails) / found by [W3-SP1](PLAN.md#w3-sp1) on 2026-11-19; blocks [W3-SP3](PLAN.md#w3-sp3), [W3-SP2](PLAN.md#w3-sp2) and every migration stage; mitigation spike [W3-SP1b](PLAN.md#w3-sp1b) approved 2026-11-20; Mailven-side mitigation planned in [W3-S2](PLAN.md#w3-s2). Related: [MA13](#ma13) (separate v2 advisory).
- **Severity / proposed priority / status:** high (on a v3 candidate; no released Mailven build is affected, since `main` is on v2) / P1 for any v3 work / open.
- **Evidence / impact:** [validation record](docs/validation/w3-sp1.md). On v3.1.0 desktop Linux (GTK4/WebKitGTK 6.0), `/wails/runtime` has no origin or HTTP-method check (`transport_http_notserver.go`) and accepts calls as GET query parameters (`transport_http.go` `processBody`). In a probe app, an iframe configured exactly like Mailven's email view (same `sandbox`, same CSP, images blocked or allowed) invoked a bound method through `fetch`, XHR, `<img>`, CSS `url()`, `<iframe src>` and `meta refresh`. Adding `connect-src 'none'; form-action 'none'; frame-src 'none'` stopped the script and frame vectors but not `<img>` or CSS `url()`. Mailven's sanitizer keeps relative CSS `url(...)` in inline styles and relative `table background` attributes, so script-free email markup could reach any bound method blind, with sender-chosen arguments, if Mailven ran on v3.1.0 as is. Not reproduced in Mailven itself.
- **Resolution criteria:** a mitigation (an upstream Wails fix, a Mailven-side `/wails/runtime` guard middleware, sanitizer stripping of relative and `wails:` URLs in CSS and `background`, and/or an `img-src` without `'self'`) is designed, separately approved and implemented, and the W3-SP1 corpus re-run shows zero frame-originated `/wails/runtime` requests reaching a bound method in all CSP variants. A W3-SP1b pass lets W3-SP3 and W3-SP2 run (owner, 2026-12-17); WA1 itself closes when the mitigation is implemented in Mailven ([W3-S2](PLAN.md#w3-s2)).

<a id="ux"></a>

## UX — Plain-language settings and messages

Project: [UX](PLAN.md#ux).

<a id="ux3"></a>

### UX3 — PGP banners and help state things the code doesn't do

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-5](PLAN.md#ux-5). Found 2026-11-09 by the UX-0 annotation pass; verified by reading `internal/pgp/verifier.go`.
- **Severity / proposed priority / status:** unspecified / P2 / open.
- **Resolution criteria:** every PGP banner and help string matches the verifier: the text or the code is changed so that no message shows a promise the code doesn't keep.
- **Evidence / impact / reproduction:** `security.noRecipientPGPKeysHelp` says keys "are automatically saved when you receive PGP-signed messages", but `cacheSenderKey` runs only after a signature verifies against a key Mailven already has (`verifier.go:166`–`192`), so receiving signed mail never adds a new key. `viewer.pgpUnknownKey` shows "Unknown key {keyId}", but `extractKeyIDFromSignature` always returns `""` (`verifier.go:255`), so the ID is always blank. `StatusRevokedKey` (`internal/pgp/model.go:19`) is never set, so `viewer.pgpRevokedKey` never appears. `viewer.pgpSignedBy` shows a green "Signed by {email}" for any key in the keyring, including keys found by WKD or a key server, without saying the key was not checked by the user (UX-SEC-5).

<a id="ux4"></a>

### UX4 — Force re-sync deletes local copies without asking

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-3](PLAN.md#ux-3). Found 2026-11-09 by the UX-0 annotation pass; verified by reading the code.
- **Severity / proposed priority / status:** unspecified / P3 / open.
- **Resolution criteria:** the folder menu's re-download action asks first and says what is removed and that it downloads again (UX-CTRL matrix, one-off destructive action).
- **Evidence / impact / reproduction:** `FolderContextMenu.svelte:95` calls `handleSyncFolder(true)` straight from the menu; `ForceSyncFolder` (`app/sync.go:170`) clears every stored body and deletes every attachment in the folder before downloading again. Offline, or for a large folder, the mail is unreadable until the download finishes.

<a id="ux5"></a>

### UX5 — Status and error text that is wrong as shown

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-3](PLAN.md#ux-3) (sidebar, toasts), [UX-2](PLAN.md#ux-2) (calendar settings, compose mode). Found 2026-11-09 by the UX-0 annotation pass; each verified in the cited file.
- **Severity / proposed priority / status:** unspecified / P3 / open.
- **Resolution criteria:** each case below shows correct, complete English.
- **Evidence / impact / reproduction:** (1) Calendar settings shows "Synced just now ago": `lastSyncLabel` passes the literal `'just now'` into "Synced {time} ago" and builds `m`/`h`/`d` in code (`extensions/calendar/frontend/components/CalendarSettingsSourcesSection.svelte:157`–`167`). (2) `sidebar.syncError` says "Sync error. Try again...", but the button opens the sync status dialog and does not retry (`AccountSection.svelte:193`). (3) `toast.failedToPrepare` shows a raw mode code such as `reply-all` (`appComposer.svelte.ts:148`). (4) Several toasts append raw `err.message` (`SendAsSection.svelte:32`, `:46`; `GoogleSetupCheck.svelte:33`; `ContactsSettingsDialog.svelte:81`, `:101`; `chatThread.svelte.ts:409`), against UX-COPY-8. (5) Choosing *Detached window* for compose mode also changes the mailto mode without saying so (`SettingsDialog.svelte:430`).

<a id="ux6"></a>

### UX6 — Locale keys with no use

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-1](PLAN.md#ux-1)–[UX-5](PLAN.md#ux-5), each for its namespaces. Found 2026-11-09 by `docs/plans/ux-0/audit.py`.
- **Severity / proposed priority / status:** unspecified / P3 / open.
- **Resolution criteria:** each key the audit marks `unused?` is either removed from `en.json` or shown to be used (and the script taught to find it).
- **Evidence / impact / reproduction:** 29 in-scope keys are quoted by no source file and built by no template literal, for example `viewer.print`, `viewer.markAsSpam`, `toast.trashEmptied`, `messageList.syncNow` and `contactSource.enableWriteAccess`; rerun `python3 docs/plans/ux-0/audit.py` and search the audit for `unused?`. They cost translators and auditors time and can mislead.

<a id="ux9"></a>

### UX9 — PGP revocation is never checked, and the "revoked key" banner can't appear

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-9](PLAN.md#ux-9) (proposed 2026-12-17). Found 2026-11-16 by [UX-5](PLAN.md#ux-5), which mapped each banner to its verification code.
- **Severity / proposed priority / status:** unspecified / P2 / open (uncertain: whether the OpenPGP library already rejects revoked keys, which would show "couldn't confirm this signature" instead).
- **Resolution criteria:** a signature from a revoked PGP key shows the revoked-key banner (or the status is removed with its string), covered by a verifier test.
- **Evidence / impact / reproduction:** `internal/pgp/model.go` defines `StatusRevokedKey`, but `internal/pgp/verifier.go` only returns `StatusExpiredKey`, `StatusUnknownKey`, `StatusInvalid` and `StatusSigned`; `IsKeyExpired` checks expiry only. Not reproduced with a revoked test key.

<a id="ux10"></a>

### UX10 — Some failure messages outside the toast namespace still lack a next step

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-3](PLAN.md#ux-3) rewrote the `toast` and `sidebar.sync*` strings and every toast main line that showed raw error text; this is the remainder, left for [UX-4](PLAN.md#ux-4) (`identity`) and a later pass. Found 2026-11-18.
- **Severity / proposed priority / status:** low / P3 / open. **Update 2026-11-18:** UX-4 rewrote the `identity.*` failure strings (item 1's `identity` part is done); `composer.failedTo*` and the other items remain.
- **Resolution criteria:** each failure toast and failed-state message below says what happened and what to do, with raw error text behind "Show details" (UX-COPY-8).
- **Evidence / impact / reproduction:** (1) `identity.failedTo*`, `identity.googleCheck*`, `identity.sendAsAddFailed`, `identity.sendAsRefreshFailed`, `composer.failedTo*` and the `security.failedTo*` strings still read "Failed to X" with no next step; they are shown by `addToast` calls outside the `toast` namespace. (2) `ChatPendingBubble.svelte` shows the raw send error (`pending.error`) in the chat bubble; it is not a toast, so it needs its own "Show details" layer. (3) The update status dialog's phase labels (`phaseLabel`, for example "Fetching headers 50%") still use "headers"; `tests/ui/sync-status.test.cjs` asserts that text. (4) `OAuthCredsSlotEditor.svelte` asks for confirmation with a hard-coded English `confirm()` string.

<a id="ux11"></a>

### UX11 — Settings → Accounts "OAuth Credentials" section is hard-coded English with protocol names

- **Owner / milestone:** [UX](PLAN.md#ux) / unassigned (a later UX pass). Found 2026-11-18 while checking the UX-4 user guides.
- **Severity / proposed priority / status:** low / P3 / open.
- **Resolution criteria:** the section's heading, help text and buttons come from `en.json`, and the heading leads with a plain term ([UX-COPY-4](docs/UX_GUIDELINES.md)); the user guides and the `google-setup-guide` and `google-client-import` tests use the new heading.
- **Evidence / impact / reproduction:** `CoreOAuthSection.svelte:36` renders the literal "OAuth Credentials" and "(advanced)", and its help paragraph ("The OAuth Client ID and Secret…") is hard-coded, so the UX-0 audit and the UX-TEST-2 jargon scan never see it. It is already collapsed, so the expert detail is in the right layer; only the wording and localization are off. `docs/user-guide/getting-started/first-account/google-oauth-credentials.md` names the heading.

<a id="ux12"></a>

### UX12 — `AccountDialog.svelte` is over the 500-line component limit

- **Owner / milestone:** [UX](PLAN.md#ux) / unassigned. Found 2026-11-18 during the UX-7 acceptance check.
- **Severity / proposed priority / status:** low / P3 / open.
- **Resolution criteria:** `frontend/src/lib/components/settings/AccountDialog.svelte` is under 500 lines, split along existing section boundaries, with the Accounts UI tests still passing.
- **Evidence / impact / reproduction:** `wc -l` reports 502 lines. It predates UX-7, which did not change it. Maintenance only.

<a id="ux13"></a>

### UX13 — Composer attachment remove button is invisible when focused by keyboard

- **Owner / milestone:** [UX](PLAN.md#ux) / unassigned. Found 2026-11-18 by the [UX-8](PLAN.md#ux-8) sweep for `opacity-0 group-hover:opacity-100` (UX-A11Y-1); the Composer was outside UX-8's audited areas.
- **Severity / proposed priority / status:** low / P3 / open.
- **Resolution criteria:** the remove button in `ComposerAttachmentList.svelte` is visible whenever it has keyboard focus (add `focus-visible:opacity-100`), is at least 24×24 px (UX-A11Y-4), and a UI test covers both.
- **Evidence / impact / reproduction:** the button has `opacity-0 group-hover:opacity-100` and no focus style, so a keyboard user tabs onto an invisible control. It is `p-0.5` around a 14 px icon, about 18 px square. Not reproduced in a browser; read from the source.

## Resolved issues

One line per resolved entry, kept so existing links resolve. <a id="goauth"></a><a id="chat"></a><a id="ds"></a><a id="cf"></a>Projects with no open issue: GOAUTH, CHAT, DS, CF.

- <a id="pd10"></a>**PD10 — Gmail API skips exact-final-MIME validation** (SEND): resolved 2026-10-16.
- <a id="cd2"></a>**CD2 — Autosave encryption failure policy** (SEND): resolved 2026-10-14.
- <a id="ma7"></a>**MA7 — Interrupted activation leaves the route active** (API): resolved 2026-10-15.
- <a id="ma8"></a>**MA8 — Account settings cannot be saved on an API route** (API): resolved 2026-10-15.
- <a id="f5b-1"></a>**F5b-1 — Full migration snapshot restoration** (API): resolved 2026-10-14.
- <a id="f5b-3"></a>**F5b-3 — Rollback sync progress and scheduler coverage** (API): resolved 2026-10-14.
- <a id="r2"></a>**R2 — Sent-copy reconciliation cost** (SYNC): resolved 2026-10-14.
- <a id="sy2"></a>**SY2 — Oversized Graph message blocks cursor** (SYNC): resolved 2026-10-14.
- <a id="sy3"></a>**SY3 — Graph delta reconciliation cost** (SYNC): resolved 2026-10-14.
- <a id="sy4"></a>**SY4 — Gmail reconciliation memory** (SYNC): resolved 2026-10-14.
- <a id="sy5"></a>**SY5 — Gmail reset requests and 5xx classification** (SYNC): resolved 2026-10-14.
- <a id="sy6"></a>**SY6 — Missing Date uses ingest time** (SYNC): resolved 2026-10-14.
- <a id="sy7"></a>**SY7 — Gmail activation exceeds the quota and ignores the sync period** (SYNC): resolved 2026-10-15.
- <a id="sy8"></a>**SY8 — Oversized Gmail message blocks reconcile** (SYNC): resolved 2026-10-15.
- <a id="sy9"></a>**SY9 — Removing an account hangs on a busy IMAP connection** (SYNC): resolved 2026-10-15.
- <a id="r3"></a>**R3 — API move re-key failure** (SYNC): resolved 2026-10-14.
- <a id="r4"></a>**R4 — Partial batch move UI refresh** (SYNC): resolved 2026-10-14.
- <a id="go4"></a>**GO4 — Add Account does not show which Google client signs in** (GOAUTH): resolved 2026-10-18.
- <a id="go3"></a>**GO3 — Setup checklist buttons submit the Add Account form** (GOAUTH): resolved 2026-10-16.
- <a id="go1"></a>**GO1 — A disabled Google API is reported as an authorization problem** (GOAUTH): resolved.
- <a id="go2"></a>**GO2 — Docs say the Gmail API is needed only for the API route** (GOAUTH): resolved.
- <a id="ch1"></a>**CH1 — Pending bubble reads "Sending…" during chat sender review** (CHAT): resolved 2026-10-16.
- <a id="r1"></a>**R1 — Chat sender review** (CHAT): resolved 2026-10-14.
- <a id="ma2"></a>**MA2 — Go formatting follow-up** (MAINT): resolved 2026-10-14.
- <a id="ma6"></a>**MA6 — Landing evidence branch coverage** (MAINT): resolved 2026-10-14.
- <a id="doc6"></a>**DOC6 — Provider and settings guides still deny snapshot restoration** (MAINT): resolved 2026-10-16.
- <a id="ui11"></a>**UI11 — Settings readability and clarity review** (MAINT): resolved 2026-10-18.
- <a id="ui12"></a>**UI12 — Remaining Settings readability follow-ups** (MAINT): resolved 2026-10-18.
- <a id="ui13"></a>**UI13 — Input placeholders read almost like entered values** (MAINT): resolved 2026-10-19.
- <a id="ma9"></a>**MA9 — `make generate` writes the Wails runtime files as 0755** (MAINT): resolved 2026-10-16.
- <a id="tf3"></a>**TF3 — Go tests leave credentials in the developer's OS keyring** (MAINT): resolved 2026-10-16.
- <a id="sy1"></a>**SY1 — Duplicated API reader logic** (MAINT): resolved 2026-10-14.
- <a id="doc4"></a>**DOC4 — All Inboxes shortcut guidance** (MAINT): resolved 2026-10-14.
- <a id="doc5"></a>**DOC5 — Broken FAQ and log links** (MAINT): resolved 2026-10-14.
- <a id="l2"></a>**L2 — Legal review flag** (MAINT): resolved 2026-10-14.
- <a id="l3"></a>**L3 — Legal review flag** (MAINT): resolved 2026-10-14.
- <a id="ui1"></a>**UI1 — Light-theme primary text contrast** (MAINT): resolved.
- <a id="ui2"></a>**UI2 — Closed narrow sidebar stays in the Tab order** (MAINT): resolved.
- <a id="ui3"></a>**UI3 — Chat row menu lists Archive twice** (MAINT): resolved 2026-10-16.
- <a id="ui4"></a>**UI4 — Closed responsive viewer retains focusable controls** (MAINT): resolved.
- <a id="ui5"></a>**UI5 — App.svelte exceeds the component size limit** (MAINT): resolved 2026-10-16.
- <a id="ui6"></a>**UI6 — Other components exceed the component size limit** (MAINT): resolved 2026-10-16.
- <a id="ui14"></a>**UI14 — Account check summary says sign-in passed when it was skipped** (MAINT): resolved 2026-10-19.
- <a id="ui15"></a>**UI15 — Account settings apply stale async responses** (MAINT): resolved 2026-10-19.
- <a id="ui16"></a>**UI16 — Composer placeholder is below 4.5:1 on white** (MAINT): resolved 2026-10-19.
- <a id="ma11"></a>**MA11 — Store row loops do not check `rows.Err()`** (MAINT): resolved 2026-10-19.
- <a id="ma10"></a>**MA10 — Chat code review cleanups** (MAINT): resolved 2026-10-16.
- <a id="tf1"></a>**TF1 — TestSyncerSubscriptionsPerInstance flakes on TempDir cleanup** (MAINT): resolved 2026-10-16.
- <a id="tf2"></a>**TF2 — Activation-failure tests wait out the real API backoff** (MAINT): resolved 2026-10-16.
- <a id="ui17"></a>**UI17 — Chat row quick actions are nested inside the option** (DS): resolved 2026-10-21.
- <a id="ui18"></a>**UI18 — Signatures share the quoted-text fold** (DS): resolved 2026-10-21.
- <a id="ui19"></a>**UI19 — Source sidebar options have no listbox owner** (DS): resolved 2026-10-21.
- <a id="ui20"></a>**UI20 — Fixtures and tests depend on the wall clock** (DS): resolved 2026-10-21.
- <a id="ui21"></a>**UI21 — Inbox rows rarely show the "You:" prefix** (CF): resolved 2026-10-22.
- <a id="ui22"></a>**UI22 — No search within an open conversation** (CF): resolved 2026-10-22.
- <a id="ui23"></a>**UI23 — The quick reply cannot change the topic or add Cc/Bcc** (CF): resolved 2026-10-22.
- <a id="ux1"></a>**UX1 — Settings controls don't show when changes apply** (UX): resolved 2026-11-18.
- <a id="ux2"></a>**UX2 — Six General settings change nothing** (UX): resolved 2026-11-15.
- <a id="ux7"></a>**UX7 — Language picker offers one choice** (UX): resolved 2026-11-18.
- <a id="ux8"></a>**UX8 — Title bar restart prompt can ask for a restart that isn't needed** (UX): resolved 2026-11-18.

## Recurring problems

Track environment/tooling symptoms, workaround and count here; on a second occurrence or a costly first occurrence, promote the solution into applicable guidance and remove the tally.

- **`chat-anchor` day-label flake** (count 1, 2026-11-18): a full UI run failed "the day label clears the sticky heading after the jump (Accounts collapsed)" with `Cannot read properties of null (reading 'previousElementSibling')`; the file passed alone. Workaround: rerun the file; if it recurs, wait for the day label before reading its sibling.
