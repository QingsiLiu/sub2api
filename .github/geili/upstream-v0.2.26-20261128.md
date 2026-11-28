# 上游 v0.2.26 合并记录

官方正式版于 2026-11-28 16:23（Perth）发布，固定 revision `9494105c7e350937a61bd78b3f913a5a10867f58`。相对 `v0.2.25` 有 152 个提交、201 个文件。本轮合并到 `geili/main`，继承固定生产 `0.2.21-geili.3` 和前一 Stage `0.2.25-geili.1`。[官方发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.26) · [上游差异](https://github.com/Wei-Shaw/sub2api/compare/v0.2.25...v0.2.26)

- Chat、Responses 与 Anthropic 桥接修复并行工具、对象型参数和截断终止。合入 Claude 思考用量和原生 Anthropic 中断前上报量。上游跨分片还原会改写正文及工具参数字面量，沿用 Geili 仅还原协议字段的规则。继续由 Geili 完整 SSE 校验和持久结算接管成功与失败边界；严格 Anthropic 路径保留原始业务数据和身份头规则。
- Antigravity 配额耗尽后切换账号，耗尽池按上游规则返回 503/502。OpenAI 仅支持 Chat 的账号遇到本地工具能力限制可换号，最终仍保留明确客户端错误。传输冷却区分网络不可达与代理认证，保留 Geili 请求恢复预算与更长现有封锁。
- Codex 可声明图片输入模型。渠道可选择向用户显示实际响应模型，默认关闭。后台补充代理出口、上游错误次数和用量用户名等信息，并保留二开的邀请录入及选组信息。
- Kimi `k3.1-pro` 增加官方参考定价和路由支持。现有 Geili 渠道覆盖、订阅和余额倍率及唯一结算仍走原有路径。相对前一 Stage 的 360 份 SQL 字节完全一致。
- 官方控制台更新继续受 Geili 禁用守卫保护。固定镜像、阶段状态和验证结果见 [RELEASES.md](../../RELEASES.md)。
