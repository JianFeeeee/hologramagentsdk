# 技能系统（Skills）

> 内核 **1.4.0** 起，skill 的事实持有与文件写入收进内核 `skill` 模块（19 个装配模块之一），
> 插件通过公开 SDK 的 `Skills()` 注册与使用 skill。本页是插件作者视角的完整说明。

## 什么是 skill

skill 是给模型看的**操作说明书**（`SKILL.md`），采用渐进披露：

- 提示词里常驻的只有一份紧凑的**技能索引**（`kernel.skills` 段，Order 100），列出当前实例可见且启用的 skill；
- 模型在调用某插件的工具前（或工具失败后），用 `skill_info("名称")` 读取文档；
- 长文档由 `skill_info` 先返回目录与前 30 行，模型再用 `section` 参数按需读取章节，避免一次吞掉上万 token。

skill 与工具的分工：**工具是能力，skill 是怎么用这些能力**。多步流程、领域知识、权限注意事项都写在 skill 里，不要塞进 tool description。

## 三类来源

内核 `skill` 模块持有唯一一份真实事实表，来源分三类：

| 类别 | `SkillKind` | 来源 | 可见性 |
|---|---|---|---|
| kernel | `SkillKindKernel` | 内核内嵌的 6 条系统 skill（恒激活） | 所有实例恒可见 |
| plugin | `SkillKindPlugin` | 插件随包提供的 `skill/<name>/SKILL.md`（或通过 SDK 注册） | 来源插件在本实例可见且未被 `deny_skills` 命中 |
| global | `SkillKindGlobal` | `<data_dir>/skills/` 下的用户可用池 | 按实例授权三档 `allowed_skills` / `add_skills` / `deny_skills` 选择（未声明 = 不裁剪） |

- **kernel**：`kernel-memory`、`kernel-output`、`kernel-plugins`、`kernel-rtchild`、`kernel-terminal`、`kernel-tool-order`，随内核模块落盘并恒启用。
- **plugin**：`owner` 由内核自动绑定为插件名，插件不能冒名；插件卸载/停用/崩溃时由 plghost 统一 `RemoveOwner`。
- **global**：全局技能池，支持 create / install / export / unload / enable / disable；文件写入全部由内核执行，插件不直接写目录。

## 按实例裁剪与写权限

每个 agent 实例看到的是**按它的 agentID 算定的虚拟 skill 视图**（device 的虚拟面 `SkillViewFor(agentID)`）：

- kernel 恒可见；
- plugin 看来源插件是否在 device 的统一授权表里对本实例可见，并受 `deny_skills` 约束；
- global 由 `allowed_skills` / `add_skills` / `deny_skills` 三档选择；
- **写动作**（reload / unload / setEnabled / create / install / export）仅根/主 agent 可写（`!isChild`），且目标必须在本实例可见范围内。

这层裁剪和门禁都在内核，插件只传**调用方身份**。skill 的事实视图通过 `DeviceFace.SkillView(agentID)` / 基座 `Agent.SkillView()` 暴露；`skillmgr` 的 `skill_*` 工具仍按实例的插件/工具授权裁剪——子实例（worker/resident/rt 以及插件注册的子类型）默认只看到只读的 `skill_list` / `skill_info`，看不到 `skill_load` / `skill_unload` / `skill_create` / `skill_install` / `skill_export` 等写工具。

## Go 插件用法

内置插件与外部 Go 插件共用同一个 `sdk.SkillAPI`：

```go
func (p *Plugin) Start(s *sdk.PluginSDK) error {
    skills := s.Skills()
    if skills == nil {
        log.Printf("[myplugin] skill service unavailable; skip skill registration")
        return nil
    }

    // 注册插件自带 skill（owner 由内核自动绑定为当前插件名）。
    // 也可以在包内放 skill/<name>/SKILL.md，由内核加载插件时自动扫描登记。
    if err := skills.Register("myplugin-usage", `---
name: myplugin-usage
description: How to call myplugin tools safely.
version: 1.0.0
---

# MyPlugin

1. 先调用 myplugin_list 查看可用项。
2. 再调用 myplugin_run。
`); err != nil {
        return err
    }
    return nil
}
```

在**工具回调**里按调用实例读取/管理 skill 时，必须把 `sdk.CallerAgent(args)` 传进去：

```go
func (p *Plugin) handleList(args map[string]interface{}) (interface{}, error) {
    skills := p.sdk.Skills()
    if skills == nil {
        return nil, fmt.Errorf("skill service unavailable")
    }
    caller := sdk.CallerAgent(args)
    return skills.List(caller), nil
}
```

`CallerAgent(args)` 读取内核在工具调用前放入参数的旁路身份键；空串表示不裁剪。内核会校验传入的 `callerAgent` 确实来自当前正在本插件上进行的工具调用，防止子进程伪造 `main` 身份。

### `SkillAPI` 方法一览

| 方法 | 作用 | 需要 callerAgent |
|---|---|---|
| `Register(name, content)` | 注册插件自带 skill（内嵌正文，owner 自动绑定） | 否 |
| `RegisterPath(name, path)` | 注册插件自带 skill（磁盘目录/文件） | 否 |
| `Unregister(name)` | 撤销本插件注册的一条 skill | 否 |
| `List(callerAgent)` | 返回该实例可见的 skill 元信息（含禁用条目） | 是 |
| `Get(callerAgent, name)` | 取该实例可见的 skill 文档 `(SkillDoc, bool)` | 是 |
| `Reload(callerAgent, name)` | 从 skills 目录热加载/登记一条 skill（写） | 是 |
| `Unload(callerAgent, name, deleteFiles)` | 卸载 global skill（写；kernel/plugin 类拒绝） | 是 |
| `SetEnabled(callerAgent, name, enabled)` | 启停一条 skill（写；持久化） | 是 |
| `Create(callerAgent, req)` | 创建 skill 骨架/正文并落盘（写） | 是 |
| `Install(callerAgent, source, overwrite)` | 安装 `.skm` 包或 `local:<dir>`（写） | 是 |
| `Export(callerAgent, name, outPath)` | 导出 `.skm` 分发包（写） | 是 |
| `SkillsDir()` | 返回全局 skills 目录（`<data_dir>/skills`） | 否 |

`Skills()` 可能返回 nil（skill 模块未装配的裁剪版/独立测试）——必须判空并响亮失败或跳过，不要假定可用。

### 外部插件的能力声明

`skill.*` RPC 归入能力组 **`skills`**。如果插件在 `plugin.json` 声明了 `capabilities` 数组，就必须包含 `"skills"` 才能调用 skill 服务；未声明 `capabilities` 的存量插件不受限（向后兼容）。owner 由内核绑定为本插件名，不能通过参数伪造。

## Lua 插件用法

Lua 侧提供与 Go 对齐的 `sdk.skills.*` 与 `sdk.caller_agent(args)`：

```lua
function plugin.start(sdk)
  -- owner 由内核绑定为当前插件名
  sdk.skills.register("myluaplugin-usage", [[---
name: myluaplugin-usage
description: How to call myluaplugin.
version: 1.0.0
---
# MyLuaPlugin
先调用 myluaplugin_hello。
]])
end

-- 工具回调里把发起实例传给按实例裁剪的 API
function my_list(args)
  local caller = sdk.caller_agent(args)
  local list, err = sdk.skills.list(caller)
  if err then return nil, err end
  return { content = "ok" }
end
```

函数命名与 Go 一一对应（snake_case）：`register` / `register_path` / `unregister` / `list` / `get` / `reload` / `unload` / `set_enabled` / `create` / `install` / `export` / `dir`。加载期（`Start` 前）调用 `sdk.skills.register*` 会先暂存，`Start` 拿到真实 SDK 后自动重放。

## 打包：`skill/` 目录

插件可在工程根放 `skill/<name>/SKILL.md`（以及可选的 `skill.json` 元数据），`hmapdev build` 会把它一起打进 `.hmap`。安装后内核在加载插件时直接扫描 `<pluginDir>/skill/*` 登记为该插件所属 skill，插件卸载/停用时自动摘除。

`plg.json` 声明 `auto_start: false` 的**按需插件必须带 `skill/` 目录**，否则打包期直接失败：没有 skill 说明「先 `plugin_enable` 再调用」，模型根本不知道该插件存在。

`SKILL.md` 的最小格式：

```markdown
---
name: myplugin-usage
description: 一句话说明何时该读这份技能。
version: 1.0.0
author: your-name
---

# 标题

## 步骤
1. ...
2. ...
```

frontmatter 的 `name` / `description` / `version` / `author` 与可选 `skill.json` 都会被解析；`## 步骤` 这类二级标题在 `skill_info` 中会作为目录展示。

## 内置管理工具（skillmgr 插件）

`skillmgr` 现在是一个薄壳插件，只注册 9 个 `skill_*` 工具，所有事实与文件操作都调内核 `Skills()`：

| 工具 | 作用 |
|---|---|
| `skill_list` | 列出当前实例可见的原生技能（名称/版本/启停/描述） |
| `skill_info` | 读取技能详情与 `SKILL.md`（长文档先给目录，可用 `section` 按需读章节） |
| `skill_load` | 从 skills 目录热加载指定技能 |
| `skill_unload` | 卸载技能（可带 `delete_files` 删除磁盘文件） |
| `skill_enable` / `skill_disable` | 启用/禁用技能（状态持久化） |
| `skill_create` | 创建技能骨架或直接写入完整内容（两步式/一步式） |
| `skill_export` | 导出 `.skm` 分发包 |
| `skill_install` | 安装 `.skm` 包或本地目录（可覆盖同名技能） |

## 安全与文件写入

- skill 目录（`<data_dir>/skills/`）与状态文件（`skill_state.json`）的写入**全部由内核 skill 模块完成**；插件进程不直接写盘。
- 插件注册的 skill 只能挂在自己名下（owner 绑定插件名）；撤销/卸载只在插件生命周期清理点由内核执行。
- 跨实例读取与写动作受 device 的虚拟 skill 视图约束；非根 agent（子实例）不能执行写动作。
- 私有 skill 的可见性仍由插件可见性授权与 `deny_skills` 控制，不会因为注册就向所有实例暴露。

## 相关文档

- [能力边界](capability-boundary.md) —— 哪些 API 外部插件可用
- [声明式安全](security.md) —— 安全档位、工具黑白名单与敏感词
- [API 参考：技能（Skills）](../api/skills.md) —— 从源码生成的类型与签名
