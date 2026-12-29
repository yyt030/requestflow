package engine

// 时间分组：time / timestamp / TimeAdd / RandomDate。
var funcDocsTime = []FuncDoc{
	{
		Name:    "time",
		Group:   "时间",
		Syntax:  "${__time(pattern)}",
		Summary: "按指定格式输出当前时间",
		Args: []FuncArg{
			{"pattern", "日期格式：Java 风格（yyyy/MM/dd/HH/mm/ss/SSS）或 Go layout；省略为 yyyyMMddHHmmss"},
		},
		Use: []FuncExample{
			{"${__time(yyyyMMdd)}", "20261229", "当前日期"},
			{"${__time(yyyy-MM-dd HH:mm:ss)}", "2026-12-29 11:14:23", "完整日期时间"},
			{"${__time(HHmmssSSS)}", "111423045", "时分秒毫秒，常作幂等键/流水号后缀"},
			{"${__time()}", "20261229111423", "省略格式"},
		},
		Inserts: []FuncExample{
			{"${__time(yyyyMMdd)}", "20261229", "当前日期"},
			{"${__time(yyyy-MM-dd HH:mm:ss)}", "2026-12-29 11:14:23", "当前时间"},
			{"${__time(HHmmssSSS)}", "111423045", "时分秒毫秒"},
		},
		Notes: "同一次发送内请求头与请求体取同一时刻，跨秒也一致；每次点击发送重新取当前时间。",
		Live:  true,
	},
	{
		Name:    "timestamp",
		Group:   "时间",
		Syntax:  "${__timestamp(unit)}",
		Summary: "当前 Unix 时间戳（秒或毫秒）",
		Args: []FuncArg{
			{"unit", "省略或 s 为秒级 10 位；ms 为毫秒级 13 位"},
		},
		Use: []FuncExample{
			{"${__timestamp()}", "1798514063", "秒级时间戳"},
			{"${__timestamp(ms)}", "1798514063000", "毫秒级时间戳"},
		},
		Notes: "同一次发送内取值一致；需指定绝对时刻时用 __time 配格式。",
		Live:  true,
	},
	{
		Name:    "TimeAdd",
		Group:   "时间",
		Syntax:  "${__TimeAdd(pattern, offset)}",
		Summary: "当前时间加上偏移量后按格式输出",
		Args: []FuncArg{
			{"pattern", "日期格式，同 __time；省略为 yyyyMMddHHmmss"},
			{"offset", "偏移量：-1d、+30m、+1d12h、-1M；单位 s/m/h/d/w/M/y，可多段组合"},
		},
		Use: []FuncExample{
			{"${__TimeAdd(yyyy-MM-dd, -1d)}", "2026-12-28", "昨天"},
			{"${__TimeAdd(yyyy-MM-dd HH:mm:ss, +30m)}", "2026-12-29 11:44:23", "30 分钟后"},
			{"${__TimeAdd(yyyyMMddHHmmss, +1d12h)}", "20261231111423", "一天半后"},
			{"${__TimeAdd(yyyy-MM, -1M)}", "2026-11", "上个月"},
		},
		Inserts: []FuncExample{
			{"${__TimeAdd(yyyy-MM-dd, -1d)}", "2026-12-28", "昨天"},
			{"${__TimeAdd(yyyy-MM-dd, +1d)}", "2026-12-30", "明天"},
			{"${__TimeAdd(yyyy-MM-dd HH:mm:ss, +30m)}", "2026-12-29 11:44:23", "30 分钟后"},
		},
		Notes: "基于当前发送时刻计算，与同一次请求中的 ${__time} 一致；M 为月，m 为分钟；按月/年偏移遇到月末会顺延（1 月 31 日 +1M 为 3 月 3 日）。",
		Live:  true,
	},
	{
		Name:    "RandomDate",
		Group:   "时间",
		Syntax:  "${__RandomDate(pattern, from, to)}",
		Summary: "在日期区间内随机取一个时间",
		Args: []FuncArg{
			{"pattern", "输出格式，同 __time；省略为 yyyy-MM-dd"},
			{"from", "区间下界，如 2020-01-01；省略为 2000-01-01"},
			{"to", "区间上界，如 2024-12-31；省略为当前时间；只写日期时包含当天"},
		},
		Use: []FuncExample{
			{"${__RandomDate(yyyy-MM-dd,2020-01-01,2024-12-31)}", "2023-06-18", "随机日期"},
			{"${__RandomDate(yyyy-MM-dd HH:mm:ss)}", "2026-03-08 21:15:40", "近一年随机时间"},
			{"${__RandomDate(yyyyMMdd,2024-01-01,2024-12-31)}", "20240703", "紧凑日期"},
		},
		Notes: "from/to 支持 yyyy-MM-dd、yyyy-MM-dd HH:mm:ss、yyyyMMdd、yyyyMMddHHmmss；from>to 自动交换。",
		Live:  true,
	},
}
