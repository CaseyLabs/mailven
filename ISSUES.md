# Issue register

Authoritative unresolved findings and follow-ups, grouped by primary project. [Roadmap](PLAN.md) and [lifecycle rules](docs/PROJECT_MANAGEMENT.md) define selection, statuses and closure. Severity describes impact; priority describes recommended execution order and does not authorize work. All P1/P2/P3 assignments below are proposals from the 2026-10-14 reorganization; original severities are unchanged.

The 2026-10-08 audit used “unverified” for reported findings not confirmed against source. This reorganization preserves recorded evidence without independently verifying product defects. The P1 provider audit confirmed findings statically; F1–F3b fixed PD1/PD9, PD3–PD8 and U3 within their local scope, while PD2 remains a live gate. See [provider review](docs/validation/provider-deliverability-review.md), [implementation evidence](docs/validation/provider-implementation.md) and [P2 architecture](docs/validation/provider-transport-recommendations.md). Resolved findings are not reopened.

All Microsoft work, including Microsoft 365 and regular/personal Outlook.com, is deferred indefinitely by owner decision on 2026-10-14, until the owner explicitly chooses otherwise. PD2, DAV1–DAV3 and remaining MA4 work are retained unresolved for future development; Microsoft-specific MA1 work is also deferred. Explicit reopening is required before further investigation, implementation or live checks. Existing severity and rollout gates remain in force.

Resolved entries below are compact references retained for live links; Git history holds their original reports.

## Index

- [SEND — Sending, privacy and compatibility](#send): [MA1](#ma1), [PD2](#pd2), [DAV1](#dav1), [DAV2](#dav2), [DAV3](#dav3), [SD1](#sd1), [SD2](#sd2)
- [API — Provider API activation and migration](#api): [MA4](#ma4)
- [SYNC — Mail synchronization and action reliability](#sync): [SY10](#sy10)
- [GOAUTH — Google OAuth client setup](#goauth): no unresolved issue recorded
- [CHAT — Chat composer sender review](#chat): no unresolved issue recorded
- [MAINT — Maintenance and documentation](#maint): [D2](#d2), [MA12](#ma12), [MA13](#ma13), [MA14](#ma14), [MA17](#ma17)
- [AI — AI development workflows](#ai): [AI6](#ai6)
- [WAILS — Desktop framework migration assessment](#wails): [WA1](#wa1)
- [DS — Reading-first redesign](#ds): no unresolved issue recorded
- [CF — Chat-first revision](#cf): no unresolved issue recorded
- [UX — Plain-language settings and messages](#ux): [UX1](#ux1), [UX2](#ux2), [UX3](#ux3), [UX4](#ux4), [UX5](#ux5), [UX6](#ux6), [UX7](#ux7)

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

<a id="pd10"></a>

### PD10 — Gmail API skips exact-final-MIME validation

- **Owner / milestone:** [SEND](PLAN.md#send); found during [SEND-2](PLAN.md#send-2); fixed 2026-10-16 as an independent fix.
- **Severity / proposed priority / status:** unspecified (static follow-up) / P2 / resolved (2026-10-16).
- **Resolution:** `gmailapi.Preflight` now runs `smtp.ValidateMessage(raw, true)`, the check SMTP applies, after the size check, so a message with a bad header, overlong line, control byte or stray Bcc is rejected before any HTTP request (`TestPreflightRejectsInvalidFinalMIMEWithoutSubmission`). `submission.WithBcc` folds the added Bcc header at address boundaries (900-byte lines), so a long hidden list keeps every recipient and no physical line passes 998 bytes (`TestSendFoldsLongHiddenBccWithoutDroppingRecipients`). The Graph route is unchanged apart from the folded Bcc (Microsoft work stays deferred). Live behavior is unrun.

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

<a id="cd2"></a>

### CD2 — Autosave encryption failure policy

- **Owner / milestone:** [SEND](PLAN.md#send) / [SEND-1](PLAN.md#send-1).
- **Severity / proposed priority / status:** medium / P1 / resolved.
- **Resolution / evidence:** SEND-1 verified 2026-10-14. Ordinary autosave rejects requested S/MIME/PGP encryption failures before persistence or new sync; bodies and attachments never fall back to plaintext. Missing/unusable-key fixtures cover both composers and failed create/update, with prior rows unchanged. Plaintext and successful encrypted round trips and recovery regressions pass; independent acceptance passed. [Validation and limits](docs/validation/send-1.md). No real drafts or live providers were touched.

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

<a id="ma7"></a>

### MA7 — Interrupted activation leaves the route active

- **Owner / milestone:** [API](PLAN.md#api) / [API-7](PLAN.md#api-7); found during [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution:** fixed in [API-7](PLAN.md#api-7) on 2026-10-15: startup returns an interrupted activation to IMAP (`activating` mark, migration 65, `recoverInterruptedAPIActivations`); [MAIL_APIS](docs/MAIL_APIS.md) documents it. Pinned by `TestRecoverInterruptedAPIActivationReturnsToIMAP` and `TestAPIActivationOutcomeClearsMark`; live quit-during-activation check unrun. [Evidence](docs/validation/api-7.md).

<a id="ma8"></a>

### MA8 — Account settings cannot be saved on an API route

- **Owner / milestone:** [API](PLAN.md#api) / [API-7](PLAN.md#api-7); found during [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution:** fixed in [API-7](PLAN.md#api-7) on 2026-10-15: mappings are checked against the hidden IMAP rows (`folder.Store.ListHidden`, `App.mappingFolders`). Pinned by `TestUpdateAccountOnActiveAPIRouteKeepsIMAPMappings`, which fails without the fix; live Edit Account check unrun. [Evidence](docs/validation/api-7.md).

<a id="f5b-1"></a>

### F5b-1 — Full migration snapshot restoration

- **Owner / milestone:** [API](PLAN.md#api) / [API-2](PLAN.md#api-2) (design); [API-3](PLAN.md#api-3) (implementation).
- **Severity / proposed priority / status:** low / P2 / resolved.
- **Resolution / evidence:** API-3 verified 2026-10-14. An explicit, acknowledged whole-database restore from the pre-migration snapshot, applied offline at next start with a never-overwritten pre-restore backup and undo. Preflight proves hash, integrity, forward migration and credential key on a copy. Crash fixtures at every phase boundary keep the live database whole and resume. Post-restore rules hold API actions as `unknown` (never replayed), deactivate the route, clear search and report sign-in and orphaned-credential follow-ups. The consent UI states that provider-side changes are not undone. Go fixtures, full Go suite and full UI suite (Accounts expanded and collapsed) pass. [Evidence and limits](docs/validation/api-3.md).
- **Preserved limits:** No native-window or real-account restore was run; Windows replace semantics and Flatpak paths are unverified. Live restore stays separately gated.

<a id="f5b-3"></a>

### F5b-3 — Rollback sync progress and scheduler coverage

- **Owner / milestone:** [API](PLAN.md#api) / [API-5](PLAN.md#api-5).
- **Severity / proposed priority / status:** low / P2 / resolved.
- **Resolution / evidence:** API-5 verified 2026-10-14. A narrow scheduler seam proves one request after restoring the IMAP route/rows, return before reconciliation completes, and no new request on failed/absent-scheduler/already-inactive paths. The report's `syncRequested` flag and UI describe invocation only, not start/completion/success; false directs users to manual Sync. Focused Go checks and full UI suite pass, including Accounts expanded/collapsed. [Evidence and limits](docs/validation/api-5.md).
- **Preserved limits:** Async sync can fail or be skipped by the scheduler; rollback does not restore a snapshot or replay provider actions. No live provider/migration check was performed.

<a id="sync"></a>

## SYNC — Mail synchronization and action reliability

Project: [SYNC](PLAN.md#sync).

<a id="r2"></a>

### R2 — Sent-copy reconciliation cost

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-4](PLAN.md#sync-4).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** SYNC-4 verified 2026-10-14. `saveSentCopies` calls `Store.ReconcileAttempt`, which scopes the observation UPDATE and the copy query to the new attempt; `ReconcileCopies` keeps the whole-account view. Scoped fixture passes. [Validation and limits](docs/validation/sync-4.md).

<a id="sy2"></a>

### SY2 — Oversized Graph message blocks cursor

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-3](PLAN.md#sync-3).
- **Severity / proposed priority / status:** low / P2 / resolved.
- **Resolution / evidence:** SYNC-3 verified 2026-10-14. A Graph message over the download cap is kept as a header-only row, logged and counted in `GraphResult.Oversize`; the folder cursor advances. Fixture passes. [Validation and limits](docs/validation/sync-3.md).

<a id="sy3"></a>

### SY3 — Graph delta reconciliation cost

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-4](PLAN.md#sync-4).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** SYNC-4 verified 2026-10-14. `deltaRun` collects listed IDs only for a reconcile and diffs them with the sorted-slice `localOnly` instead of a map; the per-ID verification GETs stay, since they protect moved messages, and are bounded by the missed IDs. [Validation and limits](docs/validation/sync-4.md).

<a id="sy4"></a>

### SY4 — Gmail reconciliation memory

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-4](PLAN.md#sync-4).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** SYNC-4 verified 2026-10-14. The duplicate ID map is replaced by `localOnly` (sort and binary search). Synthetic 1M-ID benchmark: 56.6 MB/op to about 0.7 MB/op extra, 162 ms to 75 ms. The enumerated ID slice remains, because nothing commits before enumeration completes. [Validation and limits](docs/validation/sync-4.md).

<a id="sy5"></a>

### SY5 — Gmail reset requests and 5xx classification

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-4](PLAN.md#sync-4).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** SYNC-4 verified 2026-10-14. Recorded as policy and pinned by tests: a reset costs one `minimal` GET per known message and no raw GET for unchanged ones; a 5xx shares the throttle path with at most `apiRetryLimit` retries and raises no authorization failure. [Validation and limits](docs/validation/sync-4.md).

<a id="sy6"></a>

### SY6 — Missing Date uses ingest time

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-3](PLAN.md#sync-3).
- **Severity / proposed priority / status:** low / P2 / resolved.
- **Resolution / evidence:** SYNC-3 verified 2026-10-14. `parseAPIRaw` uses the provider receive time (Gmail `internalDate`, Graph `receivedDateTime`) for `Date` and `ReceivedAt` when the header is missing. Fixtures pass. [Validation and limits](docs/validation/sync-3.md).

<a id="sy7"></a>

### SY7 — Gmail activation exceeds the quota and ignores the sync period

- **Owner / milestone:** [SYNC](PLAN.md#sync) / found during [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P1 / resolved.
- **Resolution:** verified live 2026-10-15: with a 30-day period the same account's reconcile completed (1,649 messages, none older than 31 days) with no quota failure. It finished in the resumed background sync rather than one activation call (see [MA7](#ma7)). [Evidence](docs/validation/send-2.md).

<a id="sy8"></a>

### SY8 — Oversized Gmail message blocks reconcile

- **Owner / milestone:** [SYNC](PLAN.md#sync) / found during [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P1 / resolved.
- **Resolution:** verified live 2026-10-15: the reconcile completed with the large message stored as one header-only row. [Evidence](docs/validation/send-2.md).

<a id="sy9"></a>

### SY9 — Removing an account hangs on a busy IMAP connection

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [API-7](PLAN.md#api-7) (API project); found during [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution:** fixed in [API-7](PLAN.md#api-7) on 2026-10-15: `ForceClose` gives LOGOUT at most 500 ms, then closes the socket, which fails the stuck command. Pinned by `TestForceCloseDoesNotWaitForStuckCommand`, which hangs without the fix; live removal during a sync unrun. [Evidence](docs/validation/api-7.md).

<a id="sy10"></a>

### SY10 — Older Graph mail is not reachable beyond the sync window

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-6](PLAN.md#sync-6); found while assessing partial sync (2026-10-15). Gmail API accounts were covered by [SYNC-5](PLAN.md#sync-5) and IMAP by [SYNC-7](PLAN.md#sync-7).
- **Severity / proposed priority / status:** low / P3 / deferred (the remaining Graph work is deferred with the Microsoft work under [SYNC-6](PLAN.md#sync-6)).
- **Evidence:** the chat search reads only the local store, which holds the sync window. Accounts on the Gmail API route ([SYNC-5](PLAN.md#sync-5)) and IMAP accounts ([SYNC-7](PLAN.md#sync-7)) have "Search the whole mailbox" and "Load older mail", which store and pin older mail ([MAIL_APIS](docs/MAIL_APIS.md)). Graph has no server search and its sync deletes what falls outside the window, so Graph accounts have nothing to offer yet (deferred with the Microsoft work).
- **Resolution criteria:** Graph accounts offer the same search and Load older beyond the window.

<a id="r3"></a>

### R3 — API move re-key failure

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-1](PLAN.md#sync-1).
- **Severity / proposed priority / status:** medium / P1 / resolved.
- **Resolution / evidence:** SYNC-1 verified 2026-10-14. A failed local re-key after a provider move keeps the action open and retries only the re-key; queued actions stay behind it and cannot use the stale ID. Fault-injection test passes. [Validation and limits](docs/validation/sync-1.md).

<a id="r4"></a>

### R4 — Partial batch move UI refresh

- **Owner / milestone:** [SYNC](PLAN.md#sync) / [SYNC-2](PLAN.md#sync-2).
- **Severity / proposed priority / status:** low / P2 / resolved.
- **Resolution / evidence:** SYNC-2 verified 2026-10-14. `apiMoveLocal` emits `messages:moved` and refreshes counts for rows moved before the failure, then returns the error. Fixture passes. [Validation and limits](docs/validation/sync-2.md).

<a id="goauth"></a>

## GOAUTH — Google OAuth client setup

Project: [GOAUTH](PLAN.md#goauth).

<a id="go4"></a>

### GO4 — Add Account does not show which Google client signs in

- **Owner / milestone:** [GOAUTH](PLAN.md#goauth) / independent fix (2026-10-18); found in the 2026-10-16 Gmail setup walkthrough.
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** below **Sign in with Google**, `GoogleClientNote` reads `GetOAuthCredsChoices('google-mail', '')` and says "Signs in with Mailven’s Google client." or "Signs in with your imported Google client (ID ending …abcd).", reloading after an inline import. Checklist ticks live in `GoogleSetupGuide`'s module state, so they survive closing the dialog for the app session (not a restart). The Username field was not unused: IMAP/SMTP XOAUTH2 authenticates as the account username, so a stray value could break sign-in. A new account on built-in OAuth now hides the field and saves the email as the username; password, custom OAuth and edit forms keep it. Regression tests: the GO4 case in `tests/ui/google-add-account.test.cjs` (fails without the fix) and the username case in `tests/ui/logic.test.cjs`; full `make test-ui` 144 passed; the brand check allows the two `aerion-shipped` uses. Native window and a real Google sign-in are unrun.

<a id="go3"></a>

### GO3 — Setup checklist buttons submit the Add Account form

- **Owner / milestone:** [GOAUTH](PLAN.md#goauth) / independent fix; found in the 2026-10-16 Gmail setup walkthrough.
- **Severity / proposed priority / status:** medium / P1 / resolved.
- **Resolution / evidence:** the shared `Button` has no default `type`, so inside the Add Account `<form>` the checklist's buttons were submit buttons: **Setup checklist** showed "Display name is required", and once the form was valid any checklist button could add the account. The guide and **Import JSON…** buttons are now `type="button"`; the checklist also offers **Import JSON…** inline on the sign-in form and names the Test users and **Manually add scopes** steps. Release builds bundle no Google client, so the Gmail form used to show only App Password with no route to the checklist; it now shows the checklist there and offers **Sign in with Google** once a client is imported. With no accounts, the chat list says so and offers **Add Account** instead of "Inbox zero". Regression test: `tests/ui/google-add-account.test.cjs`, which fails without the fix.

<a id="go1"></a>

### GO1 — A disabled Google API is reported as an authorization problem

- **Owner / milestone:** [GOAUTH](PLAN.md#goauth) / [GOAUTH-1](PLAN.md#goauth-1), [GOAUTH-2](PLAN.md#goauth-2); found during [SEND-2](PLAN.md#send-2).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution / evidence:** [GOAUTH-1 evidence](docs/validation/goauth-1.md): a 403 `SERVICE_DISABLED` is parsed into a typed error for the Gmail, People and Calendar clients, naming the API and project with an Enable URL that Mailven builds itself; other 403s keep their handling. Local fixtures only; GOAUTH-2 added the per-API health check and an Enable API button ([evidence](docs/validation/goauth-2.md)).

<a id="go2"></a>

### GO2 — Docs say the Gmail API is needed only for the API route

- **Owner / milestone:** [GOAUTH](PLAN.md#goauth) / [GOAUTH-1](PLAN.md#goauth-1).
- **Severity / proposed priority / status:** low / P2 / resolved.
- **Resolution / evidence:** [GOAUTH-1 evidence](docs/validation/goauth-1.md): PROVIDERS.md, gmail.md and the custom-credentials guide state that every Google OAuth account needs the Gmail API enabled, because sender review reads the send-as list.

<a id="chat"></a>

## CHAT — Chat composer sender review

Project: [CHAT](PLAN.md#chat).

<a id="ch1"></a>

### CH1 — Pending bubble reads "Sending…" during chat sender review

- **Owner / milestone:** [CHAT](PLAN.md#chat) / found during [CHAT-1](PLAN.md#chat-1); fixed as an independent fix, no milestone.
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** fixed 2026-10-16. A pending reply starts as `reviewing` ("Checking sender...") and becomes `queued` only once `QueueChatReply` returns; a reviewing reply shows no undo countdown and no chat-row sending glyph. The `chat-compose` sender-review confirm test asserts the bubble reads "Checking sender..." and no "Sending" while the dialog is open (fails without the fix); `make test-ui` 108 pass. Native WebKitGTK unrun.

<a id="r1"></a>

### R1 — Chat sender review

- **Owner / milestone:** [CHAT](PLAN.md#chat) / [CHAT-1](PLAN.md#chat-1).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution / evidence:** CHAT-1 verified 2026-10-14. Chat calls `GetChatSenderEvidence`, shows the review dialog and sends `senderReviewToken`; `QueueChatReply` and the send path still reject missing/stale tokens and blocked evidence. `tests/ui/chat-compose.test.cjs` covers confirm (Accounts expanded and collapsed), cancel, stale token and block. Live provider review was not exercised.

<a id="maint"></a>

## MAINT — Maintenance and documentation

Project: [MAINT](PLAN.md#maint).

<a id="ma2"></a>

### MA2 — Go formatting follow-up

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-2](PLAN.md#maint-2).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** MAINT-2 verified 2026-10-14. `gofmt -w internal/extensions/store.go`; `gofmt -l internal app extensions` is clean. See [evidence](docs/validation/maint-2.md).

<a id="ma6"></a>

### MA6 — Landing evidence branch coverage

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-5](PLAN.md#maint-5) review follow-up; user authorized both fixes on 2026-10-14.
- **Severity / proposed priority / status:** P2 (both review findings) / P2 / resolved.
- **Resolution / evidence:** Check baselines normalize to a common ancestor; landing requires an ancestor of the landing merge base and complete feature-path coverage. Rebase still reruns checks. Both reproductions, restored-file coverage, older valid evidence and custom landing targets are covered by disposable fixtures; 35 helper tests and independent acceptance passed. See [validation](docs/validation/maint-5.md#review-follow-up-ma6).

<a id="doc6"></a>

### DOC6 — Provider and settings guides still deny snapshot restoration

- **Owner / milestone:** [MAINT](PLAN.md#maint); found during [SEND-2](PLAN.md#send-2), documentation fix not selected.
- **Severity / proposed priority / status:** unspecified / P3 / resolved (2026-10-16, [MAINT-11](PLAN.md#maint-11)).
- **Resolution:** both guides now describe the offline whole-database restore (consent, backup, undo) and link `docs/MAIL_APIS.md#snapshot-restoration`; they state route rollback does not restore the snapshot or undo provider changes.

<a id="ui11"></a>

### UI11 — Settings readability and clarity review

- **Owner / milestone:** [MAINT](PLAN.md#maint) / independent fix (2026-10-18, branch `ui-review-mail-settings`); found in a visual review of Mail and every Settings and Edit Account tab (dark and light, Accounts column expanded and collapsed, 1400 and 900 px; the Mail view had no findings).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** tabs form a 4×2 grid and the content height follows the window (`clamp(14rem, 100vh − 22rem, 40rem)`). The delay is a named select: Never (only when I mark it myself), Immediately, or After 0.5–5 seconds. `Switch` takes no state fallback name, and every unlabeled switch passes `ariaLabel`. The Sent copy and account check copy is plain language, with icon headings, and prose uses `wrap-anywhere`. `docs/SENDING.md`, the settings guide and the `tools/*-check.cjs` scripts use the new strings. Regression tests: `tests/ui/settings-layout.test.cjs` (tab layout, height, delay choices, switch names with no `no-name` audit finding, no word splitting). The layout, switch and wrapping tests fail without their fixes. The native window was not checked.

<a id="ui12"></a>

### UI12 — Remaining Settings readability follow-ups

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-20](PLAN.md#maint-20) (done 2026-10-18); found in the [UI11](#ui11) review, not fixed there.
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** all five items fixed; regression tests in `tests/ui/settings-readability.test.cjs` fail without the fixes ([evidence](docs/validation/maint-20.md)). Native window and the guarded `tools/*-check.cjs` scripts unrun.

<a id="ui13"></a>

### UI13 — Input placeholders read almost like entered values

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-23](PLAN.md#maint-23); found in the [UI11](#ui11) review. On 2026-10-19 the owner approved a placeholder token, not dismissal.
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-19).
- **Resolution:** a `--fg-placeholder` token in both built-in themes (Dark `219 12% 64%`, Light `220 9% 44%`) replaces the old placeholder colours in `Input`, `SelectTrigger`, the folder picker search, kit `RichTextEditor` and `SignatureEditor`; `tools/contrast-check.mjs` requires 4.5:1 on the field and content surfaces; a UI regression compares placeholder and entered colours in both themes ([validation](docs/validation/maint-23.md)).
- **Original details:** `Input` styles placeholders with `text-muted-foreground`, the same token as secondary text. In dark themes an empty field's example value looks close to a filled one. Dimming placeholders means a separate token in every theme, and `tools/contrast-check.mjs` requires text tiers of at least 4.5:1, so the change is a design decision rather than a local fix.

<a id="ma9"></a>

### MA9 — `make generate` writes the Wails runtime files as 0755

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-19](PLAN.md#maint-19); found during [UIX-8](PLAN.md#uix-8).
- **Severity / proposed priority / status:** low / P3 / resolved 2026-10-16.
- **Resolution:** [MAINT-19](PLAN.md#maint-19): the `generate` target runs `chmod 644 frontend/wailsjs/runtime/*` after `wails generate module`, and the CONTRIBUTING note describes all three generator paths. Evidence: [validation](docs/validation/maint-19.md).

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

<a id="tf3"></a>

### TF3 — Go tests leave credentials in the developer's OS keyring

- **Owner / milestone:** [MAINT](PLAN.md#maint) / independent fix; found while resetting a live install on 2026-10-16.
- **Severity / proposed priority / status:** medium / P2 / resolved (2026-10-16).
- **Resolution:** `internal/credentials/testmode.go` calls `gokeyring.MockInit()` from `init` when `testing.Testing()` is true, so every test binary that links the credential store uses go-keyring's in-memory mock (`internal/credentials` is the only production importer of go-keyring). Removing the keyring's D-Bus latency exposed two races, fixed in the same change: `apimigrate.Store.Correlate` now runs in a `BEGIN IMMEDIATE` transaction on a dedicated connection (a deferred transaction failed at once with `SQLITE_BUSY`/`SQLITE_BUSY_SNAPSHOT` when the API action drain committed first, failing the migration back to IMAP; 5 of 40 runs of `TestMigrationRollbackRestoresIMAPAndReportsQueuedActions`), and the `queueAPIFlagAction` test helper waits for a running drain to finish so the drain cannot claim the queued action before the test inspects it. Evidence: the full `go test ./... -count=1` passes twice and leaves the `mailven` keyring service at 0 entries; `go test ./app -run '^TestMigration|^TestMailAPIRoute|^TestRecover' -count=40` passes; `-race` on `internal/credentials`, `internal/apimigrate` and 21 runs of the `app` migration and route tests pass. One earlier `-race` run failed `TestMailAPIRouteActivationPreconditions` once without a captured message; it did not reproduce.

<a id="sy1"></a>

### SY1 — Duplicated API reader logic

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-2](PLAN.md#maint-2).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** MAINT-2 verified 2026-10-14. Read-client transport (401-once refresh, size cap, classification, `Retry-After`) now lives in `internal/apiread`; `gmailapi.ReadError` and `graphapi.ReadError` are aliases of `apiread.Error`. Existing provider tests pass unchanged. See [evidence](docs/validation/maint-2.md).

<a id="doc4"></a>

### DOC4 — All Inboxes shortcut guidance

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-1](PLAN.md#maint-1).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** MAINT-1 verified 2026-10-14. The user guide now describes `Alt+G` as jumping to the top of the sidebar, All Inboxes when present, matching `docs/KEYBOARD_SHORTCUTS.md` and `Sidebar.svelte` `selectFirstFolder`. Docs-only; checked by source comparison and anchor/link grep.

<a id="doc5"></a>

### DOC5 — Broken FAQ and log links

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-1](PLAN.md#maint-1).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** MAINT-1 verified 2026-10-14. `faq.md` Svelte URL is `https://svelte.dev`; the `troubleshooting.md` log link points to the existing "Produce debug logs" section. Docs-only; checked by source comparison and anchor/link grep.

<a id="l2"></a>

### L2 — Legal review flag

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-3](PLAN.md#maint-3).
- **Severity / proposed priority / status:** unspecified (legal review flag, not a legal conclusion) / P2 / resolved.
- **Resolution / evidence:** Owner approved the proposed revisions on 2026-10-14 and requested explicit owner liability protection. Terms preserve Apache rights, narrow indemnification to violations, and expressly protect owners and maintainers, with a mandatory-law exception. No absolute immunity or external legal sign-off is claimed; no governing-law clause was selected. See [owner disposition, retained concerns and limits](docs/validation/maint-3.md).

<a id="l3"></a>

### L3 — Legal review flag

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-3](PLAN.md#maint-3).
- **Severity / proposed priority / status:** unspecified (legal review flag, not a legal conclusion) / P2 / resolved.
- **Resolution / evidence:** Owner approved factual privacy corrections on 2026-10-14: provider/recipient communication, plaintext configuration, encrypted database fallback, contact photos, calendar features and optional external requests are disclosed. Both review markers removed under owner disposition. Historical dictionary concerns and Google-policy verification limits are retained in [evidence](docs/validation/maint-3.md); no external legal review or compliance certification is claimed.

<a id="ui1"></a>

### UI1 — Light-theme primary text contrast

- **Owner / milestone:** [MAINT](PLAN.md#maint) / found by [MAINT-4](PLAN.md#maint-4); fixed by [UIX-1](PLAN.md#uix-1).
- **Severity / proposed priority / status:** low / P3 / resolved.
- **Resolution / evidence:** [UIX-1 evidence](docs/validation/uix-1.md): light `--primary` darkened to 213 40% 40%, allowlist entry removed, full audit and contrast check pass. Chromium only; WebKitGTK unchecked.

<a id="ui2"></a>

### UI2 — Closed narrow sidebar stays in the Tab order

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-6](PLAN.md#maint-6); found by [MAINT-4](PLAN.md#maint-4).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution / evidence:** [MAINT-6 evidence](docs/validation/maint-6.md): Mail and kit sidebar containers are inert only while closed in narrow mode. Regression tests cover closed/open/closed/resize for Mail and Contacts. The UI2 allowlist entry is removed; the full UI suite passes 58/58. Native WebKitGTK verification remains unrun.

<a id="ui3"></a>

### UI3 — Chat row menu lists Archive twice

- **Owner / milestone:** [MAINT](PLAN.md#maint) / found by [MAINT-4](PLAN.md#maint-4); fixed by [MAINT-10](PLAN.md#maint-10).
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-16).
- **Resolution:** `MessageContextMenu` takes a `hideArchive` prop, and `ChatRow` sets it, so a chat row menu shows only the chat's own Archive ("Conversation archived" toast, list follow-up). The open chat's header menu and message menus keep the built-in Archive. `inbox-triage.test.cjs` `menu()` no longer uses `.first()`, so a second Archive item would make the click ambiguous and fail.

<a id="ui4"></a>

### UI4 — Closed responsive viewer retains focusable controls

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-8](PLAN.md#maint-8); found during [MAINT-6](PLAN.md#maint-6).
- **Severity / proposed priority / status:** medium / P2 / resolved.
- **Resolution / evidence:** [MAINT-8 evidence](docs/validation/maint-8.md): Mail's viewer and kit `DetailPane` are inert only while a closed responsive overlay, and closing hands the focused pane and focus to the list. `viewer-focus.test.cjs` covers Mail and Contacts at 700 and 900 px; the full UI suite passes 99/99. Native WebKitGTK verification remains unrun.

<a id="ui5"></a>

### UI5 — App.svelte exceeds the component size limit

- **Owner / milestone:** [MAINT](PLAN.md#maint) / found by the 2026-10-15 review of the UIX commit; fixed by [MAINT-12](PLAN.md#maint-12).
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-16).
- **Resolution:** `App.svelte` is 361 lines. Folder and conversation selection plus focus mode live in `lib/stores/mailSelection.svelte.ts`, composer state and openers in `lib/stores/appComposer.svelte.ts`, the window key handlers in `lib/keyboard/globalShortcuts.ts` and `mailKeys.ts`, bulk message actions in `lib/keyboard/bulkActions.ts`, startup and backend events in `lib/appStartup.ts`, and the shutdown cover and certificate and Flatpak dialogs in `AppOverlays.svelte`. No behavior change; the UI tests are unchanged and pass.

<a id="ui6"></a>

### UI6 — Other components exceed the component size limit

- **Owner / milestone:** [MAINT](PLAN.md#maint) / found 2026-10-15 while checking Claude Code context guidance; fixed by [MAINT-13](PLAN.md#maint-13).
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-16).
- **Resolution:** every tracked component is under 500 lines (largest 493); `git ls-files '*.svelte' | grep -v '^archive/' | xargs wc -l | sort -n | awk '$1>500'` prints only the total. The 15 components were split into state classes, logic modules and child components without behavior change ([checkpoint](docs/plans/maint-13.md)). Lint, check, build and the full UI suite pass. The suite does not open the account settings, signature editor, email body or calendar components, so those splits are verified by type checks and review only.

<a id="ui14"></a>

### UI14 — Account check summary says sign-in passed when it was skipped

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-21](PLAN.md#maint-21).
- **Severity / proposed priority / status:** medium (misleading diagnostic) / P2 / resolved (2026-10-19).
- **Resolution:** `outcomeOf` treats skipped checks as not checked before considering passed checks; failed and unknown retain precedence. The frontend regression combines passed transport with skipped authentication and rejects the successful sign-in summary. Existing failed and successful cases pass. Name-based area classification remains unchanged because no check names or bindings changed. [Verification](docs/validation/maint-21.md).

<a id="ui15"></a>

### UI15 — Account settings apply stale async responses

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-22](PLAN.md#maint-22).
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-19).
- **Resolution:** `SentPolicySection` `loadFolders` and `GoogleClientNote` ignore replies from superseded requests (request counters); the note's error path clears the fingerprint too. Related cleanups: `refresh()` uses `Promise.all`, and the General-tab `on…Change` callbacks are gone, leaving `bind:` as the only write path. Out-of-order UI regressions fail without the fix ([validation](docs/validation/maint-22.md)).

<a id="ui16"></a>

### UI16 — Composer placeholder is below 4.5:1 on white

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-24](PLAN.md#maint-24); found in the [MAINT-23](PLAN.md#maint-23) review.
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-19).
- **Resolution:** a composer-scoped `--composer-placeholder` in `app.css` (Light and forced-light `220 9% 44%`, Dark `219 12% 64%`) colours the editor and forced-light textarea placeholders at 4.5:1 or more on each body surface; `tests/ui/composer-placeholder.test.cjs` checks it.
- **Original details:** the empty ProseMirror placeholder was `#adb5bd` (about 2.1:1 on white) on a body that is `bg-white` / `dark:bg-zinc-900` or the forced-light palette, not a theme surface.

<a id="ma11"></a>

### MA11 — Store row loops do not check `rows.Err()`

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-21](PLAN.md#maint-21); also affects [API](PLAN.md#api) migration.
- **Severity / proposed priority / status:** medium (silent partial results) / P2 / resolved (2026-10-19).
- **Resolution:** all 72 row loops in the twelve scoped store/correlation files check iteration errors (43 corrected sites). Simple lists follow existing direct-error-return conventions; read-before-write paths stop before subsequent writes; certificate trust fails closed and diagnostic-only inbox logging records its error. Tests inject failures before/after the first contact metadata row and after the first row in each correlation read, proving error propagation, transaction rollback, preserved metadata/message state and no partial-success correlation result. [Verification and scope](docs/validation/maint-21.md).

<a id="ma10"></a>

### MA10 — Chat code review cleanups

- **Owner / milestone:** [MAINT](PLAN.md#maint) / [MAINT-14](PLAN.md#maint-14) (shared helpers, done: `formatAddress` and `copyText`) and [MAINT-18](PLAN.md#maint-18); found 2026-10-16 by code reviews of 80107a7 and [UIX-8](PLAN.md#uix-8), verified by reading the code.
- **Severity / proposed priority / status:** low / P3 / resolved 2026-10-16.
- **Resolution:** [MAINT-14](PLAN.md#maint-14) added the shared `copyText` and `formatAddress`; [MAINT-18](PLAN.md#maint-18) made `chatThread.svelte.ts` use the generated `app.SMIMEViewResult`/`app.PGPViewResult` (and dropped its hand-copied `DecryptedAttachment`) and removed the duplicate `entry.kind` test in `subjectSections`. Evidence: [validation](docs/validation/maint-18.md).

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

<a id="tf1"></a>

### TF1 — TestSyncerSubscriptionsPerInstance flakes on TempDir cleanup

- **Owner / milestone:** [MAINT](PLAN.md#maint) / found during GOAUTH landing checks; fixed by [MAINT-9](PLAN.md#maint-9).
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-16).
- **Resolution:** `Syncer.Start` launched an untracked initial-sync goroutine that could still query the store while `t.TempDir` cleanup ran. The Syncer now tracks its background goroutines (`bg` WaitGroup, `wait()`), and the test waits after stopping. `go test ./extensions/calendar/backend -count=100` passes; assertions unchanged.

<a id="tf2"></a>

### TF2 — Activation-failure tests wait out the real API backoff

- **Owner / milestone:** [MAINT](PLAN.md#maint) / found during [API-7](PLAN.md#api-7); fixed 2026-10-16 as an independent fix.
- **Severity / proposed priority / status:** low / P3 / resolved (2026-10-16).
- **Resolution:** the route state has a `sleep` test seam (`apiRoutes.sleep`) passed to the Gmail and Graph drivers; the route test fixture sets it to a no-op. The two tests plus the rest of `TestMailAPIRoute*` now run in about 11 s with the same assertions.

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

<a id="ds"></a>

## DS — Reading-first redesign

Project: [DS](PLAN.md#ds).

<a id="ui17"></a>

### UI17 — Chat row quick actions are nested inside the option

- **Status:** resolved 2026-10-21 (branch `fix/ui-followups`). `ChatRow.svelte` wraps each row in a `role="none"` `[data-chat-item]` that holds the hover group; the opt-in quick-action group and the snooze anchor sit beside the `role="option"` instead of inside it, and the group names its row with `aria-controls`. `chat-row.test.cjs` asserts that no chat option contains a focusable control, and the hover, focus, Tab-order and masking checks still pass. No screen reader or axe run (axe is not installed).

<a id="ui18"></a>

### UI18 — Signatures share the quoted-text fold

- **Status:** resolved 2026-10-21 (branch `fix/ui-followups`), reversing the 2026-10-20 one-fold decision at the owner's request to fix the remaining UI issues. `internal/message/chattext.go` returns the stripped `-- ` signature (with any mobile footer under it) in a new `ChatText.Signature` field instead of `Quoted`, and `ChatBubble.svelte` folds it behind its own "Show signature" toggle ahead of "Show quoted text". `chattext_test.go` covers the split; `chat-folds.test.cjs` asserts each fold opens without the other.

<a id="ui19"></a>

### UI19 — Source sidebar options have no listbox owner

- **Status:** resolved 2026-10-21 (branch `fix/ui-followups`). `kit/SourceSidebar.svelte` now holds its items in a focusable `role="listbox"` (sections as labelled `role="group"`) whose `aria-activedescendant` names the selected `SourceItem`; the `<aside>` stays the navigation landmark and keeps the keys. `sidebar-states` asserts the ownership and that `aria-activedescendant` follows the keys; `sidebar-focus` passes. No screen reader or axe run (axe is not installed).

<a id="ui20"></a>

### UI20 — Fixtures and tests depend on the wall clock

- **Status:** resolved 2026-10-21 (branch `fix/ui-followups`). `tests/ui/harness.cjs` installs Playwright's clock at a fixed mid-afternoon UTC start, so relative fixture dates never cross midnight; time still flows. The fonts test opts out (`clock: false`) because the fake clock empties resource timing. Full `make test-ui` passes.

<a id="cf"></a>

## CF — Chat-first revision

Project: [CF](PLAN.md#cf).

<a id="ui21"></a>

### UI21 — Inbox rows rarely show the "You:" prefix

- **Status:** resolved 2026-10-22 (branch `fix/cf-followups`). `ListChats` runs a third pass, `applyLatestSent` in `internal/message/chat_store.go`: for the page's thread chats it reads the threads' Sent messages by thread key and, when one is newer than the chat's messages in scope, takes its snippet and sender, so the frontend's "You:" prefix shows in Inbox after I reply. The row keeps its scope date, so order and paging are unchanged; sender chats are unchanged. `TestListChatsLatestSentReply` covers it (fails without the pass). `BenchmarkChatQueries` now seeds Sent replies: at 50k messages ListChats takes about 156 ms combined (unchanged) and 95 ms split (88 ms before).

<a id="ui22"></a>

### UI22 — No search within an open conversation

- **Status:** resolved 2026-10-22 (branch `fix/cf-followups`). The header has a **Search in conversation** button (also `Ctrl+Shift+F`) that opens `ChatFindBar.svelte` under it; `chatFind.svelte.ts` searches the shown message text (bubbles, reader blocks, open quotes and signatures) case-insensitively, marks matches with the CSS Custom Highlight API (the current one also underlined), steps with Enter/Shift+Enter or the arrows with wrap-around, opens a folded long message holding the current match, re-runs as the stream changes, and closes on Escape (focus back on the button) or on opening another chat. Collapsed earlier messages, closed folds and original-layout (iframe) bodies are not searched. `chat-find.test.cjs` (7 tests) and the updated `chat-header` suite pass; visual check in both themes at 1400 and 700 px with Accounts expanded and collapsed. Native WebKitGTK (the Highlight API needs WebKitGTK 2.42 or later) was not run.

<a id="ui23"></a>

### UI23 — The quick reply cannot change the topic or add Cc/Bcc

- **Status:** resolved 2026-10-22 (branch `fix/cf-followups`). `ChatReply` and `ChatDraft` carry `subject`, `cc` and `bcc`; `buildChatReplyLink` in `app/chat_reply.go` sets a changed subject (whitespace collapsed; the default "Re: …" is not a change) and adds Cc/Bcc addresses not already on the reply. Migration 66 adds `subject_set`, `cc_extra` and `bcc_extra` to `chat_drafts` so `GetChatDraft` returns only what the reply box added. The reply box's ⋯ has Change topic, Add Cc and Add Bcc; `ChatComposerExtras.svelte` shows their editors and the accent-soft chips (text edits, ✕ undoes) next to the reply-target chip. `TestChatReplyTopicAndCopies`, the updated chat-link and migration rewind tests, and `chat-compose-extras.test.cjs` (6 tests) pass; visual check in both themes at 1400 and 700 px with Accounts expanded and collapsed.

<a id="ux"></a>

## UX — Plain-language settings and messages

Project: [UX](PLAN.md#ux).

<a id="ux1"></a>

### UX1 — Settings controls don't show when changes apply

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-0](PLAN.md#ux-0) recommends the fix; [UX-1](PLAN.md#ux-1) and [UX-2](PLAN.md#ux-2) apply it to Settings, [UX-4](PLAN.md#ux-4) to the account dialog. Found 2026-11-08 while planning UX; widened 2026-11-09 by the [UX-0 control audit](docs/plans/ux-0.md#control-audit).
- **Severity / proposed priority / status:** unspecified / P3 / resolved 2026-11-18 by UX-4. **Update 2026-11-18:** all four Settings tabs now apply at once and show only Close (General in UX-1, Composer, Chat and Images in UX-2); UX-4 gave the account dialog's General and Server tabs checkboxes, and folder subscriptions now wait for Save. **Decision (owner, 2026-11-09):** instant apply for the Settings tabs; the account dialog keeps Save with checkboxes ([rationale](docs/plans/ux-0.md#save-model)).
- **Resolution criteria:** on the General, Composer, Chat and Images tabs and the account dialog's General and Server tabs, every control's type matches when its change applies ([UX-CTRL-1](docs/UX_GUIDELINES.md#ux-ctrl)): switches apply at once, controls inside a Save/Cancel form are checkboxes, radios or selects, and nothing inside such a form applies before Save unless it says so.
- **Evidence / impact / reproduction:** `SettingsDialog.svelte` shows Save/Cancel on the `general`, `composer`, `chat` and `images` tabs (around line 483) and writes their values in `handleSave` (line 218); Cancel discards them and reverts the theme preview (`revertLivePreview` and `handleCancel`, lines 327–337). Those tabs hold 20 fixed `<Switch>` controls plus one per spellcheck dictionary: General 11 (8 in `GeneralTab.svelte` and 3 in `GeneralBackgroundSections.svelte`: run in background, start hidden, start at login), Chat 7, Composer 1 plus one per dictionary (the loop in `ComposerTab.svelte`), and Images 1. The dictionary switches pick several items from a list, so they should be checkboxes whichever Save model is chosen (UX-CTRL-1). A switch suggests the change is already applied, so closing the dialog without Save silently loses it. The reverse also happens inside the same form: the Composer tab's default To/Cc/Bcc switches, removing a custom dictionary word and removing an image-allowlist entry apply at once, so Cancel does not undo them. The account dialog's Server tab is another Save/Cancel form with 3 switches (no outgoing server, outgoing uses the incoming sign-in, choose which folders sync); there, *Sync all folders* (`SubscribeAllFolders`) and the per-folder checkboxes subscribe on the server at once, and Cancel does not undo them. The add-account form has 2 more switches. Full table: [UX-0 control audit](docs/plans/ux-0.md#control-audit).

<a id="ux2"></a>

### UX2 — Six General settings change nothing

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-1](PLAN.md#ux-1). Found 2026-11-09 by the UX-0 annotation pass; verified by searching every reader of each store getter.
- **Severity / proposed priority / status:** unspecified / P3 / resolved 2026-11-15 by UX-1 (controls, strings and store entries removed; stored values stay in the backend).
- **Resolution criteria:** each control on the General tab changes something the user can see, or is removed together with its strings (stored values may stay).
- **Evidence / impact / reproduction:** Settings → General shows *Colored circles in message list*, *Colored circles in viewer*, *Profile pictures*, *Always show message checkbox*, *Accent unread* (switches) and *Accent style* (select). They are saved (`internal/settings/store.go:37`–`39` and neighbours), but `getShowMessageListCircles`, `getShowViewerCircles`, `getShowMessageListProfilePics`, `getAlwaysShowMessageCheckbox`, `getAccentBarUnread` and `getAccentUnreadStyle` (`frontend/src/lib/stores/settings.svelte.ts:191`–`231`) have no caller outside Settings since the chat-first redesign replaced the message list. Users change them and nothing happens. `hideMessagePreview` still works (`ChatRow.svelte:94`), but its help text names the "message list".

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

<a id="ux7"></a>

### UX7 — Language picker offers one choice

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-1](PLAN.md#ux-1). Found 2026-11-09 by the UX-0 control audit.
- **Severity / proposed priority / status:** unspecified / P3 / resolved 2026-11-18 by UX-4 (the diagnostic shows the one route as text). **Update 2026-11-15:** UX-1 hides the General Language select while one language ships; only the setup diagnostic's disabled *Server settings* select remains, for [UX-4](PLAN.md#ux-4).
- **Resolution criteria:** Settings → General shows no control that has only one possible value, or explains why it is there.
- **Evidence / impact / reproduction:** `supportedLocales` holds only English (`frontend/src/lib/i18n/index.ts:19`), so the Language select (`GeneralTab.svelte:180`) has one option. The same pattern appears in the setup diagnostic's disabled *Server settings* select (`SetupDiagnosticSection.svelte:52`).

<a id="ux8"></a>

### UX8 — Title bar restart prompt can ask for a restart that isn't needed

- **Owner / milestone:** [UX](PLAN.md#ux) / [UX-2](PLAN.md#ux-2), which also changes `SettingsDialog.svelte`. Found 2026-11-15 in the UX-1 review; the behaviour predates UX-1.
- **Severity / proposed priority / status:** low / P3 / resolved 2026-11-18 by UX-2 (the startup title bar is recorded once per app run in the settings store; Settings offers a restart only when the choice differs from it).
- **Resolution criteria:** Settings offers a restart only when the chosen title bar differs from the one the running window started with.
- **Evidence / impact / reproduction:** `SettingsDialog.svelte` sets `originalNativeTitleBar` in `loadSettings`, which runs every time the dialog opens. Choose **System title bar**, pick **Not now**, close and reopen Settings, then choose **Mailven title bar** again. Mailven asks to quit even though the window already has that title bar. Fix: record the startup value once per app run, for example in the settings store.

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

## Recurring problems

Track environment/tooling symptoms, workaround and count here; on a second occurrence or a costly first occurrence, promote the solution into applicable guidance and remove the tally.

- **`chat-anchor` day-label flake** (count 1, 2026-11-18): a full UI run failed "the day label clears the sticky heading after the jump (Accounts collapsed)" with `Cannot read properties of null (reading 'previousElementSibling')`; the file passed alone. Workaround: rerun the file; if it recurs, wait for the day label before reading its sibling.
