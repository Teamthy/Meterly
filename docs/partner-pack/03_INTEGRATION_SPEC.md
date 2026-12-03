---
title: "Meterly Remote-Credit Gateway Contract"
subtitle: "Version 1.1 for partner review"
---

# Meterly remote-credit gateway contract (v1.1)

**Audience:** engineers at a meter manufacturer, meter asset provider or DisCo who operate a head-end system (HES / AMI).

**Purpose:** a small contract so Meterly can ask your system to load credit onto a prepaid smart meter and learn whether the meter accepted it.

**Important:** this is **Meterly's own contract**. It is not any vendor's API. You can implement it as a thin gateway in front of your system. If you would rather share your own API documentation, we will write a translator instead. Everything below matches our reference client in `internal/providers/heshttp`. A simulator and conformance tests for partners are in preparation (Section 10).

---

## 1. Overview of the flow

1. Before offering remote credit, Meterly calls **eligibility** to ask if the meter can receive it and is reachable.
2. After the customer's payment is verified and a licensed vend has produced credit, Meterly calls **credit** with the meter, amount and the STS token.
3. Your system loads the credit and reports a status.
4. When the meter confirms, you call Meterly's **confirmation webhook**. Meterly then asks **status** for the authoritative result.
5. If anything is unclear, Meterly calls **status** and never re-sends blindly.

All bodies are JSON. All requests are over HTTPS. **Every** request is signed, including `GET /credit`.

---

## 2. Authentication and signing (v1.1)

### 2.1 Secrets

- Two secrets, exchanged out of band, **at least 32 random bytes** each:
  - **Meterly → partner** (`REMOTE_HES_HMAC_OUTBOUND` on our side): you verify our requests with this.
  - **Partner → Meterly** (`REMOTE_HES_HMAC_INBOUND` on our side): we verify your webhook with this.
- Separate values **per environment** (sandbox vs production). Do not reuse the inbound secret to sign outbound requests; verification will fail.
- A 31-byte secret is rejected at process start.

### 2.2 Canonical string

HMAC-SHA256 over this exact string (LF `0x0A` between the five parts, **no** trailing newline after the body hash):

```
{METHOD}
{path}
{query}
{timestamp}
{sha256hex(body)}
```

| Part | Rule |
|---|---|
| `METHOD` | HTTP method in **uppercase** (`GET`, `POST`) |
| `path` | Request URL path with leading `/`, no query, no fragment. Examples: `/eligibility`, `/credit`, `/v1/webhooks/remote-credit` |
| `query` | Raw query string **without** `?`. Empty if there is no query. Sign the bytes you actually send. Meterly's status query is `idempotency_key=` plus standard percent-encoding (`credit%3A<uuid>`). |
| `timestamp` | Decimal Unix seconds (UTC), no leading zeros, matching the `X-Meterly-Timestamp` header |
| `sha256hex(body)` | Lowercase hex SHA-256 of the **exact** request body bytes. An empty body (GET) hashes the empty byte string (`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`) |

`X-Meterly-Signature` is the **lowercase hex HMAC-SHA256** of that canonical string, using the secret for that direction. Compare in constant time.

Unsigned requests, including an unsigned status GET, are **HTTP 401**. Changing any one of method, path, query, timestamp or body invalidates the signature.

### 2.3 Replay window

- Reject a request whose timestamp is more than **300 seconds** from the verifier's clock (**HTTP 401**).
- Reject a signature that has already been accepted inside that window (**HTTP 401**). Keep seen signatures for 300 seconds.
- Meterly stores seen inbound signatures in process memory and, when `REDIS_URL` is set, also in Redis (`meterly:hes:replay:<sig>`). **Without Redis, replay detection is per API process** (a replay can succeed on another replica). Partners should keep their own 300-second seen-signature set.

---

## 3. Idempotency

- Every credit request has an **idempotency key** of the form `credit:<transaction-uuid>`, sent in both the `Idempotency-Key` header and the body.
- The same key must **never** credit a meter twice. A repeated request returns **HTTP 409**. Meterly then issues **one** status query for that key and does **not** send a new credit.
- Keys are unique per purchase, so your records can use them as a reference.

---

## 4. Endpoints you implement

### 4.1 `POST {base}/eligibility`

Headers: `X-Meterly-Timestamp`, `X-Meterly-Signature`.

Request:

```json
{ "meter_number": "string" }
```

Response, HTTP 200:

```json
{ "eligible": true, "reachable": true }
```

| Field | Meaning |
|---|---|
| `eligible` | The meter supports remote credit and is on your system |
| `reachable` | The meter is currently communicating (optional; omit if unknown) |

Any HTTP status of 400 or above is treated as "not eligible."

### 4.2 `POST {base}/credit`

Headers: `Idempotency-Key: credit:<txn-uuid>`, `X-Meterly-Timestamp`, `X-Meterly-Signature`.

Request:

```json
{
  "transaction_id": "uuid",
  "meter_number": "string",
  "token": "20-digit STS token",
  "amount_minor": 500000,
  "currency": "NGN",
  "idempotency_key": "credit:<txn-uuid>"
}
```

- `amount_minor` is in kobo (500000 = ₦5,000).
- The `token` is a secret. Do not log it. It is the credit that was legitimately vended; your system loads it onto the meter.

Response, HTTP 200:

```json
{
  "provider_ref": "your reference",
  "status": "ACCEPTED",
  "failure_code": "",
  "at": "2026-11-29T10:15:00Z"
}
```

| `status` | Meaning |
|---|---|
| `ACCEPTED` | Your system has queued or sent the credit. **Not delivered yet.** |
| `CONFIRMED` | The **meter** acknowledged the credit. |
| `FAILED` | Definitely not credited. Include a `failure_code`. |

How Meterly reacts to the **HTTP status** of `POST /credit`:

| Your HTTP status | Meterly treats it as |
|---|---|
| 200 (with a body) | Decode `status`. ACCEPTED is in progress. CONFIRMED is delivered. FAILED is a definite rejection. |
| **400, 422** | Definite rejection (`HES_REJECTED`). No credit was applied. |
| **409** | Already seen. **One** `GET /credit` for that idempotency key. **No new credit request.** |
| **401, 403, 404, 408, 429, 5xx**, timeout, connection loss, empty or unparseable body | **UNKNOWN.** Meterly queries status. It does not re-send until you confirm `NOT_FOUND`. |

A partner misconfiguration cannot loop forever: Meterly stops automatic reconciliation after a maximum attempt count and raises an operator alert (`REMOTE_CREDIT_EXHAUSTED`).

### 4.3 `GET {base}/credit?idempotency_key=credit:<txn-uuid>`

**Signed.** Same headers as every other call. An unsigned status query is HTTP 401.

Returns the same body as `POST /credit`, with the **current** state.

If you have **no record** of the key, return HTTP 200 with `{"status":"NOT_FOUND"}` (or HTTP 404). **Only this lets Meterly send the credit again.** Never return NOT_FOUND for something that may be in flight.

---

## 5. Callback you call (confirmation webhook)

When the meter confirms (or definitively fails), call:

```
POST https://<meterly-api>/v1/webhooks/remote-credit
X-Meterly-Timestamp: <unix seconds>
X-Meterly-Signature: <hex hmac of the canonical string, inbound secret>
```

```json
{ "idempotency_key": "credit:<txn-uuid>" }
```

- Path is exactly `/v1/webhooks/remote-credit`. The previous path `/v1/webhooks/remote-credit/{provider}` returns **HTTP 404**.
- Sign with the **inbound** secret. Canonical path is `/v1/webhooks/remote-credit`; query is empty.
- The webhook is a **hint**. Meterly never trusts its body for the outcome — including a body that claims `CONFIRMED`. It always calls `GET /credit`. Delivery waits while that status is `ACCEPTED`. Delivered **only** when the status query returns `CONFIRMED`.
- Retry on failure with backoff. Delivery is at-least-once; a replayed signature inside 300 seconds is HTTP 401.

---

## 6. Status lifecycle

```
(nothing) -> ACCEPTED -> CONFIRMED
                     \-> FAILED
(nothing) -> NOT_FOUND   (no record: safe for Meterly to send)
```

Meterly marks a purchase **delivered only on CONFIRMED.** ACCEPTED means "in progress."

---

## 7. Fallback to keypad token

If remote credit **FAILED** or the partner has **no record** (`NOT_FOUND`), a Meterly operator may release the **same** single-use STS token that was vended for that purchase. Meterly does **not** request a second vend.

STS tokens are single-use per meter. A token already applied by the meter cannot credit it twice. If the meter rejected the load because the token was already used, report `FAILED` with `failure_code` **`TOKEN_USED`**. Operator fallback still shows that same token; it will not apply again.

Fallback is refused while the partner status is `ACCEPTED` (in flight) or `CONFIRMED` (credit already on the meter). Every fallback is audited and requires an operator reason.

---

## 8. Behaviours we need from you

| Situation | Expected |
|---|---|
| Meter offline or no mains supply | Return `ACCEPTED` (queued), then `CONFIRMED` when it lands, or `FAILED` with a reason. Never `CONFIRMED` early. |
| Same key sent again | HTTP 409. Never credit twice. |
| Meter number unknown | `eligible: false` |
| Credit rejected by the meter (for example token already used) | `FAILED` with `TOKEN_USED` or another code below |
| Your system is slow | Respond within about 20 seconds, or we treat it as unknown and ask for status. |
| Lost acknowledgement after you applied credit | Status query must return `CONFIRMED` (or `ACCEPTED` if still in flight). Never `NOT_FOUND`. |

---

## 9. Suggested failure codes

`UNREACHABLE`, `METER_REJECTED`, `TOKEN_USED`, `INVALID_METER`, `OUT_OF_SUPPLY`, `OTHER`. Free text is not needed. Do not include personal data.

---

## 10. What we are preparing to speed you up

These are **planned and not yet released.** An internal fake of a partner gateway already exists for our own tests (it enforces v1.1 signing, replay, and lost-ack injection); the partner-facing kit is the next engineering task.

- A **simulator** of your side: run it locally to see our requests.
- A **conformance script** that runs our scenarios against your gateway: eligible and ineligible meters, success, lost response, duplicate request, offline meter, status polling, signature failure, replayed request, and webhook delivery.
- A sandbox environment on our side to call your gateway and receive your webhook.

---

## 11. Data and security expectations

- We send the **STS token** because remote loading needs it. Treat it as a secret: encrypt at rest, do not log, restrict access, delete when no longer needed.
- We send meter numbers. Use them only to deliver the credit and support it.
- No other personal data is sent. We do not send names, phone numbers or emails.
- Both sides keep an audit trail keyed by the idempotency key.

---

## 12. Change control

Version 1.1 is the contract to implement. Remaining open items (not in this version): IP allow-listing, mutual TLS, batch eligibility, and a read-only remaining-units endpoint for auto-recharge. Breaking changes will be versioned.

---

## 13. Optional: meter reading

For auto-recharge when a meter is low, we would also like a read-only endpoint for remaining units. This is not part of v1.1 and needs a separate design with you.
