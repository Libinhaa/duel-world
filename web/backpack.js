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
      const [hud, vip, farm] = await Promise.all([
        api('/me/hud'),
        api('/vip/status').catch(() => null),
        api('/farm/status').catch(() => null),
      ]);

      const vipActive = !!(vip && vip.is_active);
      const speedMult = Number(farm?.speed_multiplier || hud.farm_speed_multiplier || 1);
      const capHrs = Number(farm?.offline_cap_hours || hud.farm_offline_cap_hours || 12);
      const xpBoostExp = hud.xp_boost_expires_at ? new Date(hud.xp_boost_expires_at) : null;
      const xpBoostActive = xpBoostExp && xpBoostExp.getTime() > Date.now();
      const speedBoostExp = farm?.boost_expires_at ? new Date(farm.boost_expires_at) : null;
      const speedBoostActive = speedBoostExp && speedBoostExp.getTime() > Date.now();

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
            ? L('2.0x farm • 36h cap • +30% DP • +35% XP • +20% drops', 'Farm 2.0x • Cap 36h • +30% DP • +35% XP • +20% drops', 'Farm 2.0x • Cap 36h • +30% DP')
            : L('Activate in Shop for 2x farm & bonuses.', 'Ative na Loja para farm 2x e bônus.', 'Activa en la Tienda para bonos.'),
        },
        {
          icon: '⚡',
          name: L('Farm Speed Boost', 'Boost de Velocidade', 'Boost de Velocidad'),
          active: speedBoostActive || speedMult > 1.01,
          accent: '#38bdf8',
          status: speedBoostActive
            ? `${speedMult.toFixed(1)}x • ${fmtLeft(speedBoostExp)}`
            : `${speedMult.toFixed(1)}x (${L('Base', 'Padrão', 'Base')})`,
          desc: L('Multiplies offline farm reward generation rate.', 'Multiplica a velocidade de ganho do farm offline.', 'Multiplica la velocidad del farm offline.'),
        },
        {
          icon: '📈',
          name: L('XP Booster (+50%)', 'Boost de XP (+50%)', 'Boost de XP (+50%)'),
          active: xpBoostActive,
          accent: '#4ade80',
          status: xpBoostActive
            ? `${L('Active', 'Ativo', 'Activo')} • ${fmtLeft(xpBoostExp)}`
            : L('Inactive', 'Inativo', 'Inactivo'),
          desc: L('Increases Duelist XP earned from duels.', 'Aumenta o XP ganho nos duelos.', 'Aumenta la XP ganada en duelos.'),
        },
        {
          icon: '⏳',
          name: L('Offline Farm Cap', 'Limite de Farm Offline', 'Límite Farm Offline'),
          active: capHrs > 12,
          accent: '#c084fc',
          status: `${capHrs}h ${L('maximum', 'máximo', 'máximo')}`,
          desc: L('Maximum time your Arena accumulates rewards while offline.', 'Tempo máximo acumulando recompensas offline.', 'Tiempo máximo acumulando offline.'),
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
        { icon: '🔮', label: L('Shadow Essence', 'Essência Sombria', 'Esencia Sombría'), val: Number(hud.shadow_essence || 0).toLocaleString(), color: '#d8b4fe' },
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
