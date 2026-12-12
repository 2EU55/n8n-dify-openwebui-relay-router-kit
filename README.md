<!-- jvlang-wave58-2026-12-12 -->
> **[2026-12-12 实时同步 · 356/776 活站 (45.9%)]** 刚升级零上传工具：[配置生成器 (Claude Code 解耦 + Codex `wire_api="responses"`)](https://jvlangai.com/tools/config-generator?utm_source=github_readme&utm_campaign=tutorial-share) · [缓存 ROI 验算](https://jvlangai.com/tools/cache-roi-calc?utm_source=github_readme&utm_campaign=tutorial-share) · [倍率真相审计](https://jvlangai.com/tools/relay-rate-auditor?utm_source=github_readme&utm_campaign=tutorial-share) · [GPT-6.2 vs Gemini 4 指南](https://jvlangai.com/guides/gpt-6-2-vs-gemini-4-api-price-comparison?utm_source=github_readme&utm_campaign=tutorial-share) · **不想折腾 API Key / 担心卡网黑卡封号？直达 40 款独享成品号/不上号直充比价 [jvlangai.com/gpt-recharge](https://jvlangai.com/gpt-recharge?utm_source=github_readme&utm_campaign=tutorial-share)（客服微信 `2EU5`）**

<!-- wave57-2026-12-12 -->
> **2026-12-12 12:20 Live Audit (356/776 Relays Online · 94,846 Clean Quotes)**: Zero-upload [Workflow Config (Coze/Dify/n8n)](https://jvlangai.com/tools/workflow-relay-config?utm_source=github&utm_medium=readme&utm_campaign=g1030-18) · [MCP Token Tax Calc](https://jvlangai.com/tools/mcp-token-tax-calc?utm_source=github&utm_medium=readme&utm_campaign=g1030-18) · [Claude Opus 5.5](https://jvlangai.com/models/claude-opus-5-5?utm_source=github&utm_medium=readme&utm_campaign=g1030-18) · [GPT-6.3 Astra](https://jvlangai.com/models/gpt-6-3-astra?utm_source=github&utm_medium=readme&utm_campaign=g1030-18) · [Live Uptime /alive](https://jvlangai.com/alive?utm_source=github&utm_medium=readme&utm_campaign=g1030-18)

# n8n / Dify / Open WebUI / LobeChat LLM Relay Router Kit & Go CLI

<!-- JVLANG_W54_SYNC -->
> **2026-12-12 Live Telemetry (776 Relays · 356 Online 45.9%)**: [GPT-6.3 Astra ($8/$40) Live Quotes](https://jvlangai.com/models/gpt-6-3-astra?utm_source=github_readme&utm_campaign=g1030-14) · [Gemini 4 Argon 12/15 Sunset Alternatives](https://jvlangai.com/models/gemini-4-neon?utm_source=github_readme&utm_campaign=g1030-14) · [26.9KB Zero-Upload Anti-Nerf Detector](https://jvlangai.com/tools/fake-model-detector-prompts?utm_source=github_readme&utm_campaign=g1030-14) · [776-Relay Green-Light Board (/alive)](https://jvlangai.com/alive?utm_source=github_readme&utm_campaign=g1030-14)
<!-- /JVLANG_W54_SYNC -->

[![Go Reference](https://pkg.go.dev/badge/github.com/2EU55/n8n-dify-openwebui-relay-router-kit.svg)](https://pkg.go.dev/github.com/2EU55/n8n-dify-openwebui-relay-router-kit)
[![Live Uptime Radar](https://img.shields.io/badge/Live%20Relays-360%20%2F%20775%20(46.5%25)-10b981)](https://jvlangai.com/alive?utm_source=github_workflow_kit)
[![Remote MCP](https://img.shields.io/badge/Remote%20MCP-~600%20tokens-38bdf8)](https://jvlangai.com/mcp)

> **Live Audit (2026-12-11)**: Out of **775** monitored third-party LLM API relays, only **360 (46.5%)** are online today and **413 (53.3%)** have been offline for 3+ consecutive days. Before topping up any custom relay in n8n, Dify, Open WebUI, or LobeChat, verify today's green status at **[https://jvlangai.com/alive](https://jvlangai.com/alive?utm_source=github_workflow_kit)**.

## Interactive Web Tools (100% Local · Zero Key Upload)
- **中文主版（4 平台排错器 + MCP 税算账 + 1200×630 分享卡）**: https://2eu55.github.io/n8n-dify-openwebui-relay-router-kit/
- **Global English Version**: https://2eu55.github.io/n8n-dify-openwebui-relay-router-kit/en.html
- **EEA Europe Localized Audit (Slovakia 23% DPH / Slovenia 22% DDV / Iceland 24% VSK)**: https://2eu55.github.io/n8n-dify-openwebui-relay-router-kit/eea-eu.html
- **JSON Daily Snapshot**: https://2eu55.github.io/n8n-dify-openwebui-relay-router-kit/data/workflow-relay-audit-2026-12-11.json

## Zero-Dependency Go CLI (~200 Tokens vs 55,000-Token Heavy MCP)
```bash
go install github.com/2EU55/n8n-dify-openwebui-relay-router-kit/cmd/jvlang-relay@v0.1.0
jvlang-relay summary
jvlang-relay fix-url dify https://relay.example.com/v1/v1/
jvlang-relay check 128api
```

## Zero-Dependency Node 18+ Offline Audit CLI
```bash
node scripts/workflow-relay-audit.mjs summary
node scripts/workflow-relay-audit.mjs fix-url n8n-claude https://relay.example.com/v1/v1/
node scripts/workflow-relay-audit.mjs vat SK 200
node scripts/workflow-relay-audit.mjs mcp-tax 60 3.0
```

## Included Sanitized Templates
- `templates/n8n-http-request-claude-relay.json` — Bypass n8n built-in node 400 / hardcoded host errors
- `templates/dify-openai-compatible-relay.yaml` — Fix double `/v1/v1` 404 & `sk-` key mismatch
- `templates/openwebui-lobechat-docker.env` — Docker env for Open WebUI & LobeChat
- `templates/nginx-sse-no-buffer.conf` — Fix SSE streaming cutoff & 504 timeouts
- `templates/litellm-workflow-failover.yaml` — Dual-relay automatic failover on 429/502/524

## Live Verification & Resources
- Live 775-Relay Uptime Radar: [https://jvlangai.com/alive](https://jvlangai.com/alive?utm_source=github_workflow_kit)
- Zero-Install Read-Only Remote MCP (~600 tokens): `https://jvlangai.com/mcp`
- Best Stable Claude API Relays: [https://jvlangai.com/best/claude-api](https://jvlangai.com/best/claude-api?utm_source=github_workflow_kit)
- Official Turnkey Accounts & Direct Top-Up: [https://jvlangai.com/gpt-recharge](https://jvlangai.com/gpt-recharge?utm_source=github_workflow_kit)

<!-- JVLANG-LIVE-2026-12-12-W50-START -->
## 2026-12-12 Live Cleaned Benchmark Sync (n8n/Dify/Open WebUI 多模型 Failover（356/776 在线绿灯实时熔断）)

- **Live Relay Health (2026-12-12)**: **356 / 776 relays online (45.9%)** after purging **3,487** outlier quotes (95,881 verified quotes live) → Check green uptime first: **[jvlangai.com/alive](https://jvlangai.com/alive?utm_source=github&utm_medium=repo&utm_campaign=g1030-05)**
- **Latest Flagships**: **GPT-6.3 Astra** (Official `$8/$40`, cleaned floor `$4/$20` → [Live Quotes](https://jvlangai.com/models/gpt-6-3-astra?utm_source=github&utm_campaign=g1030-05)) | **Gemini 4 Argon** (72h sunset on Dec 15 → migrate to [Gemini 4 Neon `$3/$15`](https://jvlangai.com/models/gemini-4-neon?utm_source=github&utm_campaign=g1030-05)) | **Gemini 3.8 Flash** (20d to Jan 1 2x hike → [Decouple Guide](https://jvlangai.com/guides/gemini-3-8-flash-price-hike-claude-403-decouple?utm_source=github&utm_campaign=g1030-05))
- **Zero-Backend Tools**: [FX & Multiplier Auditor](/tools/relay-rate-auditor) (`https://jvlangai.com/tools/relay-rate-auditor`) | Remote MCP: `https://jvlangai.com/mcp` | Turnkey 40 Plans: [jvlangai.com/gpt-recharge](https://jvlangai.com/gpt-recharge?utm_source=github&utm_campaign=g1030-05) (WeChat: `2EU5`)
<!-- JVLANG-LIVE-2026-12-12-W50-END -->


<!-- wave52-cispa-2026-12-12 -->
## 2026-12-12 Telemetry & Zero-Upload Model Tampering Check

- **Live Relay Health**: 356 / 776 relays online (**45.9%**), **94,846** cleaned quotes (per-request outliers removed).
- **Zero-Upload CISPA Model Tampering Detector** (0 API keys uploaded): [https://jvlangai.com/tools/fake-model-detector-prompts](https://jvlangai.com/tools/fake-model-detector-prompts)
- **Live Uptime & Verified Direct Top-Up**: [https://jvlangai.com/alive](https://jvlangai.com/alive) · [https://jvlangai.com/gpt-recharge](https://jvlangai.com/gpt-recharge) (WeChat: `2EU5`)

<!-- jvlang-wave53-tools -->
## 2026-12-12 New Zero-Upload Developer Tools (jvlangai.com)
- **MCP Context Token Tax Calculator (50K–95K Schema Overhead vs 85% Prompt Cache)**: https://jvlangai.com/tools/mcp-token-tax-calc?utm_source=github&utm_campaign=g1030-18
- **n8n / Dify / Open WebUI / LobeChat 404 & 429 LiteLLM Failover Configurator**: https://jvlangai.com/tools/workflow-relay-config?utm_source=github&utm_campaign=g1030-18
- **30s Anti-Downgrade Blind Model Detector**: https://jvlangai.com/tools/fake-model-detector-prompts?utm_source=github&utm_campaign=g1030-18
- **Live 356/776 LLM Relay Uptime & New Flagships (GPT-6.3 Astra / Gemini 4 / Claude 5.5)**: https://jvlangai.com/alive?utm_source=github&utm_campaign=g1030-18

<!-- jvlang-wave55-context-cache -->
> **2026-12-12 Live Tool**: Test whether a 0.5x discount relay costs **2.08x more** by turn 25 due to stripped Prompt Cache reads — zero-upload local [Context Cache Simulator](https://jvlangai.com/tools/context-cache-simulator?utm_source=github&utm_medium=oss_readme&utm_campaign=g1030-19) · [354-Relay Live Green Board](https://jvlangai.com/alive?utm_source=github&utm_medium=oss_readme&utm_campaign=g1030-19) · [GPT-6.3 Astra / Gemini 4 Benchmark](https://2eu55.github.io/ai-api-relay-monitor/eu-coding-agent-context-cache-tax-gpt63-claude55-gemini4-vat-2026-12-12.html)
