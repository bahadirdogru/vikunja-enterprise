// bahadirdogru.com ailesi, ortak betik: tema, menüler, kod kopyalama, "bu sayfada", tablo süzgeci ve Spotlight tarzı arama.
(function () {
  'use strict';
  var root = document.documentElement, body = document.body;
  var lang = root.lang || 'tr';

  var toggle = document.querySelector('.theme-toggle');
  if (toggle) toggle.addEventListener('click', function () {
    var dark = root.classList.toggle('dark');
    try { localStorage.setItem('theme', dark ? 'dark' : 'light'); } catch (e) {}
  });

  // Mobil kenar çubuğu ve proje menüsü
  var menuBtn = document.querySelector('.menu-btn');
  function closeNav() { body.classList.remove('nav-open'); if (menuBtn) menuBtn.setAttribute('aria-expanded', 'false'); }
  if (menuBtn) menuBtn.addEventListener('click', function () {
    menuBtn.setAttribute('aria-expanded', String(body.classList.toggle('nav-open')));
  });
  var family = document.querySelector('.family-menu');
  document.addEventListener('click', function (e) {
    if (body.classList.contains('nav-open') && !e.target.closest('.sidebar') && !e.target.closest('.menu-btn')) closeNav();
    if (family && !e.target.closest('.family-menu')) family.open = false;
  });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape') { closeNav(); if (family) family.open = false; } });
  var sidebar = document.getElementById('sidebar');
  var current = sidebar && sidebar.querySelector('a[aria-current="page"]');
  if (current) {
    var offset = current.getBoundingClientRect().top - sidebar.getBoundingClientRect().top;
    if (offset > sidebar.clientHeight - 60) sidebar.scrollTop = offset - sidebar.clientHeight / 2;
  }

  // Kod kopyalama
  if (navigator.clipboard) document.querySelectorAll('main pre').forEach(function (pre) {
    if (pre.closest('.diagram, [data-no-copy]')) return;
    var code = pre.querySelector('code') || pre;
    var text = code.textContent.replace(/\s+$/, '');
    var b = document.createElement('button');
    b.className = 'copy-btn'; b.type = 'button'; b.textContent = body.dataset.copy;
    b.addEventListener('click', function () {
      navigator.clipboard.writeText(text).then(function () {
        b.textContent = body.dataset.copied; setTimeout(function () { b.textContent = body.dataset.copy; }, 1500);
      });
    });
    pre.appendChild(b);
  });

  // "Bu sayfada": h2 ve h3 başlıklarından üretilir
  var toc = document.querySelector('.docs > .toc');
  if (toc) {
    var heads = Array.prototype.filter.call(document.querySelectorAll('.content h2[id], .content h3[id]'), function (h) { return !h.closest('[data-no-toc]'); });
    if (heads.length > 2) {
      var title = document.createElement('p'); title.textContent = toc.dataset.title;
      var ul = document.createElement('ul'), links = {};
      heads.forEach(function (h) {
        var li = document.createElement('li'), a = document.createElement('a');
        var clone = h.cloneNode(true);
        clone.querySelectorAll('.anchor').forEach(function (x) { x.remove(); });
        li.className = 'l' + h.tagName.charAt(1);
        a.href = '#' + h.id; a.textContent = clone.textContent.trim();
        links[h.id] = a; li.appendChild(a); ul.appendChild(li);
      });
      toc.appendChild(title); toc.appendChild(ul); toc.hidden = false;
      if ('IntersectionObserver' in window) {
        var io = new IntersectionObserver(function (entries) {
          entries.forEach(function (en) {
            if (!en.isIntersecting) return;
            Object.keys(links).forEach(function (id) { links[id].classList.toggle('active', id === en.target.id); });
          });
        }, { rootMargin: '0px 0px -75% 0px' });
        heads.forEach(function (h) { io.observe(h); });
      }
    }
  }

  function lower(s) { return lang === 'tr' ? s.replace(/I/g, 'ı').replace(/İ/g, 'i').toLowerCase() : s.toLowerCase(); }
  var MAP = { 'ç': 'c', 'ğ': 'g', 'ı': 'i', 'ö': 'o', 'ş': 's', 'ü': 'u', 'İ': 'i' };
  // Aksan katlama: "siparis" yazınca "sipariş" de bulunur.
  function fold(s) { return lower(String(s || '')).replace(/[çğıöşüİ]/g, function (c) { return MAP[c]; }).replace(/̇/g, ''); }

  // Tablo süzgeci: <input id="table-filter">, aynı sayfadaki ilk tabloyu süzer
  var filter = document.getElementById('table-filter');
  if (filter) {
    var tbody = filter.closest('main').querySelector('table tbody');
    if (tbody) filter.addEventListener('input', function () {
      var q = fold(filter.value.trim());
      for (var i = 0; i < tbody.rows.length; i++) tbody.rows[i].hidden = !!q && fold(tbody.rows[i].textContent).indexOf(q) < 0;
    });
  }

  // Arama (Spotlight tarzı pencere). Dizin alanları: t başlık, u adres, d açıklama, g bölüm, k tür, m modül,
  // h alt başlıklar (" | " ile), a başlık çapaları ("|" ile), c ek metin (gövde ya da kolon adları), p öne çıkar.
  var dialog = document.getElementById('spotlight');
  if (!dialog || !dialog.showModal) return;
  var input = document.getElementById('q'), list = document.getElementById('search-results');
  var panel = dialog.querySelector('.sp-body'), preview = dialog.querySelector('.sp-preview'), foot = dialog.querySelector('.sp-foot');
  var text = dialog.dataset;
  var index = null, loading = null, options = [], sel = -1, words = [], query = '';
  var RECENT = 'recent-search';

  if (/Mac|iPhone|iPad/.test(navigator.platform)) {
    document.querySelectorAll('.search-trigger kbd').forEach(function (k) { k.textContent = '⌘ K'; });
    dialog.querySelectorAll('.sp-mod').forEach(function (k) { k.textContent = '⌘'; });
  }

  function load() {
    if (!loading) loading = fetch(text.index).then(function (r) {
      if (!r.ok) throw new Error(r.status);
      return r.json();
    }).then(function (data) {
      index = data.map(prepare);
    }).catch(function (e) { loading = null; throw e; });
    return loading;
  }
  function prepare(x) {
    // Gövde sayfa başlığıyla başlıyorsa özetin başında tekrar etmesin.
    if (x.c && x.t && x.c.indexOf(x.t) === 0) x.c = x.c.slice(x.t.length).replace(/^\s+/, '');
    x._t = fold(x.t); x._d = fold(x.d); x._h = fold(x.h); x._c = ' ' + fold(x.c) + ' ';
    x._hs = x.h ? x.h.split(' | ') : []; x._as = x.a ? x.a.split('|') : [];
    return x;
  }
  // Kardeş siteler de aranır (başlıktaki proje menüsünden okunur, istek gerektirmez).
  var projects = Array.prototype.map.call(document.querySelectorAll('.family-menu a'), function (a) {
    return prepare({ t: a.querySelector('strong').textContent, d: a.querySelector('span').textContent, u: a.href, k: 'proje' });
  });

  function score(x, q) {
    var s = 0;
    if (x._t === q) s += 100; else if (x._t.indexOf(q) === 0) s += 60; else if (x._t.indexOf(q) >= 0) s += 40;
    if (x._c.indexOf(' ' + q + ' ') >= 0) s += 30; else if (q.length > 2 && x._c.indexOf(q) >= 0) s += 8;
    var hit = 0;
    words.forEach(function (w) {
      var found = false;
      if (x._t.indexOf(w) >= 0) { s += 10; found = true; }
      if (x._h.indexOf(w) >= 0) { s += 6; found = true; }
      if (x._h.indexOf('/' + w + ' ') >= 0 || x._h.slice(-w.length - 1) === '/' + w) s += 20;
      if (x._d.indexOf(w) >= 0) { s += 4; found = true; }
      if (w.length > 1 && x._c.indexOf(w) >= 0) { s += 4; found = true; }
      if (found) hit++;
    });
    if (hit < words.length) s = Math.min(s, 3);
    if (s > 3 && (x.k === 'sayfa' || x.p)) s += 5;
    return s;
  }
  // Sorgu bir alt başlığa uyuyorsa sonuç doğrudan o başlığa gider.
  function matchedHead(x) {
    if (!x._as.length || x._t.indexOf(query) >= 0) return -1;
    var best = -1;
    for (var i = 0; i < x._hs.length; i++) {
      var h = fold(x._hs[i]);
      if (h === query || h.slice(-query.length - 1) === '/' + query) return i;
      if (best < 0 && h.indexOf(query) >= 0) best = i;
    }
    return best;
  }
  function matches(s) { var f = fold(s); return words.some(function (w) { return f.indexOf(w) >= 0; }); }
  function snippet(s, before, length) {
    var f = fold(s), at = -1;
    words.some(function (w) { at = f.indexOf(w); return at >= 0; });
    var from = Math.max(0, at - before);
    return (from ? '…' : '') + s.slice(from, from + length) + (s.length > from + length ? '…' : '');
  }
  // Eşleşen kolon adı, açıklama ya da gövdeden kısa bir parça
  function summary(x) {
    if (x.k === 'tablo' && x._t.indexOf(query) < 0 && x.c) {
      var cols = x.c.split(' '), part = '';
      for (var i = 0; i < cols.length; i++) {
        var f = fold(cols[i]);
        if (f === query) { part = cols[i]; break; }
        if (!part && f.indexOf(query) >= 0) part = cols[i];
      }
      if (part) return text.column + ': ' + part + (x.d ? ' — ' + x.d : '');
    }
    if (x.d) return (x.m ? x.m + ' · ' : '') + x.d;
    if (x.k !== 'tablo' && x.c) return snippet(x.c, 30, 90);
    return x.m || '';
  }
  function category(x) {
    if (x.k === 'proje') return text.projects;
    if (x.g) return x.g;
    if (x.k === 'tablo') return text.tables;
    if (x.k === 'modül') return text.modules;
    return text.pages;
  }

  function el(tag, cls, content) { var e = document.createElement(tag); if (cls) e.className = cls; if (content) e.textContent = content; return e; }
  // Eşleşen parçaları <mark> ile yazar. Katlama harf sayısını değiştirirse düz yazar.
  function marked(node, s) {
    s = String(s || '');
    var f = fold(s), ranges = [];
    if (f.length === s.length) words.forEach(function (w) {
      for (var at = f.indexOf(w); at >= 0; at = f.indexOf(w, at + w.length)) ranges.push([at, at + w.length]);
    });
    ranges.sort(function (a, b) { return a[0] - b[0]; });
    var done = 0;
    ranges.forEach(function (r) {
      if (r[1] <= done) return;
      var from = Math.max(r[0], done);
      node.appendChild(document.createTextNode(s.slice(done, from)));
      node.appendChild(el('mark', '', s.slice(from, r[1])));
      done = r[1];
    });
    node.appendChild(document.createTextNode(s.slice(done)));
    return node;
  }
  var ICONS = {
    sayfa: 'M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7zM14 2v4a2 2 0 0 0 2 2h4M8 13h8M8 17h8',
    tablo: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM3 9h18M3 15h18M12 3v18',
    'modül': 'M12 2 2 7l10 5 10-5zM2 17l10 5 10-5M2 12l10 5 10-5',
    dosya: 'M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7zM10 13l-2 2 2 2M14 13l2 2-2 2',
    'başlık': 'M4 9h16M4 15h16M10 3 8 21M16 3l-2 18',
    proje: 'M7 7h10v10M7 17 17 7'
  };
  function icon(kind) {
    var ns = 'http://www.w3.org/2000/svg', span = el('span', 'sp-icon'), svg = document.createElementNS(ns, 'svg'), path = document.createElementNS(ns, 'path');
    [['viewBox', '0 0 24 24'], ['fill', 'none'], ['stroke', 'currentColor'], ['stroke-width', '2'], ['stroke-linecap', 'round'], ['stroke-linejoin', 'round'], ['aria-hidden', 'true']]
      .forEach(function (a) { svg.setAttribute(a[0], a[1]); });
    path.setAttribute('d', ICONS[kind] || ICONS.sayfa);
    svg.appendChild(path); span.appendChild(svg);
    return span;
  }

  function showPreview(o) {
    preview.textContent = ''; preview.scrollTop = 0;
    var x = o.entry;
    preview.appendChild(icon(o.kind));
    preview.appendChild(marked(el('h2'), x ? x.t : o.title));
    preview.appendChild(el('p', 'sp-kind', o.group));
    var desc = x ? x.d : o.sub;
    if (desc) preview.appendChild(marked(el('p'), desc));
    if (!x || x.k === 'proje') { if (x) preview.appendChild(el('p', 'sp-snippet', x.u)); return; }
    var ul;
    if (x.k === 'tablo' && x.c) {
      var cols = x.c.split(' ').filter(Boolean);
      cols.sort(function (a, b) { return matches(b) - matches(a); });
      preview.appendChild(el('h3', '', text.columns + ' (' + cols.length + ')'));
      ul = el('ul', 'sp-chips');
      cols.slice(0, 40).forEach(function (c) { ul.appendChild(marked(el('li'), c)); });
      if (cols.length > 40) ul.appendChild(el('li', '', '…'));
      preview.appendChild(ul);
    } else if (x._hs.length) {
      var heads = x._hs.map(function (h, i) { return [h, x._as[i]]; });
      heads.sort(function (a, b) { return matches(b[0]) - matches(a[0]); });
      preview.appendChild(el('h3', '', text.headings));
      ul = el('ul');
      heads.slice(0, 12).forEach(function (h) {
        var li = el('li'), n = el(h[1] ? 'a' : 'span');
        if (h[1]) { n.href = x.u + '#' + h[1]; n.tabIndex = -1; n.addEventListener('click', function (e) { follow(e, { url: n.getAttribute('href'), title: h[0], sub: x.t, group: o.group, kind: 'başlık' }); }); }
        li.appendChild(marked(n, h[0])); ul.appendChild(li);
      });
      preview.appendChild(ul);
    } else if (x.c) {
      preview.appendChild(marked(el('p', 'sp-snippet'), words.length ? snippet(x.c, 120, 420) : x.c.slice(0, 420)));
    }
  }

  function remember(o) {
    try {
      var items = recent().filter(function (r) { return r.url !== o.url; });
      items.unshift({ url: o.url, title: o.title, sub: o.sub, group: o.group, kind: o.kind });
      localStorage.setItem(RECENT, JSON.stringify(items.slice(0, 6)));
    } catch (e) {}
  }
  function recent() {
    try {
      var items = JSON.parse(localStorage.getItem(RECENT) || '[]');
      return Array.isArray(items) ? items.filter(function (r) { return r && typeof r.url === 'string' && /^(\/(?!\/)|https:\/\/)/.test(r.url) && typeof r.title === 'string'; }) : [];
    } catch (e) { return []; }
  }
  // Tıklamada sonucu kaydeder; yeni sekmede açılmıyorsa pencereyi kapatır.
  function follow(e, o) {
    remember(o);
    if (!(e.ctrlKey || e.metaKey || e.shiftKey)) dialog.close();
  }

  function select(i, scroll) {
    if (sel >= 0 && options[sel]) options[sel].node.setAttribute('aria-selected', 'false');
    sel = i;
    var o = options[sel];
    if (!o) { input.removeAttribute('aria-activedescendant'); return; }
    o.node.setAttribute('aria-selected', 'true');
    input.setAttribute('aria-activedescendant', o.node.id);
    if (scroll) { if (sel === 0) list.scrollTop = 0; else o.node.scrollIntoView({ block: 'nearest' }); }
    showPreview(o);
  }
  function addGroup(title, items, cls) {
    var group = el('div', cls);
    group.setAttribute('role', 'group');
    group.setAttribute('aria-label', title);
    var label = el('p', 'sp-group-title', title);
    label.setAttribute('aria-hidden', 'true');
    group.appendChild(label);
    items.forEach(function (o) {
      var i = options.length, a = el('a', 'sp-item'), body = el('span', 'sp-text');
      a.id = 'sp-' + i; a.href = o.url; a.tabIndex = -1;
      a.setAttribute('role', 'option'); a.setAttribute('aria-selected', 'false');
      a.appendChild(icon(o.kind));
      body.appendChild(marked(el('span', 'sp-title'), o.title));
      if (o.sub) body.appendChild(marked(el('span', 'sp-sub'), o.sub));
      a.appendChild(body);
      a.addEventListener('mousemove', function () { if (sel !== i) select(i, false); });
      a.addEventListener('click', function (e) { follow(e, o); });
      o.node = a; o.groupIndex = list.children.length;
      options.push(o); group.appendChild(a);
    });
    list.appendChild(group);
  }
  function reset() { list.textContent = ''; preview.textContent = ''; options = []; sel = -1; input.removeAttribute('aria-activedescendant'); }
  function show(visible, empty) {
    panel.hidden = !visible;
    foot.hidden = !visible || empty;
    panel.classList.toggle('is-empty', !!empty);
    input.setAttribute('aria-expanded', String(visible && !empty));
  }
  function message(s) { reset(); list.appendChild(el('p', 'sp-empty', s)); show(true, true); }

  function option(x, group) {
    var hi = matchedHead(x);
    return {
      entry: x, group: group,
      kind: hi >= 0 ? 'başlık' : x.k,
      url: hi >= 0 ? x.u + '#' + x._as[hi] : x.u,
      title: hi >= 0 ? x._hs[hi] : x.t,
      sub: hi >= 0 ? x.t + (x.d ? ' — ' + x.d : '') : summary(x)
    };
  }
  function renderRecent() {
    reset();
    var items = recent().map(function (r) {
      var base = r.url.split('#')[0];
      var hit = (index || []).concat(projects).filter(function (x) { return x.u === base; })[0];
      return { url: r.url, title: r.title, sub: r.sub, group: r.group, kind: r.kind, entry: hit };
    });
    if (!items.length) { show(false); return; }
    addGroup(text.recent, items);
    show(true); select(0, true);
  }
  function renderResults() {
    reset();
    var found = [];
    index.concat(projects).forEach(function (x) { var s = score(x, query); if (s > 3) found.push([s, x]); });
    // Eşit puanda önce bu sitenin sayfaları gelir.
    found.sort(function (a, b) { return b[0] - a[0] || (a[1].k === 'proje') - (b[1].k === 'proje') || a[1].t.localeCompare(b[1].t, lang); });
    if (!found.length) { message(body.dataset.empty); return; }
    var top = found.shift()[1], order = [], groups = {};
    found.forEach(function (f) {
      var name = category(f[1]);
      if (!groups['_' + name]) { groups['_' + name] = []; order.push(name); }
      groups['_' + name].push(f[1]);
    });
    addGroup(text.top, [option(top, category(top))], 'sp-top');
    // Tek bölüm varsa uzun liste, birden çok bölümde her birinden en çok altı sonuç.
    var limit = order.length > 1 ? 6 : 40, total = 0;
    order.forEach(function (name) {
      if (total >= 40) return;
      var items = groups['_' + name].slice(0, Math.min(limit, 40 - total)).map(function (x) { return option(x, name); });
      total += items.length;
      addGroup(name, items);
    });
    show(true); select(0, true);
  }
  function update() {
    var value = input.value;
    query = fold(value.trim());
    words = query.split(/\s+/).filter(Boolean);
    if (!query) renderRecent();
    load().then(function () {
      if (input.value !== value) return;
      if (query) renderResults(); else renderRecent();
    }, function () { if (input.value === value && query) message(text.error); });
  }

  function open() {
    if (dialog.open) return;
    closeNav();
    if (family) family.open = false;
    dialog.showModal();
    input.focus(); input.select();
    update();
  }
  function move(step) {
    if (options.length) select((sel + step + options.length) % options.length, true);
  }
  // Ctrl/⌘ + ok: önceki ya da sonraki bölümün ilk sonucu
  function jump(step) {
    if (!options.length) return;
    var current = options[sel].groupIndex, count = list.children.length, target = (current + step + count) % count;
    for (var i = 0; i < options.length; i++) if (options[i].groupIndex === target) { select(i, true); return; }
  }

  document.querySelectorAll('.search-trigger').forEach(function (b) {
    b.addEventListener('click', function (e) { e.stopPropagation(); open(); });
    b.addEventListener('pointerenter', function () { load().catch(function () {}); });
  });
  input.addEventListener('input', update);
  input.addEventListener('keydown', function (e) {
    if (e.isComposing) return;
    var mod = e.ctrlKey || e.metaKey;
    if (e.key === 'ArrowDown') { e.preventDefault(); if (mod) jump(1); else move(1); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); if (mod) jump(-1); else move(-1); }
    else if (e.key === 'Tab') { e.preventDefault(); move(e.shiftKey ? -1 : 1); }
    else if (e.key === 'Enter') {
      var o = options[sel];
      if (!o) return;
      e.preventDefault(); remember(o);
      if (mod) window.open(o.url, '_blank', 'noopener');
      else { dialog.close(); location.assign(o.url); }
    }
  });
  // Esc önce yazılanı siler, kutu boşsa pencereyi kapatır.
  dialog.addEventListener('keydown', function (e) {
    if (e.key !== 'Escape') return;
    e.preventDefault(); e.stopPropagation();
    if (input.value) { input.value = ''; update(); input.focus(); } else dialog.close();
  });
  dialog.querySelector('.sp-close').addEventListener('click', function () { dialog.close(); });
  dialog.addEventListener('click', function (e) { if (e.target === dialog) dialog.close(); });
  document.addEventListener('keydown', function (e) {
    if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      if (dialog.open) dialog.close(); else open();
    } else if (e.key === '/' && !dialog.open && !e.ctrlKey && !e.metaKey && (document.activeElement === input || !/INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName))) {
      e.preventDefault(); open();
    }
  });
})();
