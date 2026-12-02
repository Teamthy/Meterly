# Meterly V1 Requirements — v0.1

**Version:** v0.1 (working draft) · **Date:** 2 December 2026 · **Prepared for:** Olusanya Timothy, Meterly · **Reviewer:** Marvin Percival, DUNIN7

**Total build days:** 10.8

## Business Context

Meterly lets people buy prepaid electricity in Nigeria for any meter, from anywhere. Most Nigerian homes and shops load credit by typing a 20-digit STS token into a keypad. The keypad may be outside, locked away, or in another city from the person paying. Meterly removes the relay of digits for people buying for family (including from outside Nigeria), and, where a meter operator allows it, delivers the credit to the meter remotely.

This specification covers V1: going live with real payments and token sales, a controlled 500-user first-purchase test, data-protection tooling, and the remote-credit contract and partner kit needed for a 60-day pilot. Much of the purchase engine already exists in the codebase and has been tested only against simulators. Each existing capability is stated here as a requirement so that live behaviour can be accepted against it.

## User Roles

- **Buyer:** a signed-in person who pays for electricity for their own meter or a saved meter belonging to someone else. Self-registration grants Buyer rights only.
- **Diaspora Buyer:** a Buyer whose first payment card was issued outside Nigeria. Same rights as Buyer; tracked separately for reporting.
- **Recipient:** a person whose meter receives credit bought by a Buyer. Holds no account and takes no action in V1 beyond receiving a token by SMS.
- **Household Member:** a person added to a Buyer's household. May buy for and receive tokens for household meters. Has no meter-management rights.
- **Operator:** Meterly staff who monitor purchases, resolve UNKNOWN outcomes, run reconciliation, and use the emergency pause.
- **Second Approver:** an Operator who approves a ledger adjustment raised by a different Operator.
- **Payment Provider (system):** Paystack, the CBN-licensed payment company that collects card and transfer payments.
- **Vending Provider (system):** VTpass, the licensed aggregator that issues STS tokens.
- **Pilot Partner (system):** a meter manufacturer, meter asset provider, estate or DisCo whose head-end system implements the Meterly gateway contract.

## Scope

V1 delivers: live card and bank-transfer payments through Paystack, including cards issued outside Nigeria; live STS token vending through VTpass; meter verification and quotes; purchase integrity rules (server-side payment verification, UNKNOWN outcomes, idempotency, refunds only on definite failure, crash recovery); a double-entry ledger; passkey sign-in with step-up, device-bound sessions, an identity that does not depend on an email address or phone number, and account recovery; buy-for-others through saved meters; receipts and purchase history; a 500-user first-purchase discount test with random assignment to a 20% or 40% group; daily reconciliation; data-subject export and erasure under NDPA 2023; operational controls; version 1.1 of the remote-credit gateway contract; and a partner simulator, conformance script and pilot controls for a 60-day remote-credit pilot on 5 to 50 meters.

### Integration Boundaries

| External system | In scope V1 | Out of scope V1 |
|---|---|---|
| Paystack | Card and bank-transfer collection, payment verification, webhooks, refunds, settlement reports | Stored-value wallets, payouts to third parties |
| VTpass | Meter verification, token vending, vend status query, commission reports | Direct DisCo vend APIs |
| Pilot Partner head-end | Meterly gateway contract v1.1 (eligibility, credit, status, confirmation webhook) | Translators for any specific vendor's internal API |
| SMS provider | Token and status messages to Buyers and Recipients | Marketing campaigns |
| Email provider | Receipts and account notices | Newsletters |
| WhatsApp, USSD | None | All use (pending NCC and Meta approvals) |
| FORAY | None | Proof records for purchase steps (open for discussion) |
| Stele ID | None | Sign-in and recovery substrate (open for discussion) |

## Exclusions

- No native iOS or Android apps; V1 is the responsive web app only.
- No Pay-for-Me links; the feature is switched off for V1.
- No Split the Meter shared funding pots.
- No Landlord Power Desk.
- No Meterly Offline (USSD or WhatsApp purchasing).
- No AutoPower scheduled or low-balance recharge.
- No stored-value wallet or holding of customer funds beyond in-flight purchases.
- No partner API platform or developer portal for fintechs or estates.
- No translator for any specific meter vendor's head-end API.
- No meter reading endpoint for remaining units.
- No chance-based promotions (spin-to-win, prize draws, lotteries).
- No public "no token" or "no keypad" marketing claim until a real meter has confirmed a remote credit and the pilot success measures are met.
- No paid advertising during the discount test.
- No service outside Lagos for the pilot.
- No FORAY anchoring or Stele ID integration in V1 (listed for discussion, not committed).

## Glossary

- **STS token:** the 20-digit Standard Transfer Specification code that loads credit onto a prepaid meter. Each token is valid for one meter and can be applied once.
- **DisCo:** electricity distribution company.
- **MAP:** meter asset provider under the regulator's metering scheme.
- **Head-end system (HES):** the operator software that communicates with connected meters.
- **Purchase:** one Buyer payment for one meter, from quote to final status.
- **Payment status:** whether Meterly has verified receipt of the Buyer's money.
- **Vending status:** whether the Vending Provider has issued the token.
- **Delivery status:** whether the credit is on the meter. For token purchases, delivery is the token being shown to the Buyer. For remote purchases, delivery is a CONFIRMED status from the Pilot Partner.
- **UNKNOWN:** an outcome Meterly cannot determine because a provider timed out, lost the connection, or returned an unreadable reply. Never treated as FAILED.
- **Definite failure:** a provider reply that states the action did not happen, using one of the codes named in this specification.
- **Idempotency key:** a value unique to one purchase that makes a repeated request have no further effect.
- **Saved meter:** a meter number stored on a Buyer's account for repeat purchases.
- **Step-up:** a fresh passkey verification required before a sensitive action.
- **Test cohort:** the first 500 accounts eligible for the first-purchase discount.
- **Second full-price purchase:** a Buyer's second completed purchase, paid at the full quote including the convenience fee.
- **Operator check:** an Operator's recorded confirmation, from the Pilot Partner's status reply, that a remote credit was not applied.

## Assumptions

- Meterly is registered as a Nigerian company before Cycle 1 begins, and Paystack and VTpass production accounts can be opened in its name.
- Paystack accepts cards issued outside Nigeria on Meterly's account.
- VTpass sandbox and production behave as described in VTpass documentation; differences found in certification are fixed inside Cycle 1.
- Counsel confirms before the discount test that a promotional discount funded by Meterly is permitted, and whether FCCPC sales-promotion registration is required.
- Counsel confirms whether Meterly needs registration as a collection or vending service provider before public launch.
- At least one Pilot Partner can push an STS token bought through VTpass onto its meters. If not, Phase 4 is re-scoped.
- The founder is the Operator and handles support for the discount test.

## Constraints

- Delivery follows the DUNIN7 cycle model and DUNIN7 coding and implementation criteria.
- Existing stack is retained (see Tech Stack); no rewrite.
- Lean budget: go-live about ₦1.5 to 2.5 million; discount test promotional cost capped at ₦800,000 for 500 users.
- Vending wallet working capital of ₦2 to 5 million is held, not spent.
- All money is handled by licensed partners; Meterly never stores card numbers.
- The discount test starts only after 20 live token purchases complete with zero reconciliation differences.

## Non-Functional Requirements

### Performance
- From verified payment to token shown to the Buyer: 95th percentile within 30 seconds, with 20 purchases in progress at once.
- API read endpoints: 95th percentile response within 500 milliseconds at 50 concurrent users.
- Meter verification reply shown to the Buyer within 5 seconds at the 95th percentile, excluding Vending Provider outages.

### Security
- All traffic over TLS 1.2 or higher.
- Meter numbers and tokens encrypted at rest with AES-256-GCM; lookups use keyed HMAC-SHA256 hashes.
- Passkeys (WebAuthn) with user verification required; no passwords.
- Partner and provider webhooks verified with HMAC-SHA256 and constant-time comparison.
- No tokens, meter numbers, phone numbers or email addresses in logs or URLs.

### Scalability
- The test configuration supports 500 accounts and 3,000 purchases per month with no change to infrastructure.

### Availability
- Purchase API available 99.5% per calendar month, excluding announced maintenance of no more than 4 hours per month.
- Emergency pause takes effect within 1 minute.

### Backup and Recovery
- Database backed up at least every 15 minutes (RPO 15 minutes); daily full backups retained 30 days.
- Full restore to a working service within 4 hours (RTO 4 hours).
- Ledger records retained for 6 years.

## Tech Stack

- **Backend:** Go 1.24, modular monolith with separate API and worker processes
- **Database:** PostgreSQL (Supabase), with an in-memory store for tests
- **Web:** Next.js 15 on Vercel
- **API hosting:** Render
- **Payments:** Paystack
- **Vending:** VTpass
- **Sign-in:** OIDC with WebAuthn passkeys
- **Observability:** Prometheus metrics, OpenTelemetry tracing, structured logs with no personal data
- **API contract:** OpenAPI document tested against the live routes

## Phase 1: Go-Live Foundations (Cycles 1-2)

### Cycle 1: Live Payments and Vending (1.0 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-001 | The web app footer and every receipt show the registered company name and company registration number. | 0.1 | None | Footer and a generated receipt each show the registered company name and registration number exactly as on the registration certificate. |
| REQ-002 | The certification tool runs the payment scenarios against Paystack test mode and records a pass or fail for each. | 0.2 | None | Report lists pass for: card success, card decline, bank transfer success, webhook with valid signature accepted, webhook with invalid signature rejected with HTTP 401. |
| REQ-003 | The certification tool runs the vending scenarios against VTpass sandbox and records a pass or fail for each. | 0.2 | None | Report lists pass for: meter verification, vend success, vend definite failure, status query, timeout followed by status query with no second vend. |
| REQ-004 | Production provider keys are read only from environment variables held in the hosting secret store. | 0.1 | None | A repository scan finds zero Paystack or VTpass key strings; the API starts in production with keys supplied only through environment variables. |
| REQ-005 | The system alerts the Operator when the VTpass wallet balance falls below ₦500,000. | 0.1 | REQ-003 | With the balance set below ₦500,000 in sandbox, an alert reaches the Operator within 5 minutes. |
| REQ-006 | A Buyer can pay with a card issued outside Nigeria, and the quote shows the total in naira including the fee. | 0.2 | REQ-002 | A non-Nigerian test card completes a purchase in Paystack test mode; the quote screen shows the naira total and the fee as separate lines. |
| REQ-007 | Public sign-up stays closed until 20 live purchases have a token shown and zero unexplained reconciliation differences. | 0.1 | REQ-002, REQ-003 | With 19 qualifying purchases, the sign-up page returns HTTP 403; after the 20th qualifying purchase and a zero-difference reconciliation, it returns HTTP 200. |

**Cycle 1 total: 1.0 build days | 7 requirements (REQ-001 – REQ-007)**

### Cycle 2: Purchase Integrity and Recovery (1.6 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-008 | Before quoting, the system verifies the meter with the Vending Provider and shows the account name and DisCo. | 0.1 | REQ-003 | For a valid sandbox meter, the account name and DisCo appear before the quote; for an invalid meter, the text "We could not find this meter. Check the number and try again." appears and no quote is shown. |
| REQ-009 | The quote shows estimated units, the convenience fee and the total, and expires 10 minutes after it is shown. | 0.1 | REQ-008 | Quote screen shows three labelled lines; payment attempted 10 minutes and 1 second after display is refused with the text "This quote has expired. Please get a new quote." |
| REQ-010 | No vend request is sent until the server has verified the payment with the Payment Provider and the amount equals the quote exactly. | 0.2 | REQ-002, REQ-009 | Test with a forged client-side success shows zero vend requests; test with a verified payment of the exact amount shows one vend request. |
| REQ-011 | A provider timeout, lost connection or unreadable reply sets the vending status to UNKNOWN and triggers a status query before any retry. | 0.2 | REQ-003 | Fault-injection test with a lost reply shows status UNKNOWN, one status query, and no second vend request when the provider reports the vend exists. |
| REQ-012 | Each purchase carries one idempotency key, and a repeated request with the same key has no further effect. | 0.1 | None | Sending the same purchase request twice results in one payment record, one vend request and one ledger posting. |
| REQ-013 | A refund is started only after a definite vend failure, within 15 minutes of that failure being recorded. | 0.2 | REQ-011 | Definite failure in sandbox produces one refund request within 15 minutes; an UNKNOWN outcome produces zero refund requests. |
| REQ-014 | A payment whose amount differs from the quote is held for Operator review and no vend is requested. | 0.1 | REQ-010 | Payment of ₦4,999 against a ₦5,000 quote shows status "Held for review" on the Operator screen and zero vend requests. |
| REQ-015 | After a server crash, the recovery process resumes each in-flight purchase from its last saved step. | 0.2 | REQ-011, REQ-012 | Killing the worker mid-purchase and restarting it completes the purchase within 5 minutes with no duplicate payment, vend or ledger posting. |
| REQ-016 | The Buyer sees payment, vending and delivery status as three separate labelled items on the purchase screen. | 0.1 | REQ-010 | For a purchase with payment verified and vend pending, the screen shows "Payment: confirmed", "Token: being issued" and "Delivery: waiting". |
| REQ-017 | Every money movement is recorded as a balanced double-entry ledger posting that cannot be edited or deleted. | 0.2 | None | Database rejects an unbalanced posting; UPDATE and DELETE on posted entries are rejected by the database. |
| REQ-018 | A token purchase is never marked complete without a token recorded against it. | 0.1 | REQ-016 | Test forcing a vend success reply with an empty token leaves the purchase in UNKNOWN and raises an Operator alert. |

**Cycle 2 total: 1.6 build days | 11 requirements (REQ-008 – REQ-018)**

## Phase 2: Customer Experience (Cycles 3-4)

### Cycle 3: Sign-In and Accounts (1.7 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-019 | Buyers sign in with a passkey that requires user verification by fingerprint, face or device PIN. | 0.2 | None | Sign-in with a passkey and user verification succeeds; a WebAuthn assertion with the user-verified flag unset is rejected. |
| REQ-020 | Adding a card, adding a saved meter, viewing a past token and changing contact details each require a passkey verification made within the previous 5 minutes. | 0.2 | REQ-019 | Each of the four actions is refused when the last verification is 5 minutes and 1 second old and allowed after a fresh verification. |
| REQ-021 | A session is bound to a key held on the device that started it, and is rejected when presented without that key. | 0.2 | REQ-019 | A session copied to a second browser is rejected with HTTP 401; the original device continues after switching between Wi-Fi and mobile data. |
| REQ-022 | Each account is identified by a random internal identifier; phone number and email are stored only as contact channels and can be changed without changing the account identifier. | 0.2 | REQ-019 | Changing a Buyer's email and phone leaves the account identifier, purchase history and saved meters unchanged. |
| REQ-023 | A Buyer who has lost every passkey can recover the account with the recovery code shown once at registration plus a one-time code sent to a stored contact channel. | 0.3 | REQ-022 | Recovery with both codes registers a new passkey and issues a new recovery code; recovery with either code alone is refused; the old recovery code no longer works. |
| REQ-024 | After a Buyer's first completed purchase, the app asks the Buyer to register a second passkey on another device. | 0.1 | REQ-019 | After the first completed purchase, the prompt "Add a second device so you can still sign in if you lose this one" appears once. |
| REQ-025 | Self-registration grants purchase rights only. | 0.1 | REQ-019 | A newly self-registered account receives HTTP 403 on every Operator and meter-management endpoint. |
| REQ-026 | Household Member roles never grant meter-management rights. | 0.1 | REQ-025 | A Household Member receives HTTP 403 when trying to add, remove or rename a household meter. |
| REQ-027 | A saved card can be used only by the account that saved it. | 0.1 | REQ-020 | A Household Member attempting to pay with the Buyer's saved card receives HTTP 403. |
| REQ-028 | Sign-in, recovery and purchase screens conform to WCAG 2.1 level AA. | 0.2 | REQ-019 | An automated WCAG 2.1 AA audit of the three screens reports zero failures. |

**Cycle 3 total: 1.7 build days | 10 requirements (REQ-019 – REQ-028)**

### Cycle 4: Buy-for-Others and Receipts (1.0 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-029 | A Buyer can save meters to the account up to a configurable limit, set to 3 for the discount test. | 0.1 | REQ-020 | With the limit at 3, saving a fourth meter is refused with the text "You can save up to 3 meters during this test." |
| REQ-030 | A Buyer can buy credit for a saved meter that belongs to another person. | 0.1 | REQ-029, REQ-010 | Purchase for a saved meter registered to a different account name completes and the token is shown to the Buyer. |
| REQ-031 | When the Buyer records a Recipient phone number with the Recipient's consent, the token is also sent to the Recipient by SMS. | 0.2 | REQ-030 | With consent recorded, the Recipient's test phone receives one SMS containing the token; with no consent, zero SMS messages are sent to the Recipient. |
| REQ-032 | Each completed purchase produces a receipt and appears in purchase history; the receipt does not contain the token. | 0.1 | REQ-018 | The receipt shows date, meter (last 4 digits only), amount, fee and status; a search of the receipt text finds no token digits. |
| REQ-033 | A token is visible only to the Buyer who paid for it, after step-up. | 0.1 | REQ-020, REQ-032 | A Household Member requesting the token receives HTTP 403; the Buyer sees it only after a passkey verification within 5 minutes. |
| REQ-034 | The account records whether the Buyer's first payment card was issued outside Nigeria, for reporting as a Diaspora Buyer. | 0.1 | REQ-006 | A purchase with a non-Nigerian test card sets the Diaspora Buyer flag to true; a Nigerian test card sets it to false. |
| REQ-035 | Pay-for-Me link creation and payment routes are switched off by feature flag. | 0.1 | None | With the flag off, both routes return HTTP 404 and no link option appears in the app. |
| REQ-036 | When the payment is verified and delivery is pending, the Buyer sees a fixed waiting message. | 0.1 | REQ-016 | The screen shows the text "Your payment is confirmed and your units are waiting." |
| REQ-037 | SMS and email notifications are sent only on channels the Buyer has consented to. | 0.1 | REQ-022 | With SMS consent off, a completed purchase sends zero SMS messages and one email. |

**Cycle 4 total: 1.0 build days | 9 requirements (REQ-029 – REQ-037)**

## Phase 3: Launch Test and Operations (Cycles 5-6)

### Cycle 5: First-Purchase Discount Test (1.5 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-038 | The first-purchase offer is available to the first 500 accounts created after the 20-purchase gate opens. | 0.1 | REQ-007 | Account 500 receives an offer; account 501 receives none. |
| REQ-039 | At account creation, each test-cohort account is assigned at random to the 20% group or the 40% group, and the assignment cannot be changed. | 0.2 | REQ-038 | Across 500 simulated sign-ups, each group holds between 225 and 275 accounts; an attempt to change an assignment is rejected and logged. |
| REQ-040 | The discount applies to the first purchase only, requires a purchase of at least ₦5,000, and is capped at ₦1,000 for the 20% group and ₦2,000 for the 40% group. | 0.2 | REQ-039, REQ-009 | A ₦5,000 purchase in the 40% group is charged ₦3,000 plus fee; a ₦20,000 purchase in the 40% group is discounted by ₦2,000; a ₦4,000 purchase receives no discount; a second purchase receives no discount. |
| REQ-041 | A meter number can receive the first-purchase discount once, whichever account pays. | 0.1 | REQ-040 | A second account's first purchase for an already-discounted meter is charged the full price. |
| REQ-042 | A payment card can be used for the first-purchase discount once. | 0.1 | REQ-040 | A second account's first purchase with an already-used card is charged the full price. |
| REQ-043 | The offer expires 30 days after the account is created. | 0.1 | REQ-040 | A first purchase made 30 days and 1 minute after account creation is charged the full price. |
| REQ-044 | Each Buyer sees only the wording of their own group's offer. | 0.1 | REQ-039 | A 40% group Buyer sees "40% off your first top-up, up to ₦2,000"; a 20% group Buyer sees "20% off your first top-up, up to ₦1,000"; neither text appears for the other group. |
| REQ-045 | The ledger records each discount as a separate promotional-expense posting, and the Vending Provider is paid the full vend amount. | 0.2 | REQ-017, REQ-040 | For a discounted ₦5,000 purchase, the ledger shows a ₦5,000 vend cost, the Buyer payment, and a promotional-expense posting equal to the discount, all balanced. |
| REQ-046 | The system produces a cohort report at day 30 and day 60 for each group, split by Diaspora Buyer and local Buyer. | 0.3 | REQ-039, REQ-034 | The report lists, for each of the four subgroups: second full-price purchase rate, average purchase size, count of purchases for saved meters of other people, and support requests per account. |
| REQ-047 | The Operator can switch the offer off, after which no new discounts are applied. | 0.1 | REQ-040 | One minute after the switch is turned off, a first purchase by a test-cohort account is charged the full price. |

**Cycle 5 total: 1.5 build days | 10 requirements (REQ-038 – REQ-047)**

### Cycle 6: Operations, Reconciliation and Data Protection (1.4 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-048 | Each day, the system compares its records with Paystack settlement and VTpass vend reports and lists every difference for Operator review. | 0.2 | REQ-017 | A seeded mismatch of ₦100 appears in the next daily difference list with the purchase reference and both amounts. |
| REQ-049 | A ledger adjustment takes effect only after a Second Approver approves it. | 0.1 | REQ-017 | An adjustment raised by Operator A stays pending until Operator B approves; approval by Operator A is rejected. |
| REQ-050 | A Buyer can request an export of their personal data, delivered as a machine-readable file. | 0.2 | REQ-022 | Within 1 hour of the request, the Buyer can download a JSON file containing account details, contact channels, saved meters and purchase history. |
| REQ-051 | A Buyer can request erasure; personal data is removed and ledger entries keep only a pseudonymous identifier. | 0.2 | REQ-050 | After erasure, a search for the Buyer's email, phone and meter numbers returns zero results; ledger postings remain balanced and reference the pseudonymous identifier. |
| REQ-052 | Contact details of closed accounts are deleted 24 months after closure. | 0.1 | REQ-051 | A test account closed 24 months and 1 day earlier has no email or phone stored after the nightly retention job. |
| REQ-053 | Every Operator action is written to an audit log that Operators cannot edit or delete. | 0.1 | None | Each Operator action creates one log entry with Operator, action, time and purchase reference; edit and delete attempts are rejected. |
| REQ-054 | The emergency pause stops all new purchases. | 0.1 | None | Within 1 minute of the pause, a new purchase attempt shows "Purchases are paused. Please try again later." and in-flight purchases continue to completion. |
| REQ-055 | Any purchase in UNKNOWN for more than 1 hour raises an Operator alert. | 0.1 | REQ-011 | A purchase held in UNKNOWN for 61 minutes produces one alert to the Operator. |
| REQ-056 | An automated test confirms that logs contain no tokens, meter numbers, phone numbers or email addresses. | 0.1 | None | The test runs on every build and fails the build if any of the four data types appears in captured logs from a full purchase run. |
| REQ-057 | A restore drill rebuilds the database from backup in staging and runs the integrity checker. | 0.2 | REQ-017 | The drill completes within 4 hours and the integrity checker reports zero unbalanced postings and zero orphaned purchases. |

**Cycle 6 total: 1.4 build days | 10 requirements (REQ-048 – REQ-057)**

## Phase 4: Remote Credit (Cycles 7-8)

### Cycle 7: Gateway Contract v1.1 (1.4 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-058 | Every gateway request in both directions, including the status query, carries an HMAC-SHA256 signature over method, path, query string, timestamp and body. | 0.2 | None | An unsigned status query is rejected with HTTP 401; changing any one of the five signed parts makes verification fail. |
| REQ-059 | Gateway requests carry a timestamp, and requests more than 300 seconds old or reusing a signature already seen inside that window are rejected. | 0.2 | REQ-058 | A request 301 seconds old is rejected with HTTP 401; a replayed request within 300 seconds is rejected with HTTP 401. |
| REQ-060 | Gateway secrets are at least 32 random bytes, with separate secrets for each direction and each environment. | 0.1 | REQ-058 | Configuration with a 31-byte secret fails to start; using the inbound secret to sign an outbound request fails verification. |
| REQ-061 | Only HTTP 400 and HTTP 422 replies to a credit request count as a definite rejection; every other non-success reply, including 408 and 429, sets delivery to UNKNOWN. | 0.2 | REQ-011 | A 422 reply records a definite rejection; 408, 429, 500 and 503 replies each record UNKNOWN and trigger a status query. |
| REQ-062 | An HTTP 409 reply to a credit request triggers a status query for that idempotency key. | 0.1 | REQ-061 | A 409 reply produces one status query and zero new credit requests. |
| REQ-063 | The confirmation webhook is treated as a prompt only; the outcome is taken from the status query. | 0.1 | REQ-058 | A webhook claiming CONFIRMED while the status query returns ACCEPTED leaves delivery as waiting. |
| REQ-064 | A remote purchase is marked delivered only when the status query returns CONFIRMED. | 0.1 | REQ-063 | ACCEPTED leaves the purchase in waiting; CONFIRMED marks it delivered. |
| REQ-065 | When an Operator check records that the Pilot Partner status is FAILED or NOT_FOUND, the Buyer is shown the same STS token for keypad entry. | 0.2 | REQ-064 | After the Operator check is recorded, the Buyer sees the token issued for that purchase; no second vend is requested. |
| REQ-066 | The published gateway contract v1.1 states that the fallback token is the same single-use STS token, so a meter cannot apply the credit twice. | 0.1 | REQ-065 | The contract document version 1.1 contains a section on fallback that names the single-use token rule and the TOKEN_USED failure code. |
| REQ-067 | The partner confirmation webhook path contains no internal component names. | 0.1 | REQ-063 | The webhook is served at /v1/webhooks/remote-credit and the previous path returns HTTP 404. |

**Cycle 7 total: 1.4 build days | 10 requirements (REQ-058 – REQ-067)**

### Cycle 8: Partner Kit and Pilot Controls (1.2 build days)

| ID | Description | Estimate | Dependencies | Acceptance Criteria |
|---|---|---|---|---|
| REQ-068 | A partner can run a local simulator of the Meterly side with one command. | 0.2 | REQ-058 | On a clean machine with Docker installed, one documented command starts the simulator and it sends a signed eligibility request to a configured gateway URL. |
| REQ-069 | A conformance script runs the gateway scenarios against a partner gateway and reports pass or fail for each. | 0.3 | REQ-068, REQ-061 | The report lists results for: eligible meter, ineligible meter, credit success, lost response, duplicate request, offline meter, status polling, signature failure, replayed request and webhook delivery. |
| REQ-070 | A Meterly sandbox environment can call a partner gateway and receive the partner's webhooks. | 0.2 | REQ-058 | A partner test gateway receives a signed credit request from the sandbox, and the sandbox logs receipt of the partner's signed webhook. |
| REQ-071 | Remote delivery is offered only to meters, users and DisCos on the pilot allow-list. | 0.1 | REQ-064 | A meter not on the allow-list receives a token purchase; a listed meter for a listed user receives a remote purchase. |
| REQ-072 | Pilot purchases are capped at ₦20,000 per purchase and ₦50,000 per meter per day. | 0.1 | REQ-071 | A ₦20,001 pilot purchase is refused; a third ₦20,000 purchase for one meter on one day is refused. |
| REQ-073 | The system produces a weekly pilot report against the agreed success measures. | 0.2 | REQ-071 | The report lists: remote delivery success rate, median minutes from payment to CONFIRMED, purchases credited twice, payments unresolved after 24 hours, and percentage of UNKNOWN outcomes resolved within 1 hour. |
| REQ-074 | The pilot success rate is computed only after at least 200 eligible pilot purchases. | 0.1 | REQ-073 | With 199 eligible purchases, the report shows "Not enough purchases yet (199 of 200)"; with 200, it shows the success rate. |

**Cycle 8 total: 1.2 build days | 7 requirements (REQ-068 – REQ-074)**
