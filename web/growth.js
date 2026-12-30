// ==================== VOTE & GANHE, CUPONS & INDICAÇÃO (?ref=) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const REF_KEY = 'dw_pending_ref_v1';

  // Capture ?ref=creator on initial visit
  try {
    const params = new URLSearchParams(window.location.search);
    const ref = (params.get('ref') || '').trim();
    if (ref) localStorage.setItem(REF_KEY, ref.toLowerCase().slice(0, 64));
  } catch (_) {}

  function injectStyles() {
    if ($('dwGrowthStyles')) return;
    const s = document.createElement('style');
    s.id = 'dwGrowthStyles';
    s.textContent = `
      .dw-growth-box { width: min(640px, 95vw); max-height: 88vh; overflow-y: auto; }
      .dw-vote-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(230px, 1fr)); gap: 10px; margin: 10px 0 14px; }
      .dw-vote-card {
        padding: 14px; border-radius: 10px;
        background: rgba(15, 18, 24, 0.94);
        border: 1px solid rgba(169, 130, 60, 0.45);
        display: flex; flex-direction: column; gap: 8px;
      }
      .dw-vote-card.ready { border-color: rgba(46, 125, 91, 0.85); box-shadow: 0 0 16px rgba(46, 125, 91, 0.2); }
      .dw-growth-section {
        margin-top: 14px; padding-top: 14px;
        border-top: 1px solid rgba(169, 130, 60, 0.28);
      }
      #hudGrowthBtn { position: relative; }
      .dw-vote-dot {
        position: absolute; top: 3px; right: 3px;
        width: 8px; height: 8px; border-radius: 50%;
        background: #22c55e;
        box-shadow: 0 0 8px rgba(34, 197, 94, 0.95);
        pointer-events: none;
        animation: dwVotePulse 1.8s ease-in-out infinite;
      }
      @keyframes dwVotePulse {
        0%, 100% { transform: scale(1); opacity: 1; }
        50% { transform: scale(1.28); opacity: 0.72; }
      }
      .dw-guest-bind-card {
        margin-bottom: 12px; padding: 12px; border-radius: 10px;
        background: linear-gradient(135deg, rgba(180, 135, 45, 0.16), rgba(15, 18, 24, 0.94));
        border: 1px solid rgba(212, 175, 55, 0.55);
      }
    `;
    document.head.appendChild(s);
  }

  function fmtLeft(iso) {
    if (!iso) return '';
    const sec = Math.max(0, Math.floor((new Date(iso).getTime() - Date.now()) / 1000));
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    return `${h}h ${String(m).padStart(2, '0')}m`;
  }

  function ensureModal() {
    let m = $('dwGrowthModal');
    if (m) return m;
    injectStyles();
    m = document.createElement('div');
    m.id = 'dwGrowthModal';
    m.className = 'modal-backdrop hidden';
    m.innerHTML = `
      <div class="chamfer-panel dw-growth-box">
        <div class="row-between" style="margin-bottom:8px;">
          <div>
            <div class="mode-kicker" style="color:var(--gold);">BÔNUS &amp; COMUNIDADE</div>
            <h2 class="panel-title" style="margin:2px 0 0;font-size:1.18rem;">🎁 VOTE, CUPONS &amp; INDICAÇÃO</h2>
          </div>
          <button type="button" class="btn-ghost sm" id="dwGrowthCloseBtn">✕</button>
        </div>
        <div id="dwGrowthBody"><div class="muted">Carregando...</div></div>
      </div>
    `;
    document.body.appendChild(m);
    $('dwGrowthCloseBtn')?.addEventListener('click', () => m.classList.add('hidden'));
    m.addEventListener('click', (e) => { if (e.target === m) m.classList.add('hidden'); });
    return m;
  }

  async function tryAttachPendingRef() {
    if (!token) return;
    const pending = localStorage.getItem(REF_KEY);
    if (!pending) return;
    try {
      await api('/growth/referral/attach', 'POST', { ref: pending });
      localStorage.removeItem(REF_KEY);
    } catch (_) {}
  }

  async function checkVoteBadge() {
    if (!token) return;
    injectStyles();
    const btn = $('hudGrowthBtn');
    if (!btn) return;
    try {
      const vs = await api('/growth/vote-status');
      const hasReady = (vs.platforms || []).some(p => p.can_vote);
      let dot = btn.querySelector('.dw-vote-dot');
      if (hasReady) {
        if (!dot) {
          dot = document.createElement('span');
          dot.className = 'dw-vote-dot';
          btn.appendChild(dot);
        }
        btn.title = '🎁 Vote & Ganhe disponível! (+DP e Buff +50% XP)';
      } else if (dot) {
        dot.remove();
        btn.title = 'Vote & Ganhe, Cupons & Indicação';
      }
    } catch (_) {}
  }

  async function open() {
    ensureModal().classList.remove('hidden');
    const body = $('dwGrowthBody');
    if (!body) return;
    body.innerHTML = '<div class="muted">Carregando bônus...</div>';
    try {
      const [vs, ref, me] = await Promise.all([
        api('/growth/vote-status'),
        api('/growth/referral/stats').catch(() => ({ invited_count: 0, invite_url: '' })),
        api('/me').catch(() => ({ is_guest: false, username: '' })),
      ]);
      checkVoteBadge();
      const guestBindHtml = me.is_guest ? `
        <div class="dw-guest-bind-card">
          <div style="font-weight:700;color:#fde047;font-size:0.9rem;margin-bottom:4px;">💾 Conta de Convidado — Salve seu Progresso!</div>
          <div class="muted" style="font-size:0.76rem;margin-bottom:8px;">Vincule um e-mail e senha reais para não perder suas cartas, DP, SC e ranking se limpar o navegador ou trocar de dispositivo.</div>
          <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:6px;margin-bottom:8px;">
            <input id="dwBindUser" type="text" placeholder="Seu nick" value="${escapeHtml(me.username || '')}" />
            <input id="dwBindEmail" type="email" placeholder="seu@email.com" />
            <input id="dwBindPass" type="password" placeholder="Senha (mín. 8 chars)" />
          </div>
          <button type="button" class="btn-gold sm" id="dwBindSubmitBtn">🔒 Vincular Conta Permanente</button>
        </div>
      ` : '';
      const voteCards = (vs.platforms || []).map(p => `
        <div class="dw-vote-card ${p.can_vote ? 'ready' : ''}">
          <div class="row-between">
            <strong style="color:#f4d27a;font-size:0.95rem;">${escapeHtml(p.label)}</strong>
            <span class="pve-pill ${p.can_vote ? 'ok' : ''}">${p.can_vote ? 'DISPONÍVEL' : '⏳ ' + fmtLeft(p.next_vote_at)}</span>
          </div>
          <div class="muted" style="font-size:0.78rem;">+${p.reward_dp} DP • Buff +50% XP por ${p.buff_hours}h</div>
          <a href="${escapeHtml(/^https?:\/\//i.test(String(p.vote_url || '').trim()) ? String(p.vote_url).trim() : '#')}" target="_blank" rel="noopener noreferrer" class="${p.can_vote ? 'btn-gold' : 'btn-ghost'} sm" style="text-align:center;text-decoration:none;margin-top:auto;">
            ${p.can_vote ? `🗳️ Votar no ${escapeHtml(p.label)}` : `Abrir ${escapeHtml(p.label)}`}
          </a>
        </div>
      `).join('');

      body.innerHTML = `
        ${guestBindHtml}
        <div class="status-box" style="margin-bottom:8px;">
          <strong style="color:#fde047;">🔥 Bônus Combo Diário:</strong>
          <span class="muted" style="font-size:0.8rem;"> Vote no TopIdle <strong>e</strong> no IdleHub no mesmo dia para ganhar <strong>+${vs.combo_bonus_dp} DP + ${vs.combo_bonus_sc} SC</strong> extras!</span>
          ${vs.combo_claimed_today ? '<span class="pve-pill ok" style="margin-left:6px;">✅ Resgatado hoje</span>' : ''}
        </div>
        <div class="dw-vote-grid">${voteCards}</div>

        <div class="dw-growth-section">
          <h3 class="cinzel" style="margin:0 0 6px;font-size:0.92rem;color:var(--gold-bright);">🎟️ Cupom de Criador / Código Promocional</h3>
          <div class="btn-row" style="gap:8px;flex-wrap:wrap;">
            <input id="dwCouponInput" type="text" placeholder="Ex: LAUNCH2026" style="flex:1;min-width:180px;text-transform:uppercase;" />
            <button type="button" class="btn-gold sm" id="dwRedeemBtn">Resgatar</button>
          </div>
          <div class="muted" style="font-size:0.72rem;margin-top:5px;">Códigos ativos de lançamento: <code>LAUNCH2026</code> • <code>DUELWORLD</code></div>
        </div>

        <div class="dw-growth-section">
          <div class="row-between" style="margin-bottom:6px;">
            <h3 class="cinzel" style="margin:0;font-size:0.92rem;color:var(--cyan);">🤝 Indique &amp; Ganhe</h3>
            <span class="pve-pill ok">${Number(ref.invited_count || 0)} convidado(s)</span>
          </div>
          <div class="btn-row" style="gap:8px;flex-wrap:wrap;">
            <input id="dwInviteUrl" type="text" readonly value="${escapeHtml(ref.invite_url || '')}" style="flex:1;min-width:200px;font-size:0.78rem;" />
            <button type="button" class="btn-cyan sm" id="dwCopyInviteBtn">📋 Copiar Link</button>
          </div>
        </div>
      `;

      $('dwRedeemBtn')?.addEventListener('click', async () => {
        const code = ($('dwCouponInput')?.value || '').trim();
        if (!code) return;
        try {
          const r = await api('/growth/redeem', 'POST', { code });
          playSFX?.('victory');
          toast(`🎉 Cupom resgatado: ${r.summary}!`);
          $('dwCouponInput').value = '';
          refreshHUD?.();
        } catch (e) {
          playSFX?.('error');
          toast(e.message);
        }
      });
      $('dwCopyInviteBtn')?.addEventListener('click', () => {
        const url = $('dwInviteUrl')?.value || '';
        navigator.clipboard?.writeText(url).then(() => toast('🔗 Link de indicação copiado!'));
      });
      $('dwBindSubmitBtn')?.addEventListener('click', async () => {
        const username = ($('dwBindUser')?.value || '').trim();
        const email = ($('dwBindEmail')?.value || '').trim();
        const password = $('dwBindPass')?.value || '';
        if (!username || !email || password.length < 8) {
          toast('Preencha nick, e-mail válido e senha (mín. 8 caracteres).');
          return;
        }
        try {
          const r = await api('/auth/upgrade-guest', 'POST', { username, email, password });
          if (r.token) {
            token = r.token;
            localStorage.setItem('dw_token', token);
          }
          playSFX?.('victory');
          toast('🎉 Conta vinculada com sucesso! Seu progresso está salvo.');
          refreshHUD?.();
          open();
        } catch (e) {
          playSFX?.('error');
          toast(e.message);
        }
      });
    } catch (e) {
      body.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    }
  }

  document.addEventListener('DOMContentLoaded', () => {
    $('hudGrowthBtn')?.addEventListener('click', () => { playSFX?.('click'); open(); });
    setTimeout(() => { tryAttachPendingRef(); checkVoteBadge(); }, 1800);
    setInterval(() => { if (!document.hidden && token) checkVoteBadge(); }, 5 * 60 * 1000);
  });

  window.GrowthUI = { open, tryAttachPendingRef, checkVoteBadge };
})();
