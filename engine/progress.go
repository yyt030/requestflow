package engine

import "sync"

// CSVProgress 保存跨多次发送共享的进度：CSV 行游标（key 为解析后的文件路径+是否跳表头，
// 值为下一行号）与自增计数器当前值。
//
// 单步调试每次点击发送都会重新生成报文内容，时间与随机函数自然取新值；
// CSV 则需要记住读到第几行，使连续发送依次取下一行、读完自动回到首行。
// 场景运行时每次运行使用新的 Context，天然从首行开始。
type CSVProgress struct {
	mu       sync.Mutex
	next     map[string]int
	counters map[string]int64
}

// NewCSVProgress 创建空的 CSV 读取进度。
func NewCSVProgress() *CSVProgress {
	return &CSVProgress{next: make(map[string]int), counters: make(map[string]int64)}
}

// Reset 清空所有文件的读取进度与计数器，下次发送重新从首行/起始值开始。
func (p *CSVProgress) Reset() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.next = make(map[string]int)
	p.counters = make(map[string]int64)
	p.mu.Unlock()
}

// Used 报告是否已有 CSV 游标或计数器被推进（界面据此决定是否显示重置入口）。
func (p *CSVProgress) Used() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.next) > 0 || len(p.counters) > 0
}

// countersUsed 返回已使用过的计数器个数。
func (p *CSVProgress) Counters() int {
	if p == nil {
		return 0
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.counters)
}

// counterValue 取某计数器当前值；首次出现时记录起始值。
func (p *CSVProgress) counterValue(name string, start int64) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if v, ok := p.counters[name]; ok {
		return v
	}
	if p.counters == nil {
		p.counters = make(map[string]int64)
	}
	p.counters[name] = start
	return start
}

// setCounter 写入某计数器的下一次取值。
func (p *CSVProgress) setCounter(name string, v int64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.counters == nil {
		p.counters = make(map[string]int64)
	}
	p.counters[name] = v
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
