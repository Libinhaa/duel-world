// ==================== SHOP FEATURED ITEMS CAROUSEL ====================
(function () {
  const $ = (id) => document.getElementById(id);
  let idx = 0;
  let timer = null;
  let paused = false;

  const SLIDES = [
    {
      code: 'instant_collect_2h',
      cost_sc: 60,
      icon: '⏩',
      badge: 'HOT',
      accent: '#38bdf8',
      bg: 'linear-gradient(120deg, rgba(14,116,144,0.48), rgba(15,12,8,0.96) 58%, rgba(56,189,248,0.18))',
      title: { en: 'Time Warp (2h)', pt: 'Salto Temporal (2h)', es: 'Salto Temporal (2h)' },
      sub: {
        en: 'Instantly claim 2 hours of Duel Points, Dust, Shadow Essence & XP scaled by your VIP tier.',
        pt: 'Resgate na hora 2 horas de Duel Points, Dust, Shadow Essence e XP escalados pelo seu nível VIP.',
        es: 'Reclama al instante 2 horas de Duel Points, Dust, Esencia Sombría y XP según tu nivel VIP.',
      },
    },
    {
      code: 'card_pack_foil',
      cost_sc: 220,
      icon: '🌟',
      badge: 'NEW',
      accent: '#c084fc',
      bg: 'linear-gradient(120deg, rgba(107,33,168,0.48), rgba(15,12,8,0.96) 58%, rgba(192,132,252,0.18))',
      title: { en: 'Premium Foil Pack (3 Cards)', pt: 'Pacote Foil Premium (3 Cartas)', es: 'Sobre Foil Premium (3 Cartas)' },
      sub: {
        en: 'Guaranteed 3 Foil Lv.1 cards (+5% ATK bonus in duels) straight into your Vault!',
        pt: '3 cartas Foil Lv.1 garantidas (+5% ATQ nos duelos) direto para o seu Cofre!',
        es: '¡3 cartas Foil Lv.1 garantizadas (+5% ATQ en duelos) directo a tu Bóveda!',
      },
    },
    {
      code: 'card_pack_triple',
      cost_sc: 400,
      icon: '🎁',
      badge: 'BEST VALUE',
      accent: '#f4d27a',
      bg: 'linear-gradient(120deg, rgba(161,98,7,0.48), rgba(15,12,8,0.96) 58%, rgba(244,210,122,0.22))',
      title: { en: 'Triple Pack Combo (15 Cards)', pt: 'Combo 3x Pacotes (15 Cartas)', es: 'Combo 3x Sobres (15 Cartas)' },
      sub: {
        en: 'Pull 15 Season 1 cards at once and save 50 Soul Crystals compared to individual packs.',
        pt: 'Abra 15 cartas da Temporada 1 de uma vez e economize 50 Soul Crystals.',
        es: 'Abre 15 cartas de la Temporada 1 a la vez y ahorra 50 Soul Crystals.',
      },
    },
    {
      code: 'farm_speed_2x_6h',
      cost_sc: 180,
      icon: '🚀',
      badge: 'BEST VALUE',
      accent: '#4ade80',
      bg: 'linear-gradient(120deg, rgba(21,128,61,0.46), rgba(15,12,8,0.96) 58%, rgba(74,222,128,0.18))',
      title: { en: 'Hyper Speed Boost (6h)', pt: 'Hiper Acelerador 2x (6h)', es: 'Hiper Acelerador 2x (6h)' },
      sub: {
        en: 'Double your offline farm speed for 6 full hours — stacks with any active boost!',
        pt: 'Dobre a velocidade do farm offline por 6 horas completas — acumula com boosts ativos!',
        es: 'Duplica la velocidad del farm offline por 6 horas — ¡se acumula con otros boosts!',
      },
    },
    {
      code: 'bundle_duelist_chest',
      cost_sc: 160,
      icon: '🧰',
      badge: 'POPULAR',
      accent: '#fb923c',
      bg: 'linear-gradient(120deg, rgba(154,52,18,0.46), rgba(15,12,8,0.96) 58%, rgba(251,146,60,0.18))',
      title: { en: 'Duelist Supply Chest', pt: 'Baú do Duelista', es: 'Cofre del Duelista' },
      sub: {
        en: 'Instant power bundle: +3,000 DP, +350 Card Dust & +10 Shadow Essence.',
        pt: 'Pacote completo de recursos: +3.000 DP, +350 Card Dust e +10 Shadow Essence.',
        es: 'Paquete completo: +3.000 DP, +350 Card Dust y +10 Shadow Essence.',
      },
    },
  ];

  function langKey() {
    const l = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    return l.startsWith('pt') ? 'pt' : (l.startsWith('es') ? 'es' : 'en');
  }

  function injectStyles() {
    if ($('shopCarouselStyles')) return;
    const s = document.createElement('style');
    s.id = 'shopCarouselStyles';
    s.textContent = `
      .shop-carousel {
        position: relative;
        margin-bottom: 16px;
        border-radius: 14px;
        overflow: hidden;
        border: 1.5px solid rgba(244, 210, 122, 0.45);
        box-shadow: 0 14px 36px rgba(0, 0, 0, 0.55);
      }
      .shop-carousel.hidden { display: none !important; }
      .sc-slide {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 18px;
        padding: 22px 54px;
        min-height: 148px;
        transition: background 0.35s ease;
        flex-wrap: wrap;
      }
      .sc-left { display: flex; align-items: center; gap: 16px; flex: 1; min-width: 240px; }
      .sc-icon-wrap {
        width: 72px; height: 72px; border-radius: 16px;
        display: flex; align-items: center; justify-content: center;
        font-size: 2.3rem; flex-shrink: 0;
        box-shadow: 0 10px 24px rgba(0,0,0,0.45);
      }
      .sc-badge {
        display: inline-block; font-size: 0.66rem; font-weight: 900;
        padding: 2px 8px; border-radius: 999px; color: #0e0a05;
        letter-spacing: 0.06em; margin-bottom: 4px;
      }
      .sc-title { margin: 0; font-size: 1.25rem; color: #fff; font-weight: 800; }
      .sc-sub { margin: 4px 0 0; font-size: 0.84rem; color: #d8ceb8; max-width: 560px; line-height: 1.4; }
      .sc-nav {
        position: absolute; top: 50%; transform: translateY(-50%);
        width: 34px; height: 34px; border-radius: 999px;
        border: 1px solid rgba(244,210,122,0.5); background: rgba(12,9,6,0.78);
        color: #f4d27a; font-size: 1.25rem; cursor: pointer;
        display: flex; align-items: center; justify-content: center;
      }
      .sc-nav:hover { background: rgba(244,210,122,0.22); }
      .sc-prev { left: 10px; }
      .sc-next { right: 10px; }
      .sc-dots {
        position: absolute; bottom: 8px; left: 50%; transform: translateX(-50%);
        display: flex; gap: 7px;
      }
      .sc-dot {
        width: 8px; height: 8px; border-radius: 999px; border: 0;
        background: rgba(255,255,255,0.28); cursor: pointer; padding: 0;
        transition: all 0.2s ease;
      }
      .sc-dot.active { width: 22px; background: #f4d27a; }
      @media (max-width: 640px) {
        .sc-slide { padding: 18px 44px; }
        .sc-icon-wrap { width: 54px; height: 54px; font-size: 1.7rem; }
        .sc-title { font-size: 1.05rem; }
      }
    `;
    document.head.appendChild(s);
  }

  function render() {
    const root = $('shopFeaturedCarousel');
    if (!root) return;
    injectStyles();
    const lk = langKey();
    const sl = SLIDES[idx];
    const buyLabel = lk === 'pt' ? `💎 Comprar (${sl.cost_sc} SC)` : (lk === 'es' ? `💎 Comprar (${sl.cost_sc} SC)` : `💎 Buy Now (${sl.cost_sc} SC)`);
    root.innerHTML = `
      <div class="sc-slide" style="background:${sl.bg};">
        <div class="sc-left">
          <div class="sc-icon-wrap" style="background:${sl.accent}26;border:1.5px solid ${sl.accent}88;">${sl.icon}</div>
          <div>
            <span class="sc-badge" style="background:${sl.accent};">${sl.badge}</span>
            <h3 class="sc-title">${sl.title[lk]}</h3>
            <p class="sc-sub">${sl.sub[lk]}</p>
          </div>
        </div>
        <button type="button" class="btn-gold" id="scBuyNowBtn" style="white-space:nowrap;padding:10px 18px;">${buyLabel}</button>
      </div>
      <button type="button" class="sc-nav sc-prev" id="scPrevBtn" aria-label="Previous">‹</button>
      <button type="button" class="sc-nav sc-next" id="scNextBtn" aria-label="Next">›</button>
      <div class="sc-dots">
        ${SLIDES.map((_, i) => `<button type="button" class="sc-dot ${i === idx ? 'active' : ''}" data-sc-dot="${i}" aria-label="Slide ${i + 1}"></button>`).join('')}
      </div>
    `;
    $('scPrevBtn')?.addEventListener('click', () => { idx = (idx - 1 + SLIDES.length) % SLIDES.length; render(); });
    $('scNextBtn')?.addEventListener('click', () => { idx = (idx + 1) % SLIDES.length; render(); });
    root.querySelectorAll('[data-sc-dot]').forEach(d => {
      d.addEventListener('click', () => { idx = Number(d.dataset.scDot); render(); });
    });
    $('scBuyNowBtn')?.addEventListener('click', async (e) => {
      const ok = await dwConfirm({
        title: sl.title[lk],
        message: `Spend ${sl.cost_sc} Soul Crystals on ${sl.title.en}?`,
        okLabel: `Spend ${sl.cost_sc} SC`,
      });
      if (!ok) return;
      await withBtnLoading(e.currentTarget, async () => {
        try {
          const r = await api('/store/spend', 'POST', { item_code: sl.code });
          toast(r.effect || `Purchased ${sl.title[lk]}!`);
          await refreshHUD();
          const scChip = $('shopSCChip');
          const hudSC = $('hudSC');
          if (scChip && hudSC) scChip.textContent = `💎 ${hudSC.textContent} SC`;
          window.OfflineFarmUI?.refresh?.();
        } catch (err) { toast(err.message); }
      });
    });
  }

  function init() {
    const root = $('shopFeaturedCarousel');
    if (!root) return;
    render();
    root.addEventListener('mouseenter', () => { paused = true; });
    root.addEventListener('mouseleave', () => { paused = false; });
    if (timer) clearInterval(timer);
    timer = setInterval(() => {
      if (paused || document.hidden) return;
      const storeTab = $('tab-store');
      if (!storeTab || !storeTab.classList.contains('active')) return;
      idx = (idx + 1) % SLIDES.length;
      render();
    }, 5500);
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();

  window.ShopCarousel = { render, setVisible: (v) => $('shopFeaturedCarousel')?.classList.toggle('hidden', !v) };
})();
