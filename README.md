# customized-proxy-rules

本仓库以少量 CSV overlay 维护自定义 GeoSite / GeoIP 规则，并持续基于
[`MetaCubeX/meta-rules-dat`](https://github.com/MetaCubeX/meta-rules-dat) 发布的
V2Ray GeoData 生成同一版本的 Mihomo DAT、MetaDB 与 sing-box SRS。

GeoData 构建流程为上游 `geosite.dat` / `geoip.dat` → 语义 Patch → 最终 DAT →
`geoip.metadb` / 逐分类 sing-box JSON → SRS。MetaDB 与 SRS 都从 Patch 后 DAT
派生；仓库不会复制或重新运行上游完整规则构建工程。

## 获取产物

GitHub Release 是不可变的审计与回滚来源，包含：

- `geosite.dat`、`geoip.dat`、`geoip.metadb`
- `srs.tar.gz`
- `manifest.json`、`SHA256SUMS`

`release` 分支是 latest-only 的干净快照，提供 `geosite/<category>.srs`、
`geoip/<category>.srs` 及对应 manifest/checksum。Release tag 格式为
`u<upstream-release-id>-c<12位本仓库commit>`。

Mihomo 可将 Release 中的 DAT 配置为 GeoData 数据源，也可直接使用保留相同
GeoIP 分类的 MetaDB；sing-box 可直接把
`release` 分支中的单分类 `.srs` 配置为远程 rule-set。使用前应按
`SHA256SUMS` 校验文件。

使用 DAT 时启用 GeoData 模式：

```yaml
geodata-mode: true
geox-url:
  geoip: https://github.com/fantasticliyin/customized-proxy-rules/releases/latest/download/geoip.dat
  geosite: https://github.com/fantasticliyin/customized-proxy-rules/releases/latest/download/geosite.dat
```

只需要 GeoIP MetaDB 时关闭 GeoData 模式并配置 `mmdb`：

```yaml
geodata-mode: false
geox-url:
  mmdb: https://github.com/fantasticliyin/customized-proxy-rules/releases/latest/download/geoip.metadb
```

## 内核原生规则

进程名、路径和端口等规则按内核独立维护。首次提交有效的正式规则后，工作流会
创建 `native-rules` 分支。下表中的 `<topic>` 代表实际发布的主题名。

| 内核 | main 源文件 | native-rules 订阅路径 |
| --- | --- | --- |
| Mihomo | `rules/native/mihomo/<topic>.list` | `mihomo/<topic>.list`（Classical text） |
| sing-box | `rules/native/sing-box/<topic>.json` | `sing-box/<topic>.srs`（binary） |

两个目录都为空时，工作流运行自测并跳过发布。若已有快照，订阅仍能获取上次
发布的内容。参见[原生规则订阅和编写示例](rules/native/README.md)。

## 维护规则

GeoData 的 CSV 存放在 `rules/geosite/` 和 `rules/geoip/` 下的 `new/` 与
`patch/` 目录中。仅修改 `rules/native/` 时，工作流只构建原生规则。
语法与工具用法见 [rule-patcher 文档](tools/rule-patcher/docs/rules.md)。

自动任务在每小时第 17 分钟检查上游，也可手工指定上游 Release database ID。
GitHub 可能延迟定时任务；公开仓库长时间无活动时 GitHub 也可能停用 schedule，
这不是准点 SLA。

## 来源与许可证

上游数据来自 `MetaCubeX/meta-rules-dat`，转换器来自 MetaCubeX，SRS 使用
sing-box 官方编译器生成。产物 manifest 和 Release notes 会保留来源、版本与
校验信息。本仓库整体使用 `GPL-3.0-only`，详见 [LICENSE](LICENSE)。
