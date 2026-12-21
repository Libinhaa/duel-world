// ==================== SEASON 1 BATTLE PASS (30 LEVELS • FREE & PREMIUM TRACKS) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const lang = () => (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (lang().startsWith('pt') ? pt : (lang().startsWith('es') ? es : en));

  function injectStyles() {
    if ($('bpStyles')) return;
    const s = document.createElement('style');
    s.id = 'bpStyles';
    s.textContent = `
      .bp-backdrop {
        position: fixed; inset: 0; z-index: 940;
        display: flex; align-items: center; justify-content: center;
        padding: 16px; background: rgba(6,5,3,0.8); backdrop-filter: blur(6px);
      }
      .bp-backdrop.hidden { display: none !important; }
      .bp-modal {
        width: min(1140px, 96vw); max-height: 90vh; display: flex; flex-direction: column;
        background: radial-gradient(circle at top, #231a0d, #0d0a06);
        border: 1.5px solid #f4d27a; border-radius: 14px;
        box-shadow: 0 24px 70px rgba(0,0,0,0.92), 0 0 28px rgba(244,210,122,0.18);
        overflow: hidden; color: #f3ede0;
      }
      .bp-head {
        display: flex; justify-content: space-between; align-items: center; gap: 12px;
        padding: 14px 18px; border-bottom: 1px solid rgba(244,210,122,0.35);
        background: linear-gradient(90deg, rgba(212,169,66,0.25), rgba(16,12,8,0.95), rgba(168,85,247,0.18));
        flex-wrap: wrap;
      }
      .bp-body { padding: 16px 18px; overflow-y: auto; }
      .bp-xp-bar {
        height: 12px; border-radius: 999px; background: rgba(255,255,255,0.1);
        overflow: hidden; margin: 8px 0; border: 1px solid rgba(244,210,122,0.3);
      }
      .bp-xp-fill {
        height: 100%; background: linear-gradient(90deg, #f4d27a, #38bdf8, #c084fc);
        transition: width 0.35s ease;
      }
      .bp-scroll {
        overflow-x: auto; padding-bottom: 10px;
      }
      .bp-track {
        display: grid; grid-auto-flow: column; grid-auto-columns: 112px; gap: 8px;
      }
      .bp-col {
        display: flex; flex-direction: column; gap: 8px;
      }
      .bp-lvl {
        text-align: center; font-size: 0.72rem; font-weight: 800; padding: 3px 0;
        border-radius: 6px; background: rgba(255,255,255,0.06); color: #a99f8b;
      }
      .bp-lvl.unlocked { background: rgba(244,210,122,0.2); color: #f4d27a; border: 1px solid rgba(244,210,122,0.45); }
      .bp-tile {
        position: relative; min-height: 92px; padding: 8px 6px; border-radius: 10px;
        display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 4px;
        text-align: center; font-size: 0.72rem; cursor: default;
        border: 1px solid rgba(255,255,255,0.12); background: rgba(15,12,8,0.92);
        transition: transform 0.12s ease, border-color 0.15s ease;
      }
      .bp-tile.prem {
        background: linear-gradient(180deg, rgba(168,85,247,0.16), rgba(15,12,8,0.96));
        border-color: rgba(244,210,122,0.3);
      }
      .bp-tile.claimable {
        cursor: pointer; border-color: #4ade80;
        box-shadow: 0 0 14px rgba(74,222,128,0.32);
      }
      .bp-tile.claimable:hover { transform: translateY(-2px); }
      .bp-tile.claimed { opacity: 0.55; }
      .bp-tile.locked { opacity: 0.62; }
      .bp-tile-icon { font-size: 1.5rem; }
      .bp-tag {
        position: absolute; top: 4px; right: 4px; font-size: 0.62rem; font-weight: 800;
        padding: 1px 5px; border-radius: 999px;
      }
      .bp-tag.ok { background: #4ade80; color: #0b140d; }
      .bp-tag.done { background: rgba(255,255,255,0.15); color: #d8ceb8; }
      .bp-tag.lock { color: #a99f8b; }
      .bp-hud-btn {
        position: relative;
        display: inline-flex;
        align-items: center;
        gap: 7px;
        height: 36px;
        padding: 0 14px;
        border-radius: 999px;
        border: 1.5px solid #f4d27a;
        background: linear-gradient(120deg, #6d28d9 0%, #b45309 55%, #d97706 100%);
        color: #fff8e1;
        font-family: 'Cinzel', system-ui, serif;
        font-weight: 800;
        font-size: 0.78rem;
        letter-spacing: 0.07em;
        white-space: nowrap;
        cursor: pointer;
        box-shadow: 0 0 16px rgba(244, 210, 122, 0.35), 0 4px 12px rgba(0, 0, 0, 0.45);
        transition: transform 0.15s ease, box-shadow 0.15s ease, filter 0.15s ease;
      }
      .bp-hud-btn:hover {
        transform: translateY(-1px) scale(1.03);
        box-shadow: 0 0 22px rgba(244, 210, 122, 0.58), 0 6px 16px rgba(0, 0, 0, 0.55);
        filter: brightness(1.1);
      }
      .bp-hud-icon { font-size: 1rem; line-height: 1; }
      .bp-hud-count {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        min-width: 18px;
        height: 18px;
        padding: 0 5px;
        border-radius: 999px;
        background: #ef4444;
        color: #fff;
        font-family: system-ui, sans-serif;
        font-size: 0.68rem;
        font-weight: 800;
        box-shadow: 0 0 8px rgba(239, 68, 68, 0.75);
      }
      .bp-hud-count.hidden { display: none !important; }
    `;
    document.head.appendChild(s);
  }

  function ensureModal() {
    let m = $('bpModal');
    if (m) return m;
    injectStyles();
    m = document.createElement('div');
    m.id = 'bpModal';
    m.className = 'bp-backdrop hidden';
    m.innerHTML = `
      <div class="bp-modal">
        <div class="bp-head">
          <div>
            <h2 class="cinzel" style="margin:0;color:var(--gold-bright);font-size:1.15rem;">🎫 ${L('SEASON 1 BATTLE PASS', 'PASSE DE BATALHA — TEMPORADA 1', 'PASE DE BATALLA — TEMPORADA 1')}</h2>
            <div class="muted" style="font-size:0.78rem;">${L('Earn +40 XP per duel across all modes • 30 Levels • Free & Premium tracks', 'Ganhe +40 XP por duelo em qualquer modo • 30 Níveis • Trilhas Grátis e Premium', 'Gana +40 XP por duelo en cualquier modo • 30 Niveles • Rutas Gratis y Premium')}</div>
          </div>
          <div class="btn-row" style="gap:8px;">
            <button type="button" class="btn-gold sm" id="bpClaimAllBtn">🎁 ${L('Claim All', 'Resgatar Tudo', 'Reclamar Todo')}</button>
            <button type="button" class="btn-ghost sm" id="bpCloseBtn">✕</button>
          </div>
        </div>
        <div class="bp-body" id="bpBody"><div class="muted">${L('Loading Battle Pass...', 'Carregando Passe de Batalha...', 'Cargando Pase de Batalla...')}</div></div>
      </div>
    `;
    document.body.appendChild(m);
    $('bpCloseBtn')?.addEventListener('click', () => m.classList.add('hidden'));
    m.addEventListener('click', (e) => { if (e.target === m) m.classList.add('hidden'); });
    $('bpClaimAllBtn')?.addEventListener('click', claimAll);
    return m;
  }

  function render(p) {
    const body = $('bpBody');
    const claimAllBtn = $('bpClaimAllBtn');
    if (claimAllBtn) {
      claimAllBtn.disabled = !p.claimable_count;
      claimAllBtn.textContent = p.claimable_count
        ? `🎁 ${L('Claim All', 'Resgatar Tudo', 'Reclamar Todo')} (${p.claimable_count})`
        : `✓ ${L('Up to Date', 'Tudo Resgatado', 'Al Día')}`;
    }
    const pill = $('hudBpBadge');
    if (pill) {
      pill.textContent = p.claimable_count ? String(p.claimable_count) : '';
      pill.classList.toggle('hidden', !p.claimable_count);
    }
    if (!body) return;

    const pct = Math.min(100, Math.round((p.xp_in_level / Math.max(1, p.xp_per_level)) * 100));
    const tierBadge = p.tier === 'shadow'
      ? `<span class="pve-pill hot">🌑 SHADOW PASS (2x Premium!)</span>`
      : p.tier === 'gold'
        ? `<span class="pve-pill ok">🥇 GOLD PASS</span>`
        : `<span class="pve-pill">${L('FREE TRACK', 'TRILHA GRÁTIS', 'RUTA GRATIS')}</span>`;

    const buyButtons = `
      <div class="btn-row" style="gap:8px;flex-wrap:wrap;margin-top:8px;">
        ${p.tier === 'free' ? `<button type="button" class="btn-gold sm" id="bpBuyGoldBtn">🥇 ${L(`Unlock Gold Pass (${p.gold_cost_sc} SC)`, `Ativar Gold Pass (${p.gold_cost_sc} SC)`, `Activar Gold Pass (${p.gold_cost_sc} SC)`)}</button>` : ''}
        ${p.tier !== 'shadow' ? `<button type="button" class="btn-cyan sm" id="bpBuyShadowBtn">🌑 ${L(`Unlock Shadow Pass (${p.shadow_cost_sc} SC • 2x!)`, `Ativar Shadow Pass (${p.shadow_cost_sc} SC • 2x!)`, `Activar Shadow Pass (${p.shadow_cost_sc} SC • 2x!)`)}</button>` : ''}
      </div>
    `;

    const tileHtml = (t, track) => {
      const r = track === 'premium' ? t.premium_reward : t.free_reward;
      const claimed = track === 'premium' ? t.premium_claimed : t.free_claimed;
      const canClaim = t.unlocked && !claimed && (track === 'free' || p.is_premium);
      const cls = `bp-tile ${track === 'premium' ? 'prem' : ''} ${claimed ? 'claimed' : (canClaim ? 'claimable' : 'locked')}`;
      const tag = claimed
        ? `<span class="bp-tag done">✓</span>`
        : canClaim
          ? `<span class="bp-tag ok">!</span>`
          : `<span class="bp-tag lock">🔒</span>`;
      const shadow2x = (track === 'premium' && p.tier === 'shadow' && r.type !== 'card' && r.type !== 'foil_card')
        ? `<div style="color:#4ade80;font-weight:800;font-size:0.64rem;">2x</div>` : '';
      return `
        <div class="${cls}" ${canClaim ? `data-bp-lvl="${t.level}" data-bp-track="${track}"` : ''}>
          ${tag}
          <div class="bp-tile-icon">${r.icon}</div>
          <strong style="color:#fff;font-size:0.72rem;line-height:1.15;">${escapeHtml(r.label)}</strong>
          ${shadow2x}
          <span class="muted" style="font-size:0.62rem;">${track === 'premium' ? 'PREMIUM' : 'FREE'}</span>
        </div>
      `;
    };

    body.innerHTML = `
      <div class="status-box" style="margin-bottom:14px;">
        <div class="row-between" style="flex-wrap:wrap;gap:8px;">
          <div class="btn-row" style="gap:8px;align-items:center;">
            <strong class="cinzel" style="font-size:1.1rem;color:var(--gold-bright);">${L(`Level ${p.level} / ${p.max_level}`, `Nível ${p.level} / ${p.max_level}`, `Nivel ${p.level} / ${p.max_level}`)}</strong>
            ${tierBadge}
          </div>
          <span class="muted" style="font-size:0.8rem;">${p.xp_in_level} / ${p.xp_per_level} XP • ${L('Total:', 'Total:', 'Total:')} ${p.xp.toLocaleString()} XP</span>
        </div>
        <div class="bp-xp-bar"><div class="bp-xp-fill" style="width:${pct}%"></div></div>
        ${buyButtons}
      </div>

      <div class="bp-scroll">
        <div class="bp-track">
          ${p.tiers.map(t => `
            <div class="bp-col">
              <div class="bp-lvl ${t.unlocked ? 'unlocked' : ''}">LV ${t.level}</div>
              ${tileHtml(t, 'free')}
              ${tileHtml(t, 'premium')}
            </div>
          `).join('')}
        </div>
      </div>
    `;

    body.querySelectorAll('[data-bp-lvl]').forEach(el => {
      el.addEventListener('click', () => claimOne(Number(el.dataset.bpLvl), el.dataset.bpTrack));
    });
    $('bpBuyGoldBtn')?.addEventListener('click', () => buyWithSC('gold', p.gold_cost_sc));
    $('bpBuyShadowBtn')?.addEventListener('click', () => buyWithSC('shadow', p.shadow_cost_sc));
  }

  async function load() {
    try {
      const { pass } = await api('/pass/tiers');
      render(pass);
      const pill = $('hudBpBadge');
      if (pill) {
        pill.textContent = pass.claimable_count ? String(pass.claimable_count) : '';
        pill.classList.toggle('hidden', !pass.claimable_count);
      }
    } catch (e) {
      if (typeof toast === 'function') toast(e.message);
    }
  }

  async function claimOne(level, track) {
    try {
      const r = await api('/pass/claim', 'POST', { level, track });
      playSFX?.('victory');
      toast(`🎁 Lv.${level} (${track.toUpperCase()}): ${r.reward_summary}`);
      render(r.pass);
      refreshHUD?.();
    } catch (e) { playSFX?.('error'); toast(e.message); }
  }

  async function claimAll() {
    try {
      const r = await api('/pass/claim-all', 'POST', {});
      playSFX?.('victory');
      const details = Array.isArray(r.summaries) && r.summaries.length
        ? ` — ${r.summaries.slice(0, 4).join(', ')}${r.summaries.length > 4 ? '…' : ''}`
        : '';
      toast(L(
        `🎁 Claimed ${r.claimed_count} reward(s)${details}!`,
        `🎁 ${r.claimed_count} recompensa(s) resgatada(s)${details}!`,
        `🎁 ¡${r.claimed_count} recompensa(s) reclamada(s)${details}!`
      ));
      render(r.pass);
      refreshHUD?.();
    } catch (e) { playSFX?.('error'); toast(e.message); }
  }

  async function buyWithSC(tier, cost) {
    const label = tier === 'shadow' ? 'Shadow Pass (2x Premium!)' : 'Gold Pass';
    const ok = await dwConfirm({
      title: `Unlock ${label}`,
      message: `Spend ${cost} Soul Crystals to unlock ${label} for Season 1?`,
      okLabel: `Spend ${cost} SC`,
    });
    if (!ok) return;
    try {
      const r = await api('/pass/buy-sc', 'POST', { tier });
      playSFX?.('victory');
      toast(`🎫 ${label} activated!`);
      render(r.pass);
      refreshHUD?.();
    } catch (e) { playSFX?.('error'); toast(e.message); }
  }

  async function open() {
    ensureModal().classList.remove('hidden');
    await load();
  }

  injectStyles();
  document.addEventListener('DOMContentLoaded', () => {
    injectStyles();
    $('openBattlePassBtn')?.addEventListener('click', open);
    $('hudBattlePassBtn')?.addEventListener('click', open);
  });

  window.BattlePassUI = { open, load };
})();
