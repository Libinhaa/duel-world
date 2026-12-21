// ==================== EXCLUSIVE GAME MODES HUB (CAMPAIGN, MILLENNIUM TOWER, SHADOW RAID, PUZZLES) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const pt = (en, br, es) => {
    const lang = (window.getLang ? window.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    if (lang.startsWith('pt')) return br;
    if (lang.startsWith('es')) return es;
    return en;
  };

  let campaignCache = [];
  let campaignTierFilter = 'all';

  function starsStr(n) {
    return '★'.repeat(Math.max(0, Math.min(3, n))) + '☆'.repeat(Math.max(0, 3 - Math.min(3, n)));
  }

  // Unified PvE Duel button uses #startDuelBtn + Auto-Duel Switch in app.js

  // ---------- 1. EXCLUSIVE CAMPAIGN MASTERY WINDOW ----------
  function renderCampaignGrid() {
    const box = $('pveCampaignGrid');
    if (!box) return;
    const q = ($('campaignSearchInput')?.value || '').trim().toLowerCase();

    const filtered = campaignCache.filter(sz => {
      if (campaignTierFilter === 'spotlight' && !sz.is_spotlight) return false;
      if (campaignTierFilter === 'sweep' && sz.normal_stars < 3 && sz.hard_stars < 3 && sz.shadow_stars < 3) return false;
      if (/^[1-5]$/.test(campaignTierFilter) && String(sz.zone_tier) !== campaignTierFilter) return false;
      if (q) {
        const hay = `${sz.npc_name} ${sz.zone_name} ${sz.name} ${sz.archetype_focus || ''}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    box.innerHTML = '';
    if (!filtered.length) {
      box.innerHTML = `<div class="chamfer-panel muted" style="grid-column:1/-1;text-align:center;padding:26px;">${pt('No guardians match the current filter.', 'Nenhum guardião corresponde ao filtro atual.', 'Ningún guardián coincide con el filtro actual.')}</div>`;
      return;
    }

    filtered.forEach(sz => {
      const div = document.createElement('div');
      div.className = `pve-card ${sz.is_spotlight ? 'spotlight' : ''}`;
      const canSweepN = sz.normal_stars >= 3;
      const canSweepH = sz.hard_stars >= 3;
      const canSweepS = sz.shadow_stars >= 3;
      const bestSweepDiff = canSweepS ? 'shadow' : canSweepH ? 'hard' : canSweepN ? 'normal' : '';
      const pityPct = Math.min(100, Math.round(((sz.pity_counter || 0) / 10) * 100));

      div.innerHTML = `
        <div class="row-between">
          <strong class="cinzel" style="font-size:0.94rem;color:var(--gold-bright);">${escapeHtml(sz.npc_name)}</strong>
          ${sz.is_spotlight ? '<span class="pve-pill hot">🔥 2x SPOTLIGHT</span>' : `<span class="pve-pill">Tier ${sz.zone_tier}</span>`}
        </div>
        <div class="muted" style="font-size:0.76rem;margin:3px 0 8px;">${escapeHtml(sz.zone_name)} • ${escapeHtml(sz.name)} • <span style="color:var(--cyan);">${escapeHtml(sz.archetype_focus || 'Mixed')}</span></div>
        <div class="pve-stars-row">
          <span>Normal <b class="gold-txt">${starsStr(sz.normal_stars)}</b></span>
          <span>Hard <b class="cyan-txt">${starsStr(sz.hard_stars)}</b></span>
          <span>Shadow <b class="purp-txt">${starsStr(sz.shadow_stars)}</b></span>
        </div>
        <div style="margin:8px 0 10px;">
          <div class="row-between" style="font-size:0.71rem;margin-bottom:3px;">
            <span class="muted">${pt('Wins', 'Vitórias', 'Victorias')}: <strong>${sz.total_wins}</strong></span>
            <span class="muted">UR Pity: <strong>${sz.pity_counter}/10</strong></span>
          </div>
          <div class="pity-track"><div class="pity-fill" style="width:${pityPct}%;"></div></div>
        </div>
        <div class="row-between" style="gap:6px;flex-wrap:wrap;margin-top:auto;">
          <button class="btn-cyan sm duel-now-btn">⚔️ ${pt('Duel in Arena', 'Duelar na Arena', 'Duelo en Arena')}</button>
          <div class="btn-row">
            ${bestSweepDiff
              ? `<button class="btn-gold sm sweep-1-btn">⚡ ${pt('Sweep 1x', 'Varrer 1x', 'Barrido 1x')}</button><button class="btn-ghost sm sweep-3-btn">⚡ 3x</button>`
              : `<span class="muted" style="font-size:0.7rem;">${pt('3★ unlocks Sweep', '3★ libera Varrer', '3★ desbloquea Barrido')}</span>`}
          </div>
        </div>
      `;

      div.querySelector('.duel-now-btn').onclick = async () => {
        playSFX('click');
        if (typeof window.handoffArenaAutoToBg === 'function') await window.handoffArenaAutoToBg();
        if (typeof activeZoneId !== 'undefined') activeZoneId = sz.zone_id;
        if (typeof activeDuelistId !== 'undefined') activeDuelistId = '';
        if (typeof populateRivalsForZone === 'function') populateRivalsForZone(sz.zone_id);
        const sel = $('rivalSelect');
        if (sel) {
          sel.value = `sz:${sz.subzone_id}`;
          sel.dispatchEvent(new Event('change'));
        }
        if (typeof switchTab === 'function') switchTab('farm');
        document.getElementById('duelStage')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
        toast(`⚔️ Ready to battle ${sz.npc_name} in the Duel Arena!`);
      };

      const doSweep = async (runs) => {
        try {
          const { sweep } = await api('/pve/sweep', 'POST', { subzone_id: sz.subzone_id, difficulty: bestSweepDiff, runs });
          playSFX('victory');
          const drops = (sweep.cards_dropped || []).map(c => c.name).join(', ');
          toast(`⚡ Swept ${sz.npc_name} (${sweep.difficulty} x${runs}): +${sweep.dp_awarded} DP, +${sweep.xp_awarded} XP${sweep.shadow_essence ? `, +${sweep.shadow_essence} Essence` : ''}${drops ? ` • 🎁 ${drops}` : ''}!`);
          refreshHUD();
          loadPveCampaign();
        } catch (e) { playSFX('error'); toast(e.message); }
      };
      div.querySelector('.sweep-1-btn')?.addEventListener('click', () => doSweep(1));
      div.querySelector('.sweep-3-btn')?.addEventListener('click', () => doSweep(3));
      box.appendChild(div);
    });
  }

  async function loadPveCampaign() {
    const box = $('pveCampaignGrid');
    if (!box) return;
    try {
      const { subzones, total_stars, max_stars } = await api('/pve/campaign');
      campaignCache = subzones || [];
      const mastered = campaignCache.filter(s => s.normal_stars >= 3 || s.hard_stars >= 3 || s.shadow_stars >= 3).length;
      const spotlight = campaignCache.find(s => s.is_spotlight);
      const pct = Math.min(100, Math.round(((total_stars || 0) / Math.max(1, max_stars || 135)) * 100));

      if ($('pveTotalStars')) $('pveTotalStars').textContent = `★ ${total_stars} / ${max_stars}`;
      if ($('pveMasteredCount')) $('pveMasteredCount').textContent = `${mastered} / ${campaignCache.length} Stages`;
      if ($('pveSpotlightName')) $('pveSpotlightName').textContent = spotlight ? spotlight.npc_name : 'None';
      if ($('pveStarsProgressFill')) $('pveStarsProgressFill').style.width = `${pct}%`;

      renderCampaignGrid();
    } catch (e) { box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`; }
  }

  $('campaignTierFilters')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-tier]');
    if (!btn) return;
    playSFX('click');
    campaignTierFilter = btn.dataset.tier;
    document.querySelectorAll('#campaignTierFilters .filter-pill').forEach(b => b.classList.toggle('active', b === btn));
    renderCampaignGrid();
  });
  $('campaignSearchInput')?.addEventListener('input', renderCampaignGrid);

  // ---------- 2. EXCLUSIVE MILLENNIUM TOWER WINDOW (50 FLOORS) ----------
  function renderTower(t) {
    if (!t) return;
    const lpPct = Math.max(0, Math.min(100, Math.round((t.current_lp / 8000) * 100)));
    if ($('towerFloorBadge')) $('towerFloorBadge').textContent = `FLOOR ${t.current_floor} / 50`;
    if ($('towerBestBadge')) $('towerBestBadge').textContent = `F${t.best_floor}`;
    if ($('towerLPBadge')) $('towerLPBadge').textContent = `${t.current_lp} / 8000`;
    if ($('towerLPPctText')) $('towerLPPctText').textContent = `${lpPct}%`;
    if ($('towerLPBarFill')) $('towerLPBarFill').style.width = `${lpPct}%`;

    if ($('towerBossInfo')) {
      $('towerBossInfo').innerHTML = `
        <div class="row-between" style="flex-wrap:wrap;gap:6px;">
          <strong class="cinzel" style="font-size:1.02rem;color:${t.is_boss_floor ? 'var(--gold-bright)' : 'var(--cyan)'};">
            ${t.is_boss_floor ? pt('👑 BOSS FLOOR ', '👑 ANDAR CHEFE ', '👑 PISO JEFE ') + t.current_floor + ': ' : pt('⚔️ FLOOR ', '⚔️ ANDAR ', '⚔️ PISO ') + t.current_floor + ': '}${escapeHtml(t.floor_boss)}
          </strong>
          ${t.is_boss_floor ? `<span class="pve-pill hot">🏛️ ${pt('SANCTUARY + SC REWARD', 'SANTUÁRIO + SC', 'SANTUARIO + SC')}</span>` : `<span class="pve-pill">${pt('Standard Floor', 'Andar Padrão', 'Piso Estándar')}</span>`}
        </div>
        <div class="muted" style="margin-top:6px;font-size:0.82rem;">
          ${pt('Active Floor Modifier', 'Modificador do Andar', 'Modificador del Piso')}: <strong style="color:#f8fafc;">${escapeHtml(t.floor_modifier)}</strong>
          ${t.active_blessing ? ` • ${pt('Active Blessing', 'Bênção Ativa', 'Bendición Activa')}: <strong style="color:var(--green)">+250 ATK (${t.blessing_floors_left}F)</strong>` : ''}
        </div>
      `;
    }
    const sancBox = $('towerSanctuaryBox');
    if (sancBox) sancBox.classList.toggle('hidden', !t.pending_sanctuary);
    if ($('towerFightBtn')) $('towerFightBtn').disabled = !!t.pending_sanctuary || t.current_floor > 50;

    // Render 50-Floor Ascent Roadmap
    const mapBox = $('towerRoadmapList');
    if (mapBox) {
      let html = '';
      for (let f = 1; f <= 50; f++) {
        const isBoss = f % 5 === 0;
        const isCur = f === t.current_floor;
        const isCleared = f < t.current_floor;
        const cls = `tower-floor-node ${isCur ? 'current' : isCleared ? 'cleared' : ''} ${isBoss ? 'boss' : ''}`;
        html += `
          <div class="${cls}" data-floor="${f}">
            <span class="tf-num">F${f}</span>
            <span class="tf-label">${isBoss ? '👑 Boss & Sanctuary' : 'Guardian Floor'}</span>
            <span class="tf-state">${isCur ? '⚔️ NOW' : isCleared ? '✅' : isBoss ? '💎 SC' : '🔒'}</span>
          </div>
        `;
      }
      mapBox.innerHTML = html;
      const curEl = mapBox.querySelector('.tower-floor-node.current');
      if (curEl) {
        mapBox.scrollTop = Math.max(0, curEl.offsetTop - mapBox.clientHeight / 2 + curEl.offsetHeight / 2);
      }
    }
  }

  async function loadTowerLeaderboard() {
    const box = $('towerLeaderboardBox');
    const pill = $('towerMyRankPill');
    if (!box) return;
    try {
      const { leaderboard, my_rank } = await api('/pve/tower/leaderboard?limit=50');
      const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
      const isPT = lang.startsWith('pt');
      const isES = lang.startsWith('es');
      const tr = (en, pt, es) => isPT ? pt : (isES ? es : en);

      if (pill) {
        pill.textContent = my_rank
          ? `${tr('Your Rank:', 'Sua posição:', 'Tu puesto:')} #${my_rank.rank} (F${my_rank.best_floor})`
          : `${tr('Your Rank:', 'Sua posição:', 'Tu puesto:')} —`;
      }
      if (!leaderboard || !leaderboard.length) {
        box.innerHTML = `<div class="muted" style="font-size:0.84rem;">${tr('No players on the Tower leaderboard yet.', 'Nenhum jogador no ranking da Torre ainda.', 'Aún no hay jugadores en el ranking de la Torre.')}</div>`;
        return;
      }
      const medal = (r) => r === 1 ? '🥇' : r === 2 ? '🥈' : r === 3 ? '🥉' : `#${r}`;
      const meId = (typeof currentAccountId !== 'undefined') ? currentAccountId : '';
      box.innerHTML = `
        <table style="width:100%;border-collapse:collapse;font-size:0.84rem;">
          <thead>
            <tr style="text-align:left;color:var(--gold);border-bottom:1px solid rgba(244,210,122,0.28);">
              <th style="padding:8px 6px;">#</th>
              <th style="padding:8px 6px;">${tr('Duelist', 'Duelista', 'Duelista')}</th>
              <th style="padding:8px 6px;">${tr('Best Floor', 'Recorde', 'Récord')}</th>
              <th style="padding:8px 6px;">${tr('Current', 'Atual', 'Actual')}</th>
              <th style="padding:8px 6px;">LP</th>
            </tr>
          </thead>
          <tbody>
            ${leaderboard.map(row => {
              const isMe = meId && row.account_id === meId;
              const av = window.PlayerProfileUI?.avatarIcon ? window.PlayerProfileUI.avatarIcon(row.avatar_id) : '👑';
              const fcol = window.PlayerProfileUI?.frameColor ? window.PlayerProfileUI.frameColor(row.frame_id) : '#f4d27a';
              return `<tr style="border-bottom:1px solid rgba(255,255,255,0.06);cursor:pointer;${isMe ? 'background:rgba(244,210,122,0.12);' : ''}" data-open-prof="${escapeHtml(row.account_id)}">
                <td style="padding:8px 6px;font-weight:800;color:${row.rank <= 3 ? 'var(--gold-bright)' : 'inherit'};">${medal(row.rank)}</td>
                <td style="padding:8px 6px;"><div style="display:flex;align-items:center;gap:8px;"><span style="width:28px;height:28px;border-radius:50%;display:inline-flex;align-items:center;justify-content:center;border:2px solid ${fcol};background:#15110b;flex-shrink:0;">${av}</span><div><strong>${escapeHtml(row.username)}</strong>${isMe ? ' <span class="pve-pill hot" style="font-size:0.65rem;">VOCÊ</span>' : ''}<div class="muted" style="font-size:0.72rem;">${escapeHtml(row.rank_tier)} • Lv.${row.duelist_level}</div></div></div></td>
                <td style="padding:8px 6px;font-weight:800;color:var(--cyan);">F${row.best_floor}</td>
                <td style="padding:8px 6px;">F${row.current_floor}</td>
                <td style="padding:8px 6px;color:var(--green);">${Number(row.current_lp || 0).toLocaleString()}</td>
              </tr>`;
            }).join('')}
          </tbody>
        </table>
      `;
      box.querySelectorAll('[data-open-prof]').forEach(trEl => {
        trEl.addEventListener('click', () => window.PlayerProfileUI?.open?.(trEl.dataset.openProf));
      });
    } catch (e) {
      box.innerHTML = `<div class="muted" style="font-size:0.84rem;">${escapeHtml(e.message)}</div>`;
    }
  }

  $('towerLeaderboardRefreshBtn')?.addEventListener('click', loadTowerLeaderboard);

  async function loadPveTower() {
    try {
      const { tower } = await api('/pve/tower');
      renderTower(tower);
      loadTowerLeaderboard();
    } catch (e) { toast(e.message); }
  }

  $('towerFightBtn')?.addEventListener('click', async () => {
    try {
      playSFX('turnChange');
      if (typeof window.handoffArenaAutoToBg === 'function') await window.handoffArenaAutoToBg();
      const { duel } = await api('/pve/tower/duel', 'POST', {});
      if (typeof window.openFloatingDuel === 'function') {
        window.openFloatingDuel(`🗼 Torre do Milênio — Andar ${duel.tower_floor} • ${duel.opponent_name}`);
      } else if (typeof switchTab === 'function') {
        switchTab('farm');
      }
      document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
      const logEl = document.getElementById('duelLog');
      if (logEl) logEl.textContent = '';
      renderManualBoard(duel);
      toast(`🗼 Floor ${duel.tower_floor} duel started vs ${duel.opponent_name}!`);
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

  // ---------- 3. EXCLUSIVE WEEKLY SHADOW BOSS RAID WINDOW ----------
  function renderRaid(r) {
    if (!r) return;
    const pct = Math.min(100, Math.round((r.my_total_damage / Math.max(1, r.max_lp)) * 100));
    const keysHtml = [0, 1, 2].map(i => `<span class="raid-key-pip ${i < r.keys_remaining ? 'active' : ''}">${i < r.keys_remaining ? '🔑' : '○'}</span>`).join('');
    const claimed = new Set((r.chests_claimed || []).map(Number));

    if ($('raidHeaderBox')) {
      $('raidHeaderBox').innerHTML = `
        <div class="mode-hero-top">
          <div>
            <div class="mode-kicker">WEEKLY WORLD BOSS • 8-TURN MAXIMUM DAMAGE ASSAULT</div>
            <h2 class="panel-title" style="margin:4px 0 4px;font-size:1.35rem;">👹 ${escapeHtml(r.name)} — ${escapeHtml(r.title)}</h2>
            <div class="muted" style="font-size:0.84rem;">Passive Skill: <strong style="color:#fca5a5;">${escapeHtml(r.passive_skill)}</strong></div>
          </div>
          <div class="mode-hero-stats">
            <div class="mode-stat-chip gold"><span class="ms-lbl">DAILY KEYS</span><strong>${keysHtml} (${r.keys_remaining}/3)</strong></div>
            <div class="mode-stat-chip purp"><span class="ms-lbl">YOUR DAMAGE</span><strong>${r.my_total_damage.toLocaleString()}</strong></div>
            ${r.is_enraged ? '<div class="mode-stat-chip red"><span class="ms-lbl">BOSS STATE</span><strong>🔥 ENRAGED</strong></div>' : ''}
          </div>
        </div>
        <div class="mode-progress-wrap" style="margin-top:12px;">
          <div class="row-between" style="font-size:0.76rem;margin-bottom:4px;">
            <span>Cumulative Damage Progress: <strong style="color:var(--gold-bright)">${r.my_total_damage.toLocaleString()}</strong> / ${r.max_lp.toLocaleString()}</span>
            <strong style="color:#f87171;">${pct}%</strong>
          </div>
          <div class="lp-gauge segmented" style="height:15px;"><div class="lp-fill opp" style="width:${pct}%"></div></div>
        </div>
      `;
    }

    const msBox = $('raidMilestonesRow');
    if (msBox) {
      const tiers = [
        { tier: 1, dmg: 5000, title: pt('Bronze Shadow Chest', 'Baú Sombrio de Bronze', 'Cofre Sombrío de Bronce'), reward: '+25 SC • +2 Shadow Essence' },
        { tier: 2, dmg: 15000, title: pt('Silver Shadow Chest', 'Baú Sombrio de Prata', 'Cofre Sombrío de Plata'), reward: '+50 SC • +5 Shadow Essence' },
        { tier: 3, dmg: 25000, title: pt('Millennium Boss Chest', 'Baú Chefe do Milênio', 'Cofre Jefe del Milenio'), reward: '+100 SC • +10 Shadow Essence' },
      ];
      msBox.innerHTML = tiers.map(m => {
        const done = claimed.has(m.tier) || r.my_total_damage >= m.dmg;
        return `
          <div class="raid-milestone-card ${done ? 'claimed' : ''}">
            <div class="row-between">
              <strong style="color:${done ? 'var(--green)' : 'var(--gold-bright)'};">${done ? '✅' : '🎁'} ${m.dmg.toLocaleString()} DMG</strong>
              <span class="pve-pill ${done ? 'ok' : ''}">${done ? pt('OPENED', 'ABERTO', 'ABIERTO') : pt('LOCKED', 'BLOQUEADO', 'BLOQUEADO')}</span>
            </div>
            <div style="font-size:0.8rem;font-weight:600;margin-top:4px;">${m.title}</div>
            <div class="muted" style="font-size:0.74rem;margin-top:2px;">${m.reward}</div>
          </div>
        `;
      }).join('');
    }

    const lb = $('raidLeaderboardBox');
    if (lb) {
      const medals = ['🥇', '🥈', '🥉'];
      lb.innerHTML = (r.leaderboard || []).map((e, i) =>
        `<div class="list-item ${i < 3 ? 'top-rank-row' : ''}" style="padding:8px 12px;"><span><strong style="color:var(--gold-bright);margin-right:6px;">${medals[i] || ('#' + (i + 1))}</strong>${escapeHtml(e.username)}</span><strong style="color:var(--cyan);">${e.total_damage.toLocaleString()} dmg</strong></div>`
      ).join('') || '<div class="muted">No raid damage recorded yet — be the first!</div>';
    }
  }

  async function loadPveRaid() {
    try {
      const { raid } = await api('/pve/raid');
      renderRaid(raid);
    } catch (e) { toast(e.message); }
  }

  $('refreshRaidBtn')?.addEventListener('click', loadPveRaid);
  $('raidAttackBtn')?.addEventListener('click', async () => {
    try {
      playSFX('turnChange');
      if (typeof window.handoffArenaAutoToBg === 'function') await window.handoffArenaAutoToBg();
      const { duel } = await api('/pve/raid/duel', 'POST', {});
      if (typeof window.openFloatingDuel === 'function') {
        window.openFloatingDuel(`👹 Shadow Boss Raid • ${duel.opponent_name}`);
      } else if (typeof switchTab === 'function') {
        switchTab('farm');
      }
      document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
      const logEl = document.getElementById('duelLog');
      if (logEl) logEl.textContent = '';
      renderManualBoard(duel);
      toast(`👹 Shadow Boss Raid duel started vs ${duel.opponent_name}! Deal max damage!`);
    } catch (e) { playSFX('error'); toast(e.message); }
  });

  // ---------- 4. EXCLUSIVE 1-TURN LETHAL MANUAL DUEL PUZZLES WINDOW ----------
  async function loadPvePuzzles() {
    const box = $('pvePuzzlesGrid');
    if (!box) return;
    try {
      const { puzzles } = await api('/pve/puzzles');
      const list = puzzles || [];
      const solved = list.filter(p => p.cleared).length;
      const pct = list.length ? Math.round((solved / list.length) * 100) : 0;

      if ($('puzzlesSolvedBadge')) $('puzzlesSolvedBadge').textContent = `${solved} / ${list.length}`;
      if ($('puzzlesPctBadge')) $('puzzlesPctBadge').textContent = `${pct}%`;
      if ($('puzzlesProgressFill')) $('puzzlesProgressFill').style.width = `${pct}%`;

      box.innerHTML = '';
      list.forEach((p, idx) => {
        const div = document.createElement('div');
        div.className = `pve-card ${p.cleared ? 'cleared' : ''}`;
        div.innerHTML = `
          <div class="row-between">
            <strong class="cinzel" style="font-size:0.94rem;color:var(--gold-bright);">#${idx + 1} ${escapeHtml(p.title)}</strong>
            <span class="pve-pill ${p.cleared ? 'ok' : 'hot'}">${p.cleared ? '✅ SOLVED' : escapeHtml(p.expansion + ' • ' + p.difficulty)}</span>
          </div>
          <div class="muted" style="font-size:0.8rem;margin:8px 0 12px;line-height:1.45;">${escapeHtml(p.description)}</div>
          <div class="row-between" style="margin-top:auto;">
            <span class="pve-pill" style="color:var(--cyan);">💎 +${p.reward_sc} SC • ✨ +${p.reward_dust} Dust</span>
            <button class="btn-gold sm solve-puz-btn">🎮 ${p.cleared ? 'Replay Puzzle' : 'Launch Puzzle'}</button>
          </div>
        `;
        div.querySelector('.solve-puz-btn').onclick = async () => {
          try {
            playSFX('turnChange');
            if (typeof window.handoffArenaAutoToBg === 'function') await window.handoffArenaAutoToBg();
            const { duel } = await api(`/pve/puzzles/${p.id}/start`, 'POST', {});
            if (typeof window.openFloatingDuel === 'function') {
              window.openFloatingDuel(`🧩 Puzzle #${idx + 1} • ${p.title || 'Lethal Challenge'}`);
            } else if (typeof switchTab === 'function') {
              switchTab('farm');
            }
            document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
            const dl = document.getElementById('duelLog');
            if (dl) dl.textContent = '';
            renderManualBoard(duel);
            toast(`🧩 Puzzle #${idx + 1} loaded on the Duel Playmat — win this turn!`);
          } catch (e) { playSFX('error'); toast(e.message); }
        };
        box.appendChild(div);
      });
    } catch (e) { box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`; }
  }

  // ---------- 5. ANIME DUELISTS ROSTER (v1.0 EDITION + LEVEL PROGRESSION GATING) ----------
  let animeDuelistsCache = [];
  let duelistPlayerLevel = 1;
  let duelistEraFilter = 'all';
  let modalDuelist = null;

  function duelistStars(tier) {
    const n = Math.max(1, Math.min(5, Number(tier) || 1));
    return '★'.repeat(n) + '☆'.repeat(5 - n);
  }

  function openDuelistDeckModal(d) {
    modalDuelist = d;
    const modal = $('duelistDeckModal');
    if (!modal) return;
    $('duelistDeckMeta').textContent = `${d.era.toUpperCase()} • ${d.arc.toUpperCase()} • LV.${d.unlock_level || 1}+`;
    $('duelistDeckTitle').textContent = `🎭 ${d.name} — ${d.archetype}`;
    const reqBadges = (d.required_editions || []).map(code => {
      const missing = (d.missing_editions || []).includes(code);
      return `<span class="pve-pill ${missing ? '' : 'ok'}">${missing ? '🔒 ' : '✅ '}${escapeHtml(code)}</span>`;
    }).join(' ');
    const canDuel = d.can_duel !== undefined ? !!d.can_duel : (!!d.unlocked && (duelistPlayerLevel >= (d.unlock_level || 1)));
    const lvlOk = d.level_unlocked !== undefined ? !!d.level_unlocked : (duelistPlayerLevel >= (d.unlock_level || 1));
    let lockBanner = '';
    if (!d.unlocked) {
      lockBanner = `<div style="color:#fca5a5;font-size:0.76rem;margin-top:6px;">🔒 Locked in Version 1.0 — requires expansion(s): ${escapeHtml((d.missing_editions || []).join(', '))}</div>`;
    } else if (!lvlOk) {
      lockBanner = `<div style="color:#fbbf24;font-size:0.76rem;margin-top:6px;">🔒 Requires Duelist Level ${d.unlock_level} (Your Level: ${duelistPlayerLevel})</div>`;
    }
    $('duelistDeckSummary').innerHTML = `
      <div style="display:flex;gap:12px;align-items:center;">
        <img class="duelist-ace-img" src="${escapeHtml(d.ace_image_url || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(d.ace_card)}" />
        <div style="min-width:0;flex:1;">
          <strong style="color:var(--gold-bright);">${escapeHtml(d.title)}</strong>
          <div class="muted" style="font-size:0.78rem;margin:3px 0 6px;">Ace Card: <strong style="color:#fff;">${escapeHtml(d.ace_card)}</strong> • ${duelistStars(d.tier)} Tier ${d.tier} • Lv.${d.unlock_level || 1}+</div>
          <div class="btn-row" style="flex-wrap:wrap;gap:4px;">${reqBadges}</div>
          ${lockBanner}
        </div>
      </div>
    `;
    const counts = new Map();
    (d.deck || []).forEach(name => counts.set(name, (counts.get(name) || 0) + 1));
    $('duelistDeckList').innerHTML = [...counts.entries()].map(([name, qty]) =>
      `<div class="duelist-deck-row"><span>${escapeHtml(name)}</span><strong style="color:var(--gold-bright);">x${qty}</strong></div>`
    ).join('');

    const fightBtn = $('duelistModalFightBtn');
    if (fightBtn) {
      fightBtn.classList.toggle('hidden', !canDuel);
    }
    modal.classList.remove('hidden');
  }

  function launchAnimeDuelist(d) {
    if (!d || !d.unlocked) return;
    const lvlOk = d.level_unlocked !== undefined ? !!d.level_unlocked : (duelistPlayerLevel >= (d.unlock_level || 1));
    if (!lvlOk) {
      playSFX('error');
      toast(`🔒 Requires Duelist Level ${d.unlock_level} to challenge ${d.name} (current: Lv.${duelistPlayerLevel})`);
      return;
    }
    playSFX('click');
    $('duelistDeckModal')?.classList.add('hidden');
    if (typeof window.selectAnimeDuelistForArena === 'function') window.selectAnimeDuelistForArena(d);
    if (typeof switchTab === 'function') switchTab('farm');
    document.getElementById('duelStage')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    toast(`🎭 Ready to duel ${d.name} (${d.ace_card}) in the Duel Arena!`);
  }

  function renderAnimeDuelistsGrid() {
    const box = $('animeDuelistsGrid');
    if (!box) return;
    const q = ($('duelistSearchInput')?.value || '').trim().toLowerCase();

    const filtered = animeDuelistsCache.filter(d => {
      if (duelistEraFilter === 'unlocked' && !d.unlocked) return false;
      if (duelistEraFilter === 'locked' && d.unlocked) return false;
      if (!['all', 'unlocked', 'locked'].includes(duelistEraFilter) && d.era !== duelistEraFilter) return false;
      if (q) {
        const hay = `${d.name} ${d.title} ${d.era} ${d.arc} ${d.archetype} ${d.ace_card} lv.${d.unlock_level || 1} tier ${d.tier} ${(d.required_editions || []).join(' ')}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    box.innerHTML = '';
    if (!filtered.length) {
      box.innerHTML = '<div class="chamfer-panel muted" style="grid-column:1/-1;text-align:center;padding:26px;">No anime duelists match the current filter.</div>';
      return;
    }

    filtered.forEach((d, idx) => {
      const lvlOk = d.level_unlocked !== undefined ? !!d.level_unlocked : (duelistPlayerLevel >= (d.unlock_level || 1));
      const canDuel = d.can_duel !== undefined ? !!d.can_duel : (!!d.unlocked && lvlOk);
      const div = document.createElement('div');
      div.className = `pve-card duelist-card ${canDuel ? 'unlocked-duelist' : 'locked-duelist'}`;
      const edBadges = (d.required_editions || []).map(code => {
        const miss = (d.missing_editions || []).includes(code);
        return `<span class="pve-pill ${miss ? '' : 'ok'}">${miss ? '🔒 ' : ''}${escapeHtml(code)}</span>`;
      }).join('');
      const previewCards = [...new Set(d.deck || [])].slice(0, 4).map(c => `<span class="sd-chip">${escapeHtml(c)}</span>`).join('');
      const statusPill = !d.unlocked
        ? '<span class="pve-pill">🔒 LOCKED</span>'
        : (lvlOk
          ? `<span class="pve-pill ok">✅ Lv.${d.unlock_level || 1}+</span>`
          : `<span class="pve-pill hot">🔒 Lv.${d.unlock_level || 1}+</span>`);
      const actionHtml = canDuel
        ? '<button class="btn-gold sm duel-anime-btn">⚔️ Duel in Arena</button>'
        : (d.unlocked
          ? `<span style="font-size:0.74rem;color:#fbbf24;font-weight:600;">🔒 Req. Lv. ${d.unlock_level}</span>`
          : `<span class="muted" style="font-size:0.72rem;">🔒 Requires ${escapeHtml((d.missing_editions || []).join(', '))}</span>`);

      div.innerHTML = `
        <div class="duelist-top">
          <img class="duelist-ace-img" src="${escapeHtml(d.ace_image_url || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(d.ace_card)}" loading="lazy" />
          <div style="min-width:0;flex:1;">
            <div class="row-between" style="gap:6px;">
              <strong class="cinzel" style="font-size:0.95rem;color:${canDuel ? 'var(--gold-bright)' : (d.unlocked ? '#e2e8f0' : '#94a3b8')};">#${idx + 1} ${escapeHtml(d.name)}</strong>
              ${statusPill}
            </div>
            <div class="muted" style="font-size:0.74rem;margin-top:2px;">${escapeHtml(d.era)} • ${escapeHtml(d.arc)}</div>
            <div style="font-size:0.76rem;color:var(--cyan);margin-top:3px;">${duelistStars(d.tier)} Tier ${d.tier} • ${escapeHtml(d.archetype)}</div>
            <div class="muted" style="font-size:0.72rem;margin-top:2px;">Ace: <strong style="color:#e2e8f0;">${escapeHtml(d.ace_card)}</strong></div>
          </div>
        </div>
        <div class="sd-highlights" style="margin:8px 0;">${previewCards}</div>
        <div class="btn-row" style="flex-wrap:wrap;gap:4px;margin-bottom:8px;">${edBadges}</div>
        <div class="row-between" style="gap:6px;margin-top:auto;">
          <button class="btn-ghost sm view-deck-btn">📜 View Deck (${(d.deck || []).length})</button>
          ${actionHtml}
        </div>
      `;
      div.querySelector('.view-deck-btn').onclick = () => openDuelistDeckModal(d);
      const fightBtn = div.querySelector('.duel-anime-btn');
      if (fightBtn) fightBtn.onclick = () => launchAnimeDuelist(d);
      box.appendChild(div);
    });
  }

  async function loadAnimeDuelists() {
    try {
      const res = await api('/pve/duelists');
      animeDuelistsCache = res.duelists || [];
      duelistPlayerLevel = Number(res.player_level || 1);
      const unlocked = res.unlocked_count || 0;
      const total = res.total_count || animeDuelistsCache.length;
      const pct = total ? Math.round((unlocked / total) * 100) : 0;
      if ($('duelistsUnlockedStat')) $('duelistsUnlockedStat').textContent = `${unlocked} / ${total}`;
      if ($('duelistsEditionsStat')) $('duelistsEditionsStat').textContent = (res.unlocked_editions || ['LOB','MRD','SRL','PSV','LON','IOC']).join(' • ');
      if ($('duelistsProgressFill')) $('duelistsProgressFill').style.width = `${pct}%`;
      renderAnimeDuelistsGrid();
      if (typeof window.populateRivalsForZone === 'function' && typeof activeZoneId !== 'undefined') {
        window.populateRivalsForZone(activeZoneId);
      }
    } catch (e) {
      const box = $('animeDuelistsGrid');
      if (box) box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  $('duelistEraFilters')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-era]');
    if (!btn) return;
    playSFX('click');
    duelistEraFilter = btn.dataset.era;
    document.querySelectorAll('#duelistEraFilters .filter-pill').forEach(b => b.classList.toggle('active', b === btn));
    renderAnimeDuelistsGrid();
  });
  $('duelistSearchInput')?.addEventListener('input', renderAnimeDuelistsGrid);
  $('closeDuelistDeckBtn')?.addEventListener('click', () => $('duelistDeckModal')?.classList.add('hidden'));
  $('duelistModalCloseBtn2')?.addEventListener('click', () => $('duelistDeckModal')?.classList.add('hidden'));
  $('duelistDeckModal')?.addEventListener('click', (e) => {
    if (e.target.id === 'duelistDeckModal') e.currentTarget.classList.add('hidden');
  });
  $('duelistModalFightBtn')?.addEventListener('click', () => {
    if (modalDuelist) launchAnimeDuelist(modalDuelist);
  });

  window.PvEHub = {
    loadPveCampaign,
    loadPveTower,
    loadPveRaid,
    loadPvePuzzles,
    loadAnimeDuelists,
    getUnlockedDuelists: () => animeDuelistsCache.filter(d => d.unlocked),
  };
})();
