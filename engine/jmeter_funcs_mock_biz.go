package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
)

// 业务交易与文本类 Mock 数据：订单号、SKU、金额、颜色、经纬度、中文段落与词。

var mockWords = []string{
	"订单", "支付", "库存", "物流", "用户", "权限", "签名", "凭证", "账单", "接口",
	"网关", "缓存", "异步", "校验", "风控", "售后", "发票", "配送", "结算", "消息",
	"优惠", "退款", "实名", "认证", "设备", "渠道", "门店", "商品", "价格", "报表",
}

var mockParagraphClauses = []string{
	"用户提交了新的请求",
	"系统已完成数据同步",
	"订单状态已更新为待支付",
	"服务返回了校验结果",
	"接口响应耗时在正常范围内",
	"商家确认了配送信息",
	"平台生成了电子凭证",
	"客户查询了历史账单",
	"日志记录了本次调用",
	"消息队列已投递成功",
	"商品库存已按规则扣减",
	"结算单等待财务复核",
}

// jmeterMockOrderNo 生成订单号：prefix + yyyyMMddHHmmssSSS + 4 位数字。
// 同一次请求内头/体取同一值（锁定事务时刻），每次发送重新生成。
func (c *Context) jmeterMockOrderNo(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		prefix = "ORD"
	}
	now := c.funcNow()
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s", now.UnixNano(), prefix)))
	suffix := binary.BigEndian.Uint32(sum[:4]) % 10000
	return fmt.Sprintf("%s%s%03d%04d", prefix, now.Format("20060102150405"), now.Nanosecond()/1e6, suffix)
}

// jmeterMockSKU 生成商品 SKU 编码，如 SKU-ABC482193-7F。
func jmeterMockSKU() string {
	letters := jmeterRandomString("3", mockUpperLetters)
	digits := mockDigits(6)
	tail := mockHex(2)
	if letters == "" || digits == "" || tail == "" {
		return ""
	}
	return "SKU-" + letters + digits + "-" + tail
}

// jmeterMockAmount 生成随机金额字符串（定点小数）；默认 1..9999.99，保留 2 位。
func jmeterMockAmount(minStr, maxStr, decStr string) string {
	if strings.TrimSpace(minStr) == "" {
		minStr = "1"
	}
	if strings.TrimSpace(maxStr) == "" {
		maxStr = "9999.99"
	}
	if strings.TrimSpace(decStr) == "" {
		decStr = "2"
	}
	return jmeterRandomFloat(minStr, maxStr, decStr)
}

// jmeterMockColor 生成随机十六进制颜色，如 #3AF09C。
func jmeterMockColor() string {
	return "#" + mockHex(6)
}

// jmeterMockGeo 生成中国境内的随机经纬度「纬度,经度」，各保留 6 位小数。
func jmeterMockGeo() string {
	lat, ok := randomInt64(18_000000, 53_999999)
	if !ok {
		return ""
	}
	lon, ok := randomInt64(73_000000, 135_999999)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%.6f,%.6f", float64(lat)/1e6, float64(lon)/1e6)
}

// jmeterMockParagraph 生成随机中文段落，默认 3 句，最多 10 句。
func jmeterMockParagraph(countStr string) string {
	n := mockIntArg(countStr, 3, 1, 10)
	parts := make([]string, 0, n)
	for i := 0; i < n; i++ {
		parts = append(parts, mockPick(mockParagraphClauses))
	}
	return strings.Join(parts, "，") + "。"
}

// jmeterMockWord 随机返回一个业务中文词（2~4 字）。
func jmeterMockWord() string {
	return mockPick(mockWords)
}
