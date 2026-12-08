// 多代理子 Agent Markdown（agents/*.md）管理
function _agentsT(key, opts) {
    return typeof window.t === 'function' ? window.t(key, opts) : key;
}

let markdownAgentsEditingFilename = null;
let markdownAgentsEditingIsOrchestrator = false;
let markdownAgentChannelIds = [];
let markdownAgentDefaultChannel = '';
let markdownAgentChannelValue = '';
// 详情 GET 现已对主代理返回 model_channel；下面 raw 还原仅作旧版服务/异常响应的兜底，
// 防止「打开再保存」把已有的 model_channel 抹成空。
let markdownAgentOrchRawChannel = '';

// 主代理绑定模型已生效（runner 会读取角色卡 model_channel）；「绑定模型」字段对所有角色始终显示。
// forceOrch 仅用于详情刚到手、role 下拉尚未赋值时立即决定主代理提示条显隐（不依赖 defer 双 rAF）。
function applyAgentChannelVisibility(forceOrch) {
    const roleEl = document.getElementById('agent-md-role');
    const isOrch = (typeof forceOrch === 'boolean')
        ? forceOrch
        : !!(roleEl && roleEl.value === 'orchestrator');
    ['agent-md-model-channel-label', 'agent-md-model-channel', 'agent-md-model-channel-hint'].forEach(function (id) {
        const el = document.getElementById(id);
        // 主代理与子代理都允许绑定模型，字段永显示（历史版本曾对主代理隐藏）。
        if (el) el.style.display = '';
    });
    const notice = document.getElementById('agent-md-orchestrator-channel-notice');
    if (notice) notice.style.display = isOrch ? '' : 'none';
}

// role 下拉切换（新建时 sub <-> orchestrator）时同步显隐，只绑定一次。
function bindAgentRoleVisibility() {
    const roleEl = document.getElementById('agent-md-role');
    if (!roleEl || roleEl.dataset.channelVisibilityBound === '1') return;
    roleEl.dataset.channelVisibilityBound = '1';
    roleEl.addEventListener('change', function () { applyAgentChannelVisibility(); });
}

// 从 /api/config 读取 ai.channels，填充「绑定模型」下拉（唯一控件）。
// 下拉项显示真实模型名(model) + 配置名 + 配置 ID，绝不把 api_key 写入 DOM。
// 无 config:read 权限或请求失败时静默降级：下拉仅保留「留空」项。
async function loadAIChannelOptions() {
    const sel = document.getElementById('agent-md-model-channel');
    // 旧模板里该 id 是 <input>（无 options），服务重启前若被刷新到此函数，直接跳过以免报错。
    if (!sel || sel.tagName !== 'SELECT') return;
    // escapeHtml 定义在 api-docs.js，做降级以免脚本加载顺序导致本函数抛错。
    const esc = typeof escapeHtml === 'function' ? escapeHtml : function (s) { return String(s == null ? '' : s); };
    const emptyLabel = _agentsT('agentsPage.fieldModelChannelPlaceholder');
    // 先放占位项，保证接口慢或失败时下拉也不会是空的。
    sel.innerHTML = '<option value="">' + esc(emptyLabel) + '</option>';
    syncAgentChannelSelect();
    try {
        const r = await apiFetch('/api/config');
        if (!r.ok) return;
        const cfg = await r.json();
        const ai = cfg && cfg.ai ? cfg.ai : {};
        const ch = ai.channels && typeof ai.channels === 'object' ? ai.channels : {};
        markdownAgentChannelIds = Object.keys(ch);
        markdownAgentDefaultChannel = ai.default_channel || '';
        const tagRaw = _agentsT('settingsBasic.aiChannelDefaultBadge');
        const defaultTag = (tagRaw && tagRaw !== 'settingsBasic.aiChannelDefaultBadge') ? tagRaw : '';
        const optHtml = markdownAgentChannelIds.map(function (id) {
            const c = ch[id] || {};
            const model = c.model || '';
            const cname = c.name || '';
            const parts = [];
            if (model) parts.push(model);
            if (cname && cname !== model) parts.push(cname);
            parts.push(id);
            if (id === markdownAgentDefaultChannel && defaultTag) parts.push(defaultTag);
            return '<option value="' + esc(id) + '">' + esc(parts.join(' · ')) + '</option>';
        }).join('');
        sel.innerHTML = '<option value="">' + esc(emptyLabel) + '</option>' + optHtml;
        syncAgentChannelSelect();
    } catch (e) {
        console.warn('loadAIChannelOptions:', e);
    }
}

// 用 pending 值 (markdownAgentChannelValue) 选中当前项。
// 该值不在已配置列表中时补一项，避免编辑旧角色卡时被静默抹掉。
// 「详情接口」与「/api/config」返回顺序不固定，两处都调用本函数以覆盖竞态。
function syncAgentChannelSelect() {
    const sel = document.getElementById('agent-md-model-channel');
    if (!sel) return;
    Array.from(sel.options).forEach(function (o) {
        if (o.getAttribute && o.getAttribute('data-custom') === '1') o.remove();
    });
    const v = (markdownAgentChannelValue || '').trim();
    if (v && !Array.from(sel.options).some(function (o) { return o.value === v; })) {
        const opt = document.createElement('option');
        opt.value = v;
        opt.textContent = v + ' ' + _agentsT('agentsPage.channelCustomOption');
        opt.setAttribute('data-custom', '1');
        sel.appendChild(opt);
    }
    sel.value = v || '';
}

function bindAgentsMdListDelegation() {
    const listEl = document.getElementById('agents-md-list');
    if (!listEl || listEl.dataset.agentsClickBound === '1') return;
    listEl.dataset.agentsClickBound = '1';
    listEl.addEventListener('click', function (e) {
        var t = e.target;
        if (!t || !t.closest) return;
        var editBtn = t.closest('[data-action="edit-agent-md"]');
        var delBtn = t.closest('[data-action="delete-agent-md"]');
        var toggleBtn = t.closest('[data-action="toggle-agent-md"]');
        if (toggleBtn) {
            var tf = toggleBtn.getAttribute('data-agent-file');
            var want = toggleBtn.getAttribute('data-enable') === '1';
            if (tf) {
                try { toggleMarkdownAgent(decodeURIComponent(tf), want); } catch (errT) { console.warn(errT); }
            }
            return;
        }
        if (editBtn) {
            var f = editBtn.getAttribute('data-agent-file');
            if (f) {
                try { editMarkdownAgent(decodeURIComponent(f)); } catch (err) { console.warn(err); }
            }
            return;
        }
        if (delBtn) {
            var f2 = delBtn.getAttribute('data-agent-file');
            if (f2) {
                try { deleteMarkdownAgent(decodeURIComponent(f2)); } catch (err2) { console.warn(err2); }
            }
        }
    });
}

async function toggleMarkdownAgent(filename, enabled) {
    if (typeof requirePermission === 'function' && !requirePermission('agents:write')) return;
    try {
        const r = await apiFetch('/api/multi-agent/markdown-agents/' + encodeURIComponent(filename) + '/enabled', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ enabled: !!enabled })
        });
        const data = await r.json().catch(function () { return {}; });
        if (!r.ok) throw new Error(data.error || r.statusText);
        showNotification(enabled ? _agentsT('agentsPage.enabledToast') : _agentsT('agentsPage.disabledToast'), 'success');
        loadMarkdownAgents();
    } catch (e) {
        console.error(e);
        showNotification(_agentsT('agentsPage.toggleFailed') + ': ' + e.message, 'error');
    }
}

async function loadMarkdownAgents() {
    const listEl = document.getElementById('agents-md-list');
    const dirEl = document.getElementById('agents-md-dir');
    if (!listEl) return;
    bindAgentsMdListDelegation();
    loadAIChannelOptions();
    listEl.innerHTML = '<div class="loading-spinner">' + _agentsT('agentsPage.loading') + '</div>';
    try {
        const r = await apiFetch('/api/multi-agent/markdown-agents');
        const data = await r.json();
        if (!r.ok) {
            throw new Error(data.error || r.statusText);
        }
        if (dirEl) {
            const d = data.dir || '';
            dirEl.textContent = d ? (_agentsT('agentsPage.dirLabel') + ': ' + d) : '';
        }
        const agents = data.agents || [];
        if (agents.length === 0) {
            listEl.innerHTML = '<div class="empty-state">' + _agentsT('agentsPage.empty') + '</div>';
            return;
        }
        agents.sort(function (x, y) {
            var ox = x.is_orchestrator ? 1 : 0;
            var oy = y.is_orchestrator ? 1 : 0;
            return oy - ox;
        });
        // ListMarkdownAgents 不返回 model_channel，逐条取详情用于展示当前绑定模型。
        // 单条失败不影响列表渲染，降级显示为「默认」。
        const channelByFile = {};
        await Promise.all(agents.map(async function (a) {
            if (!a.filename) return;
            try {
                const dr = await apiFetch('/api/multi-agent/markdown-agents/' + encodeURIComponent(a.filename));
                if (!dr.ok) return;
                const d = await dr.json();
                channelByFile[a.filename] = d.model_channel || '';
            } catch (e) {
                console.warn('load agent channel:', e);
            }
        }));
        listEl.innerHTML = agents.map(function (a) {
            const rawFn = a.filename || '';
            const fn = escapeHtml(rawFn);
            const id = escapeHtml(a.id || '');
            const name = escapeHtml(a.name || '');
            const desc = escapeHtml(a.description || _agentsT('agentsPage.noDesc'));
            const chId = channelByFile[rawFn] || '';
            const chText = chId ? escapeHtml(chId) : escapeHtml(_agentsT('agentsPage.channelDefault'));
            const orch = !!a.is_orchestrator;
            const badgeLabel = orch ? _agentsT('agentsPage.badgeOrchestrator') : _agentsT('agentsPage.badgeSub');
            const badgeClass = orch ? 'agent-role-badge agent-role-badge--orchestrator' : 'agent-role-badge agent-role-badge--sub';
            const isEnabled = a.enabled !== false;
            const isAggressive = !!a.aggressive;
            const stateBadge = orch ? '' : (isAggressive
                ? '<span class="agent-role-badge agent-role-badge--aggressive">' + escapeHtml(_agentsT('agentsPage.stateAggressive')) + '</span>'
                : '<span class="agent-role-badge ' + (isEnabled ? 'agent-role-badge--enabled' : 'agent-role-badge--disabled') + '">' +
                  escapeHtml(isEnabled ? _agentsT('agentsPage.stateEnabled') : _agentsT('agentsPage.stateDisabled')) + '</span>');
            const toggleBtn = orch ? '' :
                '<button type="button" class="btn-secondary btn-small" data-action="toggle-agent-md" data-agent-file="' + encodeURIComponent(rawFn) + '" data-enable="' + (isEnabled ? '0' : '1') + '">' +
                escapeHtml(isEnabled ? _agentsT('agentsPage.disable') : _agentsT('agentsPage.enable')) + '</button>';
            return (
                '<div class="skill-card">' +
                '<div class="skill-card-header">' +
                '<h3 class="skill-card-title">' + name + '<span class="' + badgeClass + '">' + escapeHtml(badgeLabel) + '</span>' + stateBadge + '</h3>' +
                '<div class="skill-card-description"><code>' + fn + '</code> · id: <code>' + id + '</code><br>' + desc +
                '<br><span class="agent-channel-hint">' + escapeHtml(_agentsT('agentsPage.channelLabel')) + ': <code>' + chText + '</code></span></div>' +
                '</div>' +
                '<div class="skill-card-actions">' +
                toggleBtn +
                '<button type="button" class="btn-secondary btn-small" data-action="edit-agent-md" data-agent-file="' + encodeURIComponent(rawFn) + '">' + escapeHtml(_agentsT('common.edit')) + '</button>' +
                '<button type="button" class="btn-secondary btn-small btn-danger" data-action="delete-agent-md" data-agent-file="' + encodeURIComponent(rawFn) + '">' + escapeHtml(_agentsT('common.delete')) + '</button>' +
                '</div></div>'
            );
        }).join('');
    } catch (e) {
        console.error(e);
        listEl.innerHTML = '<div class="empty-state">' + escapeHtml(e.message || String(e)) + '</div>';
        showNotification(_agentsT('agentsPage.loadFailed') + ': ' + e.message, 'error');
    }
}

function showAddMarkdownAgentModal() {
    if (typeof requirePermission === 'function' && !requirePermission('agents:write')) return;
    markdownAgentsEditingFilename = null;
    markdownAgentsEditingIsOrchestrator = false;
    const modal = document.getElementById('agent-md-modal');
    const title = document.getElementById('agent-md-modal-title');
    const row = document.getElementById('agent-md-filename-row');
    if (title) title.textContent = _agentsT('agentsPage.createTitle');
    if (row) row.style.display = '';
    document.getElementById('agent-md-filename-current').value = '';
    document.getElementById('agent-md-filename').value = '';
    document.getElementById('agent-md-filename').disabled = false;
    var roleEl = document.getElementById('agent-md-role');
    if (roleEl) roleEl.value = 'sub';
    markdownAgentOrchRawChannel = '';
    bindAgentRoleVisibility();
    applyAgentChannelVisibility(false);
    document.getElementById('agent-md-id').value = '';
    document.getElementById('agent-md-name').value = '';
    document.getElementById('agent-md-description').value = '';
    document.getElementById('agent-md-tools').value = '';
    document.getElementById('agent-md-bind-role').value = '';
    document.getElementById('agent-md-max-iter').value = '0';
    markdownAgentChannelValue = '';
    document.getElementById('agent-md-instruction').value = '';
    syncAgentChannelSelect();
    loadAIChannelOptions();
    openAppModal('agent-md-modal');
}

async function editMarkdownAgent(filename) {
    if (!filename) return;
    const title = document.getElementById('agent-md-modal-title');
    const row = document.getElementById('agent-md-filename-row');
    markdownAgentsEditingFilename = null;
    markdownAgentsEditingIsOrchestrator = false;
    if (title) title.textContent = _agentsT('agentsPage.editTitle');
    if (row) row.style.display = 'none';
    document.getElementById('agent-md-instruction').value = '';
    markdownAgentOrchRawChannel = '';
    applyAgentChannelVisibility(false);   // 先按非主代理态初始化提示条，详情到手后再按 is_orchestrator 显隐
    loadAIChannelOptions();
    openAppModal('agent-md-modal', { focus: false });
    try {
        const r = await apiFetch('/api/multi-agent/markdown-agents/' + encodeURIComponent(filename));
        const data = await r.json();
        if (!r.ok) throw new Error(data.error || r.statusText);
        markdownAgentsEditingFilename = data.filename || filename;
        markdownAgentsEditingIsOrchestrator = !!data.is_orchestrator;
        // 详情 GET 现已返回 model_channel；若旧版服务或异常响应未带该字段，则从 raw 还原磁盘原值，
        // 既用于下拉选中态，也用于保存兜底，避免「打开→保存」把已有值抹成空。
        markdownAgentOrchRawChannel = '';
        if (data.is_orchestrator && typeof data.raw === 'string') {
            const mm = data.raw.match(/^model_channel:\s*["']?([^"'\r\n]+?)["']?\s*$/m);
            if (mm) markdownAgentOrchRawChannel = mm[1].trim();
        }
        // 详情已在手：立即记录当前绑定值并回填下拉，不依赖 deferModalContent 的双 rAF。
        // 双 rAF 在后台标签页会被节流，且回调内任何异常都会被下方 catch 静默吞掉；
        // 只要这一步没执行，再次打开编辑就会错误地显示「留空 = 跟随默认模型」。
        markdownAgentChannelValue = data.model_channel || markdownAgentOrchRawChannel || '';
        bindAgentRoleVisibility();
        applyAgentChannelVisibility(!!data.is_orchestrator);
        syncAgentChannelSelect();
        deferModalContent(function () {
            document.getElementById('agent-md-filename-current').value = data.filename || filename;
            document.getElementById('agent-md-filename').value = data.filename || filename;
            document.getElementById('agent-md-filename').disabled = true;
            var roleEl2 = document.getElementById('agent-md-role');
            if (roleEl2) roleEl2.value = data.is_orchestrator ? 'orchestrator' : 'sub';
            applyAgentChannelVisibility();   // role 已赋值，按其值再同步一次显隐
            document.getElementById('agent-md-id').value = data.id || '';
            document.getElementById('agent-md-name').value = data.name || '';
            document.getElementById('agent-md-description').value = data.description || '';
            document.getElementById('agent-md-tools').value = Array.isArray(data.tools) ? data.tools.join(', ') : '';
            document.getElementById('agent-md-bind-role').value = data.bind_role || '';
            document.getElementById('agent-md-max-iter').value = String(data.max_iterations != null ? data.max_iterations : 0);
            // defer 期间 loadAIChannelOptions() 可能已重建 options，再同步一次确保选中态不被冲掉
            syncAgentChannelSelect();
            document.getElementById('agent-md-instruction').value = data.instruction || '';
            document.getElementById('agent-md-name')?.focus();
        });
    } catch (e) {
        console.error('editMarkdownAgent:', e);
        closeMarkdownAgentModal();
        showNotification(_agentsT('agentsPage.loadOneFailed') + ': ' + e.message, 'error');
    }
}

function closeMarkdownAgentModal() {
    closeAppModal('agent-md-modal');
    markdownAgentsEditingFilename = null;
    markdownAgentsEditingIsOrchestrator = false;
}

function parseToolsInput(s) {
    if (!s || !String(s).trim()) return [];
    return String(s).split(/[,;|]/).map(function (x) { return x.trim(); }).filter(Boolean);
}

async function saveMarkdownAgent() {
    if (typeof requirePermission === 'function' && !requirePermission('agents:write')) return;
    const name = document.getElementById('agent-md-name').value.trim();
    if (!name) {
        showNotification(_agentsT('agentsPage.nameRequired'), 'error');
        return;
    }
    const roleSel = document.getElementById('agent-md-role');
    const roleVal = roleSel ? roleSel.value : 'sub';
    const fnDraft = (document.getElementById('agent-md-filename') && document.getElementById('agent-md-filename').value.trim().toLowerCase()) || '';
    const isOrchestratorAgent = markdownAgentsEditingIsOrchestrator ||
        roleVal === 'orchestrator' ||
        fnDraft === 'orchestrator.md';
    const instruction = document.getElementById('agent-md-instruction').value.trim();
    if (!isOrchestratorAgent && !instruction) {
        showNotification(_agentsT('agentsPage.instructionRequired'), 'error');
        return;
    }
    const chEl = document.getElementById('agent-md-model-channel');
    let modelChannelValue = chEl ? chEl.value.trim() : '';
    // 兼容旧版服务：详情未返回 model_channel 且下拉为空时，以 raw 原值兜底，防止保存抹空磁盘已有值。
    if (markdownAgentsEditingIsOrchestrator && !modelChannelValue && markdownAgentOrchRawChannel) {
        modelChannelValue = markdownAgentOrchRawChannel;
    }
    const body = {
        id: document.getElementById('agent-md-id').value.trim(),
        name: name,
        description: document.getElementById('agent-md-description').value.trim(),
        tools: parseToolsInput(document.getElementById('agent-md-tools').value),
        instruction: instruction,
        bind_role: document.getElementById('agent-md-bind-role').value.trim(),
        max_iterations: parseInt(document.getElementById('agent-md-max-iter').value, 10) || 0,
        model_channel: modelChannelValue,
        kind: roleVal === 'orchestrator' ? 'orchestrator' : ''
    };
    const isEdit = !!markdownAgentsEditingFilename;
    let url;
    let method;
    if (isEdit) {
        url = '/api/multi-agent/markdown-agents/' + encodeURIComponent(markdownAgentsEditingFilename);
        method = 'PUT';
    } else {
        url = '/api/multi-agent/markdown-agents';
        method = 'POST';
        const fn = document.getElementById('agent-md-filename').value.trim();
        if (fn && !/^[a-zA-Z0-9][a-zA-Z0-9_.-]*\.md$/.test(fn)) {
            showNotification(_agentsT('agentsPage.filenameInvalid'), 'error');
            return;
        }
        body.filename = fn;
    }
    try {
        const r = await apiFetch(url, {
            method: method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body)
        });
        const data = await r.json().catch(function () { return {}; });
        if (!r.ok) throw new Error(data.error || r.statusText);
        showNotification(isEdit ? _agentsT('agentsPage.saveOk') : _agentsT('agentsPage.createOk'), 'success');
        closeMarkdownAgentModal();
        await loadMarkdownAgents();
    } catch (e) {
        showNotification(_agentsT('agentsPage.saveFailed') + ': ' + e.message, 'error');
    }
}

async function deleteMarkdownAgent(filename) {
    if (!filename) return;
    if (!confirm(_agentsT('agentsPage.deleteConfirm', { name: filename }))) return;
    try {
        const r = await apiFetch('/api/multi-agent/markdown-agents/' + encodeURIComponent(filename), { method: 'DELETE' });
        const data = await r.json().catch(function () { return {}; });
        if (!r.ok) throw new Error(data.error || r.statusText);
        showNotification(_agentsT('agentsPage.deleteOk'), 'success');
        await loadMarkdownAgents();
    } catch (e) {
        showNotification(_agentsT('agentsPage.deleteFailed') + ': ' + e.message, 'error');
    }
}
