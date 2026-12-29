package engine

// 随机分组：RandomString / RandomInt / RandomFloat / RandomBool / RandomFromList /
// UUID / RandomPhone / RandomEmail / RandomName / RandomIP。
var funcDocsRandom = []FuncDoc{
	{
		Name:    "RandomString",
		Group:   "随机",
		Syntax:  "${__RandomString(n, chars)}",
		Summary: "从字符集中随机取 N 个字符",
		Args: []FuncArg{
			{"n", "字符个数，上限 10000"},
			{"chars", "候选字符集；省略为小写字母+大写字母+数字；支持中文等字符"},
		},
		Use: []FuncExample{
			{"${__RandomString(8)}", "aK7mQ2pX", "随机 8 位字母数字"},
			{"${__RandomString(4,0123456789)}", "4821", "随机 4 位数字（短信码/验证码）"},
			{"${__RandomString(6,abcdef)}", "cafbed", "从自定义字符集取 6 位"},
		},
		Inserts: []FuncExample{
			{"${__RandomString(8)}", "aK7mQ2pX", "随机 8 位字符"},
			{"${__RandomString(4,0123456789)}", "4821", "随机 4 位数字"},
		},
		Notes: "每次调用重新随机，字符均匀取样；n 非法或超过上限时返回空串。",
		Live:  true,
	},
	{
		Name:    "RandomInt",
		Group:   "随机",
		Syntax:  "${__RandomInt(min, max)}",
		Summary: "在整数区间内随机取值（含端点）",
		Args: []FuncArg{
			{"min", "下界；只写一个参数时按 0..该值 处理"},
			{"max", "上界；两个都省略时为 0..9999"},
		},
		Use: []FuncExample{
			{"${__RandomInt(1000,9999)}", "4821", "区间随机整数"},
			{"${__RandomInt(10)}", "7", "0..10 随机整数"},
			{"${__RandomInt(9,2)}", "5", "min>max 自动交换"},
		},
		Notes: "闭区间含端点；每次调用重新随机。",
		Live:  true,
	},
	{
		Name:    "RandomFloat",
		Group:   "随机",
		Syntax:  "${__RandomFloat(min, max, decimals)}",
		Summary: "在区间内随机取一个小数",
		Args: []FuncArg{
			{"min", "下界，默认 0"},
			{"max", "上界，默认 100"},
			{"decimals", "保留小数位数，默认 2（最多 10）"},
		},
		Use: []FuncExample{
			{"${__RandomFloat(0,100,2)}", "42.73", "两位小数"},
			{"${__RandomFloat(9.9,99.9,1)}", "76.2", "价格区间一位小数"},
			{"${__RandomFloat(1,10,0)}", "6", "整数（保留 0 位）"},
		},
		Notes: "区间为 [min,max)；保留位数用定点格式输出。",
		Live:  true,
	},
	{
		Name:    "RandomBool",
		Group:   "随机",
		Syntax:  "${__RandomBool(trueVal, falseVal)}",
		Summary: "等概率返回两种取值之一",
		Args: []FuncArg{
			{"trueVal", "命中时输出，默认 true"},
			{"falseVal", "未命中时输出，默认 false"},
		},
		Use: []FuncExample{
			{"${__RandomBool()}", "true", "默认 true / false"},
			{"${__RandomBool(是,否)}", "是", "中文枚举"},
			{"${__RandomBool(1,0)}", "0", "数字枚举"},
		},
		Notes: "参数可自定义为接口接受的任意枚举值。",
		Live:  true,
	},
	{
		Name:    "RandomFromList",
		Group:   "随机",
		Syntax:  "${__RandomFromList(a|b|c)}",
		Summary: "从候选列表中随机取一项",
		Args: []FuncArg{
			{"list", "候选项用 | 分隔；也可写成多个逗号参数"},
		},
		Use: []FuncExample{
			{"${__RandomFromList(选项A|选项B|选项C)}", "选项B", "竖线分隔（适合含逗号的值）"},
			{"${__RandomFromList(甲,乙,丙)}", "乙", "逗号分隔多项"},
		},
		Notes: "空项会被忽略；没有候选项时返回空串。",
		Live:  true,
	},
	{
		Name:    "UUID",
		Group:   "随机",
		Syntax:  "${__UUID(mode)}",
		Summary: "生成 UUID v4",
		Args: []FuncArg{
			{"mode", "省略为 36 位带连字符；nodash/compact 输出 32 位无连字符"},
		},
		Use: []FuncExample{
			{"${__UUID()}", "3f1c9a2e-7b44-4d0f-9a11-6c2d8e5f0a3b", "标准 UUID v4"},
			{"${__UUID(nodash)}", "3f1c9a2e7b444d0f9a116c2d8e5f0a3b", "32 位紧凑写法"},
		},
		Notes: "每次调用重新生成，适合幂等键、请求 ID。",
		Live:  true,
	},
	{
		Name:    "RandomPhone",
		Group:   "随机",
		Syntax:  "${__RandomPhone()}",
		Summary: "生成随机中国大陆手机号",
		Args:    nil,
		Use: []FuncExample{
			{"${__RandomPhone()}", "13812345678", "11 位手机号"},
		},
		Notes: "1 开头、第二位 3-9、共 11 位；仅格式合法，不保证号段真实占用。",
		Live:  true,
	},
	{
		Name:    "RandomEmail",
		Group:   "随机",
		Syntax:  "${__RandomEmail(domain)}",
		Summary: "生成随机邮箱地址",
		Args: []FuncArg{
			{"domain", "邮箱域名，默认 example.com"},
		},
		Use: []FuncExample{
			{"${__RandomEmail()}", "user_ab12cd34@example.com", "默认域名"},
			{"${__RandomEmail(test.com)}", "user_x9k2m1q7@test.com", "指定域名"},
		},
		Notes: "用户名固定 user_ 前缀 + 8 位小写字母数字，便于识别测试数据。",
		Live:  true,
	},
	{
		Name:    "RandomName",
		Group:   "随机",
		Syntax:  "${__RandomName()}",
		Summary: "生成随机中文姓名",
		Args:    nil,
		Use: []FuncExample{
			{"${__RandomName()}", "张伟", "常见单字名"},
			{"${__RandomName()}", "李雨桐", "常见双字名"},
		},
		Notes: "常见姓氏 + 常见单/双字名组合，用于注册、下单等造数据。",
		Live:  true,
	},
	{
		Name:    "RandomIP",
		Group:   "随机",
		Syntax:  "${__RandomIP()}",
		Summary: "生成随机 IPv4 地址",
		Args:    nil,
		Use: []FuncExample{
			{"${__RandomIP()}", "203.114.36.88", "四段随机 IPv4"},
		},
		Notes: "四段各取 1..254，不生成 0/255 段。",
		Live:  true,
	},
}
