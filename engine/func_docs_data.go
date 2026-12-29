package engine

// 唯一与数据分组：Counter / CSVRead / FileToString / Env。
var funcDocsData = []FuncDoc{
	{
		Name:    "Counter",
		Group:   "唯一",
		Syntax:  "${__Counter(name, start, step)}",
		Summary: "自增序号，同一次请求内取同一值",
		Args: []FuncArg{
			{"name", "计数器名，不同名字各自独立；省略为 default"},
			{"start", "起始值，默认 1"},
			{"step", "步长，默认 1"},
		},
		Use: []FuncExample{
			{"${__Counter(id,1,1)}", "1", "从 1 开始逐个递增"},
			{"${__Counter(order,1000,10)}", "1000", "起始 1000、步长 10"},
		},
		Notes: "同一次请求内请求头与请求体取同一个值，请求结束递增；单步调试跨次递增，「重置动态游标」回到起始值；场景运行每次从起始值开始。",
		Live:  true,
	},
	{
		Name:    "CSVRead",
		Group:   "数据",
		Syntax:  "${__CSVRead(file, col, noHeader)}",
		Summary: "逐行读取 CSV 指定列（0 基）",
		Args: []FuncArg{
			{"file", "CSV 路径；相对路径先按当前目录、再按场景文件所在目录查找"},
			{"col", "列号，从 0 开始"},
			{"noHeader", "可选：写 noHeader / false / raw 时不跳过首行表头"},
		},
		Use: []FuncExample{
			{"${__CSVRead(users.csv,0)}", "alice", "第 0 列（首行默认表头）"},
			{"${__CSVRead(users.csv,1)}", "18", "第 1 列"},
			{"${__CSVRead(users.csv,0,noHeader)}", "name", "无表头文件"},
		},
		Notes: "默认跳过首行表头；同一次发送内头/体读同一行，跨发送/步骤依次读下一行，读完回到首行；支持 UTF-8 BOM 与带引号字段；列越界或文件不存在返回空串。",
		Live:  true,
	},
	{
		Name:    "FileToString",
		Group:   "数据",
		Syntax:  "${__FileToString(path)}",
		Summary: "读取文本文件内容作为值",
		Args: []FuncArg{
			{"path", "文本文件路径；相对路径规则同 CSV"},
		},
		Use: []FuncExample{
			{"${__FileToString(body.txt)}", `{"orderId":"1001"}`, "把大段报文放外部文件维护"},
			{"${__FileToString(tokens.txt)}", "eyJhbGciOiJIUzI1NiJ9...", "读取预置 token"},
		},
		Notes: "按原文读取（保留换行），去除 UTF-8 BOM；读取失败返回空串。",
		Live:  true,
	},
	{
		Name:    "Env",
		Group:   "数据",
		Syntax:  "${__Env(name, default)}",
		Summary: "读取操作系统环境变量",
		Args: []FuncArg{
			{"name", "环境变量名"},
			{"default", "未设置时的返回值；省略为空串"},
		},
		Use: []FuncExample{
			{"${__Env(API_HOST)}", "http://localhost:8080", "未设置时为空串"},
			{"${__Env(API_HOST,http://localhost:8080)}", "http://localhost:8080", "带默认值"},
		},
		Notes: "读取启动 RequestFlow 进程时的环境变量，不是场景「环境变量」；场景内变量请用 {{变量名}}。",
		Live:  true,
	},
}
