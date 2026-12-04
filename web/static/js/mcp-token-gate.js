/**
 * 经验库 Token 绑定闸门（前端）
 * 与服务端 mcpTokenGate 配合：未绑定时业务请求返回 428 + code=MCP_TOKEN_REQUIRED，
 * 这里强制弹出不可关闭的绑定弹窗，完成绑定后自动重放被阻断的请求。
 * 明文 token 不写入 localStorage，只经 /api/mcp-token/* 交给服务端内存会话。
 */
(function () {
    let mcpGateOpen = false;
    let pendingRequest = null; // { url, options } 被 428 阻断的原请求

    function t(key, fallback) {
        if (typeof window !== 'undefined' && typeof window.t === 'function') {
            const v = window.t(key);
            if (v && v !== key) return v;
        }
        return fallback;
    }

    function setError(msg) {
        const box = document.getElementById('mcp-token-error');
        if (!box) return;
        box.textContent = msg || '';
        box.style.display = msg ? 'block' : 'none';
    }

    function showMCPTokenGate(state, masked) {
        mcpGateOpen = true;
        const hint = document.getElementById('mcp-token-hint');
        const applyBtn = document.getElementById('mcp-token-apply-btn');
        const bindBtn = document.getElementById('mcp-token-bind-btn');
        setError('');
        if (hint) {
            let text;
            if (state === 'self_disabled') {
                text = t('mcpTokenGate.hintSelfDisabled', '自助签发已关闭，请联系管理员代签后填写 Token。');
            } else if (state === 'expired' || state === 'revoked') {
                text = t('mcpTokenGate.hintExpired', '原 Token 已失效，请重新申请或绑定新 Token。');
            } else {
                text = t('mcpTokenGate.hint', '当前账号尚未申请经验库 Token，请一键申请或使用已有 Token。');
            }
            if (masked) text += ' ' + t('mcpTokenGate.currentMasked', '当前：{{masked}}').replace('{{masked}}', masked);
            hint.textContent = text;
        }
        if (applyBtn) {
            applyBtn.style.display = state === 'self_disabled' ? 'none' : '';
        }
        if (typeof window.openAppModal === 'function') {
            window.openAppModal('mcp-token-overlay', { focus: false });
        } else {
            const overlay = document.getElementById('mcp-token-overlay');
            if (overlay) overlay.style.display = 'flex';
        }
        setTimeout(function () {
            const input = document.getElementById('mcp-token-input');
            if (input) input.focus();
        }, 100);
    }

    function hideMCPTokenGate() {
        mcpGateOpen = false;
        if (typeof window.closeAppModal === 'function') {
            window.closeAppModal('mcp-token-overlay');
        } else {
            const overlay = document.getElementById('mcp-token-overlay');
            if (overlay) overlay.style.display = 'none';
        }
    }

    function readBody(response) {
        return response.json().catch(function () { return {}; });
    }

    async function applyToken() {
        const btn = document.getElementById('mcp-token-apply-btn');
        if (btn) btn.disabled = true;
        setError('');
        try {
            const response = await fetch('/api/mcp-token/apply', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
            });
            const data = await readBody(response);
            if (!response.ok) {
                setError(data.error || t('mcpTokenGate.applyFailed', '申请失败，请稍后重试'));
                return;
            }
            await onBound(data.masked);
        } catch (e) {
            setError(t('mcpTokenGate.networkFailed', '网络错误，请稍后重试'));
        } finally {
            if (btn) btn.disabled = false;
        }
    }

    async function bindToken() {
        const input = document.getElementById('mcp-token-input');
        const btn = document.getElementById('mcp-token-bind-btn');
        const token = input ? input.value.trim() : '';
        if (!token) {
            setError(t('mcpTokenGate.enterToken', '请输入 Token'));
            return;
        }
        if (btn) btn.disabled = true;
        setError('');
        try {
            const response = await fetch('/api/mcp-token/bind', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ token: token }),
            });
            const data = await readBody(response);
            if (!response.ok) {
                setError(data.error || t('mcpTokenGate.bindFailed', '绑定失败，请检查 Token 是否正确'));
                return;
            }
            if (input) input.value = '';
            await onBound(data.masked);
        } catch (e) {
            setError(t('mcpTokenGate.networkFailed', '网络错误，请稍后重试'));
        } finally {
            if (btn) btn.disabled = false;
        }
    }

    async function onBound(masked) {
        hideMCPTokenGate();
        if (typeof showNotification === 'function') {
            showNotification(t('mcpTokenGate.boundOk', '经验库 Token 已绑定'), 'success');
        }
        // 优先整体刷新应用数据（登录时可能有多个请求被 428 拦截）；否则重放单个原请求
        const req = pendingRequest;
        pendingRequest = null;
        if (typeof window.refreshAppData === 'function') {
            try {
                await window.refreshAppData();
            } catch (e) {
                console.warn('绑定后刷新数据失败', e);
            }
        } else if (req) {
            try {
                await fetch(req.url, req.options);
            } catch (e) {
                console.warn('重放被阻断请求失败', e);
            }
        }
    }

    /** 由 apiFetch 在收到 428 时调用；返回 true 表示已拦截。不消费 body。 */
    function handleMCPTokenRequired(response, url, options) {
        const headers = response.headers;
        if (!headers || headers.get('X-EMPSec-Code') !== 'MCP_TOKEN_REQUIRED') return false;
        const state = headers.get('X-EMPSec-Token-State') || 'none';
        const masked = headers.get('X-EMPSec-Token-Masked') || '';
        pendingRequest = { url: url, options: options };
        showMCPTokenGate(state, masked);
        return true;
    }

    /** 异步版：从 body 读取 code/state/masked 后弹窗。 */
    async function handleMCPTokenRequiredAsync(response, url, options) {
        const data = await readBody(response);
        if (data.code !== 'MCP_TOKEN_REQUIRED') return false;
        pendingRequest = { url: url, options: options };
        showMCPTokenGate(data.state, data.masked);
        return true;
    }

    // 供 auth.js 在登录/validate 后根据 mcp_state 主动弹窗
    function maybeShowFromState(mcpState) {
        if (!mcpState) return false;
        const state = mcpState.state || 'none';
        const authSource = window.__empsecAuthSource || '';
        // 仅主站账号需要绑定；本地 admin 不强制
        if (authSource && authSource !== 'mainsite') return false;
        if (state === 'active') return false;
        showMCPTokenGate(state, mcpState.masked || '');
        return true;
    }

    function setup() {
        const applyBtn = document.getElementById('mcp-token-apply-btn');
        const bindBtn = document.getElementById('mcp-token-bind-btn');
        const logoutBtn = document.getElementById('mcp-token-logout-btn');
        if (applyBtn) applyBtn.addEventListener('click', applyToken);
        if (bindBtn) bindBtn.addEventListener('click', bindToken);
        if (logoutBtn) logoutBtn.addEventListener('click', function () {
            hideMCPTokenGate();
            if (typeof window.logout === 'function') window.logout();
        });
    }

    window.handleMCPTokenRequiredAsync = handleMCPTokenRequiredAsync;
    window.handleMCPTokenRequired = handleMCPTokenRequired;
    window.maybeShowMCPTokenGate = maybeShowFromState;
    window.showMCPTokenGate = showMCPTokenGate;
    window.hideMCPTokenGate = hideMCPTokenGate;
    window.mcpTokenGateIsOpen = function () { return mcpGateOpen; };
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', setup);
    } else {
        setup();
    }
})();
