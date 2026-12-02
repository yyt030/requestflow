// Package logger 提供 RequestFlow 的可选文件日志。默认不生成任何日志文件，
// 避免绿色部署时在程序目录留下垃圾文件；仅在显式开启（-log 写 exe 同目录，
// 或 -logdir 写指定目录）时才落盘。运行日志始终实时显示在界面状态栏，
// 文件日志只是可选的持久化副本。写入失败会通过 Err() 与 stderr 明确提示，
// 不静默更换位置。
package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	mu      sync.Mutex
	file    *os.File
	logPath string
	// 默认关闭：即便某条新入口在 Init 之前误调 Printf，也不会落盘。
	// 只有 Init(enable=true) 或指定 dir 才打开日志文件。
	enabled = false
	lastErr error
)

// Init 初始化文件日志。默认（enabled=false 且 dir=""）不生成任何日志文件：
// 不创建目录、不创建文件，状态栏内存日志照常工作，也不产生 Err()。
// 只有显式开启（enabled=true 或指定 dir）才落盘；dir 为空时写 exe 同目录，
// 否则写指定目录。写入失败会记录错误并通过 stderr 明确提示，Err() 可供界面展示。
// 初始化失败不致命，GUI/CLI 仍可运行。
func Init(enable bool, dir string) {
	mu.Lock()
	defer mu.Unlock()

	// 默认关闭：不创建任何目录/文件，不把「未启用」误报为错误。
	if !enable && dir == "" {
		file = nil
		logPath = ""
		lastErr = nil
		enabled = false
		return
	}

	target := dir
	if target == "" {
		target = defaultDir()
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		failLocked(target, err)
		return
	}
	p := filepath.Join(target, "requestflow.log")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		failLocked(target, err)
		return
	}
	file = f
	logPath = p
	lastErr = nil
	enabled = true
	// 记录本次启动，日志跨会话可区分。
	fmt.Fprintf(file, "[%s] ==== 日志开始 (PID %d) 路径 %s ====\n", now(), os.Getpid(), p)
}

// failLocked 记录初始化失败并显式向 stderr 报错（调用方需持有 mu）。
func failLocked(target string, err error) {
	enabled = false
	logPath = ""
	lastErr = fmt.Errorf("无法写入日志目录 %q: %w", target, err)
	fmt.Fprintf(os.Stderr, "[logger] %v\n", lastErr)
}

// defaultDir 返回默认日志目录：可执行文件同目录。
// 这是唯一默认位置，不使用用户配置目录；拿不到 exe 路径时退回当前工作目录。
func defaultDir() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		if d := filepath.Dir(exe); d != "" {
			return d
		}
	}
	return "."
}

// Enabled 返回文件日志是否处于启用状态。默认未启用，界面据此提示用户
// 可通过 -log / -logdir 开启落盘。
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return enabled && file != nil
}

// Err 返回日志初始化/写入的最后一个错误，未出错时为 nil。
// 供界面在「关于」等处显式告知用户日志未生效。
func Err() error {
	mu.Lock()
	defer mu.Unlock()
	return lastErr
}

// Path 返回当前日志文件路径，未启用时返回空串。
func Path() string {
	mu.Lock()
	defer mu.Unlock()
	return logPath
}

// Printf 追加一条 INFO 日志。
func Printf(format string, args ...interface{}) {
	write("INFO", format, args...)
}

// Error 追加一条 ERROR 日志。
func Error(format string, args ...interface{}) {
	write("ERROR", format, args...)
}

func write(level, format string, args ...interface{}) {
	if !enabled {
		return
	}
	line := fmt.Sprintf("[%s] %-5s %s\n", now(), level, fmt.Sprintf(format, args...))
	mu.Lock()
	defer mu.Unlock()
	if file == nil {
		return
	}
	if _, err := io.WriteString(file, line); err != nil {
		lastErr = err
		fmt.Fprintf(os.Stderr, "[logger] 写日志失败: %v\n", err)
	}
}

// Flush 将缓冲落盘（当前为直接写文件，保留接口用于确保持久化）。
func Flush() {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		_ = file.Sync()
	}
}

// Close 关闭日志文件。
func Close() {
	Flush()
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		_ = file.Close()
		file = nil
	}
}

func now() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
