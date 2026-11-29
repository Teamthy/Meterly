---
title: "Meterly Pilot Proposal"
subtitle: "A small, safe, time-boxed remote-credit pilot"
---

# Pilot proposal: remote credit on connected prepaid meters

**Between:** [PARTNER LEGAL NAME] ("Partner") and [COMPANY LEGAL NAME] ("Meterly")
**Draft date:** 29 November 2026
**Status:** non-binding proposal for discussion. A short written agreement (NDA and pilot letter) follows once scope is agreed. Counsel to review before signing.

---

## 1. Purpose

Prove, on a small number of real meters, that a customer can pay on a phone and the credit lands on the meter without typing a token, and that failures are handled safely.

## 2. Scope

| Item | Proposal |
|---|---|
| Duration | 60 days, plus 2 weeks of preparation |
| Meters | Phase 1: 5 to 10 meters (internal and friendly users). Phase 2: 20 to 50 meters if Phase 1 passes |
| Location | One estate or area chosen with the Partner |
| Users | Invited households only. Allow-list enforced by Meterly. |
| Amounts | Daily and per-purchase caps agreed up front (suggested: per purchase ₦20,000, per meter per day ₦50,000) |
| Fallback | Token delivered if remote delivery cannot be confirmed, after an operator checks the meter was not already credited |
| Marketing | None. No public claims about "no token" until success measures are met and both parties agree. |

## 3. What each side does

**Meterly**
- Operates the app, payment, licensed vending, support and recovery.
- Provides the integration spec, a simulator and a conformance test script.
- Limits the pilot to the agreed allow-list and caps, with an emergency pause.
- Shares daily reconciliation and a weekly report.

**Partner**
- Provides one integration contact and, under NDA, API documents or an implementation of Meterly's contract.
- Makes the agreed test meters available and confirms which are eligible.
- Confirms meter acknowledgements and investigates failures.
- Confirms whether the pilot is acceptable to the relevant DisCo and regulator.

## 4. Timeline

| Weeks | Activity |
|---|---|
| -2 to 0 | Agreements, contacts, spec review, sandbox access |
| 1 to 2 | Integration against the simulator, then the Partner's test system. Conformance script passes. |
| 3 | Test purchases on internal meters. Failure drills (offline meter, duplicate, lost response). |
| 4 to 8 | Phase 1 with invited users, then Phase 2 if approved |
| 9 | Review against success measures; decide: stop, extend or scale |

## 5. Success measures (agree before starting)

| Measure | Suggested target |
|---|---|
| Remote delivery success (confirmed on meter / eligible purchases) | 95% or higher |
| Median time from payment to meter confirmation | under 2 minutes |
| Purchases credited twice | 0 |
| Payments taken with no credit and no refund or resolution within 24 hours | 0 |
| Unknown outcomes resolved within 1 hour | 95% |
| Daily reconciliation differences left unexplained | 0 |
| Pilot user satisfaction | to be agreed, for example 4 out of 5 |

Targets are starting points for discussion, not promises.

## 6. Safety rules

1. No credit request until payment is verified on the server and the amount matches the quote.
2. Every request is signed and idempotent. The same key never credits twice.
3. A timeout is unknown, not failed. Status is queried before any resend.
4. Delivered means **meter confirmed**, not "accepted by the head-end."
5. Pilot caps, allow-list and an emergency pause are always on.
6. No tokens, meter numbers or phone numbers in logs.
7. Either party can pause the pilot immediately.

## 7. Money and data

- Customers pay Meterly's payment partner at normal prices. Meterly purchases the credit through a licensed vending provider.
- **No fee is assumed from the Partner for the pilot.** Commercial terms (for example a per-vend share) are discussed only after results.
- Data shared with the Partner: meter number and the credit instruction only.
- Both sides treat tokens as secrets and keep an audit trail.

## 8. Risks and responses

| Risk | Response |
|---|---|
| Meter offline or no mains supply | Status stays "accepted"; customer is told units are waiting; token fallback only after operator check |
| Mismatch between Meterly and Partner records | Daily reconciliation, with a joint review |
| Regulator or DisCo objection | Pause; seek guidance before resuming |
| Integration slower than planned | Extend preparation; do not shortcut safety rules |

## 9. Decision at the end

Stop, extend, or scale. If scaling, we agree commercial terms, a production integration, and a communications plan together.

## 10. Sign-off (not binding until a written agreement is signed)

| | Partner | Meterly |
|---|---|---|
| Name | | [FOUNDER NAME] |
| Role | | [ROLE] |
| Date | | |
