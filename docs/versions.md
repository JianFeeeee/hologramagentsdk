# 版本与兼容

## SDK 版本语义

**SDK 版本跟随内核的中版本，patch 位恒为 `.0`。**

整条内核 `1.1.x` 线（1.1.0、1.1.1、1.1.7…）共用 **SDK 1.1.0**；
只有内核进入 `1.2.0` 这种中版本跃迁时，SDK 才升到 1.2.0。
当前 SDK 与内核的兼容线均为 **1.4.0**；内核声明兼容上限是 **SDK 1.4.0**。

## 版本历史

| SDK | 内核 | 变化 | 需要重编？ |
|---|---|---|---|
| **1.4.0** | 1.4.0+ | **技能服务**（`SkillAPI` / `CallerAgent` / `FacilitySkills`）、**声明式安全**（`SecurityAPI` / `SecurityProfile`）、**配置项警告**（`SettingsAPI.RegisterConfigWarning` / `ConfigWarningHandler`）、`SecretsAPI`、`RawFilesAPI`、运行态插件启停（`PluginMgrAPI` 扩到 6 方法）、子 agent 类型注册面（`AgentTypes`，仅内置）、`RecallPolicy` / `ScenePolicy` / `ChannelDef.Realtime` / `InjectOptions.TurnHint` | 想用新 API 才需要；源码重编需同步 1.4.0 工具链 |
| **1.3.0** | 1.3.0+ | 注入优先级（`InjectOptions.Priority` / `PriorityL1`–`L4`）、动态输出通道（`UnregisterOutputChannel`）、驻留子 agent 相关面 | 想用新 API 才需要 |
| **1.2.0** | 1.2.0+ | `InjectOptions{NoMemory, ContextPolicy}`、六个 `*Opts` 变体、`ChannelDef.ContextPolicy`、统一共享区协议 | **共享区布局变更，需要同批重编** |
| **1.1.0** | 1.1.0+ | 多模态贯通：`Triple.SentenceText`、`Doc.Attachments`、`MediaAttachment`、`InsertWithMedia`、媒体注入方法 | 不需要 |
| **1.0.0** | 1.0.0+ | **运行模型变更**：C ABI 动态库 → 子进程 + 共享内存 | **需要** |

### 1.0.0 是唯一一次破坏性变更

- `.so` / `.dylib` / `.dll` **不再被加载**，遇到旧产物会跳过并报可操作错误（不崩溃）。
- **业务代码不用改一行** —— 公开 SDK 接口零改动，用新版 `hmapdev` 重编即可。
- 产物从 `plugin.so` 变为 `plugin.bin`；不再需要 cgo。

### 1.1.0 / 1.2.0 / 1.3.0 / 1.4.0 是纯追加

都是**新增方法/字段由插件调用、内核实现**，不调就不受影响。
零值 `InjectOptions`、零值 `ChannelDef` 与旧调用完全等价，因此存量 `plugin.bin` **不需要重编**。

**唯一的源码重编注意事项**：`PluginMgrAPI` 在 1.4.0 扩到 6 个方法（新增 `StopPlugin` /
`StartPlugin` / `IsPluginRuntimeStopped`），`hmapdev` 的 `proc_main.go.tmpl` 模板同步实现了
新方法。已编译产物不受影响；但**要重编的插件源码必须用同代 `hmapdev`**，否则模板里的旧
`procPluginMgr` 不满足接口会编译失败。升级顺序：先升级本地 SDK store，再重编 `hmapdev` 二进制。

### 协议兼容性：只认主版本号

**没有独立的协议版本号。** 兼容性由双方版本号的**主版本段**表态：
内核的 `meta.Version` 与插件的 `sdk_version`（插件包里的 `sdk_version` 字段，
即编译时链接的 SDK 版本）。

| 内核 | 插件 SDK | 结果 |
|---|---|---|
| 1.4.0 | 1.0.0 / 1.1.0 / 1.2.0 / 1.3.0 / 1.4.0 | ✅ 建链（同主版本） |
| 1.4.0 | 2.0.0 | ❌ 拒绝（跨主版本） |

跨主版本错配**不会静默失效**——握手时会显式拦下，并提示用配套 `hmapdev` 重编。
此外握手还会比对 `field_count`（StageContext 描述符个数）：它决定标志位基址，
不一致会让插件读到错位字段，因此也在握手上显式拒绝。

## 输出纪律（`hmapdev init` 与示例插件）

子进程插件的 **stdout 是 JSON-RPC 协议通道**，**stderr 才是日志通道**
（SDK 侧 `log.SetOutput(os.Stderr)`）。`hmapdev init` 生成的模板使用 `log.Printf`，
**不得使用 `fmt.Printf` / `fmt.Println` / `os.Stdout`**：裸文本会被内核当作非法 JSON 帧丢弃，
并触发可定位的协议报错。Lua 插件同理（用 `sdk.log`，不要 `print`）。

进程内插件（编译进内核）写内核终端不受此限。

## 升级已装的 SDK store 与 hmapdev 二进制

!!! danger "顺序不能反 —— 否则会装出「二进制新、store 旧」的组合"
    **模板是 `//go:embed` 进 hmapdev 二进制的**，而 **SDK 接口（`sdk/`）来自 store**。二者必须**同代**。

```bash
# 1) 用当前 hmapdev 把本机源码装成 store（或安装对应 release 版本）
hmapdev sdk install --from <SDK 源码目录>

# 2) 重编 hmapdev 二进制（模板会 embed 进去）
cd <SDK 源码>/tools/hmapdev
go build -o /tmp/hmapdev-new .

# 3) 原子替换（先备份）
cp /usr/local/bin/hmapdev /usr/local/bin/hmapdev.bak.$(date +%Y%m%d-%H%M%S)
install -m 0755 /tmp/hmapdev-new /usr/local/bin/hmapdev
```

验证：

```bash
hmapdev --version
cmp <源码>/tools/hmapdev/templates/proc_main.go.tmpl \
    ~/.hologram/hmapdev/sdk/<ver>/tools/hmapdev/templates/proc_main.go.tmpl   # 必须一致
```

★ **`diff` 陷阱**：本机 PATH 上可能有坏掉的 `diff`（HarmonyOS 工具链），对不同的文件也返回
exit 0 且无输出。用 `cmp` 或 `/usr/bin/diff` 验证，不要被假结论骗。

## 怎么确认自己在用什么

```bash
hmapdev sdk current
hmapdev sdk list
```

插件声明的目标版本在 `plg.json` 的 `sdk` 字段。若该版本不在本地存储里，
`hmapdev` 会**明确报错**，不静默降级。

## 文档站对应的版本

本页与 [API 参考](api/index.md) 由 `tools/apidoc` 从源码生成，
内容随源码一起演进。发现文档与代码不一致时，**改的是源码注释或 `tools/apidoc/tiers.json`**，
再重新生成。

## 维护（给 SDK 维护者）

```bash
cd hologramagentsdk
  go run ./tools/apidoc/gensite -api /tmp/api.json -out ./docs -examples ./example
# 或完整构建：
tools/apidoc/build.sh
```

API 面的**能力分层**（哪些 API 仅内置可用）记在 `tools/apidoc/tiers.json`，
每条裁定都附源码依据 —— 改这里而不是改生成物。
