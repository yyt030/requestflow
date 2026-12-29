package engine

import (
	"strconv"
	"strings"
	"time"
)

// 中文习惯·人口属性：性别、民族、生日、学历、婚姻、职业、部门、生肖、星座、姓名拼音。

var mockEthnicities = []string{
	"蒙古族", "回族", "藏族", "维吾尔族", "苗族", "彝族", "壮族", "布依族", "朝鲜族", "满族",
	"侗族", "瑶族", "白族", "土家族", "哈尼族", "哈萨克族", "傣族", "黎族", "傈僳族", "佤族",
	"畲族", "高山族", "拉祜族", "水族", "东乡族", "纳西族", "景颇族", "柯尔克孜族", "土族", "达斡尔族",
	"仫佬族", "羌族", "布朗族", "撒拉族", "毛南族", "仡佬族", "锡伯族", "阿昌族", "普米族", "塔吉克族",
	"怒族", "乌孜别克族", "俄罗斯族", "鄂温克族", "德昂族", "保安族", "裕固族", "京族", "塔塔尔族", "独龙族",
	"鄂伦春族", "赫哲族", "门巴族", "珞巴族", "基诺族",
}

var mockEducations = []string{"小学", "初中", "高中", "中专", "大专", "本科", "硕士", "博士"}
var mockMaritalStatuses = []string{"未婚", "已婚", "离异", "丧偶"}

var mockOccupations = []string{
	"软件工程师", "产品经理", "教师", "医生", "护士", "会计", "律师", "公务员",
	"销售经理", "设计师", "运营专员", "人力资源", "项目经理", "测试工程师", "数据分析师",
	"厨师", "司机", "记者", "建筑师", "财务主管",
}

var mockDepartments = []string{
	"技术部", "研发中心", "产品部", "市场部", "销售部", "财务部", "人力资源部",
	"行政部", "客服部", "运营部", "法务部", "采购部", "质量管理部", "信息安全部",
}

var mockConstellations = []string{
	"摩羯座", "水瓶座", "双鱼座", "白羊座", "金牛座", "双子座",
	"巨蟹座", "狮子座", "处女座", "天秤座", "天蝎座", "射手座",
}

// 与 engine/jmeter_funcs_rand.go 的 randomSurnames / randomGivenNames 一一对应。
var mockPinyinSurnames = []string{
	"wang", "li", "zhang", "liu", "chen", "yang", "huang", "zhao", "wu", "zhou",
	"xu", "sun", "ma", "zhu", "hu", "guo", "he", "gao", "lin", "luo",
	"zheng", "liang", "xie", "song", "tang", "xu", "han", "feng", "deng", "cao",
}

var mockPinyinGivenNames = []string{
	"wei", "fang", "na", "min", "jing", "li", "qiang", "lei", "jun", "yang",
	"yong", "yan", "jie", "juan", "tao", "ming", "chao", "xia", "ping", "gang",
	"zihan", "yutong", "yiming", "siyuan", "jiayi", "zihao", "yuxuan", "xinyi", "wenbo", "kexin",
}

// mockRandomBirthDate 生成 1950-01-01 ~ 2005-12-31 内的随机出生日期。
func mockRandomBirthDate() (time.Time, bool) {
	start := time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC)
	days := int64(time.Date(2005, 12, 31, 0, 0, 0, 0, time.UTC).Sub(start) / (24 * time.Hour))
	offset, ok := randomInt64(0, days)
	if !ok {
		return time.Time{}, false
	}
	return start.AddDate(0, 0, int(offset)), true
}

// jmeterMockGender 返回「男」/「女」；mode 为 en 时 M/F，num 时 1/0。
func jmeterMockGender(mode string) string {
	n, ok := randomInt64(0, 1)
	if !ok {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "en":
		if n == 0 {
			return "M"
		}
		return "F"
	case "num":
		return strconv.FormatInt(n, 10)
	default:
		if n == 0 {
			return "男"
		}
		return "女"
	}
}

// jmeterMockEthnicity 随机民族；约 75% 为汉族，其余从少数民族中取，贴近真实分布。
func jmeterMockEthnicity() string {
	n, ok := randomInt64(0, 3)
	if !ok {
		return ""
	}
	if n != 0 {
		return "汉族"
	}
	return mockPick(mockEthnicities)
}

// jmeterMockBirthday 生成「yyyy-MM-dd」格式的随机出生日期。
func jmeterMockBirthday() string {
	t, ok := mockRandomBirthDate()
	if !ok {
		return ""
	}
	return t.Format("2006-01-02")
}

func jmeterMockEducation() string { return mockPick(mockEducations) }

func jmeterMockMaritalStatus() string { return mockPick(mockMaritalStatuses) }

func jmeterMockOccupation() string { return mockPick(mockOccupations) }

func jmeterMockDepartment() string { return mockPick(mockDepartments) }

// jmeterMockZodiac 按随机出生年份计算生肖（1950 虎年，12 年一轮）。
func jmeterMockZodiac() string {
	t, ok := mockRandomBirthDate()
	if !ok {
		return ""
	}
	zodiacs := []string{"猴", "鸡", "狗", "猪", "鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊"}
	return zodiacs[t.Year()%12]
}

// jmeterMockConstellation 由随机出生月日推算星座（摩羯座 12/22~1/19 起）。
func jmeterMockConstellation() string {
	t, ok := mockRandomBirthDate()
	if !ok {
		return ""
	}
	md := int(t.Month())*100 + t.Day()
	cuts := []int{122, 220, 321, 420, 521, 622, 723, 823, 923, 1024, 1123, 1222}
	for i := len(cuts) - 1; i >= 0; i-- {
		if md >= cuts[i] {
			return mockConstellations[i]
		}
	}
	return mockConstellations[0]
}

// jmeterMockPinyinName 生成与中文姓名对应的拼音（如 zhangwei），用于需要拼音字段的接口。
func jmeterMockPinyinName() string {
	i, ok := mockPickIndex(len(randomSurnames))
	if !ok {
		return ""
	}
	j, ok := mockPickIndex(len(randomGivenNames))
	if !ok {
		return ""
	}
	return mockPinyinSurnames[i] + mockPinyinGivenNames[j]
}
