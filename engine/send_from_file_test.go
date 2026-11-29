package engine

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"requestflow/model"
)

// writeTempFile 在临时目录写入内容并返回路径。
func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestBuildBodyFromFile 验证 HTTP 请求体从文件读取：原始字节、JSON 探测、binary、变量路径、缺文件报错。
func TestBuildBodyFromFile(t *testing.T) {
	// raw + JSON 文件 → 自动 application/json，内容为文件原文（含换行）。
	jsonPath := writeTempFile(t, "body.json", "{\n  \"a\": 1\n}\n")
	r, ct, err := buildBody(&model.Step{BodyFrom: "file", BodyFile: jsonPath, BodyType: "raw", Body: "被忽略的内联"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r)
	if string(b) != "{\n  \"a\": 1\n}\n" || !strings.Contains(ct, "application/json") {
		t.Fatalf("raw file: ct=%q body=%q", ct, string(b))
	}

	// binary 文件 → octet-stream，字节原样（含 0x00 二进制字节）。
	binPath := filepath.Join(t.TempDir(), "body.bin")
	os.WriteFile(binPath, []byte{0x01, 0x00, 0xff, 0x41}, 0o644)
	r, ct, err = buildBody(&model.Step{BodyFrom: "file", BodyFile: binPath, BodyType: "binary"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(r)
	if len(b) != 4 || b[1] != 0x00 || b[2] != 0xff || ct != "application/octet-stream" {
		t.Fatalf("binary file: ct=%q body=%v", ct, b)
	}

	// 纯文本文件 + raw → 无自动 Content-Type。
	txtPath := writeTempFile(t, "body.txt", "hello world")
	r, ct, err = buildBody(&model.Step{BodyFrom: "file", BodyFile: txtPath, BodyType: "raw"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(r)
	if string(b) != "hello world" || ct != "" {
		t.Fatalf("text file: ct=%q body=%q", ct, string(b))
	}

	// 来源为文件但未指定路径 → 明确报错。
	if _, _, err := buildBody(&model.Step{BodyFrom: "file", BodyType: "raw"}); err == nil {
		t.Fatal("空文件路径应报错")
	}
	// 文件不存在 → 明确报错。
	if _, _, err := buildBody(&model.Step{BodyFrom: "file", BodyFile: "/no/such/file", BodyType: "raw"}); err == nil {
		t.Fatal("文件不存在应报错")
	}
	// 默认（内联）行为不变。
	r, _, err = buildBody(&model.Step{Body: `{"x":2}`, BodyType: "raw"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(r)
	if string(b) != `{"x":2}` {
		t.Fatalf("inline body 变化: %q", string(b))
	}
}

// TestBuildBodyFromFilePathRender 验证 BodyFile 路径中的 {{变量}} 会被渲染。
func TestBuildBodyFromFilePathRender(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "payload.json")
	os.WriteFile(p, []byte(`{"ok":true}`), 0o644)

	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := NewHTTPClient(5*time.Second, false)
	ctx := NewContext(map[string]string{"fileDir": dir})
	rendered := ctx.Render(`{{fileDir}}/payload.json`)
	_, err := c.DoRequest(&model.Step{BodyFrom: "file", BodyFile: rendered, BodyType: "raw"}, "POST", srv.URL, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"ok":true}` {
		t.Fatalf("变量路径未正确读取: %q", got)
	}
}

// TestBuildTCPPayloadFromFile 验证 TCP 文件来源在 line/raw/hex/frame 模式下的载荷。
func TestBuildTCPPayloadFromFile(t *testing.T) {
	// raw：文件原始字节原样发送（含换行与二进制字节）。
	rawPath := writeTempFile(t, "raw.bin", "A\nB")
	got, err := buildTCPPayloadFromStep(&model.Step{TCPSendFrom: "file", TCPSendFile: rawPath}, "inline ignored", "raw", frameSpec{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "A\nB" {
		t.Fatalf("raw: %q", string(got))
	}

	// line：追加换行。
	got, err = buildTCPPayloadFromStep(&model.Step{TCPSendFrom: "file", TCPSendFile: rawPath}, "", "line", frameSpec{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "A\nB\n" {
		t.Fatalf("line: %q", string(got))
	}

	// hex：文件为 hex 文本，解码为字节。
	hexPath := writeTempFile(t, "hex.txt", "00FF\n41 42")
	got, err = buildTCPPayloadFromStep(&model.Step{TCPSendFrom: "file", TCPSendFile: hexPath}, "", "hex", frameSpec{})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("00FF4142")
	if string(got) != string(want) {
		t.Fatalf("hex: %x want %x", got, want)
	}

	// frame：ascii 8 位长度头 + 文件字节。
	framePath := writeTempFile(t, "frame.txt", "88888888")
	got, err = buildTCPPayloadFromStep(&model.Step{TCPSendFrom: "file", TCPSendFile: framePath}, "", "frame", frameSpec{kind: "ascii", digits: 8})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "0000000888888888" {
		t.Fatalf("frame: %q", string(got))
	}

	// 内联来源行为不变（转义仍生效）。
	got, err = buildTCPPayloadFromStep(&model.Step{TCPSend: "A\\nB"}, "A\\nB", "raw", frameSpec{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "A\nB" {
		t.Fatalf("inline tcp: %q", string(got))
	}

	// 缺路径 / 文件不存在 → 报错。
	if _, err := buildTCPPayloadFromStep(&model.Step{TCPSendFrom: "file"}, "", "raw", frameSpec{}); err == nil {
		t.Fatal("空文件路径应报错")
	}
	if _, err := buildTCPPayloadFromStep(&model.Step{TCPSendFrom: "file", TCPSendFile: "/no/such/file"}, "", "raw", frameSpec{}); err == nil {
		t.Fatal("文件不存在应报错")
	}
}
