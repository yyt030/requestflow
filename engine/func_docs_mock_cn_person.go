package engine

// Mock中文身份分组：中国本土人口属性（性别/民族/生日/学历/婚姻/职业/部门/生肖/星座/姓名拼音）。
var funcDocsMockCNPerson = []FuncDoc{
	{
		Name:    "MockGender",
		Group:   "Mock中文身份",
		Syntax:  "${__MockGender(mode)}",
		Summary: "随机中文性别",
		Args: []FuncArg{
			{"mode", "省略为 男/女；en 输出 M/F；num 输出 1/0"},
		},
		Use: []FuncExample{
			{"${__MockGender()}", "女", "中文性别字段"},
			{"${__MockGender(en)}", "M", "英文编码"},
			{"${__MockGender(num)}", "1", "数字编码（1 男 / 0 女）"},
		},
		Inserts: []FuncExample{
			{"${__MockGender()}", "女", "中文性别"},
		},
		Notes: "男/女、M/F、1/0 等概率。",
		Live:  true,
	},
	{
		Name:    "MockEthnicity",
		Group:   "Mock中文身份",
		Syntax:  "${__MockEthnicity()}",
		Summary: "随机中国民族",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockEthnicity()}", "汉族", "实名登记、人口统计字段"},
		},
		Notes: "内置 56 个民族；约 75% 概率为汉族，其余从少数民族中取样，贴近真实分布。",
		Live:  true,
	},
	{
		Name:    "MockBirthday",
		Group:   "Mock中文身份",
		Syntax:  "${__MockBirthday()}",
		Summary: "生成随机出生日期",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockBirthday()}", "1993-07-18", "yyyy-MM-dd 格式生日"},
		},
		Notes: "日期范围 1950-01-01 ~ 2005-12-31；与 MockZodiac / MockConstellation 使用同一日期约定。",
		Live:  true,
	},
	{
		Name:    "MockEducation",
		Group:   "Mock中文身份",
		Syntax:  "${__MockEducation()}",
		Summary: "随机中文学历",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockEducation()}", "本科", "简历、用户画像字段"},
		},
		Notes: "取值：小学 / 初中 / 高中 / 中专 / 大专 / 本科 / 硕士 / 博士。",
		Live:  true,
	},
	{
		Name:    "MockMaritalStatus",
		Group:   "Mock中文身份",
		Syntax:  "${__MockMaritalStatus()}",
		Summary: "随机中文婚姻状况",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockMaritalStatus()}", "未婚", "信贷、问卷类表单"},
		},
		Notes: "取值：未婚 / 已婚 / 离异 / 丧偶。",
		Live:  true,
	},
	{
		Name:    "MockOccupation",
		Group:   "Mock中文身份",
		Syntax:  "${__MockOccupation()}",
		Summary: "随机中文职业名称",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockOccupation()}", "软件工程师", "职业、用户资料字段"},
		},
		Notes: "内置 20 个常见职业，如教师、医生、会计、公务员、产品经理等。",
		Live:  true,
	},
	{
		Name:    "MockDepartment",
		Group:   "Mock中文身份",
		Syntax:  "${__MockDepartment()}",
		Summary: "随机中文部门名称",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockDepartment()}", "技术部", "组织架构、工单部门字段"},
		},
		Notes: "内置 13 个常见企业部门，如研发中心、财务部、人力资源部、客服部等。",
		Live:  true,
	},
	{
		Name:    "MockZodiac",
		Group:   "Mock中文身份",
		Syntax:  "${__MockZodiac()}",
		Summary: "随机中国十二生肖",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockZodiac()}", "龙", "生日属相字段"},
		},
		Notes: "由 1950~2005 内的随机出生年份推算（1950 为虎年，12 年一轮）。",
		Live:  true,
	},
	{
		Name:    "MockConstellation",
		Group:   "Mock中文身份",
		Syntax:  "${__MockConstellation()}",
		Summary: "随机中文星座",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockConstellation()}", "天秤座", "用户画像、社区资料"},
		},
		Notes: "由随机出生月日按十二星座分界推算，返回「某某座」。",
		Live:  true,
	},
	{
		Name:    "MockPinyinName",
		Group:   "Mock中文身份",
		Syntax:  "${__MockPinyinName()}",
		Summary: "生成中文姓名的拼音写法",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockPinyinName()}", "zhangwei", "登录名、拼音检索字段"},
		},
		Notes: "与 RandomName 使用同一姓名字库并按索引一一对应，小写无分隔。",
		Live:  true,
	},
}
