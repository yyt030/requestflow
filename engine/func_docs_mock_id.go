package engine

// Mock身份分组：身份证、银行卡、统一社会信用代码、地址、城市、公司、邮编、车牌。
// 结果满足对应格式的公开校验规则，仅用于测试造数，不代表真实注册信息。
var funcDocsMockID = []FuncDoc{
	{
		Name:    "MockIDCard",
		Group:   "Mock身份",
		Syntax:  "${__MockIDCard()}",
		Summary: "生成符合 GB 11643 校验规则的 18 位身份证号",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockIDCard()}", "11010519880615341X", "实名认证、开户等场景"},
		},
		Notes: "6 位行政区划 + 1950~2005 出生日期 + 3 位顺序码 + MOD 11-2 校验码；仅格式合法，非真实身份。",
		Live:  true,
	},
	{
		Name:    "MockBankCard",
		Group:   "Mock身份",
		Syntax:  "${__MockBankCard(len)}",
		Summary: "生成通过 Luhn 校验的银行卡号",
		Args: []FuncArg{
			{"len", "卡号位数，默认 16，支持 12..19"},
		},
		Use: []FuncExample{
			{"${__MockBankCard()}", "6222023841920472", "默认 16 位卡号"},
			{"${__MockBankCard(19)}", "6217004829103847562", "19 位卡号"},
		},
		Inserts: []FuncExample{
			{"${__MockBankCard()}", "6222023841920472", "16 位银行卡号"},
		},
		Notes: "以常见银联 BIN 开头，末位按 Luhn 算法生成；不对应真实银行账户。",
		Live:  true,
	},
	{
		Name:    "MockUSCC",
		Group:   "Mock身份",
		Syntax:  "${__MockUSCC()}",
		Summary: "生成符合 GB 32100 校验规则的统一社会信用代码",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockUSCC()}", "91110105MA01ABCD2X", "企业注册、资质审核场景"},
		},
		Notes: "18 位：91（工商企业）+ 6 位行政区划 + 9 位主体标识 + 1 位校验码（31 字符集）。",
		Live:  true,
	},
	{
		Name:    "MockAddress",
		Group:   "Mock身份",
		Syntax:  "${__MockAddress()}",
		Summary: "生成中文省市区街道门牌详细地址",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockAddress()}", "广东省深圳市南山区科技园路128号", "收货地址、注册地址"},
		},
		Notes: "从真实行政区划与常见街道词组合，门牌号 1~999；非真实可投递地址。",
		Live:  true,
	},
	{
		Name:    "MockCity",
		Group:   "Mock身份",
		Syntax:  "${__MockCity()}",
		Summary: "随机返回一个中国城市名",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockCity()}", "杭州市", "城市筛选、定位入参"},
		},
		Notes: "直辖市返回城市名本身（如「北京市」）。",
		Live:  true,
	},
	{
		Name:    "MockCompany",
		Group:   "Mock身份",
		Syntax:  "${__MockCompany()}",
		Summary: "生成中文企业名称",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockCompany()}", "星辰科技有限公司", "企业开户、商户入驻"},
		},
		Notes: "字号 + 行业 + 「有限公司」组合，每次随机。",
		Live:  true,
	},
	{
		Name:    "MockZipCode",
		Group:   "Mock身份",
		Syntax:  "${__MockZipCode()}",
		Summary: "生成 6 位邮政编码",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockZipCode()}", "518057", "地址表单邮编字段"},
		},
		Notes: "前 2 位取自行政区划，后 4 位随机。",
		Live:  true,
	},
	{
		Name:    "MockCarPlate",
		Group:   "Mock身份",
		Syntax:  "${__MockCarPlate()}",
		Summary: "生成 7 位中国大陆车牌号",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockCarPlate()}", "粤BD4821K", "车辆登记、停车缴费场景"},
		},
		Notes: "省份简称 + 发牌机关字母 + 5 位数字/大写字母，无间隔符，便于直接作为接口字段。",
		Live:  true,
	},
}
