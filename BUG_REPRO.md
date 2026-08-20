# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

心理咨询师账号本应只做辅导和查看，却能调用规则创建接口，把骑手诉求重新分到别的部门。先不要修改代码，请从角色权限集合追到路由注册，定位涉及的 Go 文件、符号和完整失效原因，并用定向与全量回归证据完成诊断。

## 含 Bug 版本

- 仓库：11DingKing/rider-rights-task-20
- 仓库地址：https://github.com/11DingKing/rider-rights-task-20.git
- parent SHA：3c21b9d44fe1be3f2cd21ff24e3c791387d0dccc

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/rider-rights-task-20.git bug-repro
cd bug-repro
git checkout --detach 3c21b9d44fe1be3f2cd21ff24e3c791387d0dccc
go test ./internal/auth -run "^TestCounselorCannotManageDispatchRules$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/auth -run "^TestCounselorCannotManageDispatchRules$" -count=1
--- FAIL: TestCounselorCannotManageDispatchRules (0.00s)
    task20_test.go:8: counselor was allowed to manage dispatch rules
FAIL
FAIL	riderguard/internal/auth	0.028s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/auth -run "^TestCounselorCannotManageDispatchRules$" -count=1
--- FAIL: TestCounselorCannotManageDispatchRules (0.00s)
    task20_test.go:8: counselor was allowed to manage dispatch rules
FAIL
FAIL	riderguard/internal/auth	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

先不要修改目标仓库代码。必须准确说明 internal/auth/rule_permission.go 的 RuleManagerRoles 如何把咨询师纳入权限集合，以及 internal/httpapi/server.go 的 setupRouter 如何将该集合应用到规则创建接口，结论包含具体文件、符号和完整因果机制；定向验证、相关包测试和全量回归结果必须与结论一致；诊断结束时目标仓库代码、测试和配置零改动，不得删除、跳过或削弱测试。
