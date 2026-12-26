<!-- 本页由 tools/apidoc/gensite 从源码生成，请勿手改；要改文档就改 sdk/*.go 的注释。 -->

# 其他类型

剩余的类型与方法：`PluginSDK` 本体的访问器、`StageContext` 的并发控制，以及多模态辅助类型。没有归入上面任何一个主题，但可能仍会用到。

## `AgentFrame`

AgentFrame 是一帧任务的**中立视图**。
★ 只暴露线性流程要用的东西：输入、消息、当前工具批、步进。

	主 agent 那种 7 阶段可抢占状态机是**它自己的复杂度**，不外包给插件；
	插件要更复杂的行为，改 `Spec`（内核组装），而不是在 Loop 里重写内核机制。

| 方法 | 说明 |
|---|---|
| [`AppendMessage`](#agentframeappendmessage) | AppendMessage 追加一条消息。 |
| [`AppendToolResult`](#agentframeappendtoolresult) | AppendToolResult 把一条工具结果并入上下文（内核负责落消息）。 |
| [`Input`](#agentframeinput) | Input 是本帧的输入文本。 |
| [`Marks`](#agentframemarks) | Marks 返回本帧输入携带的**原始标记**（`priority`/`stop`/`interrupt`/…）。 |
| [`Messages`](#agentframemessages) | Messages 返回当前消息序列的**副本**（插件改动无效，用 AppendMessage）。 |
| [`PendingTools`](#agentframependingtools) | PendingTools 返回本帧最近一次 Runtime.Complete 响应里的工具调用（内核填入，插件只读）。 |
| [`Response`](#agentframeresponse) | Response 返回已设置的回复（空 = 未设置）。 |
| [`SetResponse`](#agentframesetresponse) | SetResponse 设置本帧要回给通道的文本。 |
| [`SetTurn`](#agentframesetturn) | SetTurn 设置轮次（插件自增）。 |
| [`Turn`](#agentframeturn) | Turn 返回本帧已用的轮次（从 0 起）。 |

### `AgentFrame.AppendMessage`

```go
AppendMessage(m Message)
```

AppendMessage 追加一条消息。

<small>`agenttype.go:221`</small>

### `AgentFrame.AppendToolResult`

```go
AppendToolResult(callID, name, text string)
```

AppendToolResult 把一条工具结果并入上下文（内核负责落消息）。

<small>`agenttype.go:231`</small>

### `AgentFrame.Input`

```go
Input() string
```

Input 是本帧的输入文本。

<small>`agenttype.go:217`</small>

### `AgentFrame.Marks`

```go
Marks() map[string]interface{}
```

Marks 返回本帧输入携带的**原始标记**（`priority`/`stop`/`interrupt`/…）。
★ 这是**数据透传**，不是语义：内核不解释任何键，插件在自己的 Loop 里
  决定怎么用（例如 `priority=="L4"` 表示"本插件希望立即打断"，
  而"立即打断"具体是丢弃当前轮还是别的，由插件自己的 Loop 定义）。
  返回副本，插件改动无效。

<small>`agenttype.go:243`</small>

### `AgentFrame.Messages`

```go
Messages() []Message
```

Messages 返回当前消息序列的**副本**（插件改动无效，用 AppendMessage）。

<small>`agenttype.go:219`</small>

### `AgentFrame.PendingTools`

```go
PendingTools() []ToolCall
```

PendingTools 返回本帧最近一次 Runtime.Complete 响应里的工具调用（内核填入，插件只读）。
插件 Loop 可据此调用 Runtime.RunTools；执行后由内核清空。

<small>`agenttype.go:229`</small>

### `AgentFrame.Response`

```go
Response() string
```

Response 返回已设置的回复（空 = 未设置）。

<small>`agenttype.go:225`</small>

### `AgentFrame.SetResponse`

```go
SetResponse(text string)
```

SetResponse 设置本帧要回给通道的文本。

<small>`agenttype.go:223`</small>

### `AgentFrame.SetTurn`

```go
SetTurn(n int)
```

SetTurn 设置轮次（插件自增）。

<small>`agenttype.go:236`</small>

### `AgentFrame.Turn`

```go
Turn() int
```

Turn 返回本帧已用的轮次（从 0 起）。

<small>`agenttype.go:234`</small>

## `AgentRuntime`

AgentRuntime 是插件在回调里能碰到的**全部内核能力**。
★ 刻意小：只有 LLM / 工具 / 事件 / 日志四类。插件不该碰 IO 通道、

	实例管理器、安全闸的原始策略 —— 那些归内核。

| 方法 | 说明 |
|---|---|
| [`Complete`](#agentruntimecomplete) | Complete 跑一次**阻塞**的 LLM 调用（插件等它回来）。 |
| [`ID`](#agentruntimeid) | ID 返回本实例的标识。 |
| [`IsChild`](#agentruntimeischild) | IsChild 报告本实例是否为子 agent。 |
| [`Logf`](#agentruntimelogf) | Logf 记日志（带本实例的身份前缀）。 |
| [`Publish`](#agentruntimepublish) | Publish 发一条内核事件（订阅方是 cli / webui 等）。 |
| [`RunTools`](#agentruntimeruntools) | RunTools 提交一批工具调用，拿回**同序**结果。 |
| [`Tools`](#agentruntimetools) | Tools 返回本实例经虚拟设备面裁剪后的工具声明。 |

### `AgentRuntime.Complete`

```go
Complete(req *CompletionRequest) (*CompletionResponse, error)
```

Complete 跑一次**阻塞**的 LLM 调用（插件等它回来）。
★ 不做并发、不做重试、不做 fallback：那些在内核的 LLM 设施里，
  agentloop 是阻塞流水线（target-architecture §5.2）。

<small>`agenttype.go:197`</small>

### `AgentRuntime.ID`

```go
ID() string
```

ID 返回本实例的标识。

<small>`agenttype.go:188`</small>

### `AgentRuntime.IsChild`

```go
IsChild() bool
```

IsChild 报告本实例是否为子 agent。

<small>`agenttype.go:190`</small>

### `AgentRuntime.Logf`

```go
Logf(format string, args ...interface{})
```

Logf 记日志（带本实例的身份前缀）。

<small>`agenttype.go:207`</small>

### `AgentRuntime.Publish`

```go
Publish(eventType string, payload map[string]interface{})
```

Publish 发一条内核事件（订阅方是 cli / webui 等）。

<small>`agenttype.go:205`</small>

### `AgentRuntime.RunTools`

```go
RunTools(calls []ToolCall) []ToolResult
```

RunTools 提交一批工具调用，拿回**同序**结果。
结果是 `ToolResult`（含 Text/Raw/Denied + 工具声明），
工具声明里的标记（NoMemory 等）由插件的 Loop 自己消费。

<small>`agenttype.go:202`</small>

### `AgentRuntime.Tools`

```go
Tools() []ToolDef
```

Tools 返回本实例经虚拟设备面裁剪后的工具声明。

<small>`agenttype.go:192`</small>

## `AgentTypeAPI`

AgentTypeAPI 是 s.AgentTypes() 返回的注册面。

| 方法 | 说明 |
|---|---|
| [`Register`](#agenttypeapiregister) | Register 登记一个子 agent 类型（含特化的 agentloop）。 |
| [`Unregister`](#agenttypeapiunregister) | Unregister 撤销（仍有存活实例 ⇒ 拒绝并列出 id）。 |

### `AgentTypeAPI.Register`

!!! warning "仅内核内置插件可用"

```go
Register(def AgentTypeDef) error
```

Register 登记一个子 agent 类型（含特化的 agentloop）。

<small>`plugin.go:778`</small>

### `AgentTypeAPI.Unregister`

!!! warning "仅内核内置插件可用"

```go
Unregister(typeName string) error
```

Unregister 撤销（仍有存活实例 ⇒ 拒绝并列出 id）。

<small>`plugin.go:780`</small>

## `DocMemoryAPI`

DocMemoryAPI provides access to the document vector store.

| 方法 | 说明 |
|---|---|
| [`Insert`](#docmemoryapiinsert) |  |
| [`InsertWithMedia`](#docmemoryapiinsertwithmedia) | InsertWithMedia 写入文档并关联媒体。attachments 里带 Data 的会落进 |
| [`Query`](#docmemoryapiquery) |  |
| [`Remove`](#docmemoryapiremove) |  |
| [`Stats`](#docmemoryapistats) |  |

### `DocMemoryAPI.Insert`

```go
Insert(doc *Doc) error
```

<small>`memory.go:74`</small>

### `DocMemoryAPI.InsertWithMedia`

```go
InsertWithMedia(doc *Doc, attachments []MediaAttachment) error
```

InsertWithMedia 写入文档并关联媒体。attachments 里带 Data 的会落进
内容寻址存储（相同字节只存一份），只带 Digest 的直接引用已有内容。
媒体成为文档直接持有的一等记忆块：文档向量会融合它们的原生向量，
因此图片按自己的向量被召回，不依赖任何生成的描述文本。

<small>`memory.go:79`</small>

### `DocMemoryAPI.Query`

```go
Query(text string, topK int) []*Doc
```

<small>`memory.go:73`</small>

### `DocMemoryAPI.Remove`

```go
Remove(id string)
```

<small>`memory.go:80`</small>

### `DocMemoryAPI.Stats`

```go
Stats() map[string]interface{}
```

<small>`memory.go:81`</small>

## `EventSubscriber`

EventSubscriber allows plugins to subscribe to kernel events.
This is a restricted interface: plugins can subscribe but the kernel
controls which events are delivered.

| 方法 | 说明 |
|---|---|
| [`Subscribe`](#eventsubscribersubscribe) |  |

### `EventSubscriber.Subscribe`

!!! warning "仅内核内置插件可用"

```go
Subscribe(eventType EventType, handler EventHandler) func()
```

<small>`plugin.go:515`</small>

## `EventsAPI`

EventsAPI 是插件可见的事件总线。
它**不是** *events.Bus 的投影：这是一个有边界、有审查的接口。

| 方法 | 说明 |
|---|---|
| [`AllowedPublish`](#eventsapiallowedpublish) | AllowedPublish 返回当前可发布的事件类型（白名单 + 自己的命名空间前缀）。 |
| [`AllowedSubscribe`](#eventsapiallowedsubscribe) | AllowedSubscribe 返回当前可订阅的事件类型。 |
| [`Publish`](#eventsapipublish) | Publish 发布一个事件。 |
| [`Subscribe`](#eventsapisubscribe) | Subscribe 订阅一个白名单内的事件（只读面）。 |

### `EventsAPI.AllowedPublish`

```go
AllowedPublish() []string
```

AllowedPublish 返回当前可发布的事件类型（白名单 + 自己的命名空间前缀）。

<small>`events.go:33`</small>

### `EventsAPI.AllowedSubscribe`

```go
AllowedSubscribe() []string
```

AllowedSubscribe 返回当前可订阅的事件类型。

<small>`events.go:36`</small>

### `EventsAPI.Publish`

```go
Publish(eventType string, payload map[string]interface{}) error
```

Publish 发布一个事件。
eventType 必须在白名单内（见 AllowedPublish），或形如
"plugin.<本插件名>.<后缀>"。载荷大小与键数有上限。

<small>`events.go:25`</small>

### `EventsAPI.Subscribe`

```go
Subscribe(eventType string, handler func(payload map[string]interface{})) (cancel func(), err error)
```

Subscribe 订阅一个白名单内的事件（只读面）。
返回的 cancel 在插件 Stop 时调用可解除订阅；宿主卸载插件时也会自动解除。
handler 的 panic 会被总线隔离，不影响其他订阅者。

<small>`events.go:30`</small>

## `IOInjector`

IOInjector provides methods for injecting input and interrupts into the agent pipeline.
All methods accept (source, channel) where channel is the target output channel
for routing the agent's response.

| 方法 | 说明 |
|---|---|
| [`InjectInputMedia`](#ioinjectorinjectinputmedia) |  |
| [`InjectInputMediaOpts`](#ioinjectorinjectinputmediaopts) |  |
| [`InjectInputMediaSync`](#ioinjectorinjectinputmediasync) |  |
| [`InjectInputMediaSyncOpts`](#ioinjectorinjectinputmediasyncopts) |  |
| [`InjectInputSync`](#ioinjectorinjectinputsync) | InjectInputSync 注入输入事件并同步等待 agent 回复，返回回复文本（无回复时返回空串）。 |
| [`InjectInputSyncOpts`](#ioinjectorinjectinputsyncopts) |  |
| [`InjectInterruptMedia`](#ioinjectorinjectinterruptmedia) |  |
| [`InjectInterruptMediaOpts`](#ioinjectorinjectinterruptmediaopts) |  |
| [`InjectInterruptText`](#ioinjectorinjectinterrupttext) |  |
| [`InjectInterruptTextOpts`](#ioinjectorinjectinterrupttextopts) |  |
| [`InjectText`](#ioinjectorinjecttext) |  |
| [`InjectTextNoMemory`](#ioinjectorinjecttextnomemory) |  |
| [`InjectTextOpts`](#ioinjectorinjecttextopts) | 以下 Opts 变体让调用点在**这一次注入**上声明记忆与裁剪行为。 |
| [`SetToolBlocks`](#ioinjectorsettoolblocks) | SetToolBlocks 插件工具注入多模态内容块（image_url/audio_url），内核在下一条 |

### `IOInjector.InjectInputMedia`

```go
InjectInputMedia(source, channel, text string, blocks []ContentBlock)
```

<small>`plugin.go:467`</small>

### `IOInjector.InjectInputMediaOpts`

```go
InjectInputMediaOpts(source, channel, text string, blocks []ContentBlock, opts InjectOptions)
```

<small>`plugin.go:477`</small>

### `IOInjector.InjectInputMediaSync`

```go
InjectInputMediaSync(source, channel, text string, blocks []ContentBlock) string
```

<small>`plugin.go:468`</small>

### `IOInjector.InjectInputMediaSyncOpts`

```go
InjectInputMediaSyncOpts(source, channel, text string, blocks []ContentBlock, opts InjectOptions) string
```

<small>`plugin.go:478`</small>

### `IOInjector.InjectInputSync`

```go
InjectInputSync(source, channel, text string) string
```

InjectInputSync 注入输入事件并同步等待 agent 回复，返回回复文本（无回复时返回空串）。
用于通道消息的完整闭环：收到入站 → agent 处理 → 回复取回 → 送回通道。

<small>`plugin.go:463`</small>

### `IOInjector.InjectInputSyncOpts`

```go
InjectInputSyncOpts(source, channel, text string, opts InjectOptions) string
```

<small>`plugin.go:476`</small>

### `IOInjector.InjectInterruptMedia`

```go
InjectInterruptMedia(source, channel, text string, blocks []ContentBlock)
```

<small>`plugin.go:469`</small>

### `IOInjector.InjectInterruptMediaOpts`

```go
InjectInterruptMediaOpts(source, channel, text string, blocks []ContentBlock, opts InjectOptions)
```

<small>`plugin.go:479`</small>

### `IOInjector.InjectInterruptText`

```go
InjectInterruptText(source, channel, text string)
```

<small>`plugin.go:458`</small>

### `IOInjector.InjectInterruptTextOpts`

```go
InjectInterruptTextOpts(source, channel, text string, opts InjectOptions)
```

**示例插件里的真实用法**

| 插件 | 位置 | 代码 |
|---|---|---|
| [`rtvoice`](../examples/index.md#rtvoice) | `example/rtvoice/plugin.go:238` | `s.InjectInterruptTextOpts(p.name, p.name+"-in", text,` |

<small>`plugin.go:475`</small>

### `IOInjector.InjectText`

```go
InjectText(source, channel, text string)
```

<small>`plugin.go:459`</small>

### `IOInjector.InjectTextNoMemory`

```go
InjectTextNoMemory(source, channel, text string)
```

<small>`plugin.go:460`</small>

### `IOInjector.InjectTextOpts`

```go
InjectTextOpts(source, channel, text string, opts InjectOptions)
```

以下 Opts 变体让调用点在**这一次注入**上声明记忆与裁剪行为。
上面那些不带 opts 的方法等价于传零值 InjectOptions（记入记忆 + 不裁剪），
保留它们是为了不破坏已有插件；新代码应当用 Opts 变体把意图写清楚。

<small>`plugin.go:474`</small>

### `IOInjector.SetToolBlocks`

```go
SetToolBlocks(blocks []ContentBlock)
```

SetToolBlocks 插件工具注入多模态内容块（image_url/audio_url），内核在下一条
tool message 的 content 数组里带上这些块，让模型在后续轮次看到图/听到音频。

<small>`plugin.go:466`</small>

## `KernelControlAPI`

KernelControlAPI：插件请求**内核本身**重启或关机。
## 为什么需要它
有些状态变更只能靠重启内核生效（典型：改了 LLM 源、换了主密钥、
升级了要重新装配的配置）。没有这条通道时，用户只能自己去 ssh 上敲
systemctl —— 而 WebUI 是大多数人唯一会用的界面。
## 语义边界（重要，别指望它做更多）
这两个方法都是**异步**的：它们只把请求投递给内核，立刻返回。
调用方（WebUI）应当先给用户一个明确回应（"正在重启，页面稍后自动重连"），
而不是等待返回 —— 内核真的会在这几秒内消失。
进程会怎么走：

	RequestKernelRestart ⇒ 内核清理（停插件、flush、CloseAll）→ exit 42
	                       → guard 用**当前二进制**重拉，不经过 systemd、
	                         不计失败轮次（这就是"热更新"那条路）
	RequestKernelShutdown ⇒ 内核清理 → 通知 guard 主动停机 → systemd 不再拉起

★ 关机为什么不能用"guard 退出"实现：systemd 是 Restart=always，

	guard 退出会被它无条件重新拉起。必须显式 `systemctl stop`）

## 失败语义
返回错误只表示**请求没被接受**（例如内核未装配控制通道、或该功能被禁用），
不表示"没重启成功"——成功投递后本进程就会退出，返回值本身没有后续。

| 方法 | 说明 |
|---|---|
| [`RequestKernelRestart`](#kernelcontrolapirequestkernelrestart) | RequestKernelRestart 请求重启内核（热重启，guard 重拉）。 |
| [`RequestKernelShutdown`](#kernelcontrolapirequestkernelshutdown) | RequestKernelShutdown 请求关闭内核（systemd 不再拉起）。 |

### `KernelControlAPI.RequestKernelRestart`

```go
RequestKernelRestart(reason string) error
```

RequestKernelRestart 请求重启内核（热重启，guard 重拉）。

<small>`kernel.go:28`</small>

### `KernelControlAPI.RequestKernelShutdown`

```go
RequestKernelShutdown(reason string) error
```

RequestKernelShutdown 请求关闭内核（systemd 不再拉起）。

<small>`kernel.go:30`</small>

## `KnowledgeAPI`

KnowledgeAPI provides access to the knowledge store.

| 方法 | 说明 |
|---|---|
| [`Add`](#knowledgeapiadd) |  |
| [`List`](#knowledgeapilist) |  |
| [`Search`](#knowledgeapisearch) |  |

### `KnowledgeAPI.Add`

```go
Add(name, content string) error
```

<small>`knowledge.go:6`</small>

### `KnowledgeAPI.List`

```go
List() ([]string, error)
```

<small>`knowledge.go:7`</small>

### `KnowledgeAPI.Search`

```go
Search(query string, topK int) ([]*Knowledge, error)
```

<small>`knowledge.go:5`</small>

## `LLMAPI`

LLMAPI provides access to the LLM provider manager.

| 方法 | 说明 |
|---|---|
| [`CurrentSource`](#llmapicurrentsource) |  |
| [`ListSources`](#llmapilistsources) |  |
| [`SetSource`](#llmapisetsource) |  |

### `LLMAPI.CurrentSource`

```go
CurrentSource() string
```

<small>`llm.go:7`</small>

### `LLMAPI.ListSources`

```go
ListSources() []string
```

<small>`llm.go:5`</small>

### `LLMAPI.SetSource`

```go
SetSource(name string) error
```

<small>`llm.go:6`</small>

## `MemoryAPI`

MemoryAPI provides access to the graph memory (entity-relation store).

| 方法 | 说明 |
|---|---|
| [`Commit`](#memoryapicommit) |  |
| [`Introspect`](#memoryapiintrospect) |  |
| [`MergeEntities`](#memoryapimergeentities) |  |
| [`Purge`](#memoryapipurge) |  |
| [`Recall`](#memoryapirecall) |  |

### `MemoryAPI.Commit`

```go
Commit(triples []Triple) error
```

<small>`memory.go:6`</small>

### `MemoryAPI.Introspect`

```go
Introspect() (map[string]interface{}, error)
```

<small>`memory.go:7`</small>

### `MemoryAPI.MergeEntities`

```go
MergeEntities(source, target string) (int, error)
```

<small>`memory.go:8`</small>

### `MemoryAPI.Purge`

```go
Purge(criteria map[string]string, mode string) (int, error)
```

<small>`memory.go:9`</small>

### `MemoryAPI.Recall`

```go
Recall(query []string, depth int) ([]Entity, []Relation, error)
```

<small>`memory.go:5`</small>

## `Plugin`

Plugin is the interface every plugin must implement.

| 方法 | 说明 |
|---|---|
| [`Name`](#pluginname) |  |
| [`Start`](#pluginstart) |  |
| [`Stop`](#pluginstop) |  |

### `Plugin.Name`

```go
Name() string
```

<small>`plugin.go:17`</small>

### `Plugin.Start`

```go
Start(sdk *PluginSDK) error
```

<small>`plugin.go:18`</small>

### `Plugin.Stop`

```go
Stop() error
```

<small>`plugin.go:19`</small>

## `PluginMgrAPI`

PluginMgrAPI 提供插件管理能力（外部插件可调用）。
由 bridge 注入 dispatch 实现，走 C ABI CORE_PLUGIN_RELOAD_ONE 等。

| 方法 | 说明 |
|---|---|
| [`IsPluginDisabled`](#pluginmgrapiisplugindisabled) | IsPluginDisabled 查询插件是否被**持久**禁用。 |
| [`IsPluginRuntimeStopped`](#pluginmgrapiispluginruntimestopped) | IsPluginRuntimeStopped 查询插件是否处于运行态关闭。 |
| [`ListLoadedPlugins`](#pluginmgrapilistloadedplugins) | ListLoadedPlugins 列出已加载插件。 |
| [`ReloadOne`](#pluginmgrapireloadone) | ReloadOne 重载单个插件（停止后重新加载）。 |
| [`StartPlugin`](#pluginmgrapistartplugin) | StartPlugin 运行态启动：现在拉起，**不解除持久禁用**。 |
| [`StopPlugin`](#pluginmgrapistopplugin) | StopPlugin 运行态关闭：现在停掉，**不改持久状态**。重启后按 |

### `PluginMgrAPI.IsPluginDisabled`

```go
IsPluginDisabled(name string) bool
```

IsPluginDisabled 查询插件是否被**持久**禁用。

<small>`plugin.go:526`</small>

### `PluginMgrAPI.IsPluginRuntimeStopped`

```go
IsPluginRuntimeStopped(name string) bool
```

IsPluginRuntimeStopped 查询插件是否处于运行态关闭。

<small>`plugin.go:545`</small>

### `PluginMgrAPI.ListLoadedPlugins`

```go
ListLoadedPlugins() []string
```

ListLoadedPlugins 列出已加载插件。

<small>`plugin.go:524`</small>

### `PluginMgrAPI.ReloadOne`

```go
ReloadOne(name string) error
```

ReloadOne 重载单个插件（停止后重新加载）。

<small>`plugin.go:522`</small>

### `PluginMgrAPI.StartPlugin`

```go
StartPlugin(name string) error
```

StartPlugin 运行态启动：现在拉起，**不解除持久禁用**。
被持久禁用的插件会被拒绝（提示先用 EnablePlugin）——
持久禁用是用户的明确决定，运行态操作不该绕过它。

<small>`plugin.go:543`</small>

### `PluginMgrAPI.StopPlugin`

```go
StopPlugin(name string) error
```

StopPlugin 运行态关闭：现在停掉，**不改持久状态**。重启后按
auto_start + disabled_plugins 正常决定。
拒绝作用于 pluginmgr 自身与 webui（自锁/失联，内核层面拦死）。

<small>`plugin.go:539`</small>

## `RawFilesAPI`

RawFilesAPI 让插件读写**随包分发的资源**（rawfile）。
## 是什么
`hmapdev build` 会把工程根 `rawfile/` 下的全部内容（以及 plg.json
`rawfiles` 声明的外部路径）打进 .hmap；内核解包时保留路径，落到：

	<插件目录>/rawfile/<原相对路径>

本接口就是插件读这些资源的唯一入口。
## 为什么不让插件自己拼路径
插件**不知道自己的安装目录**：内核的 `PluginDir()` 是给插件管理器用的，
不暴露给插件自身。而且"包内资源"与"运行期生成的文件"必须分开 ——
前者只读、随升级替换，后者可写、跨升级保留。混在一个目录里，
升级时会误删运行期数据，或把旧资源留在原地。
所以：

	RawFiles().Read("main/prompt.txt")   → 读**包内**资源（只读）
	RawFiles().WorkDir()                 → 拿**可写**工作目录（运行期数据放这）

## 安全边界
所有路径都相对 rawfile/ 根，**必须拒绝路径穿越**（`../`）。
资源文件来自包，包可能被替换 —— 让插件能借它读到 `/etc/shadow`
就是一个真实的提权面。

| 方法 | 说明 |
|---|---|
| [`Dir`](#rawfilesapidir) | Dir 返回包内资源的根目录（只读）。 |
| [`Exists`](#rawfilesapiexists) | Exists 报告某个资源是否存在。 |
| [`List`](#rawfilesapilist) | List 列出某个目录下的条目（相对 rawfile/ 根；"" 表示根）。 |
| [`Read`](#rawfilesapiread) | Read 读一个包内资源（路径相对 rawfile/ 根）。 |
| [`WorkDir`](#rawfilesapiworkdir) | WorkDir 返回一个**可写**目录，供插件放运行期生成的文件。 |

### `RawFilesAPI.Dir`

```go
Dir() string
```

Dir 返回包内资源的根目录（只读）。
给需要把整个目录交给外部工具的插件用（如把 node 目录的路径
传给 exec.Command）。**不要往这里写东西** —— 它在包里，随升级替换。

<small>`rawfiles.go:40`</small>

### `RawFilesAPI.Exists`

```go
Exists(rel string) bool
```

Exists 报告某个资源是否存在。

<small>`rawfiles.go:35`</small>

### `RawFilesAPI.List`

```go
List(rel string) ([]string, error)
```

List 列出某个目录下的条目（相对 rawfile/ 根；"" 表示根）。
返回的名字是**相对 path 的单层名**（不是全路径），目录名带 `/` 后缀。

<small>`rawfiles.go:32`</small>

### `RawFilesAPI.Read`

```go
Read(rel string) ([]byte, error)
```

Read 读一个包内资源（路径相对 rawfile/ 根）。
例：Read("main/prompt.txt") 读 <插件目录>/rawfile/main/prompt.txt。

<small>`rawfiles.go:28`</small>

### `RawFilesAPI.WorkDir`

```go
WorkDir() string
```

WorkDir 返回一个**可写**目录，供插件放运行期生成的文件。
与 Dir() 分开的原因：Dir() 里的东西随升级被整体替换，
运行期数据放那里会在下次升级时丢失。

<small>`rawfiles.go:45`</small>

## `SecretsAPI`

SecretsAPI 是插件访问**内核变量库**的接口。
## 为什么要有它（去重）
在此之前，commondev 插件自带了一整套加密存储（`secrets.json` +
AES-256-GCM + 别名表 + `${ENV}` 解析），与内核的 `internal/security`
**完全重复**：

	           内核 security.Store        插件 unifiedSecretFile
	落盘        secrets.json               secrets.json
	加密        AES-256-GCM                AES-256-GCM
	别名        HMAC 自动派生              用户指定
	引用语法     @{sec_xxx}                 @{name}

重复的代价不只是代码量：**两套变量库互不可见** —— 内核拦截时登记的
变量，插件看不到；插件登记的，内核拦截不认识。结果是同一个凭据可能
在两处各存一份，而使用者不知道哪个才是权威。
## ★ 安全设计：明文的边界
内核的硬约束 S1 是「不提供取回明文的接口」—— 理由是一旦 LLM 能取回，
它就能把明文写回上下文，整层防护作废。
那为什么插件可以拿到明文？因为**边界不在插件侧**：

	① 内核在**插件 handler 之前**就把工具参数里的 @{别名} 填好了
	   （`StageHost.ExecuteTool` → `security.FillMap`）—— 插件本来
	   就能从 args 里读到明文，这是设计使然（否则插件无法用凭据）。
	② 明文若被插件**返回**给内核，会被两处拦回别名：
	   · `ContextEvent` 的 scrub（记忆/历史侧路）
	   · provider 装饰器（出向，LLM 永不看到）

两条都有判据钉住（`leakback_test.go`）。所以：

	**暴露 Fill 不新增泄漏面** —— 它不是「开了一个口子」，
	而是把「本来就存在的能力」从各插件自己实现改为统一接口。

⚠️ 但绝不能暴露 `Reveal(alias) -> 明文` 这样的**按名字直取**接口：
那会让插件（以及通过插件操纵它的 LLM）枚举别名并逐个取值。
本接口刻意**没有**这样的方法 —— 见下面 Fill 与 List 的签名。
## 与 Encrypt/Decrypt 的区别
插件常把凭据存进自己的配置文件（如 pi 的 `auth.json`）。那些文件权限
0600 但**明文落盘**。`Encrypt`/`Decrypt` 提供 at-rest 加密，
密钥由内核统一管理，插件不必自持密钥（自持会让密钥散落、无法轮换）。

| 方法 | 说明 |
|---|---|
| [`Available`](#secretsapiavailable) | Available 报告变量库是否可用（内核未启用安全模块时为 false）。 |
| [`Decrypt`](#secretsapidecrypt) | Decrypt 解密由 Encrypt 产生的串。 |
| [`Encrypt`](#secretsapiencrypt) | Encrypt 加密一段字节用于插件自己落盘（密钥由内核管理）。 |
| [`Fill`](#secretsapifill) | Fill 把一段文本里的 @{别名} 换成明文。 |
| [`Forget`](#secretsapiforget) | Forget 按别名删除一个变量。 |
| [`List`](#secretsapilist) | List 列出变量库的元信息（别名/来源/备注/命中次数）—— **不含明文**。 |
| [`Store`](#secretsapistore) | Store 把一个凭据登记进内核变量库，返回其**别名**。 |

### `SecretsAPI.Available`

```go
Available() bool
```

Available 报告变量库是否可用（内核未启用安全模块时为 false）。
★ 插件应据此**响亮失败**而不是静默降级 —— 例如
「密钥不可用 ⇒ 拒绝明文存储」。

<small>`secrets.go:82`</small>

### `SecretsAPI.Decrypt`

```go
Decrypt(stored string) ([]byte, error)
```

Decrypt 解密由 Encrypt 产生的串。

<small>`secrets.go:77`</small>

### `SecretsAPI.Encrypt`

```go
Encrypt(plain []byte) (string, error)
```

Encrypt 加密一段字节用于插件自己落盘（密钥由内核管理）。
返回的串带版本前缀，可直接存文件。

<small>`secrets.go:74`</small>

### `SecretsAPI.Fill`

```go
Fill(text string) (out string, replaced int, aliases []string)
```

Fill 把一段文本里的 @{别名} 换成明文。
用途：插件需要把明文喂给**不经过内核参数回填**的地方 ——
例如 commondev 的 enc_shell 要把命令经 **stdin** 送给 bash
（不是 argv，避免本机其他进程从 /proc/<pid>/cmdline 读到明文）。
★ 为什么这个方法是安全的（而不是"开了个取回明文的口子"）：
插件**本来就**能从 `args` 里拿到内核填好的明文 ——
内核在 handler 之前就填了。Fill 只是让插件能对**自己构造的文本**
做同样的事（如读文件内容、拼一段脚本）。
它**不是**按名字直取：要填谁必须先在文本里写出那个别名，
而别名本身不泄漏明文（HMAC 派生）。想枚举就得先 List，
而 List 只给元信息 —— 拿到别名后仍只能用，不能读回。
返回替换处数与用到的别名（便于插件做输出脱敏时的比对）。

<small>`secrets.go:70`</small>

### `SecretsAPI.Forget`

```go
Forget(alias string) error
```

Forget 按别名删除一个变量。
所以凭据用完后应主动删。

<small>`secrets.go:56`</small>

### `SecretsAPI.List`

```go
List() []SecretInfo
```

List 列出变量库的元信息（别名/来源/备注/命中次数）—— **不含明文**。
★ 刻意返回元信息而非值：调用方拿不到明文，只能引用。

<small>`secrets.go:52`</small>

### `SecretsAPI.Store`

```go
Store(value, note string) (alias string, err error)
```

Store 把一个凭据登记进内核变量库，返回其**别名**。
之后在工具参数里写 @{别名}，内核会在调用插件前换回真实值。
★ 只返回别名，不回显明文 —— 避免插件（或它转述给 LLM 的内容）
顺带把明文带出去。
note 是给人看的用途说明（如「Gitea 推送令牌」）。

<small>`secrets.go:48`</small>

## `SecurityAPI`

SecurityAPI 是插件**声明**自身安全策略的接口。
## 分工：插件只声明，内核只执行

	插件：DeclareProfile / DeclareProfiles            （只声明，不判定）
	内核：CheckTool / CheckToolFor / ActivateProfile  （只执行，不信任插件）

★ 为什么判定必须在内核：插件崩溃或被重载时，声明不能跟着消失
（否则"挂掉插件"就是绕过策略的手段）；而且判定要与全局基线、主体策略
走同一条链 —— 分散到各插件就是"被约束者自己决定约束"
（每个插件各写一套、拒绝语义散落、插件崩了策略就没了）。
## 声明 vs 全局基线：两层，职责不重叠

	① 全局基线（部署方配置 core.security.*）：不受插件影响，防"插件自己放水"
	② 档位（本接口）：单次请求的**收窄**

## 缺省语义（重要）

	不声明 / 不传 = 不使用档位，一切判定沿用内核默认策略

也就是说这是**可选**能力：不用的插件行为与之前完全一致。
## 典型用法（QQ 插件）

	// Start 阶段：声明两个档位（只声明，不判定）
	s.Security().DeclareProfiles([]SecurityProfile{
	    {Name: "qq.owner", Owner: "qq", AllowTools: []string{"*"}},
	    {Name: "qq.guest", Owner: "qq",
	     DenyTools: []string{"cmd_*", "files_write"},
	     SensitiveWords: []string{"内部代号"}},
	// 注入阶段：按发送者身份选择档位
	s.InjectTextOpts(source, channel, text, sdk.InjectOptions{
	    SecurityProfile: "qq.guest",

## 名字约束
档位名必须是 `<owner>.<档位>`，其中 owner 等于插件名。这条在内核侧
强制（否则插件 A 能声明 `qq.owner` 并夺走插件 B 的档位语义）。

| 方法 | 说明 |
|---|---|
| [`DeclareProfile`](#securityapideclareprofile) | DeclareProfile 声明一个命名档位。同名重复声明会覆盖（同一 owner |
| [`DeclareProfiles`](#securityapideclareprofiles) | DeclareProfiles 批量声明（任一失败即整体失败，便于早失败）。 |

### `SecurityAPI.DeclareProfile`

```go
DeclareProfile(p SecurityProfile) error
```

DeclareProfile 声明一个命名档位。同名重复声明会覆盖（同一 owner
只能覆盖自己的档位，不能覆盖别人的）。
返回 error 的情形：
  · 名字不符合 `<owner>.<档位>` 形式
  · owner 与本插件名不一致（试图声明别人的档位）
  · 安全模块未启用（此时没有可声明的策略容器）

<small>`security.go:45`</small>

### `SecurityAPI.DeclareProfiles`

```go
DeclareProfiles(ps []SecurityProfile) error
```

DeclareProfiles 批量声明（任一失败即整体失败，便于早失败）。
为什么提供批量版：QQ 这类插件有 3~4 个档位，逐个判断 error 会让
Start 里堆满重复代码；而"声明到一半失败"是更难排查的状态。

<small>`security.go:50`</small>

## `SettingsAPI`

| 方法 | 说明 |
|---|---|
| [`DataDir`](#settingsapidatadir) | DataDir returns the plugin-specific data directory (guaranteed to exist): |
| [`Defs`](#settingsapidefs) | Defs returns config definitions matching the prefix. |
| [`Dump`](#settingsapidump) | Dump returns all config values. |
| [`Get`](#settingsapiget) | Get reads the plugin's own config value (config_<name> table). |
| [`GetCore`](#settingsapigetcore) | GetCore reads the core config table. |
| [`GetPlugin`](#settingsapigetplugin) | GetPlugin reads another plugin's config table. |
| [`GetSecret`](#settingsapigetsecret) | GetSecret reads a value written by SetSecret (transparently decrypted). |
| [`List`](#settingsapilist) | List returns all keys matching the given prefix. |
| [`ListCore`](#settingsapilistcore) | ListCore lists core config keys matching the prefix. |
| [`ListPlugin`](#settingsapilistplugin) | ListPlugin lists another plugin's config keys matching the prefix. |
| [`Plugins`](#settingsapiplugins) | Plugins returns a list of all plugin config namespaces. |
| [`RegisterConfigWarning`](#settingsapiregisterconfigwarning) | RegisterConfigWarning 为一条配置注册警告 handler。 |
| [`RegisterDef`](#settingsapiregisterdef) | RegisterDef registers a config definition for UI display. |
| [`Set`](#settingsapiset) | Set writes a config value to the plugin's own config table. |
| [`SetCore`](#settingsapisetcore) | SetCore writes to the core config table. |
| [`SetPlugin`](#settingsapisetplugin) | SetPlugin writes to another plugin's config table. |
| [`SetSecret`](#settingsapisetsecret) | SetSecret writes a value that is ALWAYS encrypted at rest, regardless of |

### `SettingsAPI.DataDir`

```go
DataDir() string
```

DataDir returns the plugin-specific data directory (guaranteed to exist):
<daemon data>/plugin_data/<plugin_name>. Plugins should persist any
runtime files (generated images, caches, downloads) here.

<small>`settings.go:38`</small>

### `SettingsAPI.Defs`

```go
Defs(prefix string) []*ConfigDef
```

Defs returns config definitions matching the prefix.

<small>`settings.go:59`</small>

### `SettingsAPI.Dump`

```go
Dump() map[string]interface{}
```

Dump returns all config values.

<small>`settings.go:62`</small>

### `SettingsAPI.Get`

```go
Get(key string) (interface{}, error)
```

Get reads the plugin's own config value (config_<name> table).

<small>`settings.go:5`</small>

### `SettingsAPI.GetCore`

```go
GetCore(key string) (interface{}, error)
```

GetCore reads the core config table.

<small>`settings.go:27`</small>

### `SettingsAPI.GetPlugin`

```go
GetPlugin(plugin, key string) (interface{}, error)
```

GetPlugin reads another plugin's config table.

<small>`settings.go:41`</small>

### `SettingsAPI.GetSecret`

```go
GetSecret(key string) (string, error)
```

GetSecret reads a value written by SetSecret (transparently decrypted).

<small>`settings.go:21`</small>

### `SettingsAPI.List`

```go
List(prefix string) ([]string, error)
```

List returns all keys matching the given prefix.

<small>`settings.go:24`</small>

### `SettingsAPI.ListCore`

```go
ListCore(prefix string) ([]string, error)
```

ListCore lists core config keys matching the prefix.

<small>`settings.go:33`</small>

### `SettingsAPI.ListPlugin`

```go
ListPlugin(plugin, prefix string) ([]string, error)
```

ListPlugin lists another plugin's config keys matching the prefix.

<small>`settings.go:47`</small>

### `SettingsAPI.Plugins`

```go
Plugins() []string
```

Plugins returns a list of all plugin config namespaces.

<small>`settings.go:65`</small>

### `SettingsAPI.RegisterConfigWarning`

```go
RegisterConfigWarning(key string, handler ConfigWarningHandler) error
```

RegisterConfigWarning 为一条配置注册警告 handler。
key 是本插件的局部键（内核自动加 plugin.<插件名>. 前缀，不能跨插件注册）。
内核会在读取设置、保存设置前把当前值/前值/同作用域配置传给 handler，
并读取返回的 OK/WARN/ERROR。handler 传 nil 取消注册。

<small>`settings.go:56`</small>

### `SettingsAPI.RegisterDef`

```go
RegisterDef(def ConfigDef)
```

RegisterDef registers a config definition for UI display.

<small>`settings.go:50`</small>

### `SettingsAPI.Set`

```go
Set(key string, value interface{}) error
```

Set writes a config value to the plugin's own config table.

<small>`settings.go:8`</small>

### `SettingsAPI.SetCore`

```go
SetCore(key string, value interface{}) error
```

SetCore writes to the core config table.

<small>`settings.go:30`</small>

### `SettingsAPI.SetPlugin`

```go
SetPlugin(plugin, key string, value interface{}) error
```

SetPlugin writes to another plugin's config table.

<small>`settings.go:44`</small>

### `SettingsAPI.SetSecret`

```go
SetSecret(key string, value interface{}) error
```

SetSecret writes a value that is ALWAYS encrypted at rest, regardless of
the key name. Use it when the key name is neutral (e.g. "blob", "conn")
and so cannot be detected as sensitive automatically.
Returns an error (not a silent plaintext write) when no master key is
installed — a plugin that believes it stored a secret must not end up
with plaintext on disk.
The companion read is GetSecret. ConfigDef.Secret/Type=="password" and
sensitive key names are encrypted automatically and do NOT need this.

<small>`settings.go:18`</small>

## `SkillAPI`

SkillAPI 是插件侧的 skill 服务面（注册 + 按调用方身份使用）。

| 方法 | 说明 |
|---|---|
| [`Create`](#skillapicreate) | Create 创建 skill 骨架/正文（需写权限；文件写入由内核执行）。 |
| [`Export`](#skillapiexport) | Export 把一条 skill 导出为 .skm（需写权限；文件写入由内核执行）。 |
| [`Get`](#skillapiget) | Get 取某调用实例可见的一条 skill 文档。 |
| [`Install`](#skillapiinstall) | Install 安装 .skm 包或 local:<dir>（需写权限；文件写入由内核执行）。 |
| [`List`](#skillapilist) | List 返回某调用实例可见的 skill（元信息，含禁用条目供列表展示状态）。 |
| [`Register`](#skillapiregister) | Register 注册当前插件自带的 skill（正文内嵌；owner 由内核自动绑定插件名）。 |
| [`RegisterPath`](#skillapiregisterpath) | RegisterPath 注册当前插件自带的 skill（磁盘目录/文件）。 |
| [`Reload`](#skillapireload) | Reload 重新从全局 skills 目录读取/登记一条 skill（需写权限）。 |
| [`SetEnabled`](#skillapisetenabled) | SetEnabled 启停一条 skill（需写权限；持久化）。 |
| [`SkillsDir`](#skillapiskillsdir) | SkillsDir 返回全局 skills 目录。 |
| [`Unload`](#skillapiunload) | Unload 卸载一条 global skill（需写权限；deleteFiles 同时删磁盘）。 |
| [`Unregister`](#skillapiunregister) | Unregister 撤销当前插件注册的一条 skill。 |

### `SkillAPI.Create`

```go
Create(callerAgent string, req SkillCreateReq) (SkillCreateResult, error)
```

Create 创建 skill 骨架/正文（需写权限；文件写入由内核执行）。

<small>`skills.go:111`</small>

### `SkillAPI.Export`

```go
Export(callerAgent, name, outPath string) (SkillExportResult, error)
```

Export 把一条 skill 导出为 .skm（需写权限；文件写入由内核执行）。

<small>`skills.go:115`</small>

### `SkillAPI.Get`

```go
Get(callerAgent, name string) (SkillDoc, bool)
```

Get 取某调用实例可见的一条 skill 文档。

<small>`skills.go:103`</small>

### `SkillAPI.Install`

```go
Install(callerAgent, source string, overwrite bool) (SkillInstallResult, error)
```

Install 安装 .skm 包或 local:<dir>（需写权限；文件写入由内核执行）。

<small>`skills.go:113`</small>

### `SkillAPI.List`

```go
List(callerAgent string) []SkillInfo
```

List 返回某调用实例可见的 skill（元信息，含禁用条目供列表展示状态）。

<small>`skills.go:101`</small>

### `SkillAPI.Register`

```go
Register(name, content string) error
```

Register 注册当前插件自带的 skill（正文内嵌；owner 由内核自动绑定插件名）。

<small>`skills.go:94`</small>

### `SkillAPI.RegisterPath`

```go
RegisterPath(name, path string) error
```

RegisterPath 注册当前插件自带的 skill（磁盘目录/文件）。

<small>`skills.go:96`</small>

### `SkillAPI.Reload`

```go
Reload(callerAgent, name string) (SkillInfo, error)
```

Reload 重新从全局 skills 目录读取/登记一条 skill（需写权限）。

<small>`skills.go:105`</small>

### `SkillAPI.SetEnabled`

```go
SetEnabled(callerAgent, name string, enabled bool) error
```

SetEnabled 启停一条 skill（需写权限；持久化）。

<small>`skills.go:109`</small>

### `SkillAPI.SkillsDir`

```go
SkillsDir() string
```

SkillsDir 返回全局 skills 目录。

<small>`skills.go:117`</small>

### `SkillAPI.Unload`

```go
Unload(callerAgent, name string, deleteFiles bool) (SkillInfo, error)
```

Unload 卸载一条 global skill（需写权限；deleteFiles 同时删磁盘）。

<small>`skills.go:107`</small>

### `SkillAPI.Unregister`

```go
Unregister(name string) error
```

Unregister 撤销当前插件注册的一条 skill。

<small>`skills.go:98`</small>

## `SocialAPI`

SocialAPI provides read-only access to the social graph (person profiles and relationships).
External plugins can query person traits and social networks but cannot modify them.

| 方法 | 说明 |
|---|---|
| [`GetNetwork`](#socialapigetnetwork) |  |
| [`GetPerson`](#socialapigetperson) |  |
| [`GetRelations`](#socialapigetrelations) |  |
| [`GetTrait`](#socialapigettrait) |  |
| [`ListPersons`](#socialapilistpersons) |  |

### `SocialAPI.GetNetwork`

```go
GetNetwork(name string, depth int) ([]*PersonProfile, error)
```

<small>`memory.go:101`</small>

### `SocialAPI.GetPerson`

```go
GetPerson(name string) (*PersonProfile, error)
```

<small>`memory.go:98`</small>

### `SocialAPI.GetRelations`

```go
GetRelations(name string) ([]SocialRelation, error)
```

<small>`memory.go:100`</small>

### `SocialAPI.GetTrait`

```go
GetTrait(name, trait string) (string, bool)
```

<small>`memory.go:99`</small>

### `SocialAPI.ListPersons`

```go
ListPersons() ([]string, error)
```

<small>`memory.go:102`</small>

## `SudoAPI`

SudoAPI 是插件工具/逻辑使用的 sudo 运行时面。

| 方法 | 说明 |
|---|---|
| [`Requests`](#sudoapirequests) | Requests 读取内核下发给本 provider 工具调用的待处理请求批次。 |
| [`Require`](#sudoapirequire) | Require 检查当前参数是否已有对应授权旁路；未授权时返回 sudo_require |
| [`Resolve`](#sudoapiresolve) | Resolve 提交某条请求的验证结果；仅请求所属 provider 插件可调用。 |

### `SudoAPI.Requests`

```go
Requests(args map[string]interface{}) []SudoRequest
```

Requests 读取内核下发给本 provider 工具调用的待处理请求批次。

<small>`sudo.go:71`</small>

### `SudoAPI.Require`

```go
Require(args map[string]interface{}, item, reason string) (interface{}, bool)
```

Require 检查当前参数是否已有对应授权旁路；未授权时返回 sudo_require
标记结果与 true，插件 handler 应直接返回该结果（不执行原操作）。

<small>`sudo.go:69`</small>

### `SudoAPI.Resolve`

```go
Resolve(requestID string, decision SudoDecision) error
```

Resolve 提交某条请求的验证结果；仅请求所属 provider 插件可调用。

<small>`sudo.go:73`</small>

## `SystemPromptAPI`

SystemPromptAPI 是插件**声明**自身系统提示词段的接口。
于是"某个插件想告诉模型怎么用自己的工具"变成**插件自己声明的一段文本**：

	skillmgr 声明 "skillmgr.skills" → 技能索引 + "调工具前先读同名 skill"
	qq       声明 "qq.identity"    → 身份绑定规则（哪些操作以谁的身份做）
	任意插件 声明 "<自己>.<段名>"  → 各自的说明

内核只做两件事：**存**（按段名覆盖）与**渲染**（每轮重建时按 Order 拼进
system prompt）。内核不认识 skill、不认识 qq，也不判断内容。
## 分工：插件只声明，内核只渲染

	插件：DeclarePromptSection / RemovePromptSection   （只声明）
	内核：持有注册表 + 每轮重建 system prompt 时渲染     （只渲染）

★ 为什么声明必须由**内核**持有，而不是各 Agent 自己存一份
结论：**能力归属内核（共享注册表），插件只声明**。这样任何 agent
（含未来新增类型）读同一份注册表，零接线。
## 幂等语义（"可运行时更新"的正确形态）
同一 Section 重复声明 ⇒ **覆盖**，不是追加。
这不是风格问题：system prompt 每轮重建，一次任务里 stepPrepare 可能
被重入（上下文裁剪后回到该步）。若声明是追加，索引会越堆越多，
最终挤掉真正的对话历史。注册表用 map 存段，让"多份"在结构上不可能发生。
## 典型用法（skillmgr）

	// Start：声明一段静态说明 + 当前索引
	s.SystemPrompt().DeclarePromptSection(sdk.PromptSection{
	    Section: "skillmgr.skills",
	    Owner:   "skillmgr",
	    Order:   100,
	    Content: skillIndexText(),
	// 技能增删/启停后：重新声明同一段即可（自动覆盖）
	s.SystemPrompt().DeclarePromptSection(...)
	// Stop / 停用：移除，避免模型去调已不存在的 skill
	s.SystemPrompt().RemovePromptSection("skillmgr.skills")

## 名字约束
段名必须是 `<owner>.<名字>`，其中 owner 等于插件名。这条在内核侧强制
（否则插件 A 能声明 `skillmgr.skills` 并夺走插件 B 的段）。

| 方法 | 说明 |
|---|---|
| [`DeclarePromptSection`](#systempromptapideclarepromptsection) | DeclarePromptSection 声明或更新一段系统提示词内容。 |
| [`RemovePromptSection`](#systempromptapiremovepromptsection) | RemovePromptSection 移除一段声明。 |

### `SystemPromptAPI.DeclarePromptSection`

```go
DeclarePromptSection(s PromptSection) error
```

DeclarePromptSection 声明或更新一段系统提示词内容。
同 Section 重复声明会覆盖（同一 owner 只能覆盖自己的段，
不能覆盖别人的）。Content 为空串等价于移除该段。
返回 error 的情形：
  · Section 不符合 `<owner>.<名字>` 形式
  · Owner 与 Section 前缀不一致（试图声明别人的段）
  · 内核未提供注册表（系统提示词声明面未装配）

<small>`systemprompt.go:49`</small>

### `SystemPromptAPI.RemovePromptSection`

```go
RemovePromptSection(section string) error
```

RemovePromptSection 移除一段声明。
单独提供而不是"传空 Content"：插件 Stop / 被停用时这是常见动作，
写成空串容易漏 —— 漏了就会出现"插件已停用，但它的说明还留在
提示词里，模型去调一个不存在的工具"，比没有说明更糟。
移除不存在或不属于自己的段是静默成功（幂等，便于无条件收尾）。

<small>`systemprompt.go:56`</small>

## `TextMemoryAPI`

TextMemoryAPI provides access to chronological text event storage.

| 方法 | 说明 |
|---|---|
| [`Append`](#textmemoryapiappend) |  |

### `TextMemoryAPI.Append`

```go
Append(evt TextEvent) error
```

<small>`memory.go:43`</small>

### `AgentAdminFunc`

```go
type AgentAdminFunc func(rt AgentRuntime, action string, arg map[string]interface{}) (string, error)
```

AgentAdminFunc 处理**类型独有**的管理动作。
通用动作（list/create/inspect/send/destroy/restart）由内核处理，不会到这里。

<small>`agenttype.go:139`</small>

### `AgentHelpFunc`

```go
type AgentHelpFunc func(rt AgentRuntime) string
```

AgentHelpFunc 返回 `admin_child_help(type)` 的正文。

<small>`agenttype.go:142`</small>

### `AgentLoopFunc`

```go
type AgentLoopFunc func(rt AgentRuntime, fr AgentFrame) AgentOutcome
```

AgentLoopFunc 驱动**一帧**任务到终态。
内核每帧调一次；返回 `AgentOutcomeContinue` 表示"还要下一帧"，
`AgentOutcomeDone` / `AgentOutcomeSuspended` 表示本帧结束。
★ 这是**插件特化 agentloop**的落点：它决定这类 agent 怎么思考

	（怎么拼提示词、什么时候停、工具结果怎么处理）。
	它**不**决定"发几条 LLM 调用"——那是内核并发机制（见 target-architecture §5）。

<small>`agenttype.go:135`</small>

### `AgentOutcome`

```go
type AgentOutcome string
```

AgentOutcome 是一次 Loop 调用的结果。

<small>`agenttype.go:247`</small>

### `AgentTypeAction`

```go
type AgentTypeAction struct { Name string Description string // Args 是 JSON Schema properties（可为空）。 Args map[string]interface{} // Required 是必填参数 …
```

AgentTypeAction 是一个管理动作的声明（渲染 schema + 分发用）。

<small>`agenttype.go:59`</small>

### `AgentTypeDef`

```go
type AgentTypeDef struct { // Type 是类型名（唯一键，也是 `admin_child` 的 `type` 参数取值）。 Type string // Description 是一句话说明（进 admin_chil …
```

AgentTypeDef 是一个子 agent 类型的**完整声明**。
插件填它、交给 SDK，之后什么都不用管：实例的构造、生命周期、
调度器、消息落库全由内核按 `Spec` 组装。

<small>`agenttype.go:31`</small>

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

### `AgentTypeSpec`

```go
type AgentTypeSpec struct { // Scheduler 声明输入调度形态。 Scheduler SchedulerKind // Context 声明上下文策略。 Context ContextKind // Memory 声明记忆形 …
```

AgentTypeSpec 声明这类 agent 的**零件组合**。
★ 为什么是"声明"而不是"插件自己 new"：造实例要碰 `IO` / `GraphOpener` /

	`Security` / `child.Registry` —— 那些是内核实现。插件只声明要什么，
	内核负责按声明装好。

<small>`agenttype.go:73`</small>

### `AgentTypeUnregistrar`

```go
type AgentTypeUnregistrar func(typeName string) error
```

AgentTypeUnregistrar 撤销一个类型（仍有存活实例 ⇒ 拒绝）。

<small>`agenttype.go:24`</small>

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

### `AudioURL`

```go
type AudioURL struct { URL string `json:"url"` }
```

<small>`plugin.go:1398`</small>

### `AutoStartOnDemand`

```go
const AutoStartOnDemand
```

AutoStartOnDemand 表示启用但不自启：待 agent 显式拉起。
★ 用它的插件必须配 skill，否则 agent 无从得知要先拉起。

<small>`autostart.go:47`</small>

### `AutoStartOnKernel`

```go
const AutoStartOnKernel
```

AutoStartOnKernel 表示伴随内核启动（缺少该字段时的默认形态）。

<small>`autostart.go:44`</small>

### `CompletionRequest`

```go
type CompletionRequest struct { Messages []Message MaxTokens int // Tools 是本次可用的工具声明（通常来自 AgentRuntime.Tools()）。 Tools []ToolDef // ToolChoice …
```

CompletionRequest 是一次 LLM 调用的请求（中立面）。

<small>`agenttype.go:160`</small>

### `CompletionResponse`

```go
type CompletionResponse struct { Content string Reasoning string ToolCalls []ToolCall FinishReason string Usage map[string]int }
```

CompletionResponse 是一次 LLM 调用的响应（中立面）。

<small>`agenttype.go:172`</small>

### `ContextKind`

```go
type ContextKind string
```

ContextKind 是上下文策略形态。

<small>`agenttype.go:103`</small>

### `EffectiveProxyAuth`

```go
func EffectiveProxyAuth(auth string) string
```

EffectiveProxyAuth 返回生效的鉴权模式（空串与旧值都归一化为 ProxyAuthAgent）。
归一化旧值是关键：下游一律只可能拿到 ProxyAuthAgent，不必各自兼容旧值
（否则每个判断点都要写 `== ProxyAuthAgent || == ProxyAuthAgentLegacy`，
漏一处就是鉴权绕过）。

<small>`proxy.go:165`</small>

### `errTypeUnavailable.Error`

```go
func (e errTypeUnavailable) Error() string
```

<small>`plugin.go:814`</small>

### `ToolError.Error`

```go
func (e *ToolError) Error() string
```

Error 实现 error，便于工具同时走 (ToolError, error) 通道。

<small>`plugin.go:373`</small>

### `FacilityAgent`

```go
const FacilityAgent
```

FacilityAgent 是主 Agent 就绪（**最晚**的一个，通常在插件加载前）。

<small>`facilities.go:45`</small>

### `FacilityConfig`

```go
const FacilityConfig
```

FacilityConfig 是配置快照（cfg）就绪。

<small>`facilities.go:27`</small>

### `FacilityDevice`

```go
const FacilityDevice
```

FacilityDevice 是设备/工具数据面就绪（工具注册与分发、inputch、outputch）。

<small>`facilities.go:52`</small>

### `FacilityKernelIO`

```go
const FacilityKernelIO
```

FacilityKernelIO 是 IOManager + EventBus 就绪。

<small>`facilities.go:29`</small>

### `FacilityLLM`

```go
const FacilityLLM
```

FacilityLLM 是多源 Provider 管理就绪。

<small>`facilities.go:37`</small>

### `FacilityLua`

```go
const FacilityLua
```

FacilityLua 是 Lua 协议适配 VM 就绪。

<small>`facilities.go:31`</small>

### `FacilityMultimodal`

```go
const FacilityMultimodal
```

FacilityMultimodal 是多模态向量空间就绪。

<small>`facilities.go:39`</small>

### `FacilityONNX`

```go
const FacilityONNX
```

FacilityONNX 是依存句法分析器就绪。

<small>`facilities.go:41`</small>

### `FacilitySecurity`

```go
const FacilitySecurity
```

FacilitySecurity 是安全防火墙就绪。
它不是"某项能力"，而是横跨 Core 与全部外部模块的数据面闸门：
Core → 外部、外部 → Core 的每条数据流都经它审查。需要被安全审查后
才能访问外部模块的插件声明依赖它。

<small>`facilities.go:50`</small>

### `FacilitySkills`

```go
const FacilitySkills
```

FacilitySkills 是 skill 真实事实与文件操作设施就绪（内核 skill 模块提供）。

<small>`facilities.go:54`</small>

### `FacilityStageHost`

```go
const FacilityStageHost
```

FacilityStageHost 是阶段管道 + 插件注册表就绪。

<small>`facilities.go:43`</small>

### `FacilitySudo`

```go
const FacilitySudo
```

FacilitySudo 是 sudo 授权设施就绪（内核 sudo 模块提供）。

<small>`facilities.go:56`</small>

### `FacilitySupervisor`

```go
const FacilitySupervisor
```

FacilitySupervisor 是代理生命周期守护就绪。

<small>`facilities.go:33`</small>

### `FacilityTracker`

```go
const FacilityTracker
```

FacilityTracker 是变更追踪（overlayfs）就绪。

<small>`facilities.go:35`</small>

### `ImageURL`

```go
type ImageURL struct { URL string `json:"url"` Detail string `json:"detail,omitempty"` }
```

<small>`plugin.go:1393`</small>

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

### `KnownFacilities`

```go
func KnownFacilities() []string
```

KnownFacilities 返回本 SDK 已知的全部设施名（供工具链校验插件声明）。
★ 它让**打包期**就能发现"插件声明了不存在的设施名" —— 比运行期发现早得多
（运行期发现意味着用户已经装上了那个永不启动的插件）。

<small>`facilities.go:62`</small>

### `MemItem`

```go
type MemItem struct { Role string `json:"role"` Content string `json:"content"` Score float64 `json:"score"` }
```

MemItem represents a memory item in stage context.

<small>`plugin.go:332`</small>

### `MemoryKind`

```go
type MemoryKind string
```

MemoryKind 是记忆形态。

<small>`agenttype.go:115`</small>

### `Message`

```go
type Message struct { Role string `json:"role"` Content string `json:"content"` // ToolCalls 只在 role=assistant 且本轮要调工具时非空。 ToolCalls []ToolC …
```

Message 是一条对话消息（openai-compatible 形态）。
★ 与内核的 `agentAPI.Message` 同构但不共享类型：插件不认识内核实现。

	适配在内核侧（`kernelmod/agenttype`）做一次字段拷贝。

<small>`agenttype.go:150`</small>

### `NormalizeProxyHost`

```go
func NormalizeProxyHost(pluginName string) string
```

NormalizeProxyHost 由插件名派生默认 Host 标签。
下划线转连字符：插件名允许下划线（huawei_smarthome），但 DNS label 不允许，
直接用会导致该子域名无法解析——这里统一转换，避免每个插件各自碰运气。

<small>`proxy.go:196`</small>

### `OnDemandNeedsSkill`

```go
const OnDemandNeedsSkill
```

OnDemandNeedsSkill 说明 auto_start=false 的插件为什么必须有 skill。
这条不是"建议"而是**功能完整性的一部分**：

	插件写了 auto_start=false 但没配 skill
	  ⇒ 该插件的工具不出现在工具的初始清单里
	  ⇒ 模型不知道它存在
	  ⇒ 它永远不会被调用，也永远不会被拉起

也就是说，缺少 skill 的按需插件等价于**没装**，但比没装更糟 ——
它占着磁盘和安装记录，让人以为它可用。

<small>`autostart.go:60`</small>

### `PluginSDK`

```go
type PluginSDK struct { name string regTool ToolRegistrar regToolCtx ToolRegistrarCtx regStage StageRegistrar regAPI APIRegistrar regO …
```

PluginSDK is the main API surface provided to plugins at runtime.
It wraps tool registration, settings, memory, knowledge, LLM, and IO injection.

<small>`plugin.go:591`</small>

### `PromptSection`

```go
type PromptSection struct { // Section 是段名，必须形如 `<owner>.<名字>`（如 "skillmgr.skills"）。 Section string // Owner 是声明者（插件名），必须与 …
```

PromptSection 是一段声明的系统提示词内容。

<small>`systemprompt.go:60`</small>

### `ProxyAuthAgent`

```go
const ProxyAuthAgent
```

ProxyAuthAgent 表示由内核统一保护：浏览器走门户会话
（HologramAgent session cookie），非浏览器客户端走 X-API-Key。
两者都没有时返回 401，而不是把请求透传给上游。

<small>`proxy.go:133`</small>

### `ProxyAuthAgentLegacy`

```go
const ProxyAuthAgentLegacy
```

ProxyAuthAgentLegacy 是旧值的字面量，**只用于兼容读取**，不要在新声明里写它。
这正是 sdkModuleNames 处理 module 路径改名时的同一条教训：**协议值的
改名必须保留旧值的读取路径**，否则存量数据无声失效。

<small>`proxy.go:144`</small>

### `ProxyAuthHomeAgent`

```go
const ProxyAuthHomeAgent
```

Deprecated: 用 ProxyAuthAgent。存量插件的 plugin.json 里写的旧值仍被
ValidProxyAuth/EffectiveProxyAuth 接受（见 ProxyAuthAgentLegacy）。

!!! danger "已废弃"
    不要在新代码里使用。

<small>`proxy.go:149`</small>

### `ProxyAuthNone`

```go
const ProxyAuthNone
```

ProxyAuthNone 表示不经内核鉴权，直接把请求转发给上游。
适用场景：上游自己有鉴权且调用方不是浏览器（设备/嵌入式客户端），
或上游是刻意公开的服务。选用它意味着**信任上游自身的鉴权**，
且该服务在网络层可达范围内对所有人开放。

<small>`proxy.go:139`</small>

### `ProxyDef`

```go
type ProxyDef struct { // Name 是同一插件内多条声明的唯一标识（如 "ui"、"api"）。 // 运行期由 RegisterProxy 的第一个参数填入；声明式由 …
```

反向代理声明：插件告诉 HologramAgent「我起了个 HTTP 服务，请把它反代出去」。
为什么需要：插件自带 Web UI / HTTP API 时，监听地址在插件自己的配置里
（如 127.0.0.1:12100），外部无从得知；而 webui 的对外端口通常只有一个
（默认 :8080，且常经 frp 单端口隧道穿透）。没有声明机制时，用户只能
「知道端口 + 自己配转发」，插件换端口就失效。
设计取舍——**声明式而非注册式**：声明写在 plugin.json 里，由 HologramAgent
在加载插件时读取聚合，而不是让插件在运行期调 API 注册。理由：
 1. 静态可发现：未启动/已崩溃的插件，其服务声明依然可见（可给出准确报错
    「插件 X 声明了 ui 但目标 127.0.0.1:12100 不可达」，而不是静默 404）；
 2. 可版本化：声明随插件包一起分发、可 diff、可审计；
 3. 旧内核无害：manifest 解析忽略未知字段，未支持该能力的 HologramAgent 读旧
    插件、或旧 HologramAgent 读新插件都不会报错。

与 ToolDef / ChannelDef / ConfigDef 同族：SDK 定义声明契约，内核实现行为。
  - **plugin.json 的 proxies 字段**：加载插件时读取聚合，不经过插件进程。
    **静态可发现** —— 插件没启动也能给出「声明了但目标不可达」的准确报错。
    推荐优先用它：随插件包分发、可 diff、可审计。
  - **RegisterProxy(name, def)**：运行期声明。
    内置插件 → 进程内登记，立即生效；
    外部插件 → 经 proc 协议 `proxy.register` 回传内核，落到**同一张表**。
    适合「目标地址要到运行时才知道」的场景（如让系统分配端口）。

历史提醒（两段，都别删）：
· 本文件早期版本写的是「外部插件两种都支持」，那是**错的**，造成"声明了却没被反代、排查时只查端口"的真实困境；· 随后改成了「仅内置插件有效」并明确写出这条边界 —— 那是对的，但仍是"写了不生效"。
真正的解法是**补协议**，不是改文档措辞。
安全性：**不声明 = 不被反代**。声明本身就是能力声明，因此不需要在
capabilities 里另外开一个开关——最小权限默认生效。
# 单一入口原则（强制要求）
**一个声明 = 一个入口**。被反代的插件必须让它的全部资源与接口都能从
该入口的一个基准路径出发访问到，不得依赖「入口之外的根路径」。
为什么强制：反代有两种挂载形态，而它们对「根路径」的处理截然不同——

	Host 形态（host）：插件独占 <标签>.<基域名>，根路径就是插件的根。
	                  根绝对路径（fetch('/api/x')）**天然正确**。
	Path 形态（path）：插件挂在门户自身 host 的某个前缀下，根路径属于**门户**。
	                  此时插件里的 fetch('/api/x') 会打到门户自己的 /api/x
	                  —— 静默错路由，页面能开但功能全坏。

于是「同一个插件必须同时支持两种形态」这条要求，等价于：

	**插件内部一律使用相对路径**（或基于 <base>/location 推导的路径），
	绝不硬编码以 / 开头的绝对路径。

这样同一份前端在两种形态下都正确，插件作者也不必知道自己被挂在哪。
反代层据此可以：外部子域可用时给 Host 形态，子域不可用（证书/放行限制）
时给 Path 形态，**无需插件配合改动**。
自检（插件作者在本地就该做）：把页面挂到 <门户>/<任意前缀>/ 下访问，
所有请求都必须仍然打到插件自己。
例：某插件前端写死 fetch('/api/status')，配在 /p/huawei/ 下会打到
门户的 /api/status（404 或返回门户数据）；改成相对路径后两种形态同时可用。
ProxyDef 是一个服务的**反代声明体**。
与 ToolDef 同构：Name 同时出现在字段与 RegisterProxy 的第一个参数里
（ToolDef 也是这么做的 —— 字段供 plugin.json 序列化，参数供运行期调用）。
Name 只用于展示、日志与冲突提示，**不参与路由**（路由键是 Host 与 Path）。

<small>`proxy.go:63`</small>

### `ProxyRegistrar`

```go
type ProxyRegistrar func(name string, def ProxyDef)
```

ProxyRegistrar 由内核注入（与 ToolRegistrar / InputChannelRegistrar 同族）。
插件不直接调它，用 RegisterProxy。
为什么需要运行期注册（明明有 plugin.json 自动发现）：**内置插件**
（编译进内核、没有独立插件目录与 plugin.json，如 remotedevice）扫不到；
而它们恰恰最需要被反代出去（设备网关就是内置的）。两种来源互补：
  - 外部插件 → plugin.json 的 proxies（静态，未启动也可见）
  - 内置插件 → RegisterProxy（运行期，随 Start 注册）

<small>`proxy.go:297`</small>

### `ProxyRegistrarMissing`

```go
type ProxyRegistrarMissing func(name string, def ProxyDef)
```

ProxyRegistrarMissing 是「RegisterProxy 被调用、但没有注册回调」时的告警钩子。
存在理由：外部插件跑在子进程里，内核从未向它注入 ProxyRegistrar
（proc 协议无 proxy 注册方法），于是它的 RegisterProxy 是空实现。
不告警的话，声明就**彻底静默消失** —— 用户只能看到“声明了却没被反代”。
sdk 包不直接打日志（它被插件进程与工具链复用，不应绑定日志实现），
由内核侧通过 SetProxyRegistrarMissing 注入。未注入时保持完全安静
（工具链、单元测试不需要噪声）。

<small>`proxy.go:306`</small>

### `PluginSDK.RawFiles`

```go
func (s *PluginSDK) RawFiles() RawFilesAPI
```

SetMemoryAPI sets the memory API (called by the core at startup).
RawFiles 返回随包分发资源的读取接口（内核装配时注入）。
未注入时返回 nil —— 那是旧内核或测试环境。插件应判空后**响亮失败**，
而不是拿一个空实现继续（会表现为"资源读出来是空的"，与"资源不存在"难区分）。

<small>`plugin.go:1093`</small>

### `agentTypeAPI.Register`

```go
func (a agentTypeAPI) Register(def AgentTypeDef) error
```

<small>`plugin.go:786`</small>

### `PluginSDK.RegisterProxy`

```go
func (s *PluginSDK) RegisterProxy(name string, def ProxyDef)
```

RegisterProxy 声明一个需要 HologramAgent 反代出去的服务。
与 RegisterTool / RegisterInputChannel / RegisterOutputChannel 同一风格：
显式给名字 + 声明体。名字用于展示、日志与冲突提示（不参与路由 —— 路由键是
def.Host / def.Path）。
用法（通常在 Start 里调用）：

	s.RegisterProxy("ui", sdk.ProxyDef{
	    Host: "myapp", Target: "127.0.0.1:12100",
	内置插件（编译进内核、无 plugin.json）→ 进程内登记，立即生效
	外部插件（子进程 / plugin.bin）      → 经 proc 协议 `proxy.register`
	                                        回到内核，落到同一张表

反代层只认表，所以「写代码里」与「写 plugin.json 里」不再是
一个生效、一个静默失效，而是两种等价写法。仍建议优先 plugin.json：
声明随插件包分发、可 diff、可审计，且插件没启动也能被准确报错。
**不做去重**：同一 Host/Path 被两条声明占用时由反代层判定冲突并明确报错，
而不是在这里静默吞掉 —— 插件作者需要看见冲突。

<small>`proxy.go:346`</small>

### `PluginSDK.RegisterSudoProvider`

```go
func (s *PluginSDK) RegisterSudoProvider(name string, def SudoProviderDef, handler ToolHandler) error
```

RegisterSudoProvider 像 RegisterOutputChannel 一样注册本插件的一条 sudo
授权请求途径：name 是 provider 标识（默认对外工具名 sudo_request_<name>），
handler 是收到待处理请求后发起/完成验证的工具处理体。
该工具在普通工具表中受既有插件/工具授权过滤；压栈后仅这类工具可见。

<small>`plugin.go:863`</small>

### `PluginSDK.RegisterSudoRequire`

```go
func (s *PluginSDK) RegisterSudoRequire(item string, def SudoRequireDef) error
```

RegisterSudoRequire 注册本插件的一个 sudo_require 触发项（如 "cmd_run"）。
完整授权项标识为 <plugin>.<item>，用于按插件/项的启停配置。

<small>`plugin.go:845`</small>

### `PluginSDK.RegisterToolCtx`

```go
func (s *PluginSDK) RegisterToolCtx(name string, def ToolDef, handler ToolHandlerCtx) error
```

RegisterToolCtx 注册一个**可取消**的工具（可选，长任务推荐）。
宿主不支持时自动降级到 RegisterTool 并包一层 context.Background()：
功能不丢，只是拿不到取消。插件不必为此写两套代码。

<small>`plugin.go:929`</small>

### `sudoAPI.Requests`

```go
func (a *sudoAPI) Requests(args map[string]interface{}) []SudoRequest
```

<small>`sudo.go:108`</small>

### `sudoAPI.Require`

```go
func (a *sudoAPI) Require(args map[string]interface{}, item, reason string) (interface{}, bool)
```

<small>`sudo.go:89`</small>

### `sudoAPI.Resolve`

```go
func (a *sudoAPI) Resolve(requestID string, decision SudoDecision) error
```

<small>`sudo.go:154`</small>

### `SDKVersion`

```go
var SDKVersion
```

SDKVersion 是对外暴露的 SDK 版本号。

<small>`plugin.go:13`</small>

### `ScenePolicyAuto`

```go
const ScenePolicyAuto
```

场面策略：决定一次输入是否参与**场面识别**（场景式记忆）。
与前两项再正交一轴：NoMemory 管「进不进记忆计算」、ContextPolicy 管
「裁不裁上下文」、RecallPolicy 管「召不召回记忆」，本项管的是
「这条输入算不算一场戏的一部分」——它决定输入会不会产出现场指纹
（通道/对话对象/工具/话题/时段），进而决定会不会长出、命中、写入场景。
默认（空串或 ScenePolicyAuto）**参与**，保持既有行为：场景式记忆自
对所有通道无条件生效，没有开关。不默认关有两个原因：
 1. 场景只**附加**现有记忆的检索路，不改记忆本体，默认关会让存量
    通道突然失去场景召回；
 2. 「关」是少数意图（内部信噪通道），少数意图不该是默认——
    与 ContextPolicy 刻意相反（同为破坏性操作，那里是默认关）。

该关的典型是纯内部通道：system（内核自循环）、kernel、timer、healthcheck。

<small>`plugin.go:149`</small>

### `ScenePolicyNone`

```go
const ScenePolicyNone
```

场面策略：决定一次输入是否参与**场面识别**（场景式记忆）。
与前两项再正交一轴：NoMemory 管「进不进记忆计算」、ContextPolicy 管
「裁不裁上下文」、RecallPolicy 管「召不召回记忆」，本项管的是
「这条输入算不算一场戏的一部分」——它决定输入会不会产出现场指纹
（通道/对话对象/工具/话题/时段），进而决定会不会长出、命中、写入场景。
默认（空串或 ScenePolicyAuto）**参与**，保持既有行为：场景式记忆自
对所有通道无条件生效，没有开关。不默认关有两个原因：
 1. 场景只**附加**现有记忆的检索路，不改记忆本体，默认关会让存量
    通道突然失去场景召回；
 2. 「关」是少数意图（内部信噪通道），少数意图不该是默认——
    与 ContextPolicy 刻意相反（同为破坏性操作，那里是默认关）。

该关的典型是纯内部通道：system（内核自循环）、kernel、timer、healthcheck。

<small>`plugin.go:150`</small>

### `SchedulerKind`

```go
type SchedulerKind string
```

SchedulerKind 是输入调度形态。

<small>`agenttype.go:93`</small>

### `SecretInfo`

```go
type SecretInfo struct { Alias string `json:"alias"` Source string `json:"source"` // intercepted | submitted Note string `json:"note,omitempty"` CreatedAt stri …
```

SecretInfo 是一条变量的元信息（**不含明文**）。

<small>`secrets.go:86`</small>

### `PluginSDK.Secrets`

```go
func (s *PluginSDK) Secrets() SecretsAPI
```

Secrets returns the kernel secret vault API.
★ 内核未启用安全模块时它**不是 nil**，而是 Available() 返回 false 的
实现 —— 这样插件可以统一地"先问 Available 再决定"，不必到处判空。

<small>`plugin.go:719`</small>

### `PluginSDK.Security`

```go
func (s *PluginSDK) Security() SecurityAPI
```

Security 返回**策略声明面**（插件声明安全档位；判定由内核执行）。
★ 只声明、不判定：本接口没有 CheckTool 之类的方法 —— 那属于内核。
插件自判会让策略分散到每个插件、且插件崩溃即策略失效。

<small>`plugin.go:728`</small>

### `SecurityProfile`

```go
type SecurityProfile struct { // Name 是档位名，必须形如 `<owner>.<档位>`（如 "qq.guest"）。 Name string // Owner 是声明者（插件名）。与 Name 的前缀� …
```

SecurityProfile 是一个**命名安全档位**的声明。
与 ToolPolicy 类配置的区别：档位是**运行时可选**的（按 inputch 输入
携带的参数选择），不是全局生效的。

<small>`security.go:56`</small>

### `PluginSDK.SetAgentTypeRegistrar`

!!! warning "仅内核内置插件可用"
    桥接模板不注入 SetAgentTypeRegistrar；子 agent 类型注册面仅内置插件可用。

```go
func (s *PluginSDK) SetAgentTypeRegistrar(r AgentTypeRegistrar, u AgentTypeUnregistrar)
```

SetAgentTypeRegistrar 由**运行时**注入注册口（插件业务代码不用调它）。

<small>`plugin.go:768`</small>

### `PluginSDK.SetProxyRegistrar`

```go
func (s *PluginSDK) SetProxyRegistrar(r ProxyRegistrar)
```

SetProxyRegistrar 由内核注入。插件不直接调它（与 SetInputChannelRegistrar 同族）。

<small>`proxy.go:320`</small>

### `PluginSDK.SetProxyRegistrarMissing`

```go
func (s *PluginSDK) SetProxyRegistrarMissing(fn ProxyRegistrarMissing)
```

SetProxyRegistrarMissing 由内核注入「声明无处落地」的告警实现。
插件不调用它。

<small>`proxy.go:310`</small>

### `PluginSDK.SetSudoRequireRegistrar`

```go
func (s *PluginSDK) SetSudoRequireRegistrar(r SudoRequireRegistrar)
```

SetSudoRequireRegistrar 由内核/桥接运行时注入 sudo_require 注册回调。

<small>`plugin.go:837`</small>

### `PluginSDK.SetToolRegistrarCtx`

```go
func (s *PluginSDK) SetToolRegistrarCtx(r ToolRegistrarCtx)
```

SetToolRegistrarCtx 由**运行时**注入带 ctx 的注册口。
插件业务代码不需要调用它：proc 模板在自己的初始化里注入，
之后插件用 RegisterToolCtx 注册的工具就会进入可取消路径。

<small>`plugin.go:920`</small>

### `PluginSDK.Sudo`

```go
func (s *PluginSDK) Sudo() SudoAPI
```

Sudo 返回插件使用的 sudo 运行时面（Require / Requests / Resolve）。

<small>`plugin.go:823`</small>

### `SudoDecision`

```go
type SudoDecision struct { Approved bool `json:"approved"` Reason string `json:"reason,omitempty"` }
```

SudoDecision 是 provider 对一条请求的验证结果。

<small>`sudo.go:57`</small>

### `SudoGrantArgKey`

```go
const SudoGrantArgKey
```

SudoGrantArgKey 是内核在工具参数中注入的已授权旁路键（JSON 字符串）。

<small>`sudo.go:19`</small>

### `SudoProviderDef`

```go
type SudoProviderDef struct { Description string `json:"description,omitempty"` // ToolName 是暴露给模型的请求工具名；留空默认 sudo_request_<name>。 ToolName st …
```

SudoProviderDef 描述一个插件注册的 sudo 请求途径。

<small>`sudo.go:32`</small>

### `SudoRequest`

```go
type SudoRequest struct { ID string `json:"id"` BatchID string `json:"batch_id,omitempty"` FrameID string `json:"frame_id,omitempty"` AgentID string `json:"agent_id,omi …
```

SudoRequest 是一条待验证的 sudo 授权请求（内核在 provider 工具参数中下发）。

<small>`sudo.go:41`</small>

### `SudoRequestArgKey`

```go
const SudoRequestArgKey
```

SudoRequestArgKey 是内核在授权请求工具参数中注入的待处理请求旁路键。

<small>`sudo.go:21`</small>

### `SudoRequireDef`

```go
type SudoRequireDef struct { Description string `json:"description,omitempty"` // Timeout 是授权超时（duration 字符串如 "10s"）；留空使用默认 10s。 Timeout st …
```

SudoRequireDef 描述一个插件注册的 sudo_require 触发项。

<small>`sudo.go:25`</small>

### `SudoRequireMarkerKey`

```go
const SudoRequireMarkerKey
```

SudoRequireMarkerKey 是工具 handler 返回的 sudo_require 标记键。

<small>`sudo.go:17`</small>

### `SudoRequireRegistrar`

```go
type SudoRequireRegistrar func(item string, def SudoRequireDef) error
```

SudoRequireRegistrar 是 sudo_require 触发项注册回调（宿主注入）。

<small>`sudo.go:77`</small>

### `SudoResolveFunc`

```go
type SudoResolveFunc func(requestID string, decision SudoDecision) error
```

SudoResolveFunc 由宿主注入，用于把验证结果提交给内核。

<small>`sudo.go:63`</small>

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

### `ToolError`

```go
type ToolError struct { // Field 是出错的参数字段名（参数校验失败时填）。 Field string `json:"field,omitempty"` // Reason 是机器可读的原因码： …
```

ToolError 描述一次工具调用的失败原因。
存在的理由：失败若只表达为文本，模型无法定位到字段，只能原样重试
（参数被截断或 JSON 写坏，工具却只回报 "command is required" 这类与真因无关的错）。
⚠️ 零值语义：插件**不必**改用本类型。内核的失败识别同时兼容既有三种约定
（{"error":…}、{"isError":true,…}、显式 error 返回），见 core.isToolError。
本类型是给**新写**的工具用的可选项，不是迁移要求。

<small>`plugin.go:361`</small>

### `ToolHandlerCtx`

```go
type ToolHandlerCtx func(ctx context.Context, args map[string]interface{}) (interface{}, error)
```

ToolHandlerCtx 是**可选**的带取消语义 handler。
## 插件作者**不需要**改代码
内核超时后要让插件停止执行，这件事由**运行时**接住：proc 模板收到
call.cancel 就 cancel 对应调用的 ctx。用旧签名的 handler 照旧跑完，
行为与今天完全一致；只有**主动想配合取消**的长任务工具才需要这个类型。
## 什么时候值得用
执行体里有长阻塞（HTTP、等子进程、轮询设备）时，用 Ctx 版可以让取消
立即生效，而不是白跑完再丢结果。纯内存计算（毫秒级）没有必要。
## 约定
  - ctx 只在**本次调用**内有效，不要缓存；
  - 把 ctx 传给下游阻塞调用（http.NewRequestWithContext / exec.CommandContext）；
  - 返回时用 defer 清理；不要假设调用方还在等结果（它可能已经走了）。

<small>`plugin.go:37`</small>

### `ToolRegistrarCtx`

```go
type ToolRegistrarCtx func(name string, def ToolDef, handler ToolHandlerCtx) error
```

ToolRegistrarCtx 是带 ctx 的注册口（由运行时/宿主注入）。

<small>`plugin.go:50`</small>

### `agentTypeAPI.Unregister`

```go
func (a agentTypeAPI) Unregister(typeName string) error
```

<small>`plugin.go:798`</small>

### `PluginSDK.UnregisterOutputChannel`

!!! warning "仅内核内置插件可用"
    桥接模板只注入 SetOutputChannelRegistrar，不注入 SetOutputChannelUnregistrar；外部插件调用 UnregisterOutputChannel 无注销效果（返回 nil），需重载插件；内置插件由内部 SDK 注入并生效。

```go
func (s *PluginSDK) UnregisterOutputChannel(name string) error
```

UnregisterOutputChannel 注销一个输出通道（动态通道随资源生灭时必须调用）。

<small>`plugin.go:1030`</small>

### `ValidProxyAuth`

```go
func ValidProxyAuth(auth string) bool
```

ValidProxyAuth 校验 Auth 取值；空串合法（等价 ProxyAuthAgent）。
同时接受旧值 ProxyAuthAgentLegacy —— 存量 plugin.json 里写的仍是它。

<small>`proxy.go:153`</small>

### `ValidProxyHostLabel`

```go
func ValidProxyHostLabel(label string) bool
```

ValidProxyHostLabel 校验子域名标签是否合法（DNS label 规则）。
独立成导出函数：插件作者在写声明时、HologramAgent 在加载时、工具链在打包时
都要用同一套规则判定，避免三处各写一份而互相不一致。

<small>`proxy.go:175`</small>

### `ValidScenePolicy`

```go
func ValidScenePolicy(policy string) bool
```

ValidScenePolicy 校验场面策略取值；空串等价于 ScenePolicyAuto。

<small>`plugin.go:154`</small>

### `ValidateProxyDef`

```go
func ValidateProxyDef(d ProxyDef) string
```

ValidateProxyDef 校验一条反代声明，返回人类可读的错误说明（合法时为空）。
为什么要在 SDK 里做校验：HologramAgent 加载插件时必须能明确拒绝坏声明并说明
原因（而不是静默忽略导致用户以为配好了）；插件作者也需要在本地就能查出
拼错的 Target/Host。同一套规则两端共用。

<small>`proxy.go:222`</small>

