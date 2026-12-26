# 配置项警告（Config Warnings）

> 内核 1.4.0 起提供**配置项警告接口**：插件通过 SDK 为某个配置项注册警告 handler，
> 内核在读取/保存配置时传入当前值、前值与同作用域配置快照，读取返回的
> `OK` / `WARN` / `ERROR`，并在 WebUI 与 CLI 展示。

## 它解决什么问题

有些配置项「能存进去」但会导致可预期的问题，插件自己最清楚后果，而用户看不到。例如：

- `base_url` 留空 ⇒ 工具全部失败；用明文 `http://` 且带 API Key ⇒ 凭据明文传输；
- 内核 LLM 源的 `context_window` 留空 ⇒ 模型名推断失败时回退 32768，长文档/长工具批处理可能超页终止；
- 某些参数互相制约、改错后需要重启或触发重连。

把这些判断放在插件/内核各自 owner 侧，通过统一接口汇总到设置页与 CLI，避免每个界面各写一套。

## SDK 接口

```go
type ConfigWarningLevel string

const (
    ConfigWarningOK    ConfigWarningLevel = "OK"
    ConfigWarningWarn  ConfigWarningLevel = "WARN"
    ConfigWarningError ConfigWarningLevel = "ERROR"
)

type ConfigWarningRequest struct {
    Key      string            // 全限定键，如 plugin.qq.base_url / core.llm.sources.mock.context_window
    Scope    string            // "core" 或插件名
    LocalKey string            // 插件内局部键；core 时为全键
    Value    string            // 当前值 / 拟保存值
    Previous string            // 修改前值（仅保存触发时非空）
    Changed  bool              // 是否由一次保存操作触发
    Values   map[string]string // 同作用域当前配置快照
}

type ConfigWarning struct {
    Level   ConfigWarningLevel `json:"level"`
    Message string             `json:"message,omitempty"`
}

type ConfigWarningHandler func(ConfigWarningRequest) ConfigWarning
```

注册方法在 `SettingsAPI` 上（键是**本插件局部键**，内核自动加 `plugin.<插件名>.` 前缀；不允许跨插件注册）：

```go
func (s *settingsImpl) RegisterConfigWarning(key string, handler ConfigWarningHandler) error
```

### Go 示例

```go
func (p *Plugin) Start(s *sdk.PluginSDK) error {
    s.Settings().RegisterDef(sdk.ConfigDef{
        Key: "base_url", Type: "string", DisplayName: "服务地址",
    })
    return s.Settings().RegisterConfigWarning("base_url", func(req sdk.ConfigWarningRequest) sdk.ConfigWarning {
        u := strings.TrimSpace(req.Value)
        if u == "" {
            return sdk.ConfigWarning{
                Level:   sdk.ConfigWarningError,
                Message: "base_url 为空时无法连接上游，所有调用都会失败",
            }
        }
        if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
            return sdk.ConfigWarning{
                Level:   sdk.ConfigWarningError,
                Message: "base_url 必须以 http:// 或 https:// 开头",
            }
        }
        if strings.HasPrefix(u, "http://") && strings.TrimSpace(req.Values["api_key"]) != "" {
            return sdk.ConfigWarning{
                Level:   sdk.ConfigWarningWarn,
                Message: "使用明文 HTTP 且配置了 API Key，凭据会在网络中明文传输",
            }
        }
        return sdk.ConfigWarning{Level: sdk.ConfigWarningOK}
    })
}
```

传 `nil` handler 可取消注册。handler 应**快速、只读、不做网络/磁盘阻塞**；同键重复注册会覆盖旧 handler。

### Lua 示例

```lua
function plugin.start(sdk)
  sdk.settings.register_warning("base_url", function(req)
    if req.value == "" then
      return { level = "ERROR", message = "base_url 为空时所有调用都会失败" }
    end
    if string.sub(req.value, 1, 7) == "http://" then
      return { level = "WARN", message = "使用明文 HTTP" }
    end
    return { level = "OK" }
  end)
end
```

Lua handler 返回 table：`{ level = "OK"|"WARN"|"ERROR", message = "..." }`。注册在加载期调用会等待真实 SDK 开始后绑定。

## 内核如何调用与汇总

- 内部插件（同进程）直接执行 Go handler；外部子进程插件通过反向 RPC `settings.warn` 调插件进程内的 handler，带 800ms 超时；
- handler 不可用/超时/panic 时降级为 `WARN`（不会让设置页卡死，也不静默当作 OK）；
- 未知 level 归一化为 `WARN`；`OK` 不显示；
- 内核自身也可以给 core 配置注册警告。1.4.0 首批内置警告：
  - `core.llm.sources.<name>.context_window` 留空 ⇒ `WARN`：可能回退 32768，长上下文任务超页终止；
  - 非正整数 ⇒ `ERROR`；小于 1024 的值 ⇒ `WARN`。
- **作用域隔离**：插件只能注册 `plugin.<自己>.*` 的键；core 键由内核模块注册；
- **密钥**：handler 由 owner 执行，可拿到自己作用域的配置快照；但 `message` 会展示到界面，**禁止把密钥内容写进 message**。

## WebUI 与 CLI 行为

| 交互面 | 行为 |
|---|---|
| WebUI 设置页 | `GET /api/v1/settings` 返回 `warnings` 列表；页面顶部汇总「错误/警告」项，配置卡片内显示对应提示；LLM 源卡片已支持 `context_window` 等字段 |
| WebUI 保存 | 保存前按拟保存值评估：`WARN` 允许保存并 toast/展示后果；`ERROR` 返回 `409 confirm_required`，用户确认后以 `force:true` 重发才保存 |
| WebUI 插件配置弹框 | 同样显示插件配置的警告；保存遵循相同确认流程 |
| CLI `/settings` | 配置列表附带 `[WARN]` / `[ERROR]` 标注与警告汇总（即使键尚未写入也会列出） |
| CLI `/settings set` | 保存前评估：`ERROR` 拒绝并提示追加 `--force` 显式确认；`WARN` 保存后打印提示 |
| cfgmgr 工具 | `config_list_keys` / `config_get` 附带 warning；`config_set` 支持 `force` 参数（`ERROR` 默认拒绝） |

内核自身的 `Set` 不强制拒绝 `ERROR`（避免机械化/插件内写入被阻塞）；**交互面**负责阻止/确认。
