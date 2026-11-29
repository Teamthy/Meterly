---
title: "Meterly Remote-Credit Gateway Contract"
subtitle: "Version 1.0 draft for partner review"
---

# Meterly remote-credit gateway contract (v1.0 draft)

**Audience:** engineers at a meter manufacturer, meter asset provider or DisCo who operate a head-end system (HES / AMI).

**Purpose:** a small contract so Meterly can ask your system to load credit onto a prepaid smart meter and learn whether the meter accepted it.

**Important:** this is **Meterly's own contract**. It is not any vendor's API. You can implement it as a thin gateway in front of your system. If you would rather share your own API documentation, we will write a translator instead. Everything below matches our reference client in the repository. A simulator and conformance tests for partners are in preparation (Section 9).

---

## 1. Overview of the flow

1. Before offering remote credit, Meterly calls **eligibility** to ask if the meter can receive it and is reachable.
2. After the customer's payment is verified and a licensed vend has produced credit, Meterly calls **credit** with the meter, amount and the STS token.
3. Your system loads the credit and reports a status.
4. When the meter confirms, you call Meterly's **confirmation webhook**. Meterly then asks **status** for the authoritative result.
5. If anything is unclear, Meterly calls **status** and never re-sends blindly.

All bodies are JSON. All requests are over HTTPS.

## 2. Authentication and signing

- Shared secret, at least 16 characters, exchanged out of band. A 32-byte random value is recommended.
- Every request **with a body** carries `X-Meterly-Signature`: the **lowercase hex HMAC-SHA256** of the **raw request body bytes**, using the shared secret.
- You sign your **webhook** requests to us the same way, with the same header name.
- Compare signatures in constant time. Reject any request whose signature does not match.
- Open items for joint design (not yet in v1.0): a timestamp header with a replay window, IP allow-listing, mutual TLS, and separate secrets per environment.

## 3. Idempotency

- Every credit request has an **idempotency key** of the form `credit:<transaction-uuid>`, sent in both the `Idempotency-Key` header and the body.
- The same key must **never** credit a meter twice. A repeated request returns the original outcome.
- Keys are unique per purchase, so your records can use them as a reference.

## 4. Endpoints you implement

### 4.1 `POST {base}/eligibility`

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

Headers: `Idempotency-Key: credit:<txn-uuid>`, `X-Meterly-Signature`.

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

How Meterly reacts:

| Your response | Meterly treats it as |
|---|---|
| HTTP 4xx | A definite rejection (`HES_REJECTED`). No credit was applied. |
| HTTP 409 | "Already seen." Meterly asks for the status of this key. |
| HTTP 5xx, timeout, connection loss, empty or unparseable body | **Unknown.** Meterly asks for status. It does not re-send. |

### 4.3 `GET {base}/credit?idempotency_key=credit:<txn-uuid>`

Returns the same body as `POST /credit`, with the **current** state.

If you have **no record** of the key, return HTTP 404 (or `{"status":"NOT_FOUND"}`). **Only this lets Meterly send the credit again.** Never return NOT_FOUND for something that may be in flight.

## 5. Callback you call (confirmation webhook)

When the meter confirms (or definitively fails), call:

```
POST https://<meterly-api>/v1/webhooks/remote-credit/heshttp
X-Meterly-Signature: <hex hmac of body>
```

```json
{ "idempotency_key": "credit:<txn-uuid>" }
```

- The webhook is a **hint**. Meterly never trusts its body for the outcome. It always calls `GET /credit` to learn the result.
- Retry on failure with backoff. Delivery is at-least-once and safe to repeat.

## 6. Status lifecycle

```
(nothing) -> ACCEPTED -> CONFIRMED
                     \-> FAILED
(nothing) -> NOT_FOUND   (no record: safe for Meterly to send)
```

Meterly marks a purchase **delivered only on CONFIRMED.** ACCEPTED means "in progress."

## 7. Behaviours we need from you

| Situation | Expected |
|---|---|
| Meter offline or no mains supply | Return `ACCEPTED` (queued), then `CONFIRMED` when it lands, or `FAILED` with a reason. Never `CONFIRMED` early. |
| Same key sent again | Return the existing result. Never credit twice. |
| Meter number unknown | `eligible: false` |
| Credit rejected by the meter (for example token already used) | `FAILED` with `failure_code` |
| Your system is slow | Respond within about 20 seconds, or we treat it as unknown and ask for status. |

## 8. Suggested failure codes

`UNREACHABLE`, `METER_REJECTED`, `TOKEN_USED`, `INVALID_METER`, `OUT_OF_SUPPLY`, `OTHER`. Free text is not needed. Do not include personal data.

## 9. What we are preparing to speed you up

These are **planned and not yet released.** An internal fake of a partner gateway already exists for our own tests; the partner-facing kit is the next engineering task.

- A **simulator** of your side: run it locally to see our requests.
- A **conformance script** that runs our scenarios against your gateway: eligible and ineligible meters, success, lost response, duplicate request, offline meter, status polling, signature failure, and webhook delivery.
- A sandbox environment on our side to call your gateway and receive your webhook.

## 10. Data and security expectations

- We send the **STS token** because remote loading needs it. Treat it as a secret: encrypt at rest, do not log, restrict access, delete when no longer needed.
- We send meter numbers. Use them only to deliver the credit and support it.
- No other personal data is sent. We do not send names, phone numbers or emails.
- Both sides keep an audit trail keyed by the idempotency key.

## 11. Change control

Version 1.0 is a draft. We expect to change it after your review (for example adding a timestamp header, batch eligibility, or reading remaining units for auto-recharge). Breaking changes will be versioned.

## 12. Optional: meter reading

For auto-recharge when a meter is low, we would also like a read-only endpoint for remaining units. This is not part of v1.0 and needs a separate design with you.
