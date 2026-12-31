# Mihomo 和 sing-box 原生规则集

每个主题对应一个可独立订阅的文件。先在 [native-rules 分支](https://github.com/fantasticliyin/customized-proxy-rules/tree/native-rules) 中打开所用内核的目录，选择已发布的文件。首次发布正式规则后，分支和订阅地址才会生效。

| 内核 | 订阅文件 | 配置格式 |
| --- | --- | --- |
| Mihomo | `mihomo/<topic>.list` | Classical 文本 |
| sing-box | `sing-box/<topic>.srs` | 二进制规则集 |

## 订阅

将示例中的 `<topic>` 替换为文件名去掉扩展名后的部分。两个内核的主题可以不同。
示例将匹配的连接设为直连。合并到已有配置时，请将规则放在兜底规则之前，并按需更换出站策略。

### Mihomo

将 `apps` 加入 `rule-providers`，再将 `RULE-SET` 条目加入 `rules`。

```yaml
rule-providers:
  apps:
    type: http
    behavior: classical
    format: text
    url: "https://raw.githubusercontent.com/fantasticliyin/customized-proxy-rules/native-rules/mihomo/<topic>.list"
    interval: 86400
rules:
  - RULE-SET,apps,DIRECT
```

### sing-box

将规则集和路由分别加入 `route.rule_set` 和 `route.rules`。已有直连出站时，可直接引用它的标签。

```json
{
  "route": {
    "rule_set": [{
      "type": "remote",
      "tag": "apps",
      "format": "binary",
      "url": "https://raw.githubusercontent.com/fantasticliyin/customized-proxy-rules/native-rules/sing-box/<topic>.srs"
    }],
    "rules": [{"rule_set": "apps", "action": "route", "outbound": "direct"}]
  },
  "outbounds": [{"type": "direct", "tag": "direct"}]
}
```

## 添加规则

在 [main 分支的 rules/native/](https://github.com/fantasticliyin/customized-proxy-rules/tree/main/rules/native) 中为目标内核添加源文件。以下是两个独立的编写示例，可按需选择其中一个。

**Mihomo** 的 `mihomo/<topic>.list` 每行写一个匹配条件，出站策略由订阅方指定。

```text
PROCESS-NAME-WILDCARD,*telegram*
PROCESS-NAME,curl
```

**sing-box** 的 `sing-box/<topic>.json` 使用 Headless Rule，工作流会将其编译成 SRS。

```json
{
  "version": 4,
  "rules": [{"process_name": "curl"}]
}
```

在仓库根目录运行 `go -C tools/rule-patcher run ./native` 校验源文件。推送到 `main` 后，GitHub Actions 校验通过才会更新订阅文件。两个目录都没有正式规则时，工作流跳过发布，并保留已有快照。

详见[文件命名、测试与发布说明](https://github.com/fantasticliyin/customized-proxy-rules/blob/main/tools/rule-patcher/docs/rules.md#内核原生规则)。
