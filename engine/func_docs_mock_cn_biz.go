package engine

// Mock中文业务分组：中国习惯联系方式、金融票据与电商业务字段。
var funcDocsMockCNBiz = []FuncDoc{
	{
		Name:    "MockPhone",
		Group:   "Mock中文业务",
		Syntax:  "${__MockPhone(prefix)}",
		Summary: "生成中国大陆手机号，支持号段与 +86",
		Args: []FuncArg{
			{"prefix", "号段或前缀，如 138、13、+86 199；省略按常见号段随机"},
		},
		Use: []FuncExample{
			{"${__MockPhone()}", "13848219073", "从常见 3 位号段随机"},
			{"${__MockPhone(138)}", "13819048273", "指定号段"},
			{"${__MockPhone(+86 199)}", "+861994820173", "带国际区号"},
		},
		Inserts: []FuncExample{
			{"${__MockPhone()}", "13848219073", "中国大陆手机号"},
			{"${__MockPhone(+86 199)}", "+861994820173", "带 +86 号段手机号"},
		},
		Notes: "号段取自 130~199 常见分配列表；指定 2 位（如 13）会补第三位；仅格式合法，不保证真实占用。",
		Live:  true,
	},
	{
		Name:    "MockLandline",
		Group:   "Mock中文业务",
		Syntax:  "${__MockLandline()}",
		Summary: "生成中国固定电话（固话，区号-号码）",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockLandline()}", "010-82635190", "客服、企业座机字段"},
		},
		Notes: "内置 010/021/020/0755 等常见区号；3 位区号配 8 位号码，4 位区号配 7 位号码。",
		Live:  true,
	},
	{
		Name:    "MockQQ",
		Group:   "Mock中文业务",
		Syntax:  "${__MockQQ()}",
		Summary: "生成随机 QQ 号",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockQQ()}", "284719053", "5..11 位数字，首位非 0"},
		},
		Notes: "长度 5..11 位，首位 1..9；仅格式合法。",
		Live:  true,
	},
	{
		Name:    "MockWeChat",
		Group:   "Mock中文业务",
		Syntax:  "${__MockWeChat()}",
		Summary: "生成随机微信号",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockWeChat()}", "wxid_a7k9m2q4", "wxid_ 前缀 + 8 位字母数字"},
		},
		Notes: "模拟微信默认 ID 风格，便于账号绑定类接口造数。",
		Live:  true,
	},
	{
		Name:    "MockBankName",
		Group:   "Mock中文业务",
		Syntax:  "${__MockBankName()}",
		Summary: "随机中文银行名称",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockBankName()}", "招商银行", "绑卡、开户行字段"},
		},
		Notes: "内置 18 家常见银行，可与 MockBankCard 搭配使用。",
		Live:  true,
	},
	{
		Name:    "MockChineseAmount",
		Group:   "Mock中文业务",
		Syntax:  "${__MockChineseAmount(min, max)}",
		Summary: "生成金额并转为财务中文大写",
		Args: []FuncArg{
			{"min", "下界，默认 1"},
			{"max", "上界，默认 9999.99"},
		},
		Use: []FuncExample{
			{"${__MockChineseAmount(10,100)}", "壹拾贰元叁角伍分", "发票、合同金额大写"},
			{"${__MockChineseAmount()}", "肆仟贰佰捌拾陆元伍角叁分", "默认区间金额大写"},
		},
		Inserts: []FuncExample{
			{"${__MockChineseAmount()}", "肆仟贰佰捌拾陆元伍角叁分", "金额中文大写"},
		},
		Notes: "按元/角/分输出「零壹贰叁肆伍陆柒捌玖」大写，无角分以「整」结尾；区间保留两位小数。",
		Live:  true,
	},
	{
		Name:    "MockOrderStatus",
		Group:   "Mock中文业务",
		Syntax:  "${__MockOrderStatus()}",
		Summary: "随机中文订单状态",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockOrderStatus()}", "已发货", "订单查询、状态流转入参"},
		},
		Notes: "取值：待付款/待发货/已发货/已完成/已取消/退款中/已退款/售后中。",
		Live:  true,
	},
	{
		Name:    "MockChineseDate",
		Group:   "Mock中文业务",
		Syntax:  "${__MockChineseDate()}",
		Summary: "输出「yyyy年M月d日」中文日期",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockChineseDate()}", "2026年12月29日", "中文合同、公告日期"},
		},
		Notes: "取当前发送时刻，同一次请求内头/体一致，每次发送重新取时。",
		Live:  true,
	},
	{
		Name:    "MockProvince",
		Group:   "Mock中文业务",
		Syntax:  "${__MockProvince()}",
		Summary: "随机返回省级行政区名称",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockProvince()}", "广东省", "省市区联动入参"},
		},
		Notes: "与 MockCity / MockDistrict / MockAddress 共用内置行政区划样例集。",
		Live:  true,
	},
	{
		Name:    "MockDistrict",
		Group:   "Mock中文业务",
		Syntax:  "${__MockDistrict()}",
		Summary: "随机返回区县名称",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockDistrict()}", "南山区", "地址四级字段"},
		},
		Notes: "取自内置行政区划样例集，与 MockProvince / MockCity 同源。",
		Live:  true,
	},
}
