package engine

import (
	"strings"
	"testing"
)

// documentedFuncs 引擎已实现函数的规范名；新增函数后必须在此补齐文档，否则测试失败。
var documentedFuncs = []string{
	"time", "timestamp", "timeadd", "randomdate",
	"randomstring", "randomint", "randomfloat", "randombool", "randomfromlist",
	"uuid", "randomphone", "randomemail", "randomname", "randomip",
	"counter",
	"csvread", "filetostring", "env",
	"md5", "sha1", "sha256", "hmacsha256", "jwt",
	"base64encode", "base64decode", "urlencode", "urldecode", "jsonescape", "upper", "lower",
	"substring", "replace", "padleft", "padright",
	"mockidcard", "mockbankcard", "mockuscc", "mockaddress",
	"mockcity", "mockcompany", "mockzipcode", "mockcarplate",
	"mockusername", "mockpassword", "mockdomain", "mockurl", "mockipv6", "mockmac",
	"mockorderno", "mocksku", "mockamount", "mockcolor", "mockgeo", "mockparagraph", "mockword",
	"mockgender", "mockethnicity", "mockbirthday", "mockeducation", "mockmaritalstatus",
	"mockoccupation", "mockdepartment", "mockzodiac", "mockconstellation", "mockpinyinname",
	"mockphone", "mocklandline", "mockqq", "mockwechat", "mockbankname",
	"mockchineseamount", "mockorderstatus", "mockchinesedate", "mockprovince", "mockdistrict",
}

// 手册文档必须覆盖全部已实现函数，且分组顺序、语法与用例齐全。
func TestFuncDocsCoverAndOrder(t *testing.T) {
	docs := FuncDocs()
	if len(docs) != len(documentedFuncs) {
		t.Errorf("文档数量 = %d, want %d（新增函数需同时补文档）", len(docs), len(documentedFuncs))
	}
	byName := make(map[string]FuncDoc, len(docs))
	for _, d := range docs {
		key := strings.ToLower(d.Name)
		if _, dup := byName[key]; dup {
			t.Errorf("函数 %s 文档重复", d.Name)
		}
		byName[key] = d
	}
	for _, name := range documentedFuncs {
		if _, ok := byName[name]; !ok {
			t.Errorf("函数 %s 缺少手册文档", name)
		}
	}

	groupIdx := make(map[string]int, len(FuncGroups))
	for i, g := range FuncGroups {
		groupIdx[g] = i
	}
	prev := -1
	for _, d := range docs {
		gi, ok := groupIdx[d.Group]
		if !ok {
			t.Errorf("%s 的分组 %q 不在 FuncGroups 中", d.Name, d.Group)
			continue
		}
		if gi < prev {
			t.Errorf("%s 所在分组 %q 顺序错乱", d.Name, d.Group)
		}
		prev = gi
		if d.Summary == "" {
			t.Errorf("%s 缺少说明", d.Name)
		}
		if !strings.Contains(strings.ToLower(d.Syntax), "${__"+strings.ToLower(d.Name)) {
			t.Errorf("%s 的 Syntax 应含 ${__%s: %q", d.Name, d.Name, d.Syntax)
		}
		if len(d.Use) == 0 {
			t.Errorf("%s 缺少用例", d.Name)
			continue
		}
		if len(d.InsertExamples()) == 0 {
			t.Errorf("%s 没有可插入的写法", d.Name)
		}
		for _, ex := range d.InsertExamples() {
			if !strings.HasPrefix(ex.Expr, "${__") {
				t.Errorf("%s 的插入写法不是函数调用: %q", d.Name, ex.Expr)
			}
		}
	}
	if _, ok := FuncDocByName("randomstring"); !ok {
		t.Error("FuncDocByName 应不区分大小写命中 RandomString")
	}
}

// 手册用例必须能真实渲染：非 Live 文档的结果需与文档一致，Live 文档至少要被识别（不被原样保留）。
func TestFuncDocsExamplesRender(t *testing.T) {
	c := NewContext(nil)
	for _, d := range FuncDocs() {
		for _, ex := range d.Use {
			got := c.Render(ex.Expr)
			if strings.HasPrefix(got, "${__") {
				t.Errorf("%s 的用例未被引擎识别: %s", d.Name, ex.Expr)
				continue
			}
			if d.Live {
				continue
			}
			if got != ex.Expect {
				t.Errorf("%s 用例 %s = %q, 文档写的是 %q", d.Name, ex.Expr, got, ex.Expect)
			}
		}
	}
}
