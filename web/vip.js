// ==================== VIP CENTER (TIERS 0-5 • VIP AUTO-FARM DISABLED FOR FUTURE FEATURE) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  let vipState = null;

  function renderVIPCenter(v) {
    vipState = v;
    const hudBtn = $('hudVipBtn');
    if (hudBtn) {
      hudBtn.textContent = `👑 VIP ${v.vip_level}`;
      hudBtn.classList.toggle('active-vip', v.vip_level >= 1);
    }

    const statusBox = $('vipStatusBox');
    if (statusBox) {
      const nextStr = v.next_tier_points > 0
        ? `Progress to VIP ${v.vip_level + 1}: <strong>${v.vip_points} / ${v.next_tier_points} VIP Pts</strong>`
        : `<strong style="color:var(--gold-bright);">MAX VIP TIER REACHED</strong> (${v.vip_points} VIP Pts)`;
      const pct = v.next_tier_points > 0 ? Math.min(100, Math.round((v.vip_points / v.next_tier_points) * 100)) : 100;
      statusBox.innerHTML = `
        <div class="row-between" style="flex-wrap:wrap;gap:8px;">
          <div>
            <strong class="cinzel" style="font-size:1rem;color:var(--gold-bright);">👑 VIP ${v.vip_level} — ${escapeHtml(v.tier_name)}</strong>
            <div class="muted" style="font-size:0.78rem;margin-top:2px;">${nextStr}</div>
          </div>
          <div class="btn-row">
            <span class="pve-pill hot">⚡ ${v.farm_speed_mult.toFixed(2)}x Farm</span>
            <span class="pve-pill">⏳ ${v.offline_cap_hours}h Cap</span>
            <span class="pve-pill ok">+${v.dp_bonus_pct}% DP</span>
            ${v.drop_bonus_pct ? `<span class="pve-pill ok">+${v.drop_bonus_pct}% Drops</span>` : ''}
          </div>
        </div>
        <div class="vip-progress-track"><div class="vip-progress-fill" style="width:${pct}%;"></div></div>
      `;
    }

    const dailyBtn = $('vipDailyClaimBtn');
    if (dailyBtn) {
      dailyBtn.disabled = !v.can_daily_claim;
      dailyBtn.textContent = v.can_daily_claim ? '🎁 Daily +25 VIP Pts' : '✓ Daily VIP Claimed';
    }

    const grid = $('vipTiersGrid');
    if (grid) {
      grid.innerHTML = '';
      (v.tiers || []).forEach(t => {
        const unlocked = v.vip_level >= t.level;
        const isCurrent = v.vip_level === t.level;
        const div = document.createElement('div');
        div.className = `vip-tier-card ${isCurrent ? 'current' : unlocked ? 'unlocked' : ''}`;
        const needed = Math.max(0, t.required_points - v.vip_points);
        div.innerHTML = `
          <div class="row-between">
            <strong class="cinzel" style="color:${isCurrent ? 'var(--gold-bright)' : unlocked ? 'var(--cyan)' : '#fff'};">VIP ${t.level} • ${escapeHtml(t.name)}</strong>
            <span class="pve-pill ${isCurrent ? 'hot' : unlocked ? 'ok' : ''}">${isCurrent ? 'ACTIVE' : unlocked ? 'UNLOCKED' : `${t.required_points} Pts`}</span>
          </div>
          <div class="muted" style="font-size:0.75rem;margin:6px 0;">⚡ ${t.farm_speed_mult}x Farm • ⏳ ${t.offline_cap_hours}h • +${t.dp_bonus_pct}% DP${t.drop_bonus_pct ? ` • +${t.drop_bonus_pct}% Drops` : ''}</div>
          <div class="row-between" style="margin-top:8px;font-size:0.74rem;">
            <span class="muted">${t.level >= 1 ? (unlocked ? '✓ Active perks' : `${needed} pts to unlock`) : 'Free Duelist'}</span>
            ${needed > 0 && needed <= 5000
              ? `<button class="btn-gold sm vip-quick-up" data-sc="${Math.max(50, needed)}">Unlock (${Math.max(50, needed)} SC)</button>`
              : ''}
          </div>
        `;
        const upBtn = div.querySelector('.vip-quick-up');
        if (upBtn) {
          upBtn.onclick = () => upgradeVIP(parseInt(upBtn.dataset.sc, 10));
        }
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

  async function upgradeVIP(scAmount) {
    const q = `Spend ${scAmount} Soul Crystals for +${scAmount} VIP Points?`;
    if (!confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) return;
    try {
      const r = await api('/vip/upgrade', 'POST', { sc_amount: scAmount });
      playSFX('victory');
      toast(`👑 Upgraded to VIP ${r.vip.vip_level} (${r.vip.tier_name})! ${r.soul_crystals} SC left.`);
      renderVIPCenter(r.vip);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  }

  $('hudVipBtn')?.addEventListener('click', () => { playSFX('click'); switchTab('store'); loadVIP(); });
  $('vipUpgrade100Btn')?.addEventListener('click', () => upgradeVIP(100));
  $('vipUpgrade250Btn')?.addEventListener('click', () => upgradeVIP(250));
  $('vipDailyClaimBtn')?.addEventListener('click', async () => {
    try {
      const r = await api('/vip/daily-claim', 'POST', {});
      playSFX('victory');
      toast(`🎁 Claimed +${r.claimed_vip_points} Daily VIP Points! (VIP ${r.vip.vip_level})`);
      renderVIPCenter(r.vip);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  });

  window.VIPHub = { loadVIP, stopLoop: () => {} };
})();
