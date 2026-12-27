# 内部插件：自定义 agent 类型与虚拟机制

HologramAgent 的插件有两种运行形态：

- **外部插件**（子进程 / Lua）：只使用公开 SDK，能力经进程边界与显式注入面收窄；
- **内置插件**（Go 包，与内核同进程）：使用完整内部 SDK，除公开面外还能注册**自定义子 agent 类型**，并使用内核状态/配置/知识/工具等内部面。

> 内部插件可以注册 agent 类型，是它与外部插件最重要的结构差异之一：类型声明里包含 Go 回调（`Loop`/`Admin`/`Help`），跨进程无法携带函数值，因此公开桥接**不注入** `SetAgentTypeRegistrar`，外部插件调用 `AgentTypes()` 会失败/不可用。

## 1. 注册自定义 agent 类型

内置插件在 `Start(s *sdk.PluginSDK)` 里调用 `s.AgentTypes().Register(def)`：

```go
s.AgentTypes().Register(sdk.AgentTypeDef{
    Type:        "watcher",          // 唯一类型名，也是 admin_child 的 type 取值
    Description: "事件值守子 agent",
    // 创建时的通道要求：无通道的一次性执行体保持 false
    NeedsInputCh:  true,
    NeedsOutputCh: false,
    Actions: []sdk.AgentTypeAction{
        {Name: "snapshot", Description: "读取当前值守摘要", Args: nil},
    },
    Spec: sdk.AgentTypeSpec{
        Scheduler:    sdk.SchedulerStandard, // none（单槽覆盖）| standard（队列+四级中断）
        Context:      sdk.ContextWindow,     // none | window（整窗不裁，撞窗上报父）| relevance
        Memory:       sdk.MemoryLight,       // none | light（只读主库+temp）| full
        ToolSide:     "",                    // 插件类型实例统一是子实例；只允许空或 "child"
        DenyTools:    []string{"admin_child", "output_send__*"},
        Capabilities: []string{"text"},      // 空默认为 text；也可声明 rt/audio 等
    },
    Loop:  myLoop,   // func(rt AgentRuntime, fr AgentFrame) AgentOutcome
    Admin: myAdmin,  // 仅类型独立管理动作；通用动作由内核统一处理
    Help:  myHelp,   // admin_child_help(type) 文本
})
```

- 类型注册后，`admin_child(type="watcher", action="create", arg={...})` 可直接创建实例；内核按 `Spec` 组装调度器、上下文、记忆、子实例登记与持久化，插件不需要自己 `new` 实例或碰内核内部数据结构。
- 通用管理动作（`list/create/inspect/send/destroy/restart/destroy_all`）由内核实现，**不要**在 `Actions` 中重复声明；`Admin` 只接收类型独有动作。
- 卸载/撤销类型用 `s.AgentTypes().Unregister("watcher")`：仍有存活实例时会被拒并列出实例 id；插件停止时由生命周期统一清理。
- `Loop` 驱动一帧任务，返回 `AgentOutcomeDone` / `Continue` / `Suspended` / `Failed`。`AgentRuntime` 只暴露 `ID` / `IsChild` / `Tools` / `Complete` / `RunTools` / `Publish` / `Logf`；`AgentFrame` 提供输入、消息追加、工具调用/结果、响应和标记读写。`Runtime.Tools()` 返回的已经是**按本实例虚拟设备面裁剪后的工具声明**，插件不用自己判断别的 agent 的权限。
- 同一个内核里既有内置类型（main/resident/rtchild/worker/safemode）也有插件类型，全部走同一张类型表（`registry`）；换类型不改装配代码。

## 2. 内部虚拟机制

内核不把“全局唯一表”直接交给实例，而是按 `agentID` 派生**每实例虚拟视图**：视图持有真实表指针，算定可见性/授权，判定与渲染使用同一张表。

### 2.1 虚拟插件面

- 每个实例有自己的插件可见集合：插件/工具三档授权（`allowed_plugins/add_plugins/deny_plugins`、`allowed_tools/add_tools/deny_tools`）按表运算 `(全量 ∩ Allow) ∪ Add − Deny` 裁剪。
- 插件管理写操作（启动/停止/禁用/重载）要求 `writable`（根实例）+ 目标插件在实例可见集合内；子实例只读。
- 插件注册的工具/阶段/通道同样受该实例插件可见性过滤；插件卸载时按生命周期统一摘除工具、stage、IO 声明、skill 归属与 sudo 触发项/provider 请求。

### 2.2 虚拟设备/工具面（DeviceFace）

- 基座与类型渲染工具、执行工具都经本实例的 `DeviceFace`：插件工具、IO 设备工具、内核族工具、槽内工具分别按实例授权与 side 裁剪；`PublicToolDefs()` / 执行链使用同一判定。
- 工具级授权由虚拟设备面回答；模型点名调用一个渲染面裁掉的工具也会被执行面拒绝，而不是靠“工具不存在”兜底。
- 插件侧按调用方身份访问跨实例能力时，工具回调传 `sdk.CallerAgent(args)`（内核从活动工具调用旁路注入并校验），不采信插件自报的 agent 身份。
- sudo 授权途径工具（`ToolDef.SudoProvider` 工具）仅在 agent 的 sudo 栈活跃时出现在实例工具表；普通工具在栈活跃时收起，授权帧/请求按 agent 实例隔离、按 `FrameID` 配对。

### 2.3 虚拟 IO 与通道

- `inputch` 是最基本的输入路由单位：登记表存在内核，实例视图只看到自己的/未分配的通道；输入在进入内核前由 `RouteInputByOwner` 按 Owner 路由——划给子实例的通道输入只流向子，未归属归根兜底，悬空通道进入 stash 不静默丢弃。
- `outputch` 与设备工具按实例输出白名单过滤；通道名/能力位/输出目标由内核执行链统一判定。
- 历史/上下文、记忆、知识等跨实例数据面同样按实例视图/凭据（`CallerAgent`、`SkillViewFor`）裁剪。

### 2.4 虚拟 skill 视图与 sudo 栈

- 技能事实只有一份（`kernelmod/skill`），每个实例通过 `DeviceFace.SkillViewFor(agentID)` / `Agent.SkillView()` 得到按来源插件可见性、`allowed_skills/add_skills/deny_skills` 与写门禁裁剪后的视图；提示词索引也由同一视图生成，不维护第二套判定。
- sudo 授权状态按 agent 实例持有：每实例私有 sudo 栈、请求表、模式（core.sudo.mode: full/observe/auth）与授权项启停；插件注册 require 触发项与 provider 请求途径，内核统一处理互斥压栈、首过幂等、超时重选、批量验证、验证后自动重跑与 LLM 源错误清栈，见 [sudo 授权](sudo.md)。

## 3. 能力边界速查

| 能力 | 外部插件（proc/Lua） | 内置插件（Go） |
| --- | --- | --- |
| 公开工具/通道/阶段/技能/安全/密钥/SDK 面 | ✅ 桥接显式注入 | ✅ 直接持有 `*internal/sdk.PluginSDK` |
| 注册自定义 agent 类型（`AgentTypes()`） | ❌ 不注入（需 Go 回调） | ✅ `SetAgentTypeRegistrar` 注入 |
| 内核状态/统计/追踪/监督/插件管理/工具表等内部面 | ❌ 收窄/withheld | ✅ 完整内部 SDK（具体方法见内部包） |
| 独立进程崩溃隔离 | ✅ | ❌ 同进程（内置插件必须达到上线标准） |

完整公开 API 清单、能力分层与内核虚拟面实现位置见 API 参考与主仓 `ARCHITECTURE.md`。
