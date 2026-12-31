# 在 native-rules 分支发布 Mihomo 和 sing-box 原生规则集

## Goal

首版交付 Mihomo 和 sing-box 原生规则集的构建、校验和独立发布机制。后续维护者只需向对应目录提交正式规则，用户即可按主题订阅进程、路径、端口等匹配条件。

## Background

- 当前 CSV 加载器只处理 GeoSite 和 GeoIP，SRS 从最终 DAT 派生。现有 `release` 分支用于分发 GeoData 派生的 SRS。
- Mihomo Classical 支持 `PROCESS-NAME-WILDCARD`。sing-box Headless Rule 的 `process_path_regex` 匹配完整路径，无法直接替代进程名通配符。
- 现有 GeoData 工作流将整个 `rules/` 纳入推送触发范围和发布输入哈希（`.github/workflows/release.yml:14`、`:61`），两处范围由 `tools/rule-patcher/cmd/rule-patcher/main_test.go:51` 共同检查。

## Requirements

- 在 `main` 的 `rules/native/` 目录按内核维护源文件，发布分支名为 `native-rules`。
- Mihomo 使用 `rules/native/mihomo/<主题>.list`，校验后原样发布为 `mihomo/<主题>.list`，供 Classical 文本规则集订阅。
- sing-box 使用 `rules/native/sing-box/<主题>.json`，通过官方工具编译后发布为 `sing-box/<主题>.srs`。
- 允许各内核独立定义主题及匹配条件。各自使用原生语法，支持只在单一内核中存在的规则。
- 首版用隔离的测试样例验证完整流程。正式目录为空时，工作流应成功完成自测并跳过公开发布。首次正式发布由后续规则提交触发。
- 原生规则独立校验及发布。仅修改原生规则时，GeoData 的推送触发条件和发布输入哈希均应排除这些变更。

## Acceptance Criteria

- [x] Mihomo 能以 `behavior: classical`、`format: text` 加载包含 `PROCESS-NAME-WILDCARD` 的测试规则集。
- [x] sing-box 能编译并重新读取含 `process_name` 的测试规则集，保留匹配条件。
- [x] 在临时 Git 远端验证首发、更新、删除单个主题和重复运行。只提供一个内核的规则也能成功发布。目标树只包含正式产物和使用说明。
- [x] 在 `rules/native/README.md` 说明两个内核的用法，随非空快照同步至发布分支根目录。README 不计入规则数量。
- [x] 正式输入为空时自测通过，远端分支状态保持原样。测试样例和占位文件不会进入订阅目录。
- [x] 包含错误行的混合规则集或任一内核构建失败时，工作流报告具体文件并保留上一次成功快照。
- [x] 仅更新 `rules/native/**` 时，GeoData 工作流不会因推送启动，相同上游版本下的定时检查仍能快速退出。
- [x] 用户文档给出两个内核各自的源文件路径、订阅地址和引用示例。

## Out of Scope

- 正式规则内容与主题选择、统一 DSL、跨内核自动翻译、将原生规则写入 DAT、MetaDB 或现有 `release` 快照。
