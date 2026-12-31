# 原生规则独立发布设计

## 源文件与输出

在 main 的 `rules/native/mihomo/`、`rules/native/sing-box/` 各保留一个 .gitkeep。允许两侧主题集合不同。只接受对应扩展名的普通文件，拒绝符号链接、异常层级、空规则集和重复输出路径。区分缺失源目录与只有占位文件的有效空目录，避免意外覆盖。

| 输入（相对 rules/native/） | 校验与构建 | 输出（相对 native-rules 分支根） |
| --- | --- | --- |
| mihomo/<主题>.list | Classical text 语法校验，逐字节复制 | mihomo/<主题>.list |
| sing-box/<主题>.json | 官方 rule-set compile 后 decompile 验证 | sing-box/<主题>.srs |
| README.md | 有正式规则时原样复制，排除在规则计数之外 | README.md |

产物 URL 模板为 `https://raw.githubusercontent.com/fantasticliyin/customized-proxy-rules/native-rules/<内核>/<文件>`。文档用占位符标明首次正式发布后可用。

## 构建与校验

- 在现有 Go 模块下使用 `tools/rule-patcher/native/` 作为独立入口，复用锁文件及内核下载校验逻辑。运行时仅准备两个内核，跳过上游 GeoData 和转换器。测试数据放在该入口的 testdata，分别使用临时输入、输出与临时 Git 远端。
- Mihomo 逐文件读取有效规则行，保留原始字节用于发布。序列化为隔离配置的 Classical inline payload，引用对应 RULE-SET。检查 `mihomo -t` 退出码和解析诊断，错误、规则被忽略的警告或诊断读取不完整均应失败。用真实文件 provider 做消费测试。混合合法及非法行必须失败，详见 research/native-rules.md。
- sing-box 要求有效的非空规则数组。编译后重新解码，并确认规则有效且非空。用测试查询具体匹配字段，允许官方工具归一化 JSON。
- 两个内核共用一个临时快照。全部文件校验成功且输出路径集合与输入映射一致后才可推送。报错带相对路径、可取得的行号和内核诊断。

## 触发和隔离

- 新增 `.github/workflows/native-rules.yml`。main 上原生源文件、构建入口、该工作流或依赖的锁文件及共享工具变动时触发，支持手工运行。发布仅允许 main，独立并发组串行执行。每次运行先用测试样例验收流程，再从正式源目录重新构建。
- GeoData 的 push 路径和 git ls-files 中将规则范围收窄到 `rules/geosite`、`rules/geoip`。Go 端生产哈希保持相同路径、排序及编码，定制配置的规则哈希也排除 native。仅修改原生规则或原生专用入口时不会引起 GeoData 重建。首次修改 release.yml 和共享代码本身会改变 GeoData 发布输入。
- 正式输入为零时记录跳过原因，首次运行不创建远端分支。已有快照时保留它并明确提示，删除最后一条规则不会自动清空线上订阅。只剩一个内核时按实际源文件完整更新。

## 发布与恢复

- 使用同一次运行中已校验的完整产物树。写权限限定到发布步骤所在的作业。通过独立 Git 索引或临时工作区构建快照，排除占位文件、夹具、配置和其他工作区内容。
- 目标为 `refs/heads/native-rules`。比较树，相同则跳过。有变化时用上次分支提交作为父提交，首次发布使用独立根提交。记录来源 SHA。核对当前 main 的相关输入仍与构建版本一致，防止过期重跑覆盖新版。基于预期旧引用进行单分支更新，远端发生并发变更时拒绝覆盖。
- 推送前失败时保留旧版本。推送结果不明确时重新读取远端引用核对，避免盲目重推。可在 main 回退对应源文件后重新构建。全量撤下需单独处理。
