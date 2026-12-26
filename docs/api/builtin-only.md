<!-- 本页由 tools/apidoc/gensite 从源码生成，请勿手改；要改文档就改 sdk/*.go 的注释。 -->

# 仅内置插件可用的 API

这些 API **存在于公开 SDK 包里**，但在外部（第三方）插件的运行路径上不可用：要么桥接运行时根本不注入它（拿到 nil），要么内核会拒绝/降级。列在这里是为了让边界显式——而不是让你在运行时才发现拿不到。

判断依据全部来自源码与 `hmapdev` 桥接模板，逐条记在每条说明里。

### `PriorityL4`

!!! warning "仅内核内置插件可用"
    L1..L3 任何插件可声明；L4 只有内核级插件可用，外部插件声明会被内核夹到 L3。

```go
const PriorityL4
```

PriorityL4 仅内核级（内置）插件可用；外部插件声明会被夹到 L3。

<small>`plugin.go:250`</small>

### `PluginSDK.AgentTypes`

!!! warning "仅内核内置插件可用"
    桥接模板不注入 SetAgentTypeRegistrar（grep = 0）；子 agent 类型注册面仅内置插件可用。

```go
func (s *PluginSDK) AgentTypes() AgentTypeAPI
```

Events returns the event subscriber for listening to kernel events (may be nil if not available).
AgentTypes 返回**子 agent 类型注册面**（内置插件专用）。
★ 只有内置插件（线程化、同地址空间）能真正注册成功：

	载荷要携带真正的 Go 函数值，跨进程插件结构上送不进。
	内核侧还会再查一次 IsBuiltinPlugin（运行期事实，静态策略表表达不了）。

<small>`plugin.go:763`</small>

### `PluginSDK.Events`

!!! warning "仅内核内置插件可用"
    SetEventSubscriber 在 proc_main.go.tmpl 中无调用点（grep = 0）⇒ 外部插件 Events() 恒为 nil；外部插件订阅事件由桥接运行时通过 events.subscribe RPC 完成，Lua 插件走内部 SDK。

```go
func (s *PluginSDK) Events() EventSubscriber
```

<small>`plugin.go:816`</small>

### `PluginSDK.KernelControl`

!!! warning "仅内核内置插件可用"
    桥接模板不注入 SetKernelControlAPI；内核生死控制仅内置插件可用。

```go
func (s *PluginSDK) KernelControl() KernelControlAPI
```

KernelControl returns the kernel control API (restart / shutdown).
可能为 nil（宿主没接这条通道，或插件没有 kernel-control 能力组）。
调用方必须判 nil —— 拿到 nil 时应当如实告知用户"当前环境不支持"，
而不是假装点了没反应的按钮还能用。

<small>`plugin.go:1196`</small>

### `PluginSDK.SetAgentTypeRegistrar`

!!! warning "仅内核内置插件可用"
    桥接模板不注入 SetAgentTypeRegistrar；子 agent 类型注册面仅内置插件可用。

```go
func (s *PluginSDK) SetAgentTypeRegistrar(r AgentTypeRegistrar, u AgentTypeUnregistrar)
```

SetAgentTypeRegistrar 由**运行时**注入注册口（插件业务代码不用调它）。

<small>`plugin.go:768`</small>

### `PluginSDK.SetEventSubscriber`

!!! warning "仅内核内置插件可用"
    同上：桥接模板不注入 SetEventSubscriber。

```go
func (s *PluginSDK) SetEventSubscriber(es EventSubscriber)
```

<small>`plugin.go:1163`</small>

### `PluginSDK.SetOutputChannelUnregistrar`

!!! warning "仅内核内置插件可用"
    同上：桥接模板不注入。

```go
func (s *PluginSDK) SetOutputChannelUnregistrar(r OutputChannelUnregistrar)
```

SetOutputChannelUnregistrar sets the output channel unregistrar (called by the core at startup).

<small>`plugin.go:1069`</small>

### `PluginSDK.SystemPrompt`

!!! warning "仅内核内置插件可用"
    桥接模板不注入 SetSystemPromptAPI（grep = 0）⇒ 外部插件 SystemPrompt() 恒为 nil。

```go
func (s *PluginSDK) SystemPrompt() SystemPromptAPI
```

SystemPrompt 返回**系统提示词声明面**（插件声明自己的段；渲染由内核做）。
★ 只声明、不渲染：本接口没有"设置整个 system prompt"的方法。
插件能改的只有自己那段（段名以插件名开头，内核强制），
否则任一插件都能改写别人的人格/安全说明。

<small>`plugin.go:738`</small>

### `PluginSDK.UnregisterOutputChannel`

!!! warning "仅内核内置插件可用"
    桥接模板只注入 SetOutputChannelRegistrar，不注入 SetOutputChannelUnregistrar；外部插件调用 UnregisterOutputChannel 无注销效果（返回 nil），需重载插件；内置插件由内部 SDK 注入并生效。

```go
func (s *PluginSDK) UnregisterOutputChannel(name string) error
```

UnregisterOutputChannel 注销一个输出通道（动态通道随资源生灭时必须调用）。

<small>`plugin.go:1030`</small>

### `AgentTypeRegistrar`

!!! warning "仅内核内置插件可用"
    仅内置插件可向内核注册子 agent 类型。

```go
type AgentTypeRegistrar func(def AgentTypeDef) error
```

AgentTypeRegistrar 是插件侧的注册口（由内核注入到 PluginSDK）。
返回 error = 拒绝（同名已注册 / 不是内置插件 / 声明不完整）。
**不静默成功**：静默成功会让"插件以为注册了、实际没有"变成查不出的谜。

<small>`agenttype.go:21`</small>

### `AgentTypeAPI.Register`

!!! warning "仅内核内置插件可用"

```go
Register(def AgentTypeDef) error
```

Register 登记一个子 agent 类型（含特化的 agentloop）。

### `AgentTypeAPI.Unregister`

!!! warning "仅内核内置插件可用"

```go
Unregister(typeName string) error
```

Unregister 撤销（仍有存活实例 ⇒ 拒绝并列出 id）。

### `EventSubscriber.Subscribe`

!!! warning "仅内核内置插件可用"

```go
Subscribe(eventType EventType, handler EventHandler) func()
```

