// ==================== MOCHILA / BACKPACK (ACTIVE BOOSTS, RESOURCES & ITEMS) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  function lang() {
    const l = (window.DW_I18N && window.DW_I18N.getLang ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    return l.startsWith('pt') ? 'pt' : l.startsWith('es') ? 'es' : 'en';
  }
  const L = (en, pt, es) => (lang() === 'pt' ? pt : lang() === 'es' ? es : en);

  async function load() {
    const boostsBox = $('bpckBoostsGrid');
    const resBox = $('bpckResourcesGrid');
    if (!boostsBox || !resBox) return;

    try {
      const [hud, vipRes, passRes] = await Promise.all([
        api('/me/hud'),
        api('/vip/status').catch(() => null),
        api('/pass/status').catch(() => null),
      ]);

      const vip = vipRes?.vip || vipRes;
      const vipActive = !!(vip && vip.is_active);
      const xpBoostExp = hud.xp_boost_expires_at ? new Date(hud.xp_boost_expires_at) : null;
      const xpBoostActive = !!(xpBoostExp && xpBoostExp.getTime() > Date.now());
      const passTier = String(passRes?.tier || hud.duel_pass_tier || 'free').toLowerCase();
      const passActive = passTier !== 'free';

      const fmtLeft = (d) => {
        const sec = Math.max(0, Math.floor((d.getTime() - Date.now()) / 1000));
        const h = Math.floor(sec / 3600);
        const m = Math.floor((sec % 3600) / 60);
        if (h >= 24) return `${Math.floor(h / 24)}d ${h % 24}h`;
        return `${h}h ${String(m).padStart(2, '0')}m`;
      };

      const boostCards = [
        {
          icon: '👑',
          name: L('VIP Subscription', 'Assinatura VIP', 'Suscripción VIP'),
          active: vipActive,
          accent: '#f7d475',
          status: vipActive
            ? L(`Active • ${vip.days_remaining || 0}d left`, `Ativo • ${vip.days_remaining || 0}d restantes`, `Activo • ${vip.days_remaining || 0}d`)
            : L('Inactive (Free)', 'Inativo (Grátis)', 'Inactivo (Gratis)'),
          desc: vipActive
            ? L('+30% DP • +35% XP • +20% drops • +50% faster AUTO • 2% Market Tax', '+30% DP • +35% XP • +20% drops • AUTO +50% rápido • 2% Taxa Mercado', '+30% DP • +35% XP • +20% drops • 2% Impuesto Mercado')
            : L('Activate in Shop for +30% DP, +35% XP, faster AUTO & 2% Market Tax.', 'Ative na Loja para +30% DP, +35% XP, AUTO mais rápido e 2% de taxa no Mercado.', 'Activa en la Tienda para bonos VIP.'),
        },
        {
          icon: '📈',
          name: L('XP Booster (+50%)', 'Boost de XP (+50%)', 'Boost de XP (+50%)'),
          active: xpBoostActive,
          accent: '#4ade80',
          status: xpBoostActive
            ? `${L('Active', 'Ativo', 'Activo')} • ${fmtLeft(xpBoostExp)}`
            : L('Inactive', 'Inativo', 'Inactivo'),
          desc: L('Increases Duelist XP earned across all duels by +50%.', 'Aumenta em +50% o XP ganho em todos os duelos.', 'Aumenta un +50% la XP ganada en duelos.'),
        },
        {
          icon: '🎫',
          name: L('Season 1 Battle Pass', 'Passe de Batalha T1', 'Pase de Batalla T1'),
          active: passActive,
          accent: '#38bdf8',
          status: passActive
            ? `${passTier.toUpperCase()} • Lv.${passRes?.tier_reached || 1}`
            : L('Free Track', 'Trilha Grátis', 'Pista Gratis'),
          desc: L('Unlock 30 tiers of cards, Duel Points, Card Dust & Soul Crystals.', 'Desbloqueie 30 níveis de cartas, Duel Points, Card Dust e Soul Crystals.', 'Desbloquea 30 niveles de recompensas.'),
        },
      ];

      boostsBox.innerHTML = boostCards.map(b => `
        <div style="padding:14px;border-radius:12px;background:rgba(15,12,8,0.92);border:1px solid ${b.active ? b.accent : 'rgba(255,255,255,0.12)'};box-shadow:${b.active ? `0 0 18px ${b.accent}28` : 'none'};">
          <div class="row-between" style="gap:8px;">
            <div style="display:flex;align-items:center;gap:8px;">
              <span style="font-size:1.35rem;">${b.icon}</span>
              <strong style="color:#fff;font-size:0.9rem;">${b.name}</strong>
            </div>
            <span class="pve-pill ${b.active ? 'ok' : ''}">${b.status}</span>
          </div>
          <div class="muted" style="font-size:0.76rem;margin-top:6px;line-height:1.4;">${b.desc}</div>
        </div>
      `).join('');

      const resCards = [
        { icon: '🪙', label: 'Duel Points (DP)', val: Number(hud.duel_points || 0).toLocaleString(), color: '#fde047' },
        { icon: '💎', label: 'Soul Crystals (SC)', val: Number(hud.soul_crystals || 0).toLocaleString(), color: '#7dd3fc' },
        { icon: '✨', label: L('Card Dust', 'Pó de Carta', 'Polvo de Carta'), val: Number(hud.card_dust || 0).toLocaleString(), color: '#f4d27a' },
        { icon: '📚', label: L('Cards Owned', 'Cartas no Fichário', 'Cartas'), val: Number(hud.total_cards_owned || 0).toLocaleString(), color: '#86efac' },
      ];
      resBox.innerHTML = resCards.map(r => `
        <div style="padding:14px;border-radius:12px;background:rgba(15,12,8,0.92);border:1px solid rgba(244,210,122,0.22);text-align:center;">
          <div style="font-size:1.5rem;margin-bottom:4px;">${r.icon}</div>
          <div style="font-size:1.18rem;font-weight:900;color:${r.color};">${r.val}</div>
          <div class="muted" style="font-size:0.74rem;margin-top:2px;">${r.label}</div>
        </div>
      `).join('');
    } catch (e) {
      boostsBox.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  window.BackpackUI = { load };
})();
