// ==================== DUELIST PROFILE & CUSTOMIZATION MODAL ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const lang = () => (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (lang().startsWith('pt') ? pt : (lang().startsWith('es') ? es : en));
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

  let catalog = null;
  let activeTab = 'view';
  let currentData = null;

  const FRAME_STYLES = {
    bronze: 'border:3px solid #b45309;box-shadow:0 0 14px rgba(180,83,9,0.5);',
    gold: 'border:3px solid #f4d27a;box-shadow:0 0 18px rgba(244,210,122,0.55);',
    sapphire: 'border:3px solid #38bdf8;box-shadow:0 0 20px rgba(56,189,248,0.6);',
    shadow: 'border:3px solid #c084fc;box-shadow:0 0 22px rgba(192,132,252,0.62);',
    millennium: 'border:3px solid #fde047;box-shadow:0 0 28px rgba(253,224,71,0.85), inset 0 0 14px rgba(253,224,71,0.35);',
  };

  function injectStyles() {
    if ($('profStyles')) return;
    const s = document.createElement('style');
    s.id = 'profStyles';
    s.textContent = `
      .prof-backdrop {
        position: fixed; inset: 0; z-index: 960;
        display: flex; align-items: center; justify-content: center;
        padding: 16px; background: rgba(5,4,3,0.82); backdrop-filter: blur(6px);
      }
      .prof-backdrop.hidden { display: none !important; }
      .prof-modal {
        width: min(760px, 95vw); max-height: 90vh; display: flex; flex-direction: column;
        background: radial-gradient(circle at top, #241b0e, #0e0b07);
        border: 1.5px solid #f4d27a; border-radius: 14px;
        box-shadow: 0 24px 70px rgba(0,0,0,0.9), 0 0 28px rgba(244,210,122,0.18);
        overflow: hidden; color: #f3ede0;
      }
      .prof-head {
        display: flex; justify-content: space-between; align-items: center; gap: 10px;
        padding: 14px 18px; border-bottom: 1px solid rgba(244,210,122,0.3);
        background: linear-gradient(90deg, rgba(212,169,66,0.22), rgba(16,12,8,0.95));
      }
      .prof-body { padding: 16px 18px; overflow-y: auto; }
      .prof-hero {
        display: flex; gap: 16px; align-items: center; flex-wrap: wrap;
        padding: 14px; border-radius: 12px; background: rgba(14,11,7,0.82);
        border: 1px solid rgba(244,210,122,0.25); margin-bottom: 14px;
      }
      .prof-avatar {
        width: 78px; height: 78px; border-radius: 50%;
        display: flex; align-items: center; justify-content: center;
        font-size: 2.3rem; background: radial-gradient(circle, #2a2112, #0f0b07); flex-shrink: 0;
      }
      .prof-kpis {
        display: grid; grid-template-columns: repeat(auto-fit, minmax(110px, 1fr)); gap: 8px; margin-bottom: 14px;
      }
      .prof-kpi {
        background: rgba(18,14,9,0.9); border: 1px solid rgba(244,210,122,0.2);
        border-radius: 8px; padding: 9px; text-align: center;
      }
      .prof-kpi small { display: block; color: #a99f8b; font-size: 0.68rem; text-transform: uppercase; }
      .prof-kpi strong { display: block; color: #f4d27a; font-size: 1rem; margin-top: 2px; }
      .prof-badges { display: flex; gap: 6px; flex-wrap: wrap; margin: 8px 0; }
      .prof-badge {
        display: inline-flex; align-items: center; gap: 4px;
        font-size: 0.72rem; font-weight: 700; padding: 3px 8px; border-radius: 999px;
        background: rgba(255,255,255,0.08); border: 1px solid rgba(255,255,255,0.2);
      }
      .prof-grid-pick { display: grid; grid-template-columns: repeat(auto-fill, minmax(112px, 1fr)); gap: 8px; margin-bottom: 12px; }
      .prof-opt {
        padding: 8px; border-radius: 8px; text-align: center; cursor: pointer;
        border: 1px solid rgba(255,255,255,0.16); background: rgba(15,12,8,0.9); font-size: 0.76rem;
      }
      .prof-opt.active { border-color: #f4d27a; background: rgba(244,210,122,0.18); color: #f4d27a; }
      .prof-opt.locked { opacity: 0.45; }
      .prof-card-show {
        display: flex; align-items: center; gap: 12px; padding: 10px;
        border-radius: 10px; background: rgba(14,11,7,0.85); border: 1px solid rgba(244,210,122,0.22);
      }
      .prof-card-show img { width: 48px; height: 70px; object-fit: cover; border-radius: 5px; border: 1px solid rgba(244,210,122,0.4); }
    `;
    document.head.appendChild(s);
  }

  function ensureModal() {
    let m = $('dwProfileModal');
    if (m) return m;
    injectStyles();
    m = document.createElement('div');
    m.id = 'dwProfileModal';
    m.className = 'prof-backdrop hidden';
    m.innerHTML = `
      <div class="prof-modal">
        <div class="prof-head">
          <div class="btn-row" style="gap:8px;align-items:center;">
            <strong class="cinzel" style="color:var(--gold-bright);font-size:1.05rem;">👤 ${L('DUELIST PROFILE', 'PERFIL DO DUELISTA', 'PERFIL DEL DUELISTA')}</strong>
            <button type="button" class="btn-gold sm" id="profTabView">${L('Overview', 'Visão Geral', 'Resumen')}</button>
            <button type="button" class="btn-ghost sm hidden" id="profTabEdit">✏️ ${L('Customize', 'Personalizar', 'Personalizar')}</button>
          </div>
          <button type="button" class="btn-ghost sm" id="profCloseBtn">✕</button>
        </div>
        <div class="prof-body" id="profBody"><div class="muted">${L('Loading...', 'Carregando...', 'Cargando...')}</div></div>
      </div>
    `;
    document.body.appendChild(m);
    $('profCloseBtn')?.addEventListener('click', () => m.classList.add('hidden'));
    m.addEventListener('click', (e) => { if (e.target === m) m.classList.add('hidden'); });
    $('profTabView')?.addEventListener('click', () => { activeTab = 'view'; render(); });
    $('profTabEdit')?.addEventListener('click', () => { activeTab = 'edit'; render(); });
    return m;
  }

  function avatarInfo(id) {
    return (catalog?.avatars || []).find(a => a.id === id) || { id: 'yami', icon: '👑', label: 'Pharaoh' };
  }

  function render() {
    const body = $('profBody');
    if (!body || !currentData) return;
    const p = currentData.profile || {};
    const e = currentData.extended || {};
    const isSelf = p.relationship === 'self';

    $('profTabEdit')?.classList.toggle('hidden', !isSelf);
    $('profTabView').className = activeTab === 'view' ? 'btn-gold sm' : 'btn-ghost sm';
    if ($('profTabEdit')) $('profTabEdit').className = `${isSelf ? '' : 'hidden '}${activeTab === 'edit' ? 'btn-gold sm' : 'btn-ghost sm'}`;

    const av = avatarInfo(e.avatar_id);
    const frameCss = FRAME_STYLES[e.frame_id] || FRAME_STYLES.gold;

    if (activeTab === 'edit' && isSelf) {
      let selAv = e.avatar_id || 'yami';
      let selFr = e.frame_id || 'gold';
      let selTitle = e.title || 'Novice Duelist';

      body.innerHTML = `
        <div class="muted" style="font-size:0.75rem;text-transform:uppercase;margin-bottom:6px;">${L('Avatar', 'Avatar', 'Avatar')}</div>
        <div class="prof-grid-pick" id="profPickAv">
          ${(catalog?.avatars || []).map(a => `<div class="prof-opt ${a.id === selAv ? 'active' : ''}" data-av="${esc(a.id)}"><div style="font-size:1.5rem;">${a.icon}</div><div>${esc(a.label)}</div></div>`).join('')}
        </div>

        <div class="muted" style="font-size:0.75rem;text-transform:uppercase;margin-bottom:6px;">${L('Border Frame', 'Moldura', 'Marco')}</div>
        <div class="prof-grid-pick" id="profPickFr">
          ${(catalog?.frames || []).map(f => {
            const locked = f.vip_only && !e.is_vip;
            return `<div class="prof-opt ${f.id === selFr ? 'active' : ''} ${locked ? 'locked' : ''}" data-fr="${esc(f.id)}" data-locked="${locked}">
              <div style="width:24px;height:24px;border-radius:50%;margin:0 auto 4px;border:3px solid ${f.color};"></div>
              <div>${esc(f.label)}${locked ? ' 🔒' : ''}</div>
            </div>`;
          }).join('')}
        </div>

        <div class="grid-2" style="gap:12px;margin-bottom:12px;">
          <div class="field">
            <label>${L('Title', 'Título', 'Título')}</label>
            <select id="profTitleSel">
              ${(catalog?.titles || []).map(t => {
                const locked = t.vip_only && !e.is_vip;
                return `<option value="${esc(t.id)}" ${t.id === selTitle ? 'selected' : ''} ${locked ? 'disabled' : ''}>${esc(t.label)}${locked ? ' (VIP)' : ''}</option>`;
              }).join('')}
            </select>
          </div>
          <div class="field">
            <label>${L('Favorite Card', 'Carta Favorita', 'Carta Favorita')}</label>
            <select id="profFavCardSel">
              <option value="0">${L('— None —', '— Nenhuma —', '— Ninguna —')}</option>
              ${(e.owned_cards || []).map(c => `<option value="${c.card_id}" ${Number(e.favorite_card_id) === Number(c.card_id) ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}
            </select>
          </div>
        </div>

        <div class="field" style="margin-bottom:14px;">
          <label>${L('Bio (max 160 chars)', 'Biografia (máx. 160 caracteres)', 'Biografía (máx. 160 caracteres)')}</label>
          <textarea id="profBioInput" rows="2" maxlength="160" placeholder="${L('Tell other duelists about your deck...', 'Fale um pouco sobre seu deck ou estilo de duelo...', 'Cuenta sobre tu mazo...')}"></textarea>
        </div>
        <button type="button" class="btn-gold full" id="profSaveBtn">💾 ${L('Save Profile', 'Salvar Perfil', 'Guardar Perfil')}</button>
      `;
      $('profBioInput').value = e.bio || '';

      body.querySelectorAll('[data-av]').forEach(el => el.onclick = () => {
        selAv = el.dataset.av;
        body.querySelectorAll('[data-av]').forEach(x => x.classList.toggle('active', x.dataset.av === selAv));
      });
      body.querySelectorAll('[data-fr]').forEach(el => el.onclick = () => {
        if (el.dataset.locked === 'true') return toast(L('This frame requires active VIP.', 'Esta moldura requer VIP ativo.', 'Este marco requiere VIP activo.'));
        selFr = el.dataset.fr;
        body.querySelectorAll('[data-fr]').forEach(x => x.classList.toggle('active', x.dataset.fr === selFr));
      });
      $('profSaveBtn').onclick = async () => {
        try {
          const favVal = parseInt($('profFavCardSel').value || '0', 10);
          const res = await api('/social/profile/me', 'PUT', {
            avatar_id: selAv,
            frame_id: selFr,
            title: $('profTitleSel').value,
            bio: $('profBioInput').value,
            favorite_card_id: favVal > 0 ? favVal : null,
          });
          currentData = res;
          activeTab = 'view';
          playSFX?.('victory');
          toast(L('Profile saved!', 'Perfil atualizado com sucesso!', '¡Perfil guardado!'));
          render();
        } catch (err) { playSFX?.('error'); toast(err.message); }
      };
      return;
    }

    const favHtml = e.favorite_card_name
      ? `<div class="prof-card-show" style="flex:1;min-width:210px;">
           ${e.favorite_card_image ? `<img src="${esc(e.favorite_card_image)}" alt="" />` : ''}
           <div><div class="muted" style="font-size:0.68rem;text-transform:uppercase;">${L('Favorite Card', 'Carta Favorita', 'Carta Favorita')}</div><strong>${esc(e.favorite_card_name)}</strong></div>
         </div>`
      : '';
    const aceHtml = p.ace_card_name
      ? `<div class="prof-card-show" style="flex:1;min-width:210px;">
           ${p.ace_card_image ? `<img src="${esc(p.ace_card_image)}" alt="" />` : ''}
           <div><div class="muted" style="font-size:0.68rem;text-transform:uppercase;">${L('Deck Ace', 'Carta Ace', 'Carta As')}</div><strong>${esc(p.ace_card_name)}</strong></div>
         </div>`
      : '';

    body.innerHTML = `
      <div class="prof-hero">
        <div class="prof-avatar" style="${frameCss}">${av.icon}</div>
        <div style="flex:1;min-width:200px;">
          <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">
            <strong style="font-size:1.25rem;color:#fff;">${esc(p.username)}</strong>
            <span class="muted" style="font-size:0.78rem;">#${p.duelist_id || 0}</span>
            ${e.is_vip ? `<span class="pve-pill hot">👑 VIP</span>` : ''}
            ${p.guild_tag ? `<span class="pve-pill">[${esc(p.guild_tag)}]</span>` : ''}
          </div>
          <div style="color:var(--gold);font-size:0.82rem;font-weight:700;margin-top:2px;">${esc(e.title || 'Novice Duelist')}</div>
          ${e.bio ? `<div style="font-size:0.82rem;color:#d8ceb8;margin-top:5px;font-style:italic;">"${esc(e.bio)}"</div>` : ''}
          <div class="prof-badges">
            ${(e.badges || []).map(b => `<span class="prof-badge" style="border-color:${b.color};color:${b.color};">${b.icon} ${esc(b.label)}</span>`).join('')}
          </div>
        </div>
        ${!isSelf ? `<div class="btn-row" style="flex-direction:column;gap:6px;">
          <button type="button" class="btn-gold sm" id="profChallengeBtn">⚔️ ${L('Challenge', 'Desafiar', 'Desafiar')}</button>
          ${p.relationship === 'none' ? `<button type="button" class="btn-cyan sm" id="profAddFriendBtn">🤝 ${L('Add Friend', 'Adicionar', 'Agregar')}</button>` : ''}
        </div>` : ''}
      </div>

      <div class="prof-kpis">
        <div class="prof-kpi"><small>${L('Level', 'Nível', 'Nivel')}</small><strong>Lv.${p.level || 1}</strong></div>
        <div class="prof-kpi"><small>Rank</small><strong>${esc(p.rank_tier || 'Rookie')} ${p.rank_division || 5}</strong></div>
        <div class="prof-kpi"><small>${L('Record', 'Placar', 'Historial')}</small><strong>${p.total_wins || 0}V / ${p.total_losses || 0}D</strong></div>
        <div class="prof-kpi"><small>Win Rate</small><strong>${p.win_rate || 0}%</strong></div>
        <div class="prof-kpi"><small>${L('Tower Best', 'Torre', 'Torre')}</small><strong>F${e.tower_best_floor || 0}</strong></div>
        <div class="prof-kpi"><small>${L('Cards', 'Cartas', 'Cartas')}</small><strong>${p.unique_cards || 0}</strong></div>
      </div>

      ${(favHtml || aceHtml) ? `<div style="display:flex;gap:10px;flex-wrap:wrap;margin-bottom:14px;">${favHtml}${aceHtml}</div>` : ''}

      <div class="muted" style="font-size:0.74rem;text-transform:uppercase;margin-bottom:6px;">${L('Recent Duels', 'Últimos 5 Duelos', 'Últimos 5 Duelos')}</div>
      <div style="display:grid;gap:6px;">
        ${(e.recent_duels || []).map(rd => `
          <div class="list-item" style="padding:7px 10px;font-size:0.8rem;">
            <div>
              <span class="pve-pill ${rd.player_won ? 'ok' : ''}" style="${rd.player_won ? '' : 'color:#f87171;'}">${rd.player_won ? L('WIN', 'VITÓRIA', 'VICTORIA') : L('LOSS', 'DERROTA', 'DERROTA')}</span>
              <strong style="margin-left:6px;">vs ${esc(rd.opponent_name)}</strong>
              <span class="muted"> • ${rd.turns_played}T</span>
            </div>
            <span class="muted" style="font-size:0.72rem;">${new Date(rd.created_at).toLocaleDateString()}</span>
          </div>
        `).join('') || `<div class="muted" style="font-size:0.82rem;">${L('No duels recorded yet.', 'Nenhum duelo registrado ainda.', 'Aún no hay duelos.')}</div>`}
      </div>
    `;

    $('profAddFriendBtn')?.addEventListener('click', async () => {
      try {
        await api('/social/friends/request', 'POST', { target_id: p.account_id });
        toast(L('Friend request sent!', 'Pedido de amizade enviado!', '¡Solicitud enviada!'));
      } catch (err) { toast(err.message); }
    });
    $('profChallengeBtn')?.addEventListener('click', async () => {
      try {
        await api('/social/challenges', 'POST', { opponent_id: p.account_id });
        toast(L('Challenge sent!', 'Desafio enviado!', '¡Desafío enviado!'));
      } catch (err) { toast(err.message); }
    });
  }

  async function open(targetId = 'me') {
    ensureModal().classList.remove('hidden');
    // Ensure old legacy profile modal stays hidden if opened elsewhere
    $('duelistProfileModal')?.classList.add('hidden');
    activeTab = 'view';
    $('profBody').innerHTML = `<div class="muted">${L('Loading profile...', 'Carregando perfil...', 'Cargando perfil...')}</div>`;
    try {
      if (!catalog) {
        catalog = await api('/social/profile/catalog');
      }
      const path = (!targetId || targetId === 'me') ? '/social/profile/me' : `/social/profile/${encodeURIComponent(targetId)}/full`;
      currentData = await api(path);
      render();
    } catch (e) {
      $('profBody').innerHTML = `<div class="muted">${esc(e.message)}</div>`;
    }
  }

  document.addEventListener('DOMContentLoaded', () => {
    ['hudUser', 'hudLevelBadge'].forEach(id => {
      const el = $(id);
      if (el) {
        el.style.cursor = 'pointer';
        el.title = L('Click to open your Duelist Profile', 'Clique para abrir seu Perfil de Duelista', 'Clic para abrir tu Perfil');
        el.addEventListener('click', () => open('me'));
      }
    });
  });

  window.PlayerProfileUI = { open };
})();
