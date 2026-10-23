/* app.js — Research Portal v2 */

// ── Sidebar toggle (mobile) ──────────────────────────────────
function initSidebar() {
    const sidebar = document.getElementById('sidebar');
    const overlay = document.getElementById('sidebarOverlay');
    const toggle = document.getElementById('sidebarToggle');
    const close = document.getElementById('sidebarClose');
    if (!sidebar) return;
    const open = () => { sidebar.classList.add('open'); overlay.classList.add('show'); document.body.style.overflow = 'hidden'; };
    const shut = () => { sidebar.classList.remove('open'); overlay.classList.remove('show'); document.body.style.overflow = ''; };
    toggle && toggle.addEventListener('click', open);
    close && close.addEventListener('click', shut);
    overlay && overlay.addEventListener('click', shut);
}

// ── Markdown preview ─────────────────────────────────────────
function initMarkdownPreview(editorId, previewId, toggleId, panelId) {
    const editor = document.getElementById(editorId);
    const preview = document.getElementById(previewId);
    const toggleBtn = document.getElementById(toggleId);
    const panel = document.getElementById(panelId);
    if (!editor || !preview) return;

    function render() {
        if (typeof marked !== 'undefined') preview.innerHTML = marked.parse(editor.value || '');
    }
    render();
    editor.addEventListener('input', render);

    if (toggleBtn && panel) {
        toggleBtn.addEventListener('click', () => {
            const hidden = panel.style.display === 'none';
            panel.style.display = hidden ? '' : 'none';
            toggleBtn.textContent = hidden ? 'Hide' : 'Show';
        });
    }
}

// ── Editor toolbar ────────────────────────────────────────────
function initEditorToolbar(editorId) {
    const editor = document.getElementById(editorId);
    if (!editor) return;
    document.querySelectorAll('[data-md]').forEach(btn => {
        btn.addEventListener('click', () => insertFormat(editor, btn.dataset.md));
    });
}

function insertFormat(editor, action) {
    const start = editor.selectionStart;
    const end = editor.selectionEnd;
    const sel = editor.value.substring(start, end);
    let before = '', after = '', placeholder = '';

    switch (action) {
        case 'bold': before = '**'; after = '**'; placeholder = 'bold text'; break;
        case 'italic': before = '_'; after = '_'; placeholder = 'italic text'; break;
        case 'heading': before = '\n## '; after = ''; placeholder = 'Heading'; break;
        case 'link': before = '['; after = '](https://)'; placeholder = 'link text'; break;
        case 'code': before = '`'; after = '`'; placeholder = 'code'; break;
        case 'codeblock': before = '\n```\n'; after = '\n```'; placeholder = 'code here'; break;
        case 'ul': before = '\n- '; after = ''; placeholder = 'list item'; break;
        case 'ol': before = '\n1. '; after = ''; placeholder = 'list item'; break;
        case 'quote': before = '\n> '; after = ''; placeholder = 'quote'; break;
        case 'hr': before = '\n---\n'; after = ''; placeholder = ''; break;
    }

    const text = (sel || placeholder);
    const replacement = before + text + after;
    editor.value = editor.value.substring(0, start) + replacement + editor.value.substring(end);

    // restore selection on inserted text
    const ns = start + before.length;
    const ne = ns + text.length;
    editor.setSelectionRange(ns, ne);
    editor.focus();
    editor.dispatchEvent(new Event('input'));
}

// ── Delete confirmation ───────────────────────────────────────
function initDeleteConfirm() {
    document.querySelectorAll('form[data-confirm]').forEach(form => {
        form.addEventListener('submit', e => {
            if (!confirm(form.getAttribute('data-confirm') || 'Are you sure?')) e.preventDefault();
        });
    });
}

// ── Auto-dismiss success alerts ───────────────────────────────
function initAlerts() {
    document.querySelectorAll('.alert-success').forEach(el => {
        setTimeout(() => {
            el.style.transition = 'opacity .4s';
            el.style.opacity = '0';
            setTimeout(() => el.remove(), 400);
        }, 3200);
    });
}

// ── Init ──────────────────────────────────────────────────────
document.addEventListener('DOMContentLoaded', () => {
    initSidebar();
    initDeleteConfirm();
    initAlerts();
});
