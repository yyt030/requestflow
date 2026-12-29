package engine

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 中文金额大写转换：覆盖零、整、角分、万/亿分节。
func TestChineseUpperAmount(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{0, "零元整"},
		{1, "壹元整"},
		{10.5, "壹拾元伍角"},
		{20.05, "贰拾元零伍分"},
		{12345.67, "壹万贰仟叁佰肆拾伍元陆角柒分"},
		{100000000, "壹亿元整"},
		{100000001, "壹亿零壹元整"},
		{100000000.03, "壹亿元零叁分"},
	} {
		if got := chineseUpperAmount(tc.v); got != tc.want {
			t.Errorf("chineseUpperAmount(%.2f) = %q, want %q", tc.v, got, tc.want)
		}
	}
}

// 拼音数组须与中文姓名字库一一对应，避免拼接错位。
func TestMockPinyinNameAlign(t *testing.T) {
	if len(mockPinyinSurnames) != len(randomSurnames) {
		t.Fatalf("姓氏拼音 %d != 中文姓氏 %d", len(mockPinyinSurnames), len(randomSurnames))
	}
	if len(mockPinyinGivenNames) != len(randomGivenNames) {
		t.Fatalf("名字拼音 %d != 中文名字 %d", len(mockPinyinGivenNames), len(randomGivenNames))
	}
}

// 逐个校验中文习惯 Mock 函数的格式与取值集合。
func TestMockCNFuncsFormats(t *testing.T) {
	c := NewContext(nil)

	if g := c.Render("${__MockGender()}"); g != "男" && g != "女" {
		t.Errorf("MockGender = %q", g)
	}
	if g := c.Render("${__MockGender(en)}"); g != "M" && g != "F" {
		t.Errorf("MockGender(en) = %q", g)
	}
	if g := c.Render("${__MockGender(num)}"); g != "1" && g != "0" {
		t.Errorf("MockGender(num) = %q", g)
	}
	if e := c.Render("${__MockEthnicity()}"); !containsString(mockEthnicities, e) && e != "汉族" {
		t.Errorf("MockEthnicity = %q", e)
	}
	if b := c.Render("${__MockBirthday()}"); !regexp.MustCompile(`^(19[5-9]\d|200[0-5])-\d{2}-\d{2}$`).MatchString(b) {
		t.Errorf("MockBirthday = %q", b)
	}
	if e := c.Render("${__MockEducation()}"); !containsString(mockEducations, e) {
		t.Errorf("MockEducation = %q", e)
	}
	if m := c.Render("${__MockMaritalStatus()}"); !containsString(mockMaritalStatuses, m) {
		t.Errorf("MockMaritalStatus = %q", m)
	}
	if o := c.Render("${__MockOccupation()}"); !containsString(mockOccupations, o) {
		t.Errorf("MockOccupation = %q", o)
	}
	if d := c.Render("${__MockDepartment()}"); !containsString(mockDepartments, d) {
		t.Errorf("MockDepartment = %q", d)
	}
	zodiacs := []string{"猴", "鸡", "狗", "猪", "鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊"}
	if z := c.Render("${__MockZodiac()}"); !containsString(zodiacs, z) {
		t.Errorf("MockZodiac = %q", z)
	}
	if s := c.Render("${__MockConstellation()}"); !containsString(mockConstellations, s) {
		t.Errorf("MockConstellation = %q", s)
	}
	if p := c.Render("${__MockPinyinName()}"); !regexp.MustCompile(`^[a-z]{5,14}$`).MatchString(p) {
		t.Errorf("MockPinyinName = %q", p)
	}

	// 手机号：默认、指定号段、+86 国际区号
	for expr, re := range map[string]string{
		"${__MockPhone()}":            `^1[3-9]\d{9}$`,
		"${__MockPhone(138)}":         `^138\d{8}$`,
		"${__MockPhone(13)}":          `^13\d{9}$`,
		"${__MockPhone(+86 199)}":     `^\+86199\d{8}$`,
		"${__MockPhone(13800138000)}": `^13800138000$`,
	} {
		if got := c.Render(expr); !regexp.MustCompile(re).MatchString(got) {
			t.Errorf("%s = %q, want %s", expr, got, re)
		}
	}
	if l := c.Render("${__MockLandline()}"); !regexp.MustCompile(`^0\d{2,3}-[2-9]\d{6,7}$`).MatchString(l) {
		t.Errorf("MockLandline = %q", l)
	}
	if q := c.Render("${__MockQQ()}"); !regexp.MustCompile(`^[1-9]\d{4,10}$`).MatchString(q) {
		t.Errorf("MockQQ = %q", q)
	}
	if w := c.Render("${__MockWeChat()}"); !regexp.MustCompile(`^wxid_[a-z0-9]{8}$`).MatchString(w) {
		t.Errorf("MockWeChat = %q", w)
	}
	if b := c.Render("${__MockBankName()}"); !containsString(mockBankNames, b) {
		t.Errorf("MockBankName = %q", b)
	}
	if a := c.Render("${__MockChineseAmount(10,100)}"); !strings.Contains(a, "元") || !strings.ContainsAny(a, "角分整") {
		t.Errorf("MockChineseAmount = %q", a)
	}
	if s := c.Render("${__MockOrderStatus()}"); !containsString(mockOrderStatuses, s) {
		t.Errorf("MockOrderStatus = %q", s)
	}
	if d := c.Render("${__MockChineseDate()}"); !regexp.MustCompile(`^\d{4}年\d{1,2}月\d{1,2}日$`).MatchString(d) {
		t.Errorf("MockChineseDate = %q", d)
	}
	if p := c.Render("${__MockProvince()}"); !containsString(mockUniqueRegions(func(r mockRegion) string { return r.province }), p) {
		t.Errorf("MockProvince = %q", p)
	}
	if d := c.Render("${__MockDistrict()}"); !containsString(mockUniqueRegions(func(r mockRegion) string { return r.district }), d) {
		t.Errorf("MockDistrict = %q", d)
	}
}

// 中文日期同一次请求内保持一致；多次发送随日期格式输出。
func TestMockChineseDateBatch(t *testing.T) {
	c := NewContext(nil)
	c.BeginRenderBatch()
	first := c.Render("${__MockChineseDate()}")
	second := c.Render("${__MockChineseDate()}")
	if first != second {
		t.Errorf("同一次请求内中文日期应一致: %q != %q", first, second)
	}
	if _, err := strconv.Atoi(strings.Split(first, "年")[0]); err != nil {
		t.Errorf("中文日期年份不完整: %q", first)
	}
}
