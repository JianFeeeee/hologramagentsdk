<!-- 本页由 tools/apidoc/gensite 从源码生成，请勿手改；要改文档就改 sdk/*.go 的注释。 -->

# 技能（Skills）

注册/查询/管理原生 skill。内核 skill 模块持有事实与文件写入；SDK 提供注册面与按调用实例裁剪的读取/管理面。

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

### `CallerAgent`

```go
func CallerAgent(args map[string]interface{}) string
```

CallerAgent 取出本次调用的发起实例 ID（没有 ⇒ 空串）。

<small>`caller.go:15`</small>

### `SkillCreateReq`

```go
type SkillCreateReq struct { Name string Description string Content string Scripts bool }
```

SkillCreateReq 是创建 skill 的请求（文件写入由内核执行）。

<small>`skills.go:64`</small>

### `SkillCreateResult`

```go
type SkillCreateResult struct { Template bool Path string Info SkillInfo }
```

SkillCreateResult 是创建结果。

<small>`skills.go:72`</small>

### `SkillDecl`

```go
type SkillDecl struct { Name string Content string Path string }
```

SkillDecl 是一条 skill 声明（插件注册用）。
Content 与 Path 二选一：内嵌正文给 Content，磁盘目录/文件给 Path。

<small>`skills.go:57`</small>

### `SkillDoc`

```go
type SkillDoc struct { SkillInfo Raw string `json:"raw"` Tools []SkillToolInfo `json:"tools,omitempty"` }
```

SkillDoc 是 skill 的完整文档（元信息 + 正文 + 操作步骤）。

<small>`skills.go:49`</small>

### `SkillExportResult`

```go
type SkillExportResult struct { Files int Path string }
```

SkillExportResult 是导出结果。

<small>`skills.go:86`</small>

### `SkillInfo`

```go
type SkillInfo struct { Name string `json:"name"` Version string `json:"version,omitempty"` Description string `json:"description,omitempty"` Author …
```

SkillInfo 是 skill 的元信息（不含正文）。

<small>`skills.go:37`</small>

### `SkillInstallResult`

```go
type SkillInstallResult struct { Info SkillInfo Files int Overwritten bool }
```

SkillInstallResult 是安装结果。

<small>`skills.go:79`</small>

### `SkillKind`

```go
type SkillKind string
```

SkillKind 是 skill 的来源类别。

<small>`skills.go:19`</small>

### `SkillToolInfo`

```go
type SkillToolInfo struct { Name string `json:"name"` Description string `json:"description,omitempty"` }
```

SkillToolInfo 是 SKILL.md 里声明的操作步骤摘要（渲染给模型看）。

<small>`skills.go:31`</small>

### `PluginSDK.Skills`

```go
func (s *PluginSDK) Skills() SkillAPI
```

Social returns the social graph API (may be nil if not available).
Skills returns the kernel skill service API (may be nil if not available).

<small>`plugin.go:710`</small>

