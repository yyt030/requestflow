package engine

import (
	"bytes"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// csvTable 缓存一个 CSV 文件的解析结果与当前读取行号。
type csvTable struct {
	path string
	rows [][]string
	line int  // 下一次读取的数据行号（0 基，不含表头）
	used bool // 当前渲染事务内是否已取过行
	skip int  // 数据起始行：默认 1（跳过表头），无表头时为 0
}

// CSVProgress 保存跨多次发送共享的 CSV 读取进度：key 为「解析后的文件路径（+是否跳表头）」，
// 值为下一次要读取的数据行号（0 基）。
//
// 单步调试每次点击发送都会重新生成报文内容，时间与随机函数自然取新值；
// CSV 则需要记住读到第几行，使连续发送依次取下一行、读完自动回到首行。
// 场景运行时每次运行使用新的 Context，天然从首行开始。
type CSVProgress struct {
	mu   sync.Mutex
	next map[string]int
}

// NewCSVProgress 创建空的 CSV 读取进度。
func NewCSVProgress() *CSVProgress {
	return &CSVProgress{next: make(map[string]int)}
}

// Reset 清空所有文件的读取进度，下次发送重新从首行开始。
func (p *CSVProgress) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.next = make(map[string]int)
	p.mu.Unlock()
}

// Files 返回已推进过游标的 CSV 文件数（界面据此决定是否显示「重置 CSV 游标」）。
func (p *CSVProgress) Files() int {
	if p == nil {
		return 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.next)
}

// line 返回某文件下一次读取的数据行号（0 基）。
func (p *CSVProgress) line(key string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.next[key]
}

// advance 把某文件的游标推进一行，读完 n 行后回到首行。
func (p *CSVProgress) advance(key string, n int) {
	if p == nil || n <= 0 {
		return
	}
	p.mu.Lock()
	p.next[key] = (p.next[key] + 1) % n
	p.mu.Unlock()
}

// SetCSVProgress 设置跨多次发送共享的 CSV 读取进度（单步调试用）。
func (c *Context) SetCSVProgress(p *CSVProgress) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.progress = p
}

// SetBaseDir 设置相对路径的基准目录（通常为场景文件所在目录）。
// 相对 CSV 路径先按当前工作目录查找，找不到再按 baseDir 查找。
func (c *Context) SetBaseDir(dir string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.baseDir = dir
}

// BeginRenderBatch 标记一次请求渲染事务，返回配套的结束函数。
// 事务内同一 CSV 文件的多次读取共享同一行，事务结束时行游标前进一行；
// 时间函数在事务内固定为事务开始时刻，保证请求头/体中的 ${__time(...)} 一致。
// 事务可嵌套（仅最外层结束时推进游标、释放固定时间）。
func (c *Context) BeginRenderBatch() func() {
	c.mu.Lock()
	if c.batch == 0 {
		c.batchAt = time.Now()
	}
	c.batch++
	c.mu.Unlock()
	return c.EndRenderBatch
}

// EndRenderBatch 结束一层渲染事务，最外层结束时推进本批次使用过的 CSV 游标。
func (c *Context) EndRenderBatch() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.batch == 0 {
		return
	}
	c.batch--
	if c.batch != 0 {
		return
	}
	c.batchAt = time.Time{}
	for key, tbl := range c.csv {
		if !tbl.used {
			continue
		}
		tbl.used = false
		n := tbl.dataLen()
		if n <= 0 {
			tbl.line = 0
			continue
		}
		if c.progress != nil {
			c.progress.advance(key, n)
		} else {
			tbl.line = (tbl.line + 1) % n // 读完自动回到首行
		}
	}
}

func (tbl *csvTable) dataLen() int {
	n := len(tbl.rows) - tbl.skip
	if n < 0 {
		return 0
	}
	return n
}

// csvRead 读取 CSV 指定列的下一个值。skipHeader 为 true 时跳过首行表头。
// 设置了 CSVProgress 时按进度取行（跨发送连续）；否则使用 Context 内的临时游标。
// 非事务内每次调用推进行游标。
func (c *Context) csvRead(name string, col int, skipHeader bool) string {
	path := resolveCSVPath(name, c.baseDirSnapshot())
	key := path
	if !skipHeader {
		key = path + "\x00raw"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	tbl, ok := c.csv[key]
	if !ok {
		rows, err := loadCSVRows(path)
		if err != nil || len(rows) == 0 {
			return ""
		}
		tbl = &csvTable{path: path, rows: rows}
		if skipHeader {
			tbl.skip = 1
		}
		if tbl.dataLen() <= 0 {
			return ""
		}
		if c.csv == nil {
			c.csv = make(map[string]*csvTable)
		}
		c.csv[key] = tbl
	}
	n := tbl.dataLen()
	if n <= 0 {
		return ""
	}
	line := tbl.line
	if c.progress != nil {
		line = c.progress.line(key) % n
	}
	row := tbl.rows[tbl.skip+line]
	if c.batch == 0 {
		if c.progress != nil {
			c.progress.advance(key, n)
		} else {
			tbl.line = (line + 1) % n
		}
	} else {
		tbl.used = true
	}
	if col < 0 || col >= len(row) {
		return ""
	}
	return row[col]
}

// baseDirSnapshot 在锁内读取 baseDir，避免与 csvRead 的写锁产生竞态。
func (c *Context) baseDirSnapshot() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.baseDir
}

// resolveCSVPath 解析 CSV 路径：绝对路径直接用；相对路径优先当前工作目录，
// 其次场景所在目录。
func resolveCSVPath(name, baseDir string) string {
	p := strings.TrimSpace(name)
	if p == "" {
		return ""
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	if _, err := os.Stat(p); err == nil {
		return filepath.Clean(p)
	}
	if baseDir != "" {
		candidate := filepath.Join(baseDir, p)
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Clean(candidate)
		}
	}
	return filepath.Clean(p)
}

// loadCSVRows 读取 CSV 全部行，兼容 UTF-8 BOM 与列数不一致。
func loadCSVRows(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var rows [][]string
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// csvColumn 把列号参数解析为 0 基非负整数，非法返回 -1。
func csvColumn(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 || n > 1000 {
		return -1
	}
	return n
}

// csvSkipHeader 解析第三参数：noHeader/false/0/raw 表示不跳过首行。
func csvSkipHeader(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "noheader", "false", "0", "raw":
		return false
	}
	return true
}
