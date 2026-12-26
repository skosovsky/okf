/* OKF viewer assets: original work; no third-party dependencies or fetches. */
(() => {
  'use strict';
  const data = JSON.parse(document.getElementById('okf-data').textContent);
  const concepts = new Map(data.concepts.map(c => [c.id, c]));
  const byId = document.getElementById('detail');
  const list = document.getElementById('list');
  const search = document.getElementById('search');
  const type = document.getElementById('type');
  const showGraph = document.getElementById('show-graph');
  const summary = document.getElementById('summary');
  const language = document.getElementById('language');
  let locale = document.documentElement.lang === 'ru' ? 'ru' : 'en';
  language.value = locale;
  const labels = {
    en: {title:'OKF knowledge viewer', search:'Search', type:'Type', allTypes:'All types', showGraph:'Show graph', language:'Language', concepts:'concepts', edges:'edges', basis:'staleness reference', trust:'trust', status:'status', staleness:'staleness', unknownType:'type unknown', staleAfter:'Stale after', replacement:'Open replacement', missing:'missing', missingConcept:'Missing concept', unresolved:'Unresolved link', sources:'Sources', noSources:'No sources recorded.', source:'Source', outgoing:'Outgoing', incoming:'Incoming', none:'None.', graph:'Graph', localGraph:'Local graph', connections:'connections', diagram:'Local relationship diagram for ', current:'current', empty:'This bundle contains no concepts.', noMatch:'No matching concepts.', neighborsLimit:'Diagram shows first 48 neighbors; the list below shows up to 200.', connectionsLimit:'Showing first 200 connections; use the edge lists above for all.'},
    ru: {title:'Просмотр знаний OKF', search:'Поиск', type:'Тип', allTypes:'Все типы', showGraph:'Показать граф', language:'Язык', concepts:'заметок', edges:'связей', basis:'время оценки актуальности', trust:'проверка', status:'состояние', staleness:'актуальность', unknownType:'тип не указан', staleAfter:'Срок пересмотра', replacement:'Открыть замену', missing:'отсутствует', missingConcept:'Заметка не найдена', unresolved:'Ссылка не разрешена', sources:'Источники', noSources:'Источники не указаны.', source:'Источник', outgoing:'Исходящие связи', incoming:'Входящие связи', none:'Нет.', graph:'Граф', localGraph:'Граф соседних заметок', connections:'связей', diagram:'Граф связей заметки ', current:'текущая', empty:'В этом наборе нет заметок.', noMatch:'Подходящих заметок нет.', neighborsLimit:'На графе показаны первые 48 соседей; в списке ниже — до 200.', connectionsLimit:'Показаны первые 200 связей; полный список находится выше.'}
  };
  const values = {
    ru: {'unverified':'не проверено', 'machine-confirmed':'подтверждено программой', 'human-reviewed':'проверено человеком', 'draft':'черновик', 'stable':'стабильно', 'deprecated':'выведено из использования', 'unresolved':'не определено', 'invalid':'некорректно', 'fresh':'актуально', 'stale':'требует пересмотра', 'unevaluated':'не оценено', 'explicit-instant':'заданный момент времени', 'explicit-civil-date':'заданная календарная дата', 'markdown':'ссылка в тексте', 'requires':'требует', 'used_in':'используется в', 'depends_on':'зависит от', 'related_to':'связано с', 'includes':'включает', 'extends':'расширяет', 'contradicts':'противоречит', 'supersedes':'заменяет'},
    en: {}
  };
  const computation = {
    en: {ready: 'Computation ready for attestation', missing_computation_file: 'Computation file missing', missing_inline_computation: 'Computation block missing', missing_runtime: 'Runtime missing', missing_attester: 'Attester missing', missing_attester_file: 'Attester file missing', invalid_computation_path: 'Invalid computation path'},
    ru: {ready: 'Вычисление готово к аттестации', missing_computation_file: 'Файл вычисления отсутствует', missing_inline_computation: 'Блок вычисления отсутствует', missing_runtime: 'Среда выполнения не указана', missing_attester: 'Аттестатор не указан', missing_attester_file: 'Файл аттестатора отсутствует', invalid_computation_path: 'Некорректный путь к вычислению'}
  };
  Object.assign(labels.en, {
    find:'Search notes', filter:'Review status', any:'All states', reviewState:'Review due',
    retired:'Retired', unverified:'Unverified', reset:'Reset', tip:'Title, ID or words…',
    results:'Showing', found:'Found', review:'What to review', depth:'Depth', direct:'Direct', indirect:'Indirect',
    noReferences:'No other note links here.', hint:'Follow each link to check the wording.',
    showing:'Showing', deeper:'More notes link here from beyond this depth.', expand:'Increase depth to include them.',
    link:'link', morePaths:'Show up to 100 notes', limited:'Showing the first 100 notes. Open an intermediate note to explore a branch.',
    snapshot:'As of', noDate:'Review dates not evaluated', more:'Show more', close:'Close',
    references:'All links', staleFlag:'Review due', retiredFlag:'Retired', verifiedLabel:'Human reviewed',
    machineLabel:'Machine confirmed', freshLabel:'Within review period', noReview:'Unverified', dueLabel:'Review overdue',
    unknownDate:'No date check', invalidDate:'Invalid date', openNotes:'Search'
  });
  Object.assign(labels.ru, {
    find:'Поиск заметок', filter:'Состояние', any:'Все статусы', reviewState:'Пора проверить',
    retired:'Архивные', unverified:'Без проверки', reset:'Сбросить', tip:'Заголовок, ID или слова…',
    results:'Показано', found:'Найдено', review:'Что перепроверить', depth:'Глубина', direct:'Напрямую', indirect:'Косвенно',
    noReferences:'Другие заметки сюда не ссылаются.', hint:'Откройте заметку, чтобы сверить текст.',
    showing:'Показано', deeper:'За этой глубиной есть ещё заметки.', expand:'Увеличьте глубину, чтобы увидеть их.',
    link:'ссылка', morePaths:'Показать до 100 заметок', limited:'Показаны первые 100 заметок. Откройте промежуточную заметку для обхода отдельной ветви.',
    snapshot:'Срез на', noDate:'Сроки не оценивались', more:'Показать ещё', close:'Закрыть',
    references:'Все связи', staleFlag:'Пора проверить', retiredFlag:'Архив', verifiedLabel:'Проверено человеком',
    machineLabel:'Проверено программой', freshLabel:'Срок не истёк', noReview:'Без проверки', dueLabel:'Пора пересмотреть',
    unknownDate:'Срок не оценён', invalidDate:'Ошибка даты', openNotes:'Поиск'
  });
  const node = id => document.getElementById(id);
  const attention = node('attention'), reset = node('reset'), toggle = node('toggle-list');
  const setListOpen = (open) => {
    toggle.setAttribute('aria-expanded', String(open));
    node('toggle-label').textContent = tr(open ? 'close' : 'openNotes');
    node('filters').dataset.open = String(open);
  };
  const focusSearch = () => {
    setListOpen(true);
    search.focus({preventScroll:true});
  };
  toggle.addEventListener('click', () => {
    if (toggle.getAttribute('aria-expanded') === 'true') setListOpen(false);
    else focusSearch();
  });
  const tr = key => labels[locale][key];
  const countLabel = (count, kind) => {
    if (locale !== 'ru') return tr(kind);
    const forms = {concepts:['заметка','заметки','заметок'], edges:['связь','связи','связей'], connections:['связь','связи','связей']}[kind];
    const lastTwo = count % 100, last = count % 10;
    return forms[lastTwo >= 11 && lastTwo <= 14 ? 2 : last === 1 ? 0 : last >= 2 && last <= 4 ? 1 : 2];
  };
  const known = {trust:['unverified','machine-confirmed','human-reviewed'], status:['draft','stable','deprecated','invalid','unresolved'], staleness:['fresh','stale','invalid','unevaluated'], basis:['unevaluated','explicit-instant','explicit-civil-date'], relation:['markdown','requires','used_in','depends_on','related_to','includes','extends','contradicts','supersedes']};
  const valueLabel = (value, category) => known[category].includes(value) && Object.hasOwn(values[locale], value) ? values[locale][value] : value;
  const updateInterface = () => {
    document.documentElement.lang = locale;
    document.title = data.bundle_metadata?.title || tr('title');
    for (const [id, key] of [['viewer-title','title'], ['search-label','search'], ['type-label','type'], ['all-types','allTypes'], ['graph-label','showGraph'], ['language-label','language']]) document.getElementById(id).textContent = id === 'viewer-title' ? document.title : tr(key);
    for (const [id, key] of [['filter-label','filter'], ['any-state','any'], ['review-state','reviewState'], ['retired-state','retired'], ['unverified-state','unverified'], ['reset','reset'], ['search-label','find']]) node(id).textContent = tr(key);
    search.placeholder = tr('tip');
    node('toggle-label').textContent = tr(toggle.getAttribute('aria-expanded') === 'true' ? 'close' : 'openNotes');
    summary.textContent = data.concepts.length + ' ' + countLabel(data.concepts.length, 'concepts') + ' · ' + data.edges.length + ' ' + countLabel(data.edges.length, 'edges') + ' · OKF ' + data.spec_version;
    node('snapshot').textContent = data.reference_time
      ? tr('snapshot') + ' ' + data.reference_time.replace(/T00:00:00Z$/, ' UTC')
      : tr('noDate');
  };
  [...new Set(data.concepts.map(c => c.type).filter(Boolean))].sort().forEach(t => {
    const option = document.createElement('option'); option.value = t; option.textContent = t; type.append(option);
  });
  const el = (tag, cls, content) => {
    const item = document.createElement(tag); if (cls) item.className = cls;
    if (content != null) item.textContent = content; return item;
  };
  const navigate = id => {
    setListOpen(false);
    if (location.hash === '#' + encodeURIComponent(id)) {
      byId.focus({preventScroll:true});
      document.documentElement.scrollTop = 0;
    } else location.hash = encodeURIComponent(id);
  };
  const edgeRow = (e, outgoing) => {
    const target = outgoing ? e.to_concept : e.from_concept;
    const reference = outgoing ? e.to : e.from;
    const row = el('div', 'edge' + (e.exists ? '' : ' missing'));
    row.append(el('span', 'badge', valueLabel(e.kind, 'relation') + (outgoing ? ' → ' : ' ← ')));
    if (concepts.has(target)) {
      const button = el('button', '', reference); button.addEventListener('click', () => navigate(target)); row.append(button);
    } else row.append(el('span', '', reference + ' (' + tr('missing') + ')'));
    return row;
  };
  // Compare Unicode code points, matching Go's UTF-8 ordering (including non-BMP IDs).
  const compareID = (a, b) => {
    if (a === b) return 0;
    for (let i = 0; i < a.length && i < b.length; i++) {
      const delta = a.codePointAt(i) - b.codePointAt(i);
      if (delta) return delta;
    }
    return a.length - b.length;
  };
  const incomingByID = new Map(), outgoingByID = new Map();
  for (const e of data.edges) {
    if (!incomingByID.has(e.to_concept)) incomingByID.set(e.to_concept, []);
    if (!outgoingByID.has(e.from_concept)) outgoingByID.set(e.from_concept, []);
    incomingByID.get(e.to_concept).push(e);
    outgoingByID.get(e.from_concept).push(e);
  }
  const ranks = {field: 0, relation: 1, markdown: 2};
  const compareEdge = (a, b) => compareID(a.to_concept, b.to_concept)
    || (ranks[a.family] ?? 2) - (ranks[b.family] ?? 2) || compareID(a.kind, b.kind);
  const reviewPaths = (root, depth, limit) => {
    const parents = new Map([[root, null]]), items = [];
    let frontier = [root], deeper = false;
    for (let distance = 1; frontier.length; distance++) {
      const next = new Map();
      for (const to of frontier) {
        for (const edge of incomingByID.get(to) || []) {
          const id = edge.from_concept;
          if (!edge.exists || parents.has(id) || !concepts.has(id)) continue;
          if (distance > depth) { deeper = true; break; }
          if (!next.has(id) || compareEdge(edge, next.get(id)) < 0) next.set(id, edge);
        }
        if (deeper) break;
      }
      if (deeper) break;
      frontier = [...next.keys()].sort(compareID);
      for (const id of frontier) {
        parents.set(id, next.get(id));
        if (items.length >= limit) continue;
        const chain = [];
        for (let at = id; at !== root; at = parents.get(at).to_concept) chain.push(parents.get(at));
        items.push({id, chain});
      }
    }
    return {items, total: parents.size - 1, deeper};
  };
  let depth = 2, reviewLimit = 20;
  const reviewPanel = (root) => {
    const panel = el('section', 'review');
    const heading = el('div', 'review-title');
    const label = el('label', '', tr('depth') + ' ');
    const select = el('select');
    for (let i = 1; i <= 8; i++) {
      const option = el('option', '', String(i));
      option.value = String(i);
      select.append(option);
    }
    select.value = String(depth);
    label.append(select);
    heading.append(el('h3', '', tr('review')), label);
    const rows = el('div', 'paths');
    rows.setAttribute('aria-live', 'polite');
    const update = () => {
      rows.replaceChildren();
      const {items, total, deeper} = reviewPaths(root, depth, reviewLimit);
      if (!total) {
        rows.append(el('p', 'empty', tr('noReferences')));
        return;
      }
      rows.append(el('p', 'explain', tr('showing') + ' ' + items.length + ' / ' + total + ' · ' + tr('hint')));
      for (const {id, chain} of items) {
        const row = el('button', 'path');
        row.dataset.review = id;
        row.append(el('span', 'distance', chain.length === 1 ? tr('direct') : tr('indirect')));
        row.append(el('strong', '', concepts.get(id).title));
        const trail = el('span', 'chain', id);
        for (const edge of chain) {
          const via = edge.family === 'markdown' ? tr('link') : edge.kind;
          trail.append(el('span', 'via', ' → ' + via + ' → '), el('span', '', edge.to_concept));
        }
        row.append(trail);
        row.addEventListener('click', () => navigate(id));
        rows.append(row);
      }
      if (total > items.length) {
        if (reviewLimit < 100) {
          const more = el('button', 'more', tr('morePaths'));
          more.addEventListener('click', () => { reviewLimit = 100; update(); select.focus({preventScroll:true}); });
          rows.append(more);
        } else rows.append(el('p', 'empty', tr('limited')));
      }
      if (deeper) rows.append(el('p', 'boundary', tr('deeper') + (depth < 8 ? ' ' + tr('expand') : '')));
    };
    select.addEventListener('change', () => { depth = Number(select.value); update(); });
    panel.append(heading, rows);
    update();
    return panel;
  };
  let selectedID;
  const render = (refreshLocale = false) => {
    let id = '';
    try { id = decodeURIComponent(location.hash.slice(1)); } catch (_) { id = ''; }
    // A valid concept route wins over Goldmark's footnote anchor namespace.
    if (!concepts.has(id) && /^fn(?:ref\d*)?:/i.test(id) && Array.from(byId.querySelectorAll('[id]')).some(anchor => anchor.id === id)) {
      if (refreshLocale !== true) return;
      id = selectedID;
    }
    const c = concepts.get(id) || data.concepts[0];
    const moved = selectedID && selectedID !== c?.id;
    selectedID = c && c.id;
    if (moved) setListOpen(false);
    byId.replaceChildren();
    if (!c) { byId.append(el('p', 'empty', tr('empty'))); return; }
    byId.append(el('h2', '', c.title), el('code', 'note-id', c.id));
    const trust = {unverified:'noReview', 'machine-confirmed':'machineLabel','human-reviewed':'verifiedLabel'};
    const freshness = {fresh:'freshLabel', stale:'dueLabel', invalid:'invalidDate', unevaluated:'unknownDate'};
    const meta = el('div', 'meta');
    [
      [c.type || tr('unknownType'), false],
      [Object.hasOwn(trust,c.trust) ? tr(trust[c.trust]) : c.trust, false],
      [c.status_raw || !known.status.includes(c.status) ? tr('status') + ': ' + (c.status_raw || c.status) : valueLabel(c.status, 'status'), Boolean(c.status_raw) || c.status === 'deprecated' || c.status === 'invalid'],
      [Object.hasOwn(freshness, c.staleness) ? tr(freshness[c.staleness]) : c.staleness, c.staleness === 'stale' || c.staleness === 'invalid']
    ].forEach(([value, alert]) => meta.append(el('span', 'badge' + (alert ? ' stale' : ''), value)));
    if (typeof c.attestable === 'boolean') {
      const label = computation[locale][c.attestable ? 'ready' : c.computation_unavailable_reason];
      if (label) meta.append(el('span', 'badge', label));
    }
    byId.append(meta);
    if (c.replacement && concepts.has(c.replacement)) {
      const replacement = el('button', 'replacement', tr('replacement') + ' · ' + concepts.get(c.replacement).title);
      replacement.addEventListener('click', () => navigate(c.replacement));
      byId.append(replacement);
    }
    if (c.stale_after) byId.append(el('p', 'deadline', tr('staleAfter') + ': ' + c.stale_after));
    if (c.verifications && c.verifications.length) {
      const labels = locale === 'ru'
        ? {history:'Проверки', current:'Действует', historical:'В истории'}
        : {history:'Verification history', current:'Current', historical:'Historical'};
      const history = el('details', 'history');
      const events = el('ul', '');
      for (const event of c.verifications) {
        const status = event.current ? labels.current : labels.historical;
        events.append(el('li', '', `${status} · ${event.at} · ${event.by}`));
      }
      history.append(el('summary', '', labels.history), events);
      byId.append(history);
    }
    const body = el('div', 'body');
    body.innerHTML = c.html;
    // Avoid repeating the title, but preserve authored links and heading anchors.
    const first = body.firstElementChild;
    if (first?.tagName === 'H1' && !first.id && !first.childElementCount && first.textContent.trim() === c.title.trim()) first.hidden = true;
    byId.append(body);
    const outgoing = outgoingByID.get(c.id) || [];
    const incoming = incomingByID.get(c.id) || [];
    // Bundle resolution comes from Go. Relative Markdown links use concept deep links.
    const markdownLinks = outgoing.filter(e => (e.family || e.kind) === 'markdown');
    body.querySelectorAll('a').forEach(a => {
      const raw = a.getAttribute('href') || '';
      const normalized = value => { try { return decodeURI(value); } catch (_) { return value; } };
      const sourceFootnote = a.getAttribute('class') === 'source-footnote';
      const edge = sourceFootnote ? undefined : markdownLinks.find(e => e.raw === raw || normalized(e.raw) === normalized(raw));
      if (edge && edge.exists && concepts.has(edge.to_concept)) {
        a.href = '#' + encodeURIComponent(edge.to_concept);
      } else if (edge) {
        a.removeAttribute('href'); a.title = tr('missingConcept');
      } else if (/^#fn(?:ref\d*)?:/i.test(raw)) {
        // Footnotes link to anchors in the current detail card.
        a.addEventListener('click', event => {
          const target = document.getElementById(raw.slice(1));
          if (target) {
            event.preventDefault();
            if (sourceFootnote) target.focus({preventScroll: true});
            target.scrollIntoView();
          }
        });
      } else if (/^(https?:\/\/|mailto:)/i.test(raw) && !/[\u0000-\u001f\u007f]/.test(raw)) {
        a.rel = 'noopener noreferrer'; a.referrerPolicy = 'no-referrer';
      } else {
        a.removeAttribute('href'); a.title = tr('unresolved');
      }
    });
    byId.append(el('h3', '', tr('sources')));
    if (!c.sources.length) byId.append(el('p', 'empty', tr('noSources')));
    c.sources.forEach((s, i) => {
      const row = el('div', 'source', (s.title || s.id || tr('source')) + (s.resource ? ' · ' : ''));
      if (data.spec_version === '0.3') {
        row.id = 'fn:source-' + (i + 1);
        row.tabIndex = -1;
      }
      const sourceEdge = outgoing.find(e => e.family === 'field' && /^sources\[\d+\]\.resource$/.test(e.kind)
        && e.raw === s.resource && e.exists && concepts.has(e.to_concept));
      if (sourceEdge) {
        const link = el('a', '', s.resource);
        link.href = '#' + encodeURIComponent(sourceEdge.to_concept);
        row.append(link);
      } else if (/^(https?:\/\/|mailto:)/i.test(s.resource) && !/[\u0000-\u001f\u007f]/.test(s.resource)) {
        const a = el('a', '', s.resource); a.href = s.resource; a.rel = 'noopener noreferrer'; a.referrerPolicy = 'no-referrer'; row.append(a);
      } else row.append(el('span', '', s.resource));
      byId.append(row);
    });
    byId.append(reviewPanel(c.id));
    const links = el('details', 'references');
    links.append(el('summary', '', tr('references') + ' · ' + (outgoing.length + incoming.length)));
    for (const [name, edges] of [['outgoing', outgoing], ['incoming', incoming]]) {
      links.append(el('h3', '', tr(name)));
      if (!edges.length) links.append(el('p', 'empty', tr('none')));
      edges.forEach(e => links.append(edgeRow(e, name === 'outgoing')));
    }
    byId.append(links);
    if (showGraph.checked) {
      const panel = el('div', 'graph'); panel.append(el('strong', '', tr('localGraph') + ' · ' + (outgoing.length + incoming.length) + ' ' + countLabel(outgoing.length + incoming.length, 'connections')));
      const nearby = [...outgoing, ...incoming].slice(0, 200);
      const ids = [...new Set(nearby.map(e => e.from_concept === c.id ? e.to_concept : e.from_concept))].slice(0, 48);
      const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
      svg.setAttribute('viewBox', '0 0 600 360'); svg.setAttribute('role', 'img');
      svg.setAttribute('aria-label', tr('diagram') + c.id);
      const svgEl = (tag, attrs) => {
        const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
        for (const [key, value] of Object.entries(attrs)) node.setAttribute(key, String(value));
        return node;
      };
      const center = svgEl('circle', {cx:300,cy:180,r:27,fill:'#155da0'});
      svg.append(center);
      const centerText = svgEl('text', {x:300,y:185,'text-anchor':'middle',fill:'#fff','font-size':11});
      centerText.textContent = tr('current'); svg.append(centerText);
      ids.forEach((id, index) => {
        const angle = index * Math.PI * 2 / ids.length - Math.PI / 2;
        const x = 300 + 245 * Math.cos(angle), y = 180 + 135 * Math.sin(angle);
        svg.append(svgEl('line', {x1:300,y1:180,x2:x,y2:y,stroke:'#8294aa','stroke-width':1.5}));
        const point = svgEl('circle', {cx:x,cy:y,r:14,fill:concepts.has(id)?'#55a3c8':'#b56f6f'});
        if (concepts.has(id)) {point.style.cursor='pointer'; point.addEventListener('click', () => navigate(id));}
        svg.append(point);
        const label = svgEl('text', {x:x,y:y-19,'text-anchor':'middle','font-size':10,fill:'#172335'});
        label.textContent = id.length > 25 ? id.slice(0,22) + '…' : id; svg.append(label);
      });
      if (ids.length) panel.append(svg);
      nearby.forEach(e => panel.append(edgeRow(e, e.from_concept === c.id)));
      if (new Set(nearby.map(e => e.from_concept === c.id ? e.to_concept : e.from_concept)).size > 48) panel.append(el('p', 'empty', tr('neighborsLimit')));
      if (outgoing.length + incoming.length > 200) panel.append(el('p', 'empty', tr('connectionsLimit')));
      byId.append(el('h3', '', tr('graph')), panel);
    }
    markSelected();
    if (moved) {
      byId.focus({preventScroll:true});
      document.documentElement.scrollTop = 0;
    }
  };
  const fold = value => value.normalize('NFC').toLowerCase();
  const index = data.concepts.map(c => ({
    concept: c, text: fold([c.id, c.title, c.type, c.search_text].join(' '))
  }));
  const needsReview = c => c.staleness === 'stale' || c.staleness === 'invalid' || c.status === 'invalid';
  const matchesState = c => {
    switch (attention.value) {
      case 'review': return needsReview(c);
      case 'retired': return c.status === 'deprecated';
      case 'unverified': return c.trust === 'unverified';
      default: return true;
    }
  };
  const snippet = (value, terms) => {
    const lower = fold(value);
    const at = terms.reduce((best, term) => {
      const pos = lower.indexOf(term);
      return pos < 0 ? best : Math.min(best, pos);
    }, Infinity);
    if (!Number.isFinite(at)) return '';
    const start = at < 36 ? 0 : Math.max(0, lower.lastIndexOf(' ', at - 22) + 1, at - 40);
    const end = Math.min(value.length, start + 126);
    return (start ? '…' : '') + value.slice(start, end) + (end < value.length ? '…' : '');
  };
  const highlight = (value, terms) => {
    const excerpt = el('span', 'excerpt');
    const lower = fold(value);
    let offset = 0;
    while (offset < value.length) {
      let start = value.length, length = 0;
      for (const term of terms) {
        const pos = lower.indexOf(term, offset);
        if (pos !== -1 && pos < start) { start = pos; length = term.length; }
      }
      if (offset < start) excerpt.append(el('span', '', value.slice(offset, start)));
      if (length) excerpt.append(el('mark', '', value.slice(start, start + length)));
      offset = start + length;
    }
    return excerpt;
  };
  const markSelected = () => {
    list.querySelectorAll('button').forEach(button => {
      const selected = button.dataset.id === selectedID;
      button.classList.toggle('active', selected);
      if (selected) button.setAttribute('aria-current','page');
      else button.removeAttribute('aria-current');
    });
  };
  const pageSize = 80;
  const updateList = () => {
    const terms = [...new Set(fold(search.value.trim()).split(/\s+/u).filter(Boolean))];
    const matches = index.filter(({concept, text}) =>
      (!type.value || concept.type === type.value) && matchesState(concept) && terms.every(t => text.includes(t)));
    reset.disabled = !terms.length && !type.value && attention.value === 'all';
    list.replaceChildren();
    const showPage = start => {
      const end = Math.min(matches.length, start + pageSize);
      for (let i = start; i < end; i++) {
        const c = matches[i].concept;
        const button = el('button', 'choice', c.title);
        button.dataset.id = c.id;
        button.append(el('small', 'identity', c.id + (c.type ? ' · ' + c.type : '')));
        const excerpt = terms.length ? snippet((c.search_text || '').normalize('NFC'), terms) : '';
        if (excerpt) button.append(highlight(excerpt, terms));
        if (c.status === 'deprecated' || needsReview(c)) {
          button.append(el('span', 'flag', tr(c.status === 'deprecated' ? 'retiredFlag' : 'staleFlag')));
        }
        button.addEventListener('click', () => navigate(c.id));
        list.append(button);
      }
      if (end < matches.length) {
        const more = el('button', 'more', tr('more'));
        more.addEventListener('click', () => {
          more.remove();
          showPage(end);
          list.querySelectorAll('button')[end]?.focus();
        });
        list.append(more);
      }
      node('count').textContent = end < matches.length
        ? tr('results') + ' ' + end + ' / ' + matches.length
        : tr('found') + ' ' + matches.length + ' / ' + data.concepts.length;
      markSelected();
    };
    showPage(0);
    if (!matches.length) list.append(el('p', 'empty', tr('noMatch')));
    list.scrollTop = 0;
  };
  search.addEventListener('input', updateList);
  type.addEventListener('change', updateList);
  attention.addEventListener('change', updateList);
  reset.addEventListener('click', () => {
    search.value = ''; type.value = ''; attention.value = 'all';
    updateList();
    search.focus({preventScroll:true});
  });
  addEventListener('keydown', event => {
    if (event.altKey || event.ctrlKey || event.metaKey || event.isComposing) return;
    if (event.key === '/' && !['INPUT','TEXTAREA','SELECT'].includes(event.target.tagName) && !event.target.isContentEditable) {
      event.preventDefault();
      focusSearch();
    } else if (event.key === 'Escape' && toggle.getAttribute('aria-expanded') === 'true') {
      event.preventDefault();
      setListOpen(false);
      if (toggle.offsetWidth) toggle.focus();
      else byId.focus({preventScroll:true});
    } else if (event.key === 'Enter' && event.target === search) {
      const first = list.querySelectorAll('button')[0];
      if (first) { event.preventDefault(); navigate(first.dataset.id); }
    }
  });
  showGraph.addEventListener('change', () => {
    render(true);
    if (showGraph.checked) byId.querySelectorAll('svg')[0]?.scrollIntoView({block:'center'});
  });
  addEventListener('hashchange', () => render());
  language.addEventListener('change', () => {
    locale = language.value === 'ru' ? 'ru' : 'en';
    updateInterface();
    updateList();
    render(true);
  });
  updateInterface();
  updateList();
  render();
})();
