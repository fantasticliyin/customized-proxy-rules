# 原生规则校验与发布依据

## 锁定版本实测

本地缓存的两个压缩包 SHA-256 与 `tools/rule-patcher/toolchain.lock.yaml` 一致。使用缓存中的 Mihomo v1.19.30 和 sing-box v1.13.19 在临时目录验证以下行为。

- Mihomo 用文件型 Classical text provider 引用含 `PROCESS-NAME-WILDCARD,*telegram*` 的文件，`-t` 返回 0。添加 `BAD-RULE,foo` 后，文件型检查仍返回 0，未报告该行。
- 改为 `type: inline`、`behavior: classical` 的 payload，使用 `RULE-SET,apps,DIRECT` 引用。合法样例无警告，混有错误行时退出码仍为 0，但输出包含 `level=warning` 和 `parse classical rule [BAD-RULE,foo] error`。将错误行附加 DIRECT 作为顶层路由时返回 1。优先用 Classical 解析器和完整诊断，避免手工改写复杂规则。
- sing-box 编译 `{"version":4,"rules":[{"process_name":["test-process"]}]}` 成功。反编译后版本为 2，单元素数组变成字符串，进程名保留。用例按语义断言。将字段改成 `process_name_wildcard` 时编译器报 unknown field，返回 1。

参考 [Mihomo 规则集合内容](https://wiki.metacubex.one/config/rule-providers/content/)、[规则集合配置](https://wiki.metacubex.one/config/rule-providers/)、[sing-box Headless Rule](https://sing-box.sagernet.org/en/docs/configuration/rule-set/headless-rule/) 和 [Source Format](https://sing-box.sagernet.org/configuration/rule-set/source-format/)。

## 仓库约束

- `tools/rule-patcher/internal/rulescsv/read.go` 的 LoadTree 只访问 geosite/geoip 下的 new/patch。原生规则无需进入 CSV 读取器。
- `.github/workflows/release.yml:14` 和 `:61` 分别决定触发路径和 git ls-files 输入。`tools/rule-patcher/cmd/rule-patcher/main.go:137` 会重新计算并对照传入哈希。`:691` 的 hashPublicationInputs 遍历整个 rules，`:674` 的自定义配置分支调用 HashTree。仅改工作流会导致构建拒绝哈希。保留通用 HashTree 对整棵树的语义。
- `tools/rule-patcher/cmd/rule-patcher/main_test.go:51` 已有触发路径和输入范围一致性检查，需扩展覆盖实际哈希。
- `internal/toolchain.Prepare` 当前包含 GeoData converter 编译。原生规则只需锁文件中的两个内核。可复用现有下载、校验及解包函数，独立准备两个内核。
