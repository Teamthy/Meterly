# Master prompt: building to Requirements v0.1, in batches (R1 → R7)

> **SUPERSEDED** by `docs/prompts/MASTER_PROMPT_V1_COMPLETE.md` (2 Dec 2026), which is the complete, self-contained version. Kept for history.

> **Who this is for:** an engineer (human or AI agent) continuing Meterly. Read `CLAUDE.md`, `docs/HANDOFF.md` (Invariants), then `docs/REQUIREMENTS_V0_1_GAP.md`. The gap analysis says which of the 74 requirements are built, partly built, need a change, or are new. **This prompt builds only the C (change) and N (new) ones**, plus verification of the rest.
>
> The source document is "Meterly V1 Requirements v0.1" (2 Dec 2026). Where it conflicts with an invariant or with the open questions below, **stop and ask**; do not guess.

## Rules for every batch (unchanged from earlier prompts)

- One batch = one PR. New migrations only (next number after the highest in `migrations/`). Never edit an applied one. No force-push; merge `origin/main` instead of rebasing.
- Tests: `go test -race ./...` with `DATABASE_URL` set (memory **and** PostgreSQL; a memory pass does not prove a foreign key holds). New `pgtest` packages need `TestMain` with `pgtest.DropTemplate()`. gofmt and vet clean. Show that each regression test fails without the fix.
- Keep all 12 invariants (`docs/HANDOFF.md` §4). No tokens, meter numbers, phone numbers or emails in logs, URLs or audit metadata.
- New customer-facing capability: `FEATURE_<NAME>`, default off outside `MODE=dev`.
- Don't invent partner APIs. Don't touch hosted Supabase or Render from a dev session.
- Each batch's acceptance criteria are the requirement's own text; write one test per criterion and name the test after the REQ ID.
- End: update `docs/HANDOFF.md` (state, gotchas, session-log entry) and `docs/DECISIONS.md`; commit; push.

## Open questions to resolve before the batch that needs them

| Q | Question | Needed by |
|---|---|---|
| Q1 | Registered company name and registration number | R4 (REQ-001) |
| Q2 | How do the first 20 purchases happen while sign-up is closed (invite list)? One definition of "zero differences" | R4 (REQ-007) |
| Q3 | Ledger retention: 6 years (document) or 7 (built default)? Closed-account contacts: 24 months | R5 |
| Q4 | Counsel: promotion legality and FCCPC registration | R6 |
| Q5 | Is the identity provider's subject independent of email and phone? Stele ID in or out? | R3 (REQ-022) |
| Q6 | Is REQ-039 changed to balanced assignment? | R6 |
| Q7 | Hosting plan (paid backups, always-on API) fits the budget? | R7 |

---

## R1: Gateway contract v1.1 (REQ-058 to 067)

**Goal:** harden the remote-credit contract. Long-lead item because partners build against it.

- **Signing (058):** HMAC-SHA256 over method, path, query string, timestamp and body, both directions, **including the status GET**. Define the exact canonical string in the spec. Changing any one part must fail verification.
- **Timestamp and replay (059):** timestamp header; reject older than 300 seconds; reject a signature already seen inside the window (store seen signatures for 300 seconds). HTTP 401.
- **Secrets (060):** at least 32 random bytes; separate secrets per direction and per environment; configuration with 31 bytes fails to start; an inbound secret must not verify an outbound request.
- **Error handling (061, 062):** only HTTP 400 and 422 are definite rejections. Every other non-success (including 401, 403, 404, 408, 429, 5xx) sets delivery to UNKNOWN and triggers a status query. Add a maximum attempt count and an Operator alert so a partner misconfiguration does not loop. 409 triggers a status query for that key and sends nothing new.
- **Webhook (063, 064, 067):** keep "prompt only, outcome from the status query" and "delivered only on CONFIRMED". Serve at `/v1/webhooks/remote-credit`; the old `/v1/webhooks/remote-credit/{provider}` returns 404.
- **Fallback (065, 066):** after an Operator check records partner status FAILED or NOT_FOUND, the Buyer sees the **same** single-use STS token, with no second vend. Align with the existing `FallbackToToken`. Document the single-use rule and the `TOKEN_USED` code.
- Rewrite `docs/partner-pack/03_INTEGRATION_SPEC.md` as **v1.1** (the pack's open items are now decided); update `api/openapi.yaml` and the heshttp fake (`internal/providers/heshttp/hestest`) to enforce every rule above.

**Tests:** one per acceptance criterion; replay inside and outside 300 seconds; 400, 422, 408, 429, 500, 503 and 409 matrix; no second vend on fallback; secret mix-up test.

## R2: Partner kit and pilot controls (REQ-068 to 074)

**Needs R1.**
- **Simulator (068):** a partner runs the Meterly side with one documented command (Docker); it sends a signed eligibility request to a configured gateway URL.
- **Conformance script (069):** runs eligible, ineligible, credit success, lost response, duplicate, offline meter, status polling, signature failure, replayed request, and webhook delivery against a partner gateway; prints pass or fail for each.
- **Sandbox (070):** a Meterly sandbox that calls a partner gateway and logs the partner's signed webhook.
- **Pilot (071, 072):** keep the allow-list. Add per-purchase cap ₦20,000 and per-meter-per-day cap ₦50,000 (today only per-user daily and global daily caps exist).
- **Report (073, 074):** weekly pilot report (remote delivery success rate, median minutes from payment to CONFIRMED, purchases credited twice, payments unresolved after 24 hours, percentage of UNKNOWN outcomes resolved within 1 hour). Show "Not enough purchases yet (N of 200)" below 200 eligible purchases.

## R3: Identity and sessions (REQ-020 to 028)

- **020:** step-up window 5 minutes (configurable); add a step-up action for saving a meter; apply to add card, add meter, view past token, change contact.
- **021:** bind a session to a key held on the device (for example a WebAuthn-bound or per-session public key signed on each request). A copied session is rejected with 401; switching Wi-Fi to mobile data must still work (so this replaces, not adds to, the network binding; resolve with the security owner first).
- **022:** confirm identity is independent of email and phone (Q5).
- **023:** recovery code shown once at registration plus a one-time code to a stored contact; either alone is refused; a used recovery issues a new code and invalidates the old.
- **024:** one-time prompt to add a second passkey after the first completed purchase.
- **028:** automated WCAG 2.1 AA audit in CI for sign-in, recovery and purchase screens (zero failures).

## R4: Go-live small items (REQ-001, 006, 007, 029, 031, 034, 035, 036, 054, 055)

- **001** company name and number on the footer and every receipt (Q1).
- **006** foreign cards: confirm the quote shows the naira total with fee separate; note Paystack international payments must be enabled.
- **007** sign-up gate: HTTP 403 until 20 qualifying purchases with a zero-difference reconciliation, then 200. Provide an invite or allow-list path for the first 20 (Q2).
- **029, 031, 036** confirm limit, consent and exact strings.
- **034** Diaspora flag from the first card's issuer country.
- **035** and a new requirement: **all** excluded features (Pay-for-Me, pots, AutoPower, Power Desk, USSD/WhatsApp, partner API) are off in production, with a config test.
- **054** emergency pause as a runtime switch effective within 1 minute (in-flight purchases complete). **055** alert for UNKNOWN > 1 hour.

## R5: Data protection alignment (REQ-052 and retention)

Resolve Q3, then: delete contact details 24 months after account closure in the nightly retention job; align the ledger retention to the decision; update `docs/PRIVACY_ENGINEERING.md`.

## R6: First-purchase discount test (REQ-038 to 047)

**Blocked on Q4 and Q6. Behind `FEATURE_FIRST_PURCHASE_OFFER`, default off.**
- Write the ledger postings table in `docs/DECISIONS.md` first: a `PROMOTIONAL_EXPENSE` posting equal to the discount; VTpass is paid the full vend amount; trial balance stays 0.
- Cohort: first 500 accounts after the gate opens; **balanced** assignment to 20% or 40% (not plain random); assignment immutable (attempts rejected and logged).
- Rules: first purchase only, minimum ₦5,000, cap ₦1,000 (20%) or ₦2,000 (40%); once per meter (keyed hash) and once per card (card signature); expires 30 days after account creation; per-group wording only; Operator off switch effective within 1 minute.
- Report at day 30 and day 60 per group, split by Diaspora and local: second full-price purchase rate, average purchase size, purchases for other people's meters, support requests per account.

## R7: Live verification and go-live (human-gated)

Not for a dev session. Prepare checklists; the founder runs them: hosting (Q7), apply migrations, sandbox keys, `go run ./cmd/certify` (REQ-002, 003), live token purchases (the first 20), restore drill on staging (REQ-057), non-functional checks (latency, availability, backup and restore targets), then the discount test and the pilot.

## Order and dependencies

R1 → R2 (partner long-lead; can start now). R3 and R4 in parallel with them. R5 after Q3. R6 last, after 20 live purchases. R7 as hosting and keys arrive.
