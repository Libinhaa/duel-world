// ==================== LIVE REAL-TIME WEBSOCKET PVP (QUEUE + TURN-BY-TURN PLAYMAT) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  let ws = null;
  let liveState = null;
  let queueTimer = null;
  let queueCountdown = 15;
  let liveTargetSlot = 0;

  function clearQueueTimer() {
    if (queueTimer) { clearInterval(queueTimer); queueTimer = null; }
  }

  function closeSocket(sendCancel = false) {
    clearQueueTimer();
    if (ws) {
      try {
        if (sendCancel && ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ action: 'cancel_queue' }));
        }
        ws.close();
      } catch (_) {}
      ws = null;
    }
    liveState = null;
    $('pvpQueueModal')?.classList.add('hidden');
    // Restore Auto-Duel Switch visibility for PvE
    $('manualAutoToggleBtn')?.classList.remove('hidden');
    $('autoDuelSwitchBtn')?.classList.remove('hidden');
  }

  function sendLiveAction(payload) {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      toast('Live PvP connection closed.');
      return;
    }
    ws.send(JSON.stringify(payload));
  }

  function renderLivePvPBoard(st) {
    liveState = st;
    if (liveTargetSlot >= (st.opponent_field || []).length) liveTargetSlot = 0;

    // Strictly hide Auto-Duel switches during PvP!
    $('manualAutoToggleBtn')?.classList.add('hidden');
    $('autoDuelSwitchBtn')?.classList.add('hidden');
    $('matchPauseBanner')?.classList.add('hidden');

    const oppBadge = `${st.opponent_name}${st.is_human_opponent ? ' (LIVE)' : ' (AI)'}`;
    updateLPBars(st.player_lp, st.opponent_lp, oppBadge);
    setDuelPhaseRibbon(st.phase === 'BATTLE' ? 'BP' : 'MP1', false, st.turn || 1);
    window.syncArenaModeSegment?.();

    $('manualHandTray')?.classList.remove('hidden');
    $('manualDeckLeft').textContent = `Deck: ${st.deck_remaining}`;
    $('youDeckBadge').textContent = `DECK ${st.deck_remaining}`;
    if ($('youDeckCountNum')) $('youDeckCountNum').textContent = String(st.deck_remaining ?? 0);
    if ($('oppHandCountVal')) $('oppHandCountVal').textContent = String(st.opponent_hand_count ?? 5);
    if ($('oppDeckBadge')) $('oppDeckBadge').textContent = String(st.opponent_deck_remaining ?? Math.max(0, 35 - (st.turn || 1)));
    $('youGYBadge').textContent = st.player_gy_count || 0;
    $('oppGYBadge').textContent = st.opponent_gy_count || 0;
    $('manualGYInfo').textContent = `GY: ${st.player_gy_count || 0} / ${st.opponent_gy_count || 0}`;
    $('manualTrapsSet').textContent = `Traps: ${(st.player_traps || []).length}/5`;

    const modeTag = st.mode === 'friendly'
      ? '⚔️ LIVE FRIENDLY 1v1'
      : (st.mode === 'casual' ? '🎲 LIVE CASUAL PvP' : '👑 LIVE RANKED PvP');
    const turnTag = st.is_my_turn
      ? '🟢 YOUR TURN — Play cards or Attack!'
      : `🔴 ${st.active_player_name.toUpperCase()}'S TURN — Waiting...`;
    const updateTurnHeader = () => {
      const el = $('manualTurnInfo');
      if (!el) return;
      let timerTxt = '';
      if (!st.finished && st.turn_deadline_unix) {
        const rem = Math.max(0, st.turn_deadline_unix - Math.floor(Date.now() / 1000));
        timerTxt = ` • ⏱️ ${rem}s`;
        if (rem === 0 && st.is_my_turn && ws && ws.readyState === 1 && !window._liveTurnAutoEnded) {
          window._liveTurnAutoEnded = true;
          sendLiveAction({ action: 'end_turn' });
        }
      }
      el.textContent = `${modeTag} • Turn ${st.turn} • ${turnTag}${timerTxt}`;
    };
    if (window._liveTurnTimer) { clearInterval(window._liveTurnTimer); window._liveTurnTimer = null; }
    window._liveTurnAutoEnded = false;
    updateTurnHeader();
    if (!st.finished && st.turn_deadline_unix) {
      window._liveTurnTimer = setInterval(updateTurnHeader, 1000);
    }

    clearBoardZones();

    // Player Monsters
    (st.player_field || []).forEach((m, idx) => {
      const slotEl = $(YOU_MON_SLOTS[idx]);
      if (!slotEl) return;
      const isDef = m.position === 'DEF' || !!m.face_down;
      const liveATK = m.effective_atk ?? m.atk;
      const statVal = isDef ? `🛡 ${m.def}` : `⚔ ${liveATK}`;
      const canAtt = st.is_my_turn && st.can_attack_turn && !isDef && !m.has_attacked && !st.finished;
      const imgSrc = m.face_down ? 'assets/card-back.jpg?v=ygo' : escapeHtml(m.image_url_small || 'assets/card-back.jpg?v=ygo');
      slotEl.innerHTML = `<div class="summoned-card ${isDef ? 'def-mode' : ''} ${canAtt ? 'can-attack' : ''}"><img src="${imgSrc}" alt="" /><div class="summoned-atk ${isDef ? 'is-def' : 'is-atk'}">${statVal}</div><button class="zoom-btn-card" title="Zoom">🔍</button><button class="pos-btn" title="Switch ATK/DEF">⇄</button></div>`;
      const cardDiv = slotEl.querySelector('.summoned-card');
      bindCardZoom(cardDiv, m, cardDiv.querySelector('.zoom-btn-card'));
      cardDiv.querySelector('.pos-btn').onclick = (e) => {
        e.stopPropagation();
        if (st.is_my_turn) sendLiveAction({ action: 'change_position', slot_index: idx });
      };
      if (canAtt) {
        cardDiv.onclick = () => sendLiveAction({ action: 'attack', attacker_slot: idx, target_slot: liveTargetSlot });
      }
    });

    // Player Set Traps
    (st.player_traps || []).slice(0, 5).forEach((tr, idx) => {
      const stEl = $(YOU_ST_SLOTS[idx]);
      if (!stEl) return;
      stEl.innerHTML = `<div class="set-trap-wrap" title="Set Trap: ${escapeHtml(tr.name)}"><img src="assets/card-back.jpg?v=ygo" class="set-trap-card" alt="" /><button class="zoom-btn-card" title="Zoom">🔍</button></div>`;
      const wrap = stEl.querySelector('.set-trap-wrap');
      bindCardZoom(wrap, tr, wrap.querySelector('.zoom-btn-card'));
    });

    // Opponent Set Traps (face-down count)
    for (let i = 0; i < Math.min(5, st.opponent_traps_count || 0); i++) {
      const oppSt = $(OPP_ST_SLOTS[i]);
      if (oppSt) oppSt.innerHTML = `<div class="set-trap-wrap" title="Opponent Face-Down Card"><img src="assets/card-back.jpg?v=ygo" class="set-trap-card" alt="" /></div>`;
    }

    // Opponent Monsters
    (st.opponent_field || []).forEach((m, idx) => {
      const slotEl = $(OPP_MON_SLOTS[idx]);
      if (!slotEl) return;
      const isDef = m.position === 'DEF' || !!m.face_down;
      const statVal = m.face_down ? '🛡 SET' : (isDef ? `🛡 ${m.def}` : `⚔ ${m.effective_atk || m.atk}`);
      const imgSrc = m.face_down ? 'assets/card-back.jpg?v=ygo' : escapeHtml(m.image_url_small || 'assets/card-back.jpg?v=ygo');
      slotEl.innerHTML = `<div class="summoned-card opp-card ${isDef ? 'def-mode' : ''} ${idx === liveTargetSlot ? 'targeted' : ''}" title="Click to target"><img src="${imgSrc}" alt="" /><div class="summoned-atk ${isDef ? 'is-def' : 'is-atk'}">${statVal}</div>${m.face_down ? '' : '<button class="zoom-btn-card" title="Zoom">🔍</button>'}</div>`;
      const cardDiv = slotEl.querySelector('.summoned-card');
      if (!m.face_down) bindCardZoom(cardDiv, m, cardDiv.querySelector('.zoom-btn-card'));
      cardDiv.onclick = () => {
        liveTargetSlot = idx;
        playSFX('targetLock');
        renderLivePvPBoard(liveState);
      };
    });

    // Player Hand
    const handEl = $('manualHandCards');
    handEl.innerHTML = '';
    (st.hand || []).forEach((c, idx) => {
      const isSpell = /Spell/i.test(c.type || '');
      const isTrap = /Trap/i.test(c.type || '');
      const trib = c.level >= 7 ? 2 : (c.level >= 5 ? 1 : 0);
      const el = document.createElement('div');
      el.className = `hand-card ${isSpell ? 'spell-card' : (isTrap ? 'trap-card' : '')} ${st.is_my_turn ? '' : 'disabled-hand'}`;
      el.innerHTML = `
        <button class="zoom-btn-card" title="Zoom">🔍</button>
        <img src="${escapeHtml(c.image_url_small || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(c.name)}" />
        <div class="hc-name">${escapeHtml(c.name)}</div>
        <div class="hc-stat">${!isSpell && !isTrap ? `Lv.${c.level} • ${c.atk}/${c.def}` : escapeHtml(c.type)}</div>
        ${isSpell ? '<div class="hc-tag">✨ ACTIVATE</div>' :
          isTrap ? '<div class="hc-tag">🟣 SET TRAP</div>' :
          `<div class="hc-actions"><button class="hc-btn-atk">${trib ? `★${trib}T ATK` : '⚔️ ATK'}</button><button class="hc-btn-def">🛡️ SET</button></div>`}
      `;
      bindCardZoom(el, c, el.querySelector('.zoom-btn-card'));
      if (st.is_my_turn && !st.finished) {
        if (isSpell || isTrap) {
          el.onclick = () => sendLiveAction({ action: 'play_card', hand_index: idx });
        } else {
          el.querySelector('.hc-btn-atk').onclick = (e) => { e.stopPropagation(); sendLiveAction({ action: 'play_card', hand_index: idx, position: 'ATK' }); };
          el.querySelector('.hc-btn-def').onclick = (e) => { e.stopPropagation(); sendLiveAction({ action: 'play_card', hand_index: idx, position: 'DEF' }); };
        }
      }
      handEl.appendChild(el);
    });

    // Enable/disable End Turn button based on turn ownership
    const endBtn = $('manualEndTurnBtn');
    if (endBtn) endBtn.disabled = !st.is_my_turn || st.finished;

    // Append events to duel log
    const logEl = $('duelLog');
    if (logEl && st.last_events && st.last_events.length) {
      st.last_events.forEach(line => {
        const outLine = window.DW_I18N ? window.DW_I18N.tDuelLog(line) : line;
        logEl.textContent += outLine + '\n';
      });
      logEl.scrollTop = logEl.scrollHeight;
    }

    if (st.finished) {
      $('manualHandTray')?.classList.add('hidden');
      const outEl = $('duelOutcomeOverlay');
      outEl.className = `duel-outcome ${st.player_won ? '' : 'defeat'}`;
      $('outcomeTitle').textContent = st.player_won ? 'VICTORY' : 'DEFEAT';
      const rpPart = st.mode === 'ranked'
        ? ` • ${st.rank_points_delta >= 0 ? '+' : ''}${st.rank_points_delta || 0} RP${st.streak_bonus_rp ? ` (+${st.streak_bonus_rp} 🔥)` : ''}${st.promoted_to ? ` • 🎉 ${st.promoted_to} (+${st.promotion_sc} SC)` : ''}`
        : ` • Casual (0 RP Risk) • +${st.xp_awarded || 0} XP`;
      $('outcomeSub').textContent = `+${st.dp_awarded || 0} DP${rpPart}`;
      if (typeof window.setupDuelOutcomeActions === 'function') {
        window.setupDuelOutcomeActions(st, true);
      }
      playSFX(st.player_won ? 'victory' : 'defeat');
      if (st.promoted_to) toast(`🎉 PROMOTED TO ${st.promoted_to}! +${st.promotion_sc} Soul Crystals!`);
      closeSocket(false);
      refreshHUD();
      if (typeof loadRank === 'function') loadRank();
      if (typeof loadLeaderboard === 'function') loadLeaderboard();
      if (typeof loadPvPHistory === 'function') loadPvPHistory();
    }
  }

  function startLiveQueue(mode, roomId = '') {
    if (!token) { toast('Sign in first!'); return; }
    closeSocket(true);

    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const roomQS = roomId ? `&room=${encodeURIComponent(roomId)}` : '';
    const url = `${proto}//${location.host}/api/v1/pvp/ws?token=${encodeURIComponent(token)}&mode=${encodeURIComponent(mode)}${roomQS}`;

    $('pvpQueueTitle').textContent = mode === 'friendly'
      ? '⚔️ PRIVATE 1v1 FRIENDLY DUEL'
      : (mode === 'casual' ? '🎲 CASUAL MATCHMAKING' : '👑 RANKED PvP MATCHMAKING');
    $('pvpQueueStatus').textContent = mode === 'friendly'
      ? 'Waiting for your friend to join the private room...'
      : 'Connecting to Live Duel Server...';
    $('pvpQueueTimer').textContent = mode === 'friendly' ? '1v1' : '0:15';
    const aiBtn = $('pvpQueueAINowBtn');
    if (aiBtn) aiBtn.style.display = mode === 'friendly' ? 'none' : '';
    $('pvpQueueModal')?.classList.remove('hidden');

    ws = new WebSocket(url);
    ws.onmessage = (ev) => {
      let msg;
      try { msg = JSON.parse(ev.data); } catch (_) { return; }

      if (msg.type === 'queued') {
        if (msg.mode === 'friendly') {
          $('pvpQueueStatus').textContent = 'Private 1v1 Room ready — waiting for your friend...';
          $('pvpQueueTimer').textContent = '1v1';
          clearQueueTimer();
          return;
        }
        queueCountdown = msg.ai_fallback_sec || 15;
        $('pvpQueueStatus').textContent = `Searching for Live ${mode.toUpperCase()} Opponent (${msg.players_in_queue || 1} in queue)...`;
        $('pvpQueueTimer').textContent = `0:${String(queueCountdown).padStart(2, '0')}`;
        clearQueueTimer();
        queueTimer = setInterval(() => {
          queueCountdown = Math.max(0, queueCountdown - 1);
          $('pvpQueueTimer').textContent = `0:${String(queueCountdown).padStart(2, '0')}`;
          if (queueCountdown === 0) clearQueueTimer();
        }, 1000);
      } else if (msg.type === 'match_found') {
        clearQueueTimer();
        $('pvpQueueModal')?.classList.add('hidden');
        playSFX('turnChange');
        $('duelOutcomeOverlay')?.classList.add('hidden');
        $('duelLog').textContent = '';
        if (typeof switchTab === 'function') switchTab('farm');
        renderLivePvPBoard(msg.state);
        $('duelStage')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
        toast(msg.state.is_human_opponent
          ? `⚔️ Live Human Opponent Found: ${msg.state.opponent_name}!`
          : `⚔️ Matched with ${msg.state.opponent_name} — Live Turn-by-Turn Duel started!`);
      } else if (msg.type === 'state' || msg.type === 'match_end') {
        if (msg.type === 'state') playSFX('summon');
        renderLivePvPBoard(msg.state);
      } else if (msg.type === 'error') {
        playSFX('error');
        toast(msg.error || 'PvP error');
      }
    };

    ws.onerror = () => {
      toast('Live PvP WebSocket connection failed.');
      closeSocket(false);
    };
    ws.onclose = () => {
      clearQueueTimer();
      if (window._liveTurnTimer) { clearInterval(window._liveTurnTimer); window._liveTurnTimer = null; }
      $('pvpQueueModal')?.classList.add('hidden');
      const hadUnfinished = !!(liveState && !liveState.finished);
      liveState = null;
      $('manualAutoToggleBtn')?.classList.remove('hidden');
      $('autoDuelSwitchBtn')?.classList.remove('hidden');
      if (hadUnfinished) {
        toast('🔌 Disconnected from Live PvP server.');
      }
      ws = null;
    };
  }

  // Intercept End Turn & Forfeit when a Live PvP match is active
  $('manualEndTurnBtn')?.addEventListener('click', (e) => {
    if (liveState && !liveState.finished) {
      e.stopImmediatePropagation();
      sendLiveAction({ action: 'end_turn' });
    }
  }, true);

  $('manualForfeitBtn')?.addEventListener('click', (e) => {
    if (liveState && !liveState.finished) {
      e.stopImmediatePropagation();
      const q = 'Forfeit this Live PvP match?';
      if (confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) {
        sendLiveAction({ action: 'forfeit' });
      }
    }
  }, true);

  $('pvpQueueCancelBtn')?.addEventListener('click', () => {
    playSFX('click');
    closeSocket(true);
    toast('Matchmaking cancelled.');
  });
  $('pvpQueueAINowBtn')?.addEventListener('click', () => {
    playSFX('click');
    sendLiveAction({ action: 'match_ai_now' });
  });

  window.LivePvP = {
    startQueue: startLiveQueue,
    startCasual: () => startLiveQueue('casual'),
    startFriendly: (roomId) => startLiveQueue('friendly', roomId),
    cancel: () => closeSocket(true),
    isActive: () => !!(liveState && !liveState.finished),
  };
})();
