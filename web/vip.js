// ==================== VIP AUTO-FARM SYSTEM (TIERS 0-5 + LIVE CONTINUOUS LOOP) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  let vipState = null;
  let loopActive = false;
  let loopTimer = null;
  let autoCollectTimer = null;
  let sessionStats = { wins: 0, losses: 0, dp: 0, drops: 0 };

  function updateBanner() {
    const banner = $('vipAutoFarmBanner');
    const statsEl = $('vipAutoFarmStats');
    const toggleBtn = $('vipAutoFarmToggleBtn');
    const vipLv = vipState ? vipState.vip_level : 0;

    if (toggleBtn) {
      if (loopActive) {
        toggleBtn.textContent = `🤖 VIP AUTO-FARM: ON (VIP ${vipLv})`;
        toggleBtn.classList.add('running');
      } else {
        toggleBtn.textContent = vipLv >= 1 ? `🤖 VIP AUTO-FARM: OFF` : `🔒 VIP AUTO-FARM (VIP 1+)`;
        toggleBtn.classList.remove('running');
      }
    }
    if (banner) banner.classList.toggle('hidden', !loopActive);
    if (statsEl) {
      const acLabel = vipState?.auto_collect ? ' • Auto-Collect ON' : '';
      statsEl.textContent = `🤖 VIP ${vipLv} Auto-Farm Active (${vipState?.farm_speed_mult || 1}x)${acLabel} • ${sessionStats.wins}W / ${sessionStats.losses}L • +${sessionStats.dp.toLocaleString()} DP • ${sessionStats.drops} Drops`;
    }
  }

  function stopLoop(silent = false) {
    loopActive = false;
    if (loopTimer) { clearTimeout(loopTimer); loopTimer = null; }
    if (autoCollectTimer) { clearInterval(autoCollectTimer); autoCollectTimer = null; }
    updateBanner();
    if (!silent) toast('⏹ VIP Auto-Farm paused.');
  }

  async function runAutoFarmTick() {
    if (!loopActive) return;
    // Pause tick if Manual PvE duel is open, or another duel/blitz is currently running
    if ((typeof manualState !== 'undefined' && manualState && !manualState.finished) ||
        (typeof duelRunning !== 'undefined' && duelRunning) ||
        (typeof blitzRunning !== 'undefined' && blitzRunning)) {
      loopTimer = setTimeout(runAutoFarmTick, 1200);
      return;
    }

    try {
      const duel = await executePvEDuel(true);
      if (duel) {
        if (duel.player_won) sessionStats.wins++;
        else sessionStats.losses++;
        sessionStats.dp += duel.dp_awarded || 0;
        if (duel.card_dropped) sessionStats.drops++;
        updateBanner();
      }
    } catch (e) {
      console.warn('VIP Auto-Farm tick:', e);
    }

    if (!loopActive) return;
    const delay = Math.max(400, (vipState && vipState.loop_speed_ms) || 1200);
    loopTimer = setTimeout(runAutoFarmTick, delay);
  }

  function startLoop() {
    if (!vipState || !vipState.autofarm_unlocked) {
      toast('🔒 Reach VIP 1 (100 VIP Pts) to unlock Continuous Auto-Farm! Claim +25 free Daily VIP Pts or upgrade in Shop.');
      switchTab('store');
      return;
    }
    if (loopActive) return;
    loopActive = true;
    sessionStats = { wins: 0, losses: 0, dp: 0, drops: 0 };
    updateBanner();
    toast(`🤖 VIP ${vipState.vip_level} Continuous Auto-Farm started!`);
    runAutoFarmTick();

    // Auto-Collect idle farm every 3 minutes when VIP 2+ has Auto-Collect enabled
    if (vipState.auto_collect) {
      autoCollectTimer = setInterval(async () => {
        if (!loopActive) return;
        try {
          const r = await api('/farm/collect', 'POST', {});
          if (r && r.dp_earned > 0) {
            toast(`🌾 VIP Auto-Collect: +${r.dp_earned} DP, +${r.xp_earned} XP!`);
            refreshHUD();
          }
        } catch (_) { /* ignore if too early or no active farm zone */ }
      }, 180000);
    }
  }

  function renderVIPCenter(v) {
    vipState = v;
    const hudBtn = $('hudVipBtn');
    if (hudBtn) {
      hudBtn.textContent = `👑 VIP ${v.vip_level}${v.autofarm_enabled ? ' • AUTO' : ''}`;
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
            <span class="pve-pill hot">⚡ ${v.farm_speed_mult.toFixed(2)}x Farm Speed</span>
            <span class="pve-pill">⏳ ${v.offline_cap_hours}h Cap</span>
            <span class="pve-pill ok">+${v.dp_bonus_pct}% DP</span>
            <span class="pve-pill">${v.autofarm_unlocked ? '🤖 Auto-Farm Ready' : '🔒 Auto-Farm (VIP 1)'}</span>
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
          <div class="muted" style="font-size:0.75rem;margin:6px 0;">${escapeHtml(t.perks_summary)}</div>
          <div class="row-between" style="margin-top:8px;font-size:0.74rem;">
            <span>⚡ ${t.farm_speed_mult}x • ⏳ ${t.offline_cap_hours}h • +${t.dp_bonus_pct}% DP</span>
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

    // Resume live loop if backend says autofarm_enabled is true and user hasn't stopped it
    if (v.autofarm_enabled && v.autofarm_unlocked && !loopActive) {
      startLoop();
    } else if (!v.autofarm_enabled && loopActive) {
      stopLoop(true);
    } else {
      updateBanner();
    }
  }

  async function loadVIP() {
    try {
      const { vip } = await api('/vip/status');
      renderVIPCenter(vip);
    } catch (e) { console.warn('VIP load:', e); }
  }

  async function upgradeVIP(scAmount) {
    if (!confirm(`Spend ${scAmount} Soul Crystals for +${scAmount} VIP Points?`)) return;
    try {
      const r = await api('/vip/upgrade', 'POST', { sc_amount: scAmount });
      playSFX('victory');
      toast(`👑 Upgraded to VIP ${r.vip.vip_level} (${r.vip.tier_name})! ${r.soul_crystals} SC left.`);
      renderVIPCenter(r.vip);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  }

  async function toggleVIPAutoFarm() {
    if (!vipState) await loadVIP();
    if (!vipState || !vipState.autofarm_unlocked) {
      toast('🔒 Reach VIP 1 (100 VIP Pts) to unlock Continuous Auto-Farm!');
      switchTab('store');
      return;
    }
    const nextEnabled = !loopActive;
    try {
      const r = await api('/vip/autofarm/toggle', 'POST', { enabled: nextEnabled, auto_collect: !!vipState.auto_collect || vipState.vip_level >= 2 });
      vipState = r.vip;
      if (nextEnabled) {
        startLoop();
      } else {
        stopLoop(false);
      }
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  }

  // Event bindings
  $('hudVipBtn')?.addEventListener('click', () => { playSFX('click'); switchTab('store'); loadVIP(); });
  $('vipAutoFarmToggleBtn')?.addEventListener('click', toggleVIPAutoFarm);
  $('vipStopBannerBtn')?.addEventListener('click', () => { if (loopActive) toggleVIPAutoFarm(); });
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

  window.VIPHub = { loadVIP, stopLoop: () => stopLoop(true), toggleVIPAutoFarm };
})();
