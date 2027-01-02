// ==================== COLLECTION & DECK MANAGER WINDOW ====================
// Visual deck builder: filterable collection grid (left) + zoned deck grid (right),
// click / drag-and-drop editing, live validation, stats, auto-fill, export, deck slots.

let ownedVaultCache = [];
let editingDeckCards = [];

const DM_SLOTS = 6;
const DM_ZONE_LIMITS = { main: [40, 60], extra: [0, 15], side: [0, 15] };
const DM = {
  decks: [],
  owned: new Map(),     // card_id -> { card, qty }
  info: new Map(),      // card_id -> card (owned + deck cards)
  deckId: null,
  slot: 1,
  name: 'My Custom Deck',
  strategy: 'Balanced',
  zone: 'main',
  cards: [],            // [{ card_id, zone }] one entry per copy
  dirty: false,
  vaultLimit: 120,
  filters: { q: '', type: 'all', attr: '', sort: 'name', show: 'all' },
  open: false,
};

const dmIsExtraType = (t) => /Fusion|Synchro|XYZ|Link/i.test(t || '');
const dmKind = (t) => (/Spell/i.test(t || '') ? 'spell' : /Trap/i.test(t || '') ? 'trap' : 'monster');
const dmEl = (id) => document.getElementById(id);

function dmBanLimit(card) {
  switch (card?.ban_status) {
    case 'Forbidden': return 0;
    case 'Limited': return 1;
    case 'Semi-Limited': return 2;
    default: return 3;
  }
}
function dmLimitFor(cardId) {
  const own = DM.owned.get(cardId);
  return Math.min(dmBanLimit(own?.card || DM.info.get(cardId)), own ? own.qty : 0);
}
const dmCountInDeck = (cardId) => DM.cards.filter(c => c.card_id === cardId).length;
const dmZoneCount = (zone) => DM.cards.filter(c => c.zone === zone).length;

// ---------- Data loading ----------
async function dmLoadData() {
  const [{ decks }, { data: myCards }] = await Promise.all([api('/me/decks'), api('/me/cards')]);
  DM.decks = decks || [];
  ownedVaultCache = myCards || [];
  DM.owned = new Map();
  ownedVaultCache.forEach(pc => {
    if (!pc.card) return;
    const cur = DM.owned.get(pc.card_id);
    if (cur) cur.qty += pc.quantity;
    else DM.owned.set(pc.card_id, { card: pc.card, qty: pc.quantity });
    DM.info.set(pc.card_id, pc.card);
  });
  DM.decks.forEach(d => (d.cards || []).forEach(dc => {
    if (dc.card && !DM.info.has(dc.card_id)) DM.info.set(dc.card_id, dc.card);
  }));
}

// Public: used by app.js tab switch
async function loadDecks() {
  await dmLoadData();
  dmRenderLauncher();
}

// ---------- Deck slot launcher (Deck Builder tab) ----------
function dmDeckCover(d) {
  const cards = (d.cards || []).filter(c => c.zone === 'main' && c.card);
  cards.sort((a, b) => (b.card.atk || 0) - (a.card.atk || 0));
  return cards[0]?.card?.image_url_small || 'assets/card-back.jpg?v=ygo';
}
function dmRenderLauncher() {
  const box = dmEl('deckSlotsGrid');
  if (!box) return;
  box.innerHTML = '';
  for (let s = 1; s <= DM_SLOTS; s++) {
    const d = DM.decks.find(x => x.slot === s);
    const div = document.createElement('div');
    if (!d) {
      div.className = 'dm-slot empty';
      div.innerHTML = `<div class="dm-slot-art empty">＋</div><div class="dm-slot-info"><strong>Slot ${s}</strong><div class="muted">Empty — build a new deck</div></div><div class="dm-slot-btns"><button class="btn-cyan sm">Build</button></div>`;
      div.querySelector('button').onclick = () => dmOpen({ slot: s });
      div.onclick = (e) => { if (e.target === div) dmOpen({ slot: s }); };
    } else {
      const main = (d.cards || []).filter(c => c.zone === 'main').reduce((a, c) => a + c.quantity, 0);
      const ok = main >= 40 && main <= 60;
      div.className = `dm-slot ${d.is_active ? 'active' : ''}`;
      div.innerHTML = `
        <img class="dm-slot-art" src="${escapeHtml(dmDeckCover(d))}" alt="" />
        <div class="dm-slot-info">
          <strong>Slot ${s}: ${escapeHtml(d.name)}</strong> ${d.is_active ? '<span class="dm-badge-active">ACTIVE</span>' : ''}
          <div class="muted">${escapeHtml(d.strategy)} • Main ${main} ${ok ? '✅' : '⚠️'}</div>
        </div>
        <div class="dm-slot-btns">
          <button class="btn-cyan sm dm-edit">Edit</button>
          ${d.is_active ? '' : '<button class="btn-gold sm dm-act">Activate</button>'}
          <button class="btn-ghost sm dm-del" title="Delete deck">🗑️</button>
        </div>`;
      div.querySelector('.dm-edit').onclick = () => dmOpen({ slot: s });
      const act = div.querySelector('.dm-act');
      if (act) act.onclick = async () => {
        try { await api(`/me/decks/${d.id}/activate`, 'POST', {}); toast(`"${d.name}" is now your active deck!`); refreshHUD(); loadDecks(); }
        catch (e) { toast(e.message); }
      };
      div.querySelector('.dm-del').onclick = async () => {
        const q = `Delete deck "${d.name}"? This cannot be undone.`;
        if (!confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) return;
        try { await api(`/me/decks/${d.id}`, 'DELETE'); toast('Deck deleted.'); refreshHUD(); loadDecks(); }
        catch (e) { toast(e.message); }
      };
    }
    box.appendChild(div);
  }
  const uniq = DM.owned.size;
  let total = 0;
  DM.owned.forEach(o => { total += o.qty; });
  const sum = dmEl('deckCollectionSummary');
  if (sum) sum.textContent = `Collection: ${uniq} unique cards • ${total} total copies`;
}

// ---------- Window construction ----------
function dmBuildWindow() {
  if (dmEl('dmWindow')) return;
  const w = document.createElement('div');
  w.id = 'dmWindow';
  w.className = 'dm-window hidden';
  w.innerHTML = `
  <div class="dm-shell" role="dialog" aria-label="Collection and Deck Manager">
    <header class="dm-head">
      <div class="dm-title">🗂️ COLLECTION &amp; DECK MANAGER</div>
      <div class="dm-deckbar">
        <select id="dmSlot" title="Deck slot"></select>
        <input id="dmName" type="text" maxlength="40" placeholder="Deck name" />
        <select id="dmStrategy" title="Auto-duel strategy">
          <option value="Balanced">Balanced</option>
          <option value="Aggressive">Aggressive (+10% ATK)</option>
          <option value="Control">Control (ATK/DEF avg)</option>
          <option value="Exodia">Exodia</option>
        </select>
        <span id="dmDirty" class="dm-dirty hidden">● Unsaved changes</span>
      </div>
      <div class="dm-actions">
        <button class="btn-ghost sm" id="dmAutoFill" title="Fill Main Deck to 40 cards from your collection">✨ Auto-Fill</button>
        <button class="btn-ghost sm" id="dmExport" title="Copy deck list to clipboard">📋 Export</button>
        <button class="btn-ghost sm" id="dmClear" title="Remove all cards">🧹 Clear</button>
        <button class="btn-cyan sm" id="dmSave">💾 Save</button>
        <button class="btn-gold sm" id="dmSaveActive">⚔️ Save &amp; Activate</button>
        <button class="btn-ghost sm" id="dmClose" title="Close (Esc)">✕</button>
      </div>
    </header>
    <div class="dm-body">
      <section class="dm-col dm-vault">
        <div class="dm-col-head">
          <strong class="cinzel">🎒 YOUR COLLECTION</strong>
          <span id="dmVaultInfo" class="muted"></span>
        </div>
        <div class="dm-toolbar">
          <input id="dmSearch" type="text" placeholder="Search name / archetype..." />
          <div class="dm-chips" id="dmTypeChips">
            <button data-type="all" class="active">All</button>
            <button data-type="monster">Monsters</button>
            <button data-type="spell">Spells</button>
            <button data-type="trap">Traps</button>
            <button data-type="extra">Extra</button>
          </div>
          <select id="dmAttr"><option value="">Any attribute</option><option>DARK</option><option>LIGHT</option><option>FIRE</option><option>WATER</option><option>EARTH</option><option>WIND</option><option>DIVINE</option></select>
          <select id="dmSort">
            <option value="name">Sort: Name</option>
            <option value="atk">Sort: ATK</option>
            <option value="level">Sort: Level</option>
            <option value="qty">Sort: Copies owned</option>
          </select>
          <select id="dmShow">
            <option value="all">Show: All</option>
            <option value="unused">Not in this deck</option>
            <option value="indeck">In this deck</option>
          </select>
        </div>
        <div id="dmVaultGrid" class="dm-grid"></div>
      </section>
      <section class="dm-col dm-deck">
        <div class="dm-zone-tabs" id="dmZoneTabs">
          <button data-zone="main" class="active">Main <span id="dmCntMain">0</span><small>/40–60</small></button>
          <button data-zone="extra">Extra <span id="dmCntExtra">0</span><small>/15</small></button>
          <button data-zone="side">Side <span id="dmCntSide">0</span><small>/15</small></button>
        </div>
        <div id="dmDeckGrid" class="dm-grid dm-deck-grid"></div>
        <div class="dm-stats">
          <div id="dmChips" class="dm-stat-chips"></div>
          <div id="dmCurve" class="dm-curve"></div>
          <div id="dmIssues" class="dm-issues"></div>
        </div>
      </section>
    </div>
    <footer class="dm-foot muted">Click a collection card to add • Click a deck card to remove • Drag &amp; drop between panels • Right-click or 🔍 to inspect</footer>
  </div>`;
  document.body.appendChild(w);

  const slotSel = dmEl('dmSlot');
  for (let s = 1; s <= DM_SLOTS; s++) slotSel.insertAdjacentHTML('beforeend', `<option value="${s}">Slot ${s}</option>`);

  dmEl('dmClose').onclick = dmRequestClose;
  w.addEventListener('mousedown', (e) => { if (e.target === w) dmRequestClose(); });
  slotSel.onchange = () => {
    const target = parseInt(slotSel.value, 10);
    const q = 'Discard unsaved changes and switch slot?';
    if (DM.dirty && !confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) { slotSel.value = String(DM.slot); return; }
    dmLoadSlot(target);
  };
  dmEl('dmName').oninput = (e) => { DM.name = e.target.value; dmMarkDirty(); };
  dmEl('dmStrategy').onchange = (e) => { DM.strategy = e.target.value; dmMarkDirty(); };
  dmEl('dmSearch').oninput = (e) => { DM.filters.q = e.target.value.trim().toLowerCase(); DM.vaultLimit = 120; dmRenderVault(); };
  dmEl('dmAttr').onchange = (e) => { DM.filters.attr = e.target.value; DM.vaultLimit = 120; dmRenderVault(); };
  dmEl('dmSort').onchange = (e) => { DM.filters.sort = e.target.value; dmRenderVault(); };
  dmEl('dmShow').onchange = (e) => { DM.filters.show = e.target.value; DM.vaultLimit = 120; dmRenderVault(); };
  dmEl('dmTypeChips').onclick = (e) => {
    const b = e.target.closest('button[data-type]');
    if (!b) return;
    DM.filters.type = b.dataset.type;
    DM.vaultLimit = 120;
    dmEl('dmTypeChips').querySelectorAll('button').forEach(x => x.classList.toggle('active', x === b));
    dmRenderVault();
  };
  dmEl('dmZoneTabs').onclick = (e) => {
    const b = e.target.closest('button[data-zone]');
    if (!b) return;
    DM.zone = b.dataset.zone;
    dmRenderDeck();
  };
  dmEl('dmClear').onclick = () => {
    const q = 'Remove every card from this deck?';
    if (!DM.cards.length || !confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) return;
    DM.cards = [];
    dmMarkDirty();
    dmRenderAll();
  };
  dmEl('dmAutoFill').onclick = dmAutoFill;
  dmEl('dmExport').onclick = dmExport;
  dmEl('dmSave').onclick = () => dmSave(false);
  dmEl('dmSaveActive').onclick = () => dmSave(true);

  // Event delegation: collection grid
  const vg = dmEl('dmVaultGrid');
  vg.addEventListener('click', (e) => {
    if (e.target.closest('.dm-zoom')) return;
    if (e.target.closest('.dm-more')) { DM.vaultLimit += 120; dmRenderVault(); return; }
    const t = e.target.closest('.dm-tile');
    if (t) dmAddCard(parseInt(t.dataset.id, 10), e.shiftKey ? 'side' : null);
  });
  vg.addEventListener('contextmenu', (e) => {
    const t = e.target.closest('.dm-tile');
    if (!t) return;
    e.preventDefault();
    const c = DM.info.get(parseInt(t.dataset.id, 10));
    if (c) { hideDuelCardPreview(); openCardModal(c); }
  });
  dmBindTilePreview(vg);
  vg.addEventListener('dragstart', (e) => {
    const t = e.target.closest('.dm-tile');
    if (!t) return;
    e.dataTransfer.setData('text/plain', JSON.stringify({ src: 'vault', id: parseInt(t.dataset.id, 10) }));
    e.dataTransfer.effectAllowed = 'copy';
  });
  vg.addEventListener('dragover', (e) => e.preventDefault());
  vg.addEventListener('drop', (e) => {
    e.preventDefault();
    const d = dmParseDrop(e);
    if (d && d.src === 'deck') dmRemoveCard(d.id, d.zone);
  });

  // Event delegation: deck grid
  const dg = dmEl('dmDeckGrid');
  dg.addEventListener('click', (e) => {
    if (e.target.closest('.dm-zoom')) return;
    const t = e.target.closest('.dm-tile');
    if (t) dmRemoveCard(parseInt(t.dataset.id, 10), t.dataset.zone);
  });
  dg.addEventListener('contextmenu', (e) => {
    const t = e.target.closest('.dm-tile');
    if (!t) return;
    e.preventDefault();
    const c = DM.info.get(parseInt(t.dataset.id, 10));
    if (c) { hideDuelCardPreview(); openCardModal(c); }
  });
  dmBindTilePreview(dg);
  dg.addEventListener('dragstart', (e) => {
    const t = e.target.closest('.dm-tile');
    if (!t) return;
    e.dataTransfer.setData('text/plain', JSON.stringify({ src: 'deck', id: parseInt(t.dataset.id, 10), zone: t.dataset.zone }));
    e.dataTransfer.effectAllowed = 'move';
  });
  dg.addEventListener('dragover', (e) => { e.preventDefault(); dg.classList.add('drop-hot'); });
  dg.addEventListener('dragleave', () => dg.classList.remove('drop-hot'));
  dg.addEventListener('drop', (e) => {
    e.preventDefault();
    dg.classList.remove('drop-hot');
    const d = dmParseDrop(e);
    if (!d) return;
    if (d.src === 'vault') dmAddCard(d.id, DM.zone === 'side' ? 'side' : null);
    else if (d.src === 'deck' && d.zone !== DM.zone) dmMoveCard(d.id, d.zone, DM.zone);
  });
  // Zone tabs also accept drops (move/add directly into a zone)
  dmEl('dmZoneTabs').addEventListener('dragover', (e) => e.preventDefault());
  dmEl('dmZoneTabs').addEventListener('drop', (e) => {
    e.preventDefault();
    const b = e.target.closest('button[data-zone]');
    const d = dmParseDrop(e);
    if (!b || !d) return;
    if (d.src === 'vault') dmAddCard(d.id, b.dataset.zone);
    else if (d.src === 'deck' && d.zone !== b.dataset.zone) dmMoveCard(d.id, d.zone, b.dataset.zone);
  });
}

function dmParseDrop(e) {
  try { return JSON.parse(e.dataTransfer.getData('text/plain')); } catch { return null; }
}
function dmBindTilePreview(grid) {
  grid.addEventListener('mouseover', (e) => {
    const t = e.target.closest('.dm-tile');
    if (!t) {
      if (grid._hoverTile) { grid._hoverTile = null; hideDuelCardPreview(); }
      return;
    }
    if (t === grid._hoverTile) return;
    grid._hoverTile = t;
    const c = DM.info.get(parseInt(t.dataset.id, 10));
    if (c) showDuelCardPreview(c, t);
  });
  grid.addEventListener('mouseleave', () => { grid._hoverTile = null; hideDuelCardPreview(); });
}

// ---------- Open / close / slots ----------
async function dmOpen(opts = {}) {
  dmBuildWindow();
  try { await dmLoadData(); } catch (e) { toast(e.message); return; }
  DM.open = true;
  dmEl('dmWindow').classList.remove('hidden');
  document.body.classList.add('dm-lock');
  let slot = opts.slot;
  if (!slot) slot = (DM.decks.find(d => d.is_active) || DM.decks[0])?.slot || 1;
  dmLoadSlot(slot);
  playSFX('zoom');
}
function dmLoadSlot(slot) {
  DM.slot = slot;
  const d = DM.decks.find(x => x.slot === slot);
  DM.deckId = d ? d.id : null;
  DM.name = d ? d.name : `My Deck ${slot}`;
  DM.strategy = d ? d.strategy : 'Balanced';
  DM.zone = 'main';
  DM.cards = [];
  if (d) (d.cards || []).forEach(dc => { for (let i = 0; i < dc.quantity; i++) DM.cards.push({ card_id: dc.card_id, zone: dc.zone }); });
  DM.dirty = false;
  dmEl('dmSlot').value = String(slot);
  dmEl('dmName').value = DM.name;
  dmEl('dmStrategy').value = DM.strategy;
  // Decks can reference a deck-only card info if the card isn't owned anymore
  dmRenderAll();
}
function dmRequestClose() {
  const q = 'You have unsaved deck changes. Close without saving?';
  if (DM.dirty && !confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) return;
  dmClose();
}
function dmClose() {
  DM.open = false;
  DM.dirty = false;
  hideDuelCardPreview();
  dmEl('dmWindow')?.classList.add('hidden');
  document.body.classList.remove('dm-lock');
  loadDecks().catch(() => {});
  if (typeof loadMyCards === 'function' && document.getElementById('tab-collection')?.classList.contains('active')) loadMyCards().catch(() => {});
}
function dmMarkDirty() {
  DM.dirty = true;
  dmEl('dmDirty')?.classList.remove('hidden');
}

// ---------- Editing operations ----------
function dmAutoZone(card) { return dmIsExtraType(card.type) ? 'extra' : 'main'; }

function dmAddCard(cardId, forceZone = null) {
  const own = DM.owned.get(cardId);
  const card = own?.card || DM.info.get(cardId);
  if (!card) return false;
  const zone = forceZone || dmAutoZone(card);
  const isExtra = dmIsExtraType(card.type);
  if (zone === 'extra' && !isExtra) { toast(`${card.name} is not an Extra Deck monster.`); playSFX('error'); return false; }
  if (zone === 'main' && isExtra) { toast(`${card.name} must go in the Extra Deck.`); playSFX('error'); return false; }
  const limit = dmLimitFor(cardId);
  if (dmBanLimit(card) === 0) { toast(`${card.name} is Forbidden.`); playSFX('error'); return false; }
  if (dmCountInDeck(cardId) >= limit) {
    toast(limit < 3 && own && own.qty < 3 && own.qty <= dmBanLimit(card)
      ? `You only own ${own.qty} cop${own.qty === 1 ? 'y' : 'ies'} of ${card.name}.`
      : `Copy limit reached for ${card.name} (${limit}).`);
    playSFX('error');
    return false;
  }
  if (dmZoneCount(zone) >= DM_ZONE_LIMITS[zone][1]) { toast(`${zone[0].toUpperCase() + zone.slice(1)} Deck is full (${DM_ZONE_LIMITS[zone][1]}).`); playSFX('error'); return false; }
  DM.cards.push({ card_id: cardId, zone });
  if (zone !== DM.zone && !forceZone) DM.zone = zone;
  playSFX('click');
  dmMarkDirty();
  dmRenderAll();
  return true;
}
function dmRemoveCard(cardId, zone) {
  const idx = DM.cards.findIndex(c => c.card_id === cardId && c.zone === zone);
  if (idx < 0) return;
  DM.cards.splice(idx, 1);
  playSFX('cardSet');
  dmMarkDirty();
  dmRenderAll();
}
function dmMoveCard(cardId, from, to) {
  const card = DM.info.get(cardId);
  if (!card) return;
  const isExtra = dmIsExtraType(card.type);
  if ((to === 'extra' && !isExtra) || (to === 'main' && isExtra)) { toast(`${card.name} can't go to the ${to} deck.`); playSFX('error'); return; }
  if (dmZoneCount(to) >= DM_ZONE_LIMITS[to][1]) { toast(`${to} deck is full.`); playSFX('error'); return; }
  const entry = DM.cards.find(c => c.card_id === cardId && c.zone === from);
  if (!entry) return;
  entry.zone = to;
  playSFX('cardSet');
  dmMarkDirty();
  dmRenderAll();
}

function dmAutoFill() {
  const need = 40 - dmZoneCount('main');
  if (need <= 0) { toast('Main Deck already has 40+ cards.'); return; }
  // Prefer the dominant archetype already in the deck
  const archCount = {};
  DM.cards.forEach(c => { const a = DM.info.get(c.card_id)?.archetype; if (a) archCount[a] = (archCount[a] || 0) + 1; });
  const topArch = Object.entries(archCount).sort((a, b) => b[1] - a[1])[0]?.[0] || '';
  const score = (c) => (topArch && c.archetype === topArch ? 100000 : 0) + (c.atk || 0) + (c.level || 0) * 10;
  const pool = [...DM.owned.values()].map(o => o.card).filter(c => !dmIsExtraType(c.type) && dmBanLimit(c) > 0);
  const targets = { monster: 24, spell: 10, trap: 6 };
  const have = { monster: 0, spell: 0, trap: 0 };
  DM.cards.filter(c => c.zone === 'main').forEach(c => { have[dmKind(DM.info.get(c.card_id)?.type)]++; });
  let added = 0;
  const addPass = (strict) => {
    for (const card of pool.sort((a, b) => score(b) - score(a))) {
      if (added >= need) return;
      const kind = dmKind(card.type);
      while (added < need && dmCountInDeck(card.id) < dmLimitFor(card.id) && (!strict || have[kind] < targets[kind])) {
        if (dmZoneCount('main') >= 60) return;
        DM.cards.push({ card_id: card.id, zone: 'main' });
        have[kind]++;
        added++;
      }
    }
  };
  addPass(true);
  if (added < need) addPass(false);
  if (!added) { toast('No more eligible cards in your collection — open more Booster Packs!'); return; }
  DM.zone = 'main';
  playSFX('summon');
  toast(`✨ Auto-filled ${added} card(s) into your Main Deck.`);
  dmMarkDirty();
  dmRenderAll();
}

function dmExport() {
  const lines = [`# ${DM.name} (${DM.strategy})`];
  ['main', 'extra', 'side'].forEach(z => {
    const counts = new Map();
    DM.cards.filter(c => c.zone === z).forEach(c => counts.set(c.card_id, (counts.get(c.card_id) || 0) + 1));
    if (!counts.size) return;
    lines.push(`\n## ${z.toUpperCase()}`);
    [...counts.entries()].forEach(([id, n]) => lines.push(`${n}x ${DM.info.get(id)?.name || '#' + id}`));
  });
  const text = lines.join('\n');
  navigator.clipboard?.writeText(text).then(() => toast('Deck list copied to clipboard!')).catch(() => toast('Clipboard unavailable.'));
}

// ---------- Validation & saving ----------
function dmValidate() {
  const errors = [], warns = [];
  const main = dmZoneCount('main'), extra = dmZoneCount('extra'), side = dmZoneCount('side');
  if (main < 40) errors.push(`Main Deck needs at least 40 cards (${main}/40).`);
  if (main > 60) errors.push(`Main Deck can have at most 60 cards (${main}/60).`);
  if (extra > 15) errors.push(`Extra Deck max is 15 (${extra}).`);
  if (side > 15) errors.push(`Side Deck max is 15 (${side}).`);
  const seen = new Set();
  DM.cards.forEach(c => {
    if (seen.has(c.card_id)) return;
    seen.add(c.card_id);
    const card = DM.info.get(c.card_id);
    const n = dmCountInDeck(c.card_id);
    const own = DM.owned.get(c.card_id);
    if (!own || own.qty < n) errors.push(`You don't own enough copies of ${card?.name || '#' + c.card_id}.`);
    if (card && dmBanLimit(card) < n) errors.push(`${card.name} is ${card.ban_status} (max ${dmBanLimit(card)}).`);
  });
  const nm = DM.cards.filter(c => c.zone === 'main' && dmKind(DM.info.get(c.card_id)?.type) === 'monster').length;
  if (main >= 40 && nm < 10) warns.push('Very few monsters — consider adding more.');
  if (!DM.name.trim()) errors.push('Give your deck a name.');
  return { errors, warns };
}

async function dmSave(activate) {
  const { errors } = dmValidate();
  if (errors.length) { toast(errors[0]); playSFX('error'); return; }
  const counts = new Map();
  DM.cards.forEach(c => { const k = `${c.card_id}|${c.zone}`; counts.set(k, (counts.get(k) || 0) + 1); });
  let pos = 0;
  const cards = [...counts.entries()].map(([k, quantity]) => {
    const [id, zone] = k.split('|');
    return { card_id: parseInt(id, 10), zone, quantity, position: ++pos };
  });
  const isActive = activate || !!DM.decks.find(d => d.id === DM.deckId)?.is_active || !DM.decks.length;
  const body = { name: DM.name.trim(), slot: DM.slot, strategy: DM.strategy, is_active: isActive, cards };
  try {
    const res = DM.deckId ? await api(`/me/decks/${DM.deckId}`, 'PUT', body) : await api('/me/decks', 'POST', body);
    DM.deckId = res.deck?.id || DM.deckId;
    DM.dirty = false;
    dmEl('dmDirty').classList.add('hidden');
    toast(activate ? `⚔️ "${body.name}" saved & set as your active deck!` : `💾 "${body.name}" saved!`);
    playSFX('summon');
    refreshHUD();
    await dmLoadData();
    dmRenderVault();
  } catch (e) { toast(e.message); playSFX('error'); }
}

// ---------- Rendering ----------
function dmRenderAll() {
  dmRenderVault();
  dmRenderDeck();
}

function dmTile(card, opts) {
  const lim = opts.badge || '';
  const attr = card.attribute ? ` attr-${escapeHtml(card.attribute)}` : '';
  return `<div class="dm-tile ${opts.cls || ''}${attr}" draggable="true" data-id="${card.id}" ${opts.zone ? `data-zone="${opts.zone}"` : ''} title="${escapeHtml(card.name)}">
    <img src="${escapeHtml(card.image_url_small || 'assets/card-back.jpg?v=ygo')}" alt="" loading="lazy" draggable="false" />
    ${lim}
    <div class="dm-tile-name">${escapeHtml(card.name)}</div>
  </div>`;
}

function dmRenderVault() {
  const grid = dmEl('dmVaultGrid');
  if (!grid) return;
  const f = DM.filters;
  let list = [...DM.owned.values()].filter(({ card }) => {
    if (f.q && !(`${card.name} ${card.archetype || ''}`.toLowerCase().includes(f.q))) return false;
    const extra = dmIsExtraType(card.type);
    if (f.type === 'extra' && !extra) return false;
    if (['monster', 'spell', 'trap'].includes(f.type) && (dmKind(card.type) !== f.type || (f.type === 'monster' && extra))) return false;
    if (f.attr && card.attribute !== f.attr) return false;
    const inDeck = dmCountInDeck(card.id);
    if (f.show === 'unused' && inDeck > 0) return false;
    if (f.show === 'indeck' && inDeck === 0) return false;
    return true;
  });
  const sorters = {
    name: (a, b) => a.card.name.localeCompare(b.card.name),
    atk: (a, b) => (b.card.atk || 0) - (a.card.atk || 0) || a.card.name.localeCompare(b.card.name),
    level: (a, b) => (b.card.level || 0) - (a.card.level || 0) || a.card.name.localeCompare(b.card.name),
    qty: (a, b) => b.qty - a.qty || a.card.name.localeCompare(b.card.name),
  };
  list.sort(sorters[f.sort] || sorters.name);
  dmEl('dmVaultInfo').textContent = `${list.length} card type${list.length === 1 ? '' : 's'} shown`;
  if (!DM.owned.size) { grid.innerHTML = '<div class="dm-empty">Your collection is empty — open Booster Packs or claim your Starter Deck first!</div>'; return; }
  if (!list.length) { grid.innerHTML = '<div class="dm-empty">No cards match these filters.</div>'; return; }
  const shown = list.slice(0, DM.vaultLimit);
  grid.innerHTML = shown.map(({ card, qty }) => {
    const inDeck = dmCountInDeck(card.id);
    const limit = dmLimitFor(card.id);
    const maxed = inDeck >= limit;
    const ban = card.ban_status && card.ban_status !== 'Unlimited' ? `<span class="dm-ban ${card.ban_status.toLowerCase().replace(/[^a-z]/g, '')}">${card.ban_status === 'Forbidden' ? '🚫' : card.ban_status === 'Limited' ? '1' : '2'}</span>` : '';
    const badge = `<span class="dm-own">×${qty}</span>${inDeck ? `<span class="dm-in ${maxed ? 'max' : ''}">${inDeck}/${limit}</span>` : ''}${ban}<button class="dm-zoom" title="Zoom" data-zoom="${card.id}">🔍</button>`;
    return dmTile(card, { badge, cls: maxed ? 'maxed' : '' });
  }).join('') + (list.length > shown.length ? `<button class="btn-ghost sm dm-more">Show ${Math.min(120, list.length - shown.length)} more…</button>` : '');
  grid.querySelectorAll('.dm-zoom').forEach(b => {
    b.onclick = (e) => { e.stopPropagation(); const c = DM.info.get(parseInt(b.dataset.zoom, 10)); if (c) { hideDuelCardPreview(); openCardModal(c); } };
  });
}

function dmRenderDeck() {
  const grid = dmEl('dmDeckGrid');
  if (!grid) return;
  ['main', 'extra', 'side'].forEach(z => {
    dmEl('dmCnt' + z[0].toUpperCase() + z.slice(1)).textContent = dmZoneCount(z);
  });
  dmEl('dmZoneTabs').querySelectorAll('button').forEach(b => b.classList.toggle('active', b.dataset.zone === DM.zone));
  const kindOrder = { monster: 0, spell: 1, trap: 2 };
  const entries = DM.cards.filter(c => c.zone === DM.zone).map(c => ({ ...c, card: DM.info.get(c.card_id) })).filter(e => e.card);
  entries.sort((a, b) => kindOrder[dmKind(a.card.type)] - kindOrder[dmKind(b.card.type)] ||
    (b.card.level || 0) - (a.card.level || 0) || a.card.name.localeCompare(b.card.name));
  if (!entries.length) {
    grid.innerHTML = `<div class="dm-empty">${DM.zone === 'main' ? 'Click or drag cards from your collection to build your Main Deck (40–60 cards).' : DM.zone === 'extra' ? 'Fusion / Synchro / Xyz / Link monsters go here (max 15).' : 'Optional Side Deck (max 15). Shift+Click a card to add it here.'}</div>`;
  } else {
    grid.innerHTML = entries.map(e => dmTile(e.card, { zone: e.zone, badge: `<button class="dm-zoom" title="Zoom" data-zoom="${e.card.id}">🔍</button>` })).join('');
    grid.querySelectorAll('.dm-zoom').forEach(b => {
      b.onclick = (e) => { e.stopPropagation(); const c = DM.info.get(parseInt(b.dataset.zoom, 10)); if (c) { hideDuelCardPreview(); openCardModal(c); } };
    });
  }
  dmRenderStats();
}

function dmRenderStats() {
  const main = DM.cards.filter(c => c.zone === 'main').map(c => DM.info.get(c.card_id)).filter(Boolean);
  const mon = main.filter(c => dmKind(c.type) === 'monster');
  const sp = main.filter(c => dmKind(c.type) === 'spell').length;
  const tr = main.filter(c => dmKind(c.type) === 'trap').length;
  const avgLv = mon.length ? (mon.reduce((a, c) => a + (c.level || 0), 0) / mon.length).toFixed(1) : '–';
  const avgAtk = mon.length ? Math.round(mon.reduce((a, c) => a + (c.atk || 0), 0) / mon.length) : '–';
  dmEl('dmChips').innerHTML = `
    <span class="dm-chip mon">🐉 ${mon.length} Monsters</span>
    <span class="dm-chip spl">✨ ${sp} Spells</span>
    <span class="dm-chip trp">🟣 ${tr} Traps</span>
    <span class="dm-chip">Avg Lv ${avgLv}</span>
    <span class="dm-chip">Avg ATK ${avgAtk}</span>`;
  const curve = new Array(8).fill(0); // 1..7+
  mon.forEach(c => { const lv = Math.max(1, Math.min(8, c.level || 1)); curve[lv - 1]++; });
  const peak = Math.max(1, ...curve);
  dmEl('dmCurve').innerHTML = curve.map((n, i) => `<div class="dm-bar" title="Level ${i + 1}${i === 7 ? '+' : ''}: ${n}"><i style="height:${Math.round((n / peak) * 100)}%"></i><b>${n || ''}</b><span>${i + 1}${i === 7 ? '+' : ''}</span></div>`).join('');
  const { errors, warns } = dmValidate();
  const ok = !errors.length;
  dmEl('dmIssues').innerHTML = ok
    ? `<div class="dm-ok">✅ Deck is valid and ready for duels.</div>${warns.map(w => `<div class="dm-warn">⚠️ ${escapeHtml(w)}</div>`).join('')}`
    : errors.slice(0, 4).map(er => `<div class="dm-err">⛔ ${escapeHtml(er)}</div>`).join('') + (errors.length > 4 ? `<div class="dm-err">…and ${errors.length - 4} more</div>` : '');
  dmEl('dmSave').disabled = !ok;
  dmEl('dmSaveActive').disabled = !ok;
}

// ---------- Global hooks ----------
window.DeckMgr = {
  open: dmOpen,
  reset() {
    DM.open = false; DM.dirty = false; DM.cards = []; DM.decks = []; DM.owned = new Map(); DM.info = new Map();
    ownedVaultCache = []; editingDeckCards = [];
    dmEl('dmWindow')?.classList.add('hidden');
    document.body.classList.remove('dm-lock');
  },
};
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && DM.open && document.getElementById('cardModal')?.classList.contains('hidden') !== false) dmRequestClose();
});
document.getElementById('openManagerBtn')?.addEventListener('click', () => dmOpen());
document.getElementById('openManagerFromVaultBtn')?.addEventListener('click', () => dmOpen());
async function openStarterDeckPicker(autoOnboarding = false) {
  const modal = document.getElementById('starterDeckModal');
  const grid = document.getElementById('starterDecksGrid');
  const sub = document.getElementById('starterModalSub');
  if (!modal || !grid) return;

  try {
    const { starter_decks, can_claim } = await api('/cards/starter-decks');
    if (autoOnboarding && !can_claim) return;

    if (sub) {
      sub.textContent = can_claim
        ? 'Select one of the 4 iconic 2002–2003 Yu-Gi-Oh! retail Starter Decks. All 40 cards are added to your Vault and equipped to Deck Slot 1!'
        : 'You have already claimed your free Starter Deck. Here are the 4 classic retail Starter Deck sets for reference:';
    }

    grid.innerHTML = '';
    (starter_decks || []).forEach(sd => {
      const card = document.createElement('div');
      card.className = `starter-deck-card theme-${sd.theme || 'gold'}`;
      const hlHtml = (sd.highlights || []).map(h => `<span class="sd-chip">${escapeHtml(h)}</span>`).join('');
      card.innerHTML = `
        <div class="sd-top">
          <img class="sd-ace-img" src="${escapeHtml(sd.ace_image_url || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(sd.ace_card)}" />
          <div class="sd-meta">
            <div class="row-between" style="gap:6px;">
              <span class="pve-pill hot">${escapeHtml(sd.code)} • ${sd.release_year}</span>
              <span class="pve-pill">${escapeHtml(sd.strategy)}</span>
            </div>
            <h3 class="cinzel sd-title">${escapeHtml(sd.name)}</h3>
            <div class="muted" style="font-size:0.75rem;">Duelist: <strong style="color:#fff;">${escapeHtml(sd.duelist)}</strong></div>
            <div class="muted" style="font-size:0.74rem;margin-top:2px;">Ace: <strong style="color:var(--gold-bright);">${escapeHtml(sd.ace_card)}</strong></div>
          </div>
        </div>
        <p class="sd-desc">${escapeHtml(sd.description)}</p>
        <div class="sd-highlights">${hlHtml}</div>
        <button class="btn-gold full sd-claim-btn" ${can_claim ? '' : 'disabled'}>
          ${can_claim ? `⚔️ CLAIM ${escapeHtml(sd.code)} (40 CARDS)` : '✓ STARTER ALREADY CLAIMED'}
        </button>
      `;
      const btn = card.querySelector('.sd-claim-btn');
      if (btn && can_claim) {
        btn.onclick = async () => {
          btn.disabled = true;
          btn.textContent = 'Claiming 40 Cards...';
          try {
            const { deck } = await api('/cards/starter-deck', 'POST', { code: sd.code });
            playSFX('victory');
            modal.classList.add('hidden');
            toast(`🎁 Claimed "${deck.name}" (40 authentic cards equipped to Slot 1)!`);
            refreshHUD();
            loadDecks();
          } catch (e) {
            playSFX('error');
            toast(e.message);
            btn.disabled = false;
            btn.textContent = `⚔️ CLAIM ${sd.code} (40 CARDS)`;
          }
        };
      }
      grid.appendChild(card);
    });

    modal.classList.remove('hidden');
  } catch (e) {
    if (!autoOnboarding) toast(e.message);
  }
}

window.openStarterDeckPicker = openStarterDeckPicker;
document.getElementById('closeStarterModalBtn')?.addEventListener('click', () => {
  document.getElementById('starterDeckModal')?.classList.add('hidden');
});
document.getElementById('claimStarterDeckBtn')?.addEventListener('click', () => openStarterDeckPicker(false));
