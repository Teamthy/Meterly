---
title: "Meterly: Partner One-Pager"
subtitle: "For meter manufacturers, meter asset providers and DisCos"
---

# Meterly: remote credit for prepaid meters

**Pay on a phone. Units appear on the meter. No keypad, no 20-digit token.**

## The opportunity

Prepaid customers still walk to a keypad and type 20 digits. Payment apps sell the token but cannot remove that step. Your connected meters can. What they lack is a front end that brings customers and payments to them.

## What Meterly is

A software company, not a meter maker and not a DisCo. We run the customer app, the payment flow, licensed vending, receipts, support and recovery. You run the meters and the head-end. We connect the two.

## What your customers get

- Top up from anywhere, for any meter, including a parent's or a tenant's.
- Pay-for-Me links, shared funding and landlord bulk top-ups.
- Optional auto-recharge, so the meter does not run out.
- Honest status: "paid", "issued", "on the meter". We only call it delivered when **your meter confirms**.

## What you get

- More top-ups flowing through your connected meters.
- Fewer disconnections and collection problems through auto-recharge.
- Landlord and estate customers managed in one place.
- No payment, support or app build on your side.

## How integration works

You place a thin gateway in front of your head-end that implements **three calls and one callback** (our spec, about two pages). We are preparing:

- a **simulator** of your side to build against,
- a **conformance test script** that tells you when you pass,
- a **pilot plan** with measures agreed up front.

We do not guess at your internal API. If you prefer to share your own API documents under NDA, we will write the translator ourselves.

## Safety we have built in

- No credit is requested until the payment is verified on our server.
- Every request is signed and carries an idempotency key, so a retry never double-credits.
- A timeout is never treated as a failure; we ask you for the status and never re-send blindly.
- Only your meter confirmation completes a delivery.
- No tokens, meter numbers or phone numbers in our logs. Tokens are encrypted.
- Pilot allow-lists, daily caps and an emergency pause.

## Where we are (honestly)

The platform is built and heavily tested against simulators. It has not yet run against a live meter system; that is what this pilot is for. We will not advertise "no token" until your meter confirms a real credit.

## The ask

A 30-minute call. Then, if it makes sense: one integration contact, API documents or our spec, and **5 to 10 test meters for 60 days**.

## Contact

[FOUNDER NAME], [ROLE], [COMPANY LEGAL NAME]
[PHONE] · [EMAIL] · [WEBSITE]
