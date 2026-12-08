# 上游 v0.2.28 合并记录

官方正式版于 2026-12-07 17:30 AWST 发布。标签提交 `aa5d53fe81509314f371d53e3b3aa6495ac88b00`，相对 v0.2.27 共 239 个提交，涉及 461 个文件。Geili 合并以固定生产 `0.2.27-geili.2`（`a0ed423621d059f443e3fbc07033d0bcab68dc95`）为祖先。[官方发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.28) [上游差异](https://github.com/Wei-Shaw/sub2api/compare/v0.2.27...v0.2.28)

- 跨平台账号池（Composite）与 Ollama Cloud 独立平台合入：组合分组在保留 Geili `TargetGroupID` 显式选组与模型广场发现的基础上支持多平台候选池调度；Ollama Cloud 新增 `243_ollama_cloud_channel_monitor_provider.sql` 约束放宽迁移，既有 360 份 SQL 迁移逐字节保持一致，合并后共 361 份迁移。
- 网关协议与性能改进合入：Codex 请求 zstd 压缩（默认关闭）、上游 JSON gzip 压缩白名单（`gateway.upstream_gzip_request_hosts`，默认关闭）、Chat Completions 转 Anthropic 自动提示词缓存、GPT Image 2.6 统一生图输入、OpenAI 大请求零拷贝内容哈希、WebSocket 有界并发等待队列与容量降载重试剥离均合入；Geili 的 Anthropic 严格透传（保留原始 query 且拒绝非 Anthropic 账号无 `base_url` 回落官方主机）、共享恢复窗口、OpenAI 加密续接与槽位忙碌重排、持久唯一结算凭证与自然排空继续生效。
- Gemini 联网搜索与 `groundingMetadata` 兼容接入：Geili 原生 Gemini OpenAI 文本适配器补齐 `web_search` / `web_search_preview` / `web_search_options` 到 `google_search` 的转换，以及 `groundingMetadata` 到 Responses `web_search_call` / `url_citation` 与 Chat Completions `annotations` 的映射；保留 Geili 无状态 Gemini `/v1/responses` 契约（出网前明确拒绝 `store: true`、`previous_response_id`、非法工具类型与非法 Schema）。
- 安全修复与依赖升级合入：自定义 API Key 统一返回 `400 API_KEY_UNAVAILABLE`，升级前端 `vue-i18n` 与 `dompurify`；`0.2.27-geili.2` 全部四类管理密钥纵深安全防线（高危管理接口强制真人 JWT 会话、用户 Key 脱敏与防管理员提权、`base_url` 主机劫持保护、S3 与代理 SSRF 封堵）完整保留。
- OpenAI Responses 仅输出思考项的空回复判定与 Geili 合法空 `output: []` 完结判定兼容并存；OpenAI `cyber_policy` 计费合并进 Geili 强制用量队列，避免重复记账。

候选 revision、镜像与验收状态见 [发布记录](../../RELEASES.md)。
