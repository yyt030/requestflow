package engine

import (
	"strconv"
	"strings"
	"time"
)

// 身份与联系类 Mock 数据：身份证、银行卡、统一社会信用代码、地址、公司、邮编、车牌。
// 生成结果满足对应格式的公开校验规则（校验码/校验位/Luhn），但不是真实注册信息。

type mockRegion struct {
	code     string // 6 位行政区划代码
	province string
	city     string
	district string
	abbr     string // 车牌省份简称
}

var mockRegions = []mockRegion{
	{"110105", "北京市", "北京市", "朝阳区", "京"},
	{"110101", "北京市", "北京市", "东城区", "京"},
	{"310115", "上海市", "上海市", "浦东新区", "沪"},
	{"310101", "上海市", "上海市", "黄浦区", "沪"},
	{"440305", "广东省", "深圳市", "南山区", "粤"},
	{"440106", "广东省", "广州市", "天河区", "粤"},
	{"440103", "广东省", "广州市", "荔湾区", "粤"},
	{"330106", "浙江省", "杭州市", "西湖区", "浙"},
	{"330108", "浙江省", "杭州市", "滨江区", "浙"},
	{"320106", "江苏省", "南京市", "鼓楼区", "苏"},
	{"320505", "江苏省", "苏州市", "虎丘区", "苏"},
	{"510104", "四川省", "成都市", "锦江区", "川"},
	{"510107", "四川省", "成都市", "武侯区", "川"},
	{"420106", "湖北省", "武汉市", "武昌区", "鄂"},
	{"370102", "山东省", "济南市", "历下区", "鲁"},
	{"410105", "河南省", "郑州市", "金水区", "豫"},
	{"350203", "福建省", "厦门市", "思明区", "闽"},
	{"210102", "辽宁省", "沈阳市", "和平区", "辽"},
	{"610113", "陕西省", "西安市", "雁塔区", "陕"},
	{"500103", "重庆市", "重庆市", "渝中区", "渝"},
}

// mockPickRegion 等概率取一个行政区划。
func mockPickRegion() mockRegion {
	i, ok := mockPickIndex(len(mockRegions))
	if !ok {
		return mockRegion{}
	}
	return mockRegions[i]
}

var mockStreets = []string{
	"科技园路", "中山大道", "人民路", "解放路", "建设路",
	"文化街", "滨江大道", "高新路", "学院路", "环城东路",
}

var mockCompanyWords = []string{
	"星辰", "远航", "智汇", "云启", "恒信", "博远", "嘉禾", "锐思", "宏图", "锦程",
	"天成", "聚力", "启明", "华创", "新锐", "安居", "盛达", "优联", "朗讯", "景行",
}

var mockCompanyIndustries = []string{
	"科技", "信息技术", "贸易", "实业", "网络", "医疗",
	"教育", "文化传媒", "物流", "投资管理", "智能装备", "电子商务",
}

var mockUSCCChars = []rune("0123456789ABCDEFGHJKLMNPQRTUWXY")
var mockUSCCWeights = []int{1, 3, 9, 27, 19, 26, 16, 17, 20, 29, 25, 13, 8, 24, 10, 30, 28}

// jmeterMockIDCard 生成 18 位大陆居民身份证号码，校验码按 GB 11643-1999 计算。
// 出生日期在 1950-01-01 ~ 2005-12-31，顺序码第 3 位奇偶随机。
func jmeterMockIDCard() string {
	r := mockPickRegion()
	days := int64(time.Date(2005, 12, 31, 0, 0, 0, 0, time.UTC).Sub(time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
	day, ok := randomInt64(0, days)
	if !ok {
		return ""
	}
	birth := time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(day))
	seq := mockDigits(3)
	if seq == "" {
		return ""
	}
	body := r.code + birth.Format("20060102") + seq
	weights := []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	sum := 0
	for i := 0; i < len(body); i++ {
		sum += int(body[i]-'0') * weights[i]
	}
	return body + string(idCardCheckChars[sum%11])
}

const idCardCheckChars = "10X98765432"

// jmeterMockBankCard 生成通过 Luhn 校验的银行卡号；默认 16 位，支持 12..19 位。
func jmeterMockBankCard(lenStr string) string {
	n := mockIntArg(lenStr, 16, 12, 19)
	bins := []string{"622202", "622848", "621700", "621483", "625906", "622588"}
	bin := mockPick(bins)
	body := bin + mockDigits(n-1-len(bin))
	if len(body) != n-1 {
		return ""
	}
	sum := 0
	double := true
	for i := len(body) - 1; i >= 0; i-- {
		d := int(body[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return body + strconv.Itoa((10-sum%10)%10)
}

// jmeterMockUSCC 生成 18 位统一社会信用代码，第 18 位按 GB 32100 校验规则计算。
func jmeterMockUSCC() string {
	region := mockPickRegion()
	var b strings.Builder
	b.WriteString("91") // 工商登记管理部门 + 企业
	b.WriteString(region.code)
	// 第 9~17 位：随机主体标识（9 位，取自 31 个合法字符）
	for i := 0; i < 9; i++ {
		idx, ok := randomInt64(0, int64(len(mockUSCCChars)-1))
		if !ok {
			return ""
		}
		b.WriteRune(mockUSCCChars[idx])
	}
	body := b.String()
	sum := 0
	for i, ch := range body {
		idx := usccIndex(ch)
		if idx < 0 {
			return ""
		}
		sum += idx * mockUSCCWeights[i]
	}
	return body + string(mockUSCCChars[(31-sum%31)%31])
}

func usccIndex(ch rune) int {
	for i, c := range mockUSCCChars {
		if c == ch {
			return i
		}
	}
	return -1
}

// jmeterMockAddress 生成「省市区 + 街道 + 门牌号」形式的中文详细地址。
func jmeterMockAddress() string {
	r := mockPickRegion()
	no, ok := randomInt64(1, 999)
	if !ok {
		return ""
	}
	prefix := ""
	if r.province != r.city {
		prefix = r.province
	}
	return prefix + r.city + r.district + mockPick(mockStreets) + strconv.FormatInt(no, 10) + "号"
}

// jmeterMockCity 随机返回一个城市名（直辖市返回城市名本身）。
func jmeterMockCity() string {
	r := mockPickRegion()
	return r.city
}

// jmeterMockCompany 生成「字号 + 行业 + 有限公司」形式的中文企业名称。
func jmeterMockCompany() string {
	return mockPick(mockCompanyWords) + mockPick(mockCompanyIndustries) + "有限公司"
}

// jmeterMockZipCode 生成 6 位邮政编码（前 2 位取自行政区划，后 4 位随机）。
func jmeterMockZipCode() string {
	r := mockPickRegion()
	tail := mockDigits(4)
	if tail == "" {
		return ""
	}
	return r.code[:2] + tail
}

// jmeterMockCarPlate 生成 7 位中国大陆车牌号（省份简称 + 发牌机关字母 + 5 位序号）。
func jmeterMockCarPlate() string {
	r := mockPickRegion()
	letter, ok := randomInt64(0, 25)
	if !ok {
		return ""
	}
	tail := make([]byte, 5)
	for i := range tail {
		v, ok := randomInt64(0, 35)
		if !ok {
			return ""
		}
		if v < 10 {
			tail[i] = byte('0' + v)
		} else {
			tail[i] = byte('A' + v - 10)
		}
	}
	return r.abbr + string(byte('A'+letter)) + string(tail)
}
