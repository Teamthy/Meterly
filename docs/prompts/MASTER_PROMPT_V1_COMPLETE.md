# Meterly master prompt: complete everything left for V1 (Requirements v0.1)

> **Who you are:** the engineer (human or AI coding agent) who will finish the Meterly backend and web app to the **V1 requirements**. You will work alone, in batches, and then hand the result back for an independent review. Read this whole file before writing any code.
>
> **Source of truth for what to build:** `docs/requirements/REQUIREMENTS_V0_1.md` (74 requirements, REQ-001 to REQ-074, written by the reviewer Marvin Percival, DUNIN7). **Source of truth for the current state:** the code, then `docs/HANDOFF.md`, then `docs/REQUIREMENTS_V0_1_GAP.md` (a first-pass comparison; it can be wrong, so verify it).
>
> **Baseline:** `main` at `85338b2` (PR #34 merged, 2 Dec 2026), plus the docs commit that added this file. If `main` has moved, read `git log` first.
>
> **Superseded:** `docs/prompts/MASTER_PROMPT_REQ_V0_1.md` (R1–R7 outline) is replaced by this file. `docs/prompts/MASTER_PROMPT_BATCHES.md` (B0–B10) is mostly done: B1–B6 are merged; B7 (developer portal) is **out of V1 scope**, do not build it.

---

## Part 1: The product in one minute

Meterly lets people in Nigeria buy prepaid electricity for any meter, from anywhere. Payment goes through Paystack, an STS token is vended through VTpass, and the credit is delivered either as a **token** the buyer keypads in, or **remotely** to a partner's connected meter (through a gateway contract Meterly defines). Payment, vending and delivery are tracked as three separate statuses. Honesty is the product: nothing is called delivered unless the meter confirms.

V1 = live card and bank payments (including foreign cards), live token vending, purchase integrity, passkey sign-in with step-up, buy-for-others, a controlled first-purchase discount test (500 users), daily reconciliation, NDPA data tooling, the remote-credit gateway contract **v1.1**, and a partner simulator, conformance script and pilot controls for a 60-day pilot on 5 to 50 meters.

---

## Part 2: Rules you must not break

### 2.1 Session protocol (from `CLAUDE.md`, mandatory)

1. **Start:** read `docs/HANDOFF.md` (state, Invariants, gotchas), then check it against `git log` and open PRs. It can be stale.
2. **End of every batch and before your final report:** update `docs/HANDOFF.md` in place (state, next steps, gotchas) and add **one** session-log entry at the top (what was done, how it was verified, what is unverified, what is blocked). Record design decisions in `docs/DECISIONS.md`. Commit and push.
3. Never put secrets, real tokens or real meter numbers in the repo, tests or logs.
4. Don't invent partner APIs (vending, AMI/HES). Without documentation, write an interface plus a TODO and ask.
5. No model identifiers in commits, PRs or code. Commit trailer: `Co-Authored-By: Claude <noreply@anthropic.com>`.

### 2.2 The twelve invariants (every change keeps them; tests prove it)

1. Vend only after server-side verified payment with the exact amount.
2. A timeout or ambiguous reply is UNKNOWN, never FAILED. Resolve by status query; re-send only if the provider confirms it has no record.
3. Remote ACCEPTED is not delivered. Only the meter's CONFIRMED completes a remote delivery.
4. Refund only after a definitive vend failure (or an operator refund where nothing was or may have been vended).
5. Every money movement is a balanced, idempotent ledger posting (database triggers enforce balance and append-only).
6. No tokens, meter numbers, phone numbers or emails in logs, URLs, analytics, outbox payloads, audit metadata or plaintext columns.
7. No double charge, vend, credit, refund or send.
8. The VTpass `request_id` is stored when the vend is claimed and reused.
9. Household roles never mint `meters.MANAGE`.
10. Self-registration grants at most `PURCHASE`.
11. A prepaid vend is never confirmed without an STS token.
12. Saved cards belong only to the person who paid with them.

### 2.3 Patterns to reuse

- **`orchestrator.mutate`:** lock the row, apply a guarded change, then save state, history, ledger, outbox and audit in **one DB transaction**. Guards return `errSkip`.
- **Claim before an external call:** an explicit `claimed` flag set inside the mutate function. Provider calls **never** run inside a DB transaction.
- **Operator actions** take a reason and write an audit row in the same transaction.
- **New money flow:** write the ledger postings table in `docs/DECISIONS.md` first; test that the trial balance is 0.
- **New provider rule:** make the fake enforce the real rule (a recent bug was hidden by a fake that was too lenient).
- **Feature flags:** every new customer-facing capability gets `FEATURE_<NAME>`, default **off** outside `MODE=dev`, validated in `internal/platform/config/config.go`.

### 2.4 Testing (non-negotiable)

- Run `go test -race ./...` with `DATABASE_URL` set, against **both** the in-memory and PostgreSQL stores. **A memory pass does not prove a foreign key or trigger holds**: PR #32 failed CI exactly this way. PostgreSQL tests skip silently without `DATABASE_URL`; CI fails if they skip.
- Local PostgreSQL 16 setup:
  ```bash
  pg_ctlcluster 16 main start
  su postgres -c "psql -c \"create role meterly superuser login password 'meterly'\""
  su postgres -c "createdb -O meterly meterly"
  export DATABASE_URL='postgres://meterly:meterly@localhost:5432/meterly?sslmode=disable'
  ```
- New `pgtest` packages need a `TestMain` calling `pgtest.DropTemplate()`. Confirm no leftover `meterly_*` databases (`select count(*) from pg_database where datname like 'meterly_%'`).
- `gofmt -l .` empty; `go vet ./...` clean.
- Repeat concurrency-heavy suites you touch at least twice.
- **One test per acceptance criterion, named after the requirement** (for example `TestREQ020_StepUpWindowFiveMinutes`). Every bug fix gets a regression test; **show that it fails without the fix**.
- Never skip, disable or quarantine a test to get green.
- Operators in tests must be real user UUIDs (PostgreSQL rejects non-UUID actor IDs).

### 2.5 Git and PRs

- Work on the branch you are given. **One batch = one PR.** Never mix batches.
- New migrations only: the next number after the highest in `migrations/` (currently `0030`, so start at `0031`). Never edit an applied migration.
- Never force-push. If a push is rejected, `git fetch origin <branch> && git merge --no-edit FETCH_HEAD`. Merge `origin/main` into your branch instead of rebasing.
- Use the repository's PR template headings if one exists. Wait for CI (`test` and `containers`) to be green before asking for merge. Fix root causes.
- **Never touch the hosted Supabase database or the Render service.** Do not apply hosted migrations.

---

## Part 3: Current state (verify, don't trust)

### 3.1 What exists on `main`

- **Core engine:** purchase flow, `Resume` crash recovery, double-entry ledger, outbox, idempotency (`internal/orchestrator`, `internal/store`, `internal/ledger`, `internal/outbox`, `internal/idempotency`).
- **Providers (simulated only, never run live):** Paystack, VTpass, heshttp remote credit, Africa's Talking, Resend, WhatsApp; fakes enforce real rules; `internal/certify` + `cmd/certify` run against sandboxes when keys exist.
- **Identity and security:** OIDC, WebAuthn passkeys (user verification required), step-up (`internal/security`, default window 15 minutes), session bound to the network (IP HMAC).
- **Operations:** reconciliation (`internal/reconcile`), two-person adjustments, risk engine, disputes, pilot allow-list and daily caps (`internal/pilot`), `SERVICE_PAUSED` and runtime pause (`orchestrator/pilot.go`), alerts, runbooks, `scripts/restore-drill.sh`, `cmd/integrity`, `cmd/rekey`.
- **Data protection (NDPA):** data map and retention registry (`internal/privacy`), consent, data export (`internal/dataexport`), account erasure with 7-day cooling-off (`internal/erasure`).
- **Partner API (B4–B6, flag `FEATURE_PARTNER_API`, off outside dev):** partners, hashed API keys with scopes, prefunded float, purchase API, outbound signed webhooks with SSRF protection, sandbox, `scripts/partner-demo`. **This is not required by V1; keep it off in production.**
- **Other features behind flags (off in production):** Pay-for-Me, Split the Meter pots, AutoPower, Landlord Power Desk, USSD, WhatsApp, gift SMS, support chat, households.
- **Web:** Next.js 15 in `web/` (pages: `admin`, `autopower`, `households`, `legal`, `offline`, `onboarding`, `p`, `pay-for-me`, `pots`, `power-desk`, `profile`, `security`, `settings`, `signin`, `support`, home).
- **Tests:** about 376 test functions in `internal/` (many run on both stores). Migrations `0001`–`0030`.

### 3.2 What is not live

Hosted API (Render) and database (Supabase) are not live; hosted migrations `0018`–`0030` are unapplied. No provider has run against a live sandbox. No partner has signed. No users, no revenue.

### 3.3 Findings from the repo check (2 Dec 2026)

- **None of the exact on-screen strings in the requirements exist in the code or web app.** Search found zero matches for: "We could not find this meter", "This quote has expired", "your units are waiting", "Purchases are paused", "You can save up to", "Add a second device", "Held for review". The behaviour may exist; the wording does not. Every string in the requirements is an acceptance criterion.
- **Step-up:** `ActionTokenRead`, `ActionChangeContact`, `ActionSaveCard` exist as actions, but step-up is enforced on the HTTP routes only for token read, data export, account deletion, partner admin and revoke-others. **Saving a meter (`POST /v1/meters`) has no step-up.** Verify where card saving and contact change are enforced.
- **Sign-up** is implicit: `identity.Engine` calls `EnsureByExternalID` at first login. There is no sign-up route, so the REQ-007 gate must hook there.
- **Paystack adapter** has no card-issuer-country handling (REQ-034).
- **Pause:** a runtime toggle exists (`SetServicePaused`) but it is an in-process flag; check multi-replica behaviour and the exact message.
- **No UNKNOWN-over-1-hour alert** found in `internal/opsalerts`; **no VTpass float floor config** found in `config.go` (the P4 float pause exists; locate its thresholds).

---

## Part 4: Open questions and the defaults you must use

Do **not** stop for these. Use the default, make it configurable, record it in `docs/DECISIONS.md`, and list it in your final report as "needs the founder's decision".

| Q | Question | Default you implement |
|---|---|---|
| Q1 | Registered company name and registration number (REQ-001) | Read from `COMPANY_LEGAL_NAME` and `COMPANY_REG_NUMBER`; production **refuses to start** if either is unset; dev uses obvious placeholders. Never hard-code. |
| Q2 | How do the first 20 purchases happen while sign-up is closed? | An **invite list**: Operator-created invitation codes (hashed at rest, single use, audited) that bypass the gate. One definition of "zero differences": zero **unexplained** reconciliation differences (an operator-resolved difference is explained). |
| Q3 | Ledger retention (6 years in the requirements; 7 in code) | Keep the configurable financial retention at **7 years** (this satisfies "retained for 6 years"). Add the 24-month closed-account contact deletion. |
| Q4 | Counsel on the company-funded promotion and FCCPC registration | Build behind `FEATURE_FIRST_PURCHASE_OFFER`, default **off** in production. Do not enable. |
| Q5 | Is identity independent of email and phone? Stele ID? | Account ID is an internal random UUID; the OIDC subject is an opaque mapping. Verify no code uses email or phone as an identifier. Stele ID and FORAY are **out of V1**. |
| Q6 | Fix REQ-039's flaky acceptance range | Implement **balanced (permuted-block) assignment**, which meets 225–275 deterministically. Note the change in `docs/DECISIONS.md`. |
| Q7 | Hosting plan fits the budget? | Not a code task. List the needed paid backup and always-on API settings in `docs/DEPLOY.md` as a checklist. |

---

## Part 5: The work, in batches

Order: **V0 → R1 → R2 → (R3 ∥ R4) → R5 → R6 → R7 prep.** R3 and R4 may run in parallel branches. Every batch ends with the end-of-batch checklist in Part 6.

### V0: Verify and trace (do first; small PR)

Goal: find out which "built" requirements really meet their acceptance criteria.

1. Create `docs/REQUIREMENTS_TRACE.md`: one row per REQ-001 to REQ-074 with: status (Verified / Fixed in batch X / Blocked), the **test name** that proves each acceptance criterion, and the file(s) implementing it.
2. For every requirement the gap analysis marks **B** (REQ-002 to 005, 008 to 019, 022, 025 to 027, 030, 032, 033, 035, 037, 048 to 051, 053, 056, 057, 062 to 064, 071), write or find a test that asserts the requirement's **exact** acceptance criterion, including the **exact strings** (Part 3.3). Where the code differs, fix it in V0 (strings, thresholds, status codes) or schedule it into the right batch and mark the trace row "Fixed in R<n>".
3. Specifically confirm and fix if needed: quote expires 10 minutes after display (009, `QuoteTTL`); refund started within 15 minutes of a recorded definite failure (013); forged client-side success yields zero vend requests (010); amount mismatch lands in "Held for review" with zero vends (014); three separate status labels on the purchase screen (016); empty-token vend leaves the purchase UNKNOWN and raises an Operator alert (018); Pay-for-Me routes return HTTP 404 when off (035).
4. VTpass wallet alert (005): alert reaches the Operator within 5 minutes when the balance is below ₦500,000 (make the threshold configurable, default 50,000,000 kobo).
5. Add a **production flags test**: with `MODE=production` defaults, every excluded feature is off (Pay-for-Me, pots, AutoPower, Power Desk, USSD, WhatsApp, gift SMS, partner API, partner float, first-purchase offer). Config refuses to enable any of them unless explicitly set. This closes the "built but excluded" gap.

**Done when:** the trace file is complete and every B row has a passing named test.

### R1: Gateway contract v1.1 (REQ-058 to 067)

Why first: partners build against it. Touch `internal/providers/heshttp`, its fake `heshttp/hestest`, the inbound webhook handler in `internal/httpapi`, `api/openapi.yaml`, and `docs/partner-pack/03_INTEGRATION_SPEC.md`.

- **REQ-058 signing.** HMAC-SHA256 over a canonical string of **method, path, query string, timestamp and body**, in **both** directions, **including the status GET** (which today is unsigned). Define the exact canonical form in the spec, for example `method\npath\nquery\ntimestamp\nsha256hex(body)`. Headers: `X-Meterly-Timestamp`, `X-Meterly-Signature`. Unsigned status query: HTTP 401. Changing any one of the five parts fails verification (one test per part).
- **REQ-059 replay.** Reject requests older than **300 seconds** (HTTP 401), and reject a signature already seen inside that window (HTTP 401). Keep seen signatures for 300 seconds (in memory plus Redis when `REDIS_URL` is set; document the single-replica limit if not).
- **REQ-060 secrets.** At least **32 random bytes**; separate secrets per direction (Meterly→partner, partner→Meterly) and per environment. Config with a 31-byte secret **fails to start**. Using the inbound secret to sign an outbound request fails verification.
- **REQ-061 / 062 reply handling.** Only HTTP **400 and 422** replies to a credit request are a definite rejection. **Every other** non-success reply (401, 403, 404, 408, 429, 5xx, empty or unreadable body, network error) sets delivery to **UNKNOWN** and triggers a status query. **HTTP 409** triggers one status query for that idempotency key and **no** new credit request. Add a **maximum attempt count** and an **Operator alert** so a partner misconfiguration cannot loop forever. Test matrix: 400, 422 → rejection; 408, 429, 500, 503 → UNKNOWN + status query; 409 → one status query, zero new credits.
- **REQ-063 / 064.** Keep: the webhook is a **prompt only**; the outcome always comes from the status query. A webhook claiming CONFIRMED while the status query returns ACCEPTED leaves delivery waiting. Delivered **only** when the status query returns CONFIRMED.
- **REQ-065 fallback.** When an Operator check records that the partner status is FAILED or NOT_FOUND, the Buyer is shown the **same** single-use STS token issued for that purchase, and **no second vend** is requested. Reuse and tighten `FallbackToToken` (audited, reason required). A token already applied by the meter cannot be applied twice.
- **REQ-066.** Contract v1.1 (`03_INTEGRATION_SPEC.md`) gains a fallback section naming the single-use token rule and the `TOKEN_USED` failure code. Rewrite the whole spec as **v1.1**: canonical signing string, timestamp window, 32-byte per-direction secrets, error table, 409 behaviour, new webhook path.
- **REQ-067.** Serve the webhook at `/v1/webhooks/remote-credit`; the old `/v1/webhooks/remote-credit/{provider}` path returns **HTTP 404**. Update `api/openapi.yaml` (a parity test fails if routes and spec drift).
- Update the fake so it **enforces every rule above**, and add fault injection for lost responses and replays.
- Update the partner pack documents (`docs/partner-pack/`) so no document still says v1.0.

**Done when:** each REQ has a named test; the old path is 404; the spec says v1.1 everywhere.

### R2: Partner kit and pilot controls (REQ-068 to 074)

Needs R1.

- **REQ-068 simulator.** A partner runs a local simulator of the Meterly side with **one documented command** on a clean machine with Docker (for example `docker compose run simulator --gateway https://…`). It sends a signed eligibility request to the configured gateway URL. Add `deployments/partner-kit/` with a README.
- **REQ-069 conformance script.** `cmd/conformance` (or similar) runs these against a partner gateway and prints pass or fail for each: **eligible meter, ineligible meter, credit success, lost response, duplicate request, offline meter, status polling, signature failure, replayed request, webhook delivery**. Exit code non-zero on any fail. Test it against the in-repo fake gateway (all pass) and against a deliberately broken fake (specific failures).
- **REQ-070 sandbox.** A Meterly sandbox environment can call a partner test gateway and receive and log the partner's signed webhook.
- **REQ-071** keep the pilot allow-list (users, meters, DisCos).
- **REQ-072 caps.** Add **₦20,000 per purchase** (a ₦20,001 pilot purchase is refused) and **₦50,000 per meter per day** (a third ₦20,000 purchase for one meter in one day is refused). Make both configurable. Keep the existing per-user and global daily caps. Day boundary: `Africa/Lagos`.
- **REQ-073 weekly pilot report.** Remote delivery success rate; median minutes from payment to CONFIRMED; purchases credited twice; payments unresolved after 24 hours; percentage of UNKNOWN outcomes resolved within 1 hour. Provide an Operator endpoint and a CLI.
- **REQ-074.** The success rate is computed only after at least **200** eligible pilot purchases; below that show exactly `Not enough purchases yet (199 of 200)`.

### R3: Identity and sessions (REQ-019 to 028)

- **REQ-020 step-up.** Window **5 minutes** (configurable, default 5; today 15). Enforce step-up on **all four actions**: add a card, add a saved meter (`POST /v1/meters`, currently unprotected), view a past token, change contact details. Each is refused when the last verification is 5 minutes and 1 second old and allowed after a fresh one. Add `ActionAddMeter`.
- **REQ-021 device-bound sessions.** A session is bound to a key held on the device that started it and is **rejected without that key** (HTTP 401). A copied session in a second browser is rejected; the original device continues after switching between Wi-Fi and mobile data (so the binding must not depend on the IP address). Suggested design: at login the browser creates a non-extractable WebCrypto key pair; the server stores its public key against the session; sensitive requests carry a signature over a server nonce or request hash. Write the design in `docs/DECISIONS.md` **before** coding, and keep the existing session security events. This **replaces** the network binding, so update the P0 tests that asserted it.
- **REQ-022.** Confirm (and test) that changing email and phone leaves the account identifier, purchase history and saved meters unchanged; that no code treats email or phone as an identifier.
- **REQ-023 recovery.** A recovery code is shown **once** at registration (store only a hash). A Buyer with no passkeys recovers with the recovery code **plus** a one-time code sent to a stored contact channel. Either alone is refused; recovery registers a new passkey, issues a **new** recovery code, and the old code no longer works. Rate-limit, audit, and never log codes. Add the web flow.
- **REQ-024.** After the first completed purchase, show once: `Add a second device so you can still sign in if you lose this one`.
- **REQ-025 / 026 / 027** verify and test: self-registration gets HTTP 403 on every Operator and meter-management endpoint; a Household Member gets 403 adding, removing or renaming a household meter; a Household Member cannot pay with the Buyer's saved card (403).
- **REQ-028 accessibility.** Add an automated WCAG 2.1 AA audit (for example axe with Playwright, against `web/`) for the **sign-in, recovery and purchase** screens; zero failures; run it in CI.

### R4: Go-live items (REQ-001, 006, 007, 029, 031, 034, 035, 036, 054, 055 plus wording)

- **REQ-001.** Footer and every receipt show the registered company name and registration number from `COMPANY_LEGAL_NAME` / `COMPANY_REG_NUMBER` exactly as configured.
- **REQ-006 foreign cards.** The quote shows the **naira total and the fee as separate lines**. A non-Nigerian test card completes a purchase in Paystack test mode. Extend the Paystack fake with a foreign-card case. (Enabling international payments on the Paystack account is a founder action.)
- **REQ-007 sign-up gate.** New-user creation (the first-login path in `identity.Engine`) returns **HTTP 403** until **20** qualifying purchases (a token shown) exist **and** the latest daily reconciliation has zero **unexplained** differences; then HTTP 200. With 19 qualifying purchases it stays 403. Invite codes (Q2) bypass the gate for the first 20. A `GET` status endpoint reports gate state for the sign-up page. Config: `SIGNUP_GATE_PURCHASES=20`.
- **REQ-029.** Saved-meter limit, configurable, set to **3** for the test. The fourth is refused with `You can save up to 3 meters during this test.`
- **REQ-031.** When the Buyer records a Recipient phone number **with consent**, the token is also sent to the Recipient by SMS (one SMS); with no consent, **zero** SMS. Today this sits behind `FEATURE_GIFT_SMS`: decide with the flag, record it in `docs/DECISIONS.md`, and keep it consistent with REQ-037.
- **REQ-034 Diaspora flag.** Record whether the Buyer's **first** payment card was issued outside Nigeria (from the Paystack authorization's card country; add the field to the adapter and fake); set the flag true or false accordingly. Store the minimum needed; add the column to the privacy data map.
- **REQ-035** and the production flags test from V0.
- **REQ-036.** When payment is verified and delivery is pending, show exactly: `Your payment is confirmed and your units are waiting.`
- **REQ-054 emergency pause.** An Operator can pause new purchases through an audited endpoint, effective **within 1 minute across every API process and the worker**; in-flight purchases continue to completion; a new attempt shows `Purchases are paused. Please try again later.` Today's flag is per process: persist the pause state (database or Redis) and have every process read it with a bounded delay.
- **REQ-055.** A purchase in UNKNOWN for more than **1 hour** raises exactly one Operator alert (61-minute test).
- **Wording pass:** exact strings from REQ-008 (`We could not find this meter. Check the number and try again.`), REQ-009 (`This quote has expired. Please get a new quote.`), REQ-014 (`Held for review` on the Operator screen). Put all user-facing strings in one place (a constants file or message catalogue) so they are testable.

### R5: Data protection alignment (REQ-050 to 053, NFR)

- **REQ-052.** A nightly retention job deletes email and phone **24 months** after account closure (test: a closed-24-months-and-1-day account has none after the job). Add it to the retention registry and the data map (`docs/PRIVACY_ENGINEERING.md`).
- Ledger retention stays configurable (default 7 years, Q3).
- Verify REQ-050 (export within 1 hour, JSON with account details, contacts, saved meters, purchase history) and REQ-051 (after erasure a search for email, phone and meter numbers returns zero results; ledger balanced and referencing the pseudonymous identifier) against the **exact criteria**; fix gaps.
- REQ-053 audit log immutability (edit and delete rejected by the database); REQ-056 log-leak test fails the build if any of the four data types appears in logs from a full purchase run.

### R6: First-purchase discount test (REQ-038 to 047)

Behind `FEATURE_FIRST_PURCHASE_OFFER`, default **off** (Q4). New package `internal/offers`, migration `0031_first_purchase_offer.sql`.

1. **Write the ledger postings table in `docs/DECISIONS.md` first.** For a discounted ₦5,000 purchase: vend cost ₦5,000 paid to the vending provider in full; Buyer payment recorded; a **`PROMOTIONAL_EXPENSE`** posting equal to the discount; all postings balance and the trial balance is 0 (REQ-045). Add the new ledger account in a migration.
2. **REQ-038.** The offer is available to the **first 500 accounts created after the 20-purchase gate opens** (account 500 gets an offer; 501 does not). Enforce the cap atomically (row lock or a counter row), so concurrent sign-ups cannot exceed 500.
3. **REQ-039.** At account creation each test-cohort account is assigned to the **20% group or the 40% group** by **balanced permuted-block assignment** (Q6; for example blocks of 10 with 5 and 5), recorded once; **an attempt to change it is rejected and logged**. Across 500 simulated sign-ups each group holds between 225 and 275 (it will hold exactly 250).
4. **REQ-040.** Applies to the **first purchase only**, requires a purchase of at least **₦5,000**, capped at **₦1,000** (20% group) and **₦2,000** (40% group). Tests: ₦5,000 in the 40% group is charged ₦3,000 plus fee; ₦20,000 in the 40% group is discounted by ₦2,000; ₦4,000 gets no discount; a second purchase gets none. Computed server-side on the quote, in kobo, with integer arithmetic.
5. **REQ-041.** A meter number can receive the discount **once**, whichever account pays (use the keyed meter hash). A second account's first purchase for an already-discounted meter is charged in full.
6. **REQ-042.** A payment card can be used for the discount **once** (use the Paystack card signature, never the card number). A second account's first purchase with a used card is charged in full.
7. **REQ-043.** Expires **30 days** after account creation (30 days and 1 minute later: full price).
8. **REQ-044.** Each Buyer sees only their own group's wording: `40% off your first top-up, up to ₦2,000` or `20% off your first top-up, up to ₦1,000`. Neither text appears for the other group (UI and API).
9. **REQ-046 cohort report** at day 30 and day 60 for each group, split by Diaspora Buyer and local Buyer: second full-price purchase rate; average purchase size; count of purchases for saved meters of other people; support requests per account.
10. **REQ-047.** The Operator can switch the offer off (audited); one minute later, a first purchase by a test-cohort account is charged in full.
11. Risk: the discount interacts with the risk engine (velocity, first-purchase cap); make sure a discounted purchase is evaluated on the **pre-discount** amount where the rules say so, and test the interaction. Worst-case promotional cost is about ₦750,000 (cap ₦800,000): add a hard stop when cumulative discounts reach the configured cap (`FIRST_PURCHASE_OFFER_BUDGET_MINOR`, default 80,000,000 kobo).

### R7: Go-live preparation (human-gated; you only prepare)

Do **not** run these; produce checklists and scripts the founder executes. Update `docs/DEPLOY.md`, `docs/LAUNCH.md`, `docs/RUNBOOK.md`.

- Hosting checklist covering Q7: paid database backups (RPO 15 minutes, daily full backups kept 30 days, restore within 4 hours), an always-on API plan, TLS 1.2 or higher, secret store for provider keys (REQ-004).
- Non-functional test scripts (do run these locally against dev): verified payment to token shown, 95th percentile within 30 seconds with 20 purchases in progress; read endpoints 95th percentile within 500 ms at 50 concurrent users; meter verification within 5 seconds at 95th percentile; 3,000 purchases per month sizing; availability and pause timings.
- Certification run instructions (`go run ./cmd/certify -o certify-report.json`) for REQ-002 and REQ-003 once sandbox keys exist.
- Restore-drill instructions (REQ-057).
- A one-page **go/no-go checklist** (20 live token purchases with zero unexplained differences → open sign-up → discount test → pilot).

---

## Part 6: End-of-batch checklist (every PR)

1. `gofmt -l .` empty; `go vet ./...` clean; web lint and type-check clean (`web/`).
2. `go test -race ./...` with `DATABASE_URL`, memory and PostgreSQL, all packages pass; concurrency suites repeated twice; no leftover `meterly_*` databases.
3. One named test per acceptance criterion; regression tests shown to fail without the fix.
4. `api/openapi.yaml` updated and parity test green; new flags documented; data map updated for any new personal data column; a test that no token, meter number, phone or email reaches logs.
5. `docs/REQUIREMENTS_TRACE.md`, `docs/HANDOFF.md` (one new session-log entry), `docs/DECISIONS.md` updated.
6. Commit, push, open the PR, wait for green CI.

## Part 7: Final report (to hand back for review)

When all batches are done, write `docs/REVIEW_REQUEST.md` and reply with:

- The PR list and merge order, with CI status for each.
- A table: REQ-001 to REQ-074 → status, test name, file, **notes on anything not fully met**.
- Every default you applied from Part 4, with where it is recorded.
- Everything **unverified** (all provider behaviour is still against fakes) and everything **blocked** (hosting, keys, counsel, partner).
- Anything in the requirements you believe is wrong, ambiguous or conflicts with an invariant. **Do not silently bend an invariant to satisfy a requirement; stop and flag it.**
- Commands to reproduce your verification.

The reviewer will check the work independently. Expect them to re-run the full suite on both stores, confirm the exact strings and thresholds, try to break the invariants, and compare the code to the requirements row by row.

## Part 8: Do not

- Do not build the partner developer portal (B7), native apps, USSD or WhatsApp purchasing, AutoPower, Pay-for-Me, pots, Landlord Power Desk, a wallet, FORAY or Stele ID, a vendor-specific meter translator, or a meter-reading endpoint. They are excluded from V1.
- Do not enable any excluded feature in production configuration.
- Do not market "no token" or "no keypad" anywhere in the UI or docs until a real meter has confirmed a remote credit and the pilot success measures are met.
- Do not run anything against hosted Supabase or Render, or apply hosted migrations.
- Do not invent any partner or vendor API.
