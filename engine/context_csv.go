package engine

import (
	"bytes"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// csvTable 缓存一个 CSV 文件的解析结果与当前读取行号。
type csvTable struct {
	path string
	rows [][]string
	line int  // 下一次读取的数据行号（0 基，不含表头）
	used bool // 当前渲染事务内是否已取过行
	skip int  // 数据起始行：默认 1（跳过表头），无表头时为 0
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
// 事务可嵌套（仅最外层结束时推进）。
func (c *Context) BeginRenderBatch() func() {
	c.mu.Lock()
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
	for _, tbl := range c.csv {
		if tbl.used {
			if n := tbl.dataLen(); n > 0 {
				tbl.line = (tbl.line + 1) % n // 读完自动回到首行
			} else {
				tbl.line = 0
			}
			tbl.used = false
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
	row := tbl.rows[tbl.skip+tbl.line]
	if c.batch == 0 {
		tbl.line = (tbl.line + 1) % tbl.dataLen()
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
