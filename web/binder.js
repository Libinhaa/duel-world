// ==================== INTERACTIVE CARD BINDER (FILTERS, SEARCH & FREE REORDER) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  let rawCards = [];
  let filteredCards = [];
  let customOrder = [];
  let dragCardId = null;
  let lastPlacedId = null;
  let initialized = false;

  const RARITY_RANK = {
    'Secret Rare': 6,
    'Ultra Rare': 5,
    'Super Rare': 4,
    'Rare': 3,
    'Common': 1,
  };

  function getAccountKey() {
    const u = (window.currentUser && (window.currentUser.id || window.currentUser.username))
      || localStorage.getItem('dw_last_user')
      || $('hudUsername')?.textContent?.trim()
      || 'default';
    return `dw_binder_order_v1_${String(u).toLowerCase().replace(/[^a-z0-9_-]/g, '_')}`;
  }

  function loadOrder() {
    try {
      const saved = JSON.parse(localStorage.getItem(getAccountKey()) || '[]');
      customOrder = Array.isArray(saved) ? saved.map(String) : [];
    } catch (_) {
      customOrder = [];
    }
  }

  function saveOrder() {
    try {
      localStorage.setItem(getAccountKey(), JSON.stringify(customOrder));
    } catch (_) {}
  }

  function ensureOrderHasAll(cards) {
    const existing = new Set(customOrder.map(String));
    const cardIds = new Set(cards.map(pc => String(pc.card_id)));
    let changed = false;
    // Keep existing ids that still exist in collection
    const next = customOrder.filter(id => cardIds.has(String(id)));
    if (next.length !== customOrder.length) changed = true;
    // Append newly obtained cards at the end
    cards.forEach(pc => {
      const id = String(pc.card_id);
      if (!existing.has(id)) {
        next.push(id);
        changed = true;
      }
    });
    customOrder = next;
    if (changed) saveOrder();
  }

  function populateDynamicSelect(id, values, allLabel) {
    const sel = $(id);
    if (!sel) return;
    const prev = sel.value;
    const uniq = Array.from(new Set(values.filter(Boolean))).sort((a, b) => a.localeCompare(b));
    sel.innerHTML = `<option value="">${escapeHtml(allLabel)}</option>` +
      uniq.map(v => `<option value="${escapeHtml(v)}">${escapeHtml(v)}</option>`).join('');
    if (uniq.includes(prev)) sel.value = prev;
  }

  function syncDynamicFilterOptions() {
    const rarities = [];
    const races = [];
    const archetypes = [];
    rawCards.forEach(pc => {
      const c = pc.card || {};
      if (c.rarity) rarities.push(c.rarity);
      if (c.race) races.push(c.race);
      if (c.archetype) archetypes.push(c.archetype);
    });
    populateDynamicSelect('binderFilterRarity', rarities, 'Todas as raridades');
    populateDynamicSelect('binderFilterRace', races, 'Todas as raças / subtipos');
    populateDynamicSelect('binderFilterArchetype', archetypes, 'Todos os arquétipos');
  }

  function matchCategory(c, cat) {
    if (!cat) return true;
    const t = String(c.type || '').toLowerCase();
    if (cat === 'monster') return !t.includes('spell') && !t.includes('trap');
    if (cat === 'normal') return t.includes('normal') && !t.includes('spell') && !t.includes('trap');
    if (cat === 'effect') return t.includes('effect');
    if (cat === 'fusion') return t.includes('fusion');
    if (cat === 'ritual') return t.includes('ritual');
    if (cat === 'spell') return t.includes('spell');
    if (cat === 'trap') return t.includes('trap');
    return true;
  }

  function matchLevel(c, lv) {
    if (!lv) return true;
    const n = c.level;
    if (n === null || n === undefined) return false;
    if (lv === '1-4') return n >= 1 && n <= 4;
    if (lv === '5-6') return n >= 5 && n <= 6;
    if (lv === '7-8') return n >= 7 && n <= 8;
    if (lv === '9+') return n >= 9;
    return true;
  }

  function getFilters() {
    return {
      q: ($('binderSearchInput')?.value || '').trim().toLowerCase(),
      category: $('binderFilterCategory')?.value || '',
      attribute: $('binderFilterAttribute')?.value || '',
      rarity: $('binderFilterRarity')?.value || '',
      race: $('binderFilterRace')?.value || '',
      archetype: $('binderFilterArchetype')?.value || '',
      level: $('binderFilterLevel')?.value || '',
      foil: $('binderFilterFoil')?.value || '',
      copies: $('binderFilterCopies')?.value || '',
      sort: $('binderSortSelect')?.value || 'custom',
    };
  }

  function applyFiltersAndRender() {
    const f = getFilters();
    const orderIdx = new Map(customOrder.map((id, i) => [String(id), i]));

    filteredCards = rawCards.filter(pc => {
      const c = pc.card || {};
      if (f.q) {
        const hay = [
          c.name, c.name_pt, c.name_es,
          c.desc, c.desc_pt, c.desc_es,
          c.type, c.race, c.archetype, c.attribute, c.rarity,
        ].filter(Boolean).join(' ').toLowerCase();
        if (!hay.includes(f.q)) return false;
      }
      if (!matchCategory(c, f.category)) return false;
      if (f.attribute && String(c.attribute || '').toUpperCase() !== f.attribute) return false;
      if (f.rarity && String(c.rarity || '') !== f.rarity) return false;
      if (f.race && String(c.race || '') !== f.race) return false;
      if (f.archetype && String(c.archetype || '') !== f.archetype) return false;
      if (!matchLevel(c, f.level)) return false;
      if (f.foil === 'foil' && !(pc.foil_level > 0)) return false;
      if (f.foil === 'evolvable' && !pc.next_evolve) return false;
      if (f.foil === 'base' && pc.foil_level > 0) return false;
      if (f.copies === 'dup' && !(pc.quantity >= 2)) return false;
      if (f.copies === 'tradeable' && !(pc.quantity >= 4)) return false;
      if (f.copies === 'single' && pc.quantity !== 1) return false;
      return true;
    });

    filteredCards.sort((a, b) => {
      const ca = a.card || {};
      const cb = b.card || {};
      switch (f.sort) {
        case 'name':
          return String(ca.name || '').localeCompare(String(cb.name || ''));
        case 'rarity':
          return (RARITY_RANK[cb.rarity] || 0) - (RARITY_RANK[ca.rarity] || 0) ||
            String(ca.name || '').localeCompare(String(cb.name || ''));
        case 'atk':
          return (cb.atk ?? -1) - (ca.atk ?? -1) ||
            String(ca.name || '').localeCompare(String(cb.name || ''));
        case 'def':
          return (cb.def ?? -1) - (ca.def ?? -1) ||
            String(ca.name || '').localeCompare(String(cb.name || ''));
        case 'level':
          return (cb.level ?? -1) - (ca.level ?? -1) ||
            String(ca.name || '').localeCompare(String(cb.name || ''));
        case 'qty':
          return (b.quantity || 0) - (a.quantity || 0) ||
            String(ca.name || '').localeCompare(String(cb.name || ''));
        case 'recent':
          return new Date(b.obtained_at || 0).getTime() - new Date(a.obtained_at || 0).getTime();
        case 'custom':
        default:
          return (orderIdx.get(String(a.card_id)) ?? 99999) - (orderIdx.get(String(b.card_id)) ?? 99999);
      }
    });

    renderGrid(f);
  }

  function moveCardInOrder(srcId, targetId) {
    const sId = String(srcId);
    const tId = String(targetId);
    if (!sId || !tId || sId === tId) return;
    ensureOrderHasAll(rawCards);
    const fromIdx = customOrder.indexOf(sId);
    const toIdx = customOrder.indexOf(tId);
    if (fromIdx === -1 || toIdx === -1) return;
    const [moved] = customOrder.splice(fromIdx, 1);
    customOrder.splice(toIdx, 0, moved);
    saveOrder();
    lastPlacedId = sId;
    const sortSel = $('binderSortSelect');
    if (sortSel && sortSel.value !== 'custom') {
      sortSel.value = 'custom';
      toast?.('✋ Ordem livre ativada! Suas cartas foram reorganizadas.');
    }
    if (typeof playSFX === 'function') playSFX('click');
    applyFiltersAndRender();
  }

  function stepCardInFiltered(cardId, delta) {
    const idx = filteredCards.findIndex(pc => String(pc.card_id) === String(cardId));
    if (idx === -1) return;
    const targetIdx = idx + delta;
    if (targetIdx < 0 || targetIdx >= filteredCards.length) return;
    moveCardInOrder(cardId, filteredCards[targetIdx].card_id);
  }

  function pinCurrentSortAsCustom() {
    ensureOrderHasAll(rawCards);
    const visibleIds = new Set(filteredCards.map(pc => String(pc.card_id)));
    const orderedVisible = filteredCards.map(pc => String(pc.card_id));
    const rest = customOrder.filter(id => !visibleIds.has(String(id)));
    customOrder = [...orderedVisible, ...rest];
    saveOrder();
    const sortSel = $('binderSortSelect');
    if (sortSel) sortSel.value = 'custom';
    if (typeof playSFX === 'function') playSFX('click');
    toast?.('📌 Ordenação atual fixada como sua Ordem Livre do Fichário!');
    applyFiltersAndRender();
  }

  function resetCustomOrder() {
    customOrder = rawCards.map(pc => String(pc.card_id));
    saveOrder();
    const sortSel = $('binderSortSelect');
    if (sortSel) sortSel.value = 'custom';
    toast?.('↺ Ordem do fichário restaurada para o padrão.');
    applyFiltersAndRender();
  }

  function clearFilters() {
    const ids = [
      'binderSearchInput', 'binderFilterCategory', 'binderFilterAttribute',
      'binderFilterRarity', 'binderFilterRace', 'binderFilterArchetype',
      'binderFilterLevel', 'binderFilterFoil', 'binderFilterCopies',
    ];
    ids.forEach(id => { const el = $(id); if (el) el.value = ''; });
    applyFiltersAndRender();
  }

  function renderGrid(f) {
    const grid = $('myCardsGrid');
    const countEl = $('binderCountSummary');
    const pinBtn = $('binderPinOrderBtn');
    const modeHint = $('binderDragHint');
    if (!grid) return;

    const totalCopies = filteredCards.reduce((sum, pc) => sum + (pc.quantity || 0), 0);
    const allCopies = rawCards.reduce((sum, pc) => sum + (pc.quantity || 0), 0);
    if (countEl) {
      countEl.textContent = rawCards.length
        ? `Mostrando ${filteredCards.length} de ${rawCards.length} cartas (${totalCopies}/${allCopies} cópias)`
        : 'Nenhuma carta no fichário ainda';
    }
    if (pinBtn) {
      pinBtn.classList.toggle('hidden', f.sort === 'custom' || !filteredCards.length);
    }
    if (modeHint) {
      modeHint.textContent = f.sort === 'custom'
        ? '✋ Modo Livre: arraste e solte as cartas (ou use ◀ ▶) para organizar seu fichário'
        : '↕️ Ordenação automática ativa — arraste uma carta ou clique em "Fixar Ordem" para personalizar';
    }

    grid.innerHTML = '';
    if (!rawCards.length) {
      grid.innerHTML = '<div class="muted" style="grid-column:1/-1;text-align:center;padding:28px 12px;">Seu fichário está vazio — abra pacotes na Loja ou duele na Arena para colecionar cartas!</div>';
      return;
    }
    if (!filteredCards.length) {
      grid.innerHTML = '<div class="muted" style="grid-column:1/-1;text-align:center;padding:28px 12px;">Nenhuma carta encontrada com esses filtros. Tente limpar a busca ou os filtros.</div>';
      return;
    }

    filteredCards.forEach((pc, idx) => {
      const c = pc.card || {};
      const rar = c.rarity || 'Common';
      const dustYield = c.disenchant_dust || 5;
      const ne = pc.next_evolve || null;
      const foilLevel = pc.foil_level || 0;
      const cardIdStr = String(pc.card_id);
      const canDrag = true;

      const slot = document.createElement('div');
      slot.className = `binder-slot ${lastPlacedId === cardIdStr ? 'binder-just-placed' : ''}`;
      slot.dataset.cardId = cardIdStr;

      const el = document.createElement('div');
      el.className = `ygo-card binder-card ${c.attribute ? 'attr-' + c.attribute : ''} ${rarityGlowClass(rar)}`;
      el.draggable = canDrag;
      el.dataset.cardId = cardIdStr;

      const foilHtml = foilLevel > 0 ? `<span class="foil-badge">✦ ${escapeHtml(pc.foil_tier_name || ('Foil ' + foilLevel))} (+${foilLevel * 5}%)</span>` : '';
      const evolveBtnHtml = ne
        ? `<button class="btn-cyan sm evolve-btn" title="Consome ${ne.copies_to_burn} duplicata(s) + ${ne.essence_cost} ESS + ${ne.dp_cost} DP">🔮 Evoluir (-${ne.copies_to_burn}x)</button>`
        : `<span class="foil-badge">✦ MAX FOIL</span>`;
      const statLine = (c.atk !== null && c.atk !== undefined)
        ? ` • ${c.atk}/${c.def ?? 0}${c.level ? ' • Lv.' + c.level : ''}`
        : '';

      el.innerHTML = `
        <div class="binder-slot-bar" title="Arraste para reorganizar seu fichário">
          <span class="binder-slot-num">#${String(idx + 1).padStart(2, '0')}</span>
          <span class="binder-move-controls">
            <button type="button" class="binder-nudge-btn move-left" title="Mover para esquerda" ${idx === 0 ? 'disabled' : ''}>◀</button>
            <button type="button" class="binder-nudge-btn move-right" title="Mover para direita" ${idx === filteredCards.length - 1 ? 'disabled' : ''}>▶</button>
          </span>
        </div>
        <div class="binder-sleeve-wrap">
          <img src="${escapeHtml(c.image_url_small || '')}" alt="${escapeHtml(c.name || '')}" loading="lazy" draggable="false" />
          <div class="binder-sleeve-sheen"></div>
        </div>
        <div class="card-rarity-row"><span class="rarity-badge ${rarityClass(rar)}">${escapeHtml(rar)}</span>${foilHtml}</div>
        <div class="name">${escapeHtml(c.name || '')} <span style="color:var(--gold-bright)">x${pc.quantity}</span></div>
        <div class="meta">${escapeHtml(c.type || '')}${escapeHtml(statLine)}${c.archetype ? ' • ' + escapeHtml(c.archetype) : ''}</div>
        <div class="btn-row" style="margin-top:auto;flex-wrap:wrap;">
          <button class="btn-ghost sm disenchant-btn">+${dustYield} Dust</button>
          ${evolveBtnHtml}
          <button class="btn-gold sm dp-list-btn">💹 Vender</button>
        </div>
      `;

      // Drag & Drop handlers simulating physical card handling
      el.addEventListener('dragstart', (e) => {
        dragCardId = cardIdStr;
        el.classList.add('binder-dragging');
        slot.classList.add('binder-slot-lifted');
        if (e.dataTransfer) {
          e.dataTransfer.effectAllowed = 'move';
          e.dataTransfer.setData('text/plain', cardIdStr);
        }
      });
      el.addEventListener('dragend', () => {
        dragCardId = null;
        el.classList.remove('binder-dragging');
        slot.classList.remove('binder-slot-lifted');
        grid.querySelectorAll('.binder-drop-target').forEach(n => n.classList.remove('binder-drop-target'));
      });
      slot.addEventListener('dragover', (e) => {
        e.preventDefault();
        if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
        if (dragCardId && dragCardId !== cardIdStr) {
          slot.classList.add('binder-drop-target');
        }
      });
      slot.addEventListener('dragleave', () => {
        slot.classList.remove('binder-drop-target');
      });
      slot.addEventListener('drop', (e) => {
        e.preventDefault();
        slot.classList.remove('binder-drop-target');
        const src = dragCardId || (e.dataTransfer ? e.dataTransfer.getData('text/plain') : '');
        if (src && src !== cardIdStr) {
          moveCardInOrder(src, cardIdStr);
        }
      });

      // Nudge buttons (for touch/mobile or precise ordering)
      const leftBtn = el.querySelector('.move-left');
      const rightBtn = el.querySelector('.move-right');
      if (leftBtn) leftBtn.onclick = (e) => { e.stopPropagation(); stepCardInFiltered(cardIdStr, -1); };
      if (rightBtn) rightBtn.onclick = (e) => { e.stopPropagation(); stepCardInFiltered(cardIdStr, 1); };

      // Existing card actions
      el.querySelector('.disenchant-btn').onclick = async (e) => {
        e.stopPropagation();
        const btn = e.currentTarget;
        const ok = await dwConfirm({
          title: 'Desencantar Carta',
          message: `Desencantar 1x ${c.name} (${rar}) por +${dustYield} Pó de Carta? Essa ação não pode ser desfeita.`,
          okLabel: `Desencantar (+${dustYield} Dust)`,
        });
        if (!ok) return;
        await withBtnLoading(btn, async () => {
          try {
            const res = await api('/cards/disenchant', 'POST', { card_id: pc.card_id, quantity: 1 });
            toast(`+${res.dust_awarded ?? dustYield} Pó de Carta!`);
            refreshHUD(); load();
          } catch (err) { toast(err.message); }
        });
      };

      const evBtn = el.querySelector('.evolve-btn');
      if (evBtn && ne) {
        evBtn.onclick = async (e) => {
          e.stopPropagation();
          const btn = e.currentTarget;
          const ok = await dwConfirm({
            title: 'Evolução Foil (Consome Duplicatas)',
            message: `Consumir permanentemente ${ne.copies_to_burn} duplicata(s) de ${c.name} + ${ne.essence_cost} Essência Sombria + ${ne.dp_cost} DP para evoluir para ${ne.tier_name} (+${ne.next_foil_level * 5}% ATK)?`,
            okLabel: `Evoluir → ${ne.tier_name}`,
          });
          if (!ok) return;
          await withBtnLoading(btn, async () => {
            try {
              const { evolution } = await api('/cards/evolve', 'POST', { card_id: pc.card_id });
              playSFX('summon');
              toast(`${c.name} evoluída → ${evolution.foil_tier_name} (consumiu ${evolution.copies_burned}x duplicata)!`);
              refreshHUD(); load();
            } catch (err) { toast(err.message); }
          });
        };
      }

      el.querySelector('.dp-list-btn').onclick = async (e) => {
        e.stopPropagation();
        switchTab('market');
        await populateMarketCardPickers();
        const sel = $('dpListCardSelect');
        if (sel) sel.value = String(pc.card_id);
        $('dpListPrice')?.focus();
        toast(`Selecionada ${c.name} — escolha a moeda (DP, SC, CP, ESS) e o preço para anunciar!`);
      };

      el.onclick = (e) => {
        if (e.target.closest('button')) return;
        openCardModal(c);
      };

      slot.appendChild(el);
      grid.appendChild(slot);
    });

    if (lastPlacedId) {
      const pid = lastPlacedId;
      setTimeout(() => {
        if (lastPlacedId === pid) lastPlacedId = null;
        grid.querySelectorAll('.binder-just-placed').forEach(n => n.classList.remove('binder-just-placed'));
      }, 450);
    }
  }

  function bindToolbar() {
    if (initialized) return;
    initialized = true;

    const search = $('binderSearchInput');
    if (search) search.addEventListener('input', applyFiltersAndRender);
    $('binderSearchClearBtn')?.addEventListener('click', () => {
      if (search) search.value = '';
      applyFiltersAndRender();
    });

    [
      'binderFilterCategory', 'binderFilterAttribute', 'binderFilterRarity',
      'binderFilterRace', 'binderFilterArchetype', 'binderFilterLevel',
      'binderFilterFoil', 'binderFilterCopies', 'binderSortSelect',
    ].forEach(id => {
      $(id)?.addEventListener('change', applyFiltersAndRender);
    });

    $('binderClearFiltersBtn')?.addEventListener('click', clearFilters);
    $('binderPinOrderBtn')?.addEventListener('click', pinCurrentSortAsCustom);
    $('binderResetOrderBtn')?.addEventListener('click', resetCustomOrder);
  }

  async function load() {
    bindToolbar();
    loadOrder();
    try {
      const { data } = await api('/me/cards');
      rawCards = Array.isArray(data) ? data : [];
      ensureOrderHasAll(rawCards);
      syncDynamicFilterOptions();
      applyFiltersAndRender();
    } catch (e) {
      const grid = $('myCardsGrid');
      if (grid) grid.innerHTML = `<div class="muted">${escapeHtml(e.message || 'Falha ao carregar fichário')}</div>`;
    }
  }

  window.BinderUI = { load, applyFiltersAndRender };
})();
