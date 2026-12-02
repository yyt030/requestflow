package engine

import (
	"net"
	"strings"
	"testing"
)

// TestTCPFrameLengthCap 验证恶意/畸形帧头声明的超大长度被安全上限拦截，
// 不会进入 make([]byte, length) 造成大内存申请。用 net.Pipe 模拟连接。
func TestTCPFrameLengthCap(t *testing.T) {
	// ASCII 8 位帧头声明 99999999 字节（约 95MB），超过 64MB 上限。
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	go func() {
		_, _ = server.Write([]byte("99999999"))
	}()
	_, err := readTCP(client, "frame", 0, "", frameSpec{kind: "ascii", digits: 8})
	if err == nil {
		t.Fatal("超大 ASCII 帧长度应被拒绝")
	}
	if !strings.Contains(err.Error(), "安全上限") {
		t.Fatalf("错误应提示安全上限，实际: %v", err)
	}
}

// TestTCPFixedReadCap 验证 fixed 模式读取字节数同样受安全上限保护。
func TestTCPFixedReadCap(t *testing.T) {
	_, err := readTCP(nil, "fixed", maxTCPFramePayload+1, "", frameSpec{})
	if err == nil {
		t.Fatal("超大固定读取长度应被拒绝")
	}
	if !strings.Contains(err.Error(), "安全上限") {
		t.Fatalf("错误应提示安全上限，实际: %v", err)
	}
	// 合法长度不应被拦截（用管道喂足数据）。
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	go func() {
		_, _ = server.Write([]byte("ok"))
	}()
	got, err := readTCP(client, "fixed", 2, "", frameSpec{})
	if err != nil || string(got) != "ok" {
		t.Fatalf("合法 fixed 读取应成功, got=%q err=%v", got, err)
	}
}

// TestEvalDepthGuard 验证超深嵌套表达式被深度保护安全截断，不 panic、不栈溢出。
func TestEvalDepthGuard(t *testing.T) {
	ctx := NewContext(map[string]string{})
	cases := []string{
		strings.Repeat("len(", 5000) + "x" + strings.Repeat(")", 5000),
		strings.Repeat("(", 5000) + "1" + strings.Repeat(")", 5000),
		strings.Repeat("a.", 5000) + "x",
	}
	for i, expr := range cases {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("用例 %d 超深表达式不应 panic: %v", i, r)
				}
			}()
			_ = ctx.Eval(expr)
		}()
	}
	// 浅层嵌套仍应正常求值，未被误伤。
	if got := ctx.Eval(`len("abc")`); got != 3 {
		t.Fatalf("浅层嵌套求值异常: got=%v want=3", got)
	}
	if got := ctx.Eval("1 < 2 && 3 > 2"); got != true {
		t.Fatalf("逻辑组合求值异常: got=%v want=true", got)
	}
}
