package engine

// 转换与字符串分组：Base64 / URL / JSONEscape / 大小写 / Substring / Replace / PadLeft / PadRight。
var funcDocsText = []FuncDoc{
	{
		Name:    "Base64Encode",
		Group:   "转换",
		Syntax:  "${__Base64Encode(text)}",
		Summary: "标准 Base64 编码",
		Args: []FuncArg{
			{"text", "待编码文本；中文按 UTF-8 编码"},
		},
		Use: []FuncExample{
			{"${__Base64Encode(hello)}", "aGVsbG8=", "标准 Base64"},
			{"${__Base64Encode('Hello, world!')}", "SGVsbG8sIHdvcmxkIQ==", "含逗号与空格（用引号包住参数）"},
		},
		Notes: "常用于 Basic 认证头：Basic ${__Base64Encode({{user}}:{{pass}})}。",
	},
	{
		Name:    "Base64Decode",
		Group:   "转换",
		Syntax:  "${__Base64Decode(text)}",
		Summary: "Base64 解码",
		Args: []FuncArg{
			{"text", "Base64 文本"},
		},
		Use: []FuncExample{
			{"${__Base64Decode(aGVsbG8=)}", "hello", "标准编码"},
			{"${__Base64Decode(aGVsbG8)}", "hello", "省略补齐 = 也可解码"},
		},
		Notes: "依次尝试标准/URL 安全、带/不带填充四种编码；非法输入返回空串。",
	},
	{
		Name:    "URLEncode",
		Group:   "转换",
		Syntax:  "${__URLEncode(text)}",
		Summary: "URL 查询参数编码（百分号编码）",
		Args: []FuncArg{
			{"text", "待编码文本"},
		},
		Use: []FuncExample{
			{"${__URLEncode(a b&c=d)}", "a+b%26c%3Dd", "空格编码为 +"},
			{"${__URLEncode(中文)}", "%E4%B8%AD%E6%96%87", "中文按 UTF-8 百分号编码"},
		},
		Notes: "按 application/x-www-form-urlencoded 规则：空格为 +，其余特殊字符为 %XX。",
	},
	{
		Name:    "URLDecode",
		Group:   "转换",
		Syntax:  "${__URLDecode(text)}",
		Summary: "还原 URL 编码内容",
		Args: []FuncArg{
			{"text", "已编码文本"},
		},
		Use: []FuncExample{
			{"${__URLDecode(a%20b%26c)}", "a b&c", "百分号编码"},
			{"${__URLDecode(a+b)}", "a b", "+ 还原为空格"},
		},
		Notes: "非法编码返回空串。",
	},
	{
		Name:    "JSONEscape",
		Group:   "转换",
		Syntax:  "${__JSONEscape(text)}",
		Summary: "转义为可嵌入 JSON 字符串的内容",
		Args: []FuncArg{
			{"text", "原始文本"},
		},
		Use: []FuncExample{
			{`${__JSONEscape(he said "hi")}`, `he said \"hi\"`, "转义引号"},
		},
		Notes: "只返回转义后的内部内容（不含两侧引号），可放进 JSON 字符串里；保留 < > & 原样。",
	},
	{
		Name:    "Upper",
		Group:   "转换",
		Syntax:  "${__Upper(text)}",
		Summary: "转为大写",
		Args: []FuncArg{
			{"text", "原始文本"},
		},
		Use: []FuncExample{
			{"${__Upper(abc)}", "ABC", "ASCII/Unicode 大写"},
		},
		Notes: "只影响字母；适合把变量统一成大写枚举值。",
	},
	{
		Name:    "Lower",
		Group:   "转换",
		Syntax:  "${__Lower(text)}",
		Summary: "转为小写",
		Args: []FuncArg{
			{"text", "原始文本"},
		},
		Use: []FuncExample{
			{"${__Lower(ABC)}", "abc", "Unicode 小写"},
		},
		Notes: "只影响字母。",
	},
	{
		Name:    "Substring",
		Group:   "字符串",
		Syntax:  "${__Substring(text, start, length)}",
		Summary: "按字符截取字符串",
		Args: []FuncArg{
			{"text", "原始文本"},
			{"start", "起始位置，0 基；负值从末尾倒数"},
			{"length", "截取长度；省略为到末尾，越界自动裁剪"},
		},
		Use: []FuncExample{
			{"${__Substring(hello,1,3)}", "ell", "从第 1 位取 3 个"},
			{"${__Substring(abcdef,-2,2)}", "ef", "末尾 2 个"},
			{"${__Substring(hello,2)}", "llo", "省略长度到末尾"},
		},
		Notes: "按 Unicode 字符（rune）计数，中文不会被截断；start 越界返回空串。",
	},
	{
		Name:    "Replace",
		Group:   "字符串",
		Syntax:  "${__Replace(text, old, new)}",
		Summary: "把文本中的子串全部替换",
		Args: []FuncArg{
			{"text", "原始文本"},
			{"old", "被替换的子串；为空时原样返回"},
			{"new", "替换为的内容，可为空表示删除"},
		},
		Use: []FuncExample{
			{"${__Replace(a-b-c,-,_)}", "a_b_c", "全部替换"},
			{"${__Replace(aXbXc,X,-)}", "a-b-c", "替换为连字符"},
		},
		Notes: "区分大小写；适合把手机号/卡号中间几位抹掉：${__Replace(13812345678,1234,****)}。",
	},
	{
		Name:    "PadLeft",
		Group:   "字符串",
		Syntax:  "${__PadLeft(text, width, pad)}",
		Summary: "在左侧补齐到指定长度",
		Args: []FuncArg{
			{"text", "原始文本"},
			{"width", "目标字符数；已够长时原样返回"},
			{"pad", "补齐字符，省略为 0"},
		},
		Use: []FuncExample{
			{"${__PadLeft(7,4,0)}", "0007", "流水号左补零"},
			{"${__PadLeft(42,5)}", "00042", "省略补齐字符默认 0"},
		},
		Notes: "按 Unicode 字符计数；不截断超长文本。",
	},
	{
		Name:    "PadRight",
		Group:   "字符串",
		Syntax:  "${__PadRight(text, width, pad)}",
		Summary: "在右侧补齐到指定长度",
		Args: []FuncArg{
			{"text", "原始文本"},
			{"width", "目标字符数；已够长时原样返回"},
			{"pad", "补齐字符，省略为 0"},
		},
		Use: []FuncExample{
			{"${__PadRight(7,3,.)}", "7..", "右补点号"},
			{"${__PadRight(1,4)}", "1000", "省略补齐字符默认 0"},
		},
		Notes: "按 Unicode 字符计数；不截断超长文本。",
	},
}
