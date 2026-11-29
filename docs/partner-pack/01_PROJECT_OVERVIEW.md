---
title: "Meterly: Project Overview for Reviewers"
subtitle: "What we are building, why, how, and what we need to learn"
---

# Meterly: Project Overview for Reviewers

**Prepared by:** [FOUNDER NAME], [COMPANY LEGAL NAME]
**Version:** 1.0, 29 November 2026
**Status of this document:** a working draft for review. It is deliberately honest about what is built, what is only tested on simulators, and what is still an assumption.

---

## How to read this document

You do not need to be technical to review this. Sections 1 to 6 are plain language. Section 7 is the technical detail. Sections 8 to 16 cover the business, the market, the risks and the plan. Section 17 lists the specific questions we would like your help with.

Every claim carries one of these labels, so you can tell what is solid from what is hope:

| Label | Meaning |
|---|---|
| **BUILT** | The code exists on our main branch and is covered by automated tests. |
| **SIMULATED** | Built and tested against our own simulators of an outside service. It has **never** run against the real service. |
| **NOT LIVE** | Not running in production. Needs hosting, keys, or approvals that we do not have yet. |
| **ASSUMPTION** | Our belief, not yet checked with evidence. Please challenge these. |
| **PARTNER-GATED** | Cannot be built or proven without a partner's documents or hardware. |

---

## 1. Executive summary

**Meterly is a mobile and web product that lets people in Nigeria buy prepaid electricity for any meter, from anywhere, and have the credit appear on the meter with no keypad and no 20-digit token.** Think of how airtime lands on a phone: you pay, the balance appears. We want electricity to work the same way.

Two promises sit inside that idea:

1. **Buy for anyone, from anywhere.** Pay for your own meter, a parent's meter, a shop, or a tenant's meter, including from outside Nigeria.
2. **Remote credit.** For meters whose operator allows it, the units are delivered to the meter over the network, so nobody has to type a token or reach a keypad.

**The honest position today:**

- The software for the core product is **BUILT** and well tested (more than 540 automated tests that pass on two different data stores).
- It has **never run against a real payment company, real vending company or a real meter.** Everything outside our own code is **SIMULATED**.
- The **hosted service is not live**, and **no meter partner has signed**.
- Remote credit works only for a partner's connected meters. For every other meter, Meterly sells a normal STS token and shows it to the user. We expect most early sales to be token sales, and the goal over time is for remote credit to become the majority.

**What we want from you:** a candid view on whether the problem is real enough, whether the model can earn money, whether the partnership route is realistic, and what we are not seeing.

---

## 2. The problem

### 2.1 How buying electricity works today

Most Nigerian homes and shops use a **prepaid meter**. The meter holds your balance in kilowatt-hours. To add to it you:

1. Pay a vendor (a bank app, a payment app, an agent, or a DisCo channel).
2. Receive a **20-digit STS token** by SMS or on screen.
3. Walk to the meter, or to the indoor display unit, and **type the 20 digits on a keypad.**
4. Hope you typed them correctly, and that the meter accepts them.

### 2.2 The pain points

| Pain point | Who feels it |
|---|---|
| Typing 20 digits is slow and error-prone. Meters lock out or reject after mistakes. | Everyone, especially older people |
| The meter or keypad may be outside, high on a pole, behind a gate, or in a locked room. | Tenants in compounds, shop owners |
| You must be physically present. You cannot top up a parent's meter in another city or country without a phone call and a relay of digits. | Diaspora families, caregivers |
| Meters run out at night or when nobody is home. | Households, small businesses |
| Landlords with many units collect cash, buy tokens one by one, and chase tenants. | Landlords, estate managers |
| Token sharing over SMS or chat is a security and fraud risk. | Everyone |
| Existing apps sell the token but do nothing about the keypad step. | Everyone |

### 2.3 Why this matters

Electricity is a daily, recurring, non-optional spend. A product that removes friction from it can build a habit, and a habit is what makes a consumer product defensible. The "keypad step" is the part that no payment app has removed, because it needs cooperation from whoever operates the meter.

---

## 3. The idea and the vision

### 3.1 One sentence

**"OPay for electricity": pay on your phone and the units appear on the meter.** Then add **auto-recharge**, like airtime or data: recharge by schedule, or when units fall below a level.

### 3.2 Why airtime works and electricity is harder

Airtime works because every SIM has an **account on the network operator's system**. Anyone can credit that account through an API.

Most Nigerian prepaid meters have **no account on any network.** The balance lives inside the box, and the only way in is the keypad token. The electricity equivalent of the airtime API exists only for **smart meters** that are connected to a **head-end system (HES / AMI)** run by the meter's operator.

So Meterly does **not** need to build a network. It needs to connect to the operators who already have one, and to prove the experience works.

### 3.3 Where the airtime comparison breaks (we want you to know this)

- Power is not uniform: different tariff bands, fixed charges, debt deductions and minimum purchase amounts mean the same naira buys different units on different meters.
- Buying credit does not fix an outage. If the feeder is off, the meter may not receive the credit until supply returns. We handle this honestly (Section 5.4), and we never claim delivery we cannot prove.
- Electricity is regulated. Airtime is far less so.

---

## 4. What we are building (the product)

All items below are **BUILT** unless marked. Most customer-facing extras are switched off in production by feature flags until legal and partner conditions are met.

### 4.1 Core

- **Buy power** for any supported meter: verify the meter, get a quote with a clear fee, pay by card or transfer, and receive either a token or a remote credit.
- **Honest status tracking.** Payment, vending and delivery are tracked as three separate things (Section 5.2).
- **Receipts** (no token shown on receipts) and purchase history.
- **Refunds** only when the vend has definitely failed.
- **Sign-in** with passkeys and a security step-up for sensitive actions.

### 4.2 Features built on top

| Feature | What it does | Status |
|---|---|---|
| **Pay-for-Me links** | Share a link or QR code; someone else pays for your meter, without creating an account | BUILT, SIMULATED payments |
| **Split the Meter** | A shared funding pot that several people contribute to | BUILT, off until legal review |
| **AutoPower** | Scheduled or low-balance auto-recharge from a saved card, with spend caps | BUILT engine; UI is "coming soon"; off |
| **Landlord Power Desk** | Organisations, properties, buildings, units, bulk top-up, statements | BUILT, off until legal review |
| **Meterly Offline** | Buy over USSD or WhatsApp | BUILT, off until NCC and Meta approvals |
| **Households and token send** | Family members and contacts can top up and share tokens safely | BUILT |
| **Support chat** | An in-app agent plus end-to-end encrypted human support | BUILT |
| **Risk controls and chargebacks** | Limits and checks against card testing and abuse; dispute handling | BUILT, SIMULATED |
| **Reconciliation** | Daily checks that the money we expect from Paystack and VTpass actually arrived | BUILT, SIMULATED |
| **Pilot controls** | Allow-list of users, meters and DisCos; daily caps; emergency pause | BUILT |
| **Web app** | Responsive Next.js app | BUILT; preview site only, API NOT LIVE |

### 4.3 Also built since this document was first drafted (NOT LIVE)

- **NDPA data rights:** a data map with retention rules and purge job, consent records, a data-export flow and account erasure with a cooling-off period.
- **Partner API foundations:** partner accounts, hashed API keys with scopes, a prefunded partner float and a purchase API. Switched off by a feature flag.

### 4.4 What is not built

- Native iOS and Android apps.
- Partner API extras: outbound partner webhooks, a partner sandbox and demo script, and a developer portal. Planned.
- A translator for any specific meter operator's system. **PARTNER-GATED.**

---

## 5. How it works

### 5.1 The customer journey

1. The user enters a meter number and amount.
2. Meterly checks the meter with the vending provider and shows the account name and the quote (units, fees, total).
3. The user pays through a licensed payment company. Meterly never sees or stores card numbers.
4. Meterly independently verifies the payment with the payment company. Only then does it proceed.
5. Meterly obtains the credit from a licensed vending provider.
6. Delivery:
   - **Remote:** if the meter belongs to an approved partner cohort, Meterly asks the partner's system to load the credit onto the meter and waits for the meter to confirm.
   - **Token:** otherwise the user receives the STS token.
7. The user gets a receipt and notifications according to their consent.

### 5.2 Three independent statuses

Every purchase tracks three things separately, because they can succeed or fail independently:

| Dimension | Question it answers |
|---|---|
| **Payment** | Did we actually receive the money? |
| **Vending** | Did the licensed provider issue the credit? |
| **Delivery** | Did the credit actually reach the meter? |

This is why we can say honestly, "Your payment is confirmed and the units are waiting," instead of a vague "processing."

### 5.3 What happens when things go wrong

| Situation | What Meterly does |
|---|---|
| A provider times out | The result is **UNKNOWN**, never "failed." We ask the provider for the status and only retry if they confirm they have no record. This prevents double-vending. |
| The same request arrives twice | Idempotency keys make sure the second does nothing. |
| Vend definitely failed after payment | Automatic refund. |
| Payment amount does not match the quote | Held for manual review. No vend. |
| The server crashes mid-purchase | A recovery process resumes from the last saved step. |
| Remote delivery is "accepted" by the partner's system | Not treated as delivered. Only the meter's own confirmation counts. |

### 5.4 The "no power, no credit" problem

Some meter networks can only push credit when the meter has mains supply. We never promise light during an outage. In that case the status stays honest ("units are waiting") and, after an operator confirms the partner system did not already credit the meter, a token fallback can be offered.

---

## 6. Where we are today (status)

| Area | Status |
|---|---|
| Purchase engine, ledger, recovery, idempotency | **BUILT** |
| Payment adapter (Paystack) | **BUILT, SIMULATED** (never run against the real service) |
| Vending adapter (VTpass) | **BUILT, SIMULATED** |
| SMS, email, WhatsApp adapters | **BUILT, SIMULATED** |
| Sign-in (OIDC, passkeys, step-up) | **BUILT**; real identity provider **NOT LIVE** |
| Remote-credit gateway contract | **BUILT** (our own contract); **no partner** |
| Settlement reconciliation, risk, chargebacks, pilot controls | **BUILT, SIMULATED** |
| NDPA data rights (export, erasure, retention, consent) | **BUILT**; hosted migrations **NOT LIVE**; legal sign-off on retention periods pending |
| Partner API: accounts, keys, float, purchases | **BUILT**; off by feature flag; outbound webhooks, sandbox and portal **NOT BUILT** |
| Hosted API and database | **NOT LIVE** (needs deployment) |
| Live sandbox certification | **NOT DONE** (needs partner sandbox keys). A certification tool exists and is ready. |
| Real-meter test | **NOT DONE** (**PARTNER-GATED**) |
| Legal sign-off | **NOT DONE** |
| Users, revenue | **None yet** |

**Why we say SIMULATED so often:** a simulator can be wrong about reality. A previous review found a real bug that our simulator had hidden (an invalid payment-reference format). Running the certification tool against real sandboxes is the next most valuable technical step.

---

## 7. Technical overview

### 7.1 Stack and shape

- **Backend:** Go 1.24, a modular monolith with separate API and worker processes.
- **Data:** PostgreSQL (with an in-memory store for fast tests). Both stores run the same test suite.
- **Web:** Next.js 15 on Vercel.
- **Hosting plan:** Render (API) and Supabase (PostgreSQL). **NOT LIVE.**
- **Observability:** Prometheus metrics, OpenTelemetry tracing, structured logs with no personal data.
- **Docs and contracts:** an OpenAPI document that is tested against the real routes so they cannot drift apart.

### 7.2 Money is recorded like a bank would

- Every money movement is a **double-entry ledger posting**. The database itself rejects unbalanced entries and forbids editing or deleting history.
- A **transactional outbox** makes sure events (notifications, receipts) are produced exactly with the state change that caused them, and delivered at least once.
- A **reconciliation engine** compares what we expect from the payment company and the vending provider against what actually arrived, and routes differences to a two-person adjustment process.

### 7.3 The twelve rules the code must never break

We call these invariants, and tests must prove each one.

1. No vending until payment is verified on the server and the amount matches the quote exactly.
2. A timeout is UNKNOWN, never FAILED.
3. "Accepted" by a remote system is not "delivered."
4. Refund only after a definite vend failure.
5. Every money movement is a balanced, idempotent ledger entry.
6. No tokens, meter numbers, phone numbers or emails in logs or URLs.
7. No double charge, double vend, double credit, double refund or double send.
8. The vending provider's request ID is stored when the vend starts, and reused.
9. Household roles never grant meter management rights.
10. Self-registration grants at most purchase rights.
11. A prepaid purchase is never marked complete without a token.
12. Saved cards belong only to the person who paid with them.

### 7.4 Security and privacy

- Meter numbers and tokens are **encrypted at rest**; lookups use keyed hashes. Tokens are visible only to the purchaser.
- **Passkeys** (WebAuthn) with user verification; sensitive actions need a fresh **step-up**; sessions are bound to the network they started on.
- **Rate limits** (shared across servers), **risk rules** (velocity, card testing, first-purchase cap, anomaly detection), a deny-list and an audit log of every operator action.
- **Webhooks** from outside services are signature-verified.
- **Two-person rule** for ledger adjustments.
- A **security review** of the latest code found and fixed several issues, each with a test that fails without the fix.

### 7.5 Quality evidence

- About 540 automated tests, run with the Go race detector, against both the in-memory and PostgreSQL stores. CI fails if the PostgreSQL tests are skipped.
- Fault-injection tests (crash mid-purchase, lost responses, duplicates) and concurrency tests.
- Operational tooling: an integrity checker, an encryption-key rotation tool, a restore-drill script, monitoring alert rules and runbooks.

### 7.6 How remote credit connects to a partner

Meterly defines a small, signed HTTP contract (full detail in `03_INTEGRATION_SPEC`). A partner puts a thin gateway in front of their own meter system. The gateway answers three questions: "Can this meter receive remote credit?", "Load this credit," and "What is the status of this load?" The partner also calls us back when the meter confirms.

**We deliberately do not guess at any manufacturer's or DisCo's internal API.** Where documents exist, we will write a translator. Until then we ask partners to implement our contract or give us their docs.

---

## 8. Regulation, legal and compliance (non-technical)

| Topic | Our position | Status |
|---|---|---|
| What Meterly is | Software. Not a DisCo, not a meter asset provider, not a licensed payment company. | ASSUMPTION: needs a lawyer's confirmation |
| Card payments | Collected by a CBN-licensed payment company (Paystack). We never hold card numbers. | By design |
| Vending | Through a licensed aggregator (VTpass), later possibly a DisCo vend API. | By design |
| Electricity regulation | NERC and state regulators (for example LASERC in Lagos). Open question: are we a collection service provider? | OPEN: counsel |
| Holding money (pots, wallets, partner float) | Could trigger payment-services rules. These features are off and gated. | OPEN: counsel |
| Data protection | NDPA 2023: lawful basis, retention, data-subject rights, DPIA question. | Partly built; rights tooling NOT BUILT |
| USSD and WhatsApp | Need telecom (NCC) and Meta approvals. | Off |
| Marketing | We will **not** say "no token" until remote delivery is proven on a real meter. | Policy |

The draft legal pack and the list of questions for counsel are in the repository.

---

## 9. Market and users

> No market sizes are quoted here because we have not verified any. Please treat this section as a set of hypotheses.

### 9.1 Who we think we serve

| Segment | Why they care | Our confidence |
|---|---|---|
| **Diaspora paying for family** | They already do this manually, have money, and can't be present | ASSUMPTION: high |
| **Landlords and estate managers** | Many meters, tenant chasing, cash handling | ASSUMPTION: high |
| **Households with smart meters** | Get true "no keypad" benefit | ASSUMPTION: depends on partner coverage |
| **Small businesses** | Cannot afford to run out of power | ASSUMPTION: medium |
| **Caregivers and adult children** | Top up a parent's meter remotely | ASSUMPTION: medium |

### 9.2 The starting wedge (proposed)

One city (Lagos), one DisCo area, and one customer type. Our current preference is to prove the experience on a **small number of connected meters** in a partner estate or DisCo cohort, and to use token sales for everyone else.

### 9.3 What we must validate

- How often do people actually run out and how much does it hurt?
- Would diaspora senders pay a visible fee?
- Do landlords want to centralise purchasing?
- How many meters in our target area can really accept remote credit?

---

## 10. Business model and unit economics

> These figures come from our own planning notes and are **estimates**, not audited numbers. Please check the arithmetic and the logic.

### 10.1 The honest unit economics of a token sale

On a ₦5,000 purchase:

| Item | Approx. |
|---|---|
| Payment processing cost | about -₦175 |
| Vending commission | about +₦75 |
| **Net before any fee** | **about -₦100** |

At 4,000 buyers making two purchases a month, that is roughly **-₦800,000 per month** unless we charge a convenience fee, negotiate better rates, or treat it as acquisition cost. **A pure token app loses money.** That is exactly why the differentiators matter.

### 10.2 Where revenue can come from

| Stream | Notes | Status |
|---|---|---|
| Convenience fee on purchases (about ₦100 to ₦150) | Competes with free options from banks and wallets | ASSUMPTION |
| Landlord and estate subscriptions | Per-property or per-unit pricing | Not built as billing |
| Partner API fees (fintechs, estates, aggregators) | Long-term B2B asset | Planned |
| Per-vend revenue share with meter operators for remote credit | Needs partner agreement | PARTNER-GATED |
| AutoPower | Retention more than direct revenue | Off |

### 10.3 Costs

Our bootstrap budget estimates:

| Goal | Lean estimate |
|---|---|
| Go live with real payments and tokens | about ₦1.5 to 2.5 million |
| Reach about 10,000 registered users | about ₦12 to 18 million |
| 10,000 people who have actually bought power | about ₦25 to 40 million |

Working capital for the vending wallet (about ₦2 to 5 million) is locked, not spent. No fee for a partner integration is assumed; it could be zero for a pilot.

---

## 11. Competition and differentiation

### 11.1 Who else sells prepaid electricity

Banks and wallets (for example OPay, PalmPay and Moniepoint), bill-payment aggregators (for example VTpass and BuyPower), DisCo apps and channels, and meter-company apps. *Names are given as examples; we have not audited their current features.*

### 11.2 Where they are weak (our hypothesis)

- They sell the token but do **not remove the keypad step.**
- Buying for someone else is possible but clumsy.
- Few handle landlords with many units.
- Few offer shareable payment links or shared funding.

### 11.3 Our differentiation, in order of strength

1. **Remote credit** where partners allow it (the real moat if we get it).
2. **Buy-for-others experience** (Pay-for-Me, diaspora, households).
3. **Landlord and estate tooling.**
4. **Trust and honest statuses** (nothing is called delivered unless the meter says so).

### 11.4 Threats

A DisCo, meter maker or large wallet could build the same thing. Our response is speed, partnerships and focus on buyers who are poorly served.

---

## 12. Partnership strategy

Remote credit cannot be built alone. The partners we need:

| Partner type | What we need | Difficulty |
|---|---|---|
| **Meter manufacturers and meter asset providers** (private) | An integration with their head-end system, and a few test meters | Medium |
| **DisCos** | Permission and a route into their meters and billing | Hard but valuable |
| **Government bodies and regulators** (for example NERC, NEMSA, state regulators, the Rural Electrification Agency) | Clarity on rules, pilot routes, endorsement | Slow |
| **Payment company (Paystack) and vending aggregator (VTpass)** | Production accounts and keys | Easy |
| **Estates and developers** | Pilot sites | Medium |

**Our approach to move fast:**

1. Make integration cheap: a published spec, a simulator they can run, and a test script that tells them when they pass.
2. Ask for something small first: a call and a test unit.
3. Approach several partners in parallel, expecting one or two to move.
4. Agree on a small pilot (5 to 10 meters first, then 20 to 50) with success measures set in advance.
5. Treat government and regulators as a parallel track, not a blocker.

The outreach pack in this folder includes a one-page pitch, the integration spec, a pilot proposal, a partner questionnaire and email templates.

---

## 13. Go-to-market and community

### 13.1 Principles

- **Do not market what is not proven.** No "no token" claims until a real meter has confirmed a remote credit.
- **Start narrow:** first 20 live purchases (any meter, tokens) before any advertising, then first 200 users in one area, then widen.
- **Earn trust with honesty:** show real statuses, explain delays, answer support quickly.

### 13.2 Channels (plan)

| Channel | Use |
|---|---|
| Estates and compounds | Landlord and estate managers, resident WhatsApp groups |
| Diaspora groups and communities | Sending to family |
| Referral and Pay-for-Me links | Every shared link is a product demo |
| Partner channels | Meter makers and DisCos |
| Paid ads | Only after live purchases are proven; budgeted separately |

### 13.3 Community building (plan)

- A small **founding circle** of first users, landlords and estate managers who give feedback every week.
- A **public status and changelog** so users see what is working.
- **Ambassadors** in estates, rewarded for onboarding neighbours.
- A **mentor and advisor group** (this review is the first step) with a fixed question list and a monthly check-in.
- Straight-talking education: how tokens work, how to protect yourself from token scams.

### 13.4 Support model

The founder answers support until about 10,000 paying users, using the admin tools and runbooks. One support hire is budgeted after that. We do not promise light during outages.

---

## 14. Risks and how we handle them

| Risk | Likelihood / impact | Mitigation |
|---|---|---|
| No meter partner agrees | Medium / very high | Parallel outreach, low-effort integration kit, estate sub-metering as an alternative proof |
| Token sales lose money | High / medium | Convenience fee, better rates, focus on higher-value segments |
| Simulators were wrong about real services | High / medium | Run the certification tool against live sandboxes before any pilot |
| Regulatory restrictions (collection service provider, holding funds) | Medium / high | Counsel opinion, keep fund-holding features off until cleared |
| Fraud and chargebacks | Medium / medium | Risk engine, limits, reconciliation, pilot caps |
| Operations failure at 2 a.m. | Medium / medium | Runbooks, alerts, tested restore, kill switches |
| Users blame us for outages | High / low | Clear messaging; never claim delivery without confirmation |
| Competitors copy | Medium / medium | Speed, partnerships, trust |
| Founder bandwidth | High / high | Narrow scope, outside help, this review |

---

## 15. Roadmap

| Horizon | What |
|---|---|
| **Now to 2 months** | Partner webhooks and sandbox; partner integration kit (simulator and conformance tests); partner outreach; hosted staging; certification against live sandboxes; lawyer review |
| **2 to 5 months** | Developer portal; hardening and load tests; controlled pilot (50 to 100 households, one area) |
| **After the pilot** | Translator for the first partner's meter system; second partner; wider launch; native apps; improved auto-recharge |

Exact engineering batches are in `docs/prompts/MASTER_PROMPT_BATCHES.md`.

---

## 16. What we are asking of you

We would value your help to **pressure-test**, not to approve. In particular:

1. Is the problem painful enough that people will change behaviour and pay a fee?
2. Is "remote credit as the main product, tokens as fallback" a sound promise, or should we reposition around buy-for-others first?
3. Is the partner route realistic? Who should we speak to first, and who can introduce us?
4. Are the unit economics plausible, and what pricing would you test?
5. Which regulatory questions worry you most?
6. Which customer segment would you start with?
7. What would stop you from using or recommending this?
8. What are we missing?

A set of sharper questions is in `07_REVIEWER_COVER_NOTE`.

---

## Appendix A: Glossary

| Term | Meaning |
|---|---|
| **Prepaid meter** | An electricity meter that holds a paid-in balance. |
| **STS token** | The standard 20-digit code that loads credit onto a prepaid meter. |
| **DisCo** | Electricity distribution company. |
| **MAP** | Meter asset provider: a company that supplies and maintains meters under the regulator's scheme. |
| **AMI / HES** | Advanced metering infrastructure and head-end system: the software that talks to connected meters. |
| **Smart meter** | A meter connected to a network, so it can be read and credited remotely. |
| **Vending** | Issuing electricity credit through a licensed provider. |
| **PSP** | Payment service provider (for example Paystack). |
| **NERC** | Nigerian Electricity Regulatory Commission. |
| **NDPA** | Nigeria Data Protection Act 2023. |
| **NCC** | Nigerian Communications Commission. |
| **Idempotency** | Making sure repeating a request does not repeat its effect. |
| **Ledger** | The double-entry record of all money movement. |
| **Reconciliation** | Checking our records against what the partners actually paid or charged. |

## Appendix B: Document index

| File | Purpose |
|---|---|
| `01_PROJECT_OVERVIEW` | This document |
| `02_PARTNER_ONE_PAGER` | One-page pitch for meter makers, MAPs and DisCos |
| `03_INTEGRATION_SPEC` | The remote-credit contract a partner implements |
| `04_PILOT_PROPOSAL` | A small, safe, time-boxed pilot |
| `05_PARTNER_QUESTIONNAIRE` | Questions we need partners to answer |
| `06_OUTREACH_PLAYBOOK` | Who to approach, in what order, with templates |
| `07_REVIEWER_COVER_NOTE` | A message to send with this pack, and the questions for the reviewer |

## Appendix C: Assumptions register (please challenge)

1. People will pay a small fee for a materially better experience.
2. A meaningful number of target meters can receive remote credit through partner systems.
3. Meter makers and MAPs will integrate if it is cheap and brings them customers.
4. Meterly is regulated as software plus licensed partners, not as a distributor or payment institution.
5. Diaspora senders and landlords are reachable at an acceptable acquisition cost.
6. Our simulators match reality closely enough that live certification will need only small fixes.
