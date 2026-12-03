# Requirements v0.1 trace

**Source:** `docs/requirements/REQUIREMENTS_V0_1.md` (REQ-001–074).
**Gap:** `docs/REQUIREMENTS_V0_1_GAP.md` against `85338b2`.
**This PR (R1):** gateway contract v1.1 (REQ-058–067). V0 named tests remain.

Status: **Verified** (named test asserts the acceptance criterion) · **Fixed in Rn** (scheduled) · **Blocked** (legal/keys/hosting).

| REQ | Status | Test | Implementation |
|---|---|---|---|
| 001 company name on footer/receipt | Fixed in R4 | — | Needs `COMPANY_LEGAL_NAME` / `COMPANY_REG_NUMBER` (Q1). Not in V0. |
| 002 Paystack certify scenarios | Verified | `TestREQ002_PaystackCertificationScenarios` | `internal/certify/paystack.go` (aliases: card_success, card_decline, webhook_*). Bank transfer against the fake in the same test. Live keys still required for the hosted sandbox. |
| 003 VTpass certify scenarios | Verified | `TestREQ003_VTPassCertificationScenarios` | `internal/certify/vtpass.go` (meter_verification, vend_success, vend_definite_failure, status_query, timeout_then_status_query_no_second_vend). Live sandbox still needs keys. |
| 004 keys only from env | Verified | `TestREQ004_KeysOnlyFromEnv` | `internal/platform/config`. Scan skips `_test.go` and docs. |
| 005 VTpass wallet < ₦500,000, alert ≤ 5 min | Verified | `TestREQ005_WalletAlertWithinFiveMinutes`, `TestREQ005_VTPassWalletFloorDefault` | Default `VTPASS_WALLET_MIN_MINOR=50_000_000`. `Orchestrator.SetOperatorAlerter`. |
| 006 foreign card, naira total + fee | Fixed in R5 | — | Quote lines exist (`Estimated units` / `Convenience fee` / `Total`). Issuer-country needs Paystack. |
| 007 sign-up closed until 20 purchases | Fixed in R4 | — | Invite-list default (Q2). |
| 008 meter verify; unknown-meter copy | Verified | `TestREQ008_UnknownMeterCopy` | `uxcopy.MeterNotFound`; validate returns account name + DisCo. |
| 009 quote lines + 10-minute expiry | Verified | `TestREQ009_QuoteExpiresAfterTenMinutes` | `DefaultConfig.QuoteTTL=10m`; `ErrQuoteExpired` = exact copy. |
| 010 no vend until verified exact amount | Verified | `TestREQ010_ForgedClientSuccessZeroVends`, `TestREQ010_UnsignedWebhookDoesNotVend` | Verify-then-vend; unsigned webhook 401. |
| 011 timeout → UNKNOWN, status query, no second vend | Verified | `TestREQ011_TimeoutUnknownThenStatusQuery` | Mock suffix `9999`. |
| 012 idempotent purchase | Verified | `TestREQ012_IdempotentPurchase` | One vend; balanced ledger. |
| 013 refund only on definite failure, ≤ 15 min | Verified | `TestREQ013_RefundWithinFifteenMinutesOfDefiniteFailure` | Suffix `0000` refunds immediately; `8888` UNKNOWN never refunds. |
| 014 amount mismatch Held for review, zero vends | Verified | `TestREQ014_HeldForReviewZeroVends` | `uxcopy.HeldForReview`. |
| 015 crash recovery, no duplicates | Verified | `TestREQ015_CrashRecoveryNoDuplicates` | ResumeDue after simulated crash. |
| 016 three labelled statuses | Verified | `TestREQ016_ThreeStatusLabels` | `BuyerStatusLines` + web `ThreeDimensionStatus`. |
| 017 balanced append-only ledger | Verified | `TestREQ017_DatabaseRejectsUnbalancedAndEditedLedger` | `0001_init.sql` triggers. |
| 018 empty token → UNKNOWN + operator alert | Verified | `TestREQ018_EmptyTokenUnknownAndAlert` | `applyVendResult` + `AlertEmptyToken`. |
| 019 passkey user verification | Verified | `TestREQ019_LoginRequiresUserVerification` | `TestLoginRequiresUserVerification`. |
| 020 step-up 5 minutes, four actions | Fixed in R3 | — | Window is 15m; saving a meter has no step-up. |
| 021 device-bound session | Fixed in R3 | — | Today IP HMAC, not a device key. |
| 022 contacts are not the account id | Verified | `TestREQ022_ContactChangeKeepsAccountID` | `EnsureByExternalID` UUID. |
| 023 recovery code | Fixed in R3 | — | |
| 024 second-device prompt | Fixed in R3 | — | Copy in `uxcopy.AddSecondDevice`. |
| 025 self-reg 403 on operator endpoints | Verified | `TestREQ025_SelfRegistrationForbiddenOnOperator` | |
| 026 household member cannot manage meters | Verified | `TestREQ026_HouseholdMemberCannotManageMeters` | |
| 027 saved card only by owning account | Verified | `TestREQ027_SavedCardOwnedByAccount` | List is per user id. |
| 028 WCAG 2.1 AA | Fixed in R3 | — | |
| 029 saved-meter limit of 3 | Fixed in R4 | — | Copy in `uxcopy.SavedMeterLimit`. |
| 030 buy for someone else's saved meter | Verified | `TestREQ030_BuyForSomeoneElsesSavedMeter` | |
| 031 recipient SMS only with consent | Fixed in R4 | `TestGiftSMSExactFormatRegression` | Behind `FEATURE_GIFT_SMS` (legal). Exact body already matches. |
| 032 receipt has no token | Verified | `TestREQ032_ReceiptExcludesToken`, `TestREQ032_ReceiptHTMLIsEscaped` | `internal/receipts`. |
| 033 token only to the payer after step-up | Verified | `TestREQ033_TokenOnlyToPayer` | Other account 404/403 (existence hidden). Step-up window is 15m — exact 5m is R3. |
| 034 Diaspora Buyer flag | Fixed in R5 | — | |
| 035 Pay-for-Me off → 404 | Verified | `TestREQ035_PayForMeDisabledIs404` | `FEATURE_DISABLED`. |
| 036 waiting copy | Fixed in R4 | — | Copy in `uxcopy.PaymentConfirmedUnitsWaiting`. |
| 037 notifications only on consented channels | Verified | `TestREQ037_ConsentsQueryAndWithdrawBlocksSend`, `TestREQ037_DefaultPreferencesWhatsAppOff` | WhatsApp default off. |
| 038–047 first-purchase offer | Fixed in R5 | `TestREQProductionExcludedFeaturesOff` | `FEATURE_FIRST_PURCHASE_OFFER` default off (Q4). |
| 048 daily reconciliation differences | Verified | `TestREQ048_SettlementUnbalancedIsException` | |
| 049 two-person ledger adjustment | Verified | `TestREQ049_TwoPersonAdjustment` | `ErrSameApprover`. |
| 050 data export JSON | Verified | `TestREQ050_DataExportIsolation`, `TestREQ050_DataExportRequiresStepUp` | |
| 051 erasure keeps books | Verified | `TestREQ051_ErasureKeepsBooksWipesIdentityAndResumes` | |
| 052 closed-account contacts 24 months | Fixed in R4 | — | |
| 053 audit append-only | Verified | `TestREQ053_AuditAppendOnlyViaAPI` | `0031_audit_immutable.sql`. |
| 054 emergency pause copy | Fixed in R4 | `TestREQ054_PauseServiceAuditsEvent` | Runtime `PauseService` + `pilot.service.pause`. Exact buyer string in `uxcopy.PurchasesPaused`. |
| 055 UNKNOWN > 1 hour alert | Fixed in R4 | — | |
| 056 logs contain no PII | Verified | `TestREQ056_LogsContainNoPII` | Outbox events. |
| 057 restore drill | Verified | `TestREQ057_RestoreDrillScriptExists` | `scripts/restore-drill.sh` + `cmd/integrity`. Hosted run is founder-gated. |
| 058 canonical HMAC (method/path/query/timestamp/body), both ways, signed GET | Verified | `TestREQ058_ChangingAnyPartFailsVerification`, `TestREQ058_UnsignedStatusQuery401` | `internal/providers/heshttp`. |
| 059 300s window + seen-signature replay | Verified | `TestREQ059_StaleTimestampRejected`, `TestREQ059_ReplayedSignatureRejected`, `TestREQ059_InboundWebhookReplayRejected` | Memory + Redis `SET NX` when `REDIS_URL` is set. |
| 060 secrets ≥ 32 bytes, directional | Verified | `TestREQ060_Secret31BytesFailsToStart`, `TestREQ060_InboundSecretRejectedOnOutbound`, `TestREQ060_ClientRejectsShortSecret` | `REMOTE_HES_HMAC_OUTBOUND` / `_INBOUND`. |
| 061 only 400/422 reject; other HTTP → UNKNOWN; max attempts alert | Verified | `TestREQ061_CreditHTTP400And422AreRejection`, `TestREQ061_RetryableHTTPIsUnknown`, `TestREQ061_CreditExhaustionRaisesOperatorAlert` | `REMOTE_CREDIT_EXHAUSTED`. |
| 062 HTTP 409 → status query, no new credit | Verified | `TestREQ062_ConflictTriggersStatusQuery` | Fake returns 409 on duplicate idempotency key. |
| 063 webhook is a prompt only | Verified | `TestREQ063_WebhookIsPromptOnly`, `TestREQ063_WebhookClaimingConfirmedStillWaits` | |
| 064 delivered only on CONFIRMED | Verified | `TestREQ064_DeliveredOnlyOnConfirmed` | |
| 065 fallback shows the same STS token, no second vend | Verified | `TestREQ065_FallbackFailedSameTokenNoSecondVend`, `TestREQ065_FallbackNotFoundSameTokenNoSecondVend`, `TestREQ065_FallbackRequiresReason`, `TestREQ065_FallbackRefusedWhenConfirmed` | `FallbackToToken` after FAILED or NOT_FOUND. |
| 066 contract v1.1 document | Verified | `TestREQ066_ContractDocumentV11` | `docs/partner-pack/03_INTEGRATION_SPEC.md`. |
| 067 webhook `/v1/webhooks/remote-credit`; old path 404 | Verified | `TestREQ067_OldRemoteCreditWebhookPath404` | `api/openapi.yaml` parity. |
| 068–070 partner kit | Fixed in R2 | — | |
| 071 pilot allow-list | Verified | `TestREQ071_PilotAllowList` | Unlisted → `ErrServicePaused`; listed remote meter is REMOTE. |
| 072–074 pilot caps and weekly report | Fixed in R2 | — | |

## Production flags (V0 §5)

`TestREQProductionExcludedFeaturesOff`: `MODE=production` defaults keep Pay-for-Me, pots, AutoPower, Power Desk, USSD, WhatsApp, gift SMS, partner API, partner float, and first-purchase offer **off**. Explicit `true` still enables them.

## V0 string catalogue (`internal/uxcopy`)

Pinned: “We could not find this meter…”, “This quote has expired…”, “Held for review”, “Payment: confirmed” / “Token: being issued” / “Delivery: waiting”. R3/R4 copies live in the same package so they cannot drift when those batches land.
