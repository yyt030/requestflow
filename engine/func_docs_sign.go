package engine

// 签名分组：MD5 / SHA1 / SHA256 / HmacSHA256 / JWT。
var funcDocsSign = []FuncDoc{
	{
		Name:    "MD5",
		Group:   "签名",
		Syntax:  "${__MD5(text)}",
		Summary: "计算 MD5，输出 32 位小写十六进制",
		Args: []FuncArg{
			{"text", "待哈希文本，可嵌套其它函数"},
		},
		Use: []FuncExample{
			{"${__MD5(abc)}", "900150983cd24fb0d6963f7d28e17f72", "标准 MD5"},
		},
		Notes: "接口签名常见写法 ${__MD5(参数串+secret)}，可嵌套时间/随机函数；固定密钥可放在环境变量里用 {{变量}} 引用。",
	},
	{
		Name:    "SHA1",
		Group:   "签名",
		Syntax:  "${__SHA1(text)}",
		Summary: "计算 SHA-1，输出 40 位小写十六进制",
		Args: []FuncArg{
			{"text", "待哈希文本"},
		},
		Use: []FuncExample{
			{"${__SHA1(abc)}", "a9993e364706816aba3e25717850c26c9cd0d89d", "标准 SHA-1"},
		},
		Notes: "部分老支付/微信类接口仍使用 SHA-1 签名；新接口优先用 SHA256 或 HMAC。",
	},
	{
		Name:    "SHA256",
		Group:   "签名",
		Syntax:  "${__SHA256(text)}",
		Summary: "计算 SHA-256，输出 64 位小写十六进制",
		Args: []FuncArg{
			{"text", "待哈希文本"},
		},
		Use: []FuncExample{
			{"${__SHA256(abc)}", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", "标准 SHA-256"},
		},
		Notes: "常用于摘要签名与数据校验。",
	},
	{
		Name:    "HmacSHA256",
		Group:   "签名",
		Syntax:  "${__HmacSHA256(key, text)}",
		Summary: "带密钥的 HMAC-SHA256，输出 64 位小写十六进制",
		Args: []FuncArg{
			{"key", "密钥"},
			{"text", "待签名文本；可引用 {{变量}} 拼参数串"},
		},
		Use: []FuncExample{
			{"${__HmacSHA256(key, The quick brown fox jumps over the lazy dog)}", "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8", "RFC 4231 示例"},
		},
		Notes: "常见签名：${__HmacSHA256({{secret}},timestamp=${__time(yyyyMMddHHmmss)}&nonce=${__RandomString(8)})}。",
	},
	{
		Name:    "JWT",
		Group:   "签名",
		Syntax:  "${__JWT(payload, secret)}",
		Summary: "用 HS256 生成 JWT（header.payload.signature）",
		Args: []FuncArg{
			{"payload", "载荷 JSON，如 {\"sub\":\"1001\"}；可内嵌其它函数"},
			{"secret", "HS256 密钥"},
		},
		Use: []FuncExample{
			{"${__JWT({\"sub\":\"1001\",\"role\":\"tester\"},secret)}", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMDAxIiwicm9sZSI6InRlc3RlciJ9.I-3RbeNLlE37UNsYROb4bK5XhPVg2Y8GQK81zzreQ9Q", "HS256 JWT"},
		},
		Notes: "头部固定 alg=HS256、typ=JWT，base64url 无填充；payload 不是合法 JSON 时返回空串。常放在 Authorization: Bearer ${__JWT(...)}。",
	},
}
