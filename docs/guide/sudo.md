# sudo 授权机制（插件注册请求途径）

内核内置 sudo 授权模块，用来承载**需要额外授权的高危操作**。插件不自行发放权限，而是通过 SDK 注册两类项：

1. **sudo_require 触发项**：能力插件声明自己的工具在什么情况下需要 sudo，并在工具执行体中调用 `Sudo().Require(...)`；
2. **sudo 授权请求途径（provider）**：任何插件都可以像注册 outputch 一样注册自己的请求工具，提供发起通知与验证方法。

内核统一负责每 agent 实例的 sudo 栈、请求幂等、超时、批量验证、票据与自动重跑。

## 三种 agent 状态

配置项 `core.sudo.mode`：

| 模式 | 行为 |
| --- | --- |
| `full`（默认） | 完整模式：不拦截、不压栈、不请求授权 |
| `observe` | 观察模式：记录命中审计但不拦截，原调用继续执行 |
| `auth` | 授权模式：触发 `sudo_require` 后压栈挂起，只暴露授权途径工具，验证通过后自动重跑原调用 |

授权项启停由 `core.sudo.enabled_items` 控制，逗号分隔 `<plugin>.<item>`（支持尾部 `*`，如 `cmd.*`）；默认空=不启用任何项。授权超时由 `core.sudo.timeout` 控制，默认 `10s`；触发项也可在 `SudoRequireDef.Timeout` 单独声明。

## 能力插件：注册触发项并返回 sudo_require

```go
func (p *Plugin) Start(s *sdk.PluginSDK) error {
    if err := s.RegisterSudoRequire("cmd_run", sdk.SudoRequireDef{
        Description: "命令调用 sudo 时需要授权",
        Timeout:     "10s", // 省略使用全局默认 10s
    }); err != nil {
        return err
    }
    s.RegisterTool("cmd_run", sdk.ToolDef{ /* ... */ }, func(args map[string]interface{}) (interface{}, error) {
        if needsSudo(args) {
            if res, required := s.Sudo().Require(args, "cmd_run", "命令调用 sudo"); required {
                return res, nil // 直接返回，不执行原操作
            }
        }
        // 授权后内核会带旁路授权重跑原调用；Require 返回 required=false，继续正常执行
        return runCommand(args)
    })
    return nil
}
```

- 同一授权项重复触发/重复调用保持幂等；
- 未启用或 `observe` 模式的项不会压栈；内核记录后带授权旁路重跑原调用；
- `auth` 模式启用项会被压入该 agent 实例的 sudo 栈，挂起原调用。

## 授权途径插件：像注册 outputch 一样注册 provider

任何插件都可以注册一个或多个 provider，暴露给模型的是普通工具（`sudo_request_<name>`），但内核会标记为授权途径工具：只有在 sudo 栈活跃时暴露；`full`/空栈时不暴露。

```go
s.RegisterSudoProvider("webui", sdk.SudoProviderDef{
    Description: "在 WebUI 弹出人工确认",
    // ToolName 留空默认 sudo_request_webui；也可显式指定
    Parameters: map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{},
    },
}, func(args map[string]interface{}) (interface{}, error) {
    reqs := s.Sudo().Requests(args) // 内核下发给本次调用的一批待验证请求
    for _, req := range reqs {
        // req.ID / req.BatchID / req.FrameID / req.AgentID / req.Plugin / req.Item / req.Target / req.Tool / req.Reason / req.Arguments
    }
    // 发起通知/弹窗；可立即或异步在用户确认后调用 Resolve：
    // s.Sudo().Resolve(req.ID, sdk.SudoDecision{Approved: true, Reason: "..."})
    return map[string]interface{}{"status": "pending"}, nil
})
```

异步 provider 在用户操作完成后（如 WebUI/QQ/设备的回调）调用：

```go
s.Sudo().Resolve(requestID, sdk.SudoDecision{Approved: false, Reason: "用户拒绝"})
```

约束：

- `Resolve` 只接受本插件自己发起的请求（内核按真实插件名校验）；
- provider 不能签发票据；票据/栈状态由内核维护；
- 插件禁用/卸载/重载会取消它的在途请求并移除它注册的 require 项；
- 外部 proc 插件通过 `sudo.registerRequire` / `sudo.resolve` RPC 使用同一套能力（CapCore）。

## 栈、超时、批量与自动重跑

- 触发后，被挂起的原调用压入**该 agent 实例持有**的 sudo 栈（不跨 agent、不继承给子 agent）。
- 压栈后模型可见工具只剩当前可用授权途径工具；agent 可选一个或多个途径发送请求。
- 多途径并发请求同一栈帧时：第一个通过的生效，其余取消/忽略，晚到结果不生效；重复请求幂等。
- 并发/顺序触发的多个 `sudo_require` 各自压栈，只保证栈写入互斥安全，**不保证压栈顺序等于模型书写顺序**；每帧有唯一 `FrameID`，provider 请求、验证结果和自动重跑结果都按帧 ID 配对，不依赖顺序；provider 一次可拿到多帧请求（批量验证）。
- 授权超时默认 10s：超时取消在途请求并返回错误要求重新选择途径；原调用留在栈上等待重新授权。
- 任一帧验证通过后：弹出该帧并**自动重新执行原工具调用及原参数**，结果回填；不需要模型再次手动调用。
- 执行中发生 LLM 源错误：立即清空该 agent 的 sudo 栈、取消在途请求，恢复空栈与完整工具表。

## 安全边界

- sudo 不能绕过静态 security profile / grant / deny；只处理策略允许且已启用的授权项。
- `full` 模式通过参数旁路授权（插件 `Require` 判定），不会创建栈；`observe` 只记录审计。
- `auth` 模式未启用的授权项不拦截；未注册的 `sudo_require` 项会明确报错。
- 状态可通过内核状态段 `sections.sudo` 查看：模式、栈深度/帧、待处理请求数、观察命中数。
