# 变更审计（diff-audit）

提供 `/diff-audit` 斜杠命令，统计当前工作区的 Git 增删行数并输出受控 `diff_summary` 卡片。

## 用法

- `/diff-audit`：汇总工作区、暂存区与未跟踪文件的全部变更。
- `/diff-audit --staged`：只审计暂存区变更。
- `/diff-audit origin/main`：对比指定分支或提交基准。
