// EMPSec 使用手册：按左侧菜单分组说明每个功能的作用。
// 数据驱动渲染，支持中英切换、关键词搜索、点击直达对应页面。
(function () {
    'use strict';

    // 每项：page 为 switchPage 的页面 ID（空表示纯说明卡片）；menu 为所属父菜单；
    // zh/en 分别提供名称、标签、作用说明与要点（en 省略 points 时卡片不显示要点列表）。
    const SECTIONS = [
        {
            id: 'workbench', zh: '工作台', en: 'Workbench',
            zhDesc: '日常入口：看全局、发起对话、管住高风险动作。',
            enDesc: 'Daily entry points: overview, chat, and governance of high-risk actions.',
            items: [
                {
                    page: 'dashboard', menu: '', icon: '▦',
                    zh: {
                        name: '仪表盘', tag: '总览',
                        desc: '平台运行总览：任务、漏洞、工具调用与 MCP／知识／技能资源状态一屏掌握，并提供各模块快捷入口。',
                        points: ['KPI 卡片：运行中任务、待处理漏洞、工具调用量', '资源与访问统计、最近动态、严重漏洞待办', '点击卡片直接跳转到对应模块']
                    },
                    en: { name: 'Dashboard', tag: 'Overview', desc: 'Platform-wide overview of tasks, vulnerabilities, tool usage and MCP / knowledge / skill resources, with shortcuts into each module.' }
                },
                {
                    page: 'chat', menu: '', icon: '◈',
                    zh: {
                        name: '对话', tag: '核心入口',
                        desc: '用自然语言描述测试目标，由智能体规划并调用工具完成；支持四种对话模式、会话管理与流式工具调用展示。',
                        points: ['Eino 单代理（ADK）/ Deep（DeepAgent）/ Plan-Execute / Supervisor（专家路由）', '会话分组、置顶、重命名与批量管理', '右下角可临时切换本次会话使用的模型', '人机协同审批、渐进式交付；收尾自动反哺云端经验库']
                    },
                    en: { name: 'Chat', tag: 'Core', desc: 'Describe a test goal in natural language; the agent plans and calls tools. Supports four orchestration modes, conversation management and streamed tool calls.' }
                },
                {
                    page: 'hitl', menu: '安全防护', icon: '⚖',
                    zh: {
                        name: '人机协同', tag: '审批闸门',
                        desc: '高风险动作的人工闸门：配置审批模式、工具白名单、审计 Agent 复核与决策追踪。',
                        points: ['审批模式：关闭 / 白名单 / 全部审批', '按工具放行或拦截，记录审批结果', '决策链路留痕，与调用拦截形成双层防护']
                    },
                    en: { name: 'Human-in-the-loop', tag: 'Approval', desc: 'Manual gate for high-risk actions: approval modes, tool whitelist, auditor-agent review and decision tracking.' }
                },
                {
                    page: 'tool-guard', menu: '安全防护', icon: '⛨',
                    zh: {
                        name: '调用拦截', tag: '执行前防护',
                        desc: '在 MCP／工具执行前按正则规则拦截危险调用，支持提醒模板与试匹配，默认启用政府域名保护。',
                        points: ['自定义正则拦截规则', '试匹配验证规则是否命中预期调用', '命中后提醒或阻断，并记录命中详情']
                    },
                    en: { name: 'Tool-call guard', tag: 'Pre-execution', desc: 'Regex-based interception before MCP / tool execution, with reminder templates, dry-run matching and built-in sensitive-domain protection.' }
                }
            ]
        },
        {
            id: 'operations', zh: '安全作业', en: 'Security Operations',
            zhDesc: '把一次授权测试的资产、漏洞、任务、流程与结果沉淀下来。',
            enDesc: 'Record assets, vulnerabilities, tasks, workflows and results of an authorized engagement.',
            items: [
                {
                    page: 'projects', menu: '', icon: '▤',
                    zh: {
                        name: '项目管理', tag: '上下文',
                        desc: '以项目为单位组织跨会话事实，关联攻击链、风险评分、事实图谱与步骤回放。',
                        points: ['项目隔离、归档与切换', '攻击链视图与事实图谱', '风险评分、步骤回放与跨会话记忆']
                    },
                    en: { name: 'Projects', tag: 'Context', desc: 'Organize cross-session facts per project, with attack chains, risk scores, fact graphs and step replay.' }
                },
                {
                    page: 'asset-overview', menu: '资产管理', icon: '◫',
                    zh: {
                        name: '资产概览', tag: '统计',
                        desc: '资产扫描覆盖率、关联漏洞与风险状态的统计视图，用于判断测试覆盖面。',
                        points: ['扫描覆盖与资产分布统计', '关联漏洞与风险状态汇总']
                    },
                    en: { name: 'Asset overview', tag: 'Statistics', desc: 'Statistics on scan coverage, linked vulnerabilities and risk status to gauge engagement coverage.' }
                },
                {
                    page: 'asset-library', menu: '资产管理', icon: '▣',
                    zh: {
                        name: '资产库', tag: '台账',
                        desc: '统一归档去重域名、IP、端口与服务，支持导入导出、高级筛选与批量维护。',
                        points: ['XLSX / CSV 导入导出', '高级筛选与保存视图', '责任人、业务属性与跨页批量维护', '重复资产合并，跟踪关联漏洞']
                    },
                    en: { name: 'Asset library', tag: 'Inventory', desc: 'Deduplicated inventory of domains, IPs, ports and services with import/export, advanced filters and bulk maintenance.' }
                },
                {
                    page: 'info-collect', menu: '资产管理', icon: '◎',
                    zh: {
                        name: '信息收集', tag: '情报',
                        desc: '情报收集入口，配合 FOFA 等数据源批量拉取目标资产信息并沉淀到资产库。',
                        points: ['按条件批量收集目标情报', '结果回写资产库，避免重复录入']
                    },
                    en: { name: 'Info collection', tag: 'Intelligence', desc: 'Intelligence collection entry point; pulls target assets from sources such as FOFA and feeds them into the asset library.' }
                },
                {
                    page: 'vulnerabilities', menu: '', icon: '◈',
                    zh: {
                        name: '漏洞管理', tag: '台账',
                        desc: '漏洞台账：严重程度分级、状态流转、过滤筛选与统计看板。',
                        points: ['严重 / 高危 / 中危 / 低危分级', '状态流转、过滤与统计', '与项目、资产关联']
                    },
                    en: { name: 'Vulnerabilities', tag: 'Inventory', desc: 'Vulnerability register with severity grading, status workflow, filtering and statistics dashboard.' }
                },
                {
                    page: 'tasks', menu: '', icon: '☷',
                    zh: {
                        name: '任务管理', tag: '队列',
                        desc: '批量任务队列：下发、编辑、状态跟踪与结果留存。',
                        points: ['任务创建与编辑', '运行状态跟踪', '执行结果留存与回看']
                    },
                    en: { name: 'Tasks', tag: 'Queue', desc: 'Batch task queue: dispatch, edit, status tracking and result retention.' }
                },
                {
                    page: 'workflows', menu: '', icon: '⇉',
                    zh: {
                        name: '工作流', tag: '编排',
                        desc: '用 Agent、工具、条件、审批和输出节点搭建可复用流程并可视化编排。',
                        points: ['节点式流程编排', '条件分支与审批节点', '流程复用与导入导出']
                    },
                    en: { name: 'Workflows', tag: 'Orchestration', desc: 'Build reusable visual flows from agent, tool, condition, approval and output nodes.' }
                },
                {
                    page: 'webshell', menu: '', icon: '⌘',
                    zh: {
                        name: 'WebShell管理', tag: '高风险',
                        desc: 'WebShell 连接管理、虚拟终端、文件操作与 AI 辅助工作流。仅限自有或已明确授权的系统。',
                        points: ['连接列表与状态管理', '虚拟终端与文件操作', 'AI 辅助操作工作流']
                    },
                    en: { name: 'WebShell', tag: 'High risk', desc: 'WebShell connection management, virtual terminal, file operations and AI-assisted workflows. Authorized systems only.' }
                },
                {
                    page: 'c2-listeners', menu: 'C2', icon: '◉',
                    zh: {
                        name: '监听器', tag: 'C2',
                        desc: '创建与管理监听端点，等待 Beacon 回连，是 C2 链路的起点。',
                        points: ['监听地址与端口配置', '启停与状态查看']
                    },
                    en: { name: 'Listeners', tag: 'C2', desc: 'Create and manage listener endpoints that wait for Beacon callbacks.' }
                },
                {
                    page: 'c2-sessions', menu: 'C2', icon: '◎',
                    zh: {
                        name: '会话', tag: 'C2',
                        desc: '查看在线会话、主机信息与交互状态，管理会话生命周期。',
                        points: ['会话列表与元数据', '交互式会话操作']
                    },
                    en: { name: 'Sessions', tag: 'C2', desc: 'Inspect online sessions, host metadata and interaction state; manage session lifecycle.' }
                },
                {
                    page: 'c2-tasks', menu: 'C2', icon: '☷',
                    zh: {
                        name: '任务', tag: 'C2',
                        desc: '向会话下发任务队列并跟踪执行结果与回显。',
                        points: ['任务下发与排队', '结果回显与状态跟踪']
                    },
                    en: { name: 'Tasks', tag: 'C2', desc: 'Dispatch task queues to sessions and track execution results.' }
                },
                {
                    page: 'c2-payloads', menu: 'C2', icon: '◇',
                    zh: {
                        name: '载荷', tag: 'C2',
                        desc: 'Payload 生成辅助与管理，配合监听器使用。',
                        points: ['按配置生成载荷', '载荷列表与复用']
                    },
                    en: { name: 'Payloads', tag: 'C2', desc: 'Payload generation assistance and management, used together with listeners.' }
                },
                {
                    page: 'c2-events', menu: 'C2', icon: '⚡',
                    zh: {
                        name: '事件', tag: 'C2',
                        desc: '实时事件流：回连、上线、掉线、任务完成等状态变化与告警。',
                        points: ['实时事件流', '关键状态变化追踪']
                    },
                    en: { name: 'Events', tag: 'C2', desc: 'Real-time event stream for callbacks, check-ins, task completion and alerts.' }
                },
                {
                    page: 'c2-profiles', menu: 'C2', icon: '≋',
                    zh: {
                        name: '流量伪装', tag: 'C2',
                        desc: '配置通信特征与流量侧参数，管理 Beacon 的通信画像。',
                        points: ['通信画像配置', '流量特征参数管理']
                    },
                    en: { name: 'Traffic profiles', tag: 'C2', desc: 'Configure communication characteristics and traffic-side parameters for Beacon profiles.' }
                },
                {
                    page: 'chat-files', menu: '', icon: '▤',
                    zh: {
                        name: '文件管理', tag: '产出',
                        desc: '对话与工具产出的文件统一查看、检索与管理。',
                        points: ['按会话归档产出文件', '预览、下载与清理']
                    },
                    en: { name: 'Files', tag: 'Artifacts', desc: 'Unified viewing, search and management of files produced by chats and tools.' }
                }
            ]
        },
        {
            id: 'capabilities', zh: '能力中心', en: 'Capability Center',
            zhDesc: '给智能体装工具、装知识、装技能，并定义它们怎么分工。',
            enDesc: 'Equip agents with tools, knowledge and skills, and define how they divide work.',
            items: [
                {
                    page: 'mcp-monitor', menu: 'MCP', icon: '◉',
                    zh: {
                        name: 'MCP状态监控', tag: '可观测',
                        desc: '查看 MCP 工具调用记录、耗时、成功率与健康状态，定位「调用了什么、为什么失败」。',
                        points: ['调用时间线与参数摘要', '耗时、结果与错误定位', '服务健康与可用性']
                    },
                    en: { name: 'MCP monitor', tag: 'Observability', desc: 'Inspect MCP tool call logs, latency, success rate and service health.' }
                },
                {
                    page: 'mcp-management', menu: 'MCP', icon: '⚙',
                    zh: {
                        name: 'MCP管理', tag: '接入',
                        desc: '配置内置与外部 MCP Server（HTTP / stdio / SSE / 联邦），动态发现工具并逐个启停。',
                        points: ['外部 MCP 联邦与 Token 配置', '工具级启用开关', '云端经验库（读+写）在此接入', 'stdio / SSE / HTTP 多种传输']
                    },
                    en: { name: 'MCP management', tag: 'Integration', desc: 'Configure built-in and external MCP servers (HTTP / stdio / SSE / federation), discover tools and toggle them individually.' }
                },
                {
                    page: 'knowledge-retrieval-logs', menu: '知识', icon: '⌕',
                    zh: {
                        name: '检索历史', tag: '可观测',
                        desc: '知识库检索记录、命中条目与召回情况，用于排查「查得到 / 查不到」。',
                        points: ['查询词与命中条目', '召回分数与排序', '未命中原因定位']
                    },
                    en: { name: 'Retrieval logs', tag: 'Observability', desc: 'Knowledge-base retrieval history, matched entries and recall scores for diagnosing search results.' }
                },
                {
                    page: 'knowledge-management', menu: '知识', icon: '▣',
                    zh: {
                        name: '知识管理', tag: '语料',
                        desc: '知识条目增删改查，组合查询改写、向量检索、精排与结果后处理。',
                        points: ['条目与分类维护', '文档导入与切片', '检索质量调优']
                    },
                    en: { name: 'Knowledge management', tag: 'Corpus', desc: 'CRUD for knowledge entries with query rewriting, vector retrieval, reranking and post-processing.' }
                },
                {
                    page: 'skills-monitor', menu: '技能', icon: '◉',
                    zh: {
                        name: '技能状态', tag: '可观测',
                        desc: '查看 Skill 的加载情况、启用状态与调用记录。',
                        points: ['已加载技能清单', '启用状态与调用统计']
                    },
                    en: { name: 'Skills monitor', tag: 'Observability', desc: 'Inspect loaded skills, their enabled state and invocation records.' }
                },
                {
                    page: 'skills-management', menu: '技能', icon: '▤',
                    zh: {
                        name: '技能管理', tag: '扩展',
                        desc: '遵循标准 Skill 目录结构，支持渐进式按需加载与启用管理。',
                        points: ['按目录维护技能文件', '渐进式按需加载，减少提示词占用', '启用 / 停用与内容编辑']
                    },
                    en: { name: 'Skills management', tag: 'Extension', desc: 'Standard skill directory structure with progressive on-demand loading and enable/disable controls.' }
                },
                {
                    page: 'agents-management', menu: '智能体', icon: '⬡',
                    zh: {
                        name: '智能体管理', tag: '角色卡',
                        desc: '编辑角色卡：主代理与子代理的系统提示词、绑定模型、可用工具与最大迭代等。',
                        points: ['主代理与子代理均可单独绑定模型', '留空即继承全局默认模型；会话右下角手选优先', '3 张主代理卡按对话模式互斥生效', '子代理由主代理按需委派，不是硬性调用链']
                    },
                    en: { name: 'Agent management', tag: 'Role cards', desc: 'Edit Markdown role cards for orchestrators and sub-agents: system prompt, bound model, tools and max iterations.' }
                },
                {
                    page: 'roles-management', menu: '角色', icon: '◍',
                    zh: {
                        name: '角色管理', tag: '预设',
                        desc: '内置与自定义角色的提示词和工具策略，为常见测试场景提供聚焦配置。',
                        points: ['内置角色与自定义角色', '提示词与工具白名单', '对话中一键切换角色']
                    },
                    en: { name: 'Role management', tag: 'Presets', desc: 'Built-in and custom roles with focused prompts and tool policies for common engagement scenarios.' }
                }
            ]
        },
        {
            id: 'administration', zh: '平台管理', en: 'Administration',
            zhDesc: '多用户权限与全局配置，决定「谁能用什么、平台怎么跑」。',
            enDesc: 'Multi-user permissions and global settings: who may use what, and how the platform runs.',
            items: [
                {
                    page: 'platform-rbac', menu: '', icon: '⚿',
                    zh: {
                        name: '平台权限', tag: 'RBAC',
                        desc: '多用户、系统及自定义角色、权限范围、资源归属与显式授权。',
                        points: ['用户与角色管理', '细粒度权限范围', '资源归属与显式授权', '菜单按权限自动隐藏']
                    },
                    en: { name: 'Platform RBAC', tag: 'RBAC', desc: 'Multi-user accounts, system and custom roles, permission scopes, resource ownership and explicit grants.' }
                },
                {
                    page: 'settings', menu: '', icon: '⚙',
                    zh: {
                        name: '系统设置', tag: '全局',
                        desc: '模型配置、额度设置、推理设置、安全策略、人机协同、日志审计与机器人设置等全局配置。',
                        points: ['「模型配置」里可新增、复制、设为默认与删除', '「额度设置」可调最大上下文 Token 数、最大输出 Token 数', '「人机协同」设置默认审批模式与安全策略', '「日志审计」查看与导出，「机器人设置」接入机器人']
                    },
                    en: { name: 'Settings', tag: 'Global', desc: 'Global configuration for model configs, token limits, reasoning, security policy, human-in-the-loop, audit logs and robot settings.' }
                }
            ]
        },
        {
            id: 'empsect', zh: 'EMPSec 增补能力', en: 'EMPSec Additions',
            zhDesc: '基于 EMPSec 二次开发后新增或调整的能力，使用前值得先看一眼。',
            enDesc: 'Capabilities added or adjusted in this EMPSec-based build; worth a look before you start.',
            items: [
                {
                    page: 'agents-management', menu: '模型分层', icon: '◆',
                    zh: {
                        name: '主代理独立绑定模型', tag: '成本',
                        desc: '便宜模型设为全局默认、主代理单独绑定更贵模型；决策层用强模型、批量执行层用便宜模型。',
                        points: ['3 张主代理卡各自绑定模型，子代理留空继承默认', '聊天页右下角手动选模型时，手选优先', '以后换默认模型只需在「模型配置」里改一处']
                    },
                    en: { name: 'Separate orchestrator model', tag: 'Cost', desc: 'Keep a cheap model as the global default while binding a stronger model to orchestrators: strong models for decisions, cheap ones for bulk execution.' }
                },
                {
                    page: 'mcp-management', menu: '经验库', icon: '◈',
                    zh: {
                        name: '云端经验库与强制反哺', tag: '闭环',
                        desc: '思路阻塞时按规则检索历史经验，收尾必须反哺；条目带 8 维特征，已有条目可补特征。',
                        points: ['同一方向连续 3 次无进展等条件触发思路检索', '收尾反哺为平台级硬性要求', '写入已开放（新建 / 修订 / 补特征 / 日志）', '带特征检索会收窄候选，泛词仍可能无命中']
                    },
                    en: { name: 'Cloud experience KB & feedback', tag: 'Loop', desc: 'Retrieve past experience when stuck, and always feed results back at the end; entries carry 8-dimension signatures.' }
                },
                {
                    page: '', menu: '界面', icon: '▷',
                    zh: {
                        name: '菜单与页面导航', tag: '界面',
                        desc: '左侧菜单按工作台 / 安全作业 / 能力中心 / 平台管理 / 帮助分组，点击即可切换页面。',
                        points: ['「帮助」分组里有「快速上手」与「使用手册」', '菜单会按「平台权限」自动隐藏无权限的项', '页面顶部可切换界面语言（中 / 英）', '浏览器强刷一次可加载最新界面资源']
                    },
                    en: { name: 'Menus & page navigation', tag: 'UI', desc: 'The left sidebar groups pages into Workbench, Operations, Capabilities, Administration and Help; click any item to switch.' }
                },
                {
                    page: 'settings', menu: '模型', icon: '⇄',
                    zh: {
                        name: '接入本地大模型', tag: '扩展',
                        desc: '在「系统设置 → 基本设置 → 模型配置」点「新增」，填好连接信息即可，不用离开界面。',
                        points: ['「API 提供商」选「OpenAI / 兼容 OpenAI 协议」', '填「Base URL」「API Key」「模型」后点「测试连接」', '「最大上下文 Token 数」按模型能力调整', '「推理设置」里可把模式选为「关闭」']
                    },
                    en: { name: 'Local LLM integration', tag: 'Extension', desc: 'Click Add in Settings → Basic → Model configuration and fill in the on-screen connection fields; no need to leave the UI.' }
                }
            ]
        },
        {
            id: 'gettingStarted', zh: '上手与须知', en: 'Getting Started & Notes',
            zhDesc: '置顶：第一次使用先点开独立的「快速上手」页；合规须知也在这里。',
            enDesc: 'Pinned: open the standalone Quick Start page first; compliance notes are here too.',
            items: [
                {
                    page: 'quickstart', menu: '流程', icon: '①',
                    zh: {
                        name: '快速上手（基础配置与使用）', tag: '置顶 · 独立页',
                        desc: '第一次使用先看这里：四种对话模式怎么选、API Key 在哪配置、模型绑定基础用法，以及登录、会话、审批等其他基础设置。',
                        points: ['四种对话模式：Eino 单代理（ADK）/ Deep（DeepAgent）/ Plan-Execute / Supervisor（专家路由）', 'API Key：系统设置 → 基本设置 → 模型配置', '模型绑定：智能体管理 → 编辑 Agent → 绑定模型；留空即「跟随默认模型」，右下角手选优先']
                    },
                    en: { name: 'Quick start (setup & usage)', tag: 'Pinned · own page', desc: 'Start here: four chat modes, where to enter the API key, model binding basics, plus login, conversations and approval settings.' }
                },
                {
                    page: '', menu: '合规', icon: '⚠',
                    zh: {
                        name: '授权与免责', tag: '必读',
                        desc: '本平台仅用于自有系统或已获得明确书面授权的测试环境；WebShell、C2 等高风险能力使用前请阅读安全模型与安全加固指南。',
                        points: ['未授权测试可能违反法律法规', '生产环境请先做安全加固与权限收敛', '审计日志会记录操作，便于复盘与追责']
                    },
                    en: { name: 'Authorization & disclaimer', tag: 'Read first', desc: 'Use only on systems you own or have explicit written authorization to test; read the security model and hardening guide before using WebShell / C2.' }
                }
            ]
        }
    ];

    let QUERY = '';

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

    function pick(item) {
        return isEn() ? (item.en || item.zh) : item.zh;
    }

    function sectionTitle(sec) {
        return isEn() ? sec.en : sec.zh;
    }

    function sectionDesc(sec) {
        return isEn() ? sec.enDesc : sec.zhDesc;
    }

    function matches(item, q) {
        if (!q) return true;
        const zh = item.zh || {};
        const en = item.en || {};
        const hay = [
            zh.name, zh.tag, zh.desc, en.name, en.tag, en.desc, item.menu, item.page
        ].concat(zh.points || []).concat(en.points || []).join(' ').toLowerCase();
        return hay.indexOf(q) !== -1;
    }

    function cardHtml(item) {
        const d = pick(item) || {};
        const points = d.points || [];
        const jumpLabel = mt('manual.jump', {}, isEn() ? 'Open →' : '进入功能 →');
        const tagText = isEn() ? (d.tag || '')
            : [item.menu, d.tag].filter(Boolean).join(' · ');
        let html = '<article class="manual-card">';
        html += '<div class="manual-card-head">';
        html += '<span class="manual-card-icon" aria-hidden="true">' + esc(item.icon || '·') + '</span>';
        html += '<span class="manual-card-name">' + esc(d.name || '') + '</span>';
        if (tagText) html += '<span class="manual-card-tag">' + esc(tagText) + '</span>';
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

    function orderedSections() {
        // 「上手与须知」置顶渲染，与独立快速上手页形成双层入口。
        const pinned = SECTIONS.filter(function (s) { return s.id === 'gettingStarted'; });
        const rest = SECTIONS.filter(function (s) { return s.id !== 'gettingStarted'; });
        return pinned.concat(rest);
    }

    function renderBody() {
        const body = document.getElementById('manual-body');
        if (!body) return;
        const q = QUERY.toLowerCase();
        let total = 0;
        let html = '';
        orderedSections().forEach(function (sec, idx) {
            const items = sec.items.filter(function (it) { return matches(it, q); });
            if (!items.length) return;
            total += items.length;
            html += '<section class="manual-section">';
            html += '<div class="manual-section-head">';
            html += '<span class="manual-section-index">' + String(idx + 1).padStart(2, '0') + '</span>';
            html += '<h3>' + esc(sectionTitle(sec)) + '</h3>';
            html += '<span class="manual-section-count">' + esc(isEn()
                ? (items.length + ' items') : (items.length + ' 个功能')) + '</span>';
            html += '<p class="manual-section-desc">' + esc(sectionDesc(sec)) + '</p>';
            html += '</div>';
            html += '<div class="manual-grid">';
            items.forEach(function (it) { html += cardHtml(it); });
            html += '</div></section>';
        });
        if (!total) {
            html = '<div class="manual-empty">' + esc(mt('manual.empty', {},
                isEn() ? 'No matching feature. Try another keyword.' : '没有匹配的功能，试试其他关键词。')) + '</div>';
        }
        body.innerHTML = html;
        const countEl = document.getElementById('manual-count');
        if (countEl) {
            countEl.textContent = mt('manual.count', { count: total },
                isEn() ? (total + ' features') : ('共 ' + total + ' 个功能'));
        }
        return total;
    }

    function bind() {
        const search = document.getElementById('manual-search');
        if (search && search.dataset.manualBound !== '1') {
            search.dataset.manualBound = '1';
            search.addEventListener('input', function () {
                QUERY = (search.value || '').trim();
                renderBody();
            });
        }
        const body = document.getElementById('manual-body');
        if (body && body.dataset.manualBound !== '1') {
            body.dataset.manualBound = '1';
            body.addEventListener('click', function (e) {
                const btn = e.target && e.target.closest ? e.target.closest('.manual-jump-btn') : null;
                if (!btn) return;
                const page = btn.getAttribute('data-page');
                if (page && typeof window.switchPage === 'function') window.switchPage(page);
            });
        }
    }

    function renderManual() {
        bind();
        renderBody();
    }

    window.renderManual = renderManual;
    window.MANUAL_SECTIONS = SECTIONS;

    document.addEventListener('languagechange', function () { renderManual(); });
    document.addEventListener('DOMContentLoaded', function () { renderManual(); });
})();
