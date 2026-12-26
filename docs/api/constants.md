<!-- 本页由 tools/apidoc/gensite 从源码生成，请勿手改；要改文档就改 sdk/*.go 的注释。 -->

# 常量与枚举

SDK 里的取值枚举。其中带「仅内置」标注的取值在内核侧会被夹到较低级别。

## SchedulerNone 等

| 名称 | 说明 |
|---|---|
| `SchedulerNone` | SchedulerNone：无队列，单槽覆盖（最新者胜）。rt 用这个。 |
| `SchedulerStandard` | SchedulerStandard：标准队列 + 四级抢占 + 挂起恢复。主 / 驻留用这个。 |

## ContextNone 等

| 名称 | 说明 |
|---|---|
| `ContextNone` | ContextNone：不持有上下文（一次性执行体，worker 用这个）。 |
| `ContextWindow` | ContextWindow：整窗不裁，撞窗口上报父（驻留 / rt 用这个）。 |
| `ContextRelevance` | ContextRelevance：按相关性裁剪（主 agent 用这个）。 |

## MemoryNone 等

| 名称 | 说明 |
|---|---|
| `MemoryNone` | MemoryNone：没有记忆（worker）。 |
| `MemoryLight` | MemoryLight：轻量记忆（受限只读主库 + 自己的 temp 实例）。 |
| `MemoryFull` | MemoryFull：完整图记忆（主 agent）。 |

## AgentOutcomeDone 等

| 名称 | 说明 |
|---|---|
| `AgentOutcomeDone` | AgentOutcomeDone 本帧正常结束。 |
| `AgentOutcomeContinue` | AgentOutcomeContinue 还要下一帧（还有工具要跑 / 还没说完）。 |
| `AgentOutcomeSuspended` | AgentOutcomeSuspended 本帧被抢占，现场已保存（内核负责栈）。 |
| `AgentOutcomeFailed` | AgentOutcomeFailed 本帧失败（错误信息在 Frame 里）。 |

## AutoStartOnKernel 等

| 名称 | 说明 |
|---|---|
| `AutoStartOnKernel` | AutoStartOnKernel 表示伴随内核启动（缺少该字段时的默认形态）。 |
| `AutoStartOnDemand` | AutoStartOnDemand 表示启用但不自启：待 agent 显式拉起。 |

## OnDemandNeedsSkill

| 名称 | 说明 |
|---|---|
| `OnDemandNeedsSkill` |  |

## EventNameSkillDetected 等

| 名称 | 说明 |
|---|---|
| `EventNameSkillDetected` | EventNameSkillDetected：兼容层把发现的纯 SKILL 条目交给 skillmgr 接管。 |
| `EventNameToolsReady` | EventNameToolsReady：全部插件加载完、工具注册齐（只读订阅）。 |
| `EventNameSecurityReady` | EventNameSecurityReady：安全闸门装配完成（只读订阅）。 |
| `EventNameDeviceReady` | EventNameDeviceReady：工具/设备数据面就绪（只读订阅）。 |
| `EventNameAgentTypeRegister` | ## 只有内置插件能发（不是靠这份名单，而是结构决定的） |
| `EventNameAgentTypeUnregister` | EventNameAgentTypeUnregister：内置插件撤销一个子 agent 类型。 |

## FacilityConfig 等

| 名称 | 说明 |
|---|---|
| `FacilityConfig` | FacilityConfig 是配置快照（cfg）就绪。 |
| `FacilityKernelIO` | FacilityKernelIO 是 IOManager + EventBus 就绪。 |
| `FacilityLua` | FacilityLua 是 Lua 协议适配 VM 就绪。 |
| `FacilitySupervisor` | FacilitySupervisor 是代理生命周期守护就绪。 |
| `FacilityTracker` | FacilityTracker 是变更追踪（overlayfs）就绪。 |
| `FacilityLLM` | FacilityLLM 是多源 Provider 管理就绪。 |
| `FacilityMultimodal` | FacilityMultimodal 是多模态向量空间就绪。 |
| `FacilityONNX` | FacilityONNX 是依存句法分析器就绪。 |
| `FacilityStageHost` | FacilityStageHost 是阶段管道 + 插件注册表就绪。 |
| `FacilityAgent` | FacilityAgent 是主 Agent 就绪（**最晚**的一个，通常在插件加载前）。 |
| `FacilitySecurity` | FacilitySecurity 是安全防火墙就绪。 |
| `FacilityDevice` | FacilityDevice 是设备/工具数据面就绪（工具注册与分发、inputch、outputch）。 |
| `FacilitySkills` | FacilitySkills 是 skill 真实事实与文件操作设施就绪（内核 skill 模块提供）。 |
| `FacilitySudo` | FacilitySudo 是 sudo 授权设施就绪（内核 sudo 模块提供）。 |

## StageOnInput 等

| 名称 | 说明 |
|---|---|
| `StageOnInput` |  |
| `StagePreAction` |  |
| `StagePostAction` |  |
| `StageOnLLMCall` | StageOnToolcall 是**内核执行链**驱动的工具阶段：内核在真正执行每个 |
| `StageOnToolcall` |  |
| `StageBeforeToolcall` |  |
| `StageAfterToolcall` |  |
| `StageBeforeOutput` |  |
| `StageAfterOutput` |  |

## ContextPolicyNone 等

| 名称 | 说明 |
|---|---|
| `ContextPolicyNone` |  |
| `ContextPolicyPrune` |  |

## RecallPolicyNone 等

| 名称 | 说明 |
|---|---|
| `RecallPolicyNone` |  |
| `RecallPolicyAuto` |  |

## ScenePolicyAuto 等

| 名称 | 说明 |
|---|---|
| `ScenePolicyAuto` |  |
| `ScenePolicyNone` |  |

## PriorityL1 等

| 名称 | 说明 |
|---|---|
| `PriorityL1` |  |
| `PriorityL2` |  |
| `PriorityL3` |  |
| `PriorityL4` | PriorityL4 仅内核级（内置）插件可用；外部插件声明会被夹到 L3。 |

## EventRawInput 等

| 名称 | 说明 |
|---|---|
| `EventRawInput` |  |
| `EventAgentOutput` |  |
| `EventAgentLLMChain` |  |
| `EventToolCall` |  |
| `EventReasoning` |  |
| `EventStage` |  |
| `EventSystem` |  |
| `EventReasoningDelta` | 流式增量事件（token 级）：核心 process() 流式化后每收到一个增量块发布。 |
| `EventContentDelta` |  |

## StageScopeGlobal 等

| 名称 | 说明 |
|---|---|
| `StageScopeGlobal` | StageScopeGlobal receives all stage events (default). |
| `StageScopeOwnTools` | StageScopeOwnTools only receives events for this plugin's own tool calls |

## CapText 等

| 名称 | 说明 |
|---|---|
| `CapText` |  |
| `CapFile` |  |
| `CapImage` |  |
| `CapAudio` |  |
| `CapStructured` |  |

## ProxyAuthAgent 等

| 名称 | 说明 |
|---|---|
| `ProxyAuthAgent` | ProxyAuthAgent 表示由内核统一保护：浏览器走门户会话 |
| `ProxyAuthNone` | ProxyAuthNone 表示不经内核鉴权，直接把请求转发给上游。 |
| `ProxyAuthAgentLegacy` | ProxyAuthAgentLegacy 是旧值的字面量，**只用于兼容读取**，不要在新声明里写它。 |

## ProxyAuthHomeAgent

| 名称 | 说明 |
|---|---|
| `ProxyAuthHomeAgent` |  |

## ConfigWarningOK 等

| 名称 | 说明 |
|---|---|
| `ConfigWarningOK` |  |
| `ConfigWarningWarn` |  |
| `ConfigWarningError` |  |

## SkillKindKernel 等

| 名称 | 说明 |
|---|---|
| `SkillKindKernel` | SkillKindKernel 是内核内嵌 skill（系统提示词引用，恒激活）。 |
| `SkillKindPlugin` | SkillKindPlugin 是插件自带 skill（随插件加载/卸载）。 |
| `SkillKindGlobal` | SkillKindGlobal 是用户/全局 skill（<data>/skills/ 下无归属条目）。 |

## SudoRequireMarkerKey 等

| 名称 | 说明 |
|---|---|
| `SudoRequireMarkerKey` | SudoRequireMarkerKey 是工具 handler 返回的 sudo_require 标记键。 |
| `SudoGrantArgKey` | SudoGrantArgKey 是内核在工具参数中注入的已授权旁路键（JSON 字符串）。 |
| `SudoRequestArgKey` | SudoRequestArgKey 是内核在授权请求工具参数中注入的待处理请求旁路键。 |

