(() => {
  'use strict';

  const ru = document.documentElement.lang === 'ru';
  const label = ru ? {
    copy: 'Копировать', copied: 'Скопировано', select: 'Текст выделен',
    table: 'Таблица',
    none: 'Совпадений нет. Попробуйте другое слово.', reset: 'Очистить поиск',
    more: 'Показать ещё', found: 'Найдено', loading: 'Загружаем разделы…',
    limited: 'Индекс недоступен. Поиск по частым задачам.'
  } : {
    copy: 'Copy', copied: 'Copied', select: 'Text selected',
    table: 'Table',
    none: 'No matches. Try another word.', reset: 'Clear search',
    more: 'Show more', found: 'Matches', loading: 'Loading sections…',
    limited: 'Index unavailable. Searching common tasks.'
  };

  function element(tag, text, className) {
    const e = document.createElement(tag);
    if (text) e.textContent = text;
    if (className) e.className = className;
    return e;
  }

  // Locale pairs have shared section IDs. Keep deep links on language changes.
  function syncLang() {
    for (const link of document.querySelectorAll('[data-locale-switch]')) {
      link.hash = location.hash;
    }
  }
  syncLang();
  window.addEventListener('hashchange', syncLang);
  const menu = document.querySelector('.menu');
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape' && menu.open) {
      menu.open = false;
      menu.querySelector('summary').focus();
    }
  });
  document.addEventListener('click', e => {
    if (!menu.contains(e.target) || e.target.closest('a')) menu.open = false;
  });
  document.addEventListener('focusin', e => {
    if (!menu.contains(e.target)) menu.open = false;
  });

  // The copy control is outside the code so it never becomes part of a command.
  for (const block of document.querySelectorAll('main div.highlighter-rouge')) {
    const code = block.querySelector('pre code');
    const lang = [...block.classList].find(name => name.startsWith('language-'));
    if (!code || !lang || lang === 'language-plaintext' || block.closest('[data-no-copy]')) continue;
    const bar = element('div', null, 'code-tools');
    const button = element('button', label.copy);
    bar.append(element('span', lang.slice(9)), button);
    block.prepend(bar);
    button.type = 'button';
    button.setAttribute('aria-live', 'polite');
    let timer;
    button.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(code.textContent.replace(/\n$/, ''));
        button.textContent = label.copied;
      } catch {
        const range = document.createRange();
        range.selectNodeContents(code);
        const selection = getSelection();
        selection.removeAllRanges();
        selection.addRange(range);
        button.textContent = label.select;
      }
      clearTimeout(timer);
      timer = setTimeout(() => { button.textContent = label.copy; }, 2300);
    });
  }
  for (const table of document.querySelectorAll('.article table')) {
    const box = element('div', null, 'table-wrap');
    table.before(box);
    box.append(table);
    const check = () => {
      if (box.scrollWidth > box.clientWidth + 1) {
        box.tabIndex = 0;
        box.setAttribute('role', 'region');
        box.setAttribute('aria-label', table.querySelector('th')?.innerText || label.table);
      } else {
        for (const attr of ['tabindex', 'role', 'aria-label']) box.removeAttribute(attr);
      }
    };
    check();
    if ('ResizeObserver' in window) new ResizeObserver(check).observe(box);
  }

  function contents() {
    const toc = document.querySelector('.toc');
    const titles = [...document.querySelectorAll('.article h2[id]')];
    if (!toc || titles.length < 2) return;
    const panel = toc.querySelector('details');
    const nav = toc.querySelector('nav');
    const desktop = matchMedia('(min-width: 1000px)');
    const setMode = () => { panel.open = desktop.matches; };
    setMode();
    desktop.addEventListener('change', setMode);
    const links = titles.map(title => {
      const link = element('a', title.textContent);
      link.href = '#' + encodeURIComponent(title.id);
      link.addEventListener('click', () => {
        if (!desktop.matches) panel.open = false;
      });
      nav.append(link);
      return link;
    });
    // Keep the authored reference list when scripting is disabled.
    const list = document.querySelector('.article > h1 + p + ul');
    if (list && list.children.length === links.length &&
        [...list.children].every((li, i) => li.querySelector('a')?.hash === links[i].hash)) {
      list.hidden = true;
    }
    toc.hidden = false;
    toc.closest('main').classList.add('with-toc');
    let current = -1;
    function follow() {
      let next = -1;
      for (const [i, h] of titles.entries()) {
        if (h.getBoundingClientRect().top > 125) break;
        next = i;
      }
      if (next === current) return;
      links[current]?.removeAttribute('aria-current');
      current = next;
      const link = links[current];
      if (!link) return;
      link.setAttribute('aria-current', 'location');
      if (desktop.matches && panel.open && !nav.matches(':hover, :focus-within')) {
        const rect = link.getBoundingClientRect();
        const box = nav.getBoundingClientRect();
        if (rect.bottom > box.bottom) nav.scrollTop += rect.bottom - box.bottom + 8;
        if (rect.top < box.top) nav.scrollTop -= box.top - rect.top + 8;
      }
    }
    window.addEventListener('scroll', follow, {passive: true});
    window.addEventListener('resize', follow);
    follow();
  }
  contents();

  // Search only public pages of this language. The query stays in the browser.
  const dialog = document.querySelector('#doc-search');
  if (!dialog?.showModal) return;
  const input = dialog.querySelector('input');
  const results = dialog.querySelector('.matches');
  const status = dialog.querySelector('[role=status]');
  const initial = status.textContent;
  const normalize = text => text.normalize('NFC').toLowerCase().replace(/ё/g, 'е').replace(/\s+/g, ' ').trim();
  const shortcuts = [...results.querySelectorAll('a')].map(link => ({
    url: link.getAttribute('href'), title: link.textContent, page: '', text: '',
    terms: normalize(link.dataset.terms)
  }));
  const entries = new Map(shortcuts.map(item => [item.url, item]));
  let state = 'idle';
  let limit = 10;
  function clean(text) {
    const chars = {lt:'<', gt:'>', amp:'&', quot:'"', '#39':"'", nbsp:' '};
    return text.replace(/\{\{[^{}]*?\|\s*relative_url\s*\}\}/g, '')
      .replace(/&(lt|gt|amp|quot|#39|nbsp);/g, (_, code) => chars[code])
      .replace(/\s+/g, ' ').trim();
  }
  async function load() {
    state = 'loading';
    try {
      const response = await fetch(dialog.dataset.index, {mode: 'same-origin'});
      if (!response.ok) throw new Error('missing index');
      const data = await response.json();
      for (const [url, page, heading, text, older] of data) {
        if (!url.startsWith('/') || new URL(url, location.href).origin !== location.origin) continue;
        const entry = entries.get(url) || {url, title: clean(heading), terms: ''};
        entry.older = older;
        entry.page = clean(page);
        entry.text = clean(text);
        entry.terms += ' ' + normalize(heading);
        entries.set(url, entry);
      }
      state = 'loaded';
    } catch {
      state = 'limited';
    }
    if (dialog.open) render();
  }
  function matches(query) {
    if (!query) return shortcuts.slice(0, 6);
    const terms = [...new Set(query.split(' '))];
    const found = [];
    for (const item of entries.values()) {
      const title = normalize(item.title);
      const page = normalize(item.page);
      const body = normalize(item.text);
      const aliases = ' ' + item.terms + ' ';
      let score = 0;
      for (const term of terms) {
        if (title.includes(term)) score += 16;
        else if (aliases.includes(' ' + term + ' ')) score += 14;
        else if (aliases.includes(term)) score += 8;
        else if (page.includes(term)) score += 4;
        else if (body.includes(term)) score += 1;
        else { score = 0; break; }
      }
      if (!score) continue;
      // Keep compatibility guides searchable, but prefer current defaults.
      if (title.startsWith(query)) score += 24;
      if (aliases.includes(' ' + query + ' ')) score += 20;
      if (body.includes(query)) score += 3;
      if (item.older && !query.includes('0.2')) score /= 2;
      found.push({item, score});
    }
    return found.sort((a, b) => b.score - a.score).map(x => x.item);
  }

  function render(append = false) {
    const focused = results.contains(document.activeElement) ? document.activeElement : null;
    const query = normalize(input.value);
    const found = matches(query);
    const start = append ? results.querySelectorAll('a').length : 0;
    if (append) results.querySelector('button')?.remove();
    else results.replaceChildren();
    status.textContent = !query ? initial : state === 'loading' ? label.loading :
      state === 'limited' ? label.limited : found.length ? label.found + ' · ' + found.length : label.none;
    if (!found.length && state !== 'loading') {
      const reset = element('button', label.reset);
      reset.addEventListener('click', () => {
        input.value = '';
        input.focus();
        render();
      });
      results.append(reset);
    }
    for (const item of found.slice(start, limit)) {
      const a = element('a');
      a.href = item.url;
      a.append(element('strong', item.title));
      if (query && item.page && (item.older || item.page !== item.title)) {
        const page = item.page === item.title ? '' : item.page;
        a.append(element('small', item.older ? 'OKF 0.2' + (page ? ' · ' + page : '') : page));
      }
      if (query) {
        const text = normalize(item.text);
        const word = query.split(' ').find(term => text.includes(term));
        if (word) {
          const pos = text.indexOf(word);
          const from = Math.max(0, pos - 32);
          const to = Math.min(item.text.length, pos + word.length + 75);
          const snippet = element('span', from ? '…' : '');
          snippet.append(item.text.slice(from, pos), element('mark', item.text.slice(pos, pos + word.length)),
            item.text.slice(pos + word.length, to), to < item.text.length ? '…' : '');
          a.append(snippet);
        }
      }
      results.append(a);
    }
    if (found.length > limit) {
      const more = element('button', label.more);
      more.addEventListener('click', () => { limit += 10; render(true); });
      results.append(more);
    }
    if (append) results.querySelectorAll('a')[start]?.focus();
    else if (focused) {
      // A delayed index can reorder results while the reader is using the keyboard.
      const same = [...results.querySelectorAll('a')].find(a => a.href === focused.href);
      (same || input).focus();
    } else results.scrollTop = 0;
  }
  function open() {
    menu.open = false;
    dialog.showModal();
    if (state === 'idle' || state === 'limited') load();
    render();
    input.focus();
    input.select();
  }
  for (const trigger of document.querySelectorAll('[data-search]')) {
    trigger.setAttribute('aria-haspopup', 'dialog');
    const hint = trigger.querySelector('kbd');
    if (hint) hint.hidden = false;
    trigger.addEventListener('click', e => {
      if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
      e.preventDefault();
      open();
    });
  }
  dialog.addEventListener('click', e => {
    if (e.target === dialog || e.target.closest('a')) dialog.close();
  });
  input.addEventListener('input', () => { limit = 10; render(); });
  document.addEventListener('keydown', e => {
    if (e.isComposing || e.altKey || e.defaultPrevented) return;
    if (dialog.open) {
      if (e.key === 'Escape') {
        // Browsers otherwise consume the first Escape to clear a search field.
        e.preventDefault();
        dialog.close();
      } else if (e.key === 'Enter' && e.target === input) {
        e.preventDefault();
        results.querySelector('a')?.click();
      } else if ((e.key === 'ArrowDown' || e.key === 'ArrowUp') &&
                 (e.target === input || results.contains(e.target))) {
        e.preventDefault();
        const links = [input, ...results.querySelectorAll('a, button')];
        const delta = e.key === 'ArrowDown' ? 1 : -1;
        links[(links.indexOf(e.target) + delta + links.length) % links.length].focus();
      }
      return;
    }
    if (e.target.closest('input:not([type="radio"]):not([type="checkbox"]), textarea, select, [contenteditable]')) return;
    if ((e.key === '/' && !e.ctrlKey && !e.metaKey) ||
        (e.key.toLowerCase() === 'k' && (e.metaKey || e.ctrlKey))) {
      e.preventDefault();
      open();
    }
  });
})();
