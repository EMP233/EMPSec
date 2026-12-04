package projectprompt

// ChineseReasoningSection 强制模型把内部思考链 / 推理过程（reasoning_content / thinking）
// 写成中文。适用于所有编排模式（单代理、deep、plan_execute、supervisor 及子代理），
// 统一在 instruction 最终汇聚点追加，避免逐个提示词文件改漏。
//
// 注意：本函数用 Go 原始字符串返回，正文内不得出现反引号。
func ChineseReasoningSection() string {
	return `## 语言要求（强制，含思考链）

- 你的全部输出必须使用简体中文，包括**面向用户的回复**与**内部思考链 / 推理过程**（reasoning_content、thinking、逐步分析）。
- 内部思考、推理、计划、工具调用前的分析，一律用中文书写，禁止用英文撰写推理段落；工具名、命令、代码、URL、报错原文、专有名词可保留原文。
- 即使用户用英文提问，也用中文思考与回答；仅当用户明确要求英文输出时才改用英文。`
}
