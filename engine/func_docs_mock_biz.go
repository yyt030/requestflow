package engine

// Mock业务分组：订单号、SKU、金额、颜色、经纬度、中文段落与词。
var funcDocsMockBiz = []FuncDoc{
	{
		Name:    "MockOrderNo",
		Group:   "Mock业务",
		Syntax:  "${__MockOrderNo(prefix)}",
		Summary: "生成带时间戳的订单号",
		Args: []FuncArg{
			{"prefix", "业务前缀，默认 ORD；如 PAY、WX"},
		},
		Use: []FuncExample{
			{"${__MockOrderNo()}", "ORD202612291552371234567", "下单、支付流水号"},
			{"${__MockOrderNo(PAY)}", "PAY202612291552371234567", "指定业务前缀"},
		},
		Inserts: []FuncExample{
			{"${__MockOrderNo()}", "ORD202612291552371234567", "订单号"},
		},
		Notes: "prefix + yyyyMMddHHmmssSSS + 4 位数字；同一次请求内头/体一致，每次发送重新生成。",
		Live:  true,
	},
	{
		Name:    "MockSKU",
		Group:   "Mock业务",
		Syntax:  "${__MockSKU()}",
		Summary: "生成商品 SKU 编码",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockSKU()}", "SKU-ABC482193-7F", "商品、库存、订单明细"},
		},
		Notes: "SKU- + 3 位大写字母 + 6 位数字 + 2 位十六进制校验尾码。",
		Live:  true,
	},
	{
		Name:    "MockAmount",
		Group:   "Mock业务",
		Syntax:  "${__MockAmount(min, max, decimals)}",
		Summary: "生成随机金额（定点小数字符串）",
		Args: []FuncArg{
			{"min", "下界，默认 1"},
			{"max", "上界，默认 9999.99"},
			{"decimals", "小数位，默认 2（最多 10）"},
		},
		Use: []FuncExample{
			{"${__MockAmount()}", "4286.53", "默认 1..9999.99 两位小数"},
			{"${__MockAmount(10,100,0)}", "57", "10..100 整数金额"},
		},
		Inserts: []FuncExample{
			{"${__MockAmount()}", "4286.53", "随机金额"},
		},
		Notes: "输出定点小数字符串，避免浮点精度与 JSON 序列化问题；min>max 自动交换。",
		Live:  true,
	},
	{
		Name:    "MockColor",
		Group:   "Mock业务",
		Syntax:  "${__MockColor()}",
		Summary: "生成随机十六进制颜色值",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockColor()}", "#3AF09C", "主题配置、商品规格"},
		},
		Notes: "输出 #RRGGBB，六位大写十六进制。",
		Live:  true,
	},
	{
		Name:    "MockGeo",
		Group:   "Mock业务",
		Syntax:  "${__MockGeo()}",
		Summary: "生成中国范围内的随机经纬度",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockGeo()}", "30.274150,120.155070", "定位上报、门店坐标"},
		},
		Notes: "输出「纬度,经度」，纬度 18~54、经度 73~136，各保留 6 位小数。",
		Live:  true,
	},
	{
		Name:    "MockParagraph",
		Group:   "Mock业务",
		Syntax:  "${__MockParagraph(sentences)}",
		Summary: "生成随机中文段落文本",
		Args: []FuncArg{
			{"sentences", "短句数量，默认 3，支持 1..10"},
		},
		Use: []FuncExample{
			{"${__MockParagraph()}", "用户提交了新的请求，系统已完成数据同步，订单状态已更新为待支付。", "评论、备注、工单内容"},
			{"${__MockParagraph(5)}", "用户提交了新的请求，系统已完成数据同步，订单状态已更新为待支付，服务返回了校验结果，接口响应耗时在正常范围内。", "长文本字段"},
		},
		Inserts: []FuncExample{
			{"${__MockParagraph()}", "用户提交了新的请求，系统已完成数据同步，订单状态已更新为待支付。", "中文段落"},
		},
		Notes: "短句以逗号连接、句号结尾；适合需要非空且长度可观的中文文本字段。",
		Live:  true,
	},
	{
		Name:    "MockWord",
		Group:   "Mock业务",
		Syntax:  "${__MockWord()}",
		Summary: "随机返回一个业务中文词",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockWord()}", "订单", "关键词搜索、枚举标签"},
		},
		Notes: "词库覆盖订单、支付、库存、风控、结算等常见业务术语。",
		Live:  true,
	},
}
