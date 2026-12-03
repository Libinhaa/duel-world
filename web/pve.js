// ==================== PvE MODES HUB (CAMPAIGN MASTERY, TOWER, BOSS RAIDS, PUZZLES) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  function starsStr(n) {
    return '★'.repeat(Math.max(0, Math.min(3, n))) + '☆'.repeat(Math.max(0, 3 - Math.min(3, n)));
  }

  function switchPveMode(mode) {
    document.querySelectorAll('#pveModeTabs button').forEach(b => b.classList.toggle('active', b.dataset.pve === mode));
    document.querySelectorAll('.pve-subpanel').forEach(p => p.classList.toggle('hidden', p.id !== 'pve-' + mode));
    if (mode === 'campaign') loadPveCampaign();
    if (mode === 'tower') loadPveTower();
    if (mode === 'raid') loadPveRaid();
    if (mode === 'puzzles') loadPvePuzzles();
  }

  document.getElementById('pveModeTabs')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-pve]');
    if (!btn) return;
    playSFX('click');
    switchPveMode(btn.dataset.pve);
  });

  // Update stamina cost labels when difficulty changes
  const diffSel = $('duelDifficultySelect');
  function syncDifficultyLabels() {
    const d = diffSel?.value || 'normal';
    const cost = d === 'shadow' ? 15 : d === 'hard' ? 10 : 5;
    if ($('startPvEDuelBtn')) $('startPvEDuelBtn').textContent = `⚔️ AUTO-DUEL (-${cost}⚡)`;
    if ($('startManualPvEBtn')) $('startManualPvEBtn').textContent = `🎮 MANUAL PvE (-${cost}⚡)`;
  }
  diffSel?.addEventListener('change', syncDifficultyLabels);

  // ---------- 1. CAMPAIGN MASTERY & QUICK-SWEEP ----------
  async function loadPveCampaign() {
    const box = $('pveCampaignGrid');
    if (!box) return;
    try {
      const { subzones, total_stars, max_stars } = await api('/pve/campaign');
      if ($('pveTotalStars')) $('pveTotalStars').textContent = `★ ${total_stars} / ${max_stars} Campaign Stars`;
      box.innerHTML = '';
      (subzones || []).forEach(sz => {
        const div = document.createElement('div');
        div.className = `pve-card ${sz.is_spotlight ? 'spotlight' : ''}`;
        const canSweepN = sz.normal_stars >= 3;
        const canSweepH = sz.hard_stars >= 3;
        const canSweepS = sz.shadow_stars >= 3;
        const bestSweepDiff = canSweepS ? 'shadow' : canSweepH ? 'hard' : canSweepN ? 'normal' : '';
        div.innerHTML = `
          <div class="row-between">
            <strong class="cinzel" style="font-size:0.88rem;color:var(--gold-bright);">${escapeHtml(sz.npc_name)}</strong>
            ${sz.is_spotlight ? '<span class="pve-pill hot">🔥 2x SPOTLIGHT</span>' : `<span class="pve-pill">Tier ${sz.zone_tier}</span>`}
          </div>
          <div class="muted" style="font-size:0.74rem;margin:2px 0 6px;">${escapeHtml(sz.zone_name)} • ${escapeHtml(sz.name)} (${escapeHtml(sz.archetype_focus || 'Mixed')})</div>
          <div class="pve-stars-row">
            <span>Normal: <b class="gold-txt">${starsStr(sz.normal_stars)}</b></span>
            <span>Hard: <b class="cyan-txt">${starsStr(sz.hard_stars)}</b></span>
            <span>Shadow: <b class="purp-txt">${starsStr(sz.shadow_stars)}</b></span>
          </div>
          <div class="row-between" style="margin-top:8px;">
            <span class="muted" style="font-size:0.72rem;">Wins: ${sz.total_wins} • Pity: ${sz.pity_counter}/10</span>
            ${bestSweepDiff
              ? `<button class="btn-gold sm sweep-btn">⚡ Quick-Sweep (${bestSweepDiff})</button>`
              : '<span class="muted" style="font-size:0.7rem;">Reach 3★ to unlock Sweep</span>'}
          </div>
        `;
        const sBtn = div.querySelector('.sweep-btn');
        if (sBtn) {
          sBtn.onclick = async () => {
            try {
              const { sweep } = await api('/pve/sweep', 'POST', { subzone_id: sz.subzone_id, difficulty: bestSweepDiff, runs: 1 });
              playSFX('victory');
              const drops = (sweep.cards_dropped || []).map(c => c.name).join(', ');
              toast(`⚡ Swept ${sz.npc_name} (${sweep.difficulty}): +${sweep.dp_awarded} DP, +${sweep.xp_awarded} XP${sweep.shadow_essence ? `, +${sweep.shadow_essence} Essence` : ''}${drops ? ` • 🎁 ${drops}` : ''}!`);
              refreshHUD(); loadPveCampaign();
            } catch (e) { playSFX('error'); toast(e.message); }
          };
        }
        box.appendChild(div);
      });
    } catch (e) { box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`; }
  }

  // ---------- 2. MILLENNIUM TOWER (50 FLOORS) ----------
  function renderTower(t) {
    if (!t) return;
    $('towerFloorBadge').textContent = `FLOOR ${t.current_floor} / 50`;
    $('towerBestBadge').textContent = `Best: F${t.best_floor}`;
    $('towerLPBadge').textContent = `Carry-Over LP: ${t.current_lp} / 8000`;
    $('towerBossInfo').innerHTML = `
      <strong style="color:${t.is_boss_floor ? 'var(--gold-bright)' : 'var(--cyan)'};">${t.is_boss_floor ? '👑 BOSS FLOOR: ' : '⚔️ '}${escapeHtml(t.floor_boss)}</strong>
      <div class="muted" style="margin-top:3px;">Active Modifier: <strong>${escapeHtml(t.floor_modifier)}</strong>${t.active_blessing ? ` • Blessing: <strong style="color:var(--green)">+250 ATK (${t.blessing_floors_left}F left)</strong>` : ''}</div>
    `;
    const sancBox = $('towerSanctuaryBox');
    if (sancBox) sancBox.classList.toggle('hidden', !t.pending_sanctuary);
    if ($('towerFightBtn')) $('towerFightBtn').disabled = !!t.pending_sanctuary;
  }

  async function loadPveTower() {
    try {
      const { tower } = await api('/pve/tower');
      renderTower(tower);
    } catch (e) { toast(e.message); }
  }

  $('towerFightBtn')?.addEventListener('click', async () => {
    try {
      playSFX('summon');
      const { result } = await api('/pve/tower/fight', 'POST', {});
      renderTower(result.tower);
      $('towerLogBox').textContent = result.summary;
      playSFX(result.won ? 'victory' : 'defeat');
      toast(result.summary);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  });

  document.querySelectorAll('[data-blessing]').forEach(btn => {
    btn.onclick = async () => {
      try {
        const { tower } = await api('/pve/tower/blessing', 'POST', { choice: btn.dataset.blessing });
        playSFX('spellActivate');
        renderTower(tower);
        toast(`Sanctuary choice applied: ${btn.textContent.trim()}`);
      } catch (e) { toast(e.message); }
    };
  });

  // ---------- 3. WEEKLY SHADOW BOSS RAID ----------
  function renderRaid(r) {
    if (!r) return;
    const pct = Math.min(100, Math.round((r.my_total_damage / Math.max(1, r.max_lp)) * 100));
    $('raidHeaderBox').innerHTML = `
      <div class="row-between">
        <div>
          <strong class="cinzel" style="font-size:1rem;color:var(--gold-bright);">👹 ${escapeHtml(r.name)} — ${escapeHtml(r.title)}</strong>
          <div class="muted" style="font-size:0.78rem;margin-top:2px;">${escapeHtml(r.passive_skill)}</div>
        </div>
        <div class="btn-row">
          ${r.is_enraged ? '<span class="pve-pill hot">🔥 ENRAGED (50%+)</span>' : ''}
          <span class="pve-pill">🔑 Keys: ${r.keys_remaining}/3</span>
        </div>
      </div>
      <div class="lp-gauge segmented" style="margin-top:10px;height:14px;"><div class="lp-fill opp" style="width:${pct}%"></div></div>
      <div class="row-between" style="margin-top:4px;font-size:0.78rem;">
        <span>Your Total Raid Damage: <strong style="color:var(--gold-bright)">${r.my_total_damage.toLocaleString()}</strong> / ${r.max_lp.toLocaleString()} (${pct}%)</span>
        <span class="muted">Chests Claimed: ${(r.chests_claimed || []).length}/3 (5k • 15k • 25k)</span>
      </div>
    `;
    const lb = $('raidLeaderboardBox');
    if (lb) {
      lb.innerHTML = (r.leaderboard || []).map((e, i) =>
        `<div class="list-item" style="padding:6px 10px;"><span><strong style="color:var(--gold-bright)">#${i + 1}</strong> ${escapeHtml(e.username)}</span><strong>${e.total_damage.toLocaleString()} dmg</strong></div>`
      ).join('') || '<div class="muted">No raid damage recorded yet — be the first!</div>';
    }
  }

  async function loadPveRaid() {
    try {
      const { raid } = await api('/pve/raid');
      renderRaid(raid);
    } catch (e) { toast(e.message); }
  }

  $('raidAttackBtn')?.addEventListener('click', async () => {
    try {
      playSFX('directAttack');
      const { result } = await api('/pve/raid/attack', 'POST', {});
      renderRaid(result.raid);
      let msg = `👹 Dealt ${result.damage_dealt.toLocaleString()} damage over ${result.turns_survived} turns (+${result.dp_awarded} DP)!`;
      if (result.chests_opened && result.chests_opened.length) {
        msg += ` 🎁 ${result.chests_opened.join(' | ')}`;
        playSFX('victory');
      }
      $('raidLogBox').textContent = msg;
      toast(msg);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  });

  // ---------- 4. 1-TURN LETHAL MANUAL DUEL PUZZLES ----------
  async function loadPvePuzzles() {
    const box = $('pvePuzzlesGrid');
    if (!box) return;
    try {
      const { puzzles } = await api('/pve/puzzles');
      box.innerHTML = '';
      (puzzles || []).forEach(p => {
        const div = document.createElement('div');
        div.className = `pve-card ${p.cleared ? 'cleared' : ''}`;
        div.innerHTML = `
          <div class="row-between">
            <strong class="cinzel" style="font-size:0.88rem;color:var(--gold-bright);">${escapeHtml(p.title)}</strong>
            <span class="pve-pill ${p.cleared ? 'ok' : ''}">${p.cleared ? '✅ SOLVED' : escapeHtml(p.expansion + ' • ' + p.difficulty)}</span>
          </div>
          <div class="muted" style="font-size:0.78rem;margin:6px 0 10px;">${escapeHtml(p.description)}</div>
          <div class="row-between">
            <span style="font-size:0.76rem;color:var(--cyan);">Reward: +${p.reward_sc} SC • +${p.reward_dust} Dust</span>
            <button class="btn-cyan sm solve-puz-btn">🎮 ${p.cleared ? 'Replay' : 'Solve Puzzle'}</button>
          </div>
        `;
        div.querySelector('.solve-puz-btn').onclick = async () => {
          try {
            playSFX('turnChange');
            document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
            document.getElementById('duelLog').textContent = '';
            const { duel } = await api(`/pve/puzzles/${p.id}/start`, 'POST', {});
            renderManualBoard(duel);
            document.getElementById('duelStage')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
            toast(`🧩 Puzzle loaded on the Playmat — win this turn!`);
          } catch (e) { playSFX('error'); toast(e.message); }
        };
        box.appendChild(div);
      });
    } catch (e) { box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`; }
  }

  window.PvEHub = { loadPveCampaign, loadPveTower, loadPveRaid, loadPvePuzzles, switchPveMode };
})();
