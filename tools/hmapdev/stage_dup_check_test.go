package main

// 构建期检查的判据：同 stage 重复注册必须被**构建期**发现。
// ## 这类错误为什么只能静态查
// 插件侧 stageHandlers 是 `map[string]StageHandler`（stage 名为键）⇒同 stage 注册两次，**后者静默覆盖前者**。
// 编译器不报、运行时不报错、内核日志还显示 `2 handlers [qq qq]`（看着正常，实际只派发一次）。

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGo(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateStageRegsDetects(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, dir, "plugin.go", `
package main
func reg(s *sdk.PluginSDK, p *P) {
	s.RegisterStage(sdk.StageBeforeToolcall, p.auth, sdk.StageScopeGlobal)
	s.RegisterStage(sdk.StageBeforeToolcall, p.status, sdk.StageScopeGlobal)
}
`)
	dups, err := duplicateStageRegs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if dups["StageBeforeToolcall"] != 2 {
		t.Fatalf("★ 没检出 StageBeforeToolcall 重复，实际 %v", dups)
	}
}

func TestDuplicateStageRegsNoFalsePositive(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, dir, "plugin.go", `
package main
func reg(s *sdk.PluginSDK, p *P) {
	s.RegisterStage(sdk.StageOnInput, p.auth, sdk.StageScopeGlobal)
	s.RegisterStage(sdk.StageBeforeToolcall, p.before, sdk.StageScopeGlobal)
	s.RegisterStage(sdk.StageAfterOutput, p.after, sdk.StageScopeGlobal)
}
`)
	dups, err := duplicateStageRegs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dups) != 0 {
		t.Fatalf("★ 不同 stage 各一次不该报，实际 %v", dups)
	}
}

// ★★★ 判据：注释里的示例注册**不计入**。
func TestDuplicateStageRegsIgnoresComments(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, dir, "plugin.go", `
package main
func reg(s *sdk.PluginSDK, p *P) {
	//	s.RegisterStage(StageBeforeToolcall, p.beforeToolcall, Global)
	//	s.RegisterStage(StageBeforeToolcall, p.stageStatusWorking, Global)  ← 覆盖了上面
	/*
		s.RegisterStage(StageAfterOutput, p.stageStatusOnline, Global)
	*/
	s.RegisterStage(sdk.StageBeforeToolcall, p.merged, sdk.StageScopeGlobal)
	s.RegisterStage(sdk.StageAfterOutput, p.mergedAfter, sdk.StageScopeGlobal)
}
`)
	dups, err := duplicateStageRegs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dups) != 0 {
		t.Fatalf("★ 注释里的示例注册被当成真注册，实际 %v —— "+
			"这会让\"已修好\"的插件照样告警（实测踩过）", dups)
	}
}

// ★★★ 判据：测试文件与工具链生成文件不计入。
func TestDuplicateStageRegsSkipsTestAndGenerated(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, dir, "plugin.go", `
package main
func reg(s *sdk.PluginSDK, p *P) {
	s.RegisterStage(sdk.StageBeforeToolcall, p.a, sdk.StageScopeGlobal)
}
`)
	writeGo(t, dir, "plugin_test.go", `
package main
func t1(s *sdk.PluginSDK) {
	s.RegisterStage(sdk.StageBeforeToolcall, nil)
	s.RegisterStage(sdk.StageBeforeToolcall, nil)
}
`)
	// 生成文件里的注册是模板展开，不是作者写的
	writeGo(t, dir, "z_proc_gen.go", `
package main
func g(s *sdk.PluginSDK) {
	s.RegisterStage(sdk.StageBeforeToolcall, nil)
	s.RegisterStage(sdk.StageBeforeToolcall, nil)
}
`)
	dups, err := duplicateStageRegs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dups) != 0 {
		t.Fatalf("★ 测试/生成文件被计入，实际 %v", dups)
	}
}
