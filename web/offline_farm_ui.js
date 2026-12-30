// ==================== OFFLINE FARM REMAINING TIME PILL & WELCOME RESULTS MODAL ====================
(function () {
  const $ = (id) => document.getElementById(id);

  let state = {
    status: null,
    fetchedAt: 0,
    collected: null,
    autoShownThisLogin: false,
  };
  let tickTimer = null;

  function langInfo() {
    const l = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    return { pt: l.startsWith('pt'), es: l.startsWith('es') };
  }
  function tr(en, pt, es) {
    const li = langInfo();
    return li.pt ? pt : (li.es ? es : en);
  }
  function fmtHMS(sec) {
    sec = Math.max(0, Math.floor(sec));
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    if (h > 0) return `${h}h ${String(m).padStart(2, '0')}m`;
    return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }
  function esc(s) {
    return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  function injectStyles() {
    if ($('offlineFarmUIStyles')) return;
    const style = document.createElement('style');
    style.id = 'offlineFarmUIStyles';
    style.textContent = `
      .off-modal-backdrop {
        position: fixed;
        inset: 0;
        z-index: 950;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 16px;
        background: rgba(6, 5, 3, 0.78);
        backdrop-filter: blur(6px);
      }
      .off-modal-backdrop.hidden { display: none !important; }
      .off-modal {
        width: min(560px, 95vw);
        background: radial-gradient(circle at top, #241b0e, #0f0b07);
        border: 1.5px solid #f4d27a;
        border-radius: 14px;
        box-shadow: 0 24px 70px rgba(0, 0, 0, 0.9), 0 0 26px rgba(244, 210, 122, 0.2);
        overflow: hidden;
        color: #f3ede0;
      }
      .off-head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 13px 16px;
        background: linear-gradient(90deg, rgba(212, 169, 66, 0.24), rgba(18, 13, 8, 0.95));
        border-bottom: 1px solid rgba(244, 210, 122, 0.35);
      }
      .off-head h3 { margin: 0; font-size: 1rem; color: #f4d27a; letter-spacing: 0.05em; }
      .off-body { padding: 16px; }
      .off-time-box {
        background: rgba(12, 9, 6, 0.85);
        border: 1px solid rgba(244, 210, 122, 0.3);
        border-radius: 10px;
        padding: 12px 14px;
        margin-bottom: 14px;
      }
      .off-bar {
        height: 8px;
        background: rgba(255, 255, 255, 0.1);
        border-radius: 999px;
        overflow: hidden;
        margin: 8px 0 6px;
      }
      .off-bar-fill {
        height: 100%;
        background: linear-gradient(90deg, #d4a942, #4ade80);
        border-radius: 999px;
        transition: width 0.3s ease;
      }
      .off-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(112px, 1fr));
        gap: 8px;
        margin-bottom: 14px;
      }
      .off-stat {
        background: rgba(18, 14, 9, 0.9);
        border: 1px solid rgba(244, 210, 122, 0.22);
        border-radius: 8px;
        padding: 10px;
        text-align: center;
      }
      .off-stat small { display: block; color: #a99f8b; font-size: 0.7rem; text-transform: uppercase; }
      .off-stat strong { display: block; color: #f4d27a; font-size: 1.05rem; margin-top: 3px; }
      .off-foot {
        display: flex;
        justify-content: space-between;
        align-items: center;
        gap: 10px;
        padding: 12px 16px;
        border-top: 1px solid rgba(244, 210, 122, 0.25);
        background: rgba(12, 9, 6, 0.85);
        flex-wrap: wrap;
      }
      .off-cards {
        display: flex;
        gap: 6px;
        flex-wrap: wrap;
        margin-top: 8px;
      }
      .off-card-chip {
        display: flex;
        align-items: center;
        gap: 6px;
        background: rgba(244, 210, 122, 0.12);
        border: 1px solid rgba(244, 210, 122, 0.35);
        border-radius: 6px;
        padding: 4px 8px;
        font-size: 0.76rem;
      }
      .off-card-chip img { width: 22px; height: 32px; object-fit: cover; border-radius: 3px; }
    `;
    document.head.appendChild(style);
  }

  function ensureModal() {
    let m = $('offlineFarmModal');
    if (m) return m;
    injectStyles();
    m = document.createElement('div');
    m.id = 'offlineFarmModal';
    m.className = 'off-modal-backdrop hidden';
    m.innerHTML = `
      <div class="off-modal">
        <div class="off-head">
          <h3 id="offModalTitle">🌙 Offline Farm</h3>
          <button type="button" id="offCloseX" class="btn-ghost sm" style="padding:4px 9px;">✕</button>
        </div>
        <div class="off-body" id="offModalBody"></div>
        <div class="off-foot" id="offModalFoot"></div>
      </div>
    `;
    document.body.appendChild(m);
    $('offCloseX')?.addEventListener('click', closeModal);
    m.addEventListener('click', (e) => { if (e.target === m) closeModal(); });
    return m;
  }

  function liveTimes() {
    const st = state.status;
    if (!st || !st.active) return { elapsed: 0, cap: 0, remaining: 0, pct: 0, toCollect: 0, canCollect: false };
    const extra = Math.max(0, Math.floor((Date.now() - state.fetchedAt) / 1000));
    const cap = Number(st.cap_seconds || (st.session?.offline_cap_hours || 12) * 3600);
    const elapsed = Math.min(cap, Number(st.elapsed_seconds || 0) + extra);
    const remaining = Math.max(0, cap - elapsed);
    const pct = cap > 0 ? Math.min(100, Math.round((elapsed / cap) * 100)) : 0;
    const minCol = Number(st.min_collect_seconds || 1800);
    const toCollect = Math.max(0, minCol - Math.min(cap, Number(st.elapsed_seconds || 0) + extra));
    const canCollect = toCollect === 0 && (st.can_collect || elapsed >= minCol);
    return { elapsed, cap, remaining, pct, toCollect, canCollect };
  }

  function updateDockPill() {
    const pill = $('dockOfflineTimeBtn');
    if (!pill) return;
    const st = state.status;
    const setPill = (txt) => {
      pill.innerHTML = `<img src="assets/ui/tb-hourglass.png?v=20261225p" class="tb-emblem-xs" alt="" /><span>${txt}</span>`;
    };
    if (!st || !st.active) {
      setPill(tr('Offline: Off', 'Offline: Inativo', 'Offline: Off'));
      pill.classList.remove('gold');
      return;
    }
    const t = liveTimes();
    if (t.remaining <= 0) {
      setPill(tr('Offline: FULL!', 'Offline: CHEIO!', 'Offline: ¡LLENO!'));
      pill.classList.add('gold');
    } else {
      setPill(fmtHMS(t.remaining));
      pill.classList.toggle('gold', t.canCollect);
    }
    pill.title = tr(
      `Offline Farm time left: ${fmtHMS(t.remaining)} (${t.pct}% full) — click to view/collect`,
      `Tempo restante de farm offline: ${fmtHMS(t.remaining)} (${t.pct}% cheio) — clique para ver/coletar`,
      `Tiempo restante de farm offline: ${fmtHMS(t.remaining)} (${t.pct}% lleno) — clic para ver/cobrar`
    );
  }

  function renderModal() {
    const st = state.status;
    const body = $('offModalBody');
    const foot = $('offModalFoot');
    const title = $('offModalTitle');
    if (!body || !foot || !title) return;

    title.textContent = tr('🌙 Offline Farm Results', '🌙 Resultados do Farm Offline', '🌙 Resultados del Farm Offline');

    if (state.collected) {
      const r = state.collected;
      const cardsHtml = (r.dropped_cards || []).length
        ? `<div style="font-size:0.78rem;color:#a99f8b;margin-top:8px;">${tr('Dropped Cards:', 'Cartas obtidas:', 'Cartas obtenidas:')}</div>
           <div class="off-cards">${r.dropped_cards.map(c => `
             <div class="off-card-chip">
               ${c.image_url_small ? `<img src="${esc(c.image_url_small)}" alt="" />` : ''}
               <span>${esc(c.name)}</span>
             </div>`).join('')}</div>`
        : '';
      body.innerHTML = `
        <div class="off-time-box" style="text-align:center;border-color:rgba(74,222,128,0.5);">
          <div style="font-size:1.15rem;color:#4ade80;font-weight:800;">✅ ${tr('Rewards Collected!', 'Recompensas Coletadas!', '¡Recompensas Cobradas!')}</div>
          <div style="font-size:0.8rem;color:#a99f8b;margin-top:4px;">${tr('⚔️ Duel Arena', '⚔️ Arena de Duelos', '⚔️ Arena de Duelos')} • ${fmtHMS(r.elapsed_seconds || 0)}</div>
        </div>
        <div class="off-grid">
          <div class="off-stat"><small>Duel Points</small><strong>+${Number(r.duel_points || 0).toLocaleString()}</strong></div>
          <div class="off-stat"><small>XP</small><strong>+${Number(r.duelist_xp || 0).toLocaleString()}</strong></div>
          <div class="off-stat"><small>Card Dust</small><strong>+${Number(r.card_dust || 0).toLocaleString()}</strong></div>
        </div>
        ${r.leveled_up ? `<div style="color:#4ade80;text-align:center;font-weight:700;font-size:0.86rem;">🎉 ${tr('Level Up!', 'Subiu de Nível!', '¡Subiste de Nivel!')} Lv.${r.new_duelist_level}</div>` : ''}
        ${cardsHtml}
      `;
      foot.innerHTML = `
        <span style="font-size:0.76rem;color:#a99f8b;">${tr('Offline timer restarted from 0.', 'O timer offline reiniciou do zero.', 'El temporizador offline se reinició.')}</span>
        <button type="button" class="btn-gold sm" id="offDoneBtn">${tr('Continue Playing', 'Continuar Jogando', 'Seguir Jugando')}</button>
      `;
      $('offDoneBtn')?.addEventListener('click', () => { state.collected = null; closeModal(); });
      return;
    }

    if (!st || !st.active) {
      body.innerHTML = `
        <div class="off-time-box" style="text-align:center;">
          <div style="color:#f4d27a;font-weight:700;margin-bottom:6px;">${tr('No active Offline Farm session', 'Nenhuma sessão de Farm Offline ativa', 'Sin sesión activa de Farm Offline')}</div>
          <div style="font-size:0.82rem;color:#a99f8b;">${tr('Start a duel in the Arena to activate automatic rewards.', 'Inicie um duelo na Arena para ativar recompensas automáticas.', 'Inicia un duelo en la Arena para activar recompensas automáticas.')}</div>
        </div>
      `;
      foot.innerHTML = `<span></span><button type="button" class="btn-gold sm" id="offCloseBtn2">${tr('Close', 'Fechar', 'Cerrar')}</button>`;
      $('offCloseBtn2')?.addEventListener('click', closeModal);
      return;
    }

    const t = liveTimes();
    const s = st.session || {};
    const p = st.pending || {};
    const rt = st.rates || {};
    const capHrs = Math.round(t.cap / 3600);

    body.innerHTML = `
      <div class="off-time-box">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;">
          <strong style="color:#f4d27a;font-size:0.92rem;">⚔️ ${tr('Duel Arena', 'Arena de Duelos', 'Arena de Duelos')}</strong>
          <span style="font-size:0.74rem;color:#38bdf8;font-weight:700;">VIP ${s.vip_level || 0} • ${(s.effective_speed || 1).toFixed(2)}x • ${capHrs}h cap</span>
        </div>
        <div class="off-bar"><div class="off-bar-fill" style="width:${t.pct}%"></div></div>
        <div style="display:flex;justify-content:space-between;font-size:0.78rem;color:#c9bfa9;flex-wrap:wrap;gap:6px;">
          <span>⏱ ${tr('Elapsed:', 'Acumulado:', 'Acumulado:')} <strong>${fmtHMS(t.elapsed)}</strong> (${t.pct}%)</span>
          <span>⏳ ${tr('Remaining:', 'Restante:', 'Restante:')} <strong style="color:${t.remaining > 0 ? '#4ade80' : '#fbbf24'};">${t.remaining > 0 ? fmtHMS(t.remaining) : tr('LIMIT REACHED', 'LIMITE ATINGIDO', 'LÍMITE ALCANZADO')}</strong></span>
        </div>
      </div>

      <div style="font-size:0.74rem;color:#a99f8b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:6px;">
        ${tr('Accumulated Offline Rewards', 'Recompensas Acumuladas', 'Recompensas Acumuladas')}
      </div>
      <div class="off-grid">
        <div class="off-stat"><small>Duel Points</small><strong>${Number(p.duel_points || 0).toLocaleString()}</strong></div>
        <div class="off-stat"><small>XP</small><strong>${Number(p.duelist_xp || 0).toLocaleString()}</strong></div>
        <div class="off-stat"><small>Card Dust</small><strong>${Number(p.card_dust || 0).toLocaleString()}</strong></div>
        <div class="off-stat"><small>${tr('Cards', 'Cartas', 'Cartas')}</small><strong>${p.guaranteed_cards || 0} <span style="font-size:0.7rem;color:#a99f8b;">(${p.next_card_pct || 0}%)</span></strong></div>
      </div>
      ${rt.dp_per_hour ? `<div style="font-size:0.74rem;color:#a99f8b;text-align:center;">${tr('Rates:', 'Taxas:', 'Tasas:')} ${rt.dp_per_hour} DP/h • ${rt.xp_per_hour} XP/h • ${rt.dust_per_hour} Dust/h</div>` : ''}
    `;

    const btnLabel = t.canCollect
      ? tr('🎁 Collect Rewards', '🎁 Coletar Recompensas', '🎁 Cobrar Recompensas')
      : tr(`⏳ Ready in ${fmtHMS(t.toCollect)}`, `⏳ Disponível em ${fmtHMS(t.toCollect)}`, `⏳ Disponible en ${fmtHMS(t.toCollect)}`);

    foot.innerHTML = `
      <button type="button" class="btn-ghost sm" id="offLaterBtn">${tr('Later', 'Fechar', 'Cerrar')}</button>
      <button type="button" class="btn-gold sm" id="offCollectBtn" ${t.canCollect ? '' : 'disabled'}>${btnLabel}</button>
    `;
    $('offLaterBtn')?.addEventListener('click', closeModal);
    $('offCollectBtn')?.addEventListener('click', collectNow);
  }

  async function collectNow() {
    const btn = $('offCollectBtn');
    if (btn) btn.disabled = true;
    try {
      const res = await api('/farm/collect', 'POST', {});
      state.collected = res?.reward || res || {};
      if (typeof playSFX === 'function') playSFX('victory');
      if (typeof refreshHUD === 'function') await refreshHUD();
      await fetchStatus(false);
      renderModal();
    } catch (e) {
      if (typeof toast === 'function') toast(e.message);
      if (btn) btn.disabled = false;
    }
  }

  function openModal() {
    ensureModal().classList.remove('hidden');
    renderModal();
  }

  function closeModal() {
    $('offlineFarmModal')?.classList.add('hidden');
  }

  async function fetchStatus(autoOpenIfReady = false) {
    try {
      const res = await api('/farm/status');
      state.status = res;
      state.fetchedAt = Date.now();
      updateDockPill();
      if (!$('offlineFarmModal')?.classList.contains('hidden')) {
        renderModal();
      }
      if (autoOpenIfReady && !state.autoShownThisLogin && res && res.active) {
        const hasProgress = Number(res.elapsed_seconds || 0) >= 60 || Number(res.pending?.duel_points || 0) > 0 || res.can_collect;
        if (hasProgress) {
          state.autoShownThisLogin = true;
          openModal();
        }
      }
    } catch (_) {}
  }

  function startTicker() {
    if (tickTimer) clearInterval(tickTimer);
    tickTimer = setInterval(() => {
      updateDockPill();
      if (!$('offlineFarmModal')?.classList.contains('hidden') && !state.collected) {
        renderModal();
      }
    }, 1000);
  }

  function bindPill() {
    $('dockOfflineTimeBtn')?.addEventListener('click', async () => {
      state.collected = null;
      await fetchStatus(false);
      openModal();
    });
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', bindPill);
  else bindPill();

  window.OfflineFarmUI = {
    onEnterApp: async () => {
      startTicker();
      await fetchStatus(true);
    },
    open: async () => {
      state.collected = null;
      await fetchStatus(false);
      openModal();
    },
    refresh: () => fetchStatus(false),
    stop: () => {
      if (tickTimer) {
        clearInterval(tickTimer);
        tickTimer = null;
      }
      state = { status: null, fetchedAt: 0, collected: null, autoShownThisLogin: false };
      closeModal();
    },
  };
})();
