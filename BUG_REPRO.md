# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

有个接口会把服务打崩，请帮我修复。

调度台上把黑启动编号填错，调 POST /api/gridsyncs 提交 {"black_start_id":"bs-does-not-exist"}，请求没有任何响应就被断开（curl 报 exit 52 empty reply from server），服务端日志只留下一行：

  http: panic serving 127.0.0.1:38240: runtime error: invalid memory address or nil pointer dereference

进程本身没退，之后 GET /healthz 还是 200，但这一次并网申请彻底丢了、调度员什么提示都拿不到。

对比：不带 black_start_id（提交 {}）的独立同期操作正常返回 201；填一个已经 completed 的真实黑启动编号也正常返回 201；其它实体查不到时接口都能正常返回 404，例如 GET /api/cabins/不存在 → 404 store: not found。

期望：绑定不存在的黑启动编号时要返回 404，并且错误链里能用 errors.Is 判出 store 的 not found，不能让请求 panic。修复后请保证 go test ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t009-02
- 仓库地址：https://github.com/11DingKing/go-eb409f-t009-02.git
- parent SHA：fffb5230771a15c91c3efbd885f327250ce48a3f

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t009-02.git bug-repro
cd bug-repro
git checkout --detach fffb5230771a15c91c3efbd885f327250ce48a3f
go test ./... -run "^TestGridSync_InitiateWithUnknownBlackStartReportsNotFound$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestGridSync_InitiateWithUnknownBlackStartReportsNotFound$" -count=1 -v
?   	github.com/ejinagrid/ejinagrid/cmd/ejinagrid	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/api	0.073s [no tests to run]
?   	github.com/ejinagrid/ejinagrid/internal/clock	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/domain	0.078s [no tests to run]
=== RUN   TestGridSync_InitiateWithUnknownBlackStartReportsNotFound
    gridsync_unknown_blackstart_test.go:18: initiating a grid sync for an unknown black start panicked: runtime error: invalid memory address or nil pointer dereference
--- FAIL: TestGridSync_InitiateWithUnknownBlackStartReportsNotFound (0.01s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/service	0.062s
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/store	0.090s [no tests to run]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/worker	0.069s [no tests to run]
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
$ go test ./... -run "^TestGridSync_InitiateWithUnknownBlackStartReportsNotFound$" -count=1 -v
?   	github.com/ejinagrid/ejinagrid/cmd/ejinagrid	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/api	0.004s [no tests to run]
?   	github.com/ejinagrid/ejinagrid/internal/clock	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/domain	0.002s [no tests to run]
=== RUN   TestGridSync_InitiateWithUnknownBlackStartReportsNotFound
    gridsync_unknown_blackstart_test.go:18: initiating a grid sync for an unknown black start panicked: runtime error: invalid memory address or nil pointer dereference
--- FAIL: TestGridSync_InitiateWithUnknownBlackStartReportsNotFound (0.00s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/service	0.003s
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/store	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/worker	0.003s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./... -run '^TestGridSync_InitiateWithUnknownBlackStartReportsNotFound$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./... 与 go vet ./... 通过
不存在的黑启动编号：不 panic、返回错误且 errors.Is(err, store.ErrNotFound) 为真、HTTP 404；空 black_start_id 与合法 completed 黑启动仍返回 201；不得修改或跳过既有测试
