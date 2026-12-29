package engine

// Mock网络分组：用户名、密码、域名、URL、IPv6、MAC。
var funcDocsMockNet = []FuncDoc{
	{
		Name:    "MockUserName",
		Group:   "Mock网络",
		Syntax:  "${__MockUserName(len)}",
		Summary: "生成随机账号用户名",
		Args: []FuncArg{
			{"len", "总长度，默认 8，支持 4..32"},
		},
		Use: []FuncExample{
			{"${__MockUserName()}", "k7m9ab2c", "注册账号、登录名"},
			{"${__MockUserName(12)}", "q3x8n2plm4ab", "指定长度用户名"},
		},
		Inserts: []FuncExample{
			{"${__MockUserName()}", "k7m9ab2c", "随机用户名"},
		},
		Notes: "小写字母开头，由小写字母、数字、下划线组成。",
		Live:  true,
	},
	{
		Name:    "MockPassword",
		Group:   "Mock网络",
		Syntax:  "${__MockPassword(len)}",
		Summary: "生成满足复杂度要求的密码",
		Args: []FuncArg{
			{"len", "密码长度，默认 12，支持 8..64"},
		},
		Use: []FuncExample{
			{"${__MockPassword()}", "A7k#mP2!xQ9z", "注册/改密场景"},
			{"${__MockPassword(16)}", "tR4@wN8$bL3!eK6q", "16 位强密码"},
		},
		Inserts: []FuncExample{
			{"${__MockPassword()}", "A7k#mP2!xQ9z", "复杂密码"},
		},
		Notes: "必含小写、大写、数字与特殊符号各至少一个，并随机打乱顺序。",
		Live:  true,
	},
	{
		Name:    "MockDomain",
		Group:   "Mock网络",
		Syntax:  "${__MockDomain()}",
		Summary: "生成随机域名",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockDomain()}", "k7m9abc.com", "白名单、回调域名测试"},
		},
		Notes: "7 位小写字母数字标签 + 常见顶级域（com/cn/net/org/io/xyz）。",
		Live:  true,
	},
	{
		Name:    "MockURL",
		Group:   "Mock网络",
		Syntax:  "${__MockURL()}",
		Summary: "生成随机 HTTPS 接口地址",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockURL()}", "https://k7m9abc.com/api/q3x8n2/4821", "回调地址、Webhook 占位"},
		},
		Notes: "由 MockDomain + /api/ + 随机路径与数字组成，不会指向真实业务服务。",
		Live:  true,
	},
	{
		Name:    "MockIPv6",
		Group:   "Mock网络",
		Syntax:  "${__MockIPv6()}",
		Summary: "生成随机 IPv6 地址",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockIPv6()}", "2001:db8:3F2A:91C4:7B08:2E51:A4D9:6C30", "网关、客户端 IP 字段"},
		},
		Notes: "固定 2001:db8::/32 文档保留前缀 + 6 组随机十六进制，避免命中真实公网主机。",
		Live:  true,
	},
	{
		Name:    "MockMAC",
		Group:   "Mock网络",
		Syntax:  "${__MockMAC()}",
		Summary: "生成随机 MAC 地址",
		Args:    nil,
		Use: []FuncExample{
			{"${__MockMAC()}", "02:3F:9A:71:C4:8E", "设备指纹、IoT 上报"},
		},
		Notes: "首字节固定 02（本地管理单播地址），避免与真实网卡冲突。",
		Live:  true,
	},
}
