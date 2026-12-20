// ==================== COMMUNITY MINI-TOURNAMENTS (4 OR 8 PLAYERS, DP PRIZE POOL) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  async function loadTournaments() {
    const box = $('tournamentsListBox');
    if (!box) return;
    try {
      const { tournaments } = await api('/tournaments');
      const list = tournaments || [];
      if (!list.length) {
        box.innerHTML = '<div class="muted">No tournaments yet — host the first 4- or 8-player cup above!</div>';
        return;
      }
      box.innerHTML = list.map(t => {
        const isOpen = t.status === 'open';
        const feeTxt = t.entry_fee_dp > 0 ? `${t.entry_fee_dp} DP entry` : 'Free Entry';
        const statusPill = isOpen
          ? `<span class="pve-pill hot">${t.current_players}/${t.max_players} OPEN</span>`
          : `<span class="pve-pill ok">🏆 ${escapeHtml(t.winner_name || 'DONE')}</span>`;
        const actionBtn = isOpen && !t.joined
          ? `<button class="btn-gold sm" data-t-join="${escapeHtml(t.id)}">Join (${feeTxt})</button>`
          : (t.joined && isOpen ? '<span class="pve-pill ok">Joined</span>' : '');
        return `
          <div class="list-item" style="gap:10px;flex-wrap:wrap;">
            <div style="min-width:180px;flex:1;">
              <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;">
                <strong class="cinzel" style="color:var(--gold-bright);">${escapeHtml(t.name)}</strong>
                ${statusPill}
              </div>
              <div class="muted" style="font-size:0.75rem;margin-top:2px;">
                ${t.max_players}-Player Bracket • ${feeTxt} • Prize Pool: <strong style="color:var(--gold-bright);">${Number(t.prize_pool_dp || 0).toLocaleString()} DP</strong> (70% / 30%)
              </div>
            </div>
            <div class="btn-row">
              <button class="btn-ghost sm" data-t-view="${escapeHtml(t.id)}">Bracket</button>
              ${actionBtn}
            </div>
          </div>
        `;
      }).join('');

      box.querySelectorAll('[data-t-join]').forEach(btn => {
        btn.onclick = async () => {
          try {
            const res = await api(`/tournaments/${btn.dataset.tJoin}/join`, 'POST', {});
            playSFX(res.tournament?.status === 'completed' ? 'victory' : 'click');
            toast(res.tournament?.status === 'completed'
              ? `🏆 Tournament complete! Champion: ${res.tournament.winner_name}!`
              : `✅ Joined '${res.tournament.name}'!`);
            refreshHUD();
            loadTournaments();
            if (res.tournament?.status === 'completed') openBracket(res.tournament.id);
          } catch (e) { playSFX('error'); toast(e.message); }
        };
      });
      box.querySelectorAll('[data-t-view]').forEach(btn => {
        btn.onclick = () => openBracket(btn.dataset.tView);
      });
    } catch (e) {
      box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  async function openBracket(id) {
    const modal = $('tournamentBracketModal');
    const body = $('tournamentBracketBody');
    if (!modal || !body) return;
    modal.classList.remove('hidden');
    body.innerHTML = '<div class="muted">Loading bracket...</div>';
    try {
      const { tournament: t, participants, matches } = await api(`/tournaments/${id}`);
      const rounds = new Map();
      (matches || []).forEach(m => {
        if (!rounds.has(m.round_num)) rounds.set(m.round_num, []);
        rounds.get(m.round_num).push(m);
      });
      const matchesHtml = rounds.size
        ? [...rounds.entries()].map(([rn, ms]) => `
            <div style="margin-top:8px;">
              <strong class="cinzel" style="font-size:0.82rem;color:var(--gold-bright);">ROUND ${rn}</strong>
              <div class="stack" style="margin-top:4px;">
                ${ms.map(m => `
                  <div class="list-item" style="padding:6px 10px;font-size:0.8rem;">
                    <span>${escapeHtml(m.player_a_name)} <span class="muted">vs</span> ${escapeHtml(m.player_b_name)}</span>
                    <strong style="color:var(--green);">🏆 ${escapeHtml(m.winner_name)}</strong>
                  </div>
                `).join('')}
              </div>
            </div>
          `).join('')
        : '<div class="muted" style="margin-top:8px;">Bracket runs automatically once all slots are filled!</div>';

      const actionHtml = t.status === 'open' && t.joined
        ? (t.is_creator
            ? `<div style="margin-top:10px;text-align:right;"><button class="btn-outline sm" id="cancelTournBtn" style="border-color:var(--red);color:#fca5a5;">✕ Cancel & Refund All</button></div>`
            : `<div style="margin-top:10px;text-align:right;"><button class="btn-outline sm" id="leaveTournBtn">↩ Leave & Refund DP</button></div>`)
        : '';

      body.innerHTML = `
        <div class="status-box" style="margin-bottom:10px;">
          <strong class="cinzel" style="color:var(--gold-bright);">${escapeHtml(t.name)}</strong>
          <div class="muted" style="font-size:0.76rem;margin-top:2px;">
            ${t.current_players}/${t.max_players} Players • Prize Pool: <strong>${Number(t.prize_pool_dp || 0).toLocaleString()} DP</strong>
            ${t.winner_name ? ` • 🏆 Champion: <strong style="color:var(--gold-bright);">${escapeHtml(t.winner_name)}</strong>` : ''}
          </div>
        </div>
        <div class="muted" style="font-size:0.74rem;margin-bottom:4px;">Entrants: ${(participants || []).map(p => escapeHtml(p.username)).join(', ') || 'None'}</div>
        ${matchesHtml}
        ${actionHtml}
      `;
      $('cancelTournBtn')?.addEventListener('click', async () => {
        try {
          await api(`/tournaments/${t.id}/cancel`, 'POST', {});
          playSFX('click');
          toast('↩ Tournament cancelled and entry fees refunded!');
          $('tournamentBracketModal')?.classList.add('hidden');
          refreshHUD();
          loadTournaments();
        } catch (e) { playSFX('error'); toast(e.message); }
      });
      $('leaveTournBtn')?.addEventListener('click', async () => {
        try {
          await api(`/tournaments/${t.id}/leave`, 'POST', {});
          playSFX('click');
          toast('↩ Left tournament and refunded entry fee!');
          $('tournamentBracketModal')?.classList.add('hidden');
          refreshHUD();
          loadTournaments();
        } catch (e) { playSFX('error'); toast(e.message); }
      });
    } catch (e) {
      body.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  $('createTournamentBtn')?.addEventListener('click', async () => {
    const btn = $('createTournamentBtn');
    if (btn?.disabled) return;
    const name = ($('tournNameInput')?.value || '').trim();
    const max_players = parseInt($('tournSizeSelect')?.value || '4', 10);
    const entry_fee_dp = Math.max(0, parseInt($('tournFeeInput')?.value || '0', 10) || 0);
    if (name.length < 3) { toast('Enter a tournament name (3+ chars).'); return; }
    if (btn) btn.disabled = true;
    try {
      await api('/tournaments', 'POST', { name, max_players, entry_fee_dp });
      playSFX('summon');
      toast(`🏆 Created '${name}' (${max_players} players, ${entry_fee_dp} DP entry)!`);
      if ($('tournNameInput')) $('tournNameInput').value = '';
      refreshHUD();
      loadTournaments();
    } catch (e) { playSFX('error'); toast(e.message); }
    finally { if (btn) btn.disabled = false; }
  });

  $('refreshTournamentsBtn')?.addEventListener('click', loadTournaments);
  $('closeBracketModalBtn')?.addEventListener('click', () => $('tournamentBracketModal')?.classList.add('hidden'));
  $('tournamentBracketModal')?.addEventListener('click', (e) => { if (e.target.id === 'tournamentBracketModal') e.target.classList.add('hidden'); });

  window.TournamentsHub = { loadTournaments };
})();
