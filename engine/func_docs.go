package engine

// FuncArg 描述一个函数参数。
type FuncArg struct {
	Name string // 参数名
	Desc string // 说明（可含默认值）
}

// FuncExample 是一条可直接复制的完整写法与用例：
// Expr 为写法，Expect 为结果（所在 FuncDoc.Live 为 true 时是示意值），Note 说明用途。
type FuncExample struct {
	Expr   string
	Expect string
	Note   string
}

// FuncDoc 描述一个动态生成函数：语法、参数、用例与行为说明。
// 界面「函数手册」与「函数」插入菜单都读取这份文档；单测会实际渲染非 Live 的用例，
// 保证文档与引擎实现不脱节。
type FuncDoc struct {
	Name    string        // 函数名（按习惯大小写展示，匹配时不区分大小写）
	Group   string        // 分组：时间/随机/唯一/数据/签名/转换/字符串
	Syntax  string        // 完整写法（含 ${__...}）
	Summary string        // 一句话用途
	Args    []FuncArg     // 参数说明，可为空
	Use     []FuncExample // 用例；第一条通常最常用
	Inserts []FuncExample // 「函数」插入菜单中展示的快捷写法；为空时取 Use 第一条
	Notes   string        // 行为说明、边界与注意事项
	Live    bool          // 结果依赖当前时间/随机/外部数据，Use.Expect 仅为示意
}

// FuncGroups 函数分组顺序（手册左侧目录与插入菜单子菜单共用）。
var FuncGroups = []string{
	"时间", "随机", "唯一", "数据", "签名", "转换", "字符串",
	"Mock身份", "Mock网络", "Mock业务", "Mock中文身份", "Mock中文业务",
}

// InsertExamples 返回该函数在插入菜单中列出的写法。
func (d FuncDoc) InsertExamples() []FuncExample {
	if len(d.Inserts) > 0 {
		return d.Inserts
	}
	if len(d.Use) > 0 {
		return d.Use[:1]
	}
	return nil
}

// FuncDocs 返回全部动态函数文档（按 FuncGroups 分组顺序）。
func FuncDocs() []FuncDoc {
	return funcDocs
}

// FuncDocByName 按函数名查找文档（不区分大小写）。
func FuncDocByName(name string) (FuncDoc, bool) {
	for _, d := range funcDocs {
		if equalFoldASCII(d.Name, name) {
			return d, true
		}
	}
	return FuncDoc{}, false
}

// equalFoldASCII 做 ASCII 大小写无关比较（函数名均为 ASCII）。
func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// funcDocs 按分组顺序聚合；分组数据位于 func_docs_*.go，避免单文件过长。
var funcDocs = buildFuncDocs()

func buildFuncDocs() []FuncDoc {
	out := make([]FuncDoc, 0, 40)
	out = append(out, funcDocsTime...)
	out = append(out, funcDocsRandom...)
	out = append(out, funcDocsData...)
	out = append(out, funcDocsSign...)
	out = append(out, funcDocsText...)
	out = append(out, funcDocsMockID...)
	out = append(out, funcDocsMockNet...)
	out = append(out, funcDocsMockBiz...)
	out = append(out, funcDocsMockCNPerson...)
	out = append(out, funcDocsMockCNBiz...)
	return out
}
