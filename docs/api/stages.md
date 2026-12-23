<!-- 本页由 tools/apidoc/gensite 从源码生成，请勿手改；要改文档就改 sdk/*.go 的注释。 -->

# 阶段钩子（Stages）

在消息处理管道的固定点位插入自己的逻辑。阶段比工具更底层：工具是模型主动调用的，阶段是流程经过时必然触发的。

### `StageContext.IsResponded`

```go
func (c *StageContext) IsResponded() bool
```

<small>`plugin.go:323`</small>

### `StageContext.Lock`

```go
func (c *StageContext) Lock()
```

**示例插件里的真实用法**

| 插件 | 位置 | 代码 |
|---|---|---|
| [`rtvoice`](../examples/index.md#rtvoice) | `example/rtvoice/plugin_test.go:25` | `r.mu.Lock()` |

<small>`plugin.go:321`</small>

### `StageContext.RLock`

```go
func (c *StageContext) RLock()
```

<small>`plugin.go:319`</small>

### `StageContext.RUnlock`

```go
func (c *StageContext) RUnlock()
```

<small>`plugin.go:320`</small>

### `PluginSDK.RegisterStage`

```go
func (s *PluginSDK) RegisterStage(stage Stage, handler StageHandler, scope ...StageScope)
```

RegisterStage registers a handler for a pipeline stage.

	scope: StageScopeGlobal (default) — receives all stage events.
	       StageScopeOwnTools — only before_toolcall/after_toolcall for this plugin's tools.

<small>`plugin.go:851`</small>

### `Stage`

```go
type Stage string
```

Stage represents a point in the message processing pipeline.

<small>`plugin.go:54`</small>

### `StageContext`

```go
type StageContext struct { mu sync.RWMutex // AgentID / AgentType / IsChild 标明**这次阶段属于哪个 agent**。 // ## 为什么必须在 ctx 里，而不是让插件�� …
```

StageContext provides context for stage handlers.

<small>`plugin.go:282`</small>

### `StageHandler`

```go
type StageHandler func(ctx *StageContext) error
```

StageHandler is a function that handles a pipeline stage event.

<small>`plugin.go:51`</small>

### `StageRegistrar`

```go
type StageRegistrar func(stage Stage, handler StageHandler)
```

StageRegistrar registers a stage handler.

<small>`plugin.go:558`</small>

### `StageScope`

```go
type StageScope int
```

StageScope controls which events a stage handler receives.

<small>`plugin.go:544`</small>

### `StageContext.Unlock`

```go
func (c *StageContext) Unlock()
```

**示例插件里的真实用法**

| 插件 | 位置 | 代码 |
|---|---|---|
| [`rtvoice`](../examples/index.md#rtvoice) | `example/rtvoice/plugin_test.go:27` | `r.mu.Unlock()` |

<small>`plugin.go:322`</small>

