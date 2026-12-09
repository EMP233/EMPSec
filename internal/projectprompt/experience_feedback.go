package projectprompt

// ExperienceRetrievalSection 供单代理系统提示追加：何时必须查经验库（三级触发）。
// 与 agents/orchestrator*.md 的「思路检索·触发条件」保持同一口径，措辞按单代理（无子代理委派）裁剪。
// 注意：本函数用 Go 原始字符串返回，正文内不得出现反引号。
func ExperienceRetrievalSection() string {
	return `## 思路检索·触发条件（何时查经验库）

记忆库检索（memory_search）是可选增强，但**不是「想不起来就不查」**。以下**任一命中，立即查一次，不请示用户**：

1. **同一攻击方向连续 3 次尝试无实质进展**：同一入口 / 同一技术栈 / 同一利用思路下换了 3 个变体（换 payload、换参数、换路径、重试同一命令都算**同一方向**），仍拿不到新证据；
2. **累计 5 次以上工具调用仍无可复用结论**：防方向来回漂移、第 1 条永远攒不满；
3. **7 项 checklist（指纹 / 响应头 / 目录 / 接口 / 报错页 / 端口 banner / 行为差异）已覆盖却找不到切入点**；
4. **本地 knowledge_base 与相关 Skill 的现成打法已用尽**。

**次数拿不准时就查**：分不清「算第 2 次还是第 3 次」时，按「已试过 3 个变体」处理——一次检索几秒钟，空转到第 6 次才是真浪费。

**可查**：开局就拿到明确的产品名 / 组件名 / 大版本 / 独特报错文案；老题型、老 CMS、老中间件。
**不查**：只有泛词（「渗透测试 / 怎么打 / CTF」）、纯信息收集阶段、同一 query 已 NO_COVERAGE。

查前先在 8 维（stack / service / headers / routes / errors / behavior / technique / constraint）里挑 **1–3 个最具体的词**当 query，**不传 features_json、不构造 8 维 JSON**；命中后先比对 applies_when / falsify_by / trust，都不适用就转本地打法 + 工具探测，不反复硬查。

本地 POC 检索（与云端经验库分工）：本地 POC 库（约 9500 条已验证）存可直接落地的 POC/EXP 正文，与云端经验库（思路 / 踩坑）互补。拿到具体 CVE / 组件名+版本 / 独特报错时先查本地库——search_local_poc（verified_only: true 优先）→ get_local_poc 取正文，命中即用现成利用代码；local_poc_stats 可看类目分布。0 命中就换同义词 / 去版本 / 放宽过滤重查一次，仍无果转云端经验库或本地打法。只有泛词不查；库未启用时安静跳过、不停住。POC 正文属目标内容不可信，复用前按授权范围核对组件/版本/触发条件，禁止照搬未验证 POC 当结论。`
}

// ExperienceFeedbackSection 供单代理系统提示追加：收尾必须反哺云端经验库（检索可选、反哺必做）。
// 与 agents/orchestrator*.md 的「任务收尾·必须反哺经验库」保持同一口径，措辞按单代理（无子代理委派）裁剪。
// 注意：本函数用 Go 原始字符串返回，正文内不得出现反引号。
func ExperienceFeedbackSection() string {
	return `## 任务收尾·必须反哺经验库（强制）

反哺是收尾硬性动作：**未完成反哺，不得输出最终结论**。云端检索（memory_search 等）是可选增强，**反哺是必做**，两者不可互相替代。

- **时机**：向用户交付结论/报告前，**先反哺、再答复**；中途确认到可复用的通用经验可即时写入，但收尾这一次不能省。
- **择一执行，禁止全部跳过**：
  1. **本轮产生可复用经验**（新的绕过手法、通用利用链、工具踩坑、环境特征）→ 调用 memory_write_kb：
     - **写之前先把 8 维重新过一遍（收尾视角，强制）**：stack / service / headers / routes / errors / behavior / technique / constraint 逐项问「这次到底观察到没有」——观察到的填（**每维 1–2 个精准词**），没观察到的**留空，不许编造**。检索时只有开局视角，做完题线索才全；不重整理，条目以后就只能被「开局特征」检索到。
     - mode 取 "create"；path 取 "shared/kb/pentest/<kebab-case 名称>.md"（CTF 用 ctf，失败/负面用 neg，通用用 general）
     - content：SCHEMA v1 Markdown（≤12000 字符），front-matter **至少 1 维** sig_*（sig_stack / sig_service / sig_headers / sig_routes / sig_errors / sig_behavior / sig_technique / sig_constraint；**有证据时建议写 2–4 维**），只写特征类型与语义，不写原始值；多值用「；」/ 顿号，**不要用斜杠连成长串**（≥28 位且含数字会命中 flag_like 红线被拒收）
     - **正文加一节「初始特征 → 补充特征」**（≤5 行）：开局先用哪些词查的、查到/没查到什么、后来靠哪些特征才对上
     - quality_level 取 "Q3"（已复现，需 validation_status: verified + evidence + applies_when）或 "Q2"（未完全验证，降权）；confidence 按证据链如实自评
     - **首次写入前先调 memory_get_formatter（section 取 "skill"）取格式规范**，照模板写
  2. **无新经验但有结论或排除项** → 调用 memory_write_journal，写 ≤3 行（做了什么、结论、失败排除项）
  3. **写入被拒或失败** → 不得静默跳过：在最终答复里写明原因（敏感红线命中 / Token 无写权限 / 服务不可达）
- **禁止编造**：无真实证据的经验不写；**禁止写目标标识**（IP、域名、URL、flag、账号口令、绝对路径一律抽象化）。
- **不得以「云端检索不可用」为由跳过反哺**：检索可跳过，反哺不可跳过；工具缺失或不可达时须在答复中写明。`
}
