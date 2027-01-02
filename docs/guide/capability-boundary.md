# 能力边界：哪些 API 外部插件能用

HologramAgent 有两类插件：

| 类型 | 说明 | 分发 |
|---|---|---|
| **外部插件** | 第三方开发，编译成 `.hmap` 后安装 | 独立分发，**可闭源** |
| **内置插件** | 编译进内核，`init()` 自注册 | 随内核发行，需合入主仓 |

SDK 包是**同一个** `github.com/JianFeeeee/hologramagentsdk/sdk`，但两类插件拿到的**能力不同**：
外部插件跑在独立进程里，由内核通过桥接注入能力（IPC，不是共享内存里的直接调用）。

本页说明边界在哪、为什么，以及**怎么在写代码前就知道某个 API 是否可用**。

## 一句话规则

> **公开 SDK 包里声明的符号，不等于外部插件拿得到。**

原因是：有些能力只有进程内的内置插件才可能拥有（比如直接持有内核对象、注入事件发布通道、
注册子 agent 类型）。外部插件通过桥接运行时拿到的是一份**受注入的能力集合**。

判断依据有三处，逐条可核对：

1. `tools/hmapdev/templates/proc_main.go.tmpl` 的 `buildPluginSDK()` 实际注入了哪些 `Set*API`；
2. `internal/plugin/proc/` 的 RPC 协议表与能力组（`capability.go` / `protocol.go`）；
3. 内核侧 `internal/sdk`（内置插件完整面）。

## 外部插件可用的能力

以下接口由桥接运行时注入，外部插件可直接调用：

| API | 说明 | 备注 |
|---|---|---|
| `Settings()` / `PluginName()` | 读写自己的配置、获取插件名 | |
| `Memory()` / `TextMemory()` / `DocMemory()` / `Knowledge()` | 图记忆 / 文本事件 / 文档 / 知识库 | 受安全与权限链约束 |
| `LLM()` | 调用模型 / 管理 LLM 源 | 关闭的来源不会出现 |
| `Social()` | 社交图谱**只读** 6 个方法 | 写操作仅内置插件 |
| `Secrets()` | 声明与读取己方密钥 | 密钥值与脱敏由内核 security 处理 |
| `Security()` | 声明命名安全档位（`DeclareProfile` / `DeclareProfiles`） | 只声明，判定在内核 |
| `Skills()` | skill 服务（注册/查询/管理） | 见下节能力声明 |
| `RawFiles()` | 读取本插件随包的 `rawfile/` 与 `work/` | 直接本地读取 |
| `PluginMgr()` | 管理插件：`ReloadOne` / `ListLoadedPlugins` / `IsPluginDisabled` / `StopPlugin` / `StartPlugin` / `IsPluginRuntimeStopped` 共 6 个方法 | 完整内部接口更多方法不在公开面 |
| `RegisterTool` / `RegisterStage` / `RegisterPluginAPI` | 注册工具、阶段钩子、插件 API | |
| `RegisterInputChannel` / `RegisterOutputChannel` | 注册输入/输出通道 | 注销见下方边界 |
| `InjectText*` / `InjectInterrupt*` / `InjectInputSync*` / `Inject*Media*` | 注入输入与中断 | 带 `*Opts` 可声明 `NoMemory` / `ContextPolicy` / `RecallPolicy` / `ScenePolicy` / `SecurityProfile` / `Priority` / `TurnHint` / `Payload` |
| `SetToolBlocks` / `SetAutoRestart` / `RegisterStopHandler` / `RegisterOnRemoveHandler` | 媒体块、自动重启、生命周期回调 | |
| `CallerAgent(args)` | 从工具回调参数取调用发起实例 ID | 供 `Skills()` 等按实例 API 使用 |

## 外部插件不可用 / 受限的 API

这些符号在公开包里仍存在（为编译兼容与内置插件复用），但在外部插件路径上拿不到或行为受限。
文档中带 <span class="api-badge api-badge-builtin">仅内置</span> 标记，汇总见
[仅内置插件可用](../api/builtin-only.md)。

| API | 外部插件的实际情况 | 该用什么 |
|---|---|---|
| `sdk.PluginSDK.Events()` | **恒为 nil**：桥接模板不注入 event subscriber | 声明需要订阅的事件，由生成的运行时走 `events.subscribe`；Lua 插件用 `sdk.events.subscribe` |
| `sdk.PluginSDK.SetEventSubscriber`、`EventSubscriber` | 不注入；公开接口也刻意只有 `Subscribe` 没有 `Publish` | 同上 |
| `sdk.PluginSDK.SystemPrompt()` / `SetSystemPromptAPI` | **恒为 nil**：桥接模板不注入 | 插件无法声明提示词段；提示词裁剪由基座统一合成 |
| `UnregisterOutputChannel` | 桥接模板只注入 registrar、**不注入 unregistrar**；调用返回 nil 但不注销（静默无效） | 需要下线通道时重载/停用插件；内置插件可用真实注销 |
| `sdk.PluginSDK.AgentTypes()` / `SetAgentTypeRegistrar` | 不注入 | 子 agent 类型注册面仅内置插件可用（见[内部插件与虚拟机制](agent-types.md)） |
| `sdk.PluginSDK.KernelControl()` / `SetKernelControlAPI` | 不注入 | 内核重启/关机仅内核控制面处理，不授予外部插件 |
| `PriorityL4` | 外部插件声明会被内核**夹到 L3** | 用 `PriorityL1`–`PriorityL3` |
| `RegisterChannel` / `UnregisterChannel` / `ListChannels` / `OutputChan` / `InjectInput` / `InjectInterrupt` | 只存在于内核内部 SDK | 用公开的通道注册与注入方法 |
| `SocialAPI` 写操作 | 公开接口只有 6 个**只读**方法 | 读用 `Social().GetPerson` 等；写需内置插件 |
| `PluginMgr()` 的其余方法 | 公开 `PluginMgrAPI` 只有 6 个方法 | 就这 6 个；`EnablePlugin` / `DisablePlugin` / `RemovePlugin` 等属内部接口 |

## 能力声明（`capabilities`）

插件产物 `plugin.json` 可声明 `capabilities` 数组，内核按能力组对 `proc` RPC 做最小权限校验。
**未声明 `capabilities` 的存量插件不受限**（向后兼容）；一旦声明，必须包含所需能力组，否则对应
RPC 会被明确拒绝，而不是静默失败。

与插件作者最相关的组：

| 能力组 | 覆盖的调用 |
|---|---|
| `core` | 注册工具/阶段/通道、读写自己的配置、密钥 `Secrets()`、安全档位声明 `Security()`、随包资源 `RawFiles()`、基础生命周期（无需声明也允许） |
| `io` | 注入输入/中断、`SetToolBlocks` |
| `memory` / `doc_memory` / `text_memory` / `knowledge` | 对应记忆/知识 API |
| `llm` | 切换/调用 LLM 源 |
| `social` | 社交图谱读取 |
| `events` | 订阅内核事件 |
| `plugin_mgr` | 查询/重载/启停其他插件 |
| `settings_cross` | 读写核心配置与其他插件配置 |
| `skills` | `skill.*` 服务（**声明了 capabilities 就必须含 `"skills"` 才能用 Skills API**） |

> `Secrets()` / `Security()` / `RawFiles()` 与自身配置读写同属基础能力（`core`），不需要额外声明。
> 能力组在 `plg.json` 中声明，`hmapdev build` 会透传到产物 `plugin.json`。

`skills` 组的门禁细节：

- 注册面 `Register` / `RegisterPath` / `Unregister` 的 owner 由内核绑定为**本插件名**，不能冒名；
- 读/写面带 `callerAgent` 的方法必须传 `sdk.CallerAgent(args)`；内核校验它确实来自当前正在本插件上进行的工具调用，防止子进程伪造其他实例身份；
- 写动作（`create` / `install` / `export` / `unload` / `setEnabled`）另受内核写权限检查，仅根/主 agent 可写。

## 怎么快速确认

- 用文档站的 API 搜索，带 <span class="api-badge api-badge-builtin">仅内置</span> 的就是外部不可用；
- 直接看 [仅内置插件可用](../api/builtin-only.md) 汇总页；
- 读 `tools/hmapdev/templates/proc_main.go.tmpl` 的 `buildPluginSDK()` 核对注入点；
- 读 `internal/plugin/proc/capability.go` 核对 RPC 方法归入哪个能力组。

## 为什么这样设计

不是为了限制，而是**IPC 边界决定了能力边界**：外部插件跑在独立进程里，内核只能通过显式的注入点把能力交过去。
凡是需要「持有内核内部数据结构」的能力（事件发布通道、IO 通道、插件注册表全量操作、子 agent 类型注册），进程外都无法安全暴露。

这套边界同时带来好处：插件崩溃不会带崩内核（进程隔离），以及**插件可以闭源**（SDK 是 NOCLAUDE 许可）。
