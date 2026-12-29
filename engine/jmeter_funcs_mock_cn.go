package engine

import (
	"math"
	"strconv"
	"strings"
)

// 中文习惯 Mock 函数：面向中国本土业务场景（人口属性、联系方式、金融票据、电商状态等）。
// 与所有 ${__函数(参数)} 共用渲染链路，每次发送重新生成：
//
//	中文身份：${__MockGender()} / ${__MockEthnicity()} / ${__MockBirthday()} /
//	          ${__MockEducation()} / ${__MockMaritalStatus()} / ${__MockOccupation()} /
//	          ${__MockDepartment()} / ${__MockZodiac()} / ${__MockConstellation()} / ${__MockPinyinName()}
//	中文业务：${__MockPhone(prefix)} / ${__MockLandline()} / ${__MockQQ()} / ${__MockWeChat()} /
//	          ${__MockBankName()} / ${__MockChineseAmount()} / ${__MockOrderStatus()} /
//	          ${__MockChineseDate()} / ${__MockProvince()} / ${__MockDistrict()}
//
// 实现按类别拆分到 jmeter_funcs_mock_cn_*.go，避免单文件过长。
func (c *Context) evalMockCNFuncs(low string, arg func(int) string) (string, bool) {
	switch low {
	case "mockgender":
		return jmeterMockGender(arg(0)), true
	case "mockethnicity":
		return jmeterMockEthnicity(), true
	case "mockbirthday":
		return jmeterMockBirthday(), true
	case "mockeducation":
		return jmeterMockEducation(), true
	case "mockmaritalstatus":
		return jmeterMockMaritalStatus(), true
	case "mockoccupation":
		return jmeterMockOccupation(), true
	case "mockdepartment":
		return jmeterMockDepartment(), true
	case "mockzodiac":
		return jmeterMockZodiac(), true
	case "mockconstellation":
		return jmeterMockConstellation(), true
	case "mockpinyinname":
		return jmeterMockPinyinName(), true
	case "mockphone":
		return jmeterMockPhone(arg(0)), true
	case "mocklandline":
		return jmeterMockLandline(), true
	case "mockqq":
		return jmeterMockQQ(), true
	case "mockwechat":
		return jmeterMockWeChat(), true
	case "mockbankname":
		return jmeterMockBankName(), true
	case "mockchineseamount":
		return jmeterMockChineseAmount(arg(0), arg(1)), true
	case "mockorderstatus":
		return jmeterMockOrderStatus(), true
	case "mockchinesedate":
		return c.jmeterMockChineseDate(), true
	case "mockprovince":
		return jmeterMockProvince(), true
	case "mockdistrict":
		return jmeterMockDistrict(), true
	}
	return "", false
}

// chineseUpperAmount 将金额转换为财务票据用的中文大写（元/角/分/整）。
func chineseUpperAmount(v float64) string {
	cents := int64(math.Round(v * 100))
	if cents <= 0 {
		return "零元整"
	}
	yuan, jiao, fen := cents/100, (cents/10)%10, cents%10
	out := chineseUpperInt(yuan) + "元"
	if jiao == 0 && fen == 0 {
		return out + "整"
	}
	if jiao > 0 {
		out += chineseUpperDigit(jiao) + "角"
	} else if yuan > 0 {
		out += "零"
	}
	if fen > 0 {
		out += chineseUpperDigit(fen) + "分"
	}
	return out
}

var chineseUpperDigits = []rune("零壹贰叁肆伍陆柒捌玖")
var chineseIntUnits = []string{"", "拾", "佰", "仟"}

func chineseUpperDigit(d int64) string {
	return string(chineseUpperDigits[d])
}

// chineseUpperInt 把 0..9999 亿的整数转成中文大写，处理连续零与万/亿/兆分节。
func chineseUpperInt(n int64) string {
	if n <= 0 {
		return "零"
	}
	var groups []string
	bigUnits := []string{"", "万", "亿", "兆"}
	for i := 0; n > 0; i++ {
		seg := n % 10000
		if seg > 0 {
			groups = append(groups, chineseUpperSeg(seg)+bigUnits[i])
		} else if len(groups) > 0 {
			groups = append(groups, "零")
		}
		n /= 10000
	}
	var b strings.Builder
	for i := len(groups) - 1; i >= 0; i-- {
		b.WriteString(groups[i])
	}
	s := b.String()
	for strings.Contains(s, "零零") {
		s = strings.ReplaceAll(s, "零零", "零")
	}
	return strings.TrimSuffix(s, "零")
}

func chineseUpperSeg(seg int64) string {
	var b strings.Builder
	zero := false
	for i := 3; i >= 0; i-- {
		d := (seg / int64(math.Pow10(i))) % 10
		if d == 0 {
			if b.Len() > 0 {
				zero = true
			}
			continue
		}
		if zero {
			b.WriteRune(chineseUpperDigits[0])
			zero = false
		}
		b.WriteRune(chineseUpperDigits[d])
		b.WriteString(chineseIntUnits[i])
	}
	return b.String()
}

// 从常见号码中解析浮点金额，失败时回退默认值。
func parseAmountArg(s string, def float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 {
		return def
	}
	return v
}
