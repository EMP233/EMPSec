// EMPSec 快速上手：置顶的独立页面，只讲界面上的基础配置与使用。
// 口径：全部文案取自前端已出现的中文名称（菜单、页面、表单标签、按钮、下拉选项）；
//       不写配置文件、不写配置键与方法名、不写命令行，操作路径均可在界面上完成。
// 重点：四种对话模式、API Key 在哪配置、模型绑定基础用法。
// 数据驱动渲染，中英切换重渲染，动态文本全部转义，卡片可一键跳转对应页面。
(function () {
    'use strict';

    const HERO = {
        zh: {
            badge: '置顶 · 第一次使用必读',
            title: '先把模型配好，再开始第一次对话',
            desc: '本页只讲界面上怎么操作：四种对话模式怎么选、API Key 在哪填、模型怎么绑定，以及登录、会话、人机协同等上手前必看的设置。完整功能清单请进「使用手册」。',
            shortcuts: [
                { page: 'settings', label: '去填 API Key →' },
                { page: 'chat', label: '去对话页 →' },
                { page: 'agents-management', label: '去绑定模型 →' },
                { page: 'manual', label: '打开完整使用手册 →' }
            ],
            stepsLabel: '建议按这 5 步走一遍',
            steps: [
                { t: '配好模型', d: '系统设置 → 基本设置 → 模型配置：填「配置模型名称」「Base URL」「API Key」「模型」，点「测试连接」再点「保存更改」。' },
                { t: '选对话模式', d: '对话页左上角「对话模式」里切换 Eino 单代理（ADK）/ Deep（DeepAgent）/ Plan-Execute / Supervisor（专家路由）；后三种需先在「系统设置」开启「启用 Eino 多代理」。' },
                { t: '（可选）绑定模型', d: '智能体管理 →「编辑 Agent」→「绑定模型」给主代理选更贵的模型；子代理留空即「跟随默认模型」。' },
                { t: '描述授权目标并观察执行', d: '看流式工具调用与「人机协同」审批；思路阻塞时按规则检索历史经验。' },
                { t: '沉淀结果并收尾', d: '结果落到项目管理 / 资产库 / 漏洞管理 / 任务管理；收尾自动反哺经验库。' }
            ]
        },
        en: {
            badge: 'PINNED · READ FIRST',
            title: 'Configure a model before your first chat',
            desc: 'This page only covers what you can do in the UI: choosing among the four chat modes, where to enter the API key, how model binding works, plus login, conversations and approval basics. For every feature, open the User Manual.',
            shortcuts: [
                { page: 'settings', label: 'Enter API key →' },
                { page: 'chat', label: 'Open chat →' },
                { page: 'agents-management', label: 'Bind a model →' },
                { page: 'manual', label: 'Full user manual →' }
            ],
            stepsLabel: 'Recommended first-run sequence',
            steps: [
                { t: 'Configure a model', d: 'Settings → Basic → Model configuration: fill in Model config name, Base URL, API key and Model, then Test Connection and Save changes.' },
                { t: 'Pick a chat mode', d: 'Switch between Eino single agent (ADK) / Deep (DeepAgent) / Plan-Execute / Supervisor (expert routing) in Chat mode; the last three need Enable Eino multi-agent in Settings.' },
                { t: '(Optional) Bind models', d: 'Agent management → Edit Agent → Bound model: pick a stronger model for orchestrators; leave sub-agents empty to follow the default model.' },
                { t: 'Describe the authorized goal', d: 'Watch streamed tool calls and approvals in Human-in-the-loop; retrieve past experience when stuck.' },
                { t: 'Record results and finish', d: 'Results go to Projects / Asset library / Vulnerabilities / Tasks; experience feedback runs at the end.' }
            ]
        }
    };

    // 每项：page 为 switchPage 的页面 ID（空表示纯说明卡片）。
    const SECTIONS = [
        {
            id: 'modes', zh: '一、四种对话模式（重点）', en: '1. Four chat modes',
            zhDesc: '模式决定「谁规划、谁执行」；在对话页左上角「对话模式」切换。后三种需先在「系统设置」开启「启用 Eino 多代理」。',
            enDesc: 'Modes decide who plans and who executes; switch in Chat mode at the top-left of the chat page. The last three need Enable Eino multi-agent in Settings.',
            items: [
                {
                    page: 'chat', icon: '①',
                    zh: {
                        name: 'Eino 单代理（ADK）', tag: '单代理',
                        desc: '一个 Agent 独立完成规划与工具调用，不启用子代理，链路最短、成本最低。',
                        points: ['适合常规对话、快速问答、单步工具调用', '在「对话模式」里选「单代理」即可', '编排与执行一体，用的就是当前选择的模型']
                    },
                    en: { name: 'Eino single agent (ADK)', tag: 'Single agent', desc: 'One agent plans and calls tools by itself, with no sub-agents. Shortest path and lowest cost.' }
                },
                {
                    page: 'chat', icon: '②',
                    zh: {
                        name: 'Deep（DeepAgent）', tag: '多阶段委派',
                        desc: '由主代理把子任务分派给「智能体管理」里的子代理，再汇总结果；子代理按需选择，不是固定调用顺序。',
                        points: ['适合复杂安全测试：多阶段侦察／验证／汇总', '主代理与子代理都在「智能体管理」里编辑', '支持思路检索与收尾反哺经验库', '需先开启「启用 Eino 多代理」']
                    },
                    en: { name: 'Deep (DeepAgent)', tag: 'Multi-stage delegation', desc: 'The orchestrator delegates sub-tasks to sub-agents from Agent management and synthesizes results; sub-agents are chosen on demand.' }
                },
                {
                    page: 'chat', icon: '③',
                    zh: {
                        name: 'Plan-Execute', tag: '规划执行',
                        desc: '按「规划 → 执行 → 重规划」循环推进，单执行器带工具，适合需要闭环校验的结构化任务。',
                        points: ['适合结构化、需要闭环校验的任务', '在「多代理预置编排」里可以看到这一项', '执行环节留在便宜模型上更划算', '需先开启「启用 Eino 多代理」']
                    },
                    en: { name: 'Plan-Execute', tag: 'Plan and execute', desc: 'Plan → execute → re-plan loop with a single tool-carrying executor; good for structured tasks that need closed-loop checks.' }
                },
                {
                    page: 'chat', icon: '④',
                    zh: {
                        name: 'Supervisor（专家路由）', tag: '专家路由',
                        desc: '监督者把控制权转交给专业子代理，适合需要明确专家角色分派的问题。',
                        points: ['适合需要明确专家角色分派的场景', '与「分派子任务后取回结果」的方式不同', '对应「智能体管理」里的监督主代理', '需先开启「启用 Eino 多代理」']
                    },
                    en: { name: 'Supervisor (expert routing)', tag: 'Expert routing', desc: 'A supervisor hands control to specialist sub-agents; useful when an explicit expert role must be assigned.' }
                },
                {
                    page: 'settings', icon: '◆',
                    zh: {
                        name: '模式 ≠ 模型', tag: '别混淆',
                        desc: '模式只决定编排结构；具体用哪个模型由「会话里手选 / 角色卡绑定 / 默认模型」三者决定。',
                        points: ['切换位置：对话页左上角「对话模式」', '后三种模式在「系统设置」开启多代理后才可选', '推荐分层：主代理用更贵模型、子代理用便宜模型']
                    },
                    en: { name: 'Mode is not model', tag: 'Do not mix up', desc: 'A mode only defines orchestration; the model comes from the session picker, the role-card binding, or the default model.' }
                }
            ]
        },
        {
            id: 'apikey', zh: '二、API Key 与模型配置（重点）', en: '2. API key & model configuration',
            zhDesc: '模型能不能跑起来，第一步就是在界面上把模型配置填对、测通、保存。',
            enDesc: 'The first step is filling in, testing and saving a model configuration in the UI.',
            items: [
                {
                    page: 'settings', icon: '⚿',
                    zh: {
                        name: '系统设置 → 基本设置 → 模型配置', tag: '最常用',
                        desc: '在「当前模型配置」下拉里选一条或点「新增」，填写「配置模型名称」「API 提供商」「Base URL」「API Key」「模型」，可先点「测试连接」，再点「保存更改」。',
                        points: ['「Base URL」「API Key」「模型」都是必填项，API Key 输入框为密码类型', '点「设为默认」把这条设为「默认模型」，用于新对话和未指定模型的任务', '保存后「智能体管理」的「绑定模型」下拉即可选到这条', '「模型」一栏可点「获取列表」从服务商拉取可选模型']
                    },
                    en: { name: 'Settings → Basic → Model configuration', tag: 'Most common', desc: 'Pick one in Current model config (or click Add), fill in Model config name, API provider, Base URL, API key and Model, then Test Connection and Save changes.' }
                },
                {
                    page: '', icon: '▤',
                    zh: {
                        name: '模型配置的日常管理', tag: '界面按钮',
                        desc: '「模型配置」区顶部一排按钮就能完成全部管理，不需要离开界面。',
                        points: ['「新增」建立一条新模型配置，「复制」基于当前配置再改', '「设为默认」指定默认模型，「删除」移除不再使用的配置', '「批量探活」一次检测全部模型配置是否可用', '列表里会标出「默认」「可用」「配置完整」「待完善」等状态']
                    },
                    en: { name: 'Managing model configurations', tag: 'UI buttons', desc: 'The buttons at the top of Model configuration cover everything; you never need to leave the UI.' }
                },
                {
                    page: 'settings', icon: '⚠',
                    zh: {
                        name: '测试连接与常见提示', tag: '排错',
                        desc: '填完点「测试连接」，界面会直接给出结果，按提示改对应输入框即可。',
                        points: ['「Base URL 不可用」→ 检查「Base URL」一栏', '「API Key 无效或无权限」「认证失败」→ 检查「API Key」一栏', '「模型不可用或模型名不正确」→ 检查「模型」一栏', '「请先填写 Base URL、API Key 和模型」→ 三项补齐再测', '「额度设置」可调最大上下文 Token 数、最大输出 Token 数；「推理设置」可调模式与推理强度']
                    },
                    en: { name: 'Test connection & common messages', tag: 'Troubleshooting', desc: 'Click Test Connection and the UI tells you exactly what to fix: Base URL unavailable, invalid API key, or a wrong model name.' }
                }
            ]
        },
        {
            id: 'binding', zh: '三、模型绑定基础用法（重点）', en: '3. Model binding basics',
            zhDesc: '把便宜模型设为默认，只给主代理绑定更贵的模型；以后换模型只改一处，不用逐个改子代理。',
            enDesc: 'Keep a cheap model as the default and bind a stronger one to orchestrators only; changing the default later is one action.',
            items: [
                {
                    page: 'agents-management', icon: '⬡',
                    zh: {
                        name: '在哪里绑定', tag: '智能体管理',
                        desc: '「智能体管理」→ 选中角色卡 →「编辑 Agent」→「绑定模型」下拉，选一条已保存的模型配置，点「保存」。',
                        points: ['主代理与子代理的「编辑 Agent」里都有这个控件', '下拉选项来自「系统设置 → 基本设置 → 模型配置」', '选「留空 = 跟随默认模型」即继承默认模型', '列表页看不到该字段，点开「编辑 Agent」才能看到']
                    },
                    en: { name: 'Where to bind', tag: 'Agent management', desc: 'Open a role card in Agent management → Edit Agent → Bound model, pick a saved model configuration, then Save.' }
                },
                {
                    page: 'chat', icon: '⇅',
                    zh: {
                        name: '三层优先级', tag: '谁说了算',
                        desc: '对话页右下角「使用模型」手选 > 「绑定模型」>「默认模型」。',
                        points: ['右下角「选择模型与推理设置」里选「使用模型」：仅影响本次会话，优先级最高', '角色卡「绑定模型」留空：跟随默认模型', '三张主代理卡按「对话模式」分别生效']
                    },
                    en: { name: 'Priority order', tag: 'Which one wins', desc: 'Use model in the bottom-right session picker > Bound model on the role card > Default model.' }
                },
                {
                    page: 'agents-management', icon: '◆',
                    zh: {
                        name: '推荐分层：主代理用贵模型', tag: '成本',
                        desc: '便宜模型设为默认，子代理自动继承；三张主代理卡单独绑定更贵的模型。',
                        points: ['在「模型配置」里把便宜的一条点「设为默认」', '主代理负责任务分解／路由／查库／反哺，错误代价最高', '子代理的「绑定模型」全部留空即可', '以后换默认模型，只需在「模型配置」里再点一次「设为默认」']
                    },
                    en: { name: 'Recommended tiering', tag: 'Cost', desc: 'Set the cheap model as default, let sub-agents inherit it, and bind a stronger model to the three orchestrator cards only.' }
                }
            ]
        },
        {
            id: 'basic', zh: '四、其他基础配置与使用', en: '4. Other basics',
            zhDesc: '新增模型、登录与会话、手选模型、审批、MCP 与结果沉淀——上手前值得顺手看一眼。',
            enDesc: 'Adding models, login and conversations, the session model picker, approvals, MCP and result recording.',
            items: [
                {
                    page: 'settings', icon: '⇄',
                    zh: {
                        name: '新增模型配置 / 接入本地模型', tag: '扩展',
                        desc: '在「模型配置」点「新增」，按界面上的字段填写即可接入本地或其他服务商的模型。',
                        points: ['「API 提供商」选「OpenAI / 兼容 OpenAI 协议」或「Claude」', '「Base URL」「API Key」「模型」按服务商给的信息填写', '「最大上下文 Token 数」「最大输出 Token 数」按模型能力调整', '点「测试连接」确认可用后再「保存更改」']
                    },
                    en: { name: 'Add a model configuration / local model', tag: 'Extension', desc: 'Click Add in Model configuration and fill in the on-screen fields to use a local or third-party model.' }
                },
                {
                    page: '', icon: '▷',
                    zh: {
                        name: '登录与会话管理', tag: '日常',
                        desc: '从登录页进入后，对话页可新建、分组、置顶与重命名会话，界面语言可切换中 / 英。',
                        points: ['首次登录密码由系统给出，登录后可在「安全设置」里修改', '「会话设置」里可调整本次会话的审批与推理选项', '本页与「使用手册」都会跟随界面语言切换', '改动界面资源后，浏览器强刷一次即可看到最新内容']
                    },
                    en: { name: 'Login & conversations', tag: 'Daily use', desc: 'After login you can create, group, pin and rename conversations, and switch the UI language between Chinese and English.' }
                },
                {
                    page: 'chat', icon: '◈',
                    zh: {
                        name: '会话里手选模型与推理', tag: '日常',
                        desc: '对话页右下角「选择模型与推理设置」里可切换「使用模型」「模型」「推理模式」「推理强度」。',
                        points: ['「使用模型」选「跟随默认模型」即回到默认', '「推理模式」可选跟随系统 / 关闭 / 开启 / 自动', '「推理强度」可选不指定或不同档位', '手选只影响本次会话，优先级高于「绑定模型」']
                    },
                    en: { name: 'Session model picker & reasoning', tag: 'Daily use', desc: 'Bottom-right of the chat page: Use model, Model, Reasoning mode and Reasoning effort.' }
                },
                {
                    page: 'hitl', icon: '⚖',
                    zh: {
                        name: '人机协同与调用拦截', tag: '安全闸门',
                        desc: '高风险动作两道闸门：「人机协同」做人工审批，「调用拦截」在工具执行前拦下危险调用。',
                        points: ['「系统设置 → 人机协同」里设置审批模式', '审批模式可选关闭 / 白名单 / 全部审批', '「调用拦截」里维护拦截规则并试匹配']
                    },
                    en: { name: 'Human-in-the-loop & tool-call guard', tag: 'Safety gates', desc: 'Manual approval for high-risk actions plus interception before a tool call executes.' }
                },
                {
                    page: 'mcp-management', icon: '◉',
                    zh: {
                        name: 'MCP管理与云端经验库', tag: '闭环',
                        desc: '在「MCP管理」里配置外部服务与凭据；云端经验库支持读取与写入。',
                        points: ['同一方向连续 3 次无进展等条件触发思路检索', '收尾反哺为平台级硬性要求', '已有条目可在收尾时补充 8 维特征', '带特征检索会收窄候选，泛词仍可能无命中']
                    },
                    en: { name: 'MCP management & cloud experience KB', tag: 'Feedback loop', desc: 'Configure external services in MCP management; the cloud experience KB supports both reading and writing.' }
                },
                {
                    page: 'projects', icon: '▤',
                    zh: {
                        name: '结果沉淀与复盘', tag: '产出',
                        desc: '把产出落到项目管理 / 资产库 / 漏洞管理 / 任务管理 / 文件管理，便于跨会话复盘。',
                        points: ['项目隔离跨会话事实与攻击链', '漏洞分级与状态流转', '对话与工具产出文件统一查看、下载']
                    },
                    en: { name: 'Record results', tag: 'Outputs', desc: 'Store results in Projects, Asset library, Vulnerabilities, Tasks and Files for cross-session review.' }
                }
            ]
        },
        {
            id: 'notes', zh: '五、须知与完整清单', en: '5. Notes & full reference',
            zhDesc: '合规底线，以及按菜单分组的全部功能说明入口。',
            enDesc: 'Compliance baseline and the entry point to the full feature reference.',
            items: [
                {
                    page: '', icon: '⚠',
                    zh: {
                        name: '授权与免责', tag: '必读',
                        desc: '本平台仅用于自有系统或已获得明确书面授权的测试环境；WebShell管理、C2 等高风险能力使用前请阅读安全模型与安全加固指南。',
                        points: ['未授权测试可能违反法律法规', '生产环境先做安全加固与权限收敛', '审计日志会记录操作，便于复盘与追责']
                    },
                    en: { name: 'Authorization & disclaimer', tag: 'Read first', desc: 'Use only on systems you own or have explicit written authorization to test; read the security model and hardening guide before WebShell / C2.' }
                },
                {
                    page: 'manual', icon: '▤',
                    zh: {
                        name: '完整使用手册', tag: '6 组 / 35 项',
                        desc: '按左侧菜单分组说明每个功能的作用：工作台、安全作业、能力中心、平台管理、EMPSec 增补能力、上手与须知；支持搜索与一键直达。',
                        points: ['搜索功能名称、作用或关键词', '卡片「进入功能 →」直接跳转', '中英双语、跟随主题亮暗色']
                    },
                    en: { name: 'Full user manual', tag: '6 groups / 35 items', desc: 'What every menu feature does, grouped by section, with search and one-click navigation.' }
                }
            ]
        }
    ];

    function esc(s) {
        return String(s == null ? '' : s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    function mt(key, opts, fallback) {
        if (typeof window.t === 'function') {
            const v = window.t(key, opts);
            if (v && v !== key) return v;
        }
        return fallback;
    }

    function isEn() {
        return (document.documentElement.lang || '').toLowerCase().indexOf('en') === 0;
    }

    function pick(item) { return isEn() ? (item.en || item.zh) : item.zh; }

    function sectionTitle(sec) { return isEn() ? sec.en : sec.zh; }
    function sectionDesc(sec) { return isEn() ? sec.enDesc : sec.zhDesc; }

    function renderHero() {
        const root = document.getElementById('quickstart-hero');
        if (!root) return;
        const h = isEn() ? HERO.en : HERO.zh;
        let html = '<section class="quickstart-hero">';
        html += '<div class="quickstart-hero-head">';
        html += '<span class="quickstart-hero-badge">' + esc(h.badge) + '</span>';
        html += '<h3>' + esc(h.title) + '</h3>';
        html += '<p>' + esc(h.desc) + '</p>';
        html += '<div class="quickstart-shortcuts">';
        h.shortcuts.forEach(function (s) {
            html += '<button type="button" class="quickstart-shortcut" data-page="' + esc(s.page) + '">' + esc(s.label) + '</button>';
        });
        html += '</div></div>';
        html += '<div class="quickstart-steps-wrap">';
        html += '<div class="quickstart-steps-label">' + esc(h.stepsLabel) + '</div>';
        html += '<ol class="quickstart-steps">';
        h.steps.forEach(function (s, i) {
            html += '<li class="quickstart-step"><span class="quickstart-step-num">' + (i + 1) + '</span>';
            html += '<div><strong>' + esc(s.t) + '</strong><span>' + esc(s.d) + '</span></div></li>';
        });
        html += '</ol></div></section>';
        root.innerHTML = html;
    }

    function cardHtml(item) {
        const d = pick(item) || {};
        const points = d.points || [];
        const jumpLabel = mt('quickstart.jump', {}, isEn() ? 'Open →' : '进入功能 →');
        let html = '<article class="manual-card quickstart-card">';
        html += '<div class="manual-card-head">';
        html += '<span class="manual-card-icon" aria-hidden="true">' + esc(item.icon || '·') + '</span>';
        html += '<span class="manual-card-name">' + esc(d.name || '') + '</span>';
        if (d.tag) html += '<span class="manual-card-tag">' + esc(d.tag) + '</span>';
        html += '</div>';
        html += '<p class="manual-card-desc">' + esc(d.desc || '') + '</p>';
        if (points.length) {
            html += '<ul class="manual-card-points">';
            points.forEach(function (p) { html += '<li>' + esc(p) + '</li>'; });
            html += '</ul>';
        }
        html += '<div class="manual-card-foot">';
        if (item.page) {
            html += '<button type="button" class="manual-jump-btn" data-page="' + esc(item.page) + '">' + esc(jumpLabel) + '</button>';
            html += '<code class="manual-card-page">#' + esc(item.page) + '</code>';
        } else {
            html += '<span class="manual-card-note">' + esc(isEn() ? 'Reference only' : '说明项 · 无需跳转') + '</span>';
        }
        html += '</div></article>';
        return html;
    }

    function renderBody() {
        const body = document.getElementById('quickstart-body');
        if (!body) return;
        let total = 0;
        let html = '';
        SECTIONS.forEach(function (sec, idx) {
            total += sec.items.length;
            html += '<section class="manual-section">';
            html += '<div class="manual-section-head">';
            html += '<span class="manual-section-index">' + String(idx + 1).padStart(2, '0') + '</span>';
            html += '<h3>' + esc(sectionTitle(sec)) + '</h3>';
            html += '<span class="manual-section-count">' + esc(isEn()
                ? (sec.items.length + ' items') : (sec.items.length + ' 项')) + '</span>';
            html += '<p class="manual-section-desc">' + esc(sectionDesc(sec)) + '</p>';
            html += '</div><div class="manual-grid quickstart-grid">';
            sec.items.forEach(function (it) { html += cardHtml(it); });
            html += '</div></section>';
        });
        body.innerHTML = html;
        const countEl = document.getElementById('quickstart-count');
        if (countEl) {
            countEl.textContent = mt('quickstart.count', { count: total },
                isEn() ? (total + ' topics') : ('共 ' + total + ' 个主题'));
        }
        return total;
    }

    function onJump(e) {
        const btn = e.target && e.target.closest ? e.target.closest('[data-page]') : null;
        if (!btn) return;
        const page = btn.getAttribute('data-page');
        if (page && typeof window.switchPage === 'function') window.switchPage(page);
    }

    function bind() {
        ['quickstart-hero', 'quickstart-body'].forEach(function (id) {
            const el = document.getElementById(id);
            if (el && el.dataset.qsBound !== '1') {
                el.dataset.qsBound = '1';
                el.addEventListener('click', onJump);
            }
        });
    }

    function renderQuickstart() {
        bind();
        renderHero();
        renderBody();
    }

    window.renderQuickstart = renderQuickstart;
    window.QS_SECTIONS = SECTIONS;

    document.addEventListener('languagechange', function () { renderQuickstart(); });
    document.addEventListener('DOMContentLoaded', function () { renderQuickstart(); });
})();
