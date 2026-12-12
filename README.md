# n8n / Dify / Open WebUI / LobeChat LLM Relay Router Kit

解决 **n8n 调用模型报 404（Base URL 多拼 `/v1/v1`）**、**Dify OpenAI 兼容节点 404**、**Open WebUI / LobeChat SSE 流式断流与 504 超时** 的零上传排错工具与配置模板。所有命令均在本地运行，不上传 API Key、账单或个人凭据。

- **在线工作流配置与 404 排错器**：[jvlangai.com/tools/workflow-relay-config](https://jvlangai.com/tools/workflow-relay-config?utm_source=github&utm_medium=readme&utm_campaign=g1030-18)
- **充值前核实官网与报价监测状态**：[jvlangai.com/alive](https://jvlangai.com/alive?utm_source=github&utm_medium=readme&utm_campaign=g1030-18)
- **余额换算（实付 vs 到账）**：[jvlangai.com/guides/api-cost#calculator](https://jvlangai.com/guides/api-cost?utm_source=github&utm_medium=readme&utm_campaign=g1030-18#calculator)
- **计费倍率与币种核对**：[jvlangai.com/tools/relay-rate-auditor](https://jvlangai.com/tools/relay-rate-auditor?utm_source=github&utm_medium=readme&utm_campaign=g1030-18)

## 1. 高频报错速查：n8n / Dify / Open WebUI `/v1/v1` 404 对照表

在 n8n、Dify、Open WebUI 等工具里配置自定义中转站时，最常见的 404/400 来自**客户端自动拼接 `/v1` 或接口路径**导致重复拼接：

| 平台 / 节点 | 常见错误写法 | 实际发出的错误请求 | 正确配置（不含密钥） |
| :--- | :--- | :--- | :--- |
| **n8n OpenAI Credentials** | `https://relay.example.com/v1/chat/completions` 或 `.../v1/v1` | `.../v1/v1/chat/completions` (404) | Base URL 仅保留单层 `https://relay.example.com/v1` |
| **n8n HTTP Request（OpenAI 兼容）** | 仅填 `https://relay.example.com/v1` | 缺端点路径 (404) | 填完整端点 `https://relay.example.com/v1/chat/completions` |
| **n8n HTTP Request（Claude 协议）** | 使用官方节点硬编码 Host | Host 不匹配 (400/404) | 改用 HTTP Request 节点指向 `https://relay.example.com/v1/messages` + `x-api-key` |
| **n8n / Codex Responses API** | Base URL 手动拼了 `/v1/responses` | `.../v1/responses/responses` (404) | Base URL 保持 `https://relay.example.com/v1` |
| **Dify（OpenAI-API-compatible）** | 填 `https://relay.example.com/v1/v1/` | `.../v1/v1/chat/completions` (404) | API Base 保持单层 `https://relay.example.com/v1` |
| **Open WebUI / LobeChat（SSE 断流）** | Nginx 默认开启缓冲 | 流式输出截断 / 504 | 参考 `templates/nginx-sse-no-buffer.conf` 关闭 `proxy_buffering` |

> 可直接用线上零上传工具生成并校验各平台路径：[工作流配置与 404 纠偏页](https://jvlangai.com/tools/workflow-relay-config?utm_source=github&utm_medium=readme&utm_campaign=g1030-18)。

## 2. 本地零依赖 CLI（Node 18+ / Go）

无需上传任何 API Key，直接在终端核对路径与实时公开监测快照：

```bash
# 1) 纠偏 n8n / Dify / Open WebUI 多拼 /v1 路径
node scripts/workflow-relay-audit.mjs fix-url n8n-openai-node https://relay.example.com/v1/v1/
node scripts/workflow-relay-audit.mjs fix-url n8n-claude https://relay.example.com/v1/v1/
node scripts/workflow-relay-audit.mjs fix-url dify https://relay.example.com/v1/v1/

# 2) 拉取公开只读 alive.json 监测汇总（失败时回退至本地快照口径）
node scripts/workflow-relay-audit.mjs summary
```

Go CLI（零外部依赖）：

```bash
go install github.com/2EU55/n8n-dify-openwebui-relay-router-kit/cmd/jvlang-relay@latest
jvlang-relay fix-url dify https://relay.example.com/v1/v1/
jvlang-relay summary
```

## 3. 已脱敏配置模板（`templates/`）

- `templates/n8n-http-request-claude-relay.json` — n8n HTTP Request 节点接入 Claude 兼容端点
- `templates/dify-openai-compatible-relay.yaml` — Dify OpenAI 兼容模型提供方配置（单层 `/v1`）
- `templates/openwebui-lobechat-docker.env` — Open WebUI & LobeChat 环境变量模板
- `templates/nginx-sse-no-buffer.conf` — 关闭 Nginx 缓冲以修复 SSE 断流与 504
- `templates/litellm-workflow-failover.yaml` — LiteLLM 双上游 429/502/524 故障切换参考

## 4. 充值与扣费前核对示例（虚拟数值演示）

- **账单扣减换算**：同样扣减 `5` 个余额单位，若实付 `80` 元到账 `100` 单位则折合 `4.00` 元；若实付 `100` 元到账 `160` 单位则折合 `3.125` 元。计算公式为 `本次扣减 × 充值实付 ÷ 实际到账`（到账与扣减需同口径，额外费用另计）。在线试算：[余额换算器](https://jvlangai.com/guides/api-cost?utm_source=github&utm_medium=readme&utm_campaign=g1030-18#calculator)｜[计费倍率核对](https://jvlangai.com/tools/relay-rate-auditor?utm_source=github&utm_medium=readme&utm_campaign=g1030-18)。
- **监测快照参考（2026-12-12 公开只读 `alive.json`）**：共监测 `776` 家，其中 `356` 家稳定、`7` 家近期异常、`410` 家连续失败、`3` 家证据不足（未探测）。实时状态请以 [jvlangai.com/alive](https://jvlangai.com/alive?utm_source=github&utm_medium=readme&utm_campaign=g1030-18) 当日页面为准。

## 5. 数据边界、隐私与商业披露

- **监测边界**：`/alive` 与 `alive.json` 展示的是公开官网可达与报价接口监测记录。**官网可达不代表 API 真实调用通过、计费一致或资金安全；单次失联也不等于跑路。** 本仓库不作安全担保或无依据排名。
- **零上传隐私**：仓库脚本与在线工具均在本地执行，不收集 API Key、账单或个人凭据。
- **商业披露**：主站 `jvlangai.com` 包含标注「广告 / 赞助」的付费展示位与部分服务商返佣链接，商业合作不影响自然榜排序。如需人工咨询或合作联系：微信号 `Fi1oveafs`（昵称 `2EU5`）。
- **只读 Remote MCP**：`https://jvlangai.com/mcp`（无需本地安装，公开只读查询）。

## License

MIT
