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

  window.CardFX = { shuffle, draw, clear };
})();
