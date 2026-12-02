"use client";

import React from "react";
import { Capabilities } from "@/lib/types";

function toneClass(status: string): string {
  const s = (status || "").toUpperCase();
  if (
    s === "DELIVERED" ||
    s === "CONFIRMED" ||
    s === "SUCCEEDED" ||
    s === "PAID" ||
    s === "SETTLED" ||
    s === "ACTIVE" ||
    s === "VERIFIED"
  ) {
    return "bg-volt/20 text-volt-ink ring-1 ring-volt/40";
  }
  if (s === "ACCEPTED") {
    // Non-negotiable product truth: ACCEPTED != DELIVERED
    return "bg-sky-50 text-sky-900 ring-1 ring-sky-600/30";
  }
  if (
    s === "UNKNOWN" ||
    s === "MANUAL_REVIEW" ||
    s === "PENDING_APPROVAL" ||
    s === "REVERIFY_REQUIRED"
  ) {
    return "bg-amber-50 text-amber-900 ring-1 ring-amber-600/35";
  }
  if (
    s === "FAILED" ||
    s === "FAILED_REFUNDED" ||
    s === "CANCELLED" ||
    s === "EXPIRED" ||
    s === "PAUSED" ||
    s === "STOPPED"
  ) {
    return "bg-rose-50 text-rose-800 ring-1 ring-rose-600/25";
  }
  if (s === "REFUNDED" || s === "REFUND_PENDING" || s === "REFUNDING") {
    return "bg-purple-50 text-purple-800 ring-1 ring-purple-600/25";
  }
  return "bg-stone-100 text-stone-700 ring-1 ring-stone-400/30";
}

export function StatusPill({
  status,
  prefix,
}: {
  status: string;
  prefix?: string;
}) {
  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium tracking-tight ${toneClass(
        status
      )}`}
    >
      {prefix ? <span className="opacity-70">{prefix}:</span> : null}
      <span className="font-mono font-semibold">{status || "—"}</span>
    </span>
  );
}

function buyerPaymentLabel(payment: string): string {
  const s = (payment || "").toUpperCase();
  if (s === "CONFIRMED") return "confirmed";
  if (s === "FAILED" || s === "REFUNDED" || s === "REFUND_PENDING") return "failed";
  return "waiting";
}

function buyerTokenLabel(vending: string, method?: string): string {
  if (method === "REMOTE") return "not issued";
  const s = (vending || "").toUpperCase();
  if (s === "PENDING" || s === "UNKNOWN") return "being issued";
  if (s === "CONFIRMED") return "issued";
  if (s === "FAILED") return "failed";
  return "waiting";
}

function buyerDeliveryLabel(delivery: string): string {
  const s = (delivery || "").toUpperCase();
  if (s === "CONFIRMED") return "delivered";
  if (s === "FAILED") return "failed";
  return "waiting";
}

export function ThreeDimensionStatus({
  payment,
  vending,
  delivery,
  method,
}: {
  payment: string;
  vending: string;
  delivery: string;
  method?: string;
}) {
  return (
    <div className="space-y-1.5">
      <div className="space-y-0.5 text-xs font-medium text-stone-800">
        <p>Payment: {buyerPaymentLabel(payment)}</p>
        <p>Token: {buyerTokenLabel(vending, method)}</p>
        <p>Delivery: {buyerDeliveryLabel(delivery)}</p>
      </div>
      <div className="flex flex-wrap items-center gap-1.5">
        <StatusPill prefix="Pay" status={payment} />
        <StatusPill prefix="Vend" status={vending} />
        <StatusPill
          prefix={method === "REMOTE" ? "Remote" : "Deliver"}
          status={delivery}
        />
      </div>
      {method === "REMOTE" && delivery === "CONFIRMED" && (
        <p className="rounded-md border border-volt/40 bg-volt/20 px-2.5 py-1 text-xs font-semibold text-volt-ink">
          On the meter. The meter confirmed the credit. No token to type.
        </p>
      )}
      {delivery === "ACCEPTED" && (
        <p className="rounded-md border border-sky-200 bg-sky-50/80 px-2.5 py-1 text-xs font-medium text-sky-800">
          Pushed to the meter network — not on the meter yet. Accepted ≠ delivered.
        </p>
      )}
      {(vending === "UNKNOWN" || delivery === "UNKNOWN") && (
        <p className="rounded-md border border-amber-200 bg-amber-50/90 px-2.5 py-1 text-xs font-medium text-amber-900">
          Ambiguous provider response (UNKNOWN). Meterly is reconciling status before any retry and will never auto-refund while electricity may have vended.
        </p>
      )}
    </div>
  );
}

export function CapabilityBadges({ caps }: { caps?: Capabilities }) {
  if (!caps) return null;
  const remoteUsable =
    caps.remote_credit.supported &&
    caps.remote_credit.authorised &&
    caps.remote_credit.reachable !== false;
  const readingConfirmed =
    caps.remote_reading.supported &&
    caps.remote_reading.authorised &&
    caps.remote_reading.confirmed &&
    caps.remote_reading.reachable !== false;

  return (
    <div className="flex flex-wrap gap-1.5 text-xs">
      {remoteUsable ? (
        <span className="rounded-full bg-volt/20 px-2 py-0.5 font-medium text-volt-ink ring-1 ring-volt/35">
          Credit on meter {caps.remote_credit.confirmed ? "· confirmed" : "· eligible"}
        </span>
      ) : (
        <span className="rounded-full bg-stone-100 px-2 py-0.5 text-stone-500">
          Keypad STS token
        </span>
      )}
      <span className="rounded-full bg-stone-100 px-2 py-0.5 font-medium text-stone-700">
        Token fallback
      </span>
      {readingConfirmed && (
        <span className="rounded-full bg-ink px-2 py-0.5 font-medium text-volt">
          Live kWh
        </span>
      )}
    </div>
  );
}
