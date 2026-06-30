const tableWrap = document.getElementById('file-table-wrap');
requestAnimationFrame(() => tableWrap?.classList.add('ready'));
const badgeCycleMs = 2000;
const syncNewBadge = (badge) => {
  badge.style.animationDelay = '-' + ((performance.now() % badgeCycleMs) / 1000).toFixed(3) + 's';
};
document.querySelectorAll('.new-badge').forEach(syncNewBadge);
const openModal = (modal) => {
  const scrollbarWidth = window.innerWidth - document.documentElement.clientWidth;
  document.body.style.setProperty('--scrollbar-compensation', Math.max(0, scrollbarWidth) + 'px');
  document.body.classList.add('modal-lock');
  modal.classList.remove('closing');
  modal.classList.add('open');
  modal.setAttribute('aria-hidden', 'false');
};
const closeModal = (modal) => {
  modal.classList.add('closing');
  modal.classList.remove('open');
  modal.setAttribute('aria-hidden', 'true');
  window.setTimeout(() => {
    modal.classList.remove('closing');
    if (!document.querySelector('.modal.open')) {
      document.body.classList.remove('modal-lock');
      document.body.style.removeProperty('--scrollbar-compensation');
    }
  }, 380);
};
const closeMenu = (menu) => {
  if (!menu || !menu.hasAttribute('open')) return;
  menu.classList.add('closing');
  window.setTimeout(() => {
    menu.removeAttribute('open');
    menu.classList.remove('closing');
  }, 340);
};
const closeOpenMenus = () => {
  document.querySelectorAll('details.menu[open]').forEach(closeMenu);
};
let toastTimer = null;
const showToast = (message) => {
  const toast = document.getElementById('inline-alert');
  if (!toast) return;
  toast.textContent = message;
  toast.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => toast.classList.remove('show'), 2400);
};
const clearNewFile = (rel) => {
  if (!rel) return;
  const body = new URLSearchParams();
  body.set('p', rel);
  fetch('/new/clear', {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'X-Requested-With': 'XMLHttpRequest' },
    body,
    keepalive: true
  }).catch(() => {});
  document.querySelectorAll('[data-file-rel="' + CSS.escape(rel) + '"]').forEach((node) => {
    const cell = node.closest('.name-cell');
    cell?.querySelectorAll('.new-badge').forEach((badge) => badge.remove());
  });
};
const addNewBadge = (rel) => {
  const node = document.querySelector('[data-file-rel="' + CSS.escape(rel) + '"]');
  const status = node?.closest('.name-cell')?.querySelector('.name-status');
  if (!status || status.querySelector('.new-badge')) return;
  const badge = document.createElement('span');
  badge.className = 'new-badge';
  badge.textContent = 'new';
  syncNewBadge(badge);
  status.prepend(badge);
};
const listHref = (rel, search, sort, dir, page, pageSize) => {
  const url = new URL('/', window.location.origin);
  if (rel) url.searchParams.set('p', rel);
  if (search) url.searchParams.set('q', search);
  if (sort && sort !== 'name') url.searchParams.set('sort', sort);
  if (dir && dir !== 'asc') url.searchParams.set('dir', dir);
  if (page && page > 1) url.searchParams.set('page', page);
  if (pageSize && pageSize !== 10) url.searchParams.set('page-size', pageSize);
  return url.pathname + url.search;
};
const escapePath = (rel) => (rel || '').split('/').filter(Boolean).map(encodeURIComponent).join('/');
const downloadHref = (rel, token, isDir) => {
  const path = escapePath(rel) + (isDir ? '.zip' : '');
  return token ? `/download-token/${encodeURIComponent(token)}/${path}` : `/download/${path}`;
};
const sortHref = (state, nextSort) => {
  const nextDir = state.Sort === nextSort && state.Dir === 'asc' ? 'desc' : 'asc';
  return listHref(state.Rel, state.Search, nextSort, nextDir, 1, state.PageSize);
};
const renderCrumbs = (state) => {
  const crumbs = document.getElementById('crumbs');
  crumbs.innerHTML = '';
  (state.Crumbs || []).forEach((crumb, index) => {
    if (index) {
      const sep = document.createElement('span');
      sep.className = 'crumb-sep';
      sep.textContent = '/';
      crumbs.appendChild(sep);
    }
    const link = document.createElement('a');
    link.href = listHref(crumb.Rel || '', '', state.Sort, state.Dir, 1, state.PageSize);
    link.dataset.localNav = '';
    link.textContent = crumb.Name;
    crumbs.appendChild(link);
  });
};
const fileTypes = [
  ['file', '文件'],
  ['exec', '可执行'],
  ['archive', '压缩包'],
  ['image', '图片'],
  ['sheet', '表格'],
  ['doc', '文档'],
  ['bash', 'Bash'],
  ['markdown', 'Markdown'],
  ['log', '日志'],
  ['json', 'JSON'],
  ['yaml', 'YAML'],
  ['python', 'Python'],
  ['go', 'Go']
];
const splitNameMiddle = (value) => {
  const chars = Array.from(value || '');
  if (chars.length <= 18) return [value || '', ''];
  const dot = value.lastIndexOf('.');
  if (dot > 0) {
    const ext = value.slice(dot);
    if (Array.from(ext).length <= 10 && chars.length > Array.from(ext).length + 8) {
      return [value.slice(0, dot), ext];
    }
  }
  const keep = Math.min(8, chars.length);
  return [chars.slice(0, chars.length - keep).join(''), chars.slice(chars.length - keep).join('')];
};
const nameTextHTML = (name, rel, isDir) => {
  const [start, end] = splitNameMiddle(name);
  return `<span class="name-text" data-file-rel="${escapeHTML(rel)}"><span class="name-start">${escapeHTML(start)}</span><span class="name-end">${escapeHTML(end)}${isDir ? '/' : ''}</span></span>`;
};
const entryRowHTML = (entry, state) => {
  const name = escapeHTML(entry.Name || '');
  const rel = entry.Rel || '';
  const isDir = entry.IsDir || entry.isDir;
  const kind = escapeHTML(entry.Kind || entry.kind || 'file');
  const label = escapeHTML(entry.Label || entry.label || '文件');
  const token = entry.DownloadToken || entry.downloadToken || '';
  const href = isDir ? listHref(rel, state.Search, state.Sort, state.Dir, 1, state.PageSize) : '#';
  const attrs = isDir ? 'data-local-nav' : `data-preview-path="${escapeHTML(rel)}" data-preview-name="${name}"`;
  const hidden = entry.Hidden || entry.hidden;
  const eyeIcon = hidden
    ? '<path d="m2 2 20 20"></path><path d="M10.6 10.6A2 2 0 0 0 13.4 13.4"></path><path d="M7.5 7.6C4 9.4 2 12 2 12s3.5 7 10 7c1.5 0 2.8-.4 4-1"></path><path d="M14.5 5.3C20 6.3 22 12 22 12s-.8 1.7-2.4 3.3"></path>'
    : '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z"></path><circle cx="12" cy="12" r="3"></circle>';
  const typeControl = !state.Admin || isDir
    ? `<span class="type-badge type-${kind}">${label}</span>`
    : `<button class="type-badge type-${kind}" type="button" data-type-path="${escapeHTML(rel)}" data-type-kind="${kind}">${label}</button>`;
  const downloadUrl = downloadHref(rel, token, isDir);
  const authDownloadUrl = downloadHref(rel, '', isDir);
  const nameTools = `<span class="name-status">${entry.IsNew || entry.isNew ? '<span class="new-badge">new</span>' : ''}${!state.Admin ? '' : `<span class="name-tools ${hidden ? 'has-hidden' : ''}">
      <button class="mini-button ${hidden ? '' : 'is-on'}" type="button" title="${hidden ? '隐藏' : '可见'}" aria-label="${hidden ? '隐藏' : '可见'}${name}" data-eye-toggle data-visible="${hidden ? '0' : '1'}" data-hidden-path="${escapeHTML(rel)}"><svg data-eye-icon viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">${eyeIcon}</svg></button>
    </span>`}</span>`;
  const rowActions = `<span class="row-inline-actions">
      <a class="row-icon-button" href="${escapeHTML(downloadUrl)}" title="下载${isDir ? ' zip' : ''}" aria-label="下载${name}" ${isDir ? 'data-dir-download="1"' : ''}><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 3v12"></path><path d="m7 10 5 5 5-5"></path><path d="M5 21h14"></path></svg></a>
      <button class="row-icon-button" type="button" title="复制链接" aria-label="复制链接${name}" data-copy-token-url="${escapeHTML(downloadUrl)}" data-copy-auth-url="${escapeHTML(authDownloadUrl)}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.1 0l2-2a5 5 0 0 0-7.1-7.1l-1.1 1.1"></path><path d="M14 11a5 5 0 0 0-7.1 0l-2 2a5 5 0 0 0 7.1 7.1l1.1-1.1"></path></svg></button>
      ${state.Admin ? `<button class="row-icon-button" type="button" title="更多操作" aria-label="更多操作${name}" data-row-menu data-action-path="${escapeHTML(rel)}" data-action-name="${name}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="5" r="1"></circle><circle cx="12" cy="12" r="1"></circle><circle cx="12" cy="19" r="1"></circle></svg></button>` : ''}
    </span>`;
  return `<tr data-download-url="${escapeHTML(downloadUrl)}">
    <td><div class="name-cell">${typeControl}<a class="name file-kind-${kind}" href="${escapeHTML(href)}" title="${name}${isDir ? '/' : ''}" ${attrs}>${nameTextHTML(entry.Name || '', rel, isDir)}</a>${nameTools}${rowActions}</div></td>
    <td>${isDir ? '-' : formatBytes(entry.Size || entry.size || 0)}</td>
    <td>${escapeHTML(entry.ModTime || entry.modTime || '')}</td>
  </tr>`;
};
const rebindDynamicRows = () => {
  document.querySelectorAll('[data-preview-path]').forEach(bindPreviewLink);
  document.querySelectorAll('[data-delete-path]').forEach(bindDeleteButton);
  document.querySelectorAll('[data-rename-path]').forEach(bindRenameButton);
  document.querySelectorAll('[data-row-menu]').forEach(bindRowMenu);
  document.querySelectorAll('tr[data-download-url]').forEach(bindRowPrimaryAction);
  document.querySelectorAll('[data-copy-token-url]').forEach(bindCopyLinkButton);
  document.querySelectorAll('[data-eye-toggle]').forEach(bindEyeButton);
  document.querySelectorAll('[data-type-path]').forEach(bindTypeButton);
  document.querySelectorAll('a[href^="/download/"], a[href^="/download-token/"]').forEach(bindDownloadLink);
};
const renderListState = (state) => {
  renderCrumbs(state);
  document.getElementById('file-list').innerHTML = (state.Entries || []).length
    ? state.Entries.map((entry) => entryRowHTML(entry, state)).join('')
    : '<tr><td colspan="3" class="muted">当前目录为空。</td></tr>';
  document.getElementById('pager-summary').textContent = `共 ${state.Total} 项，第 ${state.Page} / ${state.TotalPages} 页`;
  document.querySelector('[data-page-link="first"]').href = listHref(state.Rel, state.Search, state.Sort, state.Dir, 1, state.PageSize);
  document.querySelector('[data-page-link="first"]').classList.toggle('disabled', state.Page <= 1);
  document.querySelector('[data-page-link="prev"]').href = listHref(state.Rel, state.Search, state.Sort, state.Dir, state.PrevPage, state.PageSize);
  document.querySelector('[data-page-link="prev"]').classList.toggle('disabled', !state.HasPrev);
  document.querySelector('[data-page-link="next"]').href = listHref(state.Rel, state.Search, state.Sort, state.Dir, state.NextPage, state.PageSize);
  document.querySelector('[data-page-link="next"]').classList.toggle('disabled', !state.HasNext);
  document.getElementById('page-size').value = String(state.PageSize);
  document.querySelector('input[name="sort"]').value = state.Sort;
  document.querySelector('input[name="dir"]').value = state.Dir;
  document.querySelectorAll('form.search-inline input[name="q"]').forEach((input) => { input.value = state.Search || ''; });
  document.querySelectorAll('form.search-inline input[name="p"], form.page-size input[name="p"]').forEach((input) => { input.value = state.Rel || ''; });
  const uploadForm = document.getElementById('upload-form');
  if (uploadForm) uploadForm.action = '/upload?dir=' + encodeURIComponent(state.Rel || '');
  const mkdirForm = document.getElementById('mkdir-form');
  if (mkdirForm) mkdirForm.action = '/mkdir?dir=' + encodeURIComponent(state.Rel || '');
  document.querySelector('[data-refresh-list]').href = listHref(state.Rel, '', state.Sort, state.Dir, 1, state.PageSize);
  document.querySelector('[data-sort-head="name"]').href = sortHref(state, 'name');
  document.querySelector('[data-sort-head="name"]').innerHTML = '名称' + (state.Sort === 'name' ? `<span>${state.Dir === 'asc' ? '↑' : '↓'}</span>` : '');
  document.querySelector('[data-sort-head="mtime"]').href = sortHref(state, 'mtime');
  document.querySelector('[data-sort-head="mtime"]').innerHTML = '修改时间' + (state.Sort === 'mtime' ? `<span>${state.Dir === 'asc' ? '↑' : '↓'}</span>` : '');
  rebindDynamicRows();
};
const loadList = async (href, push = true) => {
  const url = new URL(href, window.location.origin);
  const api = new URL('/api/list', window.location.origin);
  api.search = url.search;
  tableWrap?.classList.add('leaving');
  const response = await fetch(api.toString(), { headers: { 'X-Requested-With': 'XMLHttpRequest' } });
  if (!response.ok) throw new Error('load list failed');
  const state = await response.json();
  window.setTimeout(() => {
    renderListState(state);
    tableWrap?.classList.remove('leaving');
    tableWrap?.classList.add('ready');
    if (push) history.pushState({ href: url.pathname + url.search }, '', url.pathname + url.search);
  }, 180);
};
const escapeHTML = (value) => String(value).replace(/[&<>"']/g, (char) => ({
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;'
}[char]));
const formatBytes = (bytes) => {
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB'];
  let size = Number(bytes) || 0;
  let index = 0;
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024;
    index += 1;
  }
  return index === 0 ? Math.round(size) + ' ' + units[index] : size.toFixed(1) + ' ' + units[index];
};
let currentPreviewText = '';
let currentPreviewLanguage = 'text';
let currentPreviewRows = [];
let currentPreviewSheetData = '';
let currentPreviewSheetExt = '';
let previewHits = [];
let previewHitIndex = -1;
let monacoEditor = null;
let monacoModel = null;
let monacoTitleObserver = null;
const monacoBase = 'https://cdn.jsdelivr.net/npm/monaco-editor@0.55.1/min/vs';
const monacoReady = new Promise((resolve, reject) => {
  if (!window.require) {
    reject(new Error('monaco loader missing'));
    return;
  }
  window.MonacoEnvironment = {
    getWorkerUrl() {
      const code = `self.MonacoEnvironment={baseUrl:'${monacoBase}/'};importScripts('${monacoBase}/base/worker/workerMain.js');`;
      return 'data:text/javascript;charset=utf-8,' + encodeURIComponent(code);
    }
  };
  window.require.config({ paths: { vs: monacoBase } });
  window.require(['vs/editor/editor.main'], () => resolve(window.monaco), reject);
}).catch(() => null);
const monacoLanguage = (language) => ({
  yaml: 'yaml',
  json: 'json',
  go: 'go',
  python: 'python',
  bash: 'shell',
  toml: 'toml',
  markdown: 'markdown'
}[language] || 'plaintext');
const stripMonacoTooltips = () => {
  const editorNode = document.getElementById('preview-editor');
  if (!editorNode) return;
  editorNode.querySelectorAll('[title]').forEach((node) => node.removeAttribute('title'));
};
const watchMonacoTooltips = () => {
  const editorNode = document.getElementById('preview-editor');
  if (!editorNode || monacoTitleObserver) return;
  monacoTitleObserver = new MutationObserver(stripMonacoTooltips);
  monacoTitleObserver.observe(editorNode, { subtree: true, childList: true, attributes: true, attributeFilter: ['title'] });
  stripMonacoTooltips();
};
const tokenClass = (token, language) => {
  if (/^#/.test(token) || /^\/\//.test(token)) return 'tok-comment';
  if (/^["']/.test(token)) return 'tok-string';
  if (/^-?\d/.test(token)) return 'tok-number';
  const keywords = {
    json: /^(true|false|null)$/,
    yaml: /^(true|false|null|yes|no|on|off)$/,
    python: /^(import|from|def|class|return|if|elif|else|for|while|try|except|with|as|in|and|or|not|None|True|False|lambda|yield|async|await)$/,
    go: /^(package|import|func|return|if|else|for|range|var|const|type|struct|map|go|defer|select|case|switch|interface|nil|true|false)$/,
    bash: /^(if|then|else|elif|fi|for|while|do|done|case|esac|in|function|echo|export|local|return|exit|true|false)$/
  };
  return keywords[language]?.test(token) ? 'tok-keyword' : '';
};
const highlightLine = (line, language, searchRE) => {
  const tokenRE = /("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|\/\/.*|#.*|-?\b\d+(?:\.\d+)?\b|\b[A-Za-z_][A-Za-z0-9_]*\b)/g;
  let html = '';
  let last = 0;
  for (const match of line.matchAll(tokenRE)) {
    html += paintPlain(line.slice(last, match.index), searchRE);
    const token = match[0];
    const cls = tokenClass(token, language);
    const painted = paintPlain(token, searchRE);
    html += cls ? '<span class="' + cls + '">' + painted + '</span>' : painted;
    last = match.index + token.length;
  }
  html += paintPlain(line.slice(last), searchRE);
  return html;
};
const paintPlain = (text, searchRE) => {
  if (!searchRE || !text) return escapeHTML(text);
  return escapeHTML(text).replace(searchRE, (match) => '<mark class="preview-hit">' + match + '</mark>');
};
const syntaxHighlight = (text, language, search) => {
  const escapedSearch = search ? search.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') : '';
  const searchRE = escapedSearch ? new RegExp(escapedSearch, 'gi') : null;
  if (language === 'text' || language === 'config' || language === 'toml' || language === 'log') {
    return paintPlain(text, searchRE);
  }
  return text.split('\n').map((line) => highlightLine(line, language, searchRE)).join('\n');
};
const renderCodePreview = (text, language, search) => {
  const highlighted = syntaxHighlight(text, language, search).split('\n');
  return '<div class="code-preview">' + highlighted.map((line) =>
    `<div class="code-line"><span class="code-line-number"></span><span class="code-text">${line || '&nbsp;'}</span></div>`
  ).join('') + '</div>';
};
const inlineMarkdown = (text) => escapeHTML(text)
  .replace(/`([^`]+)`/g, '<code>$1</code>')
  .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  .replace(/\*([^*]+)\*/g, '<em>$1</em>')
  .replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>');
const renderMarkdown = (text) => {
  if (window.marked && window.DOMPurify) {
    marked.setOptions({ gfm: true, breaks: false });
    return '<div class="markdown-preview">' + DOMPurify.sanitize(marked.parse(String(text || ''))) + '</div>';
  }
  const lines = String(text || '').split('\n');
  let html = '<div class="markdown-preview">';
  let inCode = false;
  let inList = false;
  const closeList = () => {
    if (inList) {
      html += '</ul>';
      inList = false;
    }
  };
  lines.forEach((line) => {
    if (line.trim().startsWith('```')) {
      closeList();
      html += inCode ? '</code></pre>' : '<pre><code>';
      inCode = !inCode;
      return;
    }
    if (inCode) {
      html += escapeHTML(line) + '\n';
      return;
    }
    const heading = /^(#{1,3})\s+(.*)$/.exec(line);
    if (heading) {
      closeList();
      const level = heading[1].length;
      html += `<h${level}>${inlineMarkdown(heading[2])}</h${level}>`;
      return;
    }
    const bullet = /^\s*[-*]\s+(.*)$/.exec(line);
    if (bullet) {
      if (!inList) {
        html += '<ul>';
        inList = true;
      }
      html += `<li>${inlineMarkdown(bullet[1])}</li>`;
      return;
    }
    closeList();
    if (!line.trim()) {
      html += '<br>';
      return;
    }
    if (line.trim().startsWith('>')) {
      html += `<blockquote>${inlineMarkdown(line.replace(/^\s*>\s?/, ''))}</blockquote>`;
      return;
    }
    html += `<p>${inlineMarkdown(line)}</p>`;
  });
  closeList();
  if (inCode) html += '</code></pre>';
  return html + '</div>';
};
const renderSheet = (rows) => {
  if (window.XLSX && currentPreviewSheetData) {
    try {
      const workbook = XLSX.read(currentPreviewSheetData, { type: 'base64', cellDates: true });
      const tabs = workbook.SheetNames.map((name, index) => `<button class="sheet-tab ${index === 0 ? 'active' : ''}" type="button" data-sheet-index="${index}">${escapeHTML(name)}</button>`).join('');
      const tables = workbook.SheetNames.map((name, index) => {
        const data = XLSX.utils.sheet_to_json(workbook.Sheets[name], { header: 1, raw: false, defval: '' });
        return `<div class="sheet-pane ${index === 0 ? 'active' : ''}" data-sheet-pane="${index}">${sheetTableHTML(data)}</div>`;
      }).join('');
      return `<div class="sheet-workbook"><div class="sheet-tabs">${tabs}</div><div class="sheet-preview">${tables}</div></div>`;
    } catch (_) {}
  }
  const safeRows = Array.isArray(rows) && rows.length ? rows : [['空表格']];
  return '<div class="sheet-preview"><table><tbody>' + safeRows.map((row) =>
    '<tr>' + (Array.isArray(row) ? row : [row]).map((cell) => `<td title="${escapeHTML(String(cell ?? ''))}">${escapeHTML(String(cell ?? ''))}</td>`).join('') + '</tr>'
  ).join('') + '</tbody></table></div>';
};
const sheetColumnName = (index) => {
  let name = '';
  let n = index + 1;
  while (n > 0) {
    const rem = (n - 1) % 26;
    name = String.fromCharCode(65 + rem) + name;
    n = Math.floor((n - 1) / 26);
  }
  return name;
};
const sheetTableHTML = (rows) => {
  const safeRows = Array.isArray(rows) && rows.length ? rows : [['空表格']];
  const colCount = Math.max(1, ...safeRows.map((row) => Array.isArray(row) ? row.length : 1));
  const head = '<thead><tr><th class="sheet-row-head"></th>' + Array.from({ length: colCount }, (_, i) => `<th>${sheetColumnName(i)}</th>`).join('') + '</tr></thead>';
  const body = '<tbody>' + safeRows.map((row, rowIndex) => {
    const cells = Array.from({ length: colCount }, (_, colIndex) => {
      const value = Array.isArray(row) ? row[colIndex] : row;
      const text = String(value ?? '');
      return `<td title="${escapeHTML(text)}">${escapeHTML(text)}</td>`;
    }).join('');
    return `<tr><th class="sheet-row-head">${rowIndex + 1}</th>${cells}</tr>`;
  }).join('') + '</tbody>';
  return `<table>${head}${body}</table>`;
};
const bindSheetTabs = () => {
  document.querySelectorAll('.sheet-tab').forEach((tab) => {
    if (tab.dataset.boundSheetTab) return;
    tab.dataset.boundSheetTab = '1';
    tab.addEventListener('click', () => {
      const index = tab.dataset.sheetIndex || '0';
      document.querySelectorAll('.sheet-tab').forEach((item) => item.classList.toggle('active', item === tab));
      document.querySelectorAll('[data-sheet-pane]').forEach((pane) => pane.classList.toggle('active', pane.dataset.sheetPane === index));
    });
  });
};
const renderMonacoPreview = async () => {
  const monaco = await monacoReady;
  if (!monaco) return false;
  const editorNode = document.getElementById('preview-editor');
  const language = monacoLanguage(currentPreviewLanguage);
  if (monacoModel) monacoModel.dispose();
  monacoModel = monaco.editor.createModel(currentPreviewText, language);
  if (!monacoEditor) {
    monacoEditor = monaco.editor.create(editorNode, {
      model: monacoModel,
      theme: 'vs-dark',
      readOnly: true,
      automaticLayout: true,
      minimap: { enabled: false },
      fontSize: 14,
      lineHeight: 24,
      fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace',
      renderIndentGuides: true,
      guides: { indentation: true, highlightActiveIndentation: true },
      scrollBeyondLastLine: false,
      renderLineHighlight: 'line',
      overviewRulerLanes: 0,
      lineNumbersMinChars: 3,
      folding: true,
      wordWrap: 'off',
      contextmenu: false,
      hover: { enabled: false },
      find: { addExtraSpaceOnTop: false, autoFindInSelection: 'never' }
    });
  } else {
    monacoEditor.setModel(monacoModel);
  }
  watchMonacoTooltips();
  window.setTimeout(() => {
    monacoEditor?.layout();
    stripMonacoTooltips();
  }, 40);
  return true;
};
const renderPreview = async () => {
  const content = document.getElementById('preview-content');
  const body = content.closest('.preview-body');
  const shell = content.closest('.preview-shell');
  const search = document.getElementById('preview-search').value.trim();
  body?.classList.toggle('markdown-mode', currentPreviewLanguage === 'markdown');
  body?.classList.toggle('sheet-mode', currentPreviewLanguage === 'spreadsheet');
  shell?.classList.toggle('content-mode', currentPreviewLanguage === 'markdown' || currentPreviewLanguage === 'spreadsheet');
  shell?.classList.remove('editor-mode');
  if (currentPreviewLanguage === 'markdown') {
    content.innerHTML = renderMarkdown(currentPreviewText);
  } else if (currentPreviewLanguage === 'spreadsheet') {
    content.innerHTML = renderSheet(currentPreviewRows);
    bindSheetTabs();
  } else {
    if (await renderMonacoPreview()) {
      shell?.classList.add('editor-mode');
      previewHits = [];
      previewHitIndex = -1;
      return;
    }
    content.innerHTML = renderCodePreview(currentPreviewText, currentPreviewLanguage, search);
  }
  previewHits = Array.from(content.querySelectorAll('.preview-hit'));
  previewHitIndex = previewHits.length ? 0 : -1;
  if (previewHits[0]) previewHits[0].scrollIntoView({ block: 'center' });
};
const focusNextPreviewHit = () => {
  if (!previewHits.length) return;
  previewHitIndex = (previewHitIndex + 1) % previewHits.length;
  previewHits[previewHitIndex].scrollIntoView({ block: 'center' });
};
const absoluteDownloadURL = (value) => new URL(value || '', window.location.origin).toString();
const downloadRelFromHref = (href) => {
  const url = new URL(href, window.location.origin);
  if (url.pathname.startsWith('/download-token/')) {
    const parts = url.pathname.split('/').slice(3);
    return parts.map((part) => decodeURIComponent(part)).join('/');
  }
  if (url.pathname.startsWith('/download/')) {
    return url.pathname.split('/').slice(2).map((part) => decodeURIComponent(part)).join('/');
  }
  return '';
};
const copyText = async (text) => {
  if (navigator.clipboard?.writeText && window.isSecureContext) {
    await navigator.clipboard.writeText(text);
    return;
  }
  const textarea = document.createElement('textarea');
  textarea.value = text;
  textarea.setAttribute('readonly', '');
  textarea.style.position = 'fixed';
  textarea.style.top = '-1000px';
  textarea.style.left = '-1000px';
  document.body.appendChild(textarea);
  textarea.select();
  textarea.setSelectionRange(0, textarea.value.length);
  try {
    if (!document.execCommand('copy')) throw new Error('copy failed');
  } finally {
    textarea.remove();
  }
};
const bindRowPrimaryAction = (row) => {
  if (row.dataset.boundRowPrimary) return;
  row.dataset.boundRowPrimary = '1';
  row.addEventListener('click', async (event) => {
    if (event.target.closest('a, button, input, select, textarea, details, [data-type-path]')) return;
    row.querySelector('.name')?.click();
  });
};
const copyLinkMenu = document.getElementById('copy-link-menu');
let activeCopyButton = null;
let copyLinkCloseTimer = null;
let copyLinkOpenTimer = null;
const hoverOpenDelayMs = 350;
const positionFixedMenu = (menu, button, fallbackWidth, fallbackHeight) => {
  const rect = button.getBoundingClientRect();
  const gap = 6;
  const margin = 8;
  const width = menu.offsetWidth || fallbackWidth;
  const height = menu.offsetHeight || fallbackHeight;
  const left = Math.max(margin, Math.min(window.innerWidth - width - margin, rect.right - width));
  const openUp = rect.bottom + gap + height > window.innerHeight - margin && rect.top - gap - height >= margin;
  const top = openUp
    ? Math.max(margin, rect.top - gap - height)
    : Math.min(rect.bottom + gap, window.innerHeight - height - margin);
  menu.style.left = left + 'px';
  menu.style.top = top + 'px';
  menu.classList.toggle('open-up', openUp);
};
const canShowCopyLinkMenu = (button) => {
  const tokenURL = button.dataset.copyTokenUrl || '';
  const authURL = button.dataset.copyAuthUrl || '';
  return tokenURL && authURL && tokenURL !== authURL;
};
const cancelCopyLinkClose = () => {
  if (!copyLinkCloseTimer) return;
  clearTimeout(copyLinkCloseTimer);
  copyLinkCloseTimer = null;
};
const cancelCopyLinkOpen = () => {
  if (!copyLinkOpenTimer) return;
  clearTimeout(copyLinkOpenTimer);
  copyLinkOpenTimer = null;
};
const closeCopyLinkMenu = () => {
  cancelCopyLinkClose();
  copyLinkMenu.classList.remove('open', 'open-up');
  copyLinkMenu.setAttribute('aria-hidden', 'true');
  activeCopyButton?.closest('.row-inline-actions')?.classList.remove('menu-open');
  activeCopyButton?.classList.remove('open');
  activeCopyButton = null;
  if (!actionMenu.classList.contains('open')) document.body.classList.remove('row-menu-active');
};
const scheduleCopyLinkClose = () => {
  cancelCopyLinkOpen();
  cancelCopyLinkClose();
  copyLinkCloseTimer = window.setTimeout(closeCopyLinkMenu, 160);
};
const scheduleCopyLinkOpen = (button) => {
  cancelCopyLinkOpen();
  copyLinkOpenTimer = window.setTimeout(() => openCopyLinkMenu(button), hoverOpenDelayMs);
};
const openCopyLinkMenu = (button) => {
  if (!canShowCopyLinkMenu(button)) return;
  cancelCopyLinkClose();
  activeCopyButton = button;
  closeRowMenus();
  button.closest('.row-inline-actions')?.classList.add('menu-open');
  document.body.classList.add('row-menu-active');
  positionFixedMenu(copyLinkMenu, button, 152, 82);
  copyLinkMenu.classList.add('open');
  copyLinkMenu.setAttribute('aria-hidden', 'false');
  button.classList.add('open');
};
const copySingleLink = async (button) => {
  const rawURL = button.dataset.copyAuthUrl || button.dataset.copyTokenUrl || '';
  if (!rawURL) return;
  try {
    await copyText(absoluteDownloadURL(rawURL));
    showToast('已复制链接');
  } catch (_) {
    showToast('复制失败');
  }
};
const bindCopyLinkButton = (button) => {
  if (button.dataset.boundCopyLink) return;
  button.dataset.boundCopyLink = '1';
  button.addEventListener('mouseenter', () => scheduleCopyLinkOpen(button));
  button.addEventListener('focus', () => scheduleCopyLinkOpen(button));
  button.addEventListener('mouseleave', scheduleCopyLinkClose);
  button.addEventListener('blur', scheduleCopyLinkClose);
  button.addEventListener('click', async (event) => {
    event.preventDefault();
    event.stopPropagation();
    button.blur();
    if (canShowCopyLinkMenu(button)) {
      openCopyLinkMenu(button);
      return;
    }
    await copySingleLink(button);
  });
};
copyLinkMenu.addEventListener('mouseenter', cancelCopyLinkClose);
copyLinkMenu.addEventListener('mouseleave', scheduleCopyLinkClose);
copyLinkMenu.querySelectorAll('[data-copy-choice]').forEach((item) => {
  item.addEventListener('click', async (event) => {
    event.preventDefault();
    event.stopPropagation();
    if (!activeCopyButton) return;
    const choice = item.dataset.copyChoice || 'token';
    const rawURL = choice === 'auth' ? activeCopyButton.dataset.copyAuthUrl : activeCopyButton.dataset.copyTokenUrl;
    const url = absoluteDownloadURL(rawURL || '');
    closeCopyLinkMenu();
    try {
      await copyText(url);
      showToast(choice === 'auth' ? '已复制普通链接' : '已复制临时链接');
    } catch (_) {
      showToast('复制失败');
    }
  });
});
const actionMenu = document.getElementById('row-action-menu');
let activeAction = null;
let rowMenuButton = null;
let rowMenuCloseTimer = null;
let rowMenuOpenTimer = null;
const cancelRowMenuClose = () => {
  if (!rowMenuCloseTimer) return;
  clearTimeout(rowMenuCloseTimer);
  rowMenuCloseTimer = null;
};
const cancelRowMenuOpen = () => {
  if (!rowMenuOpenTimer) return;
  clearTimeout(rowMenuOpenTimer);
  rowMenuOpenTimer = null;
};
const closeRowMenus = () => {
  cancelRowMenuOpen();
  cancelRowMenuClose();
  actionMenu.classList.remove('open', 'open-up');
  actionMenu.setAttribute('aria-hidden', 'true');
  document.querySelectorAll('.row-inline-actions.menu-open').forEach((node) => node.classList.remove('menu-open'));
  rowMenuButton = null;
  if (!copyLinkMenu.classList.contains('open')) document.body.classList.remove('row-menu-active');
};
const openRowActionMenu = (button) => {
  cancelRowMenuClose();
  positionFixedMenu(actionMenu, button, 112, 82);
  actionMenu.classList.add('open');
  actionMenu.setAttribute('aria-hidden', 'false');
};
const scheduleRowMenuClose = () => {
  cancelRowMenuOpen();
  cancelRowMenuClose();
  rowMenuCloseTimer = window.setTimeout(closeRowMenus, 160);
};
const scheduleRowMenuOpen = (button) => {
  cancelRowMenuOpen();
  rowMenuOpenTimer = window.setTimeout(() => activateRowMenu(button), hoverOpenDelayMs);
};
const activateRowMenu = (button) => {
  activeAction = {
    row: button.closest('tr'),
    renamePath: button.dataset.actionPath || '',
    renameName: button.dataset.actionName || '',
    deletePath: button.dataset.actionPath || '',
    deleteName: button.dataset.actionName || ''
  };
  rowMenuButton = button;
  closeCopyLinkMenu();
  button.closest('.row-inline-actions')?.classList.add('menu-open');
  document.body.classList.add('row-menu-active');
  openRowActionMenu(button);
};
const bindRowMenu = (button) => {
  if (button.dataset.boundRowMenu) return;
  button.dataset.boundRowMenu = '1';
  button.addEventListener('mouseenter', () => scheduleRowMenuOpen(button));
  button.addEventListener('focus', () => scheduleRowMenuOpen(button));
  button.addEventListener('mouseleave', scheduleRowMenuClose);
  button.addEventListener('blur', scheduleRowMenuClose);
  button.addEventListener('click', (event) => {
    event.preventDefault();
    event.stopPropagation();
    button.blur();
    activateRowMenu(button);
  });
};
actionMenu.addEventListener('mouseenter', cancelRowMenuClose);
actionMenu.addEventListener('mouseleave', scheduleRowMenuClose);
const bindDeleteButton = (button) => {
  if (button.dataset.boundDelete) return;
  button.dataset.boundDelete = '1';
  button.addEventListener('click', () => {
    closeRowMenus();
    document.getElementById('delete-name').textContent = button.dataset.deleteName;
    document.getElementById('delete-path').value = button.dataset.deletePath;
    openModal(document.getElementById('delete-modal'));
  });
};
let typeMenu = null;
const closeTypeMenu = () => {
  if (!typeMenu) return;
  const menu = typeMenu;
  typeMenu = null;
  menu.classList.add('closing');
  window.setTimeout(() => menu.remove(), 150);
};
const renderTypeOptions = (button, query = '') => {
  const list = typeMenu?.querySelector('[data-type-options]');
  if (!list) return;
  const needle = query.trim().toLowerCase();
  list.innerHTML = fileTypes
    .filter(([kind, label]) => !needle || kind.includes(needle) || label.toLowerCase().includes(needle))
    .map(([kind, label]) => `<button class="type-option" type="button" data-kind="${kind}"><span class="type-badge type-${kind}">${label}</span><span>${label}</span></button>`)
    .join('') || '<div class="muted" style="padding:6px;">无匹配类型</div>';
  list.querySelectorAll('[data-kind]').forEach((option) => {
    option.addEventListener('click', () => setEntryType(button, option.dataset.kind || 'file'));
  });
};
const bindTypeButton = (button) => {
  if (button.dataset.boundType) return;
  button.dataset.boundType = '1';
  button.addEventListener('click', () => {
    closeTypeMenu();
    typeMenu = document.createElement('div');
    typeMenu.className = 'type-menu';
    typeMenu.innerHTML = '<input type="text" placeholder="搜索类型" autocomplete="off"><div class="type-options" data-type-options></div>';
    document.body.appendChild(typeMenu);
    renderTypeOptions(button);
    const rect = button.getBoundingClientRect();
    const gap = 12;
    const margin = 12;
    const pagerTop = document.querySelector('.pager')?.getBoundingClientRect().top || window.innerHeight;
    const lowerBound = Math.min(window.innerHeight - margin, pagerTop - gap);
    const input = typeMenu.querySelector('input');
    const options = typeMenu.querySelector('[data-type-options]');
    const menuHeight = 34 + 5 + 210 + 16;
    typeMenu.style.height = menuHeight + 'px';
    typeMenu.style.maxHeight = menuHeight + 'px';
    const belowFits = rect.bottom + gap + menuHeight <= lowerBound;
    const aboveFits = rect.top - gap - menuHeight >= margin;
    const openUp = !belowFits && aboveFits;
    typeMenu.classList.toggle('open-up', openUp);
    typeMenu.classList.toggle('open-down', !openUp);
    options.style.height = '210px';
    options.style.maxHeight = '210px';
    const fittedRect = typeMenu.getBoundingClientRect();
    const left = Math.min(Math.max(margin, rect.left), window.innerWidth - fittedRect.width - margin);
    const originX = rect.left + rect.width / 2 - left;
    typeMenu.style.left = left + 'px';
    typeMenu.style.right = '';
    typeMenu.style.top = '';
    typeMenu.style.bottom = '';
    if (openUp) {
      typeMenu.style.bottom = Math.max(margin, window.innerHeight - rect.top + gap) + 'px';
    } else {
      typeMenu.style.top = Math.min(rect.bottom + gap, lowerBound - fittedRect.height) + 'px';
    }
    typeMenu.style.setProperty('--type-origin-x', Math.max(16, Math.min(fittedRect.width - 16, originX)) + 'px');
    typeMenu.style.setProperty('--type-origin-y', openUp ? '100%' : '0');
    typeMenu.style.setProperty('--type-y-from', openUp ? '8px' : '-8px');
    let scrollTimer = null;
    options.addEventListener('scroll', () => {
      options.classList.add('scrolling');
      clearTimeout(scrollTimer);
      scrollTimer = setTimeout(() => options.classList.remove('scrolling'), 650);
    });
    input.addEventListener('input', () => renderTypeOptions(button, input.value));
    input.focus();
  });
};
const setEntryType = async (button, kind) => {
  const body = new URLSearchParams();
  body.set('p', button.dataset.typePath || '');
  body.set('kind', kind);
  try {
    const response = await fetch('/type', {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'X-Requested-With': 'XMLHttpRequest' },
      body
    });
    if (!response.ok) {
      showToast('修改类型失败');
      return;
    }
    const result = await response.json();
    const row = button.closest('tr');
    row.outerHTML = entryRowHTML(result.file || result.File, currentListState());
    closeTypeMenu();
    rebindDynamicRows();
  } catch (_) {
    showToast('修改类型失败');
  }
};
const bindEyeButton = (button) => {
  if (button.dataset.boundEye) return;
  button.dataset.boundEye = '1';
  button.addEventListener('click', async () => {
    const visible = button.dataset.visible !== '1';
    const body = new URLSearchParams();
    body.set('p', button.dataset.hiddenPath || '');
    body.set('hidden', visible ? '0' : '1');
    try {
      const response = await fetch('/hidden', {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'X-Requested-With': 'XMLHttpRequest' },
        body
      });
      if (!response.ok) {
        showToast('修改隐藏状态失败');
        return;
      }
    } catch (_) {
      showToast('修改隐藏状态失败');
      return;
    }
    button.dataset.visible = visible ? '1' : '0';
    button.classList.toggle('is-on', visible);
    const icon = button.querySelector('[data-eye-icon]');
    if (icon) {
      icon.innerHTML = visible
        ? '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z"></path><circle cx="12" cy="12" r="3"></circle>'
        : '<path d="m2 2 20 20"></path><path d="M10.6 10.6A2 2 0 0 0 13.4 13.4"></path><path d="M7.5 7.6C4 9.4 2 12 2 12s3.5 7 10 7c1.5 0 2.8-.4 4-1"></path><path d="M14.5 5.3C20 6.3 22 12 22 12s-.8 1.7-2.4 3.3"></path>';
    }
    button.title = visible ? '可见' : '隐藏';
    button.setAttribute('aria-label', visible ? '可见' : '隐藏');
    button.closest('.name-tools')?.classList.toggle('has-hidden', !visible);
    button.blur();
  });
};
const bindRenameButton = (button) => {
  if (button.dataset.boundRename) return;
  button.dataset.boundRename = '1';
  button.addEventListener('click', () => {
    closeRowMenus();
    button.blur();
    startRename(button);
  });
};
let activeRenameRow = null;
let activeRenameOriginalName = '';
const startRename = (target) => {
  const modal = document.getElementById('rename-modal');
  const input = document.getElementById('rename-name');
  activeRenameRow = target.row || target.closest?.('tr') || null;
  activeRenameOriginalName = target.renameName || target.dataset?.renameName || '';
  document.getElementById('rename-current-name').textContent = activeRenameOriginalName;
  document.getElementById('rename-path').value = target.renamePath || target.dataset?.renamePath || '';
  input.value = activeRenameOriginalName;
  input.disabled = false;
  openModal(modal);
  window.setTimeout(() => {
    input.focus();
    input.select();
  }, 80);
};
const currentListState = () => {
  const url = new URL(window.location.href);
  return {
    Rel: url.searchParams.get('p') || '',
    Search: url.searchParams.get('q') || '',
    Sort: url.searchParams.get('sort') || 'name',
    Dir: url.searchParams.get('dir') || 'asc',
    PageSize: Number(document.getElementById('page-size')?.value || 10),
    Guest: {{if .Guest}}true{{else}}false{{end}}
    ,Admin: {{if .Admin}}true{{else}}false{{end}}
  };
};
let pendingDirDownloadHref = '';
function bindDownloadLink(link) {
  if (link.dataset.boundDownload) return;
  link.dataset.boundDownload = '1';
  link.addEventListener('click', (event) => {
    link.blur();
    closeCopyLinkMenu();
    if (link.dataset.dirDownload === '1') {
      event.preventDefault();
      pendingDirDownloadHref = link.href;
      openModal(document.getElementById('download-dir-modal'));
      return;
    }
    clearNewFile(downloadRelFromHref(link.href));
  });
}
const bindPreviewLink = (link) => {
  if (link.dataset.boundPreview) return;
  link.dataset.boundPreview = '1';
  link.addEventListener('click', async (event) => {
    event.preventDefault();
    const previewModal = document.getElementById('preview-modal');
    const title = document.getElementById('preview-title');
    const meta = document.getElementById('preview-meta');
    const content = document.getElementById('preview-content');
    const search = document.getElementById('preview-search');
    title.textContent = link.dataset.previewName || '预览';
    meta.textContent = '加载中...';
    currentPreviewText = '';
    currentPreviewLanguage = 'text';
    currentPreviewRows = [];
    currentPreviewSheetData = '';
    currentPreviewSheetExt = '';
    search.value = '';
    search.classList.remove('show');
    content.textContent = '';
    content.closest('.preview-body')?.classList.remove('markdown-mode', 'sheet-mode');
    content.closest('.preview-shell')?.classList.remove('content-mode', 'editor-mode');
    try {
      const response = await fetch('/preview?p=' + encodeURIComponent(link.dataset.previewPath || ''));
      if (!response.ok) {
        clearNewFile(link.dataset.previewPath || '');
        showToast('该文件类型不支持预览');
        return;
      }
      const data = await response.json();
      title.textContent = data.name || link.dataset.previewName || '预览';
      currentPreviewLanguage = data.language || 'text';
      currentPreviewText = data.content || '';
      currentPreviewRows = Array.isArray(data.rows) ? data.rows : [];
      currentPreviewSheetData = data.data || '';
      currentPreviewSheetExt = data.ext || '';
      meta.textContent = currentPreviewLanguage + ' · ' + (data.path || '');
      openModal(previewModal);
      await renderPreview();
      clearNewFile(link.dataset.previewPath || '');
    } catch (error) {
      showToast('预览失败');
    }
  });
};
const makeUploadTask = (name) => {
  const task = document.createElement('div');
  task.className = 'upload-task';
  task.innerHTML = `
    <div class="task-icon">↑</div>
    <div>
      <div class="task-name">${escapeHTML(name)}</div>
      <div class="progress-wrap task-progress"><div class="progress-bar"></div><div class="progress-label">0%</div></div>
    </div>`;
  return task;
};
const setTasksProgress = (tasks, percent) => {
  tasks.forEach((task) => {
    const bar = task.querySelector('.progress-bar');
    const label = task.querySelector('.progress-label');
    if (bar) bar.style.width = percent + '%';
    if (label) label.textContent = percent + '%';
  });
};
const uploadTopName = (file) => {
  const raw = file.webkitRelativePath || file.name || '';
  return raw.split('/').filter(Boolean)[0] || raw;
};
const makeProgressController = (tasks) => {
  let displayed = 0;
  let target = 0;
  let done = false;
  let doneCallback = null;
  const minDuration = 1100 + Math.floor(Math.random() * 900);
  const startedAt = performance.now();
  const tick = () => {
    const cap = done ? 100 : Math.min(target, 96);
    const elapsedRatio = Math.min(1, (performance.now() - startedAt) / minDuration);
    const easedCap = done ? 100 : Math.min(cap, Math.max(8, elapsedRatio * 96));
    displayed += (easedCap - displayed) * (done ? 0.24 : 0.12);
    if (Math.abs(easedCap - displayed) < 0.5) displayed = easedCap;
    setTasksProgress(tasks, Math.min(100, Math.round(displayed)));
    if (done && displayed >= 100) {
      if (doneCallback) doneCallback();
      return;
    }
    requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
  return {
    set(percent) {
      target = Math.max(target, Math.min(96, percent));
    },
    finish(callback) {
      done = true;
      target = 100;
      doneCallback = callback;
    }
  };
};
const finishUploadTasks = (tasks) => {
  tasks.forEach((task) => {
    task.classList.add('done');
    const icon = task.querySelector('.task-icon');
    if (icon) icon.textContent = '✓';
    window.setTimeout(() => {
      task.classList.add('leaving');
      window.setTimeout(() => {
        const queue = document.getElementById('upload-queue');
        const before = new Map(Array.from(queue.querySelectorAll('.upload-task')).map((item) => [item, item.getBoundingClientRect()]));
        task.remove();
        Array.from(queue.querySelectorAll('.upload-task')).forEach((item) => {
          const first = before.get(item);
          if (!first) return;
          const last = item.getBoundingClientRect();
          const dx = first.left - last.left;
          const dy = first.top - last.top;
          if (!dx && !dy) return;
          item.classList.add('moving');
          item.style.transform = `translate(${dx}px, ${dy}px)`;
          item.offsetHeight;
          item.style.transform = '';
          window.setTimeout(() => item.classList.remove('moving'), 360);
        });
      }, 360);
    }, 2600 + Math.floor(Math.random() * 700));
  });
};
const enqueueUploadTasks = (tasks) => {
  const queue = document.getElementById('upload-queue');
  tasks.forEach((task) => queue.appendChild(task));
};
let pendingOverwriteUpload = null;
const showOverwriteConfirm = (form, files, conflicts) => {
  pendingOverwriteUpload = { form, files };
  const unique = [...new Set(conflicts.length ? conflicts : files.map(uploadTopName))];
  document.getElementById('overwrite-list').textContent = unique.slice(0, 6).join('、') + (unique.length > 6 ? ' 等 ' + unique.length + ' 项' : '');
  closeOpenMenus();
  openModal(document.getElementById('overwrite-modal'));
};
const checkUploadConflicts = async (form, files) => {
  const url = new URL(form.action, window.location.origin);
  url.pathname = '/upload/check';
  const body = new URLSearchParams();
  files.forEach((file) => body.append('name', file.webkitRelativePath || file.name || ''));
  const response = await fetch(url.toString(), {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'X-Requested-With': 'XMLHttpRequest' },
    body
  });
  if (!response.ok) throw new Error('check failed');
  const result = await response.json();
  return Array.isArray(result.conflicts) ? result.conflicts : [];
};
const submitUpload = (form, files, overwrite) => {
  closeMenu(form.closest('details.menu'));
  const tasks = files.map((file) => makeUploadTask(file.webkitRelativePath || file.name));
  enqueueUploadTasks(tasks);
  const progress = makeProgressController(tasks);
  const xhr = new XMLHttpRequest();
  const url = new URL(form.action, window.location.origin);
  if (overwrite) url.searchParams.set('overwrite', '1');
  xhr.open('POST', url.toString());
  xhr.setRequestHeader('X-Requested-With', 'XMLHttpRequest');
  xhr.upload.addEventListener('progress', (event) => {
    if (!event.lengthComputable) return;
    progress.set(Math.max(1, Math.min(96, Math.round((event.loaded / event.total) * 100))));
  });
  xhr.addEventListener('load', () => {
    if (xhr.status === 409) {
      tasks.forEach((task) => task.remove());
      let conflicts = files.map(uploadTopName);
      try {
        const result = JSON.parse(xhr.responseText || '{}');
        if (Array.isArray(result.conflicts) && result.conflicts.length) conflicts = result.conflicts;
      } catch (_) {}
      showOverwriteConfirm(form, files, conflicts);
      return;
    }
    if (xhr.status < 200 || xhr.status >= 300) {
      tasks.forEach((task) => task.remove());
      showToast('上传失败');
      return;
    }
    try {
      progress.finish(() => {
        finishUploadTasks(tasks);
        loadList(window.location.pathname + window.location.search, false).catch(() => {});
      });
    } catch (error) {
      progress.finish(() => {
        finishUploadTasks(tasks);
      });
    }
    form.reset();
    const selection = form.querySelector('[data-upload-selection]');
    if (selection) selection.textContent = '未选择文件';
  });
  xhr.addEventListener('error', () => {
    tasks.forEach((task) => task.remove());
    showToast('上传失败');
  });
  xhr.send(new FormData(form));
};
document.querySelectorAll('[data-open-login]').forEach((button) => {
  button.addEventListener('click', () => {
    const modal = document.getElementById('login-modal');
    const error = modal.querySelector('[data-login-error]');
    if (error) {
      error.classList.remove('show');
      error.textContent = '';
    }
    openModal(modal);
  });
});
document.querySelectorAll('[data-login-form]').forEach((form) => {
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const error = form.querySelector('[data-login-error]');
    if (error) {
      error.classList.remove('show');
      error.textContent = '';
    }
    try {
      const response = await fetch(form.action, {
        method: 'POST',
        headers: { 'X-Requested-With': 'XMLHttpRequest' },
        body: new FormData(form)
      });
      if (!response.ok) {
        let message = '登录失败';
        try {
          const data = await response.json();
          message = data.error || message;
        } catch (_) {}
        if (error) {
          error.textContent = message;
          error.classList.add('show');
        } else {
          showToast(message);
        }
        return;
      }
      window.location.href = '/';
    } catch (err) {
      if (error) {
        error.textContent = '登录失败，请稍后重试';
        error.classList.add('show');
      } else {
        showToast('登录失败，请稍后重试');
      }
    }
  });
});
document.querySelectorAll('[data-preview-path]').forEach((link) => {
  bindPreviewLink(link);
});
document.querySelectorAll('[data-delete-path]').forEach((button) => {
  bindDeleteButton(button);
});
document.querySelectorAll('[data-rename-path]').forEach(bindRenameButton);
document.querySelectorAll('[data-row-menu]').forEach(bindRowMenu);
document.querySelectorAll('tr[data-download-url]').forEach(bindRowPrimaryAction);
document.querySelectorAll('[data-copy-token-url]').forEach(bindCopyLinkButton);
document.querySelectorAll('[data-eye-toggle]').forEach(bindEyeButton);
document.querySelectorAll('[data-type-path]').forEach(bindTypeButton);
document.querySelectorAll('[data-refresh-list]').forEach((link) => {
  link.addEventListener('click', async (event) => {
    event.preventDefault();
    try {
      await loadList(link.href, true);
    } catch (_) {
      window.location.href = link.href;
    }
  });
});
document.querySelectorAll('a[href^="/download/"], a[href^="/download-token/"]').forEach(bindDownloadLink);
document.addEventListener('click', async (event) => {
  if (!event.target.closest('.row-menu')) closeRowMenus();
  const link = event.target.closest('a[data-local-nav], a[data-page-link]');
  if (!link || link.classList.contains('disabled') || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  event.preventDefault();
  try {
    await loadList(link.href);
  } catch (_) {
    window.location.href = link.href;
  }
});
document.getElementById('page-size').addEventListener('change', async (event) => {
  const url = new URL(window.location.href);
  url.searchParams.set('page-size', event.target.value);
  url.searchParams.delete('page');
  try {
    await loadList(url.pathname + url.search);
  } catch (_) {
    window.location.href = url.pathname + url.search;
  }
});
window.addEventListener('popstate', async () => {
  try {
    await loadList(window.location.pathname + window.location.search, false);
  } catch (_) {
    window.location.reload();
  }
});
document.querySelectorAll('details.menu > summary').forEach((summary) => {
  summary.addEventListener('click', (event) => {
    const menu = summary.parentElement;
    if (menu?.hasAttribute('open')) {
      event.preventDefault();
      closeMenu(menu);
    }
  });
});
document.querySelectorAll('[data-search-inline]').forEach((form) => {
  const input = form.querySelector('input[name=q]');
  form.addEventListener('mouseenter', () => form.classList.add('open'));
  form.addEventListener('mouseleave', () => {
    if (document.activeElement !== input) form.classList.remove('open');
  });
  input.addEventListener('focus', () => form.classList.add('open'));
  input.addEventListener('blur', () => {
    form.classList.remove('open');
  });
  form.addEventListener('submit', (event) => {
    if (!input.value.trim()) {
      event.preventDefault();
      input.focus();
      form.classList.add('open');
      return;
    }
    event.preventDefault();
    const url = new URL(form.action, window.location.origin);
    new FormData(form).forEach((value, key) => {
      if (value) url.searchParams.set(key, value);
    });
    url.searchParams.delete('page');
    loadList(url.pathname + url.search).catch(() => {
      window.location.href = url.pathname + url.search;
    });
  });
});
document.querySelectorAll('[data-upload-kind]').forEach((input) => {
  input.addEventListener('change', () => {
    const target = input.closest('form').querySelector('[data-upload-selection]');
    const files = Array.from(input.files || []);
    if (!files.length) {
      target.textContent = '未选择文件';
      return;
    }
    const kind = input.dataset.uploadKind || '文件';
    const names = files.slice(0, 3).map((file) => file.webkitRelativePath || file.name).join('、');
    const more = files.length > 3 ? ' 等 ' + files.length + ' 个' + kind : files.length + ' 个' + kind;
    target.textContent = '已选择：' + names + '（' + more + '）';
    input.closest('form')?.requestSubmit();
  });
});
document.querySelectorAll('[data-upload-file-trigger]').forEach((button) => {
  button.addEventListener('click', () => {
    const form = button.closest('.upload-quick')?.querySelector('[data-upload-form]');
    const fileInput = form?.querySelector('[data-upload-file-input]');
    const dirInput = form?.querySelector('[data-upload-dir-input]');
    if (!fileInput) return;
    fileInput.value = '';
    if (dirInput) dirInput.value = '';
    fileInput.click();
  });
});
document.querySelectorAll('[data-upload-dir-trigger]').forEach((button) => {
  button.addEventListener('click', () => {
    const form = button.closest('.upload-quick')?.querySelector('[data-upload-form]');
    const fileInput = form?.querySelector('[data-upload-file-input]');
    const dirInput = form?.querySelector('[data-upload-dir-input]');
    if (!dirInput) return;
    if (fileInput) fileInput.value = '';
    dirInput.value = '';
    dirInput.click();
  });
});
document.querySelectorAll('[data-upload-form]').forEach((form) => {
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const inputs = Array.from(form.querySelectorAll('input[type=file]'));
    const files = inputs.flatMap((input) => Array.from(input.files || []));
    if (!files.length) {
      showToast('请先选择要上传的文件或目录');
      return;
    }
    try {
      const conflicts = await checkUploadConflicts(form, files);
      if (conflicts.length) {
        showOverwriteConfirm(form, files, conflicts);
        return;
      }
      submitUpload(form, files, false);
    } catch (_) {
      showToast('上传检查失败');
    }
  });
});
document.getElementById('overwrite-confirm').addEventListener('click', () => {
  if (!pendingOverwriteUpload) return;
  const { form, files } = pendingOverwriteUpload;
  pendingOverwriteUpload = null;
  closeModal(document.getElementById('overwrite-modal'));
  submitUpload(form, files, true);
});
document.querySelectorAll('[data-close-modal]').forEach((button) => {
  button.addEventListener('click', () => {
    const modal = button.closest('.modal');
    if (modal) closeModal(modal);
  });
});
document.querySelector('#delete-modal form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  try {
    const response = await fetch(form.action, {
      method: 'POST',
      headers: { 'X-Requested-With': 'XMLHttpRequest' },
      body: new FormData(form)
    });
    if (!response.ok) {
      showToast('删除失败');
      return;
    }
    showToast('文件已删除');
    closeModal(document.getElementById('delete-modal'));
    window.setTimeout(() => window.location.reload(), 320);
  } catch (_) {
    showToast('删除失败');
  }
});
document.getElementById('rename-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  const input = document.getElementById('rename-name');
  const nextName = input.value.trim();
  if (!nextName || nextName === activeRenameOriginalName) {
    closeModal(document.getElementById('rename-modal'));
    return;
  }
  const body = new FormData(form);
  body.set('name', nextName);
  input.disabled = true;
  try {
    const response = await fetch(form.action, {
      method: 'POST',
      headers: { 'X-Requested-With': 'XMLHttpRequest' },
      body
    });
    if (!response.ok) {
      showToast(response.status === 409 ? '目标名称已存在' : '重命名失败');
      input.disabled = false;
      input.focus();
      return;
    }
    const result = await response.json();
    if (activeRenameRow) {
      activeRenameRow.outerHTML = entryRowHTML(result.file || result.File, currentListState());
      activeRenameRow = null;
      rebindDynamicRows();
    }
    activeRenameOriginalName = '';
    closeModal(document.getElementById('rename-modal'));
    showToast('已重命名');
  } catch (_) {
    showToast('重命名失败');
    input.disabled = false;
    input.focus();
  }
});
document.getElementById('action-rename').addEventListener('click', () => {
  if (!activeAction) return;
  const action = activeAction;
  closeRowMenus();
  startRename(action);
});
document.getElementById('action-delete').addEventListener('click', () => {
  if (!activeAction) return;
  document.getElementById('delete-name').textContent = activeAction.deleteName;
  document.getElementById('delete-path').value = activeAction.deletePath;
  closeRowMenus();
  openModal(document.getElementById('delete-modal'));
});
document.getElementById('download-dir-confirm').addEventListener('click', () => {
  if (!pendingDirDownloadHref) return;
  const href = pendingDirDownloadHref;
  pendingDirDownloadHref = '';
  clearNewFile(downloadRelFromHref(href));
  closeModal(document.getElementById('download-dir-modal'));
  window.location.href = href;
});
document.getElementById('preview-search').addEventListener('input', renderPreview);
document.getElementById('preview-search').addEventListener('keydown', (event) => {
  if (event.key === 'Enter') {
    event.preventDefault();
    focusNextPreviewHit();
  }
});
document.querySelectorAll('.modal').forEach((modal) => {
  modal.addEventListener('click', (event) => {
    if (event.target === modal) closeModal(modal);
  });
});
document.addEventListener('keydown', (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'f' && document.getElementById('preview-modal').classList.contains('open')) {
    event.preventDefault();
    if (monacoEditor && document.querySelector('.preview-shell.editor-mode')) {
      monacoEditor.focus();
      monacoEditor.getAction('actions.find')?.run();
      window.setTimeout(() => {
        stripMonacoTooltips();
        monacoEditor?.layout();
      }, 40);
      return;
    }
    const search = document.getElementById('preview-search');
    search.classList.add('show');
    search.focus();
    search.select();
    return;
  }
  if (event.key === 'Escape') {
    closeRowMenus();
    document.querySelectorAll('.modal.open').forEach(closeModal);
    closeOpenMenus();
    closeTypeMenu();
  }
});
document.addEventListener('click', (event) => {
  if (!event.target.closest('[data-row-menu]') && !actionMenu.contains(event.target)) closeRowMenus();
  if (!event.target.closest('[data-copy-token-url]') && !copyLinkMenu.contains(event.target)) closeCopyLinkMenu();
  if (typeMenu && !typeMenu.contains(event.target) && !event.target.closest('[data-type-path]')) closeTypeMenu();
  document.querySelectorAll('details.menu[open]').forEach((item) => {
    if (!item.contains(event.target)) closeMenu(item);
  });
});
window.addEventListener('scroll', () => {
  closeRowMenus();
  closeCopyLinkMenu();
}, true);
window.addEventListener('resize', () => {
  closeRowMenus();
  closeCopyLinkMenu();
});
