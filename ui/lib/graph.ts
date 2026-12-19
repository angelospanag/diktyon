import { useEffect, useState } from "react";
import type { Node as GraphNode, NodeMeta } from "@/client/model";

// Tracks whether the viewport is at/under `breakpoint` (default: Tailwind's
// `sm`). Starts `false` so server and first client render agree, then syncs
// to the real value post-mount — used to default floating panels (legend,
// roster) to collapsed on small screens without a hydration mismatch.
export function useIsMobile(breakpoint = 640): boolean {
  const [isMobile, setIsMobile] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia(`(max-width: ${breakpoint - 1}px)`);
    setIsMobile(mq.matches);
    const onChange = () => setIsMobile(mq.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, [breakpoint]);
  return isMobile;
}

// Deterministic per-node Polaroid tilt, derived purely from the node id (a
// djb2-style string hash) so the same node always tilts the same way across
// sessions and clients without the backend needing to store or send state.
export function tiltAngle(id: string): number {
  let hash = 0;
  for (let i = 0; i < id.length; i++) {
    hash = (hash * 33 + id.charCodeAt(i)) | 0;
  }
  const seed = Math.abs(hash) % 1000;
  return ((seed - 500) / 500) * 7.5; // ±7.5 degrees
}

// Pin colour by node type — shared between the graph cards and the
// selected-node panel so the same entity always gets the same pin colour.
export const PIN_COLOR: Record<GraphNode["type"], string> = {
  company: "#d48b0a",
  officer: "#1a66cc",
  psc: "#cc2200",
};

export function chLink(node: GraphNode): string | null {
  if (node.type === "company" && node.meta.company_number)
    return `https://find-and-update.company-information.service.gov.uk/company/${node.meta.company_number}`;
  if (node.type === "officer" && node.meta.officer_id)
    return `https://find-and-update.company-information.service.gov.uk/officers/${node.meta.officer_id}/appointments`;
  return null;
}

const COPY = [
  "Following the money…",
  "Cross-referencing the filings…",
  "Reviewing the appointments…",
  "Pulling on the threads…",
  "Connecting the dots…",
  "Checking the register…",
  "Tracing the paper trail…",
];

export function randomLoadingCopy(): string {
  return COPY[Math.floor(Math.random() * COPY.length)];
}

// ── Metadata merge ───────────────────────────────────────────────────────────
// Expansion endpoints (e.g. ForOfficer) return sparse nodes — never overwrite
// a non-empty existing field with an empty incoming one.

export function mergeMeta(existing: NodeMeta, incoming: NodeMeta): NodeMeta {
  const merged = { ...existing };
  for (const [k, v] of Object.entries(incoming)) {
    if (k === "expanded") {
      if (v === true) merged.expanded = true;
    } else if (
      v !== undefined &&
      v !== null &&
      v !== "" &&
      !(Array.isArray(v) && (v as unknown[]).length === 0)
    ) {
      (merged as Record<string, unknown>)[k] = v;
    }
  }
  return merged;
}

// ── Resigned officers / ceased PSCs ─────────────────────────────────────────
// Hidden by default (cleaner "who controls this now" view); a toggle reveals
// them for investigators digging into history.

export function isHistorical(node: GraphNode): boolean {
  return !!(node.meta.resigned_on || node.meta.ceased_on);
}

// A UK-registered corporate PSC shares its company's node (so it can be
// expanded like any company); the API marks it with the PSC's nature of control.
export function isCorporatePSC(node: GraphNode): boolean {
  return (
    node.type === "company" && (node.meta.natures_of_control?.length ?? 0) > 0
  );
}

// ── Time in office / in control ──────────────────────────────────────────────────────────────────
// How long a person held a role: officers from appointed_on to resigned_on,
// PSCs (including corporate PSCs on company nodes) from notified_on to
// ceased_on. Dates are ISO yyyy-mm-dd; the API sends "ceased" when Companies
// House marks a PSC as ceased without a date.

const MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

function parseISODate(s: string | undefined): Date | null {
  const m = s?.match(/^(\d{4})-(\d{2})-(\d{2})$/);
  return m ? new Date(Date.UTC(+m[1], +m[2] - 1, +m[3])) : null;
}

function monthYear(d: Date): string {
  return `${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`;
}

function duration(from: Date, to: Date): string {
  let months =
    (to.getUTCFullYear() - from.getUTCFullYear()) * 12 +
    (to.getUTCMonth() - from.getUTCMonth());
  if (to.getUTCDate() < from.getUTCDate()) months--;
  if (months < 1) return "<1mo";
  const y = Math.floor(months / 12);
  const m = months % 12;
  return [y && `${y}y`, m && `${m}mo`].filter(Boolean).join(" ");
}

export interface Tenure {
  /** e.g. "since Sep 2023" or "Mar 2015 – Jun 2020" */
  range: string;
  /** e.g. "3y 3mo"; absent when the end date is unknown */
  length?: string;
}

export function tenure(node: GraphNode, now = new Date()): Tenure | null {
  const startRaw =
    node.type === "officer" ? node.meta.appointed_on : node.meta.notified_on;
  const endRaw =
    node.type === "officer" ? node.meta.resigned_on : node.meta.ceased_on;
  const start = parseISODate(startRaw);
  const end = parseISODate(endRaw);
  if (!start) return end ? { range: `until ${monthYear(end)}` } : null;
  if (!endRaw)
    return { range: `since ${monthYear(start)}`, length: duration(start, now) };
  if (!end) return { range: `from ${monthYear(start)}` };
  return {
    range: `${monthYear(start)} – ${monthYear(end)}`,
    length: duration(start, end),
  };
}

export function tenureText(t: Tenure): string {
  return t.length ? `${t.range} · ${t.length}` : t.range;
}

export function historicalLabel(node: GraphNode): string | null {
  if (node.meta.resigned_on) return `Resigned ${node.meta.resigned_on}`;
  if (node.meta.ceased_on) return `Ceased ${node.meta.ceased_on}`;
  return null;
}

// ── Distress flags ──────────────────────────────────────────────────────────
// Straight from the company profile we already fetch for the root node — no
// extra API calls. Only populated for nodes that came from a direct profile
// fetch (the root company), not for companies discovered via officer/PSC
// fan-out, since those never get their own profile request.

export function distressFlags(node: GraphNode): string[] {
  if (node.type !== "company") return [];
  const flags: string[] = [];
  if (node.meta.accounts_overdue) flags.push("Accounts overdue");
  if (node.meta.confirmation_statement_overdue)
    flags.push("Confirmation statement overdue");
  if (node.meta.has_insolvency_history) flags.push("Insolvency history");
  if (node.meta.has_charges) flags.push("Registered charges");
  return flags;
}
