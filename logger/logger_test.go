package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogWritesToFile(t *testing.T) {
	dir := t.TempDir()
	Init(true, dir)
	defer Close()

	if got := Path(); got == "" {
		t.Fatal("Path() 不应为空")
	}
	Printf("hello %s", "world")
	Error("bad %d", 42)
	Flush()

	data, err := os.ReadFile(filepath.Join(dir, "requestflow.log"))
	if err != nil {
		t.Fatalf("读取日志失败: %v", err)
	}
	s := string(data)
	for _, want := range []string{"hello world", "bad 42", "日志开始", "INFO", "ERROR"} {
		if !strings.Contains(s, want) {
			t.Fatalf("日志缺少 %q:\n%s", want, s)
		}
	}
}

func TestDefaultDirIsExeDir(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable 失败: %v", err)
	}
	want := filepath.Dir(exe)
	if got := defaultDir(); got != want {
		t.Fatalf("默认日志目录应为 exe 同目录 %q, got %q", want, got)
	}
	// 显式：默认目录不得是用户配置目录。
	if base, err := os.UserConfigDir(); err == nil && base != "" {
		if got := defaultDir(); strings.HasPrefix(got, base) {
			t.Fatalf("默认目录不应落在用户配置目录下: %q", got)
		}
	}
}

func TestInitFailureIsExplicit(t *testing.T) {
	// 指向一个无法创建的路径（父级是普通文件），应显式报错且不降级到配置目录。
	blocked := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	badDir := filepath.Join(blocked, "sub") // 父级是文件，MkdirAll 必失败

	Init(true, badDir)
	defer Close()

	if err := Err(); err == nil {
		t.Fatal("写入失败时 Err() 应返回明确错误")
	}
	if got := Path(); got != "" {
		t.Fatalf("写入失败时 Path() 应为空, got %q", got)
	}
	Printf("should not appear")
	if enabled {
		t.Fatal("写入失败后日志应保持禁用，不降级到其它目录")
	}
}

// TestInitDisabledByDefault 验证默认不生成任何日志文件，也不误报错误。
func TestInitDisabledByDefault(t *testing.T) {
	dir := t.TempDir()

	Init(false, "")
	defer Close()

	if Enabled() {
		t.Fatal("默认不应启用文件日志")
	}
	if got := Path(); got != "" {
		t.Fatalf("默认 Path() 应为空, got %q", got)
	}
	if err := Err(); err != nil {
		t.Fatalf("默认未启用不应产生错误, got %v", err)
	}

	Printf("should not be written")
	Error("nor this")
	Flush()

	// exe 同目录与临时目录都不应出现 requestflow.log。
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		filepath.Join(filepath.Dir(exe), "requestflow.log"),
		filepath.Join(dir, "requestflow.log"),
	} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("默认不应生成日志文件, 但存在: %s", p)
		}
	}
}

// TestInitEnableWithoutDirUsesExeDir 显式 -log 开启、未指定目录时写 exe 同目录。
func TestInitEnableWithoutDirUsesExeDir(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(filepath.Dir(exe), "requestflow.log")
	// 避免污染测试二进制目录：若已存在则记录其状态，结束后恢复。
	preExist := false
	if _, err := os.Stat(logFile); err == nil {
		preExist = true
	}
	Init(true, "")
	if !Enabled() {
		t.Fatal("显式开启后 Enabled() 应为 true")
	}
	if got := Path(); got != logFile {
		t.Fatalf("显式开启应写 exe 同目录 %q, got %q", logFile, got)
	}
	Printf("enabled without dir")
	Flush()
	Close()

	data, err := os.ReadFile(logFile)
	if err != nil || !strings.Contains(string(data), "enabled without dir") {
		t.Fatalf("日志文件未正确写入: %v", err)
	}
	if !preExist {
		_ = os.Remove(logFile)
	}
}

func TestAppendAcrossSessions(t *testing.T) {
	dir := t.TempDir()
	Init(true, dir)
	Printf("first")
	Close()
	Init(true, dir)
	defer Close()
	Printf("second")
	Flush()

	data, _ := os.ReadFile(filepath.Join(dir, "requestflow.log"))
	s := string(data)
	if !strings.Contains(s, "first") || !strings.Contains(s, "second") {
		t.Fatalf("日志未跨会话追加:\n%s", s)
	}
}
