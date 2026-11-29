---
title: "Partner Outreach Playbook"
subtitle: "Who to approach, in what order, and what to say"
---

# Partner outreach playbook

Goal: sign **one** pilot partner for connected meters as fast as safely possible, while keeping several conversations open.

For the DisCo and MAP letters already drafted (IE Energy Lagos, Ikeja Electric, a named MAP, VTpass, Paystack), see `docs/OUTREACH.md`. This playbook adds meter makers, estates, and government and regulatory bodies, and the tracker.

> Names of organisations below are **starting points to check**, not endorsements and not claims about what they support. Confirm each organisation's current status and contact before sending.

---

## 1. Principles

1. **Small first ask.** A 30-minute call and a test unit. Not a contract.
2. **Warm introductions beat cold emails.** Ask estates, landlords, DisCo contacts and industry bodies who they know.
3. **Parallel, not serial.** Contact 6 to 8 organisations at once. Expect one or two to engage.
4. **Make it cheap to say yes.** Send the one-pager and spec up front, and offer the simulator.
5. **Never exaggerate.** Say what is built, what is simulated and what is unproven.
6. **One owner, one tracker.** Every contact is logged with a next step and a date.
7. **Follow up** after 3 to 4 working days, then at 10 days, then change channel (phone, visit, introduction).

## 2. Target groups and order

| Wave | Who | Why | What to send |
|---|---|---|---|
| **1 (this week)** | Private meter manufacturers and MAPs that have connected meters (check, for example, Momas, Mojec, Inhemeter, Genius and others you can verify) | Fastest decisions, own the technology | One-pager, spec, questionnaire |
| **1** | Estates, developers and landlord associations with smart or sub-meters | Pilot sites, warm introductions | One-pager, pilot proposal |
| **1** | Paystack and VTpass | Sandbox keys, production accounts (needed regardless) | Account sign-up, then email |
| **2** | DisCos (Ikeja Electric / IE Energy Lagos and others) | Access to their metered base, legitimacy | See `docs/OUTREACH.md` |
| **2** | Industry and trade bodies | Introductions, credibility | One-pager |
| **3** | Government and regulators: NERC, state regulators such as LASERC, NEMSA (meter standards inspection), SON, Rural Electrification Agency | Clarity on rules, pilot routes. Slow; do not wait on them | Short intro letter, regulatory questions |
| **3** | Government-owned meter or utility entities | Large scale if they engage | Formal letter, offer a briefing |

## 3. Message templates

Fill the brackets. Keep each email under 200 words and attach only the one-pager first.

### 3.1 Private meter manufacturer or MAP

**Subject:** Remote credit for your connected meters (30-minute call?)

```
Dear [NAME],

I am [FOUNDER NAME], [ROLE] of [COMPANY LEGAL NAME]. We are building Meterly, an app where customers pay for prepaid electricity on their phone and the units appear on the meter, without typing a token.

We are not a meter maker or a DisCo. We bring the customer app, payments, licensed vending and support. We need a partner whose connected meters can receive credit remotely.

Integration is light: a small signed HTTP contract (two pages, attached), a simulator to build against, and a test script. If you prefer, share your own API under NDA and we will do the work.

Could we have 30 minutes this week? We would like to learn how your meters and head-end work and, if it fits, run a 60-day pilot on 5 to 10 meters.

Thank you,
[FOUNDER NAME] · [ROLE] · [COMPANY LEGAL NAME]
[PHONE] · [EMAIL] · [WEBSITE]
```

### 3.2 Estate, developer or landlord association

**Subject:** Letting tenants top up the meter from their phone

```
Dear [NAME],

I am [FOUNDER NAME] of [COMPANY LEGAL NAME]. We are building Meterly, which lets tenants and owners buy prepaid electricity from their phone, and lets managers see all units in one place.

We are looking for one estate or building with connected or sub-meters to run a small, supervised pilot with invited households. No cost to the estate during the pilot.

Could we meet for 20 minutes? I would also welcome introductions to meter suppliers you work with.

Thank you,
[FOUNDER NAME] · [PHONE] · [EMAIL]
```

### 3.3 Government body or regulator (short intro)

**Subject:** Introduction and request for guidance: remote prepaid credit pilot

```
Dear [TITLE / NAME],

[COMPANY LEGAL NAME] is developing Meterly, a software service that lets customers buy prepaid electricity and, where a meter operator supports it, have the credit applied to the meter remotely. We do not hold a distribution, metering or payment licence; payments go through a CBN-licensed payment company and credit is vended through licensed providers.

Before any pilot, we would like to understand:
1. Whether and how a pilot of this kind should be notified or approved.
2. Whether a company in our position needs registration, for example as a collection or vending service provider.
3. Any requirements for third-party remote credit to prepaid meters.

We would be glad to present the design and safeguards (attached) at your convenience.

Respectfully,
[FOUNDER NAME] · [ROLE] · [COMPANY LEGAL NAME] · [PHONE] · [EMAIL]
```

### 3.4 Follow-up (after 3 to 4 working days)

```
Dear [NAME],

Following up on my note of [DATE] about remote credit for connected prepaid meters. A 30-minute call is all I am asking for. If someone else on your team is the right contact, I would appreciate an introduction.

Thank you,
[FOUNDER NAME]
```

## 4. Call script (30 minutes)

1. **2 min:** who we are, what we are not.
2. **5 min:** their business and meters (section A, B of the questionnaire).
3. **8 min:** their system and how credit is loaded today (section C).
4. **5 min:** our contract and what integration would take (section D).
5. **5 min:** regulation and DisCo approvals (section E).
6. **5 min:** pilot ask and next step with a date.

End every call with: a named next step, an owner, and a date.

## 5. What to send after a positive call

1. Thank-you note within 24 hours, with the one-pager.
2. `03_INTEGRATION_SPEC` and `05_PARTNER_QUESTIONNAIRE`.
3. Proposed NDA and `04_PILOT_PROPOSAL`.
4. A date for an engineering call.

## 6. Partner tracker (copy into a spreadsheet)

| Org | Type | Wave | Contact (role only) | First sent | Replied? | Call date | Next step | Due | Status | Notes |
|---|---|---|---|---|---|---|---|---|---|---|
| | Maker / MAP / DisCo / Estate / Govt | | | | | | | | New / Talking / NDA / Integrating / Pilot / Stopped | |

Do not store personal phone numbers, passwords or secrets in the tracker.

## 7. What "good" looks like

- Week 1: 6 to 8 outreach messages sent, 2 or more calls booked.
- Week 3: at least one partner has answered the questionnaire.
- Week 6: an NDA signed with at least one partner and an engineering call held.
- Week 10: simulator and conformance test shared and integration started.
- Pilot start: a signed pilot letter and the test meters in hand.

These are targets to adjust to reality, not predictions.

## 8. Things not to do

- Do not claim "no token" in any message until a real meter has confirmed a credit.
- Do not describe Meterly as licensed for anything it is not.
- Do not share secrets, tokens or real meter numbers by email.
- Do not wait for government replies before continuing with private partners.
- Do not agree to exclusivity or fees without advice.
