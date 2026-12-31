# 实施与验证计划

## 实施顺序

1. 在 main 的两个正式目录添加 .gitkeep。先收窄 GeoData 的触发路径、工作流哈希与 Go 哈希，更新 TestWorkflowTriggerAndHashScopesStayAligned。用临时仓库对比 git ls-files 和 Go 计算结果，验证 native 变动不影响 GeoData，geosite 和 geoip 变动均改变哈希。覆盖自定义配置分支。
2. 复用 toolchain.lock.yaml 与内核准备函数，在 tools/rule-patcher/native/ 实现构建入口。隔离测试样例、正式源目录和快照。覆盖两侧为空、单侧有规则、错误扩展名、链接、缺失目录、无有效规则和编译失败。
3. 使用锁定的两个内核跑正反例。验证 Mihomo 接收进程名通配符、文件内容原样保留、混入错误行被拒绝。验证 sing-box 反编译后仍保留进程名，未知字段被拒绝。CI 必须执行真实工具用例。
4. 增加独立工作流和可本地验证的发布步骤。在临时 bare Git 远端覆盖初次空输入、首发、相同树重跑、主题删除、最后一条删除、混合失败、过期运行及引用冲突，逐次核对目标树和引用。检查 main、release 及 tags 不受原生发布影响。
5. 更新 README 与工具说明，写明添加规则、两种订阅模板、空目录行为、手工重试与恢复。核查实际发布路径和文档一致。

## 验证命令

在仓库根执行。原生集成测试使用已校验的锁定工具，测试推送只指向临时本地仓库。

```sh
go -C tools/rule-patcher test -count=1 ./native/...
go -C tools/rule-patcher test -race -count=1 ./...
go -C tools/rule-patcher vet ./...
git diff --check
```

检查两份 workflow 的 YAML 和触发范围，确认正式空目录时自测仍执行、发布步骤明确跳过。首次部署可能因 GeoData 自身工作流或共享代码变化而触发一次重建。

## 评审和恢复

- 重点审查 release.yml 与 main.go 中的范围一致性、Mihomo 返回成功却有警告的路径、原生发布远端和写权限。
- 发布失败时核实远端分支状态，按 design.md 的恢复方案处理。
- 实施前核对规划评审结果和两份上下文清单。
