#!/usr/bin/env node
/**
 * Zero-dependency CLI for n8n / Dify / Open WebUI / LobeChat relay troubleshooting,
 * base URL /v1 normalization, and read-only alive.json status verification.
 * Zero user keys are ever uploaded or stored.
 */

const ALIVE_URL = "https://jvlangai.com/assets/v2/data/alive.json";
const BOUNDARY_NOTE =
  "官网可达不代表 API 调用通过、计费一致或资金安全；单次失联不等于跑路。Website reachability does not guarantee API call success, billing consistency, or fund safety.";

const OFFLINE_FALLBACK = {
  day: "2026-12-12",
  source: "offline_fallback_2026-12-12",
  monitored: 776,
  stable: 356,
  recentIssue: 7,
  consecutiveFail: 410,
  insufficientEvidence: 3,
  stableRatePct: 45.9
};

const VAT_TABLE = {
  SK: { country: "Slovakia", vatLabel: "23% DPH", vatRate: 0.23, fxFee: 0.025, openRouterFee: 0.055 },
  SI: { country: "Slovenia", vatLabel: "22% DDV", vatRate: 0.22, fxFee: 0.025, openRouterFee: 0.055 },
  IS: { country: "Iceland", vatLabel: "24% VSK", vatRate: 0.24, fxFee: 0.025, openRouterFee: 0.055 },
  DE: { country: "Germany", vatLabel: "19% MwSt", vatRate: 0.19, fxFee: 0.025, openRouterFee: 0.055 },
  FR: { country: "France", vatLabel: "20% TVA", vatRate: 0.20, fxFee: 0.025, openRouterFee: 0.055 }
};

export function fixBaseUrl(platform, rawUrl) {
  let u = String(rawUrl || "").trim().replace(/\/+$/, "");
  u = u.replace(/\/chat\/completions$/i, "").replace(/\/messages$/i, "").replace(/\/responses$/i, "");
  while (/\/v1\/v1$/i.test(u)) u = u.slice(0, -3);
  const root = u.replace(/\/v1$/i, "");
  const p = String(platform || "dify").toLowerCase().trim();
  if (p === "n8n-claude" || p === "anthropic") {
    return {
      platform: p,
      fixedUrl: root + "/v1/messages",
      authHeader: "x-api-key",
      fix: "Use n8n HTTP Request node targeting /v1/messages to avoid hardcoded official host 400/404 errors."
    };
  }
  if (p === "n8n-openai-http" || p === "n8n-openai") {
    return {
      platform: p,
      fixedUrl: root + "/v1/chat/completions",
      authHeader: "Authorization: Bearer",
      fix: "Direct /v1/chat/completions in HTTP Request node avoids double /v1/v1 404 errors."
    };
  }
  if (p === "n8n-openai-node") {
    return {
      platform: p,
      fixedUrl: root + "/v1",
      authHeader: "Authorization: Bearer",
      fix: "n8n OpenAI credentials append /chat/completions automatically; pass Base URL ending with a single /v1."
    };
  }
  if (p === "n8n-responses" || p === "codex") {
    return {
      platform: p,
      fixedUrl: root + "/v1",
      authHeader: "Authorization: Bearer",
      fix: "Keep a single /v1 base URL; do not append /responses manually or requests will hit /v1/responses/responses (404)."
    };
  }
  return {
    platform: p,
    fixedUrl: root + "/v1",
    authHeader: "Authorization: Bearer",
    fix: "Keep exactly one /v1 suffix and set nginx proxy_buffering off for SSE streaming."
  };
}

export function calcVatImpact(code, baseUsd = 200) {
  const row = VAT_TABLE[String(code || "SK").toUpperCase()] || VAT_TABLE.SK;
  const directWithVatAndFx = +(baseUsd * (1 + row.vatRate) * (1 + row.fxFee)).toFixed(2);
  const openRouterTotal = +(baseUsd * (1 + row.openRouterFee) * (1 + row.vatRate) * (1 + row.fxFee)).toFixed(2);
  const overheadPct = +(((directWithVatAndFx / baseUsd) - 1) * 100).toFixed(2);
  return { code: String(code || "SK").toUpperCase(), ...row, baseUsd, directWithVatAndFx, openRouterTotal, overheadPct };
}

export async function fetchSummary() {
  try {
    const res = await fetch(ALIVE_URL, {
      headers: { "User-Agent": "jvlang-workflow-relay-kit/1.1 (+https://jvlangai.com/alive)" },
      signal: AbortSignal.timeout(8000)
    });
    if (!res.ok) throw new Error("HTTP " + res.status);
    const data = await res.json();
    const stable = Array.isArray(data.s) ? data.s.length : 0;
    const recentIssue = Array.isArray(data.r) ? data.r.length : 0;
    const consecutiveFail = Array.isArray(data.w) ? data.w.length : 0;
    const insufficientEvidence = Array.isArray(data.u) ? data.u.length : 0;
    const monitored = stable + recentIssue + consecutiveFail + insufficientEvidence;
    const stableRatePct = monitored > 0 ? +((stable * 100) / monitored).toFixed(1) : 0;
    return {
      day: data.day || OFFLINE_FALLBACK.day,
      source: "live_alive_json",
      monitored,
      stable,
      recentIssue,
      consecutiveFail,
      insufficientEvidence,
      stableRatePct,
      boundaryNote: BOUNDARY_NOTE,
      verifyUrl: "https://jvlangai.com/alive?utm_source=github&utm_medium=cli&utm_campaign=g1030-18",
      workflowToolUrl: "https://jvlangai.com/tools/workflow-relay-config?utm_source=github&utm_medium=cli&utm_campaign=g1030-18"
    };
  } catch {
    return {
      ...OFFLINE_FALLBACK,
      boundaryNote: BOUNDARY_NOTE,
      verifyUrl: "https://jvlangai.com/alive?utm_source=github&utm_medium=cli&utm_campaign=g1030-18",
      workflowToolUrl: "https://jvlangai.com/tools/workflow-relay-config?utm_source=github&utm_medium=cli&utm_campaign=g1030-18"
    };
  }
}

if (import.meta.url === "file://" + process.argv[1].replace(/\\/g, "/") || process.argv[1]?.endsWith("workflow-relay-audit.mjs")) {
  const [, , cmd = "summary", a1, a2] = process.argv;
  if (cmd === "summary") {
    const out = await fetchSummary();
    console.log(JSON.stringify(out, null, 2));
  } else if (cmd === "fix-url") {
    console.log(JSON.stringify(fixBaseUrl(a1 || "dify", a2 || "https://relay.example.com/v1/v1/"), null, 2));
  } else if (cmd === "vat") {
    console.log(JSON.stringify(calcVatImpact(a1 || "SK", Number(a2 || 200)), null, 2));
  } else {
    console.log("Commands: summary | fix-url <n8n-openai-node|n8n-openai-http|n8n-claude|n8n-responses|dify|openwebui> <url> | vat <SK|SI|IS|DE|FR> [usd]");
  }
}
