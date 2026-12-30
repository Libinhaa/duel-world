// ==================== DUELIST PROFILE & CUSTOMIZATION MODAL (ENHANCED v2) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const lang = () => (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (lang().startsWith('pt') ? pt : (lang().startsWith('es') ? es : en));
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

  let catalog = null;
  let activeTab = 'view';
  let currentData = null;

  const AVATAR_MAP = {
    yami: '👑', kaiba: '🐉', magician: '🧙', joey: '🔥',
    mai: '🦅', marik: '👁️', bakura: '💀', pegasus: '🎭',
  };
  const AVATAR_IMG = {
    yami: 'assets/ui/portrait-strategist.jpg?v=20261224q',
    kaiba: 'assets/ui/portrait-rival.jpg?v=20261224q',
    mai: 'assets/ui/portrait-veteran.jpg?v=20261224q',
    bakura: 'assets/ui/portrait-shadow.jpg?v=20261224q',
  };
  function renderAvatarHtml(id, size = 44) {
    const img = AVATAR_IMG[id];
    if (img) {
      return `<img src="${img}" alt="" style="width:${size}px;height:${size}px;border-radius:50%;object-fit:cover;display:block;" />`;
    }
    return `<span>${AVATAR_MAP[id] || '👑'}</span>`;
  }
  const FRAME_STYLES = {
    bronze: 'border:3px solid #b45309;box-shadow:0 0 14px rgba(180,83,9,0.5);',
    gold: 'border:3px solid #f4d27a;box-shadow:0 0 18px rgba(244,210,122,0.55);',
    sapphire: 'border:3px solid #38bdf8;box-shadow:0 0 20px rgba(56,189,248,0.6);',
    shadow: 'border:3px solid #c084fc;box-shadow:0 0 22px rgba(192,132,252,0.62);',
    millennium: 'border:3px solid #fde047;box-shadow:0 0 28px rgba(253,224,71,0.85), inset 0 0 14px rgba(253,224,71,0.35);',
  };
  const BANNER_STYLES = {
    kingdom: 'linear-gradient(125deg, rgba(180,83,9,0.55), rgba(14,11,7,0.95) 60%, rgba(56,189,248,0.22))',
    kaibacorp: 'linear-gradient(125deg, rgba(2,132,199,0.55), rgba(8,12,20,0.96) 60%, rgba(56,189,248,0.3))',
    shadow: 'linear-gradient(125deg, rgba(126,34,206,0.55), rgba(10,6,14,0.96) 60%, rgba(239,68,68,0.22))',
    forest: 'linear-gradient(125deg, rgba(21,128,61,0.55), rgba(10,14,10,0.96) 60%, rgba(244,210,122,0.18))',
    millennium: 'linear-gradient(125deg, rgba(202,138,4,0.68), rgba(16,12,6,0.95) 55%, rgba(253,224,71,0.32))',
  };
  const FRAME_COLOR = {
    bronze: '#b45309', gold: '#f4d27a', sapphire: '#38bdf8', shadow: '#c084fc', millennium: '#fde047',
  };

  function avatarIcon(id) { return AVATAR_MAP[id] || '👑'; }
  function frameColor(id) { return FRAME_COLOR[id] || '#f4d27a'; }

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
        width: min(820px, 95vw); max-height: 92vh; display: flex; flex-direction: column;
        background: radial-gradient(circle at top, #241b0e, #0e0b07);
        border: 1.5px solid #f4d27a; border-radius: 14px;
        box-shadow: 0 24px 70px rgba(0,0,0,0.9), 0 0 28px rgba(244,210,122,0.18);
        overflow: hidden; color: #f3ede0;
      }
      .prof-head {
        display: flex; justify-content: space-between; align-items: center; gap: 8px; flex-wrap: wrap;
        padding: 12px 16px; border-bottom: 1px solid rgba(244,210,122,0.3);
        background: linear-gradient(90deg, rgba(212,169,66,0.22), rgba(16,12,8,0.95));
      }
      .prof-body { padding: 16px 18px; overflow-y: auto; }
      .prof-hero {
        display: flex; gap: 16px; align-items: center; flex-wrap: wrap;
        padding: 18px 16px; border-radius: 12px;
        border: 1px solid rgba(244,210,122,0.35); margin-bottom: 14px;
      }
      .prof-avatar {
        width: 82px; height: 82px; border-radius: 50%;
        display: flex; align-items: center; justify-content: center;
        font-size: 2.5rem; background: radial-gradient(circle, #2a2112, #0f0b07); flex-shrink: 0;
      }
      .prof-kpis {
        display: grid; grid-template-columns: repeat(auto-fit, minmax(98px, 1fr)); gap: 8px; margin-bottom: 14px;
      }
      .prof-kpi {
        background: rgba(18,14,9,0.9); border: 1px solid rgba(244,210,122,0.2);
        border-radius: 8px; padding: 8px; text-align: center;
      }
      .prof-kpi small { display: block; color: #a99f8b; font-size: 0.65rem; text-transform: uppercase; }
      .prof-kpi strong { display: block; color: #f4d27a; font-size: 0.96rem; margin-top: 2px; }
      .prof-badge-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 8px; margin-bottom: 14px; }
      .prof-badge-card {
        padding: 8px 10px; border-radius: 9px; background: rgba(15,12,8,0.88);
        border: 1px solid rgba(255,255,255,0.12); font-size: 0.74rem;
      }
      .prof-badge-card.unlocked { background: rgba(244,210,122,0.1); }
      .prof-bbar { height: 5px; border-radius: 999px; background: rgba(255,255,255,0.1); margin-top: 5px; overflow: hidden; }
      .prof-bbar > div { height: 100%; border-radius: 999px; }
      .prof-showcase { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 10px; margin-bottom: 14px; }
      .prof-card-show {
        display: flex; align-items: center; gap: 10px; padding: 9px;
        border-radius: 10px; background: rgba(14,11,7,0.9); border: 1px solid rgba(244,210,122,0.28);
      }
      .prof-card-show img { width: 46px; height: 66px; object-fit: cover; border-radius: 5px; border: 1px solid rgba(244,210,122,0.45); }
      .prof-grid-pick { display: grid; grid-template-columns: repeat(auto-fill, minmax(112px, 1fr)); gap: 8px; margin-bottom: 12px; }
      .prof-opt {
        padding: 8px; border-radius: 8px; text-align: center; cursor: pointer;
        border: 1px solid rgba(255,255,255,0.16); background: rgba(15,12,8,0.9); font-size: 0.74rem;
      }
      .prof-opt.active { border-color: #f4d27a; background: rgba(244,210,122,0.18); color: #f4d27a; }
      .prof-opt.locked { opacity: 0.45; }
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
          <div class="btn-row" style="gap:8px;align-items:center;flex-wrap:wrap;">
            <strong class="cinzel" style="color:var(--gold-bright);font-size:1.02rem;">👤 ${L('DUELIST PROFILE', 'PERFIL DO DUELISTA', 'PERFIL DEL DUELISTA')}</strong>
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

  function getStoryProgressCount(accountId) {
    try {
      const arr = JSON.parse(localStorage.getItem(`dw_vn_cleared_${accountId || 'default'}`) || '[]');
      return Array.isArray(arr) ? arr.length : 0;
    } catch (_) { return 0; }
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

    const avIcon = avatarIcon(e.avatar_id);
    const frameCss = FRAME_STYLES[e.frame_id] || FRAME_STYLES.gold;
    const bannerCss = BANNER_STYLES[e.banner_id] || BANNER_STYLES.kingdom;

    if (activeTab === 'edit' && isSelf) {
      let selAv = e.avatar_id || 'yami';
      let selFr = e.frame_id || 'gold';
      let selBan = e.banner_id || 'kingdom';
      let selTitle = e.title || 'Novice Duelist';
      const curShow = (e.showcase_cards || []).map(c => Number(c.card_id));
      const cardOpts = (e.owned_cards || []);
      const mkCardSelect = (id, selectedVal) => `
        <select id="${id}">
          <option value="0">${L('— Empty —', '— Vazio —', '— Vacío —')}</option>
          ${cardOpts.map(c => `<option value="${c.card_id}" ${Number(selectedVal) === Number(c.card_id) ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}
        </select>`;

      body.innerHTML = `
        <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Avatar', 'Avatar', 'Avatar')}</div>
        <div class="prof-grid-pick">
          ${(catalog?.avatars || []).map(a => `<div class="prof-opt ${a.id === selAv ? 'active' : ''}" data-av="${esc(a.id)}"><div style="display:flex;justify-content:center;font-size:1.5rem;margin-bottom:3px;">${renderAvatarHtml(a.id, 46)}</div><div>${esc(a.label)}</div></div>`).join('')}
        </div>

        <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Profile Banner', 'Banner de Capa', 'Banner de Fondo')}</div>
        <div class="prof-grid-pick">
          ${(catalog?.banners || []).map(b => {
            const locked = b.vip_only && !e.is_vip;
            return `<div class="prof-opt ${b.id === selBan ? 'active' : ''} ${locked ? 'locked' : ''}" data-ban="${esc(b.id)}" data-locked="${locked}">
              <div style="height:20px;border-radius:5px;margin-bottom:4px;background:${BANNER_STYLES[b.id] || b.color};border:1px solid ${b.color};"></div>
              <div>${esc(b.label)}${locked ? ' 🔒' : ''}</div>
            </div>`;
          }).join('')}
        </div>

        <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Border Frame', 'Moldura', 'Marco')}</div>
        <div class="prof-grid-pick">
          ${(catalog?.frames || []).map(f => {
            const locked = f.vip_only && !e.is_vip;
            return `<div class="prof-opt ${f.id === selFr ? 'active' : ''} ${locked ? 'locked' : ''}" data-fr="${esc(f.id)}" data-locked="${locked}">
              <div style="width:22px;height:22px;border-radius:50%;margin:0 auto 4px;border:3px solid ${f.color};"></div>
              <div>${esc(f.label)}${locked ? ' 🔒' : ''}</div>
            </div>`;
          }).join('')}
        </div>

        <div class="field" style="margin-bottom:10px;">
          <label>${L('Title', 'Título', 'Título')}</label>
          <select id="profTitleSel">
            ${(catalog?.titles || []).map(t => {
              const locked = t.vip_only && !e.is_vip;
              return `<option value="${esc(t.id)}" ${t.id === selTitle ? 'selected' : ''} ${locked ? 'disabled' : ''}>${esc(t.label)}${locked ? ' (VIP)' : ''}</option>`;
            }).join('')}
          </select>
        </div>

        <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Showcase Cards (up to 3)', 'Vitrine de Cartas (até 3)', 'Vitrina de Cartas (hasta 3)')}</div>
        <div class="grid-3" style="display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:8px;margin-bottom:12px;">
          ${mkCardSelect('profShow0', curShow[0] || e.favorite_card_id || 0)}
          ${mkCardSelect('profShow1', curShow[1] || 0)}
          ${mkCardSelect('profShow2', curShow[2] || 0)}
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
      body.querySelectorAll('[data-ban]').forEach(el => el.onclick = () => {
        if (el.dataset.locked === 'true') return toast(L('This banner requires active VIP.', 'Este banner requer VIP ativo.', 'Este banner requiere VIP activo.'));
        selBan = el.dataset.ban;
        body.querySelectorAll('[data-ban]').forEach(x => x.classList.toggle('active', x.dataset.ban === selBan));
      });
      body.querySelectorAll('[data-fr]').forEach(el => el.onclick = () => {
        if (el.dataset.locked === 'true') return toast(L('This frame requires active VIP.', 'Esta moldura requer VIP ativo.', 'Este marco requiere VIP activo.'));
        selFr = el.dataset.fr;
        body.querySelectorAll('[data-fr]').forEach(x => x.classList.toggle('active', x.dataset.fr === selFr));
      });
      $('profSaveBtn').onclick = async () => {
        try {
          const showcase = [
            parseInt($('profShow0').value || '0', 10),
            parseInt($('profShow1').value || '0', 10),
            parseInt($('profShow2').value || '0', 10),
          ].filter(x => x > 0);
          const res = await api('/social/profile/me', 'PUT', {
            avatar_id: selAv,
            frame_id: selFr,
            banner_id: selBan,
            title: $('profTitleSel').value,
            bio: $('profBioInput').value,
            favorite_card_id: showcase[0] || null,
            showcase_cards: showcase,
          });
          currentData = res;
          activeTab = 'view';
          playSFX?.('victory');
          toast(L('Profile saved!', 'Perfil atualizado com sucesso!', '¡Perfil guardado!'));
          syncHudAvatar(res.extended?.avatar_id, res.extended?.frame_id);
          render();
        } catch (err) { playSFX?.('error'); toast(err.message); }
      };
      return;
    }

    const showcaseList = (e.showcase_cards && e.showcase_cards.length)
      ? e.showcase_cards
      : (e.favorite_card_name ? [{ card_id: e.favorite_card_id, name: e.favorite_card_name, image_url_small: e.favorite_card_image }] : []);

    const storyCleared = isSelf ? getStoryProgressCount(p.account_id) : null;

    body.innerHTML = `
      <div class="prof-hero" style="background:${bannerCss};">
        <div class="prof-avatar" style="${frameCss}overflow:hidden;padding:0;">${AVATAR_IMG[e.avatar_id] ? renderAvatarHtml(e.avatar_id, 84) : avIcon}</div>
        <div style="flex:1;min-width:200px;">
          <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">
            <strong style="font-size:1.3rem;color:#fff;">${esc(p.username)}</strong>
            <span class="muted" style="font-size:0.78rem;">#${p.duelist_id || 0}</span>
            ${e.is_vip ? `<span class="pve-pill hot">👑 VIP</span>` : ''}
            ${p.guild_tag ? `<span class="pve-pill">[${esc(p.guild_tag)}]</span>` : ''}
            ${p.active_deck_name ? `<span class="pve-pill ok">🏗️ ${esc(p.active_deck_name)}</span>` : ''}
          </div>
          <div style="color:var(--gold);font-size:0.84rem;font-weight:700;margin-top:3px;">${esc(e.title || 'Novice Duelist')}</div>
          ${e.bio ? `<div style="font-size:0.82rem;color:#e5dcc8;margin-top:5px;font-style:italic;">"${esc(e.bio)}"</div>` : ''}
          <div class="btn-row" style="margin-top:8px;gap:6px;flex-wrap:wrap;">
            <button type="button" class="btn-ghost sm" id="profCopyIdBtn">📋 ${L('Copy ID', 'Copiar ID', 'Copiar ID')} #${p.duelist_id || 0}</button>
            <button type="button" class="btn-ghost sm" id="profShareBtn">🔗 ${L('Share', 'Compartilhar', 'Compartir')}</button>
            ${!isSelf ? `<button type="button" class="btn-gold sm" id="profChallengeBtn">⚔️ ${L('Challenge', 'Desafiar', 'Desafiar')}</button>` : ''}
            ${(!isSelf && p.relationship === 'none') ? `<button type="button" class="btn-cyan sm" id="profAddFriendBtn">🤝 ${L('Add Friend', 'Adicionar', 'Agregar')}</button>` : ''}
          </div>
        </div>
      </div>

      <div class="prof-kpis">
        <div class="prof-kpi"><small>${L('Level', 'Nível', 'Nivel')}</small><strong>Lv.${p.level || 1}</strong></div>
        <div class="prof-kpi"><small>Rank</small><strong>${esc(p.rank_tier || 'Rookie')} ${p.rank_division || 5}</strong></div>
        <div class="prof-kpi"><small>${L('PvP Record', 'Placar PvP', 'Historial PvP')}</small><strong>${p.total_wins || 0}V / ${p.total_losses || 0}D</strong></div>
        <div class="prof-kpi"><small>${L('PvP Win Rate', 'Win Rate PvP', 'Win Rate PvP')}</small><strong>${p.win_rate || 0}%</strong></div>
        <div class="prof-kpi"><small>${L('PvE Record', 'Placar PvE', 'Historial PvE')}</small><strong>${e.pve_wins || 0}V / ${e.pve_losses || 0}D</strong></div>
        <div class="prof-kpi"><small>${L('Tower', 'Torre', 'Torre')}</small><strong>F${e.tower_best_floor || 0}</strong></div>
        <div class="prof-kpi"><small>Battle Pass</small><strong>Lv.${e.battle_pass_level || 0}</strong></div>
        ${storyCleared !== null ? `<div class="prof-kpi"><small>${L('Story', 'História', 'Historia')}</small><strong>${storyCleared}/24</strong></div>` : `<div class="prof-kpi"><small>${L('Cards', 'Cartas', 'Cartas')}</small><strong>${p.unique_cards || 0}</strong></div>`}
      </div>

      ${(showcaseList.length || p.ace_card_name) ? `
        <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Card Showcase', 'Vitrine de Cartas', 'Vitrina de Cartas')}</div>
        <div class="prof-showcase">
          ${showcaseList.map(c => `
            <div class="prof-card-show">
              ${c.image_url_small ? `<img src="${esc(c.image_url_small)}" alt="" />` : ''}
              <div><div class="muted" style="font-size:0.62rem;text-transform:uppercase;">⭐ ${L('Showcase', 'Destaque', 'Destacada')}</div><strong style="font-size:0.8rem;">${esc(c.name)}</strong></div>
            </div>`).join('')}
          ${p.ace_card_name ? `
            <div class="prof-card-show" style="border-color:rgba(56,189,248,0.4);">
              ${p.ace_card_image ? `<img src="${esc(p.ace_card_image)}" alt="" />` : ''}
              <div><div style="color:#38bdf8;font-size:0.62rem;text-transform:uppercase;font-weight:700;">Deck Ace</div><strong style="font-size:0.8rem;">${esc(p.ace_card_name)}</strong></div>
            </div>` : ''}
        </div>` : ''}

      <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Badges & Progress', 'Medalhas & Progresso', 'Medallas y Progreso')}</div>
      <div class="prof-badge-grid">
        ${(e.badges || []).map(b => {
          const pct = b.target ? Math.min(100, Math.round((Number(b.current || 0) / b.target) * 100)) : (b.unlocked ? 100 : 0);
          return `<div class="prof-badge-card ${b.unlocked ? 'unlocked' : ''}" style="${b.unlocked ? `border-color:${b.color};` : 'opacity:0.72;'}">
            <div style="display:flex;justify-content:space-between;align-items:center;">
              <strong style="color:${b.unlocked ? b.color : '#c9bfa9'};">${b.icon} ${esc(b.label)}</strong>
              <span style="font-size:0.68rem;">${b.unlocked ? '✅' : (b.target ? `${b.current || 0}/${b.target}` : '🔒')}</span>
            </div>
            ${b.target ? `<div class="prof-bbar"><div style="width:${pct}%;background:${b.color};"></div></div>` : ''}
          </div>`;
        }).join('')}
      </div>

      <div class="muted" style="font-size:0.72rem;text-transform:uppercase;margin-bottom:6px;">${L('Recent Duels', 'Últimos 5 Duelos', 'Últimos 5 Duelos')}</div>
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

    $('profCopyIdBtn')?.addEventListener('click', () => {
      navigator.clipboard?.writeText(`#${p.duelist_id || 0}`).catch(() => {});
      toast(L(`Copied #${p.duelist_id || 0}!`, `ID #${p.duelist_id || 0} copiado!`, `¡ID #${p.duelist_id || 0} copiado!`));
    });
    $('profShareBtn')?.addEventListener('click', () => {
      const url = `${window.location.origin}/?duelista=${encodeURIComponent(p.username || '')}`;
      navigator.clipboard?.writeText(url).catch(() => {});
      toast(L('Profile link copied!', 'Link do perfil copiado!', '¡Enlace copiado!'));
    });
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

  function syncHudAvatar(avatarId, frameId) {
    const lvlBadge = $('hudLevelBadge');
    const crestWrap = lvlBadge?.closest('.hud-crest-wrap') || lvlBadge?.parentElement;
    if (!lvlBadge || !crestWrap) return;
    const legacyImg = crestWrap.querySelector('.hud-avatar-img');
    if (legacyImg) legacyImg.style.display = 'none';

    let avSpan = $('hudAvatarChip');
    if (!avSpan) {
      avSpan = document.createElement('span');
      avSpan.id = 'hudAvatarChip';
      avSpan.style.cssText = [
        'position:absolute',
        'inset:4px',
        'width:34px',
        'height:34px',
        'display:flex',
        'align-items:center',
        'justify-content:center',
        'border-radius:50%',
        'font-size:1.15rem',
        'line-height:1',
        'cursor:pointer',
        'background:radial-gradient(circle at 35% 30%, #2c2114 0%, #140f09 100%)',
        'box-shadow:0 2px 6px rgba(0,0,0,0.75)',
        'z-index:2',
        'user-select:none',
      ].join(';');
      avSpan.title = L('Click to open your Duelist Profile', 'Clique para abrir seu Perfil de Duelista', 'Clic para abrir tu Perfil');
      avSpan.addEventListener('click', () => open('me'));
      crestWrap.insertBefore(avSpan, lvlBadge);
    }
    lvlBadge.style.zIndex = '4';
    if (AVATAR_IMG[avatarId]) {
      avSpan.innerHTML = `<img src="${AVATAR_IMG[avatarId]}" alt="" style="width:100%;height:100%;object-fit:cover;border-radius:50%;display:block;" />`;
      avSpan.style.padding = '0';
      avSpan.style.overflow = 'hidden';
    } else {
      avSpan.textContent = avatarIcon(avatarId);
    }
    avSpan.style.border = `2px solid ${frameColor(frameId)}`;
  }

  async function open(targetId = 'me') {
    ensureModal().classList.remove('hidden');
    $('duelistProfileModal')?.classList.add('hidden');
    activeTab = 'view';
    $('profBody').innerHTML = `<div class="muted">${L('Loading profile...', 'Carregando perfil...', 'Cargando perfil...')}</div>`;
    try {
      if (!catalog) {
        catalog = await api('/social/profile/catalog');
      }
      const path = (!targetId || targetId === 'me') ? '/social/profile/me' : `/social/profile/${encodeURIComponent(targetId)}/full`;
      currentData = await api(path);
      if (targetId === 'me' || currentData?.profile?.relationship === 'self') {
        syncHudAvatar(currentData.extended?.avatar_id, currentData.extended?.frame_id);
      }
      render();
    } catch (e) {
      $('profBody').innerHTML = `<div class="muted">${esc(e.message)}</div>`;
    }
  }

  async function loadMyAvatar() {
    try {
      const data = await api('/social/profile/me');
      if (data?.extended) syncHudAvatar(data.extended.avatar_id, data.extended.frame_id);
    } catch (_) {}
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

  window.PlayerProfileUI = { open, loadMyAvatar, avatarIcon, frameColor };
})();
