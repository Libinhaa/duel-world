const API = '/api/v1';
let token = localStorage.getItem('dw_token') || '';
let authMode = 'register';
let activeZoneId = 1;

function getFingerprint() {
  let fp = localStorage.getItem('dw_fp');
  if (!fp) {
    fp = 'web-' + Math.random().toString(36).slice(2, 12);
    localStorage.setItem('dw_fp', fp);
  }
  return fp;
}

async function api(path, method = 'GET', body = null) {
  const headers = {
    'Accept': 'application/json',
    'X-Device-Fingerprint': getFingerprint(),
  };
  if (token) headers['Authorization'] = 'Bearer ' + token;
  if (body !== null) headers['Content-Type'] = 'application/json';
  const res = await fetch(API + path, {
    method, headers, body: body !== null ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function toast(msg) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.classList.remove('hidden');
  clearTimeout(window._toastTimer);
  window._toastTimer = setTimeout(() => el.classList.add('hidden'), 3200);
  pushActivity(msg);
}

const activityFeed = [];
function pushActivity(msg) {
  activityFeed.unshift({ msg, time: new Date().toLocaleTimeString() });
  if (activityFeed.length > 20) activityFeed.pop();
  const list = document.getElementById('activityList');
  if (list) {
    list.innerHTML = activityFeed.map(a =>
      `<div class="list-item" style="padding:8px 10px;font-size:0.8rem;"><span>${a.msg}</span><small class="muted">${a.time}</small></div>`
    ).join('');
  }
  const dot = document.getElementById('hudBellDot');
  if (dot) dot.classList.remove('hidden');
}

document.getElementById('hudBellBtn').onclick = () => {
  document.getElementById('activityDrawer').classList.toggle('hidden');
  document.getElementById('hudBellDot').classList.add('hidden');
};
document.getElementById('clearActivityBtn').onclick = () => {
  activityFeed.length = 0;
  document.getElementById('activityList').innerHTML = '<div class="muted">No recent activity.</div>';
};
document.getElementById('hudRefreshBtn').onclick = () => { refreshHUD(); toast('HUD synced!'); };
document.getElementById('hudQuickRefillBtn').onclick = async () => {
  try { const r = await api('/store/spend', 'POST', { item_code: 'stamina_refill' }); toast(`Stamina refilled! (${r.soul_crystals} SC left)`); refreshHUD(); }
  catch (e) { toast(e.message); }
};

function switchTab(tabName) {
  document.querySelectorAll('.nav-btn').forEach(b => b.classList.toggle('active', b.dataset.tab === tabName));
  document.querySelectorAll('.tab-panel').forEach(p => p.classList.toggle('active', p.id === 'tab-' + tabName));
  if (tabName === 'collection') loadMyCards();
  if (tabName === 'decks') loadDecks();
  if (tabName === 'cards') loadCards();
  if (tabName === 'pvp') { loadRank(); loadLeaderboard(); }
  if (tabName === 'guilds') loadGuilds();
  if (tabName === 'market') { loadDPMarket(); loadRMT(); loadTrades(); }
  if (tabName === 'store') loadStore();
}

document.getElementById('dockDeckBtn').onclick = () => switchTab('decks');
document.getElementById('dockCardsBtn').onclick = () => switchTab('collection');
document.getElementById('dockQuestsBtn').onclick = () => switchTab('farm');
document.getElementById('dockCollectBtn').onclick = () => document.getElementById('collectFarmBtn').click();

// Auth UI
document.querySelectorAll('[data-auth]').forEach(btn => {
  btn.onclick = () => {
    authMode = btn.dataset.auth;
    document.querySelectorAll('[data-auth]').forEach(b => b.classList.toggle('active', b === btn));
    document.getElementById('usernameRow').classList.toggle('hidden', authMode === 'login');
    document.getElementById('altRow').classList.toggle('hidden', authMode === 'login');
    document.getElementById('authSubmitBtn').textContent = authMode === 'login' ? 'Sign In' : 'Create Account';
  };
});

document.getElementById('authForm').onsubmit = async (e) => {
  e.preventDefault();
  const errEl = document.getElementById('authError');
  errEl.textContent = '';
  try {
    const email = document.getElementById('authEmail').value.trim();
    const password = document.getElementById('authPassword').value;
    let res;
    if (authMode === 'register') {
      const username = document.getElementById('authUsername').value.trim() || ('Duelist_' + Math.floor(Math.random() * 9000 + 1000));
      const is_alt = document.getElementById('authIsAlt').checked;
      res = await api('/auth/register', 'POST', { username, email, password, is_alt });
    } else {
      res = await api('/auth/login', 'POST', { email, password });
    }
    token = res.token;
    localStorage.setItem('dw_token', token);
    enterApp();
  } catch (err) {
    errEl.textContent = err.message;
  }
};

document.getElementById('logoutBtn').onclick = () => {
  token = '';
  localStorage.removeItem('dw_token');
  document.getElementById('appSection').classList.add('hidden');
  document.getElementById('hud').classList.add('hidden');
  document.getElementById('hudResourceBar').classList.add('hidden');
  document.getElementById('statusDock').classList.add('hidden');
  document.getElementById('authSection').classList.remove('hidden');
};

// Navigation Tabs
document.querySelectorAll('.nav-btn').forEach(btn => {
  btn.onclick = () => switchTab(btn.dataset.tab);
});

const rankIcons = {
  'Rookie': '🛡️', 'Bronze': '🥉', 'Silver': '🥈', 'Gold': '🥇',
  'Platinum': '💠', 'Diamond': '💎', 'King of Games': '👑',
};
let hudFarmStart = null;
let hudFarmSpeed = 1.0;
let hudFarmCapHrs = 12;

function tickFarmDock() {
  if (!hudFarmStart) {
    document.getElementById('dockFarmTimer').textContent = '00:00:00';
    document.getElementById('dockFarmEst').textContent = '';
    return;
  }
  const sec = Math.max(0, Math.floor((Date.now() - hudFarmStart.getTime()) / 1000));
  const capSec = hudFarmCapHrs * 3600;
  const clamped = Math.min(sec, capSec);
  const hh = String(Math.floor(clamped / 3600)).padStart(2, '0');
  const mm = String(Math.floor((clamped % 3600) / 60)).padStart(2, '0');
  const ss = String(clamped % 60).padStart(2, '0');
  document.getElementById('dockFarmTimer').textContent = `${hh}:${mm}:${ss}`;
  const estDP = Math.floor((clamped / 3600) * hudFarmSpeed * 500);
  document.getElementById('dockFarmEst').textContent = `~+${estDP.toLocaleString()} DP`;
}
setInterval(tickFarmDock, 1000);

async function refreshHUD() {
  try {
    const h = await api('/me/hud');
    document.getElementById('hudLevelBadge').textContent = h.duelist_level;
    document.getElementById('hudUser').textContent = h.username;
    document.getElementById('hudDuelistId').textContent = `#${h.duelist_id}`;

    const gChip = document.getElementById('hudGuildChip');
    if (h.guild_tag) { gChip.textContent = `[${h.guild_tag}]`; gChip.classList.remove('hidden'); }
    else { gChip.classList.add('hidden'); }

    const xpPct = Math.min(100, Math.round((h.duelist_xp / Math.max(1, h.xp_to_next_level)) * 100));
    document.getElementById('hudXPBar').style.width = `${xpPct}%`;
    document.getElementById('hudXPText').textContent = `${h.duelist_xp}/${h.xp_to_next_level} XP`;

    document.getElementById('hudRankIcon').textContent = rankIcons[h.rank_tier] || '🛡️';
    document.getElementById('hudRank').textContent = `${h.rank_tier} ${h.rank_division ? 'Div ' + h.rank_division : ''}`;
    document.getElementById('hudRP').textContent = `${h.rank_points} RP • ${h.total_wins}W/${h.total_losses}L`;

    document.getElementById('hudStaminaText').textContent = `${h.stamina_current}/${h.stamina_max}`;
    document.getElementById('hudStaminaBar').style.width = `${Math.min(100, (h.stamina_current / Math.max(1, h.stamina_max)) * 100)}%`;

    document.getElementById('hudDP').textContent = h.duel_points.toLocaleString();
    document.getElementById('hudSC').textContent = h.soul_crystals.toLocaleString();
    document.getElementById('hudDust').textContent = h.card_dust.toLocaleString();
    document.getElementById('hudFrags').textContent = h.card_fragments.toLocaleString();
    document.getElementById('hudEssence').textContent = h.shadow_essence.toLocaleString();
    document.getElementById('hudUSD').textContent = `$${(h.rmt_usd_cents / 100).toFixed(2)}`;
    document.getElementById('hudPassTier').textContent = (h.duel_pass_tier || 'free').toUpperCase();

    // Bottom Live Dock
    if (h.active_farm_zone && h.farm_last_collected) {
      document.getElementById('dockFarmText').textContent = `🌾 ${h.active_farm_zone} (${h.active_farm_speed.toFixed(1)}x)`;
      hudFarmStart = new Date(h.farm_last_collected);
      hudFarmSpeed = h.active_farm_speed || 1.0;
      hudFarmCapHrs = h.farm_offline_cap_hours || 12;
      tickFarmDock();
    } else {
      document.getElementById('dockFarmText').textContent = '🌾 Idle Farm: Inactive';
      hudFarmStart = null;
      tickFarmDock();
    }
    document.getElementById('dockDeckName').textContent = h.active_deck_name ? `${h.active_deck_name} (${h.active_deck_strategy})` : 'No Active Deck';
    document.getElementById('dockCardsCount').textContent = h.total_cards_owned;
    document.getElementById('dockQuestsCount').textContent = h.quests_ready_count;
  } catch (e) {
    console.warn('HUD refresh failed:', e);
  }
}

async function enterApp() {
  document.getElementById('authSection').classList.add('hidden');
  document.getElementById('appSection').classList.remove('hidden');
  document.getElementById('hud').classList.remove('hidden');
  document.getElementById('hudResourceBar').classList.remove('hidden');
  document.getElementById('statusDock').classList.remove('hidden');
  await refreshHUD();
  await loadZones();
  await loadFarmStatus();
  await loadDailyQuests();
}

async function loadDailyQuests() {
  try {
    const { quests } = await api('/quests/daily');
    const box = document.getElementById('dailyQuestsList');
    box.innerHTML = '';
    (quests || []).forEach(q => {
      const div = document.createElement('div');
      div.className = 'list-item';
      const ready = !q.completed && q.progress >= q.target;
      div.innerHTML = `
        <div>
          <strong>${q.title}</strong> (${q.progress}/${q.target})
          <div class="muted">Reward: +${q.reward_dp} DP • +${q.reward_sc} SC</div>
        </div>
        ${q.completed ? '<span style="color:var(--green);font-weight:700;">✅ Claimed</span>' :
          ready ? '<button class="btn sm gold claim-q">Claim</button>' :
          '<span class="muted">In Progress</span>'}
      `;
      const btn = div.querySelector('.claim-q');
      if (btn) btn.onclick = async () => {
        try { await api(`/quests/${q.id}/claim`, 'POST', {}); toast(`Quest claimed! +${q.reward_dp} DP, +${q.reward_sc} SC`); refreshHUD(); loadDailyQuests(); }
        catch (e) { toast(e.message); }
      };
      box.appendChild(div);
    });
  } catch (e) { console.warn('Quests:', e); }
}
document.getElementById('refreshQuestsBtn').onclick = loadDailyQuests;

// 1. FARM & PVE
async function loadZones() {
  const { zones } = await api('/zones');
  const box = document.getElementById('zonesList');
  box.innerHTML = '';
  zones.forEach(z => {
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div>
        <strong>Tier ${z.tier} — ${z.name}</strong>
        <div class="muted">${z.story_arc} • Speed ${z.base_speed}x • Drops ${z.drop_pool_min_rarity}+ • Unlock Lv.${z.unlock_level}</div>
      </div>
      <button class="btn sm primary">Farm Here</button>
    `;
    div.querySelector('button').onclick = async () => {
      try {
        await api('/farm/start', 'POST', { zone_id: z.id, subzone_id: (z.id - 1) * 3 + 1 });
        activeZoneId = z.id;
        toast(`Started farming in ${z.name}!`);
        loadFarmStatus();
      } catch (e) { toast(e.message); }
    };
    box.appendChild(div);
  });
}

async function loadFarmStatus() {
  const st = await api('/farm/status');
  const box = document.getElementById('farmStatusBox');
  if (!st.active) {
    box.textContent = 'No active farm session. Pick a zone on the left to start!';
    return;
  }
  activeZoneId = st.session.zone_id;
  box.innerHTML = `
    <strong>Active Zone #${st.session.zone_id}</strong> • Speed Multiplier: <strong>${st.session.speed_multiplier}x</strong><br/>
    Offline Cap: <strong>${st.session.offline_cap_hours}h</strong> • Last Collected: ${new Date(st.session.last_collected).toLocaleTimeString()}
    <div class="farm-bar-track"><div class="farm-bar-fill"></div></div>
  `;
}

document.getElementById('collectFarmBtn').onclick = async () => {
  try {
    const { reward } = await api('/farm/collect', 'POST', {});
    toast(`Collected +${reward.duel_points} DP, +${reward.card_dust} Dust (${reward.hours_elapsed}h)`);
    refreshHUD(); loadFarmStatus();
  } catch (e) { toast(e.message); }
};

function updateLPBars(pLP, oLP, oppName) {
  if (oppName) document.getElementById('oppNameVal').textContent = oppName.toUpperCase();
  document.getElementById('playerLPVal').textContent = `${pLP} LP`;
  document.getElementById('oppLPVal').textContent = `${oLP} LP`;
  document.getElementById('playerLPBar').style.width = `${Math.max(0, Math.min(100, (pLP / 8000) * 100))}%`;
  document.getElementById('oppLPBar').style.width = `${Math.max(0, Math.min(100, (oLP / 8000) * 100))}%`;
}

document.getElementById('startPvEDuelBtn').onclick = async () => {
  try {
    const { duel } = await api('/duels/pve', 'POST', { zone_id: activeZoneId, subzone_id: (activeZoneId - 1) * 3 + 1 });
    const logEl = document.getElementById('duelLog');
    updateLPBars(8000, 8000, duel.opponent_name);
    logEl.textContent = `⚔️ Auto-Duel started vs ${duel.opponent_name}...\n`;

    let curP = 8000, curO = 8000;
    for (const ev of (duel.events || [])) {
      await new Promise(r => setTimeout(r, 140));
      if (ev.actor === 'player') curO = Math.max(0, curO - (ev.damage || 0));
      else curP = Math.max(0, curP - (ev.damage || 0));
      updateLPBars(curP, curO);
      logEl.textContent += `[T${ev.turn}] ${ev.details}\n`;
      logEl.scrollTop = logEl.scrollHeight;
    }

    updateLPBars(duel.player_lp_left, duel.opponent_lp_left, duel.opponent_name);
    logEl.textContent += `\n=== ${duel.player_won ? '🏆 VICTORY' : '💀 DEFEAT'} (${duel.turns_played} turns) ===\nRewards: +${duel.dp_awarded} DP | +${duel.xp_awarded} XP (Duelist Lv.${duel.new_duelist_level})\n`;
    logEl.scrollTop = logEl.scrollHeight;
    refreshHUD();
    loadDailyQuests();
  } catch (e) { toast(e.message); }
};

// Card Zoom Modal
function openCardModal(c) {
  document.getElementById('modalCardImg').src = c.image_url || c.image_url_small || '';
  document.getElementById('modalCardName').textContent = c.name || 'Card';
  document.getElementById('modalCardMeta').textContent = [c.type, c.attribute, c.race, c.archetype].filter(Boolean).join(' • ');
  document.getElementById('modalCardStats').textContent = c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}${c.level ? ' • Level ' + c.level : ''}` : '';
  document.getElementById('modalCardDesc').textContent = c.desc || 'No description available.';
  document.getElementById('cardModal').classList.remove('hidden');
}
document.getElementById('closeModalBtn').onclick = () => document.getElementById('cardModal').classList.add('hidden');
document.getElementById('cardModal').onclick = (e) => { if (e.target.id === 'cardModal') e.target.classList.add('hidden'); };

// 1B. COLLECTION & BOOSTER PACKS
async function openPack(currency) {
  try {
    const archetype = document.getElementById('packArchetype').value.trim();
    const { cards } = await api('/cards/open-pack', 'POST', { currency, archetype });
    const grid = document.getElementById('packResultsGrid');
    grid.innerHTML = '';
    (cards || []).forEach((c, idx) => {
      const el = document.createElement('div');
      el.className = 'ygo-card pack-reveal';
      el.style.animationDelay = `${idx * 110}ms`;
      el.innerHTML = `
        <img src="${c.image_url_small || ''}" alt="${c.name}" />
        <div class="name">${c.name}</div>
        <div class="meta">${c.type}</div>
        <div class="stats">${c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}` : c.race || ''}</div>
      `;
      el.onclick = () => openCardModal(c);
      grid.appendChild(el);
    });
    toast(`Pulled ${cards.length} cards into your collection!`);
    refreshHUD();
    loadMyCards();
  } catch (e) { toast(e.message); }
}
document.getElementById('openPackDPBtn').onclick = () => openPack('dp');
document.getElementById('openPackSCBtn').onclick = () => openPack('sc');

async function loadMyCards() {
  const { data } = await api('/me/cards');
  const grid = document.getElementById('myCardsGrid');
  grid.innerHTML = '';
  if (!data || !data.length) {
    grid.innerHTML = '<div class="muted">No cards in your collection yet — open a Booster Pack above!</div>';
    return;
  }
  data.forEach(pc => {
    const c = pc.card || {};
    const el = document.createElement('div');
    el.className = 'ygo-card';
    el.innerHTML = `
      <img src="${c.image_url_small || ''}" alt="${c.name}" loading="lazy" />
      <div class="name">${c.name} <span style="color:var(--gold)">x${pc.quantity}</span></div>
      <div class="meta">${c.type || ''}${c.archetype ? ' • ' + c.archetype : ''}</div>
      <div class="btn-row" style="margin-top:auto;">
        <button class="btn sm ghost disenchant-btn">+25 Dust</button>
        <button class="btn sm gold rmt-btn">List $5</button>
      </div>
    `;
    el.querySelector('.disenchant-btn').onclick = async () => {
      try { await api('/cards/disenchant', 'POST', { card_id: pc.card_id, quantity: 1 }); toast('Disenchanted for +25 Card Dust!'); refreshHUD(); loadMyCards(); }
      catch (e) { toast(e.message); }
    };
    el.querySelector('.rmt-btn').onclick = async () => {
      try { await api('/rmt/listings', 'POST', { card_id: pc.card_id, quantity: 1, price_usd_cents: 500 }); toast(`Listed ${c.name} on Official RMT for $5.00!`); loadMyCards(); }
      catch (e) { toast(e.message); }
    };
    grid.appendChild(el);
  });
}
document.getElementById('refreshCollectionBtn').onclick = loadMyCards;

// 2. CARDS
async function loadCards() {
  const arch = encodeURIComponent(document.getElementById('cardArchetype').value.trim());
  const attr = encodeURIComponent(document.getElementById('cardAttribute').value);
  const { data } = await api(`/cards?limit=24&archetype=${arch}&attribute=${attr}`);
  const grid = document.getElementById('cardsGrid');
  grid.innerHTML = '';
  (data || []).forEach(c => {
    const el = document.createElement('div');
    el.className = 'ygo-card';
    el.innerHTML = `
      <img src="${c.image_url_small || ''}" alt="${c.name}" loading="lazy" />
      <div class="name">${c.name}</div>
      <div class="meta">${c.type}${c.archetype ? ' • ' + c.archetype : ''}</div>
      <div class="stats">${c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}` : c.race || ''}</div>
      <button class="btn sm primary craft-btn" style="margin-top:auto;">Craft (100 Dust)</button>
    `;
    el.querySelector('.craft-btn').onclick = async (e) => {
      e.stopPropagation();
      try { await api('/cards/craft', 'POST', { card_id: c.id }); toast(`Crafted ${c.name}!`); refreshHUD(); }
      catch (err) { toast(err.message); }
    };
    el.onclick = () => openCardModal(c);
    grid.appendChild(el);
  });
}
document.getElementById('searchCardsBtn').onclick = loadCards;

// 3. PVP & KOG
async function loadRank() {
  const r = await api('/pvp/rank');
  document.getElementById('pvpRankBox').innerHTML = `
    <strong>${r.rank_tier} (Div ${r.rank_division})</strong> — <strong>${r.rank_points} RP</strong><br/>
    Peak: ${r.peak_rank_tier} • Record: ${r.total_wins}W / ${r.total_losses}L
  `;
}

async function loadLeaderboard() {
  const { leaderboard } = await api('/pvp/leaderboard?limit=20');
  const box = document.getElementById('leaderboardList');
  box.innerHTML = (leaderboard || []).map(e => `
    <div class="list-item">
      <span><strong>#${e.position}</strong> ${e.username}</span>
      <span>${e.rank_tier} • <strong>${e.rank_points} RP</strong></span>
    </div>
  `).join('') || '<div class="muted">No ranked duelists yet.</div>';
}

document.getElementById('playPvPBtn').onclick = async () => {
  try {
    const { match } = await api('/pvp/match', 'POST', {});
    document.getElementById('pvpLastMatch').textContent =
      `${match.player_won ? '🏆 VICTORY' : '💀 DEFEAT'} vs ${match.opponent_name} (${match.turns_played} turns)\n` +
      `LP: You ${match.player_lp_left} vs ${match.opponent_lp_left}\n` +
      `Rank Points: ${match.rank_points_delta >= 0 ? '+' : ''}${match.rank_points_delta} → ${match.new_rank_points} RP (${match.new_rank_tier})\n` +
      `Reward: +${match.dp_awarded} DP`;
    refreshHUD(); loadRank(); loadLeaderboard();
  } catch (e) { toast(e.message); }
};
document.getElementById('refreshLeaderboardBtn').onclick = loadLeaderboard;

// 4. GUILDS
async function loadGuilds() {
  try {
    const { guild } = await api('/guilds/me');
    document.getElementById('myGuildBox').innerHTML = `
      <strong>${guild.name} [${guild.tag}]</strong><br/>
      Members: ${guild.member_count}/${guild.max_members} • Rank Points: <strong>${guild.guild_rank_points}</strong> • Vault: <strong>${guild.vault_dp} DP</strong>
    `;
  } catch {
    document.getElementById('myGuildBox').textContent = 'Not in a guild yet. Create one below or join from the right!';
  }

  const { guilds } = await api('/guilds?limit=20');
  const box = document.getElementById('guildsList');
  box.innerHTML = '';
  (guilds || []).forEach(g => {
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div><strong>${g.name} [${g.tag}]</strong><div class="muted">${g.member_count}/${g.max_members} members • ${g.guild_rank_points} pts • Vault ${g.vault_dp} DP</div></div>
      <button class="btn sm primary">Join</button>
    `;
    div.querySelector('button').onclick = async () => {
      try { await api(`/guilds/${g.id}/join`, 'POST', {}); toast(`Joined ${g.name}!`); loadGuilds(); }
      catch (e) { toast(e.message); }
    };
    box.appendChild(div);
  });
}

document.getElementById('createGuildBtn').onclick = async () => {
  try {
    await api('/guilds', 'POST', {
      name: document.getElementById('guildName').value.trim(),
      tag: document.getElementById('guildTag').value.trim(),
    });
    toast('Guild created!');
    loadGuilds();
  } catch (e) { toast(e.message); }
};
document.getElementById('donateVaultBtn').onclick = async () => {
  try { await api('/guilds/vault/donate', 'POST', { amount_dp: 50 }); toast('Donated 50 DP to Guild Vault!'); refreshHUD(); loadGuilds(); }
  catch (e) { toast(e.message); }
};
document.getElementById('warBattleBtn').onclick = async () => {
  try {
    const { war_battle } = await api('/guilds/war/battle', 'POST', {});
    toast(`Guild War ${war_battle.won ? 'Victory' : 'Defeat'}! +${war_battle.points_earned} pts, +${war_battle.vault_bonus_dp} Vault DP`);
    loadGuilds();
  } catch (e) { toast(e.message); }
};
document.getElementById('refreshGuildsBtn').onclick = loadGuilds;

// 5. MARKET & RMT
async function loadDPMarket() {
  const { listings } = await api('/market?limit=20');
  document.getElementById('dpMarketList').innerHTML = (listings || []).map(l => `
    <div class="list-item">
      <div><strong>${l.card_name}</strong> x${l.quantity}<div class="muted">Seller: ${l.seller_name}</div></div>
      <strong>${l.price_dp} DP</strong>
    </div>
  `).join('') || '<div class="muted">No active DP listings yet.</div>';
}

async function loadRMT() {
  const [w, { listings }] = await Promise.all([api('/rmt/wallet'), api('/rmt/listings?limit=20')]);
  document.getElementById('rmtWalletBox').innerHTML = `
    Available USD: <strong>$${(w.available_usd_cents/100).toFixed(2)}</strong> • Monthly Sales: $${(w.monthly_sales_usd_cents/100).toFixed(2)}<br/>
    KYC Verified: <strong>${w.kyc_verified ? '✅ Yes' : '❌ No (required > $500/mo)'}</strong>
  `;
  const box = document.getElementById('rmtMarketList');
  box.innerHTML = '';
  (listings || []).forEach(l => {
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div><strong>${l.card_name}</strong> x${l.quantity}<div class="muted">Seller: ${l.seller_name}</div></div>
      <button class="btn sm gold">Buy $${(l.price_usd_cents/100).toFixed(2)}</button>
    `;
    div.querySelector('button').onclick = async () => {
      try { await api(`/rmt/listings/${l.id}/buy`, 'POST', {}); toast('RMT Purchase Complete!'); refreshHUD(); loadRMT(); }
      catch (e) { toast(e.message); }
    };
    box.appendChild(div);
  });
  if (!listings || !listings.length) box.innerHTML = '<div class="muted">No active RMT USD listings yet.</div>';
}
document.getElementById('refreshMarketBtn').onclick = loadDPMarket;
document.getElementById('refreshRMTBtn').onclick = loadRMT;
document.getElementById('verifyKYCBtn').onclick = async () => {
  await api('/rmt/kyc/verify', 'POST', {}); toast('KYC Verified!'); loadRMT();
};
document.getElementById('requestPayoutBtn').onclick = async () => {
  try { await api('/rmt/payout', 'POST', { amount_usd_cents: 1000 }); toast('Payout of $10.00 requested!'); refreshHUD(); loadRMT(); }
  catch (e) { toast(e.message); }
};

// 6. STORE & DUEL PASS
async function loadStore() {
  const [cat, pass] = await Promise.all([api('/store/catalog'), api('/pass/status')]);
  document.getElementById('duelPassBox').innerHTML = `
    Season ${pass.season} • Active Tier: <strong>${pass.tier.toUpperCase()}</strong> • Pass Level: ${pass.tier_reached}
  `;
  const box = document.getElementById('storeItemsList');
  box.innerHTML = '';
  cat.pay_to_fast_items.forEach(item => {
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div><strong>${item.name}</strong><div class="muted">${item.description}</div></div>
      <button class="btn sm primary">${item.cost_sc} SC</button>
    `;
    div.querySelector('button').onclick = async () => {
      try { const r = await api('/store/spend', 'POST', { item_code: item.code }); toast(`Used ${item.name}! (${r.soul_crystals} SC left)`); refreshHUD(); }
      catch (e) { toast(e.message); }
    };
    box.appendChild(div);
  });
}

document.getElementById('dailyBonusBtn').onclick = async () => {
  try { const r = await api('/store/daily-bonus', 'POST', {}); toast(`Claimed +${r.claimed_sc} Soul Crystals!`); refreshHUD(); }
  catch (e) { toast(e.message); }
};
document.getElementById('subGoldPassBtn').onclick = async () => {
  try { await api('/pass/subscribe', 'POST', { tier: 'gold' }); toast('Gold Duel Pass Activated (+500 SC)!'); refreshHUD(); loadStore(); }
  catch (e) { toast(e.message); }
};
document.getElementById('subShadowPassBtn').onclick = async () => {
  try { await api('/pass/subscribe', 'POST', { tier: 'shadow' }); toast('Shadow Duel Pass Activated (+1000 SC)!'); refreshHUD(); loadStore(); }
  catch (e) { toast(e.message); }
};

// 1C. DECK BUILDER
let editingDeckCards = [];

async function loadDecks() {
  const { decks } = await api('/me/decks');
  const box = document.getElementById('savedDecksList');
  box.innerHTML = '';
  if (!decks || !decks.length) {
    box.innerHTML = '<div class="muted">No saved decks yet — click "Claim Free 40-Card Starter Deck" above!</div>';
    return;
  }
  decks.forEach(d => {
    const total = (d.cards || []).reduce((acc, c) => acc + c.quantity, 0);
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div>
        <strong>Slot ${d.slot}: ${d.name}</strong> ${d.is_active ? '<span style="color:var(--green)">[ACTIVE]</span>' : ''}
        <div class="muted">Strategy: ${d.strategy} • ${total} cards</div>
      </div>
      <button class="btn sm primary">Edit</button>
    `;
    div.querySelector('button').onclick = () => {
      document.getElementById('deckNameInput').value = d.name;
      document.getElementById('deckSlotSelect').value = String(d.slot);
      document.getElementById('deckStrategySelect').value = d.strategy;
      editingDeckCards = (d.cards || []).map(c => ({
        card_id: c.card_id, zone: c.zone, quantity: c.quantity, name: c.card?.name || `#${c.card_id}`
      }));
      renderDeckEditor();
    };
    box.appendChild(div);
  });
}

function renderDeckEditor() {
  const mainCount = editingDeckCards.filter(c => c.zone === 'main').reduce((a, b) => a + b.quantity, 0);
  document.getElementById('deckCounterBox').innerHTML =
    `Main Deck: <strong>${mainCount}</strong> / 40–60 cards (${mainCount >= 40 && mainCount <= 60 ? '✅ Valid' : '⚠️ Need 40–60'})`;
  document.getElementById('deckCardsList').innerHTML = editingDeckCards.map(c => `
    <div class="list-item"><span>${c.name} <small class="muted">(${c.zone})</small></span><strong>x${c.quantity}</strong></div>
  `).join('') || '<div class="muted">No cards in editor.</div>';
}

document.getElementById('claimStarterDeckBtn').onclick = async () => {
  try {
    const { deck } = await api('/cards/starter-deck', 'POST', {});
    toast(`Claimed "${deck.name}" (40 real cards added & set active)!`);
    loadDecks();
  } catch (e) { toast(e.message); }
};

document.getElementById('saveDeckBtn').onclick = async () => {
  try {
    await api('/me/decks', 'POST', {
      name: document.getElementById('deckNameInput').value.trim(),
      slot: parseInt(document.getElementById('deckSlotSelect').value, 10),
      strategy: document.getElementById('deckStrategySelect').value,
      is_active: true,
      cards: editingDeckCards.map((c, idx) => ({ card_id: c.card_id, zone: c.zone, quantity: c.quantity, position: idx + 1 })),
    });
    toast('Active deck saved!');
    loadDecks();
  } catch (e) { toast(e.message); }
};

// DIRECT PLAYER TRADES
async function loadTrades() {
  const { trades } = await api('/trades');
  const box = document.getElementById('tradesList');
  box.innerHTML = '';
  if (!trades || !trades.length) {
    box.innerHTML = '<div class="muted">No active or recent trades.</div>';
    return;
  }
  trades.forEach(t => {
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div><strong>Trade ${t.id.slice(0,8)}</strong> — Status: <strong>${t.status}</strong><div class="muted">Tax: ${t.tax_dp} DP</div></div>
      <div class="btn-row">
        ${t.status !== 'completed' && t.status !== 'cancelled' ? '<button class="btn sm primary confirm-t">Confirm</button><button class="btn sm ghost cancel-t">Cancel</button>' : ''}
      </div>
    `;
    const cBtn = div.querySelector('.confirm-t');
    if (cBtn) cBtn.onclick = async () => {
      try { await api(`/trades/${t.id}/confirm`, 'PUT', {}); toast('Trade confirmed!'); refreshHUD(); loadTrades(); }
      catch (e) { toast(e.message); }
    };
    const xBtn = div.querySelector('.cancel-t');
    if (xBtn) xBtn.onclick = async () => {
      try { await api(`/trades/${t.id}/cancel`, 'PUT', {}); toast('Trade cancelled.'); loadTrades(); }
      catch (e) { toast(e.message); }
    };
    box.appendChild(div);
  });
}
document.getElementById('refreshTradesBtn').onclick = loadTrades;
document.getElementById('sendTradeBtn').onclick = async () => {
  try {
    const receiver_id = document.getElementById('tradeReceiverId').value.trim();
    const offerId = parseInt(document.getElementById('tradeOfferCardId').value, 10);
    const reqId = parseInt(document.getElementById('tradeRequestCardId').value, 10);
    await api('/trades', 'POST', {
      receiver_id,
      offered_cards: [{ card_id: offerId, quantity: 1 }],
      requested_cards: [{ card_id: reqId, quantity: 1 }],
    });
    toast('Trade offer sent!');
    loadTrades();
  } catch (e) { toast(e.message); }
};

// Auto-enter if logged in
if (token) enterApp();
