// ==================== SOCIAL PHASE 1: FRIENDS, PRESENCE, PROFILES & FRIENDLY CHALLENGES ====================
(function () {
  const $ = (id) => document.getElementById(id);

  function presenceMeta(p) {
    if (p === 'online') return { cls: 'online', label: 'Online' };
    if (p === 'recent') return { cls: 'recent', label: 'Away' };
    return { cls: 'offline', label: 'Offline' };
  }

  function formatPresenceBadge(p) {
    const m = presenceMeta(p);
    return `<span class="presence-pill ${m.cls}"><i class="presence-dot"></i>${m.label}</span>`;
  }

  function startDirectTradeWith(accountId, username) {
    $('duelistProfileModal')?.classList.add('hidden');
    if (typeof switchTab === 'function') switchTab('market');
    const inp = $('tradeReceiverId');
    if (inp) {
      inp.value = accountId;
      inp.focus();
    }
    toast(`🤝 Ready to negotiate a trade with ${username || 'duelist'}!`);
  }

  async function sendFriendRequest(payload, onDone) {
    try {
      const r = await api('/social/friends/request', 'POST', payload);
      playSFX('click');
      toast(r?.request?.status === 'accepted' ? '✅ Friend request accepted!' : '📨 Friend request sent!');
      if (onDone) onDone();
      loadSocialHub();
    } catch (e) {
      playSFX('error');
      toast(e.message);
    }
  }

  async function sendFriendlyChallenge(opponentId, username) {
    try {
      await api('/social/challenges', 'POST', { opponent_id: opponentId });
      playSFX('summon');
      toast(`⚔️ Friendly Duel Challenge sent to ${username || 'duelist'}!`);
      loadSocialHub();
    } catch (e) {
      playSFX('error');
      toast(e.message);
    }
  }

  function renderDuelistRow(d, actionsHtml) {
    const gTag = d.guild_tag ? `<span class="guild-chip">[${escapeHtml(d.guild_tag)}]</span> ` : '';
    return `
      <div class="list-item social-row">
        <div class="social-row-info">
          <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;">
            ${formatPresenceBadge(d.presence)}
            ${gTag}<button type="button" class="duelist-link-btn" data-profile-id="${escapeHtml(d.account_id)}">${escapeHtml(d.username)}</button>
            <span class="hud-id-tag">#${d.duelist_id}</span>
          </div>
          <div class="muted" style="font-size:0.75rem;margin-top:2px;">Lv.${d.level} • ${escapeHtml(d.rank_tier)} Div ${d.rank_division} (${d.rank_points} RP)</div>
        </div>
        <div class="btn-row" style="flex-wrap:wrap;">${actionsHtml}</div>
      </div>
    `;
  }

  function bindSocialClicks(root) {
    if (!root) return;
    root.querySelectorAll('[data-profile-id]').forEach(el => {
      el.onclick = () => openDuelistProfile(el.dataset.profileId);
    });
    root.querySelectorAll('[data-trade-id]').forEach(el => {
      el.onclick = () => startDirectTradeWith(el.dataset.tradeId, el.dataset.tradeName);
    });
    root.querySelectorAll('[data-challenge-id]').forEach(el => {
      el.onclick = () => sendFriendlyChallenge(el.dataset.challengeId, el.dataset.challengeName);
    });
    root.querySelectorAll('[data-add-id]').forEach(el => {
      el.onclick = () => sendFriendRequest({ target_id: el.dataset.addId }, () => runSearch());
    });
    root.querySelectorAll('[data-accept-fid]').forEach(el => {
      el.onclick = async () => {
        try {
          await api(`/social/friends/${el.dataset.acceptFid}/accept`, 'PUT', {});
          playSFX('victory');
          toast('✅ Friend added!');
          loadSocialHub();
        } catch (e) { toast(e.message); }
      };
    });
    root.querySelectorAll('[data-remove-fid]').forEach(el => {
      el.onclick = async () => {
        try {
          await api(`/social/friends/${el.dataset.removeFid}`, 'DELETE', {});
          toast('Removed.');
          loadSocialHub();
        } catch (e) { toast(e.message); }
      };
    });
    root.querySelectorAll('[data-resp-ch]').forEach(el => {
      el.onclick = async () => {
        const accept = el.dataset.respAccept === 'true';
        try {
          await api(`/social/challenges/${el.dataset.respCh}/respond`, 'PUT', { accept });
          if (accept) {
            playSFX('turnChange');
            toast('⚔️ Challenge accepted! Opening Live Casual Arena...');
            if (window.LivePvP?.startCasual) window.LivePvP.startCasual();
          } else {
            toast('Challenge declined.');
          }
          loadSocialHub();
        } catch (e) { toast(e.message); }
      };
    });
  }

  async function loadSocialHub() {
    const friendsBox = $('friendsListBox');
    if (!friendsBox) return;
    try {
      const [ov, chRes] = await Promise.all([api('/social/friends'), api('/social/challenges')]);
      const friends = ov.friends || [];
      const incoming = ov.incoming || [];
      const outgoing = ov.outgoing || [];
      const challenges = chRes.challenges || [];

      if ($('friendsCountBadge')) $('friendsCountBadge').textContent = String(friends.length);
      if ($('friendsReqCountBadge')) $('friendsReqCountBadge').textContent = String(incoming.length);

      friendsBox.innerHTML = friends.length
        ? friends.map(fe => renderDuelistRow(fe.duelist, `
            <button class="btn-cyan sm" data-challenge-id="${escapeHtml(fe.duelist.account_id)}" data-challenge-name="${escapeHtml(fe.duelist.username)}">⚔️ Challenge</button>
            <button class="btn-gold sm" data-trade-id="${escapeHtml(fe.duelist.account_id)}" data-trade-name="${escapeHtml(fe.duelist.username)}">🤝 Trade</button>
            <button class="btn-ghost sm" data-remove-fid="${escapeHtml(fe.friendship_id)}" title="Remove Friend">✕</button>
          `)).join('')
        : '<div class="muted">No friends yet — search by Duelist name or #ID above!</div>';
      bindSocialClicks(friendsBox);

      const reqBox = $('friendRequestsBox');
      if (reqBox) {
        const inHtml = incoming.map(fe => renderDuelistRow(fe.duelist, `
          <button class="btn-gold sm" data-accept-fid="${escapeHtml(fe.friendship_id)}">✅ Accept</button>
          <button class="btn-ghost sm" data-remove-fid="${escapeHtml(fe.friendship_id)}">Decline</button>
        `)).join('');
        const outHtml = outgoing.map(fe => renderDuelistRow(fe.duelist, `
          <span class="pve-pill">Pending</span>
          <button class="btn-ghost sm" data-remove-fid="${escapeHtml(fe.friendship_id)}">Cancel</button>
        `)).join('');
        reqBox.innerHTML = (inHtml + outHtml) || '<div class="muted">No pending friend requests.</div>';
        bindSocialClicks(reqBox);
      }

      const chBox = $('friendlyChallengesBox');
      if (chBox) {
        chBox.innerHTML = challenges.length
          ? challenges.map(c => renderDuelistRow(c.other_duelist, c.direction === 'incoming'
            ? `<button class="btn-gold sm" data-resp-ch="${escapeHtml(c.id)}" data-resp-accept="true">⚔️ Accept</button>
               <button class="btn-ghost sm" data-resp-ch="${escapeHtml(c.id)}" data-resp-accept="false">Decline</button>`
            : `<span class="pve-pill hot">Waiting...</span>`
          )).join('')
          : '<div class="muted">No active friendly duel challenges.</div>';
        bindSocialClicks(chBox);
      }
    } catch (e) {
      friendsBox.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  async function runSearch() {
    const inp = $('socialSearchInput');
    const box = $('socialSearchResults');
    if (!inp || !box) return;
    const q = inp.value.trim();
    if (!q) {
      box.innerHTML = '<div class="muted">Enter a Duelist name or #ID (e.g. #42).</div>';
      return;
    }
    try {
      const { duelists } = await api(`/social/search?q=${encodeURIComponent(q)}`);
      if (!duelists || !duelists.length) {
        box.innerHTML = '<div class="muted">No matching duelists found.</div>';
        return;
      }
      box.innerHTML = duelists.map(d => renderDuelistRow(d, `
        <button class="btn-cyan sm" data-add-id="${escapeHtml(d.account_id)}">+ Add Friend</button>
        <button class="btn-gold sm" data-trade-id="${escapeHtml(d.account_id)}" data-trade-name="${escapeHtml(d.username)}">🤝 Trade</button>
      `)).join('');
      bindSocialClicks(box);
    } catch (e) {
      box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  async function openDuelistProfile(accountId) {
    if (!accountId) return;
    const modal = $('duelistProfileModal');
    const body = $('duelistProfileBody');
    if (!modal || !body) return;
    modal.classList.remove('hidden');
    body.innerHTML = '<div class="muted">Loading duelist profile...</div>';
    try {
      const { profile: p } = await api(`/social/profile/${encodeURIComponent(accountId)}`);
      const gBadge = p.guild_name ? `<span class="guild-chip">[${escapeHtml(p.guild_tag)}] ${escapeHtml(p.guild_name)}</span>` : '<span class="muted">No Guild</span>';
      const aceArt = p.ace_card_image || 'assets/duelist-emblem.jpg';
      let relBtn = '';
      if (p.relationship === 'none') {
        relBtn = `<button class="btn-cyan sm" id="profAddBtn">+ Add Friend</button>`;
      } else if (p.relationship === 'incoming') {
        relBtn = `<button class="btn-gold sm" id="profAcceptBtn">✅ Accept Request</button>`;
      } else if (p.relationship === 'outgoing') {
        relBtn = `<span class="pve-pill">Request Pending</span>`;
      } else if (p.relationship === 'friends') {
        relBtn = `<span class="pve-pill ok">✓ Friends</span>`;
      }
      const actionRow = p.relationship === 'self'
        ? '<span class="pve-pill ok">Your Profile</span>'
        : `
          ${relBtn}
          <button class="btn-gold sm" id="profChallengeBtn">⚔️ Challenge</button>
          <button class="btn-ghost sm" id="profTradeBtn">🤝 Offer Trade</button>
        `;

      body.innerHTML = `
        <div style="display:flex;gap:14px;align-items:center;margin-bottom:12px;">
          <img src="${escapeHtml(aceArt)}" alt="" class="profile-ace-img" />
          <div style="min-width:0;flex:1;">
            <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">
              <strong class="cinzel" style="font-size:1.18rem;color:var(--gold-bright);">${escapeHtml(p.username)}</strong>
              <span class="hud-id-tag">#${p.duelist_id}</span>
              ${formatPresenceBadge(p.presence)}
            </div>
            <div style="margin:5px 0;font-size:0.8rem;">${gBadge} • <strong style="color:#f5efe2;">Lv.${p.level}</strong></div>
            <div class="muted" style="font-size:0.78rem;">Active Deck: <strong style="color:var(--gold-bright);">${escapeHtml(p.active_deck_name || 'None')}</strong>${p.ace_card_name ? ` • Ace: ${escapeHtml(p.ace_card_name)}` : ''}</div>
          </div>
        </div>
        <div class="profile-stats-grid">
          <div class="status-box"><div class="muted" style="font-size:0.7rem;">RANK</div><strong>${escapeHtml(p.rank_tier)} Div ${p.rank_division}</strong><div class="muted" style="font-size:0.72rem;">${p.rank_points} RP (Peak: ${escapeHtml(p.peak_rank_tier)})</div></div>
          <div class="status-box"><div class="muted" style="font-size:0.7rem;">RECORD</div><strong>${p.total_wins}W / ${p.total_losses}L</strong><div class="muted" style="font-size:0.72rem;">${p.win_rate}% Winrate</div></div>
          <div class="status-box"><div class="muted" style="font-size:0.7rem;">COLLECTION</div><strong>${p.unique_cards}</strong><div class="muted" style="font-size:0.72rem;">Unique Cards</div></div>
          <div class="status-box"><div class="muted" style="font-size:0.7rem;">TRADES</div><strong>🤝 ${p.completed_trades}</strong><div class="muted" style="font-size:0.72rem;">Completed</div></div>
        </div>
        <div class="btn-row" style="justify-content:flex-end;margin-top:12px;flex-wrap:wrap;">
          ${actionRow}
        </div>
      `;

      $('profAddBtn')?.addEventListener('click', () => sendFriendRequest({ target_id: p.account_id }, () => openDuelistProfile(p.account_id)));
      $('profAcceptBtn')?.addEventListener('click', async () => {
        try {
          await api(`/social/friends/${p.friendship_id}/accept`, 'PUT', {});
          playSFX('victory');
          toast('✅ Friend request accepted!');
          openDuelistProfile(p.account_id);
          loadSocialHub();
        } catch (e) { toast(e.message); }
      });
      $('profChallengeBtn')?.addEventListener('click', () => sendFriendlyChallenge(p.account_id, p.username));
      $('profTradeBtn')?.addEventListener('click', () => startDirectTradeWith(p.account_id, p.username));
    } catch (e) {
      body.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  $('socialSearchBtn')?.addEventListener('click', runSearch);
  $('socialSearchInput')?.addEventListener('keydown', (e) => { if (e.key === 'Enter') runSearch(); });
  $('refreshSocialBtn')?.addEventListener('click', loadSocialHub);
  $('closeProfileModalBtn')?.addEventListener('click', () => $('duelistProfileModal')?.classList.add('hidden'));
  $('duelistProfileModal')?.addEventListener('click', (e) => { if (e.target.id === 'duelistProfileModal') e.target.classList.add('hidden'); });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') $('duelistProfileModal')?.classList.add('hidden'); });

  window.SocialHub = { loadSocialHub, openDuelistProfile, startDirectTradeWith };
  window.openDuelistProfile = openDuelistProfile;
})();
