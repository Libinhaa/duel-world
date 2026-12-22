// ==================== DECK SHUFFLE & CARD DRAW ANIMATIONS ====================
(function () {
  const CARD_BACK = 'assets/card-back.jpg?v=ygo';
  let activeNodes = [];
  let fxTimers = [];

  function track(node, ms) {
    activeNodes.push(node);
    const tid = setTimeout(() => {
      node.remove();
      activeNodes = activeNodes.filter(n => n !== node);
    }, ms);
    fxTimers.push(tid);
  }

  function clear() {
    clearPreviewArrow();
    fxTimers.forEach(id => clearTimeout(id));
    fxTimers = [];
    activeNodes.forEach(n => n.remove());
    activeNodes = [];
  }

  function getDeckRect(isOpp = false) {
    const stage = document.getElementById('duelStage');
    const youBadge = document.getElementById('youDeckBadge');
    if (!isOpp && youBadge) {
      const zone = youBadge.closest('.deck-zone') || youBadge;
      const r = zone.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) return r;
    }
    if (stage) {
      const sr = stage.getBoundingClientRect();
      return isOpp
        ? { left: sr.left + sr.width * 0.14, top: sr.top + sr.height * 0.18, width: 52, height: 74 }
        : { left: sr.right - sr.width * 0.16, top: sr.bottom - sr.height * 0.24, width: 52, height: 74 };
    }
    return { left: window.innerWidth * 0.72, top: window.innerHeight * 0.62, width: 52, height: 74 };
  }

  function getHandCenterRect(isOpp = false) {
    const hand = document.getElementById('manualHandTray');
    const stage = document.getElementById('duelStage');
    if (!isOpp && hand && !hand.classList.contains('hidden')) {
      const r = hand.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        return { left: r.left + r.width / 2 - 26, top: r.top + r.height / 2 - 36, width: 52, height: 74 };
      }
    }
    if (stage) {
      const sr = stage.getBoundingClientRect();
      return isOpp
        ? { left: sr.left + sr.width / 2 - 26, top: sr.top + 18, width: 52, height: 74 }
        : { left: sr.left + sr.width / 2 - 26, top: sr.bottom - 88, width: 52, height: 74 };
    }
    return { left: window.innerWidth / 2 - 26, top: window.innerHeight * 0.72, width: 52, height: 74 };
  }

  function playDeckPulse(isOpp = false) {
    const youBadge = document.getElementById('youDeckBadge');
    const zone = !isOpp && youBadge ? youBadge.closest('.deck-zone') : null;
    if (!zone) return;
    zone.classList.remove('deck-fx-pulse');
    void zone.offsetWidth;
    zone.classList.add('deck-fx-pulse');
    const tid = setTimeout(() => zone.classList.remove('deck-fx-pulse'), 620);
    fxTimers.push(tid);
  }

  function shuffle(opts = {}) {
    const fast = !!opts.fast;
    const stage = document.getElementById('duelStage');
    if (!stage || document.hidden) return;
    const sr = stage.getBoundingClientRect();
    if (sr.width === 0 || sr.height === 0) return;

    const wrap = document.createElement('div');
    wrap.className = `dw-shuffle-overlay ${fast ? 'fast' : ''}`;
    wrap.style.left = `${sr.left + sr.width / 2}px`;
    wrap.style.top = `${sr.top + sr.height * 0.48}px`;

    const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    const label = lang.startsWith('pt') ? 'EMBARALHANDO...' : lang.startsWith('es') ? 'BARAJANDO...' : 'SHUFFLING...';

    wrap.innerHTML = `
      <div class="dw-shuffle-stack">
        ${[0, 1, 2, 3, 4, 5].map(i => `
          <div class="dw-shuffle-card sc-${i}">
            <img src="${CARD_BACK}" alt="" />
          </div>
        `).join('')}
      </div>
      <div class="dw-shuffle-label">${label}</div>
    `;
    document.body.appendChild(wrap);
    playDeckPulse(false);
    track(wrap, fast ? 560 : 920);
  }

  function draw(count = 1, opts = {}) {
    const isOpp = !!opts.isOpp;
    const fast = !!opts.fast;
    const n = Math.max(1, Math.min(5, Number(count) || 1));
    if (document.hidden) return;

    const from = getDeckRect(isOpp);
    const to = getHandCenterRect(isOpp);
    playDeckPulse(isOpp);

    const dur = fast ? 340 : 480;
    const stagger = fast ? 65 : 105;

    for (let i = 0; i < n; i++) {
      const spreadX = (i - (n - 1) / 2) * 34;
      const dx = (to.left + spreadX) - from.left;
      const dy = to.top - from.top;

      const card = document.createElement('div');
      card.className = `dw-draw-card ${isOpp ? 'opp' : 'you'}`;
      card.style.left = `${from.left}px`;
      card.style.top = `${from.top}px`;
      card.style.width = `${Math.max(44, Math.min(62, from.width || 52))}px`;
      card.style.height = `${Math.max(62, Math.min(88, from.height || 74))}px`;
      card.style.setProperty('--dx', `${dx}px`);
      card.style.setProperty('--dy', `${dy}px`);
      card.style.animationDuration = `${dur}ms`;
      card.style.animationDelay = `${i * stagger}ms`;
      card.innerHTML = `<img src="${CARD_BACK}" alt="" />`;
      document.body.appendChild(card);
      track(card, dur + i * stagger + 80);
    }
  }

  let previewArrowEl = null;
  let arrowCounter = 0;

  function getElCenter(target) {
    const el = typeof target === 'string' ? document.getElementById(target) : target;
    if (!el) return null;
    const r = el.getBoundingClientRect();
    if (r.width === 0 || r.height === 0) return null;
    return { x: r.left + r.width / 2, y: r.top + r.height / 2, w: r.width, h: r.height };
  }

  function clearPreviewArrow() {
    if (previewArrowEl) {
      previewArrowEl.remove();
      previewArrowEl = null;
    }
  }

  function buildArrowSVG(from, to, opts = {}) {
    const id = `dwArr_${++arrowCounter}`;
    const kind = opts.kind || 'attack'; // attack | direct | spell | destroy | buff | heal | trap | preview
    const label = opts.label || '';
    const palette = {
      attack:  { a: '#f5b935', b: '#ef4444', bg: 'rgba(127, 29, 29, 0.92)', glow: 'rgba(239, 68, 68, 0.6)' },
      direct:  { a: '#fde047', b: '#ff3b30', bg: 'rgba(153, 27, 27, 0.95)', glow: 'rgba(255, 59, 48, 0.72)' },
      spell:   { a: '#7dd3fc', b: '#0284c7', bg: 'rgba(12, 74, 110, 0.92)', glow: 'rgba(56, 189, 248, 0.65)' },
      destroy: { a: '#fb923c', b: '#dc2626', bg: 'rgba(127, 29, 29, 0.94)', glow: 'rgba(248, 113, 113, 0.68)' },
      buff:    { a: '#fef08a', b: '#d97706', bg: 'rgba(120, 53, 15, 0.94)', glow: 'rgba(245, 185, 53, 0.68)' },
      heal:    { a: '#86efac', b: '#16a34a', bg: 'rgba(20, 83, 45, 0.94)', glow: 'rgba(34, 197, 94, 0.65)' },
      trap:    { a: '#e879f9', b: '#7e22ce', bg: 'rgba(88, 28, 135, 0.94)', glow: 'rgba(168, 85, 247, 0.7)' },
      preview: { a: '#fde047', b: '#cfa146', bg: 'rgba(28, 20, 10, 0.9)', glow: 'rgba(245, 185, 53, 0.45)' },
    }[kind] || { a: '#f5b935', b: '#ef4444', bg: 'rgba(127, 29, 29, 0.92)', glow: 'rgba(239, 68, 68, 0.6)' };

    const dx = to.x - from.x;
    const dy = to.y - from.y;
    const dist = Math.hypot(dx, dy) || 1;
    // Slight perpendicular curve so opposing/adjacent arrows read cleanly like Master Duel
    const curveAmt = Math.min(48, Math.max(18, dist * 0.14));
    const nx = -dy / dist;
    const ny = dx / dist;
    const cx = (from.x + to.x) / 2 + nx * curveAmt;
    const cy = (from.y + to.y) / 2 + ny * curveAmt;
    const d = `M ${from.x.toFixed(1)} ${from.y.toFixed(1)} Q ${cx.toFixed(1)} ${cy.toFixed(1)} ${to.x.toFixed(1)} ${to.y.toFixed(1)}`;
    // Midpoint on quadratic bezier for effect pill
    const mx = 0.25 * from.x + 0.5 * cx + 0.25 * to.x;
    const my = 0.25 * from.y + 0.5 * cy + 0.25 * to.y;

    const wrap = document.createElement('div');
    wrap.className = `dw-target-arrow ${kind === 'preview' ? 'is-preview' : ''} ${opts.fast ? 'fast' : ''}`;
    wrap.style.setProperty('--arr-glow', palette.glow);

    const dashAttr = kind === 'preview' ? 'stroke-dasharray="10 7"' : '';
    const durMs = opts.duration || (opts.fast ? 680 : 980);
    wrap.style.setProperty('--arr-dur', `${durMs}ms`);

    wrap.innerHTML = `
      <svg class="dw-target-svg" viewBox="0 0 ${window.innerWidth} ${window.innerHeight}" preserveAspectRatio="none">
        <defs>
          <linearGradient id="grad_${id}" x1="${from.x}" y1="${from.y}" x2="${to.x}" y2="${to.y}" gradientUnits="userSpaceOnUse">
            <stop offset="0%" stop-color="${palette.a}" />
            <stop offset="100%" stop-color="${palette.b}" />
          </linearGradient>
          <marker id="head_${id}" viewBox="0 0 12 12" refX="9" refY="6" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
            <path d="M 1 1 L 11 6 L 1 11 L 3.4 6 Z" fill="${palette.b}" stroke="${palette.a}" stroke-width="0.6" />
          </marker>
        </defs>
        <path class="dw-arrow-halo" d="${d}" stroke="${palette.glow}" />
        <path class="dw-arrow-line" d="${d}" stroke="url(#grad_${id})" ${dashAttr} marker-end="url(#head_${id})" />
        <circle class="dw-arrow-origin" cx="${from.x.toFixed(1)}" cy="${from.y.toFixed(1)}" r="5" fill="${palette.a}" />
        <circle class="dw-arrow-ring" cx="${to.x.toFixed(1)}" cy="${to.y.toFixed(1)}" r="15" stroke="${palette.b}" />
      </svg>
      ${label ? `<div class="dw-arrow-pill" style="left:${mx.toFixed(1)}px;top:${my.toFixed(1)}px;background:${palette.bg};border-color:${palette.a};">${label}</div>` : ''}
    `;
    return { wrap, durMs };
  }

  // Draws a transient animated targeting arrow between two DOM elements/IDs.
  function arrow(fromTarget, toTarget, opts = {}) {
    if (document.hidden) return;
    const from = getElCenter(fromTarget);
    const to = getElCenter(toTarget);
    if (!from || !to) return;
    if (Math.hypot(to.x - from.x, to.y - from.y) < 18) return;
    const { wrap, durMs } = buildArrowSVG(from, to, opts);
    document.body.appendChild(wrap);
    track(wrap, durMs + 100);
  }

  // Shows a persistent dashed preview arrow while the player aims an attack.
  function previewArrow(fromTarget, toTarget, label = '') {
    clearPreviewArrow();
    if (document.hidden) return;
    const from = getElCenter(fromTarget);
    const to = getElCenter(toTarget);
    if (!from || !to) return;
    if (Math.hypot(to.x - from.x, to.y - from.y) < 18) return;
    const { wrap } = buildArrowSVG(from, to, { kind: 'preview', label });
    document.body.appendChild(wrap);
    previewArrowEl = wrap;
  }

  window.CardFX = { shuffle, draw, arrow, previewArrow, clearPreviewArrow, clear };
})();
