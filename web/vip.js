// ==================== TIME-BASED VIP MEMBERSHIP (7 / 30 / 90 DAYS) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const getLang = () => (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (getLang().startsWith('pt') ? pt : (getLang().startsWith('es') ? es : en));

  function renderVIPCenter(v) {
    const hudBtn = $('hudVipBtn');
    if (hudBtn) {
      hudBtn.textContent = v.is_active ? `👑 VIP ${v.vip_level}` : '👑 VIP';
      hudBtn.classList.toggle('active-vip', !!v.is_active);
    }

    const statusBox = $('vipStatusBox');
    if (statusBox) {
      const expStr = v.is_active
        ? (v.days_remaining > 0
            ? `<strong style="color:#4ade80;">${L(`Active • ${v.days_remaining} day(s) remaining`, `Ativo • ${v.days_remaining} dia(s) restante(s)`, `Activo • ${v.days_remaining} día(s) restante(s)`)}</strong>`
            : `<strong style="color:#4ade80;">${L('Active VIP', 'VIP Ativo', 'VIP Activo')}</strong>`)
        : `<span class="muted">${L('Inactive — Activate a timed pass below', 'Inativo — Ative um passe por tempo abaixo', 'Inactivo — Activa un pase temporal abajo')}</span>`;

      statusBox.innerHTML = `
        <div class="row-between" style="flex-wrap:wrap;gap:8px;">
          <div>
            <strong class="cinzel" style="font-size:1rem;color:var(--gold-bright);">👑 ${v.is_active ? `VIP ${v.vip_level} — ${escapeHtml(v.tier_name)}` : L('Free Duelist', 'Duelista Free', 'Duelista Gratis')}</strong>
            <div style="font-size:0.78rem;margin-top:2px;">${expStr}</div>
          </div>
          <div class="btn-row">
            <span class="pve-pill hot">⚡ ${Number(v.farm_speed_mult || 1).toFixed(2)}x Farm</span>
            <span class="pve-pill">⏳ ${v.offline_cap_hours}h Cap</span>
            <span class="pve-pill ok">+${v.dp_bonus_pct || 0}% DP</span>
            ${v.drop_bonus_pct ? `<span class="pve-pill ok">+${v.drop_bonus_pct}% Drops</span>` : ''}
          </div>
        </div>
      `;
    }

    const dailyBtn = $('vipDailyClaimBtn');
    if (dailyBtn) {
      dailyBtn.disabled = !v.can_daily_claim;
      dailyBtn.textContent = v.can_daily_claim
        ? L('🎁 Daily Bonus', '🎁 Bônus Diário', '🎁 Bono Diario')
        : L('✓ Claimed Today', '✓ Resgatado Hoje', '✓ Reclamado Hoy');
    }

    const grid = $('vipTiersGrid');
    if (grid) {
      grid.innerHTML = '';
      const passes = v.passes || [
        { code: 'vip_7d', name: 'VIP 7 Days', duration_days: 7, cost_sc: 150, level: 2, badge: 'Starter' },
        { code: 'vip_30d', name: 'VIP 30 Days', duration_days: 30, cost_sc: 450, level: 3, badge: 'Popular' },
        { code: 'vip_90d', name: 'VIP 90 Days', duration_days: 90, cost_sc: 1100, level: 4, badge: 'Best Value' },
      ];
      passes.forEach(p => {
        const tierInfo = (v.tiers || []).find(t => t.level === p.level) || {};
        const div = document.createElement('div');
        div.className = `vip-tier-card ${p.code === 'vip_30d' ? 'current' : 'unlocked'}`;
        const label = L(`${p.duration_days} Days VIP`, `${p.duration_days} Dias VIP`, `${p.duration_days} Días VIP`);
        div.innerHTML = `
          <div class="row-between">
            <strong class="cinzel" style="color:var(--gold-bright);">⏳ ${label}</strong>
            <span class="pve-pill ${p.code === 'vip_30d' ? 'hot' : 'ok'}">${escapeHtml(p.badge)}</span>
          </div>
          <div class="muted" style="font-size:0.76rem;margin:6px 0;">
            ${escapeHtml(tierInfo.perks_summary || `VIP ${p.level} • Farm Speed • Offline Cap • +DP • +Drops`)}
          </div>
          <div class="row-between" style="margin-top:10px;gap:8px;">
            <span class="muted" style="font-size:0.73rem;">${L('Stacks with active time', 'Soma ao tempo ativo', 'Se suma al tiempo activo')}</span>
            <button type="button" class="btn-gold sm vip-pass-btn" data-code="${escapeHtml(p.code)}" data-cost="${p.cost_sc}" data-days="${p.duration_days}">
              ${p.cost_sc} SC
            </button>
          </div>
        `;
        div.querySelector('.vip-pass-btn').onclick = async () => {
          const ok = await dwConfirm({
            title: L('Activate Timed VIP', 'Ativar VIP por Tempo', 'Activar VIP Temporal'),
            message: L(
              `Spend ${p.cost_sc} SC to add ${p.duration_days} days of VIP membership?`,
              `Usar ${p.cost_sc} SC para adicionar ${p.duration_days} dias de VIP?`,
              `¿Usar ${p.cost_sc} SC para añadir ${p.duration_days} días de VIP?`
            ),
            okLabel: L(`Activate (${p.cost_sc} SC)`, `Ativar (${p.cost_sc} SC)`, `Activar (${p.cost_sc} SC)`),
          });
          if (!ok) return;
          try {
            const r = await api('/vip/activate-pass', 'POST', { pass_code: p.code });
            playSFX('victory');
            toast(L(
              `👑 Added ${p.duration_days} VIP days! (${r.vip.days_remaining}d left)`,
              `👑 +${p.duration_days} dias de VIP ativados! (${r.vip.days_remaining}d restantes)`,
              `👑 ¡+${p.duration_days} días de VIP activados! (${r.vip.days_remaining}d restantes)`
            ));
            renderVIPCenter(r.vip);
            refreshHUD();
          } catch (e) { playSFX('error'); toast(e.message); }
        };
        grid.appendChild(div);
      });
    }
  }

  async function loadVIP() {
    try {
      const { vip } = await api('/vip/status');
      renderVIPCenter(vip);
    } catch (e) { console.warn('VIP load:', e); }
  }

  $('hudVipBtn')?.addEventListener('click', () => { playSFX('click'); switchTab('store'); loadVIP(); });
  $('vipDailyClaimBtn')?.addEventListener('click', async () => {
    try {
      const r = await api('/vip/daily-claim', 'POST', {});
      playSFX('victory');
      toast(L(
        `🎁 Claimed +${r.dp_awarded} DP & +${r.sc_awarded} SC!`,
        `🎁 Resgatado +${r.dp_awarded} DP e +${r.sc_awarded} SC!`,
        `🎁 ¡Reclamado +${r.dp_awarded} DP y +${r.sc_awarded} SC!`
      ));
      renderVIPCenter(r.vip);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  });

  window.VIPHub = { loadVIP, stopLoop: () => {} };
})();
