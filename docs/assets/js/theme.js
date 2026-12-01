// bahadirdogru.com ailesi, ortak betik: tema, menüler, kod kopyalama, "bu sayfada", tablo süzgeci ve arama.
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

  // Arama. Dizin alanları: t başlık, u adres, d açıklama, g/k etiket, m modül,
  // h alt başlıklar (" | " ile), a başlık çapaları ("|" ile), c ek metin (gövde ya da kolon adları), p öne çıkar.
  var input = document.getElementById('q'), list = document.getElementById('search-results');
  if (!input || !list) return;
  var index = null, loading = null, sel = -1;
  function load() {
    if (!loading) loading = fetch(input.dataset.index).then(function (r) {
      if (!r.ok) throw new Error(r.status);
      return r.json();
    }).then(function (data) {
      index = data.map(function (x) {
        x._t = fold(x.t); x._d = fold(x.d); x._h = fold(x.h); x._c = ' ' + fold(x.c) + ' ';
        x._hs = x.h ? x.h.split(' | ') : []; x._as = x.a ? x.a.split('|') : [];
        return x;
      });
    }).catch(function (e) { loading = null; throw e; });
    return loading;
  }
  function score(x, q, words) {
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
  function matchedHead(x, q) {
    if (!x._as.length || x._t.indexOf(q) >= 0) return -1;
    var best = -1;
    for (var i = 0; i < x._hs.length; i++) {
      var h = fold(x._hs[i]);
      if (h === q || h.slice(-q.length - 1) === '/' + q) return i;
      if (best < 0 && h.indexOf(q) >= 0) best = i;
    }
    return best;
  }
  // Eşleşen kolon adı ya da gövdeden kısa bir parça
  function detail(x, q, words) {
    if (x.k === 'tablo' && x._t.indexOf(q) < 0 && x.c) {
      var cols = x.c.split(' '), part = '';
      for (var i = 0; i < cols.length; i++) {
        var f = fold(cols[i]);
        if (f === q) { part = cols[i]; break; }
        if (!part && f.indexOf(q) >= 0) part = cols[i];
      }
      if (part) return 'Kolon: ' + part + (x.d ? ' — ' + x.d : '');
    }
    if (x.d) return (x.m ? x.m + ' · ' : '') + x.d;
    if (x.k !== 'tablo' && x.c) {
      var at = lower(x.c).indexOf(lower(words[0]));
      if (at < 0) return x.c.slice(0, 90);
      var from = Math.max(0, at - 30);
      return (from ? '…' : '') + x.c.slice(from, from + 110);
    }
    return x.m || '';
  }
  function el(tag, cls, text) { var e = document.createElement(tag); if (cls) e.className = cls; if (text) e.textContent = text; return e; }
  function render(value) {
    var q = fold(value.trim());
    list.textContent = ''; sel = -1;
    if (!q) { list.hidden = true; return; }
    var words = q.split(/\s+/).filter(Boolean);
    var res = [];
    index.forEach(function (x) { var s = score(x, q, words); if (s > 3) res.push([s, x]); });
    res.sort(function (a, b) { return b[0] - a[0] || a[1].t.localeCompare(b[1].t, lang); });
    res.slice(0, 30).forEach(function (r) {
      var x = r[1], hi = matchedHead(x, q);
      var li = el('li'), a = el('a');
      li.setAttribute('role', 'option');
      a.href = hi >= 0 ? x.u + '#' + x._as[hi] : x.u;
      if (x.g || x.k) a.appendChild(el('span', 'k', x.g || x.k));
      a.appendChild(document.createTextNode(hi >= 0 ? x._hs[hi] : x.t));
      var d = hi >= 0 ? x.t + (x.d ? ' — ' + x.d : '') : detail(x, q, words);
      if (d) a.appendChild(el('span', 'd', d));
      li.appendChild(a); list.appendChild(li);
    });
    if (!res.length) list.appendChild(el('li', 'empty', body.dataset.empty));
    list.hidden = false;
  }
  function move(step) {
    var items = list.querySelectorAll('li[role="option"]');
    if (!items.length) return;
    if (sel >= 0) items[sel].removeAttribute('aria-selected');
    sel = sel < 0 && step < 0 ? items.length - 1 : (sel + step + items.length) % items.length;
    items[sel].setAttribute('aria-selected', 'true');
    items[sel].scrollIntoView({ block: 'nearest' });
  }
  function search() { var v = input.value; load().then(function () { if (input.value === v) render(v); }, function () {}); }
  input.addEventListener('focus', function () { load().catch(function () {}); if (input.value) search(); });
  input.addEventListener('input', search);
  input.addEventListener('keydown', function (e) {
    if (e.key === 'ArrowDown') { e.preventDefault(); move(1); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); move(-1); }
    else if (e.key === 'Enter') {
      var a = list.querySelectorAll('li[role="option"] a')[sel >= 0 ? sel : 0];
      if (a) { e.preventDefault(); list.hidden = true; location.href = a.getAttribute('href'); }
    }
    else if (e.key === 'Escape') { list.hidden = true; input.blur(); }
  });
  document.addEventListener('keydown', function (e) {
    if (e.key === '/' && !e.ctrlKey && !e.metaKey && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName)) { e.preventDefault(); input.focus(); }
  });
  document.addEventListener('click', function (e) { if (!e.target.closest('.search')) list.hidden = true; });
})();
