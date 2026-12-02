# Handoff

> Read this first (`CLAUDE.md`). Then check it against `git log` and open PRs — it can go stale.
> **Last updated:** 2026-11-23 (B6). North star locked: no-keypad + auto-recharge, **no backing out**. Operating pack: `docs/LAUNCH.md`, `RUNBOOK.md`, `LEGAL.md`, `OUTREACH.md`, `BUDGET.md`. **Merged to `main`:** M1–M11, security engine, P0–P4, B0–B5 (PR #31 @ `a370a4d`). **This PR is B6** (partner webhooks, SSRF, sandbox demo). Providers **not certified** (no sandbox keys). Remaining plan: `docs/prompts/MASTER_PROMPT_BATCHES.md` (B7→B9).

## 0. Start here

1. Read **Invariants** (§4) before touching orchestrator, store, or providers.
2. Branch: `arena/7cc28241-meterly`. **Do not switch branches.**
3. Work left is **not** “build the purchase engine”. M1–M11, web, restyle, Auto-renew coming-soon, the customer security engine, P0–P4, B0–B5 are **merged**. This PR is **B6** (partner webhooks). Next is B7 (developer portal). Do not mix B7 into this PR. Hosting, live sandboxes, real AMI/HES partner docs and legal flags remain founder-gated.
4. Product truth: credit lands **on the meter**. `ACCEPTED ≠ CONFIRMED`. Keypad meters get STS fallback. **Do not invent AMI/HES APIs.**
5. Do not commit secrets.

### Right now (priority)

| # | What | Who | Status |
|---|---|---|---|
| 1 | Land security engine | Eng | **Done** — [PR #22](https://github.com/Teamthy/Meterly/pull/22) merged |
| 2 | Render API + apply migrations `0018`–`0030` | Human | Blocked on dashboard paste (`docs/DEPLOY.md`). Hosted `0018`–`0030` **unapplied**. |
| 3 | Vercel `METERLY_API_ORIGIN` = Render URL | Human | After 2 |
| 4 | Live sandbox keys (Paystack, VTpass, …) then `go run ./cmd/certify` | Human | Harness ready; **not certified** |
| 5 | Partner HES / DisCo / MAP agreements + **their API docs** | Founder | `docs/OUTREACH.md` — IE Energy Lagos **and** Ikeja Electric |
| 6 | Legal sign-off before prod flags | Legal | `docs/LEGAL.md` — NDPA / NCC / CBN / NERC / LASERC |
| 7 | First 200 + 2am runbook | Founder | `docs/LAUNCH.md` + `docs/RUNBOOK.md`. No kill date. |
| 8 | P3 risk engine + chargebacks | Eng | **Merged** — [PR #24](https://github.com/Teamthy/Meterly/pull/24) via [PR #25](https://github.com/Teamthy/Meterly/pull/25). Migration `0023` **unapplied hosted**. |
| 9 | P4 pilot ops (allow-list, float cover, alerts, restore, rekey) | Eng | **Merged** — same PRs. Migration `0024` **unapplied hosted**. Dress rehearsal blocked on hosting. |
| 10 | B1 NDPA (data map, consent, retention) | Eng | **Merged** — [PR #27](https://github.com/Teamthy/Meterly/pull/27). `0025_privacy.sql` **unapplied hosted**. Legal sign-off on periods **pending**. |
| 11 | B2 NDPA data export | Eng | **Merged** — [PR #28](https://github.com/Teamthy/Meterly/pull/28). `0026_data_export.sql` **unapplied hosted**. |
| 12 | B3 NDPA account erasure | Eng | **Merged** — [PR #29](https://github.com/Teamthy/Meterly/pull/29). `0027_account_erasure.sql` **unapplied hosted**. |
| 13 | B4 partner identity/access | Eng | **Merged** — [PR #30](https://github.com/Teamthy/Meterly/pull/30). `0028_partners.sql` **unapplied hosted**. |
| 14 | B5 partner float + purchase API | Eng | **Merged** — [PR #31](https://github.com/Teamthy/Meterly/pull/31). `0029_partner_float.sql` **unapplied hosted**. |
| 15 | B6 partner webhooks, SSRF, sandbox demo | Eng | **This PR** — `0030_partner_webhooks.sql` **unapplied hosted**. |

---

## 1. What Meterly is

**North star (founder, 2026-11-26): OPay for electricity.** Pay → units appear **on the meter** (no keypad). Then **auto-recharge** like airtime/data: amount and/or “when units hit X kWh.” Token typing is fallback, not the product.

OPay airtime works because every phone has a **network account** the telco can credit by API. Most Nigerian prepaid meters do **not**: the balance lives on the box, and the only input is a 20-digit STS token. The electricity equivalent of “airtime API” is the **AMI/HES** that already talks to **smart** meters. Meterly does not install hardware.

- **Code today:** Paystack (money) + VTpass (licensed vend / meter verify) + remote-credit plane (`heshttp`, cohorts, confirmation). AutoPower **engine** exists; UI is **coming soon** (prefs in localStorage, `FEATURE_AUTOPOWER=false`, no live charge).
- **Blocked for the north star:** one Disco + that Disco’s MAP/AMI **API docs** + a witnessed test on a real smart meter. Until then do not market “no token.”
- Frontend: Next.js `web/` on Vercel (`https://meterly-iota.vercel.app`).
- Hosted API is **not live** until Render + Supabase keys are pasted.

---

## 2. Current state

| Piece | Status | Where |
|---|---|---|
| Purchase engine (pay → vend → deliver, three dimensions) | ✅ `main` | `internal/orchestrator` |
| Web UI + ink/paper/volt restyle | ✅ `main` (PR #21) | `web/` |
| Auto-renew | ✅ UI **coming soon** (prefs only, no live charge) | `/autopower` |
| Security engine | ✅ `main` (PR #22) | `internal/security`, `/security` |
| VTpass / Paystack adapters | ✅ code, **not certified** (no keys) | `internal/providers/*`, `internal/certify` |
| Households, token send, support E2E, Power Desk, USSD, pots | ✅ code, flags mostly off outside dev | feature flags §7 |
| P2 daily settlement recon | ✅ `main` (PR #24/#25) | `internal/reconcile`, `0022` **unapplied hosted** |
| P3 risk engine + chargebacks | ✅ `main` (PR #24/#25) | `internal/risk`, `internal/disputes`, `0023` **unapplied hosted** |
| P4 pilot ops | ✅ `main` (PR #24/#25) | `PILOT_MODE`, alerts, `cmd/integrity`, `cmd/rekey`; `0024` **unapplied hosted** |
| Hosted API (Render) + migrations `0018`–`0030` | ⏳ | `docs/DEPLOY.md` |
| B1 NDPA part 1 (data map, consent, retention) | ✅ `main` (PR #27) | `docs/PRIVACY_ENGINEERING.md`, `0025` **unapplied hosted** |
| B2 NDPA part 2 (data export) | ✅ `main` (PR #28) | `POST /v1/me/data-export`, `0026` **unapplied hosted** |
| B3 NDPA part 3 (account erasure) | ✅ `main` (PR #29) | `POST /v1/me/delete-account`, `0027` **unapplied hosted** |
| B4 partner identity/access | ✅ `main` (PR #30) | `mtr_test_`/`mtr_live_` keys, `0028` **unapplied hosted** |
| B5 partner float + purchase API | ✅ `main` (PR #31) | `0029` **unapplied hosted** |
| B6 partner webhooks / SSRF / sandbox | ⏳ this PR | `0030_partner_webhooks.sql` **unapplied hosted** |

**Git:** `origin/main` @ `a370a4d` (merge [PR #31](https://github.com/Teamthy/Meterly/pull/31) B5). P0–P4, B0–B5 are **merged**. P1 is **not live-certified**. This PR is B6. Next after merge: B7 (developer portal). Do not mix B7 into this PR. Hosted `0018`–`0030` unapplied. Do not apply hosted migrations from this sandbox.

**Live web:** `https://meterly-iota.vercel.app` (rebuilds from `main`).

---

## 3. Architecture (one minute)

```
cmd/api        HTTP API (+ in-process worker in MODE=dev)
cmd/worker     resume + outbox (refuses mock providers)
cmd/migrate    embedded SQL, checksummed, advisory-locked
cmd/certify    live sandbox certification (skips without keys)

internal/orchestrator   quote → pay → vend → deliver → refund; Resume
internal/security       passkey step-up, sessions, event log
internal/identity       WebAuthn + mls_ sessions
internal/store          InTx unit of work (memstore / pgstore)
internal/providers      payment, vending, remote-credit — kept separate
internal/httpapi        /v1 + admin + public pay/pots + /v1/security
web/                    Next.js 15 (root directory on Vercel)
migrations/             0001 … 0027_account_erasure.sql (this PR `0028_partners.sql`; B5 must not reuse 0028)
```

Purchase: quote → `CreateTransaction` (one commit) → PSP verify **server-side** → vend (`request_id` stored at **claim**) → deliver → refund only on definitive vend failure.

---

## 4. Invariants (must hold)

1. No vending until payment is verified server-side and the amount equals the quote total. Mismatch → `MANUAL_REVIEW`.
2. Timeout / ambiguous error → `UNKNOWN`, never `FAILED`. Re-send only if the provider has **no record**.
3. Remote `ACCEPTED` ≠ delivered. Only meter confirmation completes.
4. Refund only after a definitive vend failure. Never auto-refund if electricity may have vended.
5. Every money movement is a balanced, idempotent ledger posting.
6. No raw tokens or meter numbers in logs, URLs, or plaintext columns.
7. Concurrency never double-charges, double-vends, or double-credits.
8. VTpass `request_id` is stored at vend-claim (`VendIdempotencyKey`) and reused. Never regenerate.
9. Household roles never mint `meters.MANAGE`. Grants ≠ ownership.
10. Self-registration grants at most `PURCHASE`.
12. A prepaid vend is never confirmed without an STS token.
13. Saved cards belong only to the person who paid with them.

Enforced by `orchestrator.mutate` (lock → guard → state + history + ledger + outbox in one tx). Only the worker whose commit **claimed** a step may call the provider.

---

## 5. Running

```bash
MODE=dev go run ./cmd/api
docker compose up -d
export DATABASE_URL='postgres://meterly:meterly@localhost:5432/meterly?sslmode=disable'
go run ./cmd/migrate && MODE=dev go run ./cmd/api
go test -race ./...     # PG suite needs DATABASE_URL
```

Arena sandbox:

```bash
export PATH="/tmp/meterly-tools/go-extract/go/bin:$PATH"
export GOROOT="/tmp/meterly-tools/go-extract/go"
export GOPROXY=direct
go test -modfile=/tmp/meterly.mod ./internal/security/ ./internal/identity/ ./internal/httpapi/
```

---

## 6. Mocks vs real adapters

| Provider | Config | Live sandbox |
|---|---|---|
| Payments | `mock` / `paystack` | **not certified** (no keys) |
| Vending | `mock` / `vtpass` | **not certified** (no keys) |
| Remote credit | `mock` / `none` / `http` (`heshttp`) | **No partner** |
| SMS / email / WhatsApp | mock or vendor adapters | **not certified** (no keys) |
| Auth | `dev` / `oidc` | **not certified** (no IdP; in-process JWKS only) |

Run `go run ./cmd/certify -o certify-report.json` (or `make certify`) when keys are in the environment. Live tests: `go test -tags certify ./internal/certify/...` (skipped without keys; not in CI). Certify refuses `sk_live_` and non-sandbox VTpass/Africa's Talking unless `CERTIFY_ALLOW_LIVE=true`.

Outside `MODE=dev`, mocks are refused. `cmd/worker` refuses mocks.

VTpass: amount is **naira**; `000` is not success; `request_id` first 12 chars = Africa/Lagos `YYYYMMDDHHII` of pay day; documented DisCos only (no invented Benin Electric `serviceID`).

---

## 7. Feature flags

| Flag | Prod default | Notes |
|---|---|---|
| `FEATURE_GIFT_SMS` | false | NDPA; also third-party token send |
| `FEATURE_SPLIT_METER` | false | fund-holding legal |
| `FEATURE_AUTOPOWER` | false | live auto-charge off; UI is coming-soon prefs |
| `FEATURE_POWER_DESK` | false | legal |
| `FEATURE_USSD` / `FEATURE_WHATSAPP` | false | NCC / Meta WABA |
| `FEATURE_HOUSEHOLDS` / `FEATURE_SUPPORT` / `FEATURE_PAY_FOR_ME` | on in dev | |
| `FEATURE_ACCOUNT_ERASURE` | on in dev | 7-day cooling-off; Paystack revoke TODO |
| `FEATURE_PARTNER_API` | on in dev | B4 identity/keys; purchases are B5 |
| `FEATURE_RISK_ENGINE` | on in dev + staging | DENY/REVIEW; disputes always ingest |
| `PILOT_MODE` | false | env, not FEATURE_*; empty allow-list means nothing is purchasable when true |
| `FEATURE_OWNERSHIP_NAME_MATCH` | false | self-service ownership by display-name match is spoofable; operators attest via `/v1/admin/meters/{id}/ownership` |

---

## 8. Gotchas

- **PR #24 review fixes (2026-11-27), see DECISIONS:**
  - dispute outcomes are never guessed and are final once set;
  - wallet top-ups need an `Idempotency-Key`;
  - risk rule changes are audited in the same transaction;
  - tests must use real user UUIDs for operators (PostgreSQL rejects `"admin:test"`).

- **Review fixes (2026-11-27), see DECISIONS "Review fixes":**
  - sessions stay bound to their first network until a passkey step-up;
  - passkey assertions need UV;
  - adding a passkey needs a step-up;
  - Pay-for-Me payer cards can't be saved;
  - a prepaid vend without a token stays pending;
  - VTpass `083` is pending;
  - Paystack references must be `[A-Za-z0-9-.=]` (`paystacktest` enforces it);
  - ownership name match is off outside dev.

- Migrations are **immutable** once applied. Add `0029_*.sql` after this PR, never edit applied files. Hosted `0022`–`0028` are still unapplied; do not run them from this sandbox.
- Supabase **session** pooler **:5432**, not transaction 6543. Project `wiqfbscyppgsolvmereh` (eu-west-1). Do not migrate `okatwpkovcmipjdnqkys`.
- Hosted migrations **0018 identity, 0019 readings, 0020 catalog, 0021 security** are still unapplied until Render `/migrate` runs.
- `AUTH_MODE=dev` only in `MODE=dev`. Passkey sessions are `mls_…`.
- Security engine: **dev/OIDC bearers are not stepped-up**. Passkey sessions must confirm the device (15 min) plus IP HMAC bind for token read / save card / last-passkey delete / revoke-others.
- Auto-renew UI does **not** call `/v1/autopower/rules` (those routes can still create live rules if something hits the API; flag defaults false).
- Render is not an Arena connector.

---

## 9. What's left

**Engineering batches** (`docs/prompts/MASTER_PROMPT_BATCHES.md`): B0 merged (PR #26) → B1 merged (PR #27) → B2 merged (PR #28) → B3 merged (PR #29) → B4 partner identity (this PR, `0028_partners`) → B5–B7 partner purchases/webhooks/portal → B8 hardening → B9 founder go-live. Do not mix batches in one PR.

**Unblocked after hosting/keys:** Render + Vercel origin; live Paystack/VTpass/AT/Resend/WhatsApp/OIDC sandbox runs; `REDIS_URL` if >1 API replica; P4 dress rehearsal (canary, restore-drill, forced alerts).

**Blocked on documents / partners:** HES translator; undocumented DisCos; native apps.

**Not engineering:** commercial agreements; real-meter AMI before marketing “no tokens”; legal flags; IdP choice; USSD shortcode; Meta templates.

### Founder decisions (pending — do not assume)

| Decision | Needed for | Default until decided |
|---|---|---|
| **Settlement fee, VTpass commission, VAT on the convenience fee** (ledger treatment) | P2 / B5 | Documented default table in `docs/DECISIONS.md` “Chart of accounts (P2)”. **Founder/finance must confirm against the live merchant contract.** `VENDOR_COMMISSION_INCOME` is unused until a rate is set. Engine never invents a split. |
| Retention periods (financial, operational) | B1, B3 | **Pending legal.** Engineering defaults in `docs/PRIVACY_ENGINEERING.md` / `RETENTION_*` env: 7 years financial (ANONYMISE, not deleted in B1), 7 days OTP/challenges, 90 days sessions after expiry, 30 days completed idempotency keys, 90 days risk observations, 2 years closed support threads, 365 days notification HMACs. |
| Partner funding model; is holding float allowed | B5 | prefunded, `FEATURE_PARTNER_API` off |
| Partner onboarding / KYB | B4 | operator-created partners only |
| Sandbox keys, IdP, hosting go-live | B9 | providers “not certified”; staging not live |
| Pilot scope (DisCo, estate, households, caps) | B9 | empty `PILOT_MODE` allow-list; nothing purchasable |
| HES partner + API docs | B10 | `REMOTE_PROVIDER=none`; keep STS |

---

## 10. Hosting checklist (founder)

1. [ ] `main` has PR #21 + #22 (yes after 2026-11-26).
2. [ ] https://render.com/deploy?repo=https://github.com/Teamthy/Meterly
3. [ ] `DATABASE_URL` = Supabase session pooler `:5432`, `sslmode=require`.
4. [ ] `TOKEN_ENC_KEY` + `METER_HMAC_KEY` (64 hex each, not in git).
5. [ ] Confirm migrate applied **through 0026** (`0018`–`0021` still unapplied on hosted; `0022`–`0026` also unapplied).
6. [ ] `GET /healthz` and `/readyz`.
7. [ ] Vercel `METERLY_API_ORIGIN=https://<render-host>` and redeploy.
8. [ ] Later: `MODE=staging`, `PAYMENT_PROVIDER=paystack`, `VENDING_PROVIDER=vtpass`, `REMOTE_PROVIDER=none`.

---

## 11. Documents you still need (from other people)

These are **not** in the repo. Do not invent replacements.

### Commercial / access
1. **VTpass (or other aggregator) contract** — sandbox + live keys, electricity product enabled, SLA, who owns failed vends.
2. **Paystack (CBN-licensed PSP) merchant agreement** — `sk_test_` then `sk_live_`, webhook secret, settlement account.
3. **DisCo letters / aggregator coverage** — confirmation that IKEDC, EKEDC, AEDC, … electricity `serviceID`s you vend are authorised for your merchant.
4. **Remote-credit path (pick one, then get their API PDF):**
   - Meter Asset Provider (MAP) / AMI operator HES API, **or**
   - DisCo AMI/HES API, **or**
   - Meter OEM HES API (Hexing / Conlog / Mojec / similar) **if they actually operate the head-end**.
5. **Identity provider** (Auth0, Clerk, Keycloak, …) — OIDC discovery, JWKS, `email_verified` / `phone_number_verified`, roles claim, MFA AMR for staff.

### Legal / regulator
6. **NDPA 2023** — DPIA, lawful basis, retention, gift-SMS to third parties, encryption at rest (already in code; counsel must sign).
7. **NERC / state electricity regulator** — whether Meterly is a vendor, a super-agent, or needs a licence to sell units.
8. **CBN / PSP money flow opinion** — Paystack settlement vs any fund-holding (pots, AutoPower mandates).
9. **NCC** — USSD short code (`*347*88#` is a product sketch until you own a code) + telco IP CIDRs.
10. **Meta WhatsApp Business** — WABA, `hub.verify_token`, approved templates (`meterly_offline_token_v1`, etc.).

### Technical (from the HES/MAP/DisCo partner)
11. Auth scheme (mTLS? HMAC? OAuth?).
12. How to **push credit / inject STS** for a meter (request + idempotency key).
13. How to **query status** (accepted vs meter-confirmed).
14. How the meter **confirms** (webhook vs poll). We will not treat network “accepted” as delivered.
15. Error catalogue (timeout, duplicate, meter unreachable, already credited).
16. Sandbox meters and a **witnessed test** on a real meter before any “no token” marketing (spec §19).

If a document is missing, leave `REMOTE_PROVIDER=none` and keep STS.

---

## 12. Who to partner with (OPay-for-power)

You do **not** partner with every meter factory. You partner with whoever can **credit a meter the way MTN credits a SIM**.

| Layer (like OPay) | Electricity equivalent | Who to call |
|---|---|---|
| Wallet / card | Pay | **Paystack** |
| “Is this number real?” | Meter name/address | **VTpass** `merchant-verify` (already coded). Not a Disco API. |
| Licensed units | STS vend | **VTpass** `pay` (still required even for no-keypad: we mint, then inject) |
| **Airtime lands on the phone** | **Units land on the meter, no keypad** | **One Disco + that Disco’s MAP / AMI / HES operator** |
| “Buy ₦2,000 data when I hit 100MB” | Auto-recharge ₦X or when kWh ≤ Y | Same HES **plus** Paystack saved card. Engine is AutoPower; live charge stays off until legal + AMI. |

**Reach out, in this order**

1. **Ikeja Electric (IKEDC) commercial / vendor / AMI** — *one* Disco. Ask: *who operates your prepaid **smart-meter HES**? We need remote credit push + confirmation + (for auto-recharge) a balance/reading API. We will vend through a licensed aggregator.* Historically IKEDC MAPs have included **Mojec**, **CIG/Conlog**, **New Hampshire**. Do not guess which one runs AMI today — ask Ikeja.
2. **That MAP’s integrations / HES team** (whoever Ikeja names). Ask for the API PDF: auth, push credit, status, meter-confirmed webhook, errors, sandbox meters. This is the OPay pipe.
3. **VTpass** — merchant + electricity keys. Meter verify + licensed token. Still needed.
4. **Paystack** — merchant + `sk_test_` then live. Money + later saved-card mandates for auto-recharge.

**Do not call yet:** Hexing/Conlog/Mojec sales (unless the Disco/MAP says they run the HES), Benin Electric, every other Disco, telcos, Meta.

**No hardware.** Customers already have meters. MAPs already installed AMI where it exists. Meterly is software on top.

**Honest coverage:** no-keypad + auto-recharge like OPay only works on **AMI-connected** meters. Keypad-only STS meters cannot receive a silent credit — there is no radio. Product copy: “works on compatible smart meters,” never “all meters, no token.”

Sequence: get Ikeja (or one Disco) HES docs → translator behind `heshttp` → attest cohort in `/admin` → witnessed real-meter test → then auto-recharge on that cohort. Repeat per Disco.

---

## 13. Security engine (as shipped)

- Passkey session (`mls_`) + at least one credential: `TOKEN_READ`, `SAVE_CARD`, `DELETE_PASSKEY`, `REVOKE_OTHERS` need a step-up younger than 15 minutes.
- Last remaining passkey cannot be deleted.
- Dev/OIDC bearers: **not** stepped-up (sandbox/staff).
- IP HMAC bind: if the session already has an IP hash and the request IP differs, step-up again.
- Events: action, outcome, reason, session id, IP HMAC. Never tokens, meters, contacts, raw IPs.
- API headers: `nosniff`, `DENY` framing, `no-store`, `no-referrer`.
- Step-up with zero passkeys does not issue a challenge.
- Failed step-up counts toward the auth-failure rate limit.

UI: **More → Security** (`/security`).

---

## 14. Session log (newest first)

- **2026-12-02: complete V1 master prompt for a hand-off agent.** Added `docs/prompts/MASTER_PROMPT_V1_COMPLETE.md` (V0 verify+trace, R1 gateway v1.1, R2 partner kit and pilot controls, R3 identity/sessions, R4 go-live items, R5 data protection, R6 first-purchase discount test, R7 go-live prep; defaults for open questions Q1–Q7; end-of-batch checklist; final-report format) and copied Marvin's requirements to `docs/requirements/REQUIREMENTS_V0_1.md`. Marked `MASTER_PROMPT_REQ_V0_1.md` superseded. Docs only; no code changed. Repo check findings (unverified beyond grep): none of the requirements' exact UI strings exist in code or web; step-up is not enforced on saving a meter; no card-issuer-country in the Paystack adapter; pause is an in-process flag; no UNKNOWN>1h alert found. Plan: another agent builds; this session reviews the result against `docs/REQUIREMENTS_TRACE.md` and `docs/REVIEW_REQUEST.md`.

- **2026-12-02: Requirements v0.1 gap analysis and batch plan.** Founder shared "Meterly V1 Requirements v0.1" (74 REQs, 10.8 build days, reviewer Marvin Percival, DUNIN7). Wrote `docs/REQUIREMENTS_V0_1_GAP.md` (per-REQ status: ~36 built, 6 partial, 9 need change, ~23 new) and `docs/prompts/MASTER_PROMPT_REQ_V0_1.md` (batches R1–R7). Docs only; no code changed. Method: read-only code search; **no acceptance criterion was executed**, so every "built" is unverified against the document's exact wording and real providers. Key conflicts: step-up window 15 vs 5 min; session bound to network vs device key; gateway contract v1.0 vs v1.1 (signing, timestamp, 32-byte secrets, only 400/422 definite, webhook path); caps per purchase/per meter-day not built; ledger retention 6 vs 7 years; REQ-039 acceptance test is flaky as written. Open questions Q1–Q7 are in the prompt. The partner pack's integration spec (v1.0 draft) must become v1.1 before it is sent to partners.

- **2026-11-29: landing PR #32 (B6) with its CI fix.** PR #32's `test` job was red: `internal/partners` webhook tests enqueued deliveries for random transaction IDs; PostgreSQL enforces `partner_webhook_deliveries.transaction_id → electricity_transactions(id)`, the memory store does not. The schema is right (a delivery always belongs to a real transaction); the tests now seed a real one (`seedWebhookTxn`). Reproduced locally first (3 failures, postgres subtests only), then fixed. Verified: full suite with `-race` and `DATABASE_URL` on memory and PostgreSQL 16, all packages ok; gofmt and vet clean; no leftover test databases. This branch merges PR #32's branch plus the fix because that branch can't be pushed to from this session. Unverified: nothing new live; hosted `0018`–`0030` still unapplied. Gotcha: a memory-store pass does not prove an FK is satisfied; always run the PostgreSQL side.

- **2026-11-29: reviewer and partner pack.** `docs/partner-pack/` (README + 01 overview, 02 one-pager, 03 integration spec, 04 pilot proposal, 05 questionnaire, 06 outreach playbook, 07 reviewer cover note). Docs only; no code changed. The spec mirrors `internal/providers/heshttp/heshttp.go` (checked by reading it; if the contract changes, update the spec in the same PR). Unverified: all market, fee and competitor statements are the founder's planning estimates or assumptions and are labelled so; named companies are starting points to verify. The partner-facing simulator and conformance script that the spec promises are **planned, not built** (next engineering task; B1–B5 are already on main). Placeholders `[FOUNDER NAME]` etc. must be filled before sending.

- **2026-11-23: B6 partner webhooks, SSRF, sandbox demo.** Migration `0030_partner_webhooks.sql` (partner-scoped endpoints/deliveries; 0001 org webhooks unused). HMAC-SHA256 `{timestamp}.{body}`, 5-minute replay window, 24h rotation overlap, exponential retry then dead-letter + redeliver, test ping. SSRF: https, resolve-once + pin IP, deny private/loopback/link-local/metadata (v4/v6/mapped), no redirects. `MODE=dev` allows `http://127.0.0.1` for `scripts/partner-demo`. Token in payload only if `include_token` (purchase scopes). Events: `purchase.payment_confirmed|vended|delivered|failed|refunded|unknown`. Verified: `gofmt`, `go vet`, `go test ./...` (memory; PostgreSQL skipped here without `DATABASE_URL`); `go test -race` on partners/httpapi/app; `scripts/partner-demo` against local `MODE=dev` API reconciled float and verified 3 signed events. Unverified: CI with `DATABASE_URL`. Blocked: hosted migrate `0018`–`0030`; Paystack revoke docs; B7. Do not start B7 in this PR.

- **2026-11-23: B5 partner float and purchase API.** Prefunded `PARTNER_FLOAT` liability, two-person top-up, validate/quote/purchase, synthetic user `partner:{uuid}`. Merged [PR #31](https://github.com/Teamthy/Meterly/pull/31) @ `a370a4d`. `0029` unapplied hosted.

- **2026-11-23: B4 partner platform part 1 (identity/access).** Migration `0028_partners.sql` (`partners`, `partner_api_keys` hash+prefix only, `partner_usage`). Keys `mtr_test_`/`mtr_live_` (32 random bytes, shown once, HMAC-SHA256, constant-time). `Authorization: Bearer mtr_…` is a partner principal (never a DevAuth subject). Admin (operator, step-up, reason): create, two-person production activation, issue/rotate/revoke, suspend, usage. `GET /v1/partner/me` is scoped and per-partner rate-limited. `FEATURE_PARTNER_API` off outside dev. Daily value cap is a field only (B5 enforces). No purchases. Verified: `gofmt`, `go vet`, `go test -race ./...` (memory; PostgreSQL skipped here without `DATABASE_URL`). Unverified: CI with `DATABASE_URL`. Blocked: hosted migrate `0018`–`0028`; Paystack revoke docs. Next: B5 after this PR merges.

- **2026-11-23: B3 NDPA part 3 (account erasure).** `POST /v1/me/delete-account` (step-up) starts a 7-day cooling-off; `POST /v1/me/delete-account/cancel`; `GET /v1/me` shows pending state. Worker `account-erasure` is resumable: anonymise financial FKs onto tombstone user `…e5ed`, delete identity/memberships/support/cards/exports. Blocks: open dispute, MANUAL_REVIEW/RECONCILIATION_PENDING txn, pot with funds, unpaid obligation. Shared meters keep Disco name/address while another grant is active; Pay-for-Me guest payer ciphertext is kept. Paystack authorization revoke is TODO (no docs). Migration `0027_account_erasure.sql`; B4 partners moves to `0028`. Verified: `gofmt`, `go vet`, `go test -race ./...` (memory; PostgreSQL skipped here). Unverified: CI with `DATABASE_URL`. Blocked: hosted migrate; Paystack revoke docs. Next: B4 partners (do not start until this PR merges). Hosted `0022`–`0027` unapplied.

- **2026-11-27: B2 NDPA part 2 (data export).** `POST /v1/me/data-export` (step-up, rate-limited, audited, one job per user per UTC day). Worker `data-export` builds an encrypted JSON archive: profile + decrypted email/phone, masked meters, token-free receipts, consents, prefs, own households (no other members), own payment requests without guest payers, own support threads (AGENT/SYSTEM decrypted; HUMAN E2E not held on the server), security events. Download is single-use, 24h TTL, ciphertext cleared after use/expiry. Isolation test (two users, shared household, pay-for-me payer). Migration `0026_data_export.sql`. Postgres isolation needs `transaction_payers.status_code_ciphertext` (NOT NULL) plus `to_char(day,'YYYY-MM-DD')` on scan. Verified: `gofmt`, `go vet`, `go test -race ./...` (memory; PostgreSQL skipped here). Unverified: CI with `DATABASE_URL` after the payer/scan fix. Blocked: hosted migrate. Next: B3 erasure (do not start until this PR merges). Hosted `0022`–`0026` unapplied.

- **2026-11-27: B1 NDPA part 1.** Data map `docs/PRIVACY_ENGINEERING.md` + `internal/privacy` registry (test fails if a new `email`/`phone`/`name`/`address`/`ip`/`msisdn` column lands without an entry). Retention job `privacy.Run` on the worker (`retention` loop): batched DELETE of expired OTPs, challenges, sessions, completed idempotency keys, risk observations, closed support threads; HMAC redaction on old notification deliveries; financial tables ANONYMISE no-op until B3; legal holds skip the user; dry-run; second run is a no-op; audit + `retention_runs` counts only. Consent ledger: `GET /v1/me/consents`, `POST /v1/me/consents/withdraw` (turns off transactional prefs and writes `opt_outs` so the next send is blocked). Migration `0025_privacy.sql`. Verified: `gofmt`, `go vet`, `go test -race ./...` (memory; PostgreSQL skipped here). Unverified: CI with `DATABASE_URL`. Blocked: legal sign-off on periods; hosted migrate. Next: B2 export (do not start until this PR merges). Hosted `0022`–`0025` unapplied.

- **2026-11-27: B0 repo hygiene.** `main` is `1208ca6` (PR #25 landed PR #24). Rewrote HANDOFF rows 8–9 and git/state as **merged**; kept hosted `0022`–`0024` unapplied. Added `TestEmbeddedMigrationsIncludeP2P4` (FS order, no PG) and `TestP2P4MigrationChain` (smoke-query every 0022–0024 table/account). OpenAPI/mux now lists P2–P4 admin routes explicitly. Recorded settlement fee/commission as a pending founder/finance decision. Plan file: `docs/prompts/MASTER_PROMPT_BATCHES.md`. Verified: `gofmt -l .` empty, `go vet ./...`, `go test -race ./...` (memory; PostgreSQL skipped, no `DATABASE_URL`). Unverified: CI with `DATABASE_URL` (the chain smoke needs PG). Blocked: hosted migrate, sandbox keys. Next: B1 NDPA (do not start until this PR merges).

- **2026-11-27: review of PR #24 (P0–P4) and merge.**
  - PR #24's CI was red: the pilot tests used a non-UUID operator ID.
  - Review found:
    - dispute outcomes guessed as LOST on unknown resolutions;
    - a dispute outcome flip that could release the reserve twice;
    - non-idempotent wallet top-ups;
    - risk rule changes audited outside their transaction with errors ignored;
    - a template-database leak in the reconcile tests.
  - Fixed on `claude/loving-wozniak-yr6igw` (PR #24 merged in plus the fixes), with tests on both stores.
  - Verified: full suite with the race detector on memory and PostgreSQL 16, 544 passed / 0 skipped / 0 failed (95 PostgreSQL subtests); concurrent suites repeated; no test DBs left.
  - Merged to `main` via the follow-up PR, which also marks #24 merged.

- **2026-11-27: P3 risk controls and chargebacks.** `internal/risk` + `internal/disputes` + migration `0023`. DENY never charges; REVIEW never vends; dispute open/win/loss postings balance. Paystack `GET /dispute` and `charge.dispute.*` payload fields. `FEATURE_RISK_ENGINE` on in dev/staging. Unverified: live Paystack dispute webhooks; hosted `0023`. Do not apply hosted migrations from this sandbox. Next is P4 (pilot ops).
- **2026-11-27: P2 daily settlement recon landed** (`3797530`). Engine `RunDay`/`CatchUp`, admin exceptions, `0022` unapplied hosted.
- **2026-11-27: CI Postgres failure from quote re-verify.** `TestObservabilityMetricsAndOTLPTracing` expected one `mockvend.validate_meter`; register + quote is two. Actions logs are not readable from this sandbox (`results-receiver.githubusercontent.com`). Unverified: CI green after the assertion change; P2 settlement not started.
- **2026-11-27: P1 certify harness.** `internal/certify` + `cmd/certify`. Untagged tests run the scenarios against in-repo fakes (pass). `go test -tags certify` and `cmd/certify` skip every provider here (no keys) and write a 30-scenario skipped report. Paystack fake gained documented `/charge`; VTpass fake rejects non-dates as `085`. Unverified: every live sandbox. Next is P2 settlement/reconciliation (`0022`).
- **2026-11-27: review fixes of PRs #5–#23 landed here.** Guest-payer cards cannot be saved; session IP binds once; passkey UV + step-up to add; attested key preferred; prepaid vend needs an STS token; VTpass `083` is pending; AutoPower Paystack refs use `apchg-`; ownership name-match is flagged off outside dev. `origin/main` (`9cac48b`) merged.
- **2026-11-26: 100 edge cases.** `docs/EDGE_CASES.md` — IN / OPS / GAP. Quote gates, in-flight, digits, wallet, dispute pause are in code.
- **2026-11-26: Operating pack.** Catch-22 (supply must be on), first 200 = Ikeja/IE Energy Lagos Mojec, 2am runbook, fraud, fee leak, legal drafts `/legal/*`, Lagos entity rename, feature freeze (later), no kill date.
- **2026-11-26: North star = no-keypad + OPay-style auto-recharge.** Token is fallback. First partner call is one Disco AMI/MAP, then VTpass + Paystack.
- **2026-11-26: PR #22 merged** (`b623755`). Customer security engine on `main`.
- **2026-11-26: PR #21 merged.** Restyle + coming-soon Auto-renew + consoles.
- **2026-11-26: PR #20** and earlier — identity, packs, Redis, credit-on-meter plane. See git history.
