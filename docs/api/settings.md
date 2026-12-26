<!-- 本页由 tools/apidoc/gensite 从源码生成，请勿手改；要改文档就改 sdk/*.go 的注释。 -->

# 配置（Settings）

声明插件自己的配置项，内核会把它渲染到 WebUI 的设置页，并为每个插件维护独立的配置表。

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

### `ConfigDef`

```go
type ConfigDef struct { Key string `json:"key"` Default interface{} `json:"default,omitempty"` Type string `json:"type"` DisplayName string …
```

ConfigDef describes a configuration field for the WebUI.

<small>`settings.go:69`</small>

### `ConfigWarning`

```go
type ConfigWarning struct { Level ConfigWarningLevel `json:"level"` Message string `json:"message,omitempty"` }
```

ConfigWarning 是配置警告 handler 返回的信息。

<small>`settings.go:105`</small>

### `ConfigWarningHandler`

```go
type ConfigWarningHandler func(ConfigWarningRequest) ConfigWarning
```

ConfigWarningHandler 评估一条配置并返回 OK/WARN/ERROR。

<small>`settings.go:111`</small>

### `ConfigWarningLevel`

```go
type ConfigWarningLevel string
```

ConfigWarningLevel 是配置项警告级别。

<small>`settings.go:85`</small>

### `ConfigWarningRequest`

```go
type ConfigWarningRequest struct { Key string `json:"key"` // 全限定键，如 plugin.qq.base_url / core.llm.sources.mock.context_window Scope strin …
```

ConfigWarningRequest 是内核调用配置警告 handler 时传入的参数。

<small>`settings.go:94`</small>

### `PluginSDK.Settings`

```go
func (s *PluginSDK) Settings() SettingsAPI
```

Settings returns the settings API for reading/writing plugin configuration.
sett 在 New 时一次性写入且无 setter，故不需要加锁。

**示例插件里的真实用法**

| 插件 | 位置 | 代码 |
|---|---|---|
| [`feiyu_voice`](../examples/index.md#feiyu_voice) | `example/feiyu_voice/plugin.go:57` | `s.Settings().RegisterDef(sdk.ConfigDef{Key: "base_url", Default: "http://127.0.0.1:8765", Type: "string",` |
| [`rtvoice`](../examples/index.md#rtvoice) | `example/rtvoice/plugin.go:226` | `s.Settings().RegisterDef(sdk.ConfigDef{` |

<small>`plugin.go:671`</small>

