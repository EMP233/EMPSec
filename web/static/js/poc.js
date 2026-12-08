/**
 * 本地 POC 库检索（只读，可选）。
 * 后端：/api/poc/stats、/api/poc/search、/api/poc/:id
 * 库未启用时面板显示「未启用」，不影响其它功能。
 */
(function () {
    'use strict';

    var pocState = { loaded: false, enabled: false, items: [], total: 0, current: null };

    function el(id) { return document.getElementById(id); }

    function esc(v) {
        return String(v == null ? '' : v)
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#39;');
    }

    function severityClass(sev) {
        var s = String(sev || '').toLowerCase();
        if (s === 'critical') return 'poc-sev-critical';
        if (s === 'high') return 'poc-sev-high';
        if (s === 'medium') return 'poc-sev-medium';
        if (s === 'low') return 'poc-sev-low';
        return 'poc-sev-info';
    }

    async function pocFetch(url) {
        if (typeof apiFetch === 'function') return apiFetch(url);
        return fetch(url, { credentials: 'same-origin' });
    }

    async function initPOCLibraryPanel() {
        var meta = el('poc-kb-meta');
        if (!meta) return;
        if (pocState.loaded) {
            renderMeta();
            return;
        }
        try {
            var res = await pocFetch('/api/poc/stats');
            if (!res.ok) throw new Error('stats failed');
            var data = await res.json();
            pocState.loaded = true;
            pocState.enabled = !!data.enabled;
            pocState.total = data.total || 0;
            pocState.stats = data;
            renderMeta();
            if (pocState.enabled && !pocState.items.length) {
                await searchPOCLibrary();
            }
        } catch (e) {
            meta.textContent = '本地 POC 库不可用';
        }
    }

    function renderMeta() {
        var meta = el('poc-kb-meta');
        if (!meta) return;
        if (!pocState.enabled) {
            meta.textContent = '未启用（未找到 data/knowledge/poc.db）';
            return;
        }
        var verified = pocState.stats && pocState.stats.verified ? pocState.stats.verified : 0;
        meta.textContent = '共 ' + pocState.total + ' 条，已验证 ' + verified + ' 条';
    }

    async function searchPOCLibrary() {
        var input = el('poc-kb-search');
        var box = el('poc-kb-results');
        if (!box) return;
        var q = input ? input.value.trim() : '';
        box.innerHTML = '<div class="poc-kb-empty">检索中…</div>';
        try {
            var url = '/api/poc/search?limit=30&q=' + encodeURIComponent(q);
            var res = await pocFetch(url);
            if (!res.ok) throw new Error('search failed');
            var data = await res.json();
            if (!data.enabled) {
                box.innerHTML = '<div class="poc-kb-empty">本地 POC 库未启用。</div>';
                return;
            }
            pocState.items = data.items || [];
            pocState.total = data.total || 0;
            renderResults(q);
        } catch (e) {
            box.innerHTML = '<div class="poc-kb-empty poc-kb-error">检索失败</div>';
        }
    }

    function renderResults(q) {
        var box = el('poc-kb-results');
        if (!box) return;
        if (!pocState.items.length) {
            box.innerHTML = '<div class="poc-kb-empty">没有匹配结果' + (q ? '：' + esc(q) : '') + '</div>';
            return;
        }
        var head = '<div class="poc-kb-summary">命中 ' + pocState.total + ' 条，显示前 ' + pocState.items.length + ' 条</div>';
        var rows = pocState.items.map(function (it) {
            var tags = [];
            if (it.category) tags.push('<span class="poc-kb-tag">' + esc(it.category) + '</span>');
            if (it.kind) tags.push('<span class="poc-kb-tag">' + esc(it.kind) + '</span>');
            if (it.cve) tags.push('<span class="poc-kb-tag poc-kb-tag-cve">' + esc(it.cve) + '</span>');
            if (it.verified) tags.push('<span class="poc-kb-tag poc-kb-tag-verified">已验</span>');
            return '<div class="poc-kb-item" data-id="' + esc(it.id) + '">' +
                '<div class="poc-kb-item-head">' +
                '<button type="button" class="poc-kb-item-title" onclick="togglePOCDetail(' + Number(it.id) + ')">' + esc(it.title) + '</button>' +
                (it.severity ? '<span class="poc-sev ' + severityClass(it.severity) + '">' + esc(it.severity) + '</span>' : '') +
                '</div>' +
                '<div class="poc-kb-item-meta">' +
                (it.component ? '<span>' + esc(it.component) + '</span>' : '') +
                tags.join('') +
                '</div>' +
                '<div class="poc-kb-detail" id="poc-detail-' + Number(it.id) + '" hidden></div>' +
                '</div>';
        }).join('');
        box.innerHTML = head + rows;
    }

    async function togglePOCDetail(id) {
        var holder = el('poc-detail-' + id);
        if (!holder) return;
        if (!holder.hidden) {
            holder.hidden = true;
            return;
        }
        holder.hidden = false;
        if (holder.dataset.loaded === '1') return;
        holder.innerHTML = '<div class="poc-kb-empty">加载正文…</div>';
        try {
            var res = await pocFetch('/api/poc/' + encodeURIComponent(id));
            if (!res.ok) throw new Error('detail failed');
            var data = await res.json();
            var item = data.item || {};
            var parts = [];
            if (item.description) parts.push('<div class="poc-kb-block"><div class="poc-kb-block-title">描述</div><div>' + esc(item.description) + '</div></div>');
            if (item.usage) parts.push('<div class="poc-kb-block"><div class="poc-kb-block-title">用法</div><pre>' + esc(item.usage) + '</pre></div>');
            if (item.content) parts.push('<div class="poc-kb-block"><div class="poc-kb-block-title">正文' + (item.content_truncated ? '（已截断）' : '') + '</div><pre>' + esc(item.content) + '</pre></div>');
            if (item.verified_note) parts.push('<div class="poc-kb-block"><div class="poc-kb-block-title">验证证据</div><div>' + esc(item.verified_note) + '</div></div>');
            if (item.source_url) parts.push('<div class="poc-kb-block"><div class="poc-kb-block-title">来源</div><div><a href="' + esc(item.source_url) + '" target="_blank" rel="noopener noreferrer">' + esc(item.source_url) + '</a></div></div>');
            holder.innerHTML = parts.length ? parts.join('') : '<div class="poc-kb-empty">该条目没有正文内容（可能仅登记了文件路径）</div>';
            holder.dataset.loaded = '1';
        } catch (e) {
            holder.innerHTML = '<div class="poc-kb-empty poc-kb-error">加载失败</div>';
        }
    }

    window.initPOCLibraryPanel = initPOCLibraryPanel;
    window.searchPOCLibrary = searchPOCLibrary;
    window.togglePOCDetail = togglePOCDetail;

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function () {
            if (el('poc-kb-panel')) initPOCLibraryPanel();
        });
    } else if (el('poc-kb-panel')) {
        initPOCLibraryPanel();
    }
})();
