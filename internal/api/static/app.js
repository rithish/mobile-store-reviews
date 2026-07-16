function pick(obj, snake, pascal) {
  const v = obj[snake];
  return v !== undefined && v !== null ? v : obj[pascal];
}

function normalizeTrend(t) {
  return {
    dimension: pick(t, 'dimension', 'Dimension') || '',
    label: pick(t, 'label', 'Label') || '',
    status: pick(t, 'status', 'Status') || '',
    severity: pick(t, 'severity', 'Severity') || '',
    pct_change: Number(pick(t, 'pct_change', 'PctChange')) || 0,
    current_value: Number(pick(t, 'current_value', 'CurrentValue')) || 0,
    baseline_value: Number(pick(t, 'baseline_value', 'BaselineValue')) || 0,
    z_score: Number(pick(t, 'z_score', 'ZScore')) || 0,
    window_days: pick(t, 'window_days', 'WindowDays') || 0,
    baseline_days: pick(t, 'baseline_days', 'BaselineDays') || 0,
  };
}

function normalizeMetric(m) {
  return {
    day: pick(m, 'day', 'Day') || '',
    dimension: pick(m, 'dimension', 'Dimension') || '',
    label: pick(m, 'label', 'Label') ?? '',
    avg_rating: Number(pick(m, 'avg_rating', 'AvgRating')) || 0,
  };
}

function normalizeTrends(list) {
  return (list || []).map(normalizeTrend);
}

async function putJSON(path, body) {
  const res = await fetch(path, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err.error || path + ' ' + res.status);
  }
  return res.json();
}

async function getJSON(path) {
  const res = await fetch(path);
  if (!res.ok) throw new Error(path + ' ' + res.status);
  return res.json();
}

function el(tag, cls, text) {
  const n = document.createElement(tag);
  if (cls) n.className = cls;
  if (text != null) n.textContent = text;
  return n;
}

const routes = [
  { path: '/', label: 'Overview', render: renderOverview },
  { path: '/trends', label: 'Trends', render: renderTrendsPage },
  { path: '/reviews', label: 'Reviews', render: renderReviewsPage },
  { path: '/reports', label: 'Reports', render: renderReportsPage },
];

function currentPath() {
  const p = window.location.pathname;
  return routes.find((r) => r.path === p) ? p : '/';
}

function renderNav() {
  const nav = document.getElementById('nav');
  nav.innerHTML = '';
  const here = currentPath();
  for (const r of routes) {
    const a = el('a', here === r.path ? 'active' : '', r.label);
    a.href = r.path;
    a.addEventListener('click', (e) => {
      e.preventDefault();
      history.pushState(null, '', r.path);
      route();
    });
    nav.appendChild(a);
  }
}

function showError(root, msg) {
  root.innerHTML = '';
  root.appendChild(el('div', 'error', msg));
}

function renderKPIs(root, o) {
  const cards = el('div', 'cards');
  const items = [
    ['Total reviews', o.total_reviews],
    ['Avg rating', o.avg_rating.toFixed(2)],
    ['Active spikes', o.active_spikes, o.active_spikes > 0],
    ['Last 7 days', o.reviews_last_7d],
  ];
  for (const [label, value, accent] of items) {
    const card = el('div', 'card');
    card.appendChild(el('div', 'label', label));
    card.appendChild(el('div', accent ? 'value accent' : 'value', String(value)));
    cards.appendChild(card);
  }
  root.appendChild(cards);
}

function renderRatingChart(root, metrics) {
  const daily = (metrics || []).map(normalizeMetric)
    .filter((m) => m.dimension === 'total' && m.label === '')
    .sort((a, b) => a.day.localeCompare(b.day))
    .slice(-30);
  if (!daily.length) return;

  const wrap = el('div', 'chart-wrap');
  wrap.appendChild(el('h2', null, 'Avg rating (last 30 days)'));
  const svgNS = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(svgNS, 'svg');
  svg.setAttribute('viewBox', '0 0 400 120');
  const pad = 20;
  const w = 400 - pad * 2;
  const h = 120 - pad * 2;
  const ratings = daily.map((d) => d.avg_rating || 0);
  const minR = Math.max(0, Math.min(...ratings) - 0.3);
  const maxR = Math.min(5, Math.max(...ratings) + 0.3);
  const pts = ratings.map((r, i) => {
    const x = pad + (i / Math.max(1, ratings.length - 1)) * w;
    const y = pad + h - ((r - minR) / (maxR - minR || 1)) * h;
    return `${x},${y}`;
  });
  const poly = document.createElementNS(svgNS, 'polyline');
  poly.setAttribute('fill', 'none');
  poly.setAttribute('stroke', '#d84e55');
  poly.setAttribute('stroke-width', '2');
  poly.setAttribute('points', pts.join(' '));
  svg.appendChild(poly);
  wrap.appendChild(svg);
  root.appendChild(wrap);
}

function trendsTable(trends, compact) {
  if (!trends.length) {
    const p = el('p', 'muted');
    p.style.padding = '1rem';
    p.textContent = 'No spikes.';
    return p;
  }
  const table = el('table');
  const head = el('tr');
  const cols = compact
    ? ['Label', 'Severity', 'Change', 'Rate']
  : ['Dimension', 'Label', 'Status', 'Severity', 'Change', 'Recent', 'Baseline'];
  cols.forEach((c) => head.appendChild(el('th', null, c)));
  table.appendChild(head);
  for (const raw of trends) {
    const t = normalizeTrend(raw);
    const row = el('tr');
    if (!compact) row.appendChild(el('td', null, t.dimension));
    row.appendChild(el('td', null, t.label));
    if (!compact) row.appendChild(el('td', null, t.status));
    row.appendChild(el('td', null, t.severity));
    row.appendChild(el('td', null, Math.round(t.pct_change) + '%'));
    row.appendChild(el('td', null, (t.current_value * 100).toFixed(2) + '%'));
    if (!compact) row.appendChild(el('td', null, (t.baseline_value * 100).toFixed(2) + '%'));
    table.appendChild(row);
  }
  const panel = el('div', 'panel');
  panel.appendChild(table);
  return panel;
}

async function renderOverview(root) {
  const [overview, trendsRes, reviewsRes, metricsRes] = await Promise.all([
    getJSON('/api/overview'),
    getJSON('/api/trends?status=active'),
    getJSON('/api/reviews?limit=10'),
    getJSON('/api/metrics/daily?limit=200'),
  ]);
  renderKPIs(root, overview);
  renderRatingChart(root, metricsRes.metrics || []);
  root.appendChild(el('h2', null, 'Active spikes'));
  root.appendChild(trendsTable(normalizeTrends(trendsRes.trends), true));
  root.appendChild(el('h2', null, 'Recent reviews'));
  root.appendChild(reviewsTable(reviewsRes.reviews || []));
}

async function renderTrendsPage(root) {
  root.appendChild(el('h2', null, 'Spike trends'));
  const res = await getJSON('/api/trends');
  const trends = normalizeTrends(res.trends);
  if (!trends.length) {
    root.appendChild(el('p', 'muted', 'No trends recorded yet. Run --analyze.'));
    return;
  }
  const panel = el('div', 'panel');
  for (const t of trends) {
    const card = el('div', 'trend-card');
    const head = el('div', 'trend-head');
    head.appendChild(el('h3', null, `${t.dimension} / ${t.label}`));
    head.appendChild(el('span', `badge ${t.severity}`, t.severity));
    head.appendChild(el('span', `badge ${t.status === 'resolved' ? 'resolved' : ''}`, t.status));
    card.appendChild(head);
    card.appendChild(el('p', 'muted',
      `Recent ${(t.current_value * 100).toFixed(2)}% vs baseline ${(t.baseline_value * 100).toFixed(2)}% ` +
      `(${Math.round(t.pct_change)}% change, z=${t.z_score.toFixed(1)}) · ${t.window_days}d / ${t.baseline_days}d window`
    ));
    if (t.status === 'active') {
      const ex = await getJSON(`/api/reviews?theme=${encodeURIComponent(t.label)}&limit=3`);
      const ul = el('ul', 'examples');
      for (const r of ex.reviews || []) {
        const text = (r.title || r.body || '').slice(0, 120);
        ul.appendChild(el('li', null, `${r.rating}★ — ${text}`));
      }
      if (ul.children.length) {
        card.appendChild(el('div', 'label', 'Example reviews'));
        card.appendChild(ul);
      }
    }
    panel.appendChild(card);
  }
  root.appendChild(panel);
}

let reviewsOffset = 0;

function reviewsTable(reviews) {
  return buildReviewsTable(reviews, null, null);
}

function buildReviewsTable(reviews, labels, onSaved) {
  if (!reviews.length) {
    const p = el('p', 'muted');
    p.style.padding = '1rem';
    p.textContent = 'No reviews.';
    return p;
  }
  const table = el('table');
  const head = el('tr');
  const cols = ['Store', 'Rating', 'Type', 'Themes', 'Review', 'Date'];
  if (labels) cols.push('');
  cols.forEach((h) => head.appendChild(el('th', null, h)));
  table.appendChild(head);
  for (const r of reviews) {
    const row = el('tr');
    row.appendChild(el('td', null, r.store));
    row.appendChild(el('td', null, r.rating + '★'));
    const typeCell = el('td', null, r.type);
    if (r.type_source === 'human') {
      typeCell.appendChild(el('span', 'tag', 'human'));
    }
    row.appendChild(typeCell);
    const themes = el('td');
    (r.themes || []).forEach((th) => themes.appendChild(el('span', 'tag', th)));
    row.appendChild(themes);
    row.appendChild(el('td', 'review-body', r.title || r.body));
    row.appendChild(el('td', 'muted', (r.created_at || '').slice(0, 10)));
    if (labels) {
      const btn = el('button', null, 'Correct');
      btn.addEventListener('click', () => openTagEditor(r, labels, onSaved));
      const td = el('td');
      td.appendChild(btn);
      row.appendChild(td);
    }
    table.appendChild(row);
  }
  const panel = el('div', 'panel');
  panel.appendChild(table);
  return panel;
}

function openTagEditor(review, labels, onSaved) {
  const backdrop = el('div', 'modal-backdrop');
  const box = el('div', 'modal');
  box.appendChild(el('h3', null, 'Correct tags (human ground truth)'));
  box.appendChild(el('p', 'muted', (review.title || review.body || '').slice(0, 120)));

  const typeSel = el('select');
  labels.types.forEach((t) => {
    const o = el('option', null, t);
    o.value = t;
    if (t === review.type) o.selected = true;
    typeSel.appendChild(o);
  });
  box.appendChild(el('label', 'field-label', 'Type'));
  box.appendChild(typeSel);

  const themeBox = el('div', 'theme-checks');
  const checks = {};
  labels.themes.forEach((th) => {
    const lbl = el('label', 'check-label');
    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.value = th;
    cb.checked = (review.themes || []).includes(th);
    checks[th] = cb;
    lbl.appendChild(cb);
    lbl.appendChild(document.createTextNode(' ' + th));
    themeBox.appendChild(lbl);
  });
  box.appendChild(el('label', 'field-label', 'Themes'));
  box.appendChild(themeBox);

  const actions = el('div', 'toolbar');
  const save = el('button', null, 'Save');
  const cancel = el('button', null, 'Cancel');
  actions.appendChild(save);
  actions.appendChild(cancel);
  box.appendChild(actions);
  backdrop.appendChild(box);
  document.body.appendChild(backdrop);

  cancel.addEventListener('click', () => backdrop.remove());
  backdrop.addEventListener('click', (e) => { if (e.target === backdrop) backdrop.remove(); });
  save.addEventListener('click', async () => {
    const themes = labels.themes.filter((th) => checks[th].checked);
    try {
      await putJSON(`/api/reviews/${review.id}/tags`, { type: typeSel.value, themes });
      backdrop.remove();
      if (onSaved) onSaved();
    } catch (e) {
      alert(e.message);
    }
  });
}

async function renderReviewsPage(root) {
  root.appendChild(el('h2', null, 'Review explorer'));
  const labels = await getJSON('/api/labels');
  const toolbar = el('div', 'toolbar');
  const storeSel = el('select');
  [['', 'All stores'], ['google_play', 'Google Play'], ['app_store', 'App Store']].forEach(([v, l]) => {
    const o = el('option', null, l);
    o.value = v;
    storeSel.appendChild(o);
  });
  const themeIn = el('select');
  [['', 'All themes'], ['payment', 'payment'], ['login_auth', 'login_auth'],
    ['refund_cancellation', 'refund_cancellation']].forEach(([v, l]) => {
    const o = el('option', null, l);
    o.value = v;
    themeIn.appendChild(o);
  });
  const loadBtn = el('button', null, 'Apply filters');
  toolbar.appendChild(storeSel);
  toolbar.appendChild(themeIn);
  toolbar.appendChild(loadBtn);
  root.appendChild(toolbar);

  const listRoot = el('div');
  root.appendChild(listRoot);

  const pager = el('div', 'toolbar');
  const prev = el('button', null, '← Prev');
  const next = el('button', null, 'Next →');
  pager.appendChild(prev);
  pager.appendChild(next);
  root.appendChild(pager);

  async function load() {
    const q = new URLSearchParams({ limit: '50', offset: String(reviewsOffset) });
    if (storeSel.value) q.set('store', storeSel.value);
    if (themeIn.value) q.set('theme', themeIn.value);
    const res = await getJSON('/api/reviews?' + q);
    listRoot.innerHTML = '';
    listRoot.appendChild(buildReviewsTable(res.reviews || [], labels, load));
  }

  loadBtn.addEventListener('click', () => { reviewsOffset = 0; load(); });
  prev.addEventListener('click', () => { reviewsOffset = Math.max(0, reviewsOffset - 50); load(); });
  next.addEventListener('click', () => { reviewsOffset += 50; load(); });
  await load();
}

async function renderReportsPage(root) {
  root.appendChild(el('h2', null, 'Weekly digests'));
  const res = await getJSON('/api/reports?limit=20');
  const reports = res.reports || [];
  if (!reports.length) {
    root.appendChild(el('p', 'muted', 'No reports yet. Run: go run . --report --config config.toml'));
    return;
  }
  const list = el('div', 'panel');
  const table = el('table');
  const head = el('tr');
  ['Title', 'Period', 'Generated', ''].forEach((h) => head.appendChild(el('th', null, h)));
  table.appendChild(head);
  for (const r of reports) {
    const row = el('tr');
    row.appendChild(el('td', null, r.title));
    row.appendChild(el('td', null, `${r.period_start} → ${r.period_end}`));
    row.appendChild(el('td', 'muted', (r.created_at || '').slice(0, 16).replace('T', ' ')));
    const link = el('a', null, 'View');
    link.href = `/api/reports/${r.id}?format=html`;
    link.target = '_blank';
    link.style.color = 'var(--link)';
    const td = el('td');
    td.appendChild(link);
    row.appendChild(td);
    table.appendChild(row);
  }
  list.appendChild(table);
  root.appendChild(list);
}

async function route() {
  renderNav();
  const app = document.getElementById('app');
  app.innerHTML = '';
  const path = currentPath();
  const r = routes.find((x) => x.path === path) || routes[0];
  try {
    await r.render(app);
  } catch (e) {
    showError(app, 'Failed to load: ' + e.message);
  }
}

window.addEventListener('popstate', route);
route();
