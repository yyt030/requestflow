package engine

import (
	"fmt"
	"strconv"
)

// 中文习惯·业务数据：开户行名称、金额中文大写、订单状态、中文日期。

var mockBankNames = []string{
	"中国工商银行", "中国建设银行", "中国农业银行", "中国银行", "交通银行",
	"招商银行", "中国邮政储蓄银行", "浦发银行", "中信银行", "中国民生银行",
	"兴业银行", "平安银行", "中国光大银行", "广发银行", "华夏银行",
	"中国进出口银行", "国家开发银行", "北京银行",
}

var mockOrderStatuses = []string{
	"待付款", "待发货", "已发货", "已完成", "已取消", "退款中", "已退款", "售后中",
}

func jmeterMockBankName() string { return mockPick(mockBankNames) }

func jmeterMockOrderStatus() string { return mockPick(mockOrderStatuses) }

// jmeterMockChineseAmount 生成金额并转成财务票据中文大写，默认 1..9999.99 元。
func jmeterMockChineseAmount(minStr, maxStr string) string {
	lo := parseAmountArg(minStr, 1)
	hi := parseAmountArg(maxStr, 9999.99)
	v := jmeterRandomFloat(fmt.Sprintf("%.2f", lo), fmt.Sprintf("%.2f", hi), "2")
	if v == "" {
		return ""
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return ""
	}
	return chineseUpperAmount(f)
}

// jmeterMockChineseDate 输出「yyyy年M月d日」格式的中文日期；同一次请求内一致。
func (c *Context) jmeterMockChineseDate() string {
	return c.funcNow().Format("2006年1月2日")
}
