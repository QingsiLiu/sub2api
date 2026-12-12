# 上游 v0.2.29 合并记录

官方正式版于 2026-12-12 17:32 AWST 发布。标签提交 `b0d97176144fddc6e860a011bb43e10397650165`，相对 v0.2.28 共 23 个提交，涉及 88 个文件。Geili 合并以固定生产 `0.2.28-geili.2`（`c89b56fc493d094151afc7457447a5a52500c524`，及其发布记录提交 `4083eb27f574c1e36e49ef8166c534135738e796`）为祖先。[官方发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.29) [上游差异](https://github.com/Wei-Shaw/sub2api/compare/v0.2.28...v0.2.29)

- GPT-6.3 Astra 全链路支持与官方定价合入：接入 `gpt-6.3-astra`（含日期快照与推理强度后缀）、Codex v0.177.3 元数据与基础提示词、不兼容采样参数清理与 `none`/`minimal` 拒绝、内置定价与 Codex 订阅长上下文附加费豁免，以及分组 `max_reasoning_effort` 对持久推理模式与 `configuration_update` 的统一上限策略；`max` 推理强度默认原样保留，仅 `gpt-5`～`gpt-5.5` 等旧型号继续归一化为 `xhigh`。前端白名单同时保留上游新增的 `gpt-6.3-astra` 与 Geili 的 `gpt-reserve`。
- OpenAI API Key 自定义中转档位计费开关合入：支持在创建、编辑、批量编辑、CRS 同步与账号 `extra` 中配置 `openai_ignore_default_service_tier_downgrade`（默认关闭，仅对非官方自定义地址生效，变更地址或切回官方地址自动清理）；与 Geili `0.2.27-geili.2` 四类管理密钥纵深安全防线（单账号与批量 `base_url` 主机劫持保护、外部供号保护）顺序兼容并完整保留。同步适配 Geili `credential_billing_snapshot_geili.go`，在冻结凭据计费事实时仅保存布尔标量 `ignoreDefaultServiceTierDowngrade` 而不保留凭据或 `base_url`，确保中转降级开关在异步结算快照下正常生效且中途改配置不重算已消费轮次。
- API 契约与目录同步：`backend/internal/server/api_contract_test.go` 的 `openai_sync_model_candidates` 预期列表同步纳入 `gpt-6.3-astra`。
- OpenAI OAuth 自动使用重置卡分窗口触发与转发模型冷却修复合入：支持独立勾选 5h / 7d 触发条件并同步扩展调度缓存字段投影；修复模型映射或透传模式下按实际转发模型写入的冷却在调度时未生效的问题，同时保留 Geili 的 OpenAI 加密续接与槽位忙碌重排。
- 安全与依赖升级合入：升级 Go 至 `1.27.5` 与 `golang.org/x/net` 至 `v0.64.0`（修复 `GO-2026-7052`），保留 Geili 对 `golang.org/x/sys`（升级至 `v0.50.0`）的直接依赖并同步清理 `go.sum`；三个 Dockerfile、CI 工作流与 `DEV_GUIDE.md` 同步升级。
- Geili 既有能力与迁移完整保留：`0.2.28-geili.2` 三项修复（Gemini 4 `xhigh` 识别与定价、保存备份 S3 自动刷新异步生图对象存储缓存、异步生图延后至 R2 转存成功后再提交扣费）、管理密钥纵深安全防线、持久唯一结算、独立订阅与自然排空均原样保留；无新增或修改 SQL 迁移，361 份迁移逐字节一致。

候选 revision、镜像与验收状态见 [发布记录](../../RELEASES.md)。
