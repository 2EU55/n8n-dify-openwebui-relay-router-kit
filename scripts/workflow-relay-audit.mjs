#!/usr/bin/env node
/**
 * Zero-dependency offline CLI for n8n / Dify / Open WebUI / LobeChat relay troubleshooting,
 * EEA SK/SI/IS VAT cost auditing, and MCP token-tax comparison.
 * Zero user keys are ever uploaded or stored.
 */

const SNAPSHOT = {
  day: "2026-12-11",
  monitored: 775,
  online: 360,
  survivalRatePct: 46.5,
  recentDown: 2,
  warning3dDown: 413,
  warningRatePct: 53.3,
  remoteMcpTokens: 600,
  heavyMcpTokens: 55000,
  goCliTokens: 200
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
  while (u.endsWith("/v1/v1")) u = u.slice(0, -3);
  const root = u.replace(/\/v1$/, "");
  const p = String(platform || "dify").toLowerCase();
  if (p === "n8n-claude") return { platform: p, fixedUrl: root + "/v1/messages", authHeader: "x-api-key", fix: "Use n8n HTTP Request node to bypass hardcoded official host 400 errors." };
  if (p === "n8n-openai") return { platform: p, fixedUrl: root + "/v1/chat/completions", authHeader: "Authorization: Bearer", fix: "Direct /v1/chat/completions avoids double /v1 suffixing." };
  return { platform: p, fixedUrl: root + "/v1", authHeader: "Authorization: Bearer", fix: "Keep exactly one /v1 suffix and set nginx proxy_buffering off for SSE." };
}

export function calcVatImpact(code, baseUsd = 200) {
  const row = VAT_TABLE[String(code || "SK").toUpperCase()] || VAT_TABLE.SK;
  const directWithVatAndFx = +(baseUsd * (1 + row.vatRate) * (1 + row.fxFee)).toFixed(2);
  const openRouterTotal = +(baseUsd * (1 + row.openRouterFee) * (1 + row.vatRate) * (1 + row.fxFee)).toFixed(2);
  const overheadPct = +(((directWithVatAndFx / baseUsd) - 1) * 100).toFixed(2);
  return { code: String(code || "SK").toUpperCase(), ...row, baseUsd, directWithVatAndFx, openRouterTotal, overheadPct };
}

export function calcMcpTax(turnsPerDay = 60, pricePerMillionInput = 3.0) {
  const heavyMonthlyUsd = +((SNAPSHOT.heavyMcpTokens * turnsPerDay * 30 / 1e6) * pricePerMillionInput).toFixed(2);
  const remoteMonthlyUsd = +((SNAPSHOT.remoteMcpTokens * turnsPerDay * 30 / 1e6) * pricePerMillionInput).toFixed(2);
  const cliMonthlyUsd = +((SNAPSHOT.goCliTokens * turnsPerDay * 30 / 1e6) * pricePerMillionInput).toFixed(2);
  return { turnsPerDay, pricePerMillionInput, heavyMonthlyUsd, remoteMonthlyUsd, cliMonthlyUsd, savedPct: +(((heavyMonthlyUsd - remoteMonthlyUsd) / heavyMonthlyUsd) * 100).toFixed(1) };
}

if (import.meta.url === "file://" + process.argv[1].replace(/\\/g, "/") || process.argv[1]?.endsWith("workflow-relay-audit.mjs")) {
  const [, , cmd = "summary", a1, a2] = process.argv;
  if (cmd === "summary") {
    console.log(JSON.stringify({ ...SNAPSHOT, verifyUrl: "https://jvlangai.com/alive?utm_source=workflow_cli" }, null, 2));
  } else if (cmd === "fix-url") {
    console.log(JSON.stringify(fixBaseUrl(a1 || "dify", a2 || "https://relay.example.com/v1/v1/"), null, 2));
  } else if (cmd === "vat") {
    console.log(JSON.stringify(calcVatImpact(a1 || "SK", Number(a2 || 200)), null, 2));
  } else if (cmd === "mcp-tax") {
    console.log(JSON.stringify(calcMcpTax(Number(a1 || 60), Number(a2 || 3.0)), null, 2));
  } else {
    console.log("Commands: summary | fix-url <platform> <url> | vat <SK|SI|IS|DE|FR> [usd] | mcp-tax [turnsPerDay] [pricePerM]");
  }
}
