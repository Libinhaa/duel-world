// ==================== FLOATING BOOSTER PACK OPENER & MULTI-PACK ====================
(function () {
  const MAX_PACKS = 10;
  let selectedCount = 1;
  let isOpening = false;
  let lastOpenArgs = null;
  let currentCards = [];
  let currentFilter = 'all';

  function lang() {
    const l = (window.DW_I18N && window.DW_I18N.getLang ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    if (l.startsWith('pt')) return 'pt';
    if (l.startsWith('es')) return 'es';
    return 'en';
  }

  function t(key, vars = {}) {
    const dict = {
      opening: {
        pt: `Abrindo ${vars.count}x [${vars.code}]...`,
        es: `Abriendo ${vars.count}x [${vars.code}]...`,
        en: `Opening ${vars.count}x [${vars.code}]...`,
      },
      opening_sub: {
        pt: 'Rasgando lacre dourado e invocando cartas...',
        es: 'Rompiendo el sello dorado e invocando cartas...',
        en: 'Tearing foil seal and summoning cards...',
      },
      result_title: {
        pt: `Resultado — ${vars.packs} ${vars.packs > 1 ? 'Boosters' : 'Booster'}`,
        es: `Resultado — ${vars.packs} ${vars.packs > 1 ? 'Sobres' : 'Sobre'}`,
        en: `Pull Results — ${vars.packs} ${vars.packs > 1 ? 'Packs' : 'Pack'}`,
      },
      cards_pulled: {
        pt: `${vars.cards} cartas obtidas`,
        es: `${vars.cards} cartas obtenidas`,
        en: `${vars.cards} cards pulled`,
      },
      all: { pt: 'Todas', es: 'Todas', en: 'All' },
      high_rarity: { pt: 'Super / Ultra / Secret', es: 'Super / Ultra / Secret', en: 'Super / Ultra / Secret' },
      reveal_all: { pt: '✨ Revelar Todas', es: '✨ Revelar Todas', en: '✨ Reveal All' },
      open_again: {
        pt: `🎴 Abrir +${vars.count}x`,
        es: `🎴 Abrir +${vars.count}x`,
        en: `🎴 Open +${vars.count}x`,
      },
      close: { pt: 'Fechar', es: 'Cerrar', en: 'Close' },
      qty_label: { pt: 'QUANTIDADE', es: 'CANTIDAD', en: 'QUANTITY' },
      empty_filter: {
        pt: 'Nenhuma carta desta raridade neste lote.',
        es: 'Ninguna carta de esta rareza en este lote.',
        en: 'No cards of this rarity in this pull.',
      },
      pulled_toast: {
        pt: `Você obteve ${vars.cards} cartas em ${vars.packs}x [${vars.code}]!`,
        es: `¡Obtuviste ${vars.cards} cartas en ${vars.packs}x [${vars.code}]!`,
        en: `Pulled ${vars.cards} cards from ${vars.packs}x [${vars.code}]!`,
      },
    };
    return (dict[key] && dict[key][lang()]) || (dict[key] && dict[key].en) || key;
  }

  function injectStyles() {
    if (document.getElementById('dwPackOpenerStyles')) return;
    const style = document.createElement('style');
    style.id = 'dwPackOpenerStyles';
    style.textContent = `
      #dwPackOpenerOverlay {
        position: fixed;
        inset: 0;
        z-index: 10040;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 18px;
        background: radial-gradient(circle at center, rgba(16,22,42,0.88) 0%, rgba(4,6,14,0.95) 100%);
        backdrop-filter: blur(8px);
        animation: dwPackFadeIn 0.22s ease;
      }
      #dwPackOpenerOverlay.hidden { display: none !important; }
      @keyframes dwPackFadeIn {
        from { opacity: 0; }
        to { opacity: 1; }
      }

      /* Phase 1: Floating Opening Animation */
      .dw-pack-anim-stage {
        position: relative;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 18px;
        text-align: center;
      }
      .dw-pack-ring {
        position: absolute;
        width: 260px;
        height: 260px;
        border-radius: 50%;
        border: 2px solid rgba(244, 210, 122, 0.45);
        box-shadow: 0 0 40px rgba(244, 210, 122, 0.3), inset 0 0 32px rgba(72, 209, 255, 0.25);
        animation: dwPackRingPulse 1.1s ease-out infinite;
        pointer-events: none;
      }
      .dw-pack-ring.r2 {
        width: 320px;
        height: 320px;
        border-color: rgba(72, 209, 255, 0.38);
        animation-delay: 0.35s;
      }
      @keyframes dwPackRingPulse {
        0% { transform: scale(0.75); opacity: 0.9; }
        100% { transform: scale(1.38); opacity: 0; }
      }
      .dw-pack-float-wrap {
        position: relative;
        width: 190px;
        height: 272px;
        display: flex;
        align-items: center;
        justify-content: center;
        animation: dwPackFloatShake 1.15s cubic-bezier(.22,.61,.36,1) forwards;
      }
      .dw-pack-float-img {
        width: 182px;
        height: 262px;
        object-fit: contain;
        border-radius: 10px;
        filter: drop-shadow(0 0 28px rgba(244, 210, 122, 0.65));
      }
      .dw-pack-float-wrap.tearing .dw-pack-float-img {
        animation: dwPackBurst 0.48s ease-in forwards;
      }
      @keyframes dwPackFloatShake {
        0% { transform: scale(0.65) translateY(36px) rotate(-6deg); opacity: 0; }
        25% { transform: scale(1.06) translateY(-8px) rotate(3deg); opacity: 1; }
        42% { transform: scale(1.08) translateX(-8px) rotate(-4deg); }
        56% { transform: scale(1.1) translateX(8px) rotate(4deg); }
        70% { transform: scale(1.12) translateX(-6px) rotate(-3deg); }
        84% { transform: scale(1.16) translateY(-4px) rotate(2deg); }
        100% { transform: scale(1.22) translateY(-6px) rotate(0deg); }
      }
      @keyframes dwPackBurst {
        0% { transform: scale(1.22); opacity: 1; filter: brightness(1.4) drop-shadow(0 0 36px #fff); }
        60% { transform: scale(1.55); opacity: 0.9; filter: brightness(2.8) drop-shadow(0 0 60px #ffe08a); }
        100% { transform: scale(2.0); opacity: 0; filter: brightness(4); }
      }
      .dw-pack-count-pill {
        position: absolute;
        top: -8px;
        right: -12px;
        background: linear-gradient(135deg, #f7d475, #c98e1e);
        color: #161004;
        font-weight: 900;
        font-size: 0.95rem;
        padding: 5px 12px;
        border-radius: 999px;
        box-shadow: 0 4px 16px rgba(244, 210, 122, 0.55);
        border: 2px solid #fff6d1;
      }
      .dw-pack-burst-flash {
        position: fixed;
        inset: 0;
        pointer-events: none;
        background: radial-gradient(circle, rgba(255,244,196,0.95) 0%, rgba(255,212,102,0.5) 35%, rgba(0,0,0,0) 72%);
        opacity: 0;
        transition: opacity 0.18s ease;
        z-index: 10045;
      }
      .dw-pack-burst-flash.show { opacity: 1; }

      .dw-pack-particle {
        position: absolute;
        width: 8px;
        height: 8px;
        border-radius: 50%;
        pointer-events: none;
        animation: dwPackParticleFly 0.85s ease-out forwards;
      }
      @keyframes dwPackParticleFly {
        0% { transform: translate(0, 0) scale(1); opacity: 1; }
        100% { transform: translate(var(--dx), var(--dy)) scale(0.2); opacity: 0; }
      }

      /* Phase 2: Floating Result Modal */
      .dw-pack-result-modal {
        width: min(1040px, 95vw);
        max-height: 88vh;
        display: flex;
        flex-direction: column;
        background: linear-gradient(160deg, rgba(16,22,38,0.98) 0%, rgba(9,13,24,0.99) 100%);
        border: 1.5px solid rgba(244, 210, 122, 0.55);
        border-radius: 16px;
        box-shadow: 0 24px 70px rgba(0,0,0,0.75), 0 0 40px rgba(244,210,122,0.16);
        overflow: hidden;
        animation: dwPackModalPop 0.28s cubic-bezier(.16,1,.3,1);
      }
      @keyframes dwPackModalPop {
        from { transform: scale(0.92) translateY(16px); opacity: 0; }
        to { transform: scale(1) translateY(0); opacity: 1; }
      }
      .dw-pack-res-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 12px;
        padding: 14px 18px;
        background: linear-gradient(90deg, rgba(244,210,122,0.14) 0%, rgba(72,209,255,0.06) 100%);
        border-bottom: 1px solid rgba(244,210,122,0.25);
        flex-wrap: wrap;
      }
      .dw-pack-res-title-row {
        display: flex;
        align-items: center;
        gap: 12px;
        min-width: 0;
      }
      .dw-pack-res-art {
        width: 44px;
        height: 62px;
        object-fit: contain;
        border-radius: 5px;
        box-shadow: 0 4px 14px rgba(0,0,0,0.6);
        flex-shrink: 0;
      }
      .dw-pack-res-summary {
        display: flex;
        flex-wrap: wrap;
        gap: 6px;
        padding: 10px 18px;
        border-bottom: 1px solid rgba(255,255,255,0.07);
        align-items: center;
        justify-content: space-between;
      }
      .dw-rarity-chips {
        display: flex;
        flex-wrap: wrap;
        gap: 6px;
        align-items: center;
      }
      .dw-rarity-chip {
        font-size: 0.72rem;
        font-weight: 700;
        padding: 3px 9px;
        border-radius: 999px;
        background: rgba(255,255,255,0.06);
        border: 1px solid rgba(255,255,255,0.12);
      }
      .dw-rarity-chip.secret { color: #ff8df8; border-color: rgba(255,141,248,0.5); background: rgba(255,141,248,0.12); }
      .dw-rarity-chip.ultra { color: #ffd970; border-color: rgba(255,217,112,0.55); background: rgba(255,217,112,0.12); }
      .dw-rarity-chip.super { color: #7ce4ff; border-color: rgba(124,228,255,0.45); background: rgba(124,228,255,0.1); }
      .dw-rarity-chip.rare { color: #a7c4ff; border-color: rgba(167,196,255,0.4); background: rgba(167,196,255,0.08); }
      .dw-rarity-chip.common { color: #cbd5e1; }

      .dw-pack-res-body {
        flex: 1;
        overflow-y: auto;
        padding: 16px 18px;
      }
      .dw-pack-cards-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(145px, 1fr));
        gap: 12px;
      }
      .dw-pull-slot {
        perspective: 900px;
        cursor: pointer;
      }
      .dw-pull-inner {
        position: relative;
        width: 100%;
        min-height: 248px;
        transform-style: preserve-3d;
        transition: transform 0.52s cubic-bezier(.22,.61,.36,1);
      }
      .dw-pull-slot.revealed .dw-pull-inner {
        transform: rotateY(180deg);
      }
      .dw-pull-face {
        position: absolute;
        inset: 0;
        backface-visibility: hidden;
        border-radius: 10px;
        overflow: hidden;
      }
      .dw-pull-back {
        background: linear-gradient(145deg, #2d1d10 0%, #5e3819 45%, #23140b 100%);
        border: 2px solid rgba(244, 210, 122, 0.55);
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 6px;
        box-shadow: inset 0 0 24px rgba(0,0,0,0.65);
      }
      .dw-pull-back::after {
        content: '✦';
        font-size: 2rem;
        color: rgba(244, 210, 122, 0.72);
        text-shadow: 0 0 18px rgba(244, 210, 122, 0.65);
      }
      .dw-pull-front {
        transform: rotateY(180deg);
        background: rgba(14, 18, 30, 0.96);
        border: 1.5px solid rgba(255,255,255,0.14);
        display: flex;
        flex-direction: column;
        padding: 7px;
        gap: 4px;
      }
      .dw-pull-slot.is-secret .dw-pull-front {
        border-color: #ff8df8;
        box-shadow: 0 0 18px rgba(255, 141, 248, 0.45);
      }
      .dw-pull-slot.is-ultra .dw-pull-front {
        border-color: #ffd970;
        box-shadow: 0 0 18px rgba(255, 217, 112, 0.45);
      }
      .dw-pull-slot.is-super .dw-pull-front {
        border-color: #5ee7ff;
        box-shadow: 0 0 12px rgba(94, 231, 255, 0.28);
      }
      .dw-pull-front img {
        width: 100%;
        height: 158px;
        object-fit: contain;
        border-radius: 6px;
        background: rgba(0,0,0,0.35);
      }
      .dw-pull-name {
        font-size: 0.76rem;
        font-weight: 700;
        color: #fff;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }
      .dw-pull-meta {
        font-size: 0.68rem;
        color: #9aa7bd;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }
      .dw-pull-pack-tag {
        position: absolute;
        top: 6px;
        right: 6px;
        font-size: 0.62rem;
        font-weight: 800;
        padding: 2px 6px;
        border-radius: 999px;
        background: rgba(8, 12, 22, 0.85);
        color: #f4d27a;
        border: 1px solid rgba(244, 210, 122, 0.4);
      }

      .dw-pack-res-footer {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 10px;
        padding: 12px 18px;
        border-top: 1px solid rgba(255,255,255,0.09);
        background: rgba(6, 9, 18, 0.85);
        flex-wrap: wrap;
      }
      .dw-pack-qty-pills {
        display: inline-flex;
        gap: 6px;
        align-items: center;
        flex-wrap: wrap;
      }
      .dw-qty-btn {
        padding: 5px 11px;
        font-size: 0.76rem;
        font-weight: 800;
        border-radius: 8px;
        border: 1px solid rgba(244,210,122,0.35);
        background: rgba(255,255,255,0.05);
        color: #e2e8f0;
        cursor: pointer;
        transition: all 0.16s ease;
      }
      .dw-qty-btn:hover { background: rgba(244,210,122,0.16); border-color: #f4d27a; }
      .dw-qty-btn.active {
        background: linear-gradient(135deg, #f7d475, #c98e1e);
        color: #171104;
        border-color: #fff2be;
        box-shadow: 0 0 12px rgba(244,210,122,0.4);
      }
    `;
    document.head.appendChild(style);
  }

  function ensureOverlay() {
    injectStyles();
    let ov = document.getElementById('dwPackOpenerOverlay');
    if (ov) return ov;
    ov = document.createElement('div');
    ov.id = 'dwPackOpenerOverlay';
    ov.className = 'hidden';
    ov.setAttribute('role', 'dialog');
    ov.setAttribute('aria-modal', 'true');
    document.body.appendChild(ov);

    let flash = document.getElementById('dwPackBurstFlash');
    if (!flash) {
      flash = document.createElement('div');
      flash.id = 'dwPackBurstFlash';
      flash.className = 'dw-pack-burst-flash';
      document.body.appendChild(flash);
    }

    ov.addEventListener('click', (e) => {
      if (e.target === ov && !isOpening) closeModal();
    });
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !ov.classList.contains('hidden') && !isOpening) closeModal();
    });
    return ov;
  }

  function packArtUrl(code) {
    return `https://images.ygoprodeck.com/images/sets/${encodeURIComponent(String(code || 'LOB').toUpperCase())}.jpg`;
  }

  function rarityBucket(rarity) {
    const r = String(rarity || 'Common').toLowerCase();
    if (r.includes('secret')) return 'secret';
    if (r.includes('ultra')) return 'ultra';
    if (r.includes('super')) return 'super';
    if (r.includes('rare')) return 'rare';
    return 'common';
  }

  function spawnParticles(container) {
    const colors = ['#ffe596', '#ffd257', '#6be8ff', '#ff9cf8', '#ffffff'];
    for (let i = 0; i < 24; i++) {
      const p = document.createElement('span');
      p.className = 'dw-pack-particle';
      const angle = (Math.PI * 2 * i) / 24 + (Math.random() - 0.5) * 0.2;
      const dist = 100 + Math.random() * 140;
      p.style.setProperty('--dx', `${Math.cos(angle) * dist}px`);
      p.style.setProperty('--dy', `${Math.sin(angle) * dist}px`);
      p.style.background = colors[i % colors.length];
      p.style.left = '50%';
      p.style.top = '50%';
      container.appendChild(p);
    }
  }

  function getCount() {
    return selectedCount;
  }

  function setCount(n) {
    const parsed = parseInt(n, 10);
    if (!Number.isFinite(parsed) || parsed < 1) selectedCount = 1;
    else if (parsed > MAX_PACKS) selectedCount = MAX_PACKS;
    else selectedCount = parsed;

    document.querySelectorAll('.dw-qty-btn[data-pack-qty]').forEach((btn) => {
      btn.classList.toggle('active', parseInt(btn.dataset.packQty, 10) === selectedCount);
    });
    if (typeof window.updateSelectedEditionUI === 'function') {
      window.updateSelectedEditionUI();
    }
  }

  function bindChamberQtySelector() {
    const container = document.getElementById('packQtySelector');
    if (!container || container.dataset.bound) return;
    container.dataset.bound = '1';
    container.querySelectorAll('[data-pack-qty]').forEach((btn) => {
      btn.addEventListener('click', () => {
        window.DuelSFX?.click?.();
        setCount(btn.dataset.packQty);
      });
    });
  }

  function closeModal() {
    const ov = document.getElementById('dwPackOpenerOverlay');
    if (ov) ov.classList.add('hidden');
  }

  function renderResults(cards, meta) {
    const ov = ensureOverlay();
    currentCards = (cards || []).map((c, idx) => ({
      card: c,
      packIndex: Math.floor(idx / 5) + 1,
      bucket: rarityBucket(c.rarity),
    }));
    currentFilter = 'all';

    const counts = { secret: 0, ultra: 0, super: 0, rare: 0, common: 0 };
    currentCards.forEach((entry) => { counts[entry.bucket]++; });

    const edCode = meta.code || 'LOB';
    const edName = meta.setName || edCode;
    const packs = meta.packsOpened || 1;
    const currency = meta.currency || 'dp';
    const art = packArtUrl(edCode);

    const chips = [];
    if (counts.secret) chips.push(`<span class="dw-rarity-chip secret">★ Secret ×${counts.secret}</span>`);
    if (counts.ultra) chips.push(`<span class="dw-rarity-chip ultra">◆ Ultra ×${counts.ultra}</span>`);
    if (counts.super) chips.push(`<span class="dw-rarity-chip super">✦ Super ×${counts.super}</span>`);
    if (counts.rare) chips.push(`<span class="dw-rarity-chip rare">● Rare ×${counts.rare}</span>`);
    if (counts.common) chips.push(`<span class="dw-rarity-chip common">Common ×${counts.common}</span>`);

    ov.innerHTML = `
      <div class="dw-pack-result-modal">
        <div class="dw-pack-res-header">
          <div class="dw-pack-res-title-row">
            <img class="dw-pack-res-art" src="${art}" onerror="this.src='assets/booster-pack.jpg'" alt="${escapeHtml(edCode)}" />
            <div>
              <h3 class="panel-title" style="margin:0;font-size:1.05rem;">🎁 ${escapeHtml(t('result_title', { packs }))}</h3>
              <div class="muted" style="font-size:0.78rem;margin-top:2px;">
                <strong style="color:${meta.accentColor || 'var(--gold-bright)'};">[${escapeHtml(edCode)}]</strong> ${escapeHtml(edName)} • ${escapeHtml(t('cards_pulled', { cards: currentCards.length }))}
              </div>
            </div>
          </div>
          <div class="btn-row" style="gap:6px;">
            <button type="button" class="btn-gold sm" id="dwPackRevealAllBtn">${escapeHtml(t('reveal_all'))}</button>
            <button type="button" class="fch-btn" id="dwPackCloseX" title="${escapeHtml(t('close'))}">✕</button>
          </div>
        </div>

        <div class="dw-pack-res-summary">
          <div class="dw-rarity-chips">${chips.join('')}</div>
          <div class="btn-row" style="gap:6px;">
            <button type="button" class="dw-qty-btn active" data-filter="all">${escapeHtml(t('all'))} (${currentCards.length})</button>
            <button type="button" class="dw-qty-btn" data-filter="high">${escapeHtml(t('high_rarity'))} (${counts.secret + counts.ultra + counts.super})</button>
          </div>
        </div>

        <div class="dw-pack-res-body">
          <div id="dwPackCardsGrid" class="dw-pack-cards-grid"></div>
        </div>

        <div class="dw-pack-res-footer">
          <div class="dw-pack-qty-pills">
            <span class="muted" style="font-size:0.72rem;font-weight:700;">${escapeHtml(t('qty_label'))}:</span>
            ${[1, 3, 5, 10].map((n) => `<button type="button" class="dw-qty-btn ${selectedCount === n ? 'active' : ''}" data-pack-qty="${n}">${n}x</button>`).join('')}
          </div>
          <div class="btn-row" style="gap:8px;">
            <button type="button" class="${currency === 'sc' ? 'btn-gold' : 'btn-cyan'} sm" id="dwPackOpenAgainBtn">${escapeHtml(t('open_again', { count: selectedCount }))}</button>
            <button type="button" class="btn-ghost sm" id="dwPackCloseBtn">${escapeHtml(t('close'))}</button>
          </div>
        </div>
      </div>
    `;

    ov.classList.remove('hidden');

    const gridEl = ov.querySelector('#dwPackCardsGrid');

    function drawCards(instantReveal = false) {
      const filtered = currentFilter === 'high'
        ? currentCards.filter((e) => e.bucket === 'secret' || e.bucket === 'ultra' || e.bucket === 'super')
        : currentCards;

      gridEl.innerHTML = '';
      if (!filtered.length) {
        gridEl.innerHTML = `<div class="muted" style="grid-column:1/-1;text-align:center;padding:28px;">${escapeHtml(t('empty_filter'))}</div>`;
        return;
      }

      filtered.forEach((entry, i) => {
        const c = entry.card;
        const rar = c.rarity || 'Common';
        const rarCls = typeof rarityClass === 'function' ? rarityClass(rar) : 'rarity-common';
        const slot = document.createElement('div');
        slot.className = `dw-pull-slot is-${entry.bucket}${instantReveal ? ' revealed' : ''}`;
        slot.innerHTML = `
          <div class="dw-pull-inner">
            <div class="dw-pull-face dw-pull-back">
              <div style="font-size:0.68rem;font-weight:800;color:#f4d27a;letter-spacing:0.08em;">${escapeHtml(edCode)}</div>
            </div>
            <div class="dw-pull-face dw-pull-front">
              ${packs > 1 ? `<span class="dw-pull-pack-tag">#${entry.packIndex}</span>` : ''}
              <img src="${escapeHtml(c.image_url_small || c.image_url || '')}" alt="${escapeHtml(c.name)}" loading="lazy" />
              <div class="card-rarity-row"><span class="rarity-badge ${rarCls}">${escapeHtml(rar)}</span></div>
              <div class="dw-pull-name" title="${escapeHtml(c.name)}">${escapeHtml(c.name)}</div>
              <div class="dw-pull-meta">${c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}` : escapeHtml(c.type || c.race || '')}</div>
            </div>
          </div>
        `;
        slot.addEventListener('click', () => {
          if (!slot.classList.contains('revealed')) {
            slot.classList.add('revealed');
            window.DuelSFX?.click?.();
            return;
          }
          if (typeof openCardModal === 'function') openCardModal(c);
        });
        gridEl.appendChild(slot);

        if (!instantReveal) {
          const delay = filtered.length > 15 ? Math.min(i * 45, 900) : i * 95;
          setTimeout(() => slot.classList.add('revealed'), 90 + delay);
        }
      });
    }

    drawCards(false);

    ov.querySelector('#dwPackCloseX').onclick = closeModal;
    ov.querySelector('#dwPackCloseBtn').onclick = closeModal;
    ov.querySelector('#dwPackRevealAllBtn').onclick = () => {
      window.DuelSFX?.click?.();
      ov.querySelectorAll('.dw-pull-slot').forEach((s) => s.classList.add('revealed'));
    };
    ov.querySelectorAll('[data-filter]').forEach((btn) => {
      btn.onclick = () => {
        currentFilter = btn.dataset.filter;
        ov.querySelectorAll('[data-filter]').forEach((b) => b.classList.toggle('active', b === btn));
        drawCards(true);
      };
    });
    ov.querySelectorAll('[data-pack-qty]').forEach((btn) => {
      btn.onclick = () => {
        setCount(btn.dataset.packQty);
        const againBtn = ov.querySelector('#dwPackOpenAgainBtn');
        if (againBtn) againBtn.textContent = t('open_again', { count: selectedCount });
      };
    });
    ov.querySelector('#dwPackOpenAgainBtn').onclick = () => {
      if (lastOpenArgs) openPack(lastOpenArgs.currency, selectedCount, lastOpenArgs.edition);
    };
  }

  async function openPack(currencyRaw, countOverride, editionOverride) {
    if (isOpening) return;
    const currency = String(currencyRaw || 'dp').toLowerCase().trim() === 'sc' ? 'sc' : 'dp';
    const count = Math.max(1, Math.min(MAX_PACKS, parseInt(countOverride || selectedCount, 10) || 1));
    const ed = editionOverride || (typeof selectedEdition !== 'undefined' ? selectedEdition : { code: 'LOB', set_name: 'Legend of Blue Eyes White Dragon' });
    lastOpenArgs = { currency, edition: ed };

    isOpening = true;
    const ov = ensureOverlay();
    const flash = document.getElementById('dwPackBurstFlash');
    window.DuelSFX?.packTear?.();

    const art = packArtUrl(ed.code);
    ov.innerHTML = `
      <div class="dw-pack-anim-stage">
        <div class="dw-pack-ring"></div>
        <div class="dw-pack-ring r2"></div>
        <div class="dw-pack-float-wrap" id="dwPackFloatWrap">
          <img class="dw-pack-float-img" src="${art}" onerror="this.src='assets/booster-pack.jpg'" alt="${escapeHtml(ed.code)}" />
          ${count > 1 ? `<span class="dw-pack-count-pill">×${count}</span>` : ''}
        </div>
        <div>
          <div class="cinzel" style="font-size:1.2rem;color:#ffe596;font-weight:800;letter-spacing:0.06em;">
            ${escapeHtml(t('opening', { count, code: ed.code }))}
          </div>
          <div class="muted" style="font-size:0.84rem;margin-top:4px;">${escapeHtml(t('opening_sub'))}</div>
        </div>
      </div>
    `;
    ov.classList.remove('hidden');

    const startTime = Date.now();
    try {
      const archetype = document.getElementById('packArchetype')?.value?.trim() || '';
      const res = await api('/cards/open-pack', 'POST', {
        currency,
        edition_code: ed.code,
        archetype,
        count,
      });
      const cards = res.cards || [];
      const packsOpened = res.packs_opened || count;

      // Ensure animation plays smoothly for at least 950ms
      const elapsed = Date.now() - startTime;
      if (elapsed < 950) {
        await new Promise((r) => setTimeout(r, 950 - elapsed));
      }

      // Burst flash & particles
      const wrap = document.getElementById('dwPackFloatWrap');
      if (wrap) {
        wrap.classList.add('tearing');
        spawnParticles(wrap);
      }
      if (flash) {
        flash.classList.add('show');
        setTimeout(() => flash.classList.remove('show'), 360);
      }
      await new Promise((r) => setTimeout(r, 420));

      isOpening = false;
      renderResults(cards, {
        code: ed.code,
        setName: ed.set_name,
        accentColor: ed.accent_color,
        packsOpened,
        currency,
      });

      const hitChase = cards.some((c) => /ultra|secret/i.test(c.rarity || ''));
      if (hitChase && typeof playSFX === 'function') playSFX('victory');

      if (typeof toast === 'function') {
        toast(t('pulled_toast', { cards: cards.length, packs: packsOpened, code: ed.code }));
      }
      if (typeof refreshHUD === 'function') refreshHUD();
      if (typeof loadMyCards === 'function') loadMyCards();

      // Mirror last cards into inline grid as well
      const inlineGrid = document.getElementById('packResultsGrid');
      if (inlineGrid && cards.length) {
        inlineGrid.innerHTML = '';
        cards.slice(0, 15).forEach((c) => {
          const rar = c.rarity || 'Common';
          const el = document.createElement('div');
          el.className = `ygo-card ${c.attribute ? 'attr-' + c.attribute : ''} ${typeof rarityGlowClass === 'function' ? rarityGlowClass(rar) : ''}`;
          el.innerHTML = `
            <img src="${escapeHtml(c.image_url_small || '')}" alt="${escapeHtml(c.name)}" />
            <div class="card-rarity-row"><span class="rarity-badge ${typeof rarityClass === 'function' ? rarityClass(rar) : ''}">${escapeHtml(rar)}</span></div>
            <div class="name">${escapeHtml(c.name)}</div>
            <div class="meta">${escapeHtml(ed.code)} • ${escapeHtml(c.type || '')}</div>
          `;
          el.onclick = () => { if (typeof openCardModal === 'function') openCardModal(c); };
          inlineGrid.appendChild(el);
        });
      }
    } catch (e) {
      isOpening = false;
      closeModal();
      if (typeof toast === 'function') toast(e.message || String(e));
    }
  }

  window.DWPackOpener = {
    openPack,
    closeModal,
    getCount,
    setCount,
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', bindChamberQtySelector);
  } else {
    bindChamberQtySelector();
  }
})();
