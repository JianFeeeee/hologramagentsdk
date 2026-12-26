package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// capabilities 是内核 proc 能力门禁的声明入口；漏透传会让声明静默丢失。
func TestWritePluginJSONPreservesCapabilities(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)

	plg := &PlgConfig{
		Name:         "democap",
		NameZh:       "示例",
		NameEn:       "DemoCap",
		Version:      "0.1.0",
		Author:       "test",
		Entry:        "plugin.bin",
		Capabilities: []string{"io", "skills"},
	}
	writePluginJSON(plg, nil, "plugin.bin")

	raw, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	caps, ok := got["capabilities"].([]interface{})
	if !ok {
		t.Fatalf("产物 plugin.json 丢了 capabilities 字段，内容：%s", raw)
	}
	if len(caps) != 2 || caps[0] != "io" || caps[1] != "skills" {
		t.Fatalf("capabilities = %v，期望 [io skills]", caps)
	}
}

func TestWritePluginJSONOmitsEmptyCapabilities(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)

	writePluginJSON(&PlgConfig{Name: "nop", Entry: "plugin.bin"}, nil, "plugin.bin")
	raw, _ := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if strings.Contains(string(raw), "capabilities") {
		t.Errorf("未声明 capabilities 却出现在产物里：%s", raw)
	}
}
