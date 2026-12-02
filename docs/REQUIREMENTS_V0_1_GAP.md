# Requirements v0.1 vs the code (gap analysis)

**Source:** "Meterly V1 Requirements v0.1", 2 Dec 2026, 74 requirements (REQ-001 to REQ-074), 10.8 build days, reviewer Marvin Percival (DUNIN7).
**Compared against:** `main` at `85338b2`.
**Method:** read-only search of the code and docs. **No acceptance criterion was executed.** "Built" means the behaviour exists in code; each still has to be accepted against the document's exact wording, and against real providers (all providers are tested only against simulators).

Legend: **B** built (verify wording/values) · **P** partly built · **C** existing code must change · **N** new.

## Cycle 1: live payments and vending

| REQ | Status | Note |
|---|---|---|
| 001 company name and reg. number on footer and receipts | N | Not found in `web/` or receipts. Needs the registered name (still undecided) |
| 002 certify vs Paystack test | B | Harness exists (`internal/certify`); needs sandbox keys; confirm each listed scenario exists |
| 003 certify vs VTpass sandbox | B | Same |
| 004 keys only from env | B | Verify with a repo scan |
| 005 alert when VTpass wallet < ₦500,000 | B | Float pause and alerts exist (P4); confirm the threshold value and the 5-minute alert |
| 006 foreign cards, naira total and fee as separate lines | P | Needs Paystack international payments enabled; check the quote lines |
| 007 sign-up closed until 20 purchases + zero differences | N | See open question Q2 (who makes the first 20) |

## Cycle 2: purchase integrity (REQ-008 to 018)

All **B** (invariants 1, 2, 4, 5, 7, 11 and crash recovery are the core of the engine). Verify: quote expiry is 10 minutes (009), refund within 15 minutes (013), the exact UI strings in 008, 009, 014 and 016, and that the zero-token case raises an Operator alert (018).

## Cycle 3: sign-in and accounts

| REQ | Status | Note |
|---|---|---|
| 019 passkey with user verification | B | UV flag required (P0 fix) |
| 020 step-up within 5 minutes for add card, add meter, view token, change contact | **C** | Default window is **15 minutes**; no step-up action for saving a meter |
| 021 session bound to a device key | **N** | Today the session is bound to the network (IP HMAC), not a device key |
| 022 random internal ID; email and phone are only contacts | B | Users have UUIDs and contacts are separate; confirm the OIDC subject is not email-based (and the Stele ID question) |
| 023 recovery code + one-time code | N | No recovery flow found |
| 024 prompt for a second passkey after first purchase | N | |
| 025, 026, 027 rights and saved-card ownership | B | Invariants 9, 10, 12 |
| 028 WCAG 2.1 AA on three screens | N | Needs an automated audit in CI |

## Cycle 4: buy for others and receipts

| REQ | Status | Note |
|---|---|---|
| 029 saved-meter limit (3 in the test) | P | Saved meters exist; limit and message to confirm |
| 030 buy for a saved meter owned by someone else | B | |
| 031 Recipient SMS only with consent | P | Gift SMS exists behind `FEATURE_GIFT_SMS` (legal gate); check consent handling |
| 032 receipt without token | B | |
| 033 token only to the payer, after step-up | B | `TOKEN_READ` action |
| 034 Diaspora Buyer flag | N | Needs card-issuer country from Paystack |
| 035 Pay-for-Me off, routes 404 | B | Flag exists; verify 404 |
| 036 fixed waiting message | P | Check exact string |
| 037 notifications only on consented channels | B | |

## Cycle 5: first-purchase discount test (REQ-038 to 047)

All **N**: cohort cap of 500, random 20%/40% assignment, caps and minimum, once per meter and once per card, 30-day expiry, per-group wording, a `PROMOTIONAL_EXPENSE` ledger posting, the day-30 and day-60 report, and an Operator off switch. Blocked on counsel (promotion legality, FCCPC registration).

## Cycle 6: operations and data protection

| REQ | Status | Note |
|---|---|---|
| 048 daily reconciliation | B | |
| 049 two-person adjustments | B | |
| 050 data export | B | B2 |
| 051 erasure | B | B3 |
| 052 closed-account contacts deleted after 24 months | **C** | Not found in the retention registry |
| 053 audit log | B | |
| 054 emergency pause within 1 minute | P | `SERVICE_PAUSED` is an environment setting; may need a redeploy. Needs a runtime switch |
| 055 alert when UNKNOWN > 1 hour | P | Confirm |
| 056 log-leak test in CI | B | |
| 057 restore drill | B | Script exists; needs hosted staging |

## Cycle 7: gateway contract v1.1

| REQ | Status | Note |
|---|---|---|
| 058 sign method, path, query, timestamp, body (both directions, including status GET) | **C** | Today: body only; status GET unsigned |
| 059 timestamp, 300-second window, replay rejected | **N** | |
| 060 secrets ≥ 32 bytes, separate per direction and environment | **C** | Today: ≥ 16 bytes, one secret |
| 061 only 400 and 422 are definite rejections; 408, 429 and the rest are UNKNOWN | **C** | Today: any 4xx = rejected |
| 062 409 triggers a status query | B | |
| 063 webhook is a prompt only | B | Already the rule |
| 064 delivered only on CONFIRMED | B | Already the rule |
| 065 after the Operator check, the Buyer sees the same token | **C** | Today an operator "fallback to token" action exists; align its behaviour and permissions |
| 066 contract v1.1 document | C | Update `docs/partner-pack/03_INTEGRATION_SPEC.md` |
| 067 webhook path `/v1/webhooks/remote-credit`, old path 404 | **C** | Today `/v1/webhooks/remote-credit/{provider}` |

## Cycle 8: partner kit and pilot controls

| REQ | Status | Note |
|---|---|---|
| 068 one-command simulator | N | An internal fake exists (`heshttp/hestest`); the partner-facing kit does not |
| 069 conformance script | N | |
| 070 sandbox can call a partner gateway and receive its webhooks | P | |
| 071 pilot allow-list | B | `PILOT_MODE` |
| 072 caps ₦20,000 per purchase, ₦50,000 per meter per day | **C** | Today: per-user daily and global daily caps only |
| 073 weekly pilot report | N | |
| 074 success rate only after 200 eligible purchases | N | |

## Totals

About 36 built, 6 partly built, 9 needing changes, 23 new (74 in all).

## Issues in the document to raise with the reviewer

1. **REQ-039 is a flaky test.** 225–275 of 500 is about ±2.2 standard deviations, so a truly random split fails about 1 time in 40. Use balanced or block assignment.
2. **REQ-007 chicken-and-egg.** Sign-up is closed until 20 purchases exist, so the first 20 need an invite list. "Unexplained differences" (REQ-007) versus "zero differences" (Constraints) should be one definition.
3. **Retention.** The document says ledger 6 years; the built default is 7 years (B1). Counsel decides.
4. **Built-but-excluded features.** Pay-for-Me, pots, AutoPower, Power Desk, USSD/WhatsApp and the partner API are in the code. Only Pay-for-Me has a "must be off" requirement. Add one requirement, with a test, that all are off in production.
5. **REQ-054** wants a runtime pause within 1 minute.
6. **Hosting cost.** RPO 15 minutes and 99.5% availability likely need paid database backups and an always-on API plan; check against the ₦1.5–2.5m budget.
7. **Discount worst case** is about ₦750,000 (250 × ₦2,000 + 250 × ₦1,000), within the ₦800,000 cap.
8. **REQ-061** turns 401, 403 and 404 into UNKNOWN. A partner misconfiguration would loop; add a maximum attempt count and an alert.
