package main

// ProxyConfig 是 plugin.json 里的反代声明项（工具链侧镜像，对应 sdk.ProxyDef）。
type ProxyConfig struct {
	Name      string `json:"name,omitempty"`
	Host      string `json:"host,omitempty"`
	Path      string `json:"path,omitempty"`
	StripPath bool   `json:"strip_path,omitempty"`
	Target    string `json:"target"`
	WebSocket bool   `json:"websocket,omitempty"`
	Auth      string `json:"auth,omitempty"`
}

// proxySchemaKeys 是 Proxies 序列化后允许出现的 JSON 键集合。
// writePluginJSON 用的是 map 重建，这里列清楚是为了让
// 「新增字段忘了同步」这件事在测试里立刻暴露。
var proxySchemaKeys = []string{"name", "host", "path", "strip_path", "target", "websocket", "auth"}
