const API = '/api/v1';
let token = localStorage.getItem('dw_token') || '';
let authMode = 'register';
let activeZoneId = 1;

// ==================== AMBIENT GOLDEN/CYAN PARTICLE CANVAS ====================
(function initParticles() {
  const canvas = document.getElementById('bgParticles');
  if (!canvas) return;
  const ctx = canvas.getContext('2d');
  let w, h, pts = [];
  function resize() { w = canvas.width = window.innerWidth; h = canvas.height = window.innerHeight; }
  window.addEventListener('resize', resize);
  resize();
  for (let i = 0; i < 42; i++) {
    pts.push({
      x: Math.random() * w, y: Math.random() * h,
      r: Math.random() * 2 + 0.8,
      vx: (Math.random() - 0.5) * 0.25, vy: -Math.random() * 0.45 - 0.15,
      gold: Math.random() > 0.35, a: Math.random() * 0.6 + 0.2,
    });
  }
  let rafId = 0;
  function draw() {
    if (document.hidden) {
      rafId = 0;
      return;
    }
    ctx.clearRect(0, 0, w, h);
    for (const p of pts) {
      p.x += p.vx; p.y += p.vy;
      if (p.y < -10) { p.y = h + 10; p.x = Math.random() * w; }
      ctx.beginPath();
      ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2);
      ctx.fillStyle = p.gold ? `rgba(245,185,53,${p.a})` : `rgba(56,189,248,${p.a})`;
      ctx.fill();
    }
    rafId = requestAnimationFrame(draw);
  }
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden && !rafId) {
      rafId = requestAnimationFrame(draw);
    }
  });
  draw();
})();

function getFingerprint() {
  let fp = localStorage.getItem('dw_fp');
  if (!fp) { fp = 'web-' + Math.random().toString(36).slice(2, 12); localStorage.setItem('dw_fp', fp); }
  return fp;
}

let currentAccountId = '';

function escapeHtml(s) {
  return String(s ?? '').replace(/[&<>"']/g, ch => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]));
}

// ==================== IN-APP CONFIRM / PROMPT MODAL & LOADING GUARD ====================
let dwConfirmResolver = null;
function closeDwConfirm(result) {
  const modal = document.getElementById('dwConfirmModal');
  if (modal) modal.classList.add('hidden');
  const resolve = dwConfirmResolver;
  dwConfirmResolver = null;
  if (resolve) resolve(result);
}
function dwConfirm({ title = 'Confirm Action', message = '', okLabel = 'Confirm' } = {}) {
  const tr = (s) => (window.DW_I18N ? window.DW_I18N.tText(String(s ?? '')) : String(s ?? ''));
  const modal = document.getElementById('dwConfirmModal');
  if (!modal) return Promise.resolve(window.confirm(tr(message)));
  document.getElementById('dwConfirmTitle').textContent = tr(title);
  document.getElementById('dwConfirmMsg').textContent = tr(message);
  document.getElementById('dwConfirmInputWrap').classList.add('hidden');
  document.getElementById('dwConfirmOkBtn').textContent = tr(okLabel);
  document.body.appendChild(modal);
  modal.classList.remove('hidden');
  return new Promise(resolve => { dwConfirmResolver = resolve; });
}
function dwPrompt({ title = 'Enter Value', message = '', label = '', defaultValue = '', inputType = 'text', okLabel = 'Confirm' } = {}) {
  const tr = (s) => (window.DW_I18N ? window.DW_I18N.tText(String(s ?? '')) : String(s ?? ''));
  const modal = document.getElementById('dwConfirmModal');
  if (!modal) return Promise.resolve(window.prompt(tr(message), defaultValue));
  document.getElementById('dwConfirmTitle').textContent = tr(title);
  document.getElementById('dwConfirmMsg').textContent = tr(message);
  const wrap = document.getElementById('dwConfirmInputWrap');
  const lbl = document.getElementById('dwConfirmInputLabel');
  const inp = document.getElementById('dwConfirmInput');
  lbl.textContent = tr(label);
  inp.type = inputType;
  inp.value = defaultValue;
  wrap.classList.remove('hidden');
  document.getElementById('dwConfirmOkBtn').textContent = tr(okLabel);
  document.body.appendChild(modal);
  modal.classList.remove('hidden');
  setTimeout(() => { inp.focus(); inp.select(); }, 20);
  return new Promise(resolve => {
    dwConfirmResolver = (ok) => resolve(ok ? inp.value : null);
  });
}
document.getElementById('dwConfirmOkBtn')?.addEventListener('click', () => closeDwConfirm(true));
document.getElementById('dwConfirmCancelBtn')?.addEventListener('click', () => closeDwConfirm(false));
document.getElementById('dwConfirmCloseBtn')?.addEventListener('click', () => closeDwConfirm(false));
document.getElementById('dwConfirmModal')?.addEventListener('click', (e) => {
  if (e.target.id === 'dwConfirmModal') closeDwConfirm(false);
});
document.getElementById('dwConfirmInput')?.addEventListener('keydown', (e) => {
  if (e.key === 'Enter') closeDwConfirm(true);
});
document.getElementById('closePriceHistoryBtn')?.addEventListener('click', () => {
  document.getElementById('priceHistoryModal')?.classList.add('hidden');
});
document.getElementById('priceHistoryModal')?.addEventListener('click', (e) => {
  if (e.target.id === 'priceHistoryModal') e.currentTarget.classList.add('hidden');
});

async function withBtnLoading(btn, fn) {
  if (!btn) return await fn();
  if (btn.disabled) return;
  const orig = btn.textContent;
  btn.disabled = true;
  btn.textContent = '⏳...';
  try { return await fn(); }
  finally { btn.disabled = false; btn.textContent = orig; }
}

function resetClientState() {
  token = '';
  currentAccountId = '';
  localStorage.removeItem('dw_token');
  manualState = null;
  duelRunning = false;
  blitzRunning = false;
  manualActionPending = false;
  if (typeof setAutoDuelMode === 'function') setAutoDuelMode(false, true);
  if (typeof setManualAutoMode === 'function') setManualAutoMode(false, true);
  hudFarmStart = null;
  if (typeof farmStatusCache !== 'undefined') farmStatusCache = null;
  if (typeof farmActiveZoneId !== 'undefined') farmActiveZoneId = null;
  if (typeof farmActiveSubZoneId !== 'undefined') farmActiveSubZoneId = null;
  if (typeof farmCollecting !== 'undefined') farmCollecting = false;
  if (typeof lastHudDuelistLevel !== 'undefined') lastHudDuelistLevel = 0;
  if (typeof hudFarmSpeed !== 'undefined') hudFarmSpeed = 1;
  if (typeof hudFarmCapHrs !== 'undefined') hudFarmCapHrs = 8;
  if (typeof selectedSubZoneByZone !== 'undefined' && selectedSubZoneByZone && typeof selectedSubZoneByZone === 'object') {
    Object.keys(selectedSubZoneByZone).forEach(k => delete selectedSubZoneByZone[k]);
  }
  activityFeed.length = 0;
  try { window.DuelTutorial?.close?.(); } catch (_) {}
  try { window.DeckMgr?.reset(); } catch (_) {}
  try { window.VIPHub?.stopLoop(); } catch (_) {}
  try { window.LivePvP?.cancel(); } catch (_) {}
  try { window.ContentTimers?.stop(); } catch (_) {}
  try { window.SocialHub?.reset?.(); } catch (_) {}
  try { window.OfflineFarmUI?.stop?.(); } catch (_) {}
  try { window.closeFloatingDuel?.(); } catch (_) {}
  try { window.DWPackOpener?.closeModal?.(); } catch (_) {}
  try { window.DWStoreCart?.close?.(); } catch (_) {}
  if (typeof bgArenaAutoTimer !== 'undefined' && bgArenaAutoTimer) {
    clearInterval(bgArenaAutoTimer);
    bgArenaAutoTimer = null;
  }
  if (typeof bgArenaAuto !== 'undefined') bgArenaAuto = { running: false };
  if (window._autoNextDuelTimer) {
    clearTimeout(window._autoNextDuelTimer);
    window._autoNextDuelTimer = null;
  }
  if (typeof manualAutoTimer !== 'undefined' && manualAutoTimer) {
    clearTimeout(manualAutoTimer);
    manualAutoTimer = null;
  }
  try { hideDuelCardPreview(); } catch (_) {}
  document.getElementById('hudAvatarChip')?.remove();
  const legacyEmblem = document.querySelector('.hud-crest-wrap .hud-avatar-img');
  if (legacyEmblem) legacyEmblem.style.display = '';
  [
    'manualHandTray', 'duelOutcomeOverlay', 'cardModal', 'priceHistoryModal',
    'duelistDeckModal', 'duelistProfileModal', 'dwProfileModal', 'storyVNModal',
    'bpModal', 'battlePassModal', 'offlineFarmModal', 'dwCartModal', 'dwPackOpenerOverlay',
    'duelLogModal', 'manualExtraDeckTray', 'activityDrawer', 'gameShell',
  ].forEach(id => document.getElementById(id)?.classList.add('hidden'));
  const endBtn = document.getElementById('manualEndTurnBtn');
  if (endBtn) endBtn.disabled = false;
  if (typeof clearPendingDuelFX === 'function') clearPendingDuelFX();
  if (typeof dwConfirmResolver !== 'undefined' && dwConfirmResolver) closeDwConfirm(false);
  if (typeof watchedListingIds !== 'undefined') watchedListingIds.clear();
  document.getElementById('authSection')?.classList.remove('hidden');
}

async function api(path, method = 'GET', body = null) {
  const headers = { 'Accept': 'application/json', 'X-Device-Fingerprint': getFingerprint() };
  if (token) headers['Authorization'] = 'Bearer ' + token;
  if (body !== null) headers['Content-Type'] = 'application/json';
  const res = await fetch(API + path, { method, headers, body: body !== null ? JSON.stringify(body) : undefined });
  const data = await res.json().catch(() => ({}));
  if (res.status === 401 && !path.startsWith('/auth/')) {
    resetClientState();
    const sl = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    if (data && data.error === 'session_replaced') {
      throw new Error(sl.startsWith('pt')
        ? 'Sua conta foi conectada em outro navegador ou dispositivo.'
        : sl.startsWith('es')
          ? 'Tu cuenta se inició en otro navegador o dispositivo.'
          : 'Your account was signed in on another browser or device.');
    }
    throw new Error(sl.startsWith('pt') ? 'Sessão expirada — faça login novamente.' : 'Session expired — please sign in again');
  }
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

// ==================== TOAST & ACTIVITY FEED ====================
const activityFeed = [];
function toast(msg) {
  const translated = window.DW_I18N ? window.DW_I18N.tText(String(msg)) : String(msg);
  const el = document.getElementById('toast');
  el.textContent = translated;
  el.classList.remove('hidden');
  clearTimeout(window._toastTimer);
  window._toastTimer = setTimeout(() => el.classList.add('hidden'), 3200);
  activityFeed.unshift({ msg: translated, time: new Date().toLocaleTimeString() });
  if (activityFeed.length > 20) activityFeed.pop();
  document.getElementById('activityList').innerHTML = activityFeed.map(a =>
    `<div class="list-item" style="padding:7px 10px;font-size:0.78rem;"><span>${escapeHtml(a.msg)}</span><small class="muted">${escapeHtml(a.time)}</small></div>`
  ).join('');
  document.getElementById('hudBellDot').classList.remove('hidden');
}
window.toast = toast;

function syncSfxBtnIcon(on) {
  const btn = document.getElementById('hudSfxBtn');
  if (!btn) return;
  btn.classList.toggle('is-muted', !on);
  btn.title = on ? 'Sound FX: ON (Click to mute)' : 'Sound FX: MUTED (Click to enable)';
}
document.getElementById('hudSfxBtn').onclick = () => {
  const on = window.DuelSFX.toggle();
  syncSfxBtnIcon(on);
  toast(on ? 'Sound FX enabled' : 'Sound FX muted');
};
syncSfxBtnIcon(window.DuelSFX.isEnabled());

document.getElementById('hudBellBtn').onclick = () => {
  document.getElementById('activityDrawer').classList.toggle('hidden');
  document.getElementById('hudBellDot').classList.add('hidden');
};
document.getElementById('clearActivityBtn').onclick = () => {
  activityFeed.length = 0;
  document.getElementById('activityList').innerHTML = '<div class="muted">No recent events yet.</div>';
};
document.getElementById('hudRefreshBtn').onclick = () => { refreshHUD(); toast('HUD synchronized!'); };

// ==================== AUTH ====================
const SAVED_CREDS_KEY = 'dw_saved_creds_v1';

function setAuthTab(mode) {
  authMode = mode;
  document.querySelectorAll('[data-auth]').forEach(b => b.classList.toggle('active', b.dataset.auth === mode));
  document.getElementById('usernameRow')?.classList.toggle('hidden', mode === 'login');
  const submitBtn = document.getElementById('authSubmitBtn');
  if (submitBtn) submitBtn.textContent = mode === 'login' ? '⚔️ SIGN IN TO ARENA' : '⚔️ ENTER THE ARENA';
}

document.querySelectorAll('[data-auth]').forEach(btn => {
  btn.onclick = () => setAuthTab(btn.dataset.auth);
});

// Restore saved email if the user opted in (passwords are delegated only to native encrypted PasswordCredential / browser autofill)
(function restoreSavedCreds() {
  try {
    const raw = localStorage.getItem(SAVED_CREDS_KEY);
    if (!raw) return;
    const saved = JSON.parse(raw);
    if (!saved || !saved.email) {
      localStorage.removeItem(SAVED_CREDS_KEY);
      return;
    }
    if (saved.password) {
      // Scrub any legacy plaintext password immediately
      localStorage.setItem(SAVED_CREDS_KEY, JSON.stringify({ email: saved.email }));
    }
    const emailEl = document.getElementById('authEmail');
    const remEl = document.getElementById('authRemember');
    if (emailEl && saved.email) emailEl.value = saved.email;
    if (remEl) remEl.checked = true;
    setAuthTab('login');
  } catch (_) {}
})();

document.getElementById('authForm').onsubmit = async (e) => {
  e.preventDefault();
  const errEl = document.getElementById('authError');
  errEl.textContent = '';
  try {
    const email = document.getElementById('authEmail').value.trim();
    const password = document.getElementById('authPassword').value;
    const remember = !!document.getElementById('authRemember')?.checked;
    let res;
    if (authMode === 'register') {
      const username = document.getElementById('authUsername').value.trim() || ('Duelist_' + Math.floor(Math.random() * 9000 + 1000));
      res = await api('/auth/register', 'POST', { username, email, password, is_alt: false });
    } else {
      res = await api('/auth/login', 'POST', { email, password });
    }
    try {
      if (remember) {
        localStorage.setItem(SAVED_CREDS_KEY, JSON.stringify({ email }));
        if (window.PasswordCredential && navigator.credentials?.store) {
          navigator.credentials.store(new PasswordCredential({ id: email, password, name: res.username || email })).catch(() => {});
        }
      } else {
        localStorage.removeItem(SAVED_CREDS_KEY);
      }
    } catch (_) {}
    token = res.token;
    localStorage.setItem('dw_token', token);
    enterApp();
  } catch (err) { errEl.textContent = err.message; }
};

document.getElementById('logoutBtn')?.addEventListener('click', async () => {
  const prevToken = token;
  if (prevToken) {
    try {
      await fetch(API + '/auth/logout', {
        method: 'POST',
        headers: { 'Authorization': 'Bearer ' + prevToken, 'Accept': 'application/json' },
      });
    } catch (_) {}
  }
  resetClientState();
  const sl = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  toast(sl.startsWith('pt') ? 'Você saiu da sua conta.' : sl.startsWith('es') ? 'Cerraste sesión.' : 'Signed out.');
});

// ==================== NAVIGATION ====================
function switchTab(tabName) {
  hideDuelCardPreview();
  document.querySelectorAll('.side-btn').forEach(b => b.classList.toggle('active', b.dataset.tab === tabName));
  document.querySelectorAll('.tab-panel').forEach(p => p.classList.toggle('active', p.id === 'tab-' + tabName));
  const safeRun = (fn) => Promise.resolve(fn()).catch(e => toast(e.message || 'Load failed'));
  if (tabName === 'campaign') safeRun(() => window.PvEHub?.loadPveCampaign());
  if (tabName === 'duelists') safeRun(() => window.PvEHub?.loadAnimeDuelists());
  if (tabName === 'tower') safeRun(() => window.PvEHub?.loadPveTower());
  if (tabName === 'raid') safeRun(() => window.PvEHub?.loadPveRaid());
  if (tabName === 'puzzles') safeRun(() => window.PvEHub?.loadPvePuzzles());
  if (tabName === 'idlefarm') { safeRun(async () => { await loadFarmStatus(); await loadZones(); }); }
  if (tabName === 'missions') safeRun(loadDailyQuests);
  if (tabName === 'collection') { safeRun(loadEditions); safeRun(loadMyCards); }
  if (tabName === 'backpack') safeRun(() => window.BackpackUI?.load?.());
  if (tabName === 'decks') safeRun(loadDecks);
  if (tabName === 'cards') safeRun(() => loadCards(0));
  if (tabName === 'pvp') { safeRun(loadRank); safeRun(loadLeaderboard); safeRun(loadPvPHistory); }
  if (tabName === 'guilds') { safeRun(loadGuilds); safeRun(loadGuildChat); }
  if (tabName === 'friends') { safeRun(() => window.SocialHub?.loadSocialHub()); }
  if (tabName === 'tournaments') { safeRun(() => window.TournamentsHub?.loadTournaments()); }
  if (tabName === 'market') { safeRun(populateMarketCardPickers); safeRun(loadDPMarket); safeRun(loadTrades); }
  if (tabName === 'store') safeRun(loadStore);
}
document.querySelectorAll('.side-btn').forEach(btn => {
  btn.onclick = () => {
    playSFX('click');
    switchTab(btn.dataset.tab);
  };
});
(function initSidebarCollapse() {
  const sb = document.getElementById('mainSidebar');
  const btn = document.getElementById('sidebarCollapseBtn');
  if (!sb || !btn) return;
  if (localStorage.getItem('dw_sidebar_collapsed') === '1') sb.classList.add('collapsed');
  btn.onclick = () => {
    sb.classList.toggle('collapsed');
    localStorage.setItem('dw_sidebar_collapsed', sb.classList.contains('collapsed') ? '1' : '0');
    playSFX('click');
  };
})();
document.getElementById('dockDeckBtn')?.addEventListener('click', () => switchTab('decks'));
document.getElementById('dockCardsBtn')?.addEventListener('click', () => switchTab('collection'));
document.getElementById('dockQuestsBtn')?.addEventListener('click', () => switchTab('missions'));
document.getElementById('dockAutoText')?.addEventListener('click', () => switchTab('farm'));
document.getElementById('dockAutoBtn')?.addEventListener('click', () => switchTab('farm'));
document.getElementById('dockAutoToggleBtn')?.addEventListener('click', () => window.toggleUnifiedArenaAuto());

// ==================== MILLENNIUM HUD + LIVE AFK FARM ENGINE ====================
const rankIcons = { 'Rookie': '🛡️', 'Bronze': '🥉', 'Silver': '🥈', 'Gold': '🥇', 'Platinum': '💠', 'Diamond': '💎', 'King of Games': '👑' };
let hudFarmStart = null, hudFarmSpeed = 1.0, hudFarmCapHrs = 12;
let farmStatusCache = null;
let farmActiveZoneId = 0;
let farmActiveSubZoneId = 0;
const selectedSubZoneByZone = {};
let farmCollecting = false;

function formatHMS(totalSec) {
  const s = Math.max(0, Math.floor(totalSec));
  const hh = String(Math.floor(s / 3600)).padStart(2, '0');
  const mm = String(Math.floor((s % 3600) / 60)).padStart(2, '0');
  const ss = String(s % 60).padStart(2, '0');
  return `${hh}:${mm}:${ss}`;
}

// Updates element text only when the underlying raw English label changed,
// avoiding 1Hz DOM node destruction that can swallow mid-flight button clicks!
function setStableText(el, txt) {
  if (!el || el.dataset.rawLabel === txt) return;
  el.dataset.rawLabel = txt;
  el.textContent = txt;
}

function tickFarmDock() {
  const dockTimer = document.getElementById('dockFarmTimer');
  const dockEst = document.getElementById('dockFarmEst');
  const dockBtn = document.getElementById('dockCollectBtn');
  const mainBtn = document.getElementById('collectFarmBtn');

  const st = farmStatusCache;
  const active = !!(st?.active && st.session?.last_collected) || !!hudFarmStart;
  const startDate = st?.active && st.session?.last_collected ? new Date(st.session.last_collected) : hudFarmStart;
  const capHrs = st?.active ? (st.session?.offline_cap_hours || 12) : (hudFarmCapHrs || 12);
  const capSec = capHrs * 3600;
  const minSec = st?.min_collect_seconds || 1800;

  if (!active || !startDate) {
    setStableText(dockTimer, '00:00:00');
    setStableText(dockEst, '');
    if (!farmCollecting) {
      if (dockBtn) { dockBtn.disabled = false; setStableText(dockBtn, 'COLLECT'); }
      if (mainBtn) { mainBtn.disabled = false; setStableText(mainBtn, '🌾 COLLECT REWARDS'); }
    }
    return;
  }

  const elapsedSec = Math.min(capSec, Math.max(0, Math.floor((Date.now() - startDate.getTime()) / 1000)));
  const hours = elapsedSec / 3600;
  const dpPerHr = st?.rates?.dp_per_hour || Math.round(hudFarmSpeed * 500);
  const dustPerHr = st?.rates?.dust_per_hour || Math.round(hudFarmSpeed * 15);
  const xpPerHr = st?.rates?.xp_per_hour || Math.round(hudFarmSpeed * 30);
  const cardsPerHr = st?.rates?.cards_per_hour ?? (hudFarmSpeed * 0.5);

  const pendDP = Math.max(elapsedSec >= minSec ? 1 : 0, Math.floor(hours * dpPerHr));
  const pendDust = Math.floor(hours * dustPerHr);
  const pendXP = Math.floor(hours * xpPerHr);
  const rawCards = hours * cardsPerHr;
  const guarCards = Math.floor(rawCards);
  const nextCardPct = Math.min(99, Math.round((rawCards - guarCards) * 100));
  const fillPct = capSec > 0 ? Math.min(100, Math.round((elapsedSec / capSec) * 100)) : 0;
  const canCollect = elapsedSec >= minSec;
  const waitSec = Math.max(0, minSec - elapsedSec);
  const waitMMSS = `${String(Math.floor(waitSec / 60)).padStart(2, '0')}:${String(waitSec % 60).padStart(2, '0')}`;

  setStableText(dockTimer, formatHMS(elapsedSec));
  setStableText(dockEst, `~+${pendDP.toLocaleString()} DP`);

  if (!farmCollecting) {
    if (dockBtn) {
      dockBtn.disabled = !canCollect;
      setStableText(dockBtn, canCollect ? 'COLLECT' : `⏳ ${waitMMSS}`);
    }
    if (mainBtn) {
      mainBtn.disabled = !canCollect;
      setStableText(mainBtn, canCollect ? '🌾 COLLECT REWARDS' : `⏳ ${waitMMSS}`);
    }
  }

  // Update live Expedition Command Panel metrics
  setStableText(document.getElementById('farmTimerReadout'), `${formatHMS(elapsedSec)} / ${formatHMS(capSec)}`);
  setStableText(document.getElementById('farmFillPctText'), fillPct >= 100 ? '100% FULL!' : `${fillPct}%`);
  const bar = document.getElementById('farmCapBarFill');
  if (bar) bar.style.width = `${fillPct}%`;

  const setText = (id, txt) => setStableText(document.getElementById(id), txt);
  setText('farmPendDP', `+${pendDP.toLocaleString()} DP`);
  setText('farmPendDust', `+${pendDust.toLocaleString()} Dust`);
  setText('farmPendXP', `+${pendXP.toLocaleString()} XP`);
  setText('farmPendCards', `${guarCards} (${nextCardPct}%)`);
  setText('farmRateDP', `${dpPerHr.toLocaleString()} /hr`);
  setText('farmRateDust', `${dustPerHr.toLocaleString()} /hr`);
  setText('farmRateXP', `${xpPerHr.toLocaleString()} /hr`);
  setText('farmRateCards', `${cardsPerHr} /hr`);

  const vipPill = document.getElementById('farmVipBonusPill');
  if (vipPill) {
    const vl = st?.session?.vip_level || 0;
    vipPill.classList.remove('hidden');
    if (vl > 0) {
      setStableText(vipPill, `👑 VIP ${vl}: +${st?.session?.vip_dp_bonus_pct || 0}% DP`);
      vipPill.onclick = null;
      vipPill.style.cursor = 'default';
    } else {
      setStableText(vipPill, '👑 VIP Bonus');
      vipPill.style.cursor = 'pointer';
      vipPill.onclick = () => switchTab('store');
    }
  }
}
setInterval(tickFarmDock, 1000);

let lastHudDuelistLevel = 0;

async function refreshHUD() {
  try {
    const h = await api('/me/hud');
    const prevLvl = lastHudDuelistLevel;
    lastHudDuelistLevel = Number(h.duelist_level || 1);
    if (prevLvl && lastHudDuelistLevel !== prevLvl) {
      window.PvEHub?.loadAnimeDuelists?.();
    }
    document.getElementById('hudLevelBadge').textContent = h.duelist_level;
    document.getElementById('hudUser').textContent = h.username;
    document.getElementById('youArenaName').textContent = h.username.toUpperCase();
    document.getElementById('hudDuelistId').textContent = `#${h.duelist_id}`;

    const gChip = document.getElementById('hudGuildChip');
    if (h.guild_tag) { gChip.textContent = `[${h.guild_tag}]`; gChip.classList.remove('hidden'); }
    else { gChip.classList.add('hidden'); }

    const xpRatio = Math.min(1, h.duelist_xp / Math.max(1, h.xp_to_next_level));
    document.getElementById('hudXPBar').style.width = `${Math.round(xpRatio * 100)}%`;
    document.getElementById('hudXPRing').style.strokeDashoffset = (119.4 * (1 - xpRatio)).toFixed(1);
    document.getElementById('hudXPText').textContent = `${h.duelist_xp}/${h.xp_to_next_level} XP`;

    const rankIconEl = document.getElementById('hudRankIcon');
    if (rankIconEl && !rankIconEl.querySelector('img')) {
      rankIconEl.innerHTML = '<img src="assets/ui/tb-rank.png?v=20261225p" class="tb-emblem-lg" alt="Rank" />';
    }
    document.getElementById('hudRank').textContent = `${h.rank_tier.toUpperCase()} ${h.rank_division ? 'DIV ' + h.rank_division : ''}`;
    document.getElementById('hudRP').textContent = `${h.rank_points} RP • ${h.total_wins}W/${h.total_losses}L`;

    document.getElementById('hudDP').textContent = h.duel_points.toLocaleString();
  const sDP = document.getElementById('shopDPChip');
  if (sDP) sDP.textContent = `🪙 ${Number(h.duel_points || 0).toLocaleString()} DP`;
  const sSC = document.getElementById('shopSCChip');
  if (sSC) sSC.textContent = `💎 ${Number(h.soul_crystals || 0).toLocaleString()} SC`;
  const sDust = document.getElementById('shopDustChip');
  if (sDust) sDust.textContent = `✨ ${Number(h.card_dust || 0).toLocaleString()} Dust`;
    document.getElementById('hudSC').textContent = h.soul_crystals.toLocaleString();
    document.getElementById('hudDust').textContent = h.card_dust.toLocaleString();
    const passBadge = document.getElementById('hudPassTier');
    if (passBadge) passBadge.textContent = `${(h.duel_pass_tier || 'free').toUpperCase()} PASS`;
    const vipBtn = document.getElementById('hudVipBtn');
    if (vipBtn) {
      const vipActive = (h.vip_level || 0) >= 1;
      vipBtn.innerHTML = `<img src="assets/ui/tb-vip.png?v=20261225p" class="tb-emblem-sm" alt="" /><span>VIP</span>`;
      vipBtn.classList.toggle('active-vip', vipActive);
    }

    if (typeof window.syncArenaFarmBar === 'function') window.syncArenaFarmBar();
    const dn = document.getElementById('dockDeckName');
    const dc = document.getElementById('dockCardsCount');
    const dq = document.getElementById('dockQuestsCount');
    if (dn) dn.textContent = h.active_deck_name ? `${h.active_deck_name} (${h.active_deck_strategy})` : 'No Active Deck';
    if (dc) dc.textContent = h.total_cards_owned;
    if (dq) dq.textContent = h.quests_ready_count;
  } catch (e) { console.warn('HUD:', e); }
}

async function enterApp() {
  try {
    manualActionPending = false;
    startingManualDuel = false;
    bgArenaAutoInFlight = false;
    bgArenaAutoOutcomeUntil = 0;
    bgArenaAutoLastMirrorKey = '';
    matchPaused = false;
    const h = await api('/me/hud');
    currentAccountId = h.account_id || '';
    window.GrowthUI?.tryAttachPendingRef?.();
    window.GrowthUI?.checkVoteBadge?.();
    document.getElementById('authSection').classList.add('hidden');
    document.getElementById('gameShell').classList.remove('hidden');
    await refreshHUD();
    await loadFarmStatus();
    await (window.PvEHub?.loadAnimeDuelists?.() || Promise.resolve());
    await loadZones();
    await loadDailyQuests();
    window.PvEHub?.loadPveCampaign();
    window.VIPHub?.loadVIP();
    window.ContentTimers?.start();
    if (typeof pollBgArenaAuto === 'function') pollBgArenaAuto();
    window.OfflineFarmUI?.onEnterApp?.();
    window.BattlePassUI?.load?.();
    window.PlayerProfileUI?.loadMyAvatar?.();
    const needStarter = !h.active_deck_name && typeof window.openStarterDeckPicker === 'function';
    const tutPending = window.DuelTutorial && typeof window.DuelTutorial.isCompleted === 'function' && !window.DuelTutorial.isCompleted();
    window.onTutorialCompleted = () => {
      if (needStarter && typeof window.openStarterDeckPicker === 'function') {
        window.openStarterDeckPicker(true);
      }
    };
    window.DuelTutorial?.checkAutoLaunch?.();
    if (needStarter && !tutPending) {
      window.openStarterDeckPicker(true);
    } else if (!needStarter && typeof checkResumeActiveDuel === 'function') {
      checkResumeActiveDuel();
    }
  } catch (e) {
    resetClientState();
  }
}

// ==================== 1. DUEL ARENA, FARM ZONES & DAILY QUESTS ====================

function renderSummonedOnSlot(slotId, cardObj, isOpp) {
  const el = document.getElementById(slotId);
  if (!el) return;
  const img = escapeHtml(cardObj?.image_url_small || 'assets/card-back.jpg?v=ygo');
  const atk = escapeHtml(cardObj?.atk != null ? `ATK ${cardObj.atk}` : (cardObj?.name || 'MONSTER').slice(0, 9));
  el.innerHTML = `<div class="summoned-card ${isOpp ? 'opp-card' : ''}"><img src="${img}" alt="" /><div class="summoned-atk">${atk}</div><button class="zoom-btn-card" title="Zoom Card">🔍</button></div>`;
  const cardEl = el.querySelector('.summoned-card');
  if (cardObj && cardObj.name) bindCardZoom(cardEl, cardObj, cardEl.querySelector('.zoom-btn-card'));
}

let zonesCache = [];
let activeSubZoneId = 1;
let activeDuelistId = '';

// Persist Arena preferences (duelist, difficulty, speed) per account
function arenaPrefsKey() {
  const acct = (typeof currentAccountId === 'string' && currentAccountId)
    ? currentAccountId
    : (localStorage.getItem('dw_last_user') || 'default');
  return `dw_arena_prefs_v1_${String(acct).toLowerCase().replace(/[^a-z0-9_-]/g, '_')}`;
}
function loadArenaPrefs() {
  try {
    const raw = JSON.parse(localStorage.getItem(arenaPrefsKey()) || '{}');
    return (raw && typeof raw === 'object') ? raw : {};
  } catch (_) { return {}; }
}
function saveArenaPrefs(patch) {
  try {
    const next = { ...loadArenaPrefs(), ...patch };
    localStorage.setItem(arenaPrefsKey(), JSON.stringify(next));
  } catch (_) {}
}
function applyArenaPrefs() {
  const p = loadArenaPrefs();
  const diffSel = document.getElementById('duelDifficultySelect');
  const speedSel = document.getElementById('duelSpeedSelect');
  if (diffSel && p.difficulty && Array.from(diffSel.options).some(o => o.value === p.difficulty)) {
    diffSel.value = p.difficulty;
    diffSel.dispatchEvent(new Event('change', { bubbles: true }));
  }
  if (speedSel && p.speed) {
    let savedSpd = String(p.speed);
    if (savedSpd === '70') {
      savedSpd = '160'; // Migrate retired 4x preference cleanly to 2x
      saveArenaPrefs({ speed: '160' });
    }
    if (Array.from(speedSel.options).some(o => o.value === savedSpd)) {
      speedSel.value = savedSpd;
      speedSel.dispatchEvent(new Event('change', { bubbles: true }));
    }
  }
  if (!activeDuelistId && p.duelist_id) {
    activeDuelistId = p.duelist_id;
  }
}
window.applyArenaPrefs = applyArenaPrefs;
window.saveArenaPrefs = saveArenaPrefs;
window.loadArenaPrefs = loadArenaPrefs;

// Curated 8-duelist Arena Casual lineup (progressive learning curve; all 26 remain in Campaign & Duelists tabs)
const ARENA_CASUAL_DUELIST_IDS = [
  'mokuba-kaiba',
  'tea-gardner',
  'rex-raptor',
  'mai-valentine',
  'solomon-muto',
  'espa-roba',
  'joey-wheeler',
  'seto-kaiba',
];

function populateRivalsForZone(zoneId) {
  const sel = document.getElementById('rivalSelect');
  if (!sel) return;
  const z = zonesCache.find(x => x.id === zoneId) || zonesCache[0];
  const subs = z?.subzones || [];
  const allAnimeDuelists = window.PvEHub?.getUnlockedDuelists?.() || [];
  const arenaDuelists = allAnimeDuelists.filter(d =>
    ARENA_CASUAL_DUELIST_IDS.includes(d.id) || d.id === activeDuelistId
  );

  let html = '';
  if (arenaDuelists.length > 0) {
    html += `<optgroup label="Arena Casual Duelists">` +
      arenaDuelists.map(d => {
        const canDuel = d.can_duel !== undefined ? !!d.can_duel : !!d.unlocked;
        const lvl = d.unlock_level || 1;
        const prefix = canDuel ? '🎭' : '🔒';
        return `<option value="duelist:${escapeHtml(d.id)}"${canDuel ? '' : ' disabled'}>${prefix} Lv.${lvl} ${escapeHtml(d.name)} (${escapeHtml(d.ace_card)})</option>`;
      }).join('') +
      `</optgroup>`;
  } else if (subs.length > 0) {
    html += `<optgroup label="Zone Guardians">` +
      subs.map((sz, i) => `<option value="sz:${sz.id}">Lv.${(i + 1) * 2} ${escapeHtml(sz.npc_name)} (${escapeHtml(sz.archetype_focus)})</option>`).join('') +
      `</optgroup>`;
  }
  sel.innerHTML = html;

  if (!activeDuelistId) {
    const saved = loadArenaPrefs();
    if (saved.duelist_id) activeDuelistId = saved.duelist_id;
  }
  const activeChoice = allAnimeDuelists.find(d => d.id === activeDuelistId && (d.can_duel !== undefined ? d.can_duel : d.unlocked));
  const firstUnlockedArena = arenaDuelists.find(d => d.can_duel !== undefined ? d.can_duel : d.unlocked);
  if (activeDuelistId && activeChoice) {
    sel.value = `duelist:${activeDuelistId}`;
    document.getElementById('oppNameVal').textContent = activeChoice.name.toUpperCase();
  } else if (firstUnlockedArena) {
    activeDuelistId = firstUnlockedArena.id;
    sel.value = `duelist:${firstUnlockedArena.id}`;
    document.getElementById('oppNameVal').textContent = firstUnlockedArena.name.toUpperCase();
  } else if (subs.length > 0) {
    activeDuelistId = '';
    activeSubZoneId = subs[0].id;
    sel.value = `sz:${subs[0].id}`;
    document.getElementById('oppNameVal').textContent = subs[0].npc_name.toUpperCase();
  }
}

function selectAnimeDuelistForArena(d) {
  const canDuel = d && (d.can_duel !== undefined ? d.can_duel : d.unlocked);
  if (!canDuel) return;
  activeDuelistId = d.id;
  saveArenaPrefs({ duelist_id: d.id });
  populateRivalsForZone(activeZoneId);
  const sel = document.getElementById('rivalSelect');
  if (sel) sel.value = `duelist:${d.id}`;
  document.getElementById('oppNameVal').textContent = d.name.toUpperCase();
}
window.selectAnimeDuelistForArena = selectAnimeDuelistForArena;
window.populateRivalsForZone = populateRivalsForZone;

document.getElementById('rivalSelect').onchange = (e) => {
  const val = String(e.target.value || '');
  if (val.startsWith('duelist:')) {
    activeDuelistId = val.slice('duelist:'.length);
    saveArenaPrefs({ duelist_id: activeDuelistId });
    const d = (window.PvEHub?.getUnlockedDuelists?.() || []).find(x => x.id === activeDuelistId);
    document.getElementById('oppNameVal').textContent = (d ? d.name : activeDuelistId).toUpperCase();
  } else {
    activeDuelistId = '';
    const numStr = val.startsWith('sz:') ? val.slice(3) : val;
    activeSubZoneId = parseInt(numStr, 10) || 1;
    const txt = e.target.options[e.target.selectedIndex]?.text || 'GUARDIAN';
    document.getElementById('oppNameVal').textContent = txt.split(' (')[0].toUpperCase();
  }
};
document.getElementById('duelDifficultySelect')?.addEventListener('change', (e) => {
  if (e.target?.value) saveArenaPrefs({ difficulty: e.target.value });
});
document.getElementById('duelSpeedSelect')?.addEventListener('change', (e) => {
  const val = String(e.target?.value || '');
  if (!val) return;
  saveArenaPrefs({ speed: val });
  const speedNum = parseInt(val, 10) || 280;
  if (typeof bgArenaAuto !== 'undefined' && bgArenaAuto.running) {
    bgArenaAuto.speed = speedNum;
    if (typeof startBgArenaAutoPoll === 'function') startBgArenaAutoPoll();
    api('/duels/pve/arena-auto/speed', 'POST', { speed: speedNum }).catch(() => {});
  } else if (typeof manualAutoOn !== 'undefined' && manualAutoOn && typeof manualAutoTimer !== 'undefined' && manualAutoTimer && !matchPaused) {
    clearTimeout(manualAutoTimer);
    manualAutoTimer = setTimeout(runManualAutoStep, Math.max(120, Math.round(getAutoStepDelay() * 0.5)));
  }
});
setTimeout(applyArenaPrefs, 50);

async function loadZones() {
  const res = await api('/zones');
  zonesCache = res.zones || [];
  populateRivalsForZone(activeZoneId);
  renderZonesGrid();
}

function renderZonesGrid() {
  const box = document.getElementById('zonesList');
  if (!box) return;
  box.innerHTML = '';

  zonesCache.forEach(z => {
    const subs = z.subzones || [];
    const spotSub = subs.find(s => s.is_spotlight) || subs[0];
    if (!selectedSubZoneByZone[z.id] && spotSub) {
      selectedSubZoneByZone[z.id] = (z.id === farmActiveZoneId && farmActiveSubZoneId) ? farmActiveSubZoneId : spotSub.id;
    }
    const chosenSubId = selectedSubZoneByZone[z.id] || (spotSub ? spotSub.id : 0);
    const isThisZoneActive = farmActiveZoneId > 0 && z.id === farmActiveZoneId;
    const isExactActive = isThisZoneActive && (!chosenSubId || chosenSubId === farmActiveSubZoneId);
    const isUnlocked = z.unlocked !== false;
    const stars = '★'.repeat(Math.min(5, z.tier));

    const div = document.createElement('div');
    div.className = `zone-banner farm-zone-card tier-${z.tier} ${isThisZoneActive ? 'active-zone' : ''} ${!isUnlocked ? 'locked-zone' : ''}`;

    const subPillsHtml = subs.map(sz => {
      const sel = sz.id === chosenSubId;
      const liveHere = isThisZoneActive && sz.id === farmActiveSubZoneId;
      return `
        <button type="button" class="subzone-pill ${sel ? 'selected' : ''} ${sz.is_spotlight ? 'spotlight' : ''} ${liveHere ? 'live-sub' : ''}"
                data-sz-id="${sz.id}" title="${escapeHtml(sz.npc_name)} — Archetype: ${escapeHtml(sz.archetype_focus || 'Classic')}">
          <span>${sz.is_spotlight ? '🔥 ' : ''}${escapeHtml(sz.name)}</span>
          <small>${escapeHtml(sz.npc_name)} • ${escapeHtml(sz.archetype_focus || 'Classic')}</small>
        </button>
      `;
    }).join('');

    const reqLabel = z.unlock_rank ? `Lv.${z.unlock_level}+ • ${z.unlock_rank}` : `Lv.${z.unlock_level}+`;
    const btnLabel = !isUnlocked ? `🔒 ${reqLabel}` : (isExactActive ? '✅ FARMING HERE' : (isThisZoneActive ? '🔄 SWITCH AREA' : '🚀 DEPLOY'));

    div.innerHTML = `
      <div style="width:100%;">
        <div class="row-between" style="gap:8px;align-items:flex-start;">
          <div>
            <div class="zone-stars">${stars} <span style="color:var(--muted);letter-spacing:0.06em;">${escapeHtml(z.story_arc.toUpperCase())}</span></div>
            <strong class="cinzel" style="font-size:1rem;color:${isUnlocked ? '#fff' : '#94a3b8'};">${escapeHtml(z.name)}</strong>
          </div>
          <button type="button" class="btn-gold sm deploy-zone-btn" ${(!isUnlocked || isExactActive) ? 'disabled' : ''}>${escapeHtml(btnLabel)}</button>
        </div>
        <div class="zone-meta-pills" style="margin:6px 0 8px;">
          <span class="z-pill speed">⚡ ${z.base_speed}x Base Speed</span>
          <span class="z-pill rarity">✨ ${escapeHtml(z.drop_pool_min_rarity)}+</span>
          <span class="z-pill">${escapeHtml(reqLabel)}</span>
        </div>
        ${subs.length ? `<div class="subzone-pills-row">${subPillsHtml}</div>` : ''}
      </div>
    `;

    div.querySelectorAll('.subzone-pill').forEach(pill => {
      pill.onclick = () => {
        playSFX('click');
        selectedSubZoneByZone[z.id] = parseInt(pill.dataset.szId, 10);
        renderZonesGrid();
      };
    });

    const deployBtn = div.querySelector('.deploy-zone-btn');
    if (deployBtn && isUnlocked && !isExactActive) {
      deployBtn.onclick = async () => {
        await withBtnLoading(deployBtn, async () => {
          try {
            playSFX('click');
            const targetSub = selectedSubZoneByZone[z.id] || (spotSub ? spotSub.id : 0);
            const r = await api('/farm/start', 'POST', { zone_id: z.id, subzone_id: targetSub });
            activeZoneId = z.id;
            farmActiveZoneId = z.id;
            farmActiveSubZoneId = targetSub;
            selectedSubZoneByZone[z.id] = targetSub;
            populateRivalsForZone(z.id);
            if (r.auto_collected) {
              renderLastFarmHaul(r.auto_collected);
              toast(`Auto-collected +${r.auto_collected.duel_points} DP & deployed to ${z.name}!`);
            } else {
              toast(`Deployed to ${z.name}!`);
            }
            await Promise.all([refreshHUD(), loadFarmStatus()]);
            renderZonesGrid();
            window.ContentTimers?.sync?.();
          } catch (e) { playSFX('error'); toast(e.message); }
        });
      };
    }
    box.appendChild(div);
  });
}

function renderLastFarmHaul(reward) {
  const panel = document.getElementById('farmLastHaulPanel');
  const sumEl = document.getElementById('farmLastHaulSummary');
  const grid = document.getElementById('farmLastHaulCards');
  if (!panel || !sumEl || !grid || !reward) return;
  const parts = [
    `<strong style="color:var(--gold-bright)">+${(reward.duel_points || 0).toLocaleString()} DP</strong>`,
    `<strong style="color:#fbbf24">+${(reward.card_dust || 0).toLocaleString()} CP</strong>`,
  ];
  if (reward.duelist_xp > 0) parts.push(`<strong style="color:var(--cyan)">+${reward.duelist_xp.toLocaleString()} XP</strong>`);
  const loc = [reward.zone_name, reward.subzone_name].filter(Boolean).join(' — ');
  const lvlNote = reward.leveled_up ? ` • 🎉 LEVEL UP → Lv.${reward.new_duelist_level}!` : '';
  sumEl.innerHTML = `${loc ? `<strong>${escapeHtml(loc)}</strong> (${reward.hours_elapsed}h)${reward.is_spotlight ? ' 🔥' : ''}: ` : ''}${parts.join(' • ')}${lvlNote}`;

  const dropped = reward.dropped_cards || [];
  grid.innerHTML = '';
  if (!dropped.length) {
    grid.innerHTML = '<div class="muted" style="font-size:0.78rem;">No card dropped on this short haul — farm longer or deploy to a 🔥 2x Spotlight sub-zone for faster card drops!</div>';
  } else {
    dropped.forEach(c => {
      const rar = c.rarity || 'Common';
      const el = document.createElement('div');
      el.className = `ygo-card ${rarityGlowClass(rar)}`;
      el.innerHTML = `
        <img src="${escapeHtml(c.image_url_small || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(c.name)}" loading="lazy" />
        <div class="card-rarity-row"><span class="rarity-badge ${rarityClass(rar)}">${escapeHtml(rar)}</span></div>
        <div class="name">${escapeHtml(c.name)}</div>
        <div class="meta">${escapeHtml(c.type || '')}</div>
      `;
      el.onclick = () => openCardModal(c);
      grid.appendChild(el);
    });
  }
  panel.classList.remove('hidden');
}

document.getElementById('closeLastHaulBtn')?.addEventListener('click', () => {
  document.getElementById('farmLastHaulPanel')?.classList.add('hidden');
});

async function loadFarmStatus() {
  const st = await api('/farm/status');
  farmStatusCache = st;
  const box = document.getElementById('farmStatusBox');
  const titleEl = document.getElementById('farmHeroTitle');
  const progEl = document.getElementById('farmProgressSection');
  const spotBadge = document.getElementById('farmSpotlightBadge');
  const stopBtn = document.getElementById('stopFarmBtn');
  const ratesBadge = document.getElementById('farmRatesBadge');

  if (!st || !st.active || !st.session) {
    farmActiveZoneId = 0;
    farmActiveSubZoneId = 0;
    hudFarmStart = null;
    if (titleEl) titleEl.textContent = '🏰 DUELIST KINGDOM EXPEDITION';
    if (box) box.textContent = 'No active Expedition — deploy to a Duelist Kingdom Act below to earn DP, Card Dust, XP & Cards while offline.';
    if (progEl) progEl.classList.add('hidden');
    if (spotBadge) spotBadge.classList.add('hidden');
    if (stopBtn) stopBtn.classList.add('hidden');
    tickFarmDock();
    return;
  }

  const s = st.session;
  farmActiveZoneId = s.zone_id;
  farmActiveSubZoneId = s.subzone_id || 0;
  activeZoneId = s.zone_id;
  hudFarmStart = new Date(s.last_collected);
  hudFarmSpeed = s.effective_speed || s.zone_base_speed || 1.0;
  hudFarmCapHrs = s.offline_cap_hours || 12;

  if (titleEl) titleEl.textContent = `🏰 ${s.zone_name || ('Act #' + s.zone_id)}${s.subzone_name ? ' — ' + s.subzone_name : ''}`;
  if (box) {
    const focusTxt = s.archetype_focus ? ` • Drop Focus: <strong style="color:var(--cyan)">${escapeHtml(s.archetype_focus)}</strong>` : '';
    const npcTxt = s.npc_name ? ` • Duelist: <strong>${escapeHtml(s.npc_name)}</strong>` : '';
    box.innerHTML = `${escapeHtml(s.story_arc || '')}${npcTxt}${focusTxt} • Offline Cap: <strong>${s.offline_cap_hours}h</strong>`;
  }
  if (ratesBadge) {
    const bonusParts = [`⚡ ${s.effective_speed}x Speed`];
    if (s.vip_dp_bonus_pct > 0) bonusParts.push(`👑 VIP +${s.vip_dp_bonus_pct}% DP`);
    if (s.is_spotlight) bonusParts.push('🔥 Spotlight +50% DP / 2x Drops');
    ratesBadge.textContent = bonusParts.join(' • ');
  }
  if (spotBadge) spotBadge.classList.toggle('hidden', !s.is_spotlight);
  if (progEl) progEl.classList.remove('hidden');
  if (stopBtn) stopBtn.classList.remove('hidden');
  tickFarmDock();
}

async function collectIdleFarmRewards() {
  if (farmCollecting) return;
  if (!farmStatusCache?.active && !hudFarmStart) {
    try { await loadFarmStatus(); } catch {}
  }
  if (!farmStatusCache?.active && !hudFarmStart) {
    playSFX('error');
    toast('No active Expedition — click DEPLOY on a Duelist Kingdom Act below first!');
    switchTab('idlefarm');
    return;
  }
  farmCollecting = true;
  const mainBtn = document.getElementById('collectFarmBtn');
  const dockBtn = document.getElementById('dockCollectBtn');
  if (mainBtn) { mainBtn.disabled = true; setStableText(mainBtn, '⏳ Collecting...'); }
  if (dockBtn) { dockBtn.disabled = true; setStableText(dockBtn, '⏳...'); }
  try {
    const { reward } = await api('/farm/collect', 'POST', {});
    playSFX(reward.dropped_cards?.length ? 'victory' : 'packTear');
    renderLastFarmHaul(reward);
    const cardMsg = reward.dropped_cards?.length ? `, +${reward.dropped_cards.length} Card(s)` : '';
    const xpMsg = reward.duelist_xp > 0 ? `, +${reward.duelist_xp} XP` : '';
    const lvlMsg = reward.leveled_up ? ` 🎉 LEVEL ${reward.new_duelist_level}!` : '';
    toast(`🌾 Collected +${reward.duel_points} DP, +${reward.card_dust} CP${xpMsg}${cardMsg}!${lvlMsg}`);
    await Promise.all([refreshHUD(), loadFarmStatus(), loadDailyQuests()]);
    if (reward.dropped_cards?.length) loadMyCards();
    if (reward.leveled_up) { loadZones(); window.PvEHub?.loadAnimeDuelists?.(); }
    window.ContentTimers?.sync?.();
  } catch (e) {
    playSFX('error');
    toast(e.message || 'Could not collect rewards yet.');
  } finally {
    farmCollecting = false;
    tickFarmDock();
  }
}

document.getElementById('collectFarmBtn').onclick = () => collectIdleFarmRewards();

document.getElementById('stopFarmBtn')?.addEventListener('click', async (e) => {
  const stopBtnEl = e.currentTarget;
  const ok = await dwConfirm({
    title: 'Recall AFK Expedition',
    message: 'Recall your active Expedition? Any accrued rewards will be collected automatically.',
    okLabel: 'Recall Expedition',
  });
  if (!ok) return;
  await withBtnLoading(stopBtnEl, async () => {
    try {
      const r = await api('/farm/stop', 'POST', {});
      playSFX('click');
      if (r.auto_collected) {
        renderLastFarmHaul(r.auto_collected);
        toast(`Expedition recalled & collected +${r.auto_collected.duel_points} DP!`);
      } else {
        toast('AFK expedition recalled.');
      }
      await Promise.all([refreshHUD(), loadFarmStatus()]);
      loadZones();
      window.ContentTimers?.sync?.();
    } catch (err) { playSFX('error'); toast(err.message); }
  });
});

let phaseSequenceTimers = [];
let phaseFlashHideTimer = null;
let lastRenderedDuelId = '';
let lastRenderedTurn = 0;
let lastRenderedPhase = '';
let lastRenderedHandCount = 0;

const PHASE_LABELS = {
  DP:  { icon: '🃏', en: 'DRAW PHASE',    pt: 'FASE DE COMPRA',    es: 'FASE DE ROBO',      shortEn: 'Draw',    shortPt: 'Compra',      shortEs: 'Robo' },
  SP:  { icon: '⏳', en: 'STANDBY PHASE', pt: 'FASE DE APOIO',     es: 'FASE DE APOIO',     shortEn: 'Standby', shortPt: 'Apoio',       shortEs: 'Espera' },
  MP1: { icon: '✨', en: 'MAIN PHASE 1',  pt: 'FASE PRINCIPAL 1',  es: 'FASE PRINCIPAL 1',  shortEn: 'Main 1',  shortPt: 'Principal 1', shortEs: 'Principal 1' },
  BP:  { icon: '⚔️', en: 'BATTLE PHASE',  pt: 'FASE DE BATALHA',   es: 'FASE DE BATALLA',   shortEn: 'Battle',  shortPt: 'Batalha',     shortEs: 'Batalla' },
  MP2: { icon: '✨', en: 'MAIN PHASE 2',  pt: 'FASE PRINCIPAL 2',  es: 'FASE PRINCIPAL 2',  shortEn: 'Main 2',  shortPt: 'Principal 2', shortEs: 'Principal 2' },
  EP:  { icon: '🌙', en: 'END PHASE',     pt: 'FASE FINAL',        es: 'FASE FINAL',        shortEn: 'End',     shortPt: 'Final',       shortEs: 'Final' },
};

function clearPhaseSequenceTimers() {
  phaseSequenceTimers.forEach(id => clearTimeout(id));
  phaseSequenceTimers = [];
  if (phaseFlashHideTimer) { clearTimeout(phaseFlashHideTimer); phaseFlashHideTimer = null; }
  document.getElementById('duelPhaseFlash')?.classList.add('hidden');
}

function showPhaseFlash(phaseCode, turnNum) {
  const el = document.getElementById('duelPhaseFlash');
  if (!el) return;
  const meta = PHASE_LABELS[phaseCode];
  if (!meta) return;
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
  const txt = lang.startsWith('pt') ? meta.pt : lang.startsWith('es') ? meta.es : meta.en;
  el.className = `duel-phase-flash ph-${phaseCode}`;
  el.textContent = `${meta.icon} ${txt}${turnNum ? ` • T${turnNum}` : ''}`;
  // Re-trigger CSS animation cleanly
  void el.offsetWidth;
  if (phaseFlashHideTimer) clearTimeout(phaseFlashHideTimer);
  phaseFlashHideTimer = setTimeout(() => el.classList.add('hidden'), 680);
}

function setDuelPhaseRibbon(phaseCode, animateBanner = false, turnNum = 0) {
  const ribbon = document.getElementById('duelPhaseRibbon');
  if (!ribbon) return;
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
  const isPT = lang.startsWith('pt');
  const isES = lang.startsWith('es');
  if (turnNum > 0) {
    const tPill = document.getElementById('arenaTurnPill');
    if (tPill) tPill.textContent = `T${turnNum}`;
  }
  ribbon.querySelectorAll('.ph-step').forEach(el => {
    const code = el.dataset.ph;
    const meta = PHASE_LABELS[code];
    if (meta) {
      el.textContent = isPT ? meta.shortPt : (isES ? meta.shortEs : meta.shortEn);
    }
    const isMatch = code === phaseCode;
    if (isMatch && el.classList.contains('active')) {
      el.classList.remove('active');
      void el.offsetWidth;
    }
    el.classList.toggle('active', isMatch);
  });
  if (animateBanner) showPhaseFlash(phaseCode, turnNum);
}

function animateDuelPhaseTransition(duelId, turn, targetPhase, fast = false) {
  const isNewDuel = duelId !== lastRenderedDuelId;
  const isNewTurn = !isNewDuel && turn > lastRenderedTurn;
  const isPhaseSwitch = !isNewDuel && !isNewTurn && targetPhase !== lastRenderedPhase;

  lastRenderedDuelId = duelId;
  lastRenderedTurn = turn;
  lastRenderedPhase = targetPhase;

  if (!isNewDuel && !isNewTurn && !isPhaseSwitch) {
    setDuelPhaseRibbon(targetPhase, false, turn);
    return;
  }

  clearPhaseSequenceTimers();
  const stepMs = fast ? 120 : 190;
  let seq = [];
  if (isNewDuel) {
    seq = ['DP', 'SP', targetPhase];
  } else if (isNewTurn) {
    seq = ['EP', 'DP', 'SP', targetPhase];
  } else {
    seq = [targetPhase];
  }

  seq.forEach((ph, idx) => {
    const delay = idx * stepMs;
    const isFinal = idx === seq.length - 1;
    const tid = setTimeout(() => {
      setDuelPhaseRibbon(ph, isFinal, turn);
    }, delay);
    phaseSequenceTimers.push(tid);
  });
}

function updateLPBars(pLP, oLP, oppName) {
  if (oppName) document.getElementById('oppNameVal').textContent = oppName.toUpperCase();
  const pValEl = document.getElementById('playerLPVal');
  const oValEl = document.getElementById('oppLPVal');
  pValEl.textContent = `${pLP} LP`;
  oValEl.textContent = `${oLP} LP`;
  pValEl.classList.toggle('lp-critical', pLP > 0 && pLP <= 2000);
  oValEl.classList.toggle('lp-critical', oLP > 0 && oLP <= 2000);
  document.getElementById('playerLPBar').style.width = `${Math.max(0, Math.min(100, (pLP / 8000) * 100))}%`;
  document.getElementById('oppLPBar').style.width = `${Math.max(0, Math.min(100, (oLP / 8000) * 100))}%`;
}

let clashHideTimer = null;
let manualFxTimers = [];

function clearPendingDuelFX() {
  manualFxTimers.forEach(id => clearTimeout(id));
  manualFxTimers = [];
  clearPhaseSequenceTimers();
  try { window.CardFX?.clear?.(); } catch (_) {}
  clearTimeout(clashHideTimer);
  clearTimeout(waveHideTimer);
  document.getElementById('battleClashBanner')?.classList.add('hidden');
  document.getElementById('floatingDmg')?.classList.add('hidden');
  document.getElementById('attackBeam')?.classList.add('hidden');
  document.getElementById('fieldFxOverlay')?.classList.add('hidden');
  document.getElementById('duelStage')?.classList.remove('shake');
}

function triggerDuelFX(text, dmg, heavy) {
  const banner = document.getElementById('battleClashBanner');
  const dmgEl = document.getElementById('floatingDmg');
  const stage = document.getElementById('duelStage');
  banner.textContent = window.DW_I18N ? window.DW_I18N.tDuelLog(text) : text;
  banner.classList.remove('hidden');
  if (dmg > 0) {
    dmgEl.textContent = `-${dmg}`;
    dmgEl.classList.remove('hidden');
    void dmgEl.offsetWidth;
  } else {
    dmgEl.classList.add('hidden');
  }
  if (heavy) {
    stage.classList.remove('shake');
    void stage.offsetWidth;
    stage.classList.add('shake');
  }
  clearTimeout(clashHideTimer);
  clashHideTimer = setTimeout(() => {
    banner.classList.add('hidden');
    dmgEl.classList.add('hidden');
    document.getElementById('attackBeam')?.classList.add('hidden');
    stage.classList.remove('shake');
  }, 1450);
}

document.getElementById('duelOutcomeOverlay').onclick = () => {
  document.getElementById('duelOutcomeOverlay').classList.add('hidden');
};

function animateSlot(slotId, cls) {
  const el = document.getElementById(slotId)?.querySelector('.summoned-card');
  if (!el) return;
  el.classList.remove('lunge-up', 'lunge-down', 'hit-flash', 'tribute-burst');
  void el.offsetWidth;
  el.classList.add(cls);
}

let waveHideTimer = null;
function triggerFieldWave(cls) {
  const fx = document.getElementById('fieldFxOverlay');
  if (!fx) return;
  fx.className = `field-fx-overlay ${cls}`;
  void fx.offsetWidth;
  clearTimeout(waveHideTimer);
  waveHideTimer = setTimeout(() => fx.classList.add('hidden'), 560);
}

const YOU_MON_SLOTS = ['youSlot2', 'youSlot1', 'youSlot3', 'youSlot0', 'youSlot4'];
const OPP_MON_SLOTS = ['oppSlot2', 'oppSlot1', 'oppSlot3', 'oppSlot0', 'oppSlot4'];
const YOU_ST_SLOTS  = ['youST2', 'youST1', 'youST3', 'youST0', 'youST4'];
const OPP_ST_SLOTS  = ['oppST2', 'oppST1', 'oppST3', 'oppST0', 'oppST4'];

function clearBoardZones() {
  [...YOU_MON_SLOTS, ...OPP_MON_SLOTS, ...YOU_ST_SLOTS, ...OPP_ST_SLOTS].forEach(id => {
    const el = document.getElementById(id);
    if (el) el.innerHTML = '';
  });
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
  const fldLbl = lang.startsWith('pt') || lang.startsWith('es') ? 'CAMPO' : 'FIELD';
  const fs = document.getElementById('youFieldSpell');
  if (fs) fs.innerHTML = `<span class="z-lbl">${fldLbl}</span>`;
  const oppFs = document.getElementById('oppFieldSpell');
  if (oppFs) oppFs.innerHTML = `<span class="z-lbl">${fldLbl}</span>`;
}

// Safe SFX wrapper — audio can NEVER throw or block gameplay
function playSFX(name) {
  try { window.DuelSFX?.[name]?.(); } catch {}
}

// ==================== DUEL BOARD ZOOM & CARD INSPECTOR ====================
let boardZoom = 1.0;
let boardTilt3D = true;

function applyBoardCamera(doSfx = true) {
  const field = document.getElementById('holoField');
  const valEl = document.getElementById('boardZoomVal');
  const tiltBtn = document.getElementById('boardTiltToggleBtn');
  if (field) {
    field.style.setProperty('--board-zoom', boardZoom.toFixed(2));
    field.style.setProperty('--board-tilt', boardTilt3D ? '11deg' : '0deg');
  }
  if (valEl) valEl.textContent = `${Math.round(boardZoom * 100)}%`;
  if (tiltBtn) tiltBtn.textContent = boardTilt3D ? '📐 3D' : '📐 2D';
  if (doSfx) playSFX('zoom');
}

document.getElementById('boardZoomInBtn')?.addEventListener('click', () => {
  boardZoom = Math.min(1.45, +(boardZoom + 0.15).toFixed(2));
  applyBoardCamera(true);
});
document.getElementById('boardZoomOutBtn')?.addEventListener('click', () => {
  boardZoom = Math.max(0.75, +(boardZoom - 0.15).toFixed(2));
  applyBoardCamera(true);
});
document.getElementById('boardZoomResetBtn')?.addEventListener('click', () => {
  boardZoom = 1.0;
  boardTilt3D = true;
  applyBoardCamera(true);
});
document.getElementById('boardTiltToggleBtn')?.addEventListener('click', () => {
  boardTilt3D = !boardTilt3D;
  applyBoardCamera(true);
});
document.getElementById('holoField')?.addEventListener('wheel', (e) => {
  if (!e.ctrlKey) return;
  e.preventDefault();
  boardZoom = Math.max(0.75, Math.min(1.45, +(boardZoom + (e.deltaY < 0 ? 0.1 : -0.1)).toFixed(2)));
  applyBoardCamera(false);
}, { passive: false });

let currentPreviewCard = null;
let currentModalCard = null;
const cardI18nCache = new Map();
const cardI18nInflight = new Set();

function formatLocalizedCardMeta(c, includeArchetype = false) {
  const tr = (v) => (v && window.DW_I18N ? window.DW_I18N.tText(v) : v);
  const parts = [tr(c.type), tr(c.attribute), tr(c.race)];
  if (includeArchetype && c.archetype) parts.push(c.archetype);
  if (!includeArchetype && c.level) parts.push(`Lv.${c.level}`);
  return parts.filter(Boolean).join(' • ');
}

function hydrateCardFromI18nCache(c) {
  if (!c || !c.id) return;
  const cached = cardI18nCache.get(c.id);
  if (!cached) return;
  if (!c.desc && cached.desc) c.desc = cached.desc;
  if (!c.desc_pt && cached.desc_pt) c.desc_pt = cached.desc_pt;
  if (!c.desc_es && cached.desc_es) c.desc_es = cached.desc_es;
  if (!c.image_url && cached.image_url) c.image_url = cached.image_url;
  if (!c.attribute && cached.attribute) c.attribute = cached.attribute;
  if (!c.race && cached.race) c.race = cached.race;
  if (c.atk == null && cached.atk != null) { c.atk = cached.atk; c.def = cached.def; c.level = cached.level; }
}

function ensureCardLocalizedClient(c, onUpdated) {
  if (!c || !c.id || c.id <= 0) return;
  hydrateCardFromI18nCache(c);
  const lang = window.DW_I18N ? window.DW_I18N.getLang() : 'en';
  const missingDesc = !c.desc || (lang === 'pt-BR' && !c.desc_pt) || (lang === 'es' && !c.desc_es);
  if (!missingDesc || cardI18nInflight.has(c.id)) return;
  cardI18nInflight.add(c.id);
  api(`/cards/${c.id}`).then((full) => {
    if (!full || !full.id) return;
    cardI18nCache.set(full.id, full);
    hydrateCardFromI18nCache(c);
    if (typeof onUpdated === 'function') onUpdated(c);
  }).catch(() => {}).finally(() => {
    cardI18nInflight.delete(c.id);
  });
}

function positionDuelCardPreview(box, anchorEl) {
  const stage = document.getElementById('duelStage');
  const inArena = !!(stage && anchorEl && stage.contains(anchorEl) && window.innerWidth >= 980);
  box.classList.toggle('arena-docked', inArena);

  const pad = 12;
  const sidebar = document.getElementById('mainSidebar');
  const minLeft = (sidebar && sidebar.getBoundingClientRect().width > 0)
    ? Math.round(sidebar.getBoundingClientRect().right + pad)
    : pad;

  const stageRect = (stage && stage.getBoundingClientRect().width > 0)
    ? stage.getBoundingClientRect()
    : null;

  if (inArena && stageRect) {
    // YGOIdle-style Middle-Left Docked Card Inspector: stays cleanly between top-left controls and bottom-left player plate
    const dockedW = 344;
    const dockedH = 208;
    const left = Math.max(minLeft, Math.round(stageRect.left + 14));
    const minTop = Math.round(stageRect.top + 106);
    const maxTop = Math.max(minTop, Math.round(stageRect.bottom - dockedH - 132));
    const midTop = Math.round(stageRect.top + (stageRect.height - dockedH) / 2);
    const top = Math.max(pad, Math.min(window.innerHeight - dockedH - pad, Math.max(minTop, Math.min(maxTop, midTop))));
    box.style.left = `${Math.min(window.innerWidth - dockedW - pad, left)}px`;
    box.style.top = `${top}px`;
    box.style.bottom = 'auto';
    return;
  }

  const prevW = 224;
  const estH = Math.min(430, window.innerHeight - 28);
  const anchor = anchorEl && typeof anchorEl.getBoundingClientRect === 'function'
    ? anchorEl.getBoundingClientRect()
    : null;

  let left = minLeft;
  let top = 96;

  if (anchor) {
    const rightSpace = window.innerWidth - anchor.right;
    const leftSpace = anchor.left - minLeft;
    if (stageRect && (window.innerWidth - stageRect.right) >= prevW + pad * 2 && stageRect.contains(anchorEl)) {
      left = stageRect.right + pad;
    } else if (rightSpace >= prevW + pad * 2) {
      left = anchor.right + pad;
    } else if (leftSpace >= prevW + pad * 2) {
      left = anchor.left - prevW - pad;
    } else if (stageRect && stageRect.contains(anchorEl)) {
      left = Math.max(minLeft, stageRect.left + pad);
    } else {
      left = Math.max(minLeft, Math.min(window.innerWidth - prevW - pad, anchor.left));
    }
    top = anchor.top + (anchor.height / 2) - (estH / 2);
  } else if (stageRect) {
    left = (window.innerWidth - stageRect.right) >= prevW + pad * 2
      ? stageRect.right + pad
      : Math.max(minLeft, stageRect.left + pad);
    top = stageRect.top + 16;
  }

  left = Math.max(minLeft, Math.min(window.innerWidth - prevW - pad, left));
  top = Math.max(pad, Math.min(window.innerHeight - estH - pad, top));
  box.style.left = `${Math.round(left)}px`;
  box.style.top = `${Math.round(top)}px`;
  box.style.bottom = 'auto';
}

function showDuelCardPreview(card, anchorEl = null) {
  const box = document.getElementById('duelCardPreview');
  if (!box || !card) return;
  currentPreviewCard = card;
  hydrateCardFromI18nCache(card);
  document.getElementById('previewCardImg').src = card.image_url || card.image_url_small || 'assets/card-back.jpg?v=ygo';
  document.getElementById('previewCardName').textContent = card.name || 'Card';
  document.getElementById('previewCardMeta').textContent = formatLocalizedCardMeta(card, false);
  const statsEl = document.getElementById('previewCardStats');
  if (statsEl) {
    if (card.atk != null) {
      const liveAtk = card.effective_atk != null ? card.effective_atk : card.atk;
      statsEl.innerHTML = `<span class="dcp-pill atk">⚔ ATK ${Number(liveAtk)}</span><span class="dcp-pill def">🛡 DEF ${card.def ?? '?'}</span>`;
    } else {
      statsEl.textContent = '';
    }
  }
  document.getElementById('previewCardDesc').textContent = window.DW_I18N
    ? window.DW_I18N.cardDesc(card)
    : (card.desc || (card.position ? `Battle Position: ${card.position}${card.face_down ? ' (Face-Down)' : ''}` : ''));
  positionDuelCardPreview(box, anchorEl);
  box.classList.remove('hidden');
  ensureCardLocalizedClient(card, (updated) => {
    if (currentPreviewCard === updated && !box.classList.contains('hidden')) {
      document.getElementById('previewCardMeta').textContent = formatLocalizedCardMeta(updated, false);
      document.getElementById('previewCardDesc').textContent = window.DW_I18N ? window.DW_I18N.cardDesc(updated) : (updated.desc || '');
    }
  });
}

function hideDuelCardPreview() {
  currentPreviewCard = null;
  document.getElementById('duelCardPreview')?.classList.add('hidden');
}

function bindCardZoom(el, card, zoomBtnEl) {
  if (!el || !card) return;
  el.addEventListener('mouseenter', () => showDuelCardPreview(card, el));
  el.addEventListener('mouseleave', hideDuelCardPreview);
  el.addEventListener('contextmenu', (e) => {
    e.preventDefault();
    e.stopPropagation();
    hideDuelCardPreview();
    openCardModal(card);
  });
  if (zoomBtnEl) {
    zoomBtnEl.addEventListener('click', (e) => {
      e.stopPropagation();
      hideDuelCardPreview();
      openCardModal(card);
    });
  }
}

// Plays ONLY animations, beams, banners & rich Duel Action SFX (never overwrites Manual PvE board DOM!)
function playDuelEventFX(ev, youSlot, oppSlot, updateSlotsForAuto = false) {
  const beam = document.getElementById('attackBeam');
  const dmg = ev.damage || 0;
  const isPlayer = ev.actor === 'player';
  const details = ev.details || '';

  if (updateSlotsForAuto) {
    if (ev.card && ev.action !== 'trap_set') {
      renderSummonedOnSlot(youSlot, { name: ev.card, image_url_small: ev.card_image, atk: ev.card_atk || null }, false);
    }
    if (ev.opp_card) {
      renderSummonedOnSlot(oppSlot, { name: ev.opp_card, image_url_small: ev.opp_card_image, atk: ev.opp_card_atk || null }, true);
    }
  }

  if (ev.action === 'attack' || ev.action === 'direct_attack' || ev.action === 'trap_chain') {
    setDuelPhaseRibbon('BP');
  } else if (ev.action === 'system' && /drew/i.test(details)) {
    setDuelPhaseRibbon('DP');
  } else if (ev.action === 'summon' || ev.action === 'tribute_summon' || ev.action === 'spell' || ev.action === 'trap_set') {
    setDuelPhaseRibbon('MP1');
  }

  if (ev.action === 'tribute_summon') {
    playSFX('tributeSummon');
    animateSlot(isPlayer ? youSlot : oppSlot, 'tribute-burst');
    triggerDuelFX(`★ TRIBUTE SUMMON: ${ev.card}`, 0, true);
  } else if (ev.action === 'summon') {
    if (/Set\s/i.test(details) && /face-down/i.test(details)) {
      playSFX('cardSet');
    } else if (/switched|Flip/i.test(details)) {
      playSFX('changePos');
    } else {
      playSFX('summon');
    }
    animateSlot(isPlayer ? youSlot : oppSlot, 'lunge-up');
    triggerDuelFX(`⚔️ ${ev.card || ev.opp_card || 'SUMMON'}`, 0, false);
  } else if (ev.action === 'trap_set') {
    playSFX('cardSet');
    triggerDuelFX(`🟣 SET TRAP`, 0, false);
  } else if (ev.action === 'spell') {
    playSFX('spellActivate');
    if (/Dark Hole|Raigeki|Fissure|Destroyed/i.test(details)) setTimeout(() => playSFX('destroy'), 150);
    if (/Drew \d+ cards/i.test(details)) setTimeout(() => playSFX('cardDraw'), 140);
    if (dmg > 0) setTimeout(() => playSFX('lpDrop'), 180);
    triggerFieldWave('spell-wave');
    const isDestroy = /Dark Hole|Raigeki|Fissure|Destroyed|Destroy/i.test(details);
    const isHeal = /Heal|Recover|\+\d+\s*LP/i.test(details);
    const isBuff = /ATK|Equip|Boost|gains?\s*\+/i.test(details);
    const isDraw = /Drew\s+\d+|Draw/i.test(details);
    const effKind = isDestroy ? 'destroy' : isHeal ? 'heal' : isBuff ? 'buff' : 'spell';
    const effLbl = isDestroy ? '💥 DESTRÓI'
      : isHeal ? '💚 +LP'
      : isBuff ? '▲ BUFF'
      : isDraw ? '🃏 COMPRA'
      : (dmg > 0 ? `✨ -${dmg} LP` : '✨ EFEITO');
    const srcEl = isPlayer ? (YOU_ST_SLOTS[0] || youSlot) : (OPP_ST_SLOTS[0] || oppSlot);
    const dstEl = (isHeal || isBuff || isDraw)
      ? (isPlayer ? (isHeal ? 'playerLPBar' : youSlot) : (isHeal ? 'oppLPBar' : oppSlot))
      : (isPlayer ? oppSlot : youSlot);
    window.CardFX?.arrow?.(srcEl, dstEl, { kind: effKind, label: effLbl, fast: !!manualAutoOn });
    triggerDuelFX(`✨ SPELL: ${ev.card}`, dmg, dmg >= 500 || /Destroyed/i.test(details));
  } else if (ev.action === 'trap_chain') {
    playSFX('trapActivate');
    setTimeout(() => playSFX('destroy'), 160);
    if (dmg > 0) setTimeout(() => playSFX('lpDrop'), 210);
    triggerFieldWave('trap-chain-fx');
    beam.className = 'attack-beam';
    void beam.offsetWidth;
    animateSlot(oppSlot, 'hit-flash');
    window.CardFX?.arrow?.(isPlayer ? YOU_ST_SLOTS[0] : OPP_ST_SLOTS[0], isPlayer ? oppSlot : youSlot, {
      kind: 'trap',
      label: dmg > 0 ? `🟣 TRAP -${dmg}` : '🟣 COUNTER',
      fast: !!manualAutoOn,
    });
    triggerDuelFX(`⚡ CHAIN LINK 2: ${ev.card}!`, dmg, true);
  } else if (ev.action === 'synergy') {
    playSFX('spellActivate');
    triggerDuelFX(`✦ SYNERGY ACTIVE`, 0, false);
  } else if (ev.action === 'direct_attack') {
    beam.className = `attack-beam ${isPlayer ? '' : 'opp-beam'}`;
    void beam.offsetWidth;
    playSFX('directAttack');
    if (dmg > 0) setTimeout(() => playSFX('lpDrop'), 170);
    animateSlot(isPlayer ? youSlot : oppSlot, isPlayer ? 'lunge-up' : 'lunge-down');
    window.CardFX?.arrow?.(isPlayer ? youSlot : oppSlot, isPlayer ? 'oppLPBar' : 'playerLPBar', {
      kind: 'direct',
      label: dmg > 0 ? `💥 DIRETO -${dmg}` : '💥 DIRETO',
      fast: !!manualAutoOn,
    });
    triggerDuelFX(`💥 DIRECT ATTACK: ${ev.card || ev.opp_card || ''}`, dmg, true);
  } else if (ev.action === 'attack') {
    beam.className = `attack-beam ${isPlayer ? '' : 'opp-beam'}`;
    void beam.offsetWidth;
    playSFX('attack');
    if (/destroyed|Double KO/i.test(details)) setTimeout(() => playSFX('destroy'), 130);
    if (dmg > 0) setTimeout(() => playSFX('lpDrop'), 180);
    if (isPlayer) {
      animateSlot(youSlot, 'lunge-up');
      animateSlot(oppSlot, 'hit-flash');
    } else {
      animateSlot(oppSlot, 'lunge-down');
      animateSlot(youSlot, 'hit-flash');
    }
    window.CardFX?.arrow?.(isPlayer ? youSlot : oppSlot, isPlayer ? oppSlot : youSlot, {
      kind: 'attack',
      label: dmg > 0 ? `⚔️ -${dmg} LP` : '⚔️ ATAQUE',
      fast: !!manualAutoOn,
    });
    triggerDuelFX(`⚔️ ${ev.card || ev.opp_card || 'ATTACK'}`, dmg, dmg >= 700);
  } else if (ev.action === 'system' && /drew/i.test(details)) {
    playSFX('turnChange');
    setTimeout(() => playSFX('cardDraw'), 140);
  }
}

// Renders the true, authoritative Yu-Gi-Oh! playmat state for an Auto-Duel event snapshot
function renderAutoBoardSnapshot(b) {
  if (!b) return;
  clearBoardZones();

  // 1. Player Monster Zones (exact active monsters; destroyed/tributed monsters are gone!)
  (b.player_field || []).slice(0, 5).forEach((m, idx) => {
    renderSummonedOnSlot(YOU_MON_SLOTS[idx], m, false);
  });

  // 2. Opponent Monster Zones
  (b.opponent_field || []).slice(0, 5).forEach((m, idx) => {
    renderSummonedOnSlot(OPP_MON_SLOTS[idx], m, true);
  });

  // 3. Player Spell & Trap Zones (face-down card back for set Traps, face-up card art for activating Spells/Traps)
  (b.player_st || []).slice(0, 5).forEach((st, idx) => {
    const el = document.getElementById(YOU_ST_SLOTS[idx]);
    if (!el) return;
    const img = st.face_down ? 'assets/card-back.jpg?v=ygo' : (st.image_url_small || 'assets/card-back.jpg?v=ygo');
    const cls = st.face_down ? 'set-trap-wrap' : 'set-trap-wrap field-spell-card';
    el.innerHTML = `<div class="${cls}" title="${escapeHtml(st.name)}${st.face_down ? ' (Face-Down Set)' : ' (Activated)'}"><img src="${escapeHtml(img)}" class="set-trap-card" alt="" /><button class="zoom-btn-card" title="Zoom Card">🔍</button></div>`;
    const wrap = el.querySelector('.set-trap-wrap');
    if (st.name) bindCardZoom(wrap, st, wrap.querySelector('.zoom-btn-card'));
  });

  // 4. Player Field Spell Zone
  if (b.player_field_spell) {
    const fsEl = document.getElementById('youFieldSpell');
    const fs = b.player_field_spell;
    if (fsEl) {
      fsEl.innerHTML = `<div class="set-trap-wrap field-spell-card" title="Active Field Spell: ${escapeHtml(fs.name)}"><img src="${escapeHtml(fs.image_url_small || 'assets/card-back.jpg?v=ygo')}" class="set-trap-card" alt="" /><button class="zoom-btn-card" title="Zoom Field Spell">🔍</button></div>`;
      const wrap = fsEl.querySelector('.set-trap-wrap');
      bindCardZoom(wrap, fs, wrap.querySelector('.zoom-btn-card'));
    }
  }

  // 5. Live GY & Main Deck Counters
  const yGY = document.getElementById('youGYBadge');
  const oGY = document.getElementById('oppGYBadge');
  const yDeck = document.getElementById('youDeckBadge');
  if (yGY) yGY.textContent = b.player_gy ?? 0;
  if (oGY) oGY.textContent = b.opponent_gy ?? 0;
  if (yDeck) yDeck.textContent = `DECK ${b.deck_left ?? 0}`;
}

let duelRunning = false;
let blitzRunning = false;
let manualActionPending = false;
async function executePvEDuel(fastMode = false) {
  if (duelRunning) return;
  if (manualState && !manualState.finished) {
    toast('Finish or forfeit your active Manual PvE duel first!');
    return;
  }
  duelRunning = true;
  hideDuelCardPreview();
  document.getElementById('manualHandTray').classList.add('hidden');
  clearBoardZones();
  try {
    playSFX('summon');
    document.getElementById('duelOutcomeOverlay').classList.add('hidden');
    const difficulty = document.getElementById('duelDifficultySelect')?.value || 'normal';
    const { duel } = await api('/duels/pve', 'POST', { zone_id: activeZoneId, subzone_id: activeSubZoneId, difficulty });
    const logEl = document.getElementById('duelLog');
    const beam = document.getElementById('attackBeam');
    updateLPBars(8000, 8000, duel.opponent_name);
    const startLine = `⚔️ DUEL START vs ${duel.opponent_name}!${duel.archetype_bonus ? ` [SYNERGY: ${duel.archetype_bonus}]` : ''}`;
    logEl.textContent = (window.DW_I18N ? window.DW_I18N.tDuelLog(startLine) : startLine) + '\n';

    for (let i = 0; i < (duel.events || []).length; i++) {
      const ev = duel.events[i];
      const liveSpeedVal = parseInt(document.getElementById('duelSpeedSelect')?.value || '280', 10);
      const baseStepMs = liveSpeedVal >= 240 ? 1100 : 620;
      const stepDelay = fastMode ? Math.round(baseStepMs * 0.5) : baseStepMs;
      await new Promise(r => setTimeout(r, stepDelay));
      updateLPBars(ev.player_lp, ev.opponent_lp);
      if (ev.board) {
        renderAutoBoardSnapshot(ev.board);
        const pSlot = YOU_MON_SLOTS[Math.max(0, Math.min(4, ev.board.player_slot_idx || 0))];
        const oSlot = OPP_MON_SLOTS[Math.max(0, Math.min(4, ev.board.opp_slot_idx || 0))];
        playDuelEventFX(ev, pSlot, oSlot, false);
      } else {
        playDuelEventFX(ev, YOU_MON_SLOTS[0], OPP_MON_SLOTS[0], true);
      }
      const rawEvLine = `[T${ev.turn}] ${ev.details}`;
      logEl.textContent += (window.DW_I18N ? window.DW_I18N.tDuelLog(rawEvLine) : rawEvLine) + '\n';
      logEl.scrollTop = logEl.scrollHeight;
    }

    beam.classList.add('hidden');
    document.getElementById('battleClashBanner').classList.add('hidden');
    document.getElementById('floatingDmg').classList.add('hidden');
    updateLPBars(duel.player_lp_left, duel.opponent_lp_left, duel.opponent_name);

    const outEl = document.getElementById('duelOutcomeOverlay');
    outEl.className = `duel-outcome ${duel.player_won ? '' : 'defeat'}`;
    document.getElementById('outcomeTitle').textContent = duel.player_won ? 'VICTORY' : 'DEFEAT';
    const dropTxt = duel.card_dropped ? ` • 🎁 CARD DROP: ${duel.card_dropped.name}!` : '';
    document.getElementById('outcomeSub').textContent = `+${duel.dp_awarded} DP • +${duel.xp_awarded} XP • Lv.${duel.new_duelist_level}${dropTxt}`;
    if (duel.player_won) window.DuelSFX.victory(); else window.DuelSFX.defeat();
    if (duel.card_dropped) toast(`🎁 Duel Victory Drop: ${duel.card_dropped.name}!`);

    logEl.textContent += `\n=== ${duel.player_won ? '🏆 VICTORY' : '💀 DEFEAT'} (${duel.turns_played} turns) ===\n+${duel.dp_awarded} DP | +${duel.xp_awarded} XP (Lv.${duel.new_duelist_level})${dropTxt}\n`;
    logEl.scrollTop = logEl.scrollHeight;
    refreshHUD(); loadDailyQuests();
    return duel;
  } catch (e) { toast(e.message); return null; }
  finally { duelRunning = false; }
}

// Legacy Auto-Duel loop replaced by unified PvE Start Duel + Auto-Duel Switch with Auto-Pause (see below)

// ==================== MANUAL PvE DUEL MODE (OFFICIAL TCG RULES) ====================
let manualState = null;
let selectedTargetSlot = 0;

function renderManualBoard(st, playFX = true) {
  manualState = st;
  if (st && !st.finished && (!bgArenaAutoOutcomeUntil || Date.now() >= bgArenaAutoOutcomeUntil)) {
    const outEl = document.getElementById('duelOutcomeOverlay');
    if (outEl && !outEl.classList.contains('hidden')) outEl.classList.add('hidden');
    if (typeof window.stopOutcomeCountdown === 'function') window.stopOutcomeCountdown();
  }
  hideDuelCardPreview();
  if (selectedTargetSlot >= (st.opponent_field || []).length) selectedTargetSlot = 0;
  updateLPBars(st.player_lp, st.opponent_lp, st.opponent_name);
  document.getElementById('manualHandTray').classList.remove('hidden');
  const endTurnBtn = document.getElementById('manualEndTurnBtn');
  if (endTurnBtn) endTurnBtn.disabled = !!st.finished;
  const forfeitBtn = document.getElementById('manualForfeitBtn');
  if (forfeitBtn) forfeitBtn.disabled = !!st.finished;
  document.getElementById('manualDeckLeft').textContent = `Deck: ${st.deck_remaining}`;
  document.getElementById('youDeckBadge').textContent = `DECK ${st.deck_remaining}`;
  const youDeckNum = document.getElementById('youDeckCountNum');
  if (youDeckNum) youDeckNum.textContent = String(st.deck_remaining ?? 0);
  const oppDeckNum = document.getElementById('oppDeckBadge');
  if (oppDeckNum) {
    const estOppDeck = st.opponent_deck_remaining ?? st.opp_deck_remaining ?? Math.max(0, 35 - Math.max(0, (st.turn || 1) - 1));
    oppDeckNum.textContent = String(estOppDeck);
  }
  const oppHandEl = document.getElementById('oppHandCountVal');
  if (oppHandEl) {
    const estOppHand = st.opponent_hand_count ?? st.opp_hand_count ?? Math.max(1, 5 - Math.min(3, (st.opponent_field || []).length));
    oppHandEl.textContent = String(estOppHand);
  }
  const turnPill = document.getElementById('arenaTurnPill');
  if (turnPill) turnPill.textContent = `T${st.turn || 1}`;
  document.getElementById('youGYBadge').textContent = st.player_gy_count || 0;
  document.getElementById('oppGYBadge').textContent = st.opponent_gy_count || 0;
  document.getElementById('manualGYInfo').textContent = `GY: ${st.player_gy_count || 0} / ${st.opponent_gy_count || 0}`;
  document.getElementById('manualTrapsSet').textContent = `Traps: ${(st.player_traps || []).length}/5`;
  const curLang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const isPT = curLang.startsWith('pt');
  const isES = curLang.startsWith('es');
  const phaseLbl = st.phase === 'BATTLE'
    ? (isPT ? 'Fase de Batalha' : isES ? 'Fase de Batalla' : 'Battle Phase')
    : (isPT ? 'Fase Principal 1' : isES ? 'Fase Principal 1' : 'Main Phase 1');
  const prevDuelIdForFX = lastRenderedDuelId;
  const prevTurnForFX = lastRenderedTurn;
  const prevHandForFX = lastRenderedHandCount;
  const curHandCount = (st.hand || []).length;
  lastRenderedHandCount = curHandCount;

  const targetRibbonPhase = st.finished ? 'EP' : (st.phase === 'BATTLE' ? 'BP' : 'MP1');
  if (playFX && !st.finished) {
    const isNewDuelFX = (st.duel_id || '') !== prevDuelIdForFX;
    const isNewTurnFX = !isNewDuelFX && Number(st.turn || 1) > prevTurnForFX;
    const handGain = !isNewDuelFX ? Math.max(0, curHandCount - prevHandForFX) : 0;
    const hasShuffleEv = (st.last_events || []).some(ev => /shuffl|embaralh/i.test(String(ev.action || '') + ' ' + String(ev.details || '')));
    const outcomeVisible = !document.getElementById('duelOutcomeOverlay')?.classList.contains('hidden');
    if (!outcomeVisible) {
      if (isNewDuelFX) {
        window.CardFX?.shuffle?.({ fast: !!manualAutoOn });
        setTimeout(() => {
          if (manualState && !manualState.finished) window.CardFX?.draw?.(Math.min(5, Math.max(1, curHandCount)), { fast: !!manualAutoOn });
        }, manualAutoOn ? 240 : 420);
      } else {
        if (hasShuffleEv) window.CardFX?.shuffle?.({ fast: !!manualAutoOn });
        if (handGain > 0) {
          window.CardFX?.draw?.(handGain, { fast: !!manualAutoOn });
        } else if (isNewTurnFX) {
          window.CardFX?.draw?.(1, { fast: !!manualAutoOn });
        }
      }
      animateDuelPhaseTransition(st.duel_id || '', Number(st.turn || 1), targetRibbonPhase, !!manualAutoOn);
    }
  } else {
    lastRenderedDuelId = st.duel_id || '';
    lastRenderedTurn = Number(st.turn || 1);
    lastRenderedPhase = targetRibbonPhase;
    setDuelPhaseRibbon(targetRibbonPhase, false, st.turn);
  }
  const fxBadges = [];
  if (st.swords_turns_left > 0) fxBadges.push(`✨ Swords: ${st.swords_turns_left}T`);
  if (st.jinzo_active) fxBadges.push(isPT ? '⚡ JINZO (Armadilhas Bloqueadas)' : '⚡ JINZO (Traps Locked)');
  const atkTxt = st.can_attack_turn
    ? (isPT ? 'Batalha Liberada' : isES ? 'Listo para Batalla' : 'Battle Ready')
    : (isPT ? 'Turno 1 (Sem Ataque)' : isES ? 'Turno 1 (Sin Batalla)' : 'Turn 1 (No Battle Phase)');
  const sumTxt = st.summoned_this_turn
    ? (isPT ? 'Invocação Normal Usada' : isES ? 'Invocación Normal Usada' : 'Normal Summon Used')
    : (isPT ? 'Pode Invocar/Baixar' : isES ? 'Puede Invocar/Colocar' : 'Can Summon/Set');
  document.getElementById('manualTurnInfo').textContent =
    `${isPT || isES ? 'Turno' : 'Turn'} ${st.turn} (${phaseLbl}) • ${atkTxt} • ${sumTxt}${fxBadges.length ? ' • ' + fxBadges.join(' • ') : ''}`;

  clearBoardZones();

  // Render Active Field Spell in official Field Spell Zone (#youFieldSpell)
  if (st.player_field_spell) {
    const fsEl = document.getElementById('youFieldSpell');
    const fs = st.player_field_spell;
    if (fsEl) {
      fsEl.innerHTML = `<div class="set-trap-wrap field-spell-card" title="Active Field Spell: ${escapeHtml(fs.name)}"><img src="${escapeHtml(fs.image_url_small || 'assets/card-back.jpg?v=ygo')}" class="set-trap-card" alt="" /><button class="zoom-btn-card" title="Zoom Field Spell">🔍</button></div>`;
      const wrap = fsEl.querySelector('.set-trap-wrap');
      bindCardZoom(wrap, fs, wrap.querySelector('.zoom-btn-card'));
    }
  }

  // Render Player's 5 Monster Zones (with live EffectiveATK & Ignition Effect ⚡ button)
  (st.player_field || []).forEach((m, idx) => {
    const slotEl = document.getElementById(YOU_MON_SLOTS[idx]);
    if (!slotEl) return;
    const isDef = m.position === 'DEF' || !!m.face_down;
    const liveATK = m.effective_atk ?? (m.atk + (st.spell_buff_atk || 0));
    const statVal = isDef ? `🛡 ${m.def}` : `⚔ ${liveATK}`;
    const canAtt = st.can_attack_turn && !isDef && !m.has_attacked && !st.finished;
    const canPos = st.phase !== 'BATTLE' && m.summoned_on_turn !== st.turn && m.changed_pos_turn !== st.turn && !m.has_attacked && !st.finished;
    const canEff = m.has_ignition && st.phase !== 'BATTLE' && !st.finished;
    const imgSrc = escapeHtml(m.face_down ? 'assets/card-back.jpg?v=ygo' : (m.image_url_small || 'assets/card-back.jpg?v=ygo'));
    slotEl.innerHTML = `<div class="summoned-card ${isDef ? 'def-mode' : ''} ${canAtt ? 'can-attack' : ''}" title="${escapeHtml(m.name)} (${escapeHtml(m.position)}) — Click to Attack, ⚡ for Effect, 🔍 to Zoom, or ⇄ to switch position"><img src="${imgSrc}" alt="" /><div class="summoned-atk ${isDef ? 'is-def' : 'is-atk'}">${statVal}</div><button class="zoom-btn-card" title="Zoom Card">🔍</button>${canPos ? '<button class="pos-btn" title="Switch ATK/DEF">⇄</button>' : ''}${canEff ? '<button class="eff-btn" title="Activate Monster Effect">⚡</button>' : ''}</div>`;
    const cardDiv = slotEl.querySelector('.summoned-card');
    bindCardZoom(cardDiv, m, cardDiv.querySelector('.zoom-btn-card'));
    const posBtn = cardDiv.querySelector('.pos-btn');
    if (posBtn) {
      posBtn.onclick = (e) => {
        e.stopPropagation();
        sendManualAction({ action: 'change_position', slot_index: idx });
      };
    }
    const effBtn = cardDiv.querySelector('.eff-btn');
    if (effBtn) {
      effBtn.onclick = (e) => {
        e.stopPropagation();
        sendManualAction({ action: 'activate_effect', slot_index: idx });
      };
    }
    if (canAtt) {
      cardDiv.onclick = () => {
        window.CardFX?.clearPreviewArrow?.();
        sendManualAction({ action: 'attack', attacker_slot: idx, target_slot: selectedTargetSlot });
      };
      cardDiv.addEventListener('mouseenter', () => {
        if (manualAutoOn || st.finished) return;
        const hasOpp = (st.opponent_field || []).length > 0;
        const dst = hasOpp ? (OPP_MON_SLOTS[selectedTargetSlot] || OPP_MON_SLOTS[0]) : 'oppLPBar';
        window.CardFX?.previewArrow?.(YOU_MON_SLOTS[idx], dst, hasOpp ? '🎯 ALVO' : '💥 DIRETO');
      });
      cardDiv.addEventListener('mouseleave', () => window.CardFX?.clearPreviewArrow?.());
    }
  });

  // Render Player's Real Set Traps (click to Activate on your turn!) + Active Continuous/Equip Spells
  const stCards = [
    ...(st.player_traps || []).map((c, ti) => ({ ...c, _isTrap: true, _trapIdx: ti })),
    ...(st.player_continuous || []).map(c => ({ ...c, _isTrap: false })),
  ].slice(0, 5);
  stCards.forEach((tr, idx) => {
    const slotEl = document.getElementById(YOU_ST_SLOTS[idx]);
    if (!slotEl) return;
    const src = tr._isTrap ? 'assets/card-back.jpg?v=ygo' : (tr.image_url_small || 'assets/card-back.jpg?v=ygo');
    const canFlipTrap = tr._isTrap && tr.summoned_on_turn < st.turn && !st.finished && !st.jinzo_active;
    const lbl = tr._isTrap
      ? `Set Trap: ${tr.name}${canFlipTrap ? ' — Click to Activate!' : ' (Ready next turn)'}`
      : `Active Spell: ${tr.name}`;
    slotEl.innerHTML = `<div class="set-trap-wrap" title="${escapeHtml(lbl)}" style="${canFlipTrap ? 'cursor:pointer;' : ''}"><img src="${escapeHtml(src)}" class="set-trap-card ${tr._isTrap ? '' : 'active-spell-card'}" alt="" /><button class="zoom-btn-card" title="Zoom Card">🔍</button></div>`;
    const wrap = slotEl.querySelector('.set-trap-wrap');
    bindCardZoom(wrap, tr, wrap.querySelector('.zoom-btn-card'));
    if (canFlipTrap) {
      wrap.onclick = () => sendManualAction({ action: 'activate_trap', slot_index: tr._trapIdx });
    }
  });

  // Render Opponent's 5 Monster Zones (hiding face-down cards per official TCG rules!)
  (st.opponent_field || []).forEach((m, idx) => {
    const slotEl = document.getElementById(OPP_MON_SLOTS[idx]);
    if (!slotEl) return;
    const isFD = !!m.face_down;
    const isDef = m.position === 'DEF' || isFD;
    const liveOppATK = m.effective_atk ?? m.atk;
    const statVal = isFD ? '🛡 SET' : (isDef ? `🛡 ${m.def}` : `⚔ ${liveOppATK}`);
    const imgSrc = escapeHtml(isFD ? 'assets/card-back.jpg?v=ygo' : (m.image_url_small || 'assets/card-back.jpg?v=ygo'));
    const tip = isFD ? 'Click to target' : `Click to Target ${escapeHtml(m.name)} • 🔍 to Zoom`;
    slotEl.innerHTML = `<div class="summoned-card opp-card ${isDef ? 'def-mode' : ''} ${idx === selectedTargetSlot ? 'targeted' : ''}" title="${tip}"><img src="${imgSrc}" alt="" /><div class="summoned-atk ${isDef ? 'is-def' : 'is-atk'}">${statVal}</div>${isFD ? '' : '<button class="zoom-btn-card" title="Zoom Card">🔍</button>'}</div>`;
    const cardDiv = slotEl.querySelector('.summoned-card');
    if (!isFD) bindCardZoom(cardDiv, m, cardDiv.querySelector('.zoom-btn-card'));
    cardDiv.onclick = () => {
      selectedTargetSlot = idx;
      playSFX('targetLock');
      renderManualBoard(manualState, false);
    };
  });

  // Render interactive Hand with ATK Summon / DEF Set & Zoom buttons
  const handEl = document.getElementById('manualHandCards');
  handEl.innerHTML = '';
  (st.hand || []).forEach((c, idx) => {
    const isSpell = /Spell/i.test(c.type || '');
    const isTrap = /Trap/i.test(c.type || '');
    const trib = c.level >= 7 ? 2 : (c.level >= 5 ? 1 : 0);
    const monBlockedInBattle = !isSpell && !isTrap && st.phase === 'BATTLE';
    const el = document.createElement('div');
    el.className = `hand-card ${isSpell ? 'spell-card' : (isTrap ? 'trap-card' : '')} ${(st.finished || monBlockedInBattle) ? 'disabled-hand' : ''}`;
    el.innerHTML = `
      <button class="zoom-btn-card" title="Zoom Card">🔍</button>
      <img src="${escapeHtml(c.image_url_small || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(c.name)}" />
      <div class="hc-name">${escapeHtml(c.name)}</div>
      <div class="hc-stat">${!isSpell && !isTrap ? `Lv.${c.level} • ${c.atk}/${c.def}` : escapeHtml(c.type || '')}</div>
      ${isSpell ? '<div class="hc-tag">✨ ACTIVATE</div>' :
        isTrap ? '<div class="hc-tag">🟣 SET TRAP</div>' :
        `<div class="hc-actions"><button class="hc-btn-atk" ${monBlockedInBattle ? 'disabled' : ''}>${trib ? `★${trib}T ATK` : '⚔️ ATK'}</button><button class="hc-btn-def" ${monBlockedInBattle ? 'disabled' : ''}>🛡️ SET</button></div>`}
    `;
    bindCardZoom(el, c, el.querySelector('.zoom-btn-card'));
    if (!st.finished) {
      if (isSpell || isTrap) {
        el.onclick = () => sendManualAction({ action: 'play_card', hand_index: idx });
      } else if (!monBlockedInBattle) {
        el.querySelector('.hc-btn-atk').onclick = (e) => { e.stopPropagation(); sendManualAction({ action: 'play_card', hand_index: idx, position: 'ATK' }); };
        el.querySelector('.hc-btn-def').onclick = (e) => { e.stopPropagation(); sendManualAction({ action: 'play_card', hand_index: idx, position: 'DEF' }); };
      }
    }
    handEl.appendChild(el);
  });

  // Render Extra Deck (Fusion Monsters) badge & on-demand popover
  const extraTray = document.getElementById('manualExtraDeckTray');
  const extraEl = document.getElementById('manualExtraDeckCards');
  const extraCountEl = document.getElementById('manualExtraDeckCount');
  const youExtraBadgeEl = document.getElementById('youExtraBadge');
  const openExtraBtn = document.getElementById('arenaOpenExtraBtn');
  const extraList = st.extra_deck || [];
  if (youExtraBadgeEl) youExtraBadgeEl.textContent = String(extraList.length);
  if (openExtraBtn) {
    openExtraBtn.classList.toggle('hidden', extraList.length === 0 || !!st.finished);
    openExtraBtn.textContent = `🌀 EXTRA (${extraList.length})`;
  }
  if (extraTray && extraEl) {
    if (extraList.length === 0 || st.finished) {
      extraTray.classList.add('hidden');
    }
    if (extraCountEl) extraCountEl.textContent = String(extraList.length);
    extraEl.innerHTML = '';
    extraList.forEach((fc, idx) => {
      const fEl = document.createElement('div');
      fEl.className = `hand-card fusion-card ${st.finished || st.phase === 'BATTLE' ? 'disabled-hand' : ''}`;
      fEl.innerHTML = `
        <button class="zoom-btn-card" title="Zoom Card">🔍</button>
        <img src="${escapeHtml(fc.image_url_small || 'assets/card-back.jpg?v=ygo')}" alt="${escapeHtml(fc.name)}" />
        <div class="hc-name">${escapeHtml(fc.name)}</div>
        <div class="hc-stat">Lv.${fc.level} • ${fc.atk}/${fc.def}</div>
        <div class="hc-tag fusion-tag">🌀 FUSION</div>
      `;
      bindCardZoom(fEl, fc, fEl.querySelector('.zoom-btn-card'));
      if (!st.finished && st.phase !== 'BATTLE') {
        fEl.onclick = () => {
          extraTray.classList.add('hidden');
          sendManualAction({ action: 'fusion_summon', slot_index: idx });
        };
      }
      extraEl.appendChild(fEl);
    });
  }

  // Play ONLY FX/SFX/logs when new events arrive (staggered & tracked so timers never leak across duels!)
  if (playFX) {
    manualFxTimers.forEach(id => clearTimeout(id));
    manualFxTimers = [];
    const logEl = document.getElementById('duelLog');
    const evGapMs = (parseInt(document.getElementById('duelSpeedSelect')?.value || '280', 10) >= 240) ? 520 : 320;
    (st.last_events || []).forEach((ev, i) => {
      if (!st.finished) {
        const tid = setTimeout(() => {
          playDuelEventFX(ev, YOU_MON_SLOTS[0], OPP_MON_SLOTS[selectedTargetSlot] || OPP_MON_SLOTS[0], false);
        }, i * evGapMs);
        manualFxTimers.push(tid);
      }
      const rawEvLine = `[T${ev.turn}] ${ev.details}`;
      logEl.textContent += (window.DW_I18N ? window.DW_I18N.tDuelLog(rawEvLine) : rawEvLine) + '\n';
    });
    logEl.scrollTop = logEl.scrollHeight;
  }

  if (st.finished) {
    const isFarmableDuel = !st.puzzle_id && !st.tower_floor && !st.raid_id && !st.story_mode;
    const keepAutoFarm = manualAutoOn && isFarmableDuel;
    clearPendingDuelFX();
    if (!keepAutoFarm) {
      setManualAutoMode(false, true);
    }
    setMatchPaused(false);
    document.getElementById('manualHandTray').classList.add('hidden');
    if (playFX && isFarmableDuel && typeof window.recordArenaFarmDuel === 'function') {
      window.recordArenaFarmDuel(st, keepAutoFarm);
    }
    if (playFX && typeof window.StoryVN?.onDuelFinished === 'function') {
      window.StoryVN.onDuelFinished(st);
    }
    if (keepAutoFarm && playFX) {
      clearTimeout(window._autoNextDuelTimer);
      const nextMs = Date.now() + 3500;
      if (typeof window.startOutcomeCountdown === 'function') window.startOutcomeCountdown(nextMs);
      window._autoNextDuelTimer = setTimeout(() => {
        if (!manualAutoOn) {
          if (typeof window.stopOutcomeCountdown === 'function') window.stopOutcomeCountdown();
          return;
        }
        if (typeof window.stopOutcomeCountdown === 'function') window.stopOutcomeCountdown();
        document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
        document.getElementById('startDuelBtn')?.click();
      }, 3500);
    } else if (!keepAutoFarm && typeof window.stopOutcomeCountdown === 'function') {
      window.stopOutcomeCountdown();
    }
    const outEl = document.getElementById('duelOutcomeOverlay');
    outEl.className = `duel-outcome ${st.player_won ? '' : 'defeat'}`;
    document.getElementById('outcomeTitle').textContent = st.player_won
      ? (isPT ? 'VITÓRIA' : isES ? 'VICTORIA' : 'VICTORY')
      : (isPT ? 'DERROTA' : isES ? 'DERROTA' : 'DEFEAT');
    let outcomeSub = '';
    if (st.puzzle_id) {
      outcomeSub = st.player_won
        ? (st.first_clear_bonus ? '🧩 Puzzle Solved! +50 SC • +100 Card Dust' : '🧩 Puzzle Solved! (Replay Complete)')
        : '🧩 Puzzle Failed — try again!';
    } else if (st.tower_floor > 0) {
      outcomeSub = st.player_won
        ? `🗼 Floor ${st.tower_floor} Cleared! +${st.dp_awarded} DP`
        : `🗼 Defeated on Floor ${st.tower_floor} • +${st.dp_awarded} DP`;
    } else if (st.raid_id) {
      const dealt = Math.max(0, (st.raid_start_lp || 50000) - (st.opponent_lp || 0));
      outcomeSub = `👹 Dealt ${dealt.toLocaleString()} DMG • +${st.dp_awarded} DP`;
    } else {
      const dropTxt = st.card_dropped ? ` • 🎁 DROP: ${st.card_dropped.name}${st.card_dropped.rarity ? ' [' + st.card_dropped.rarity + ']' : ''}!` : '';
      outcomeSub = `+${st.dp_awarded} DP • +${st.xp_awarded} XP • Lv.${st.new_duelist_level}${dropTxt}`;
    }
    const subEl = document.getElementById('outcomeSub');
    if (subEl) subEl.textContent = outcomeSub;
    if (typeof window.setupDuelOutcomeActions === 'function') {
      window.setupDuelOutcomeActions(st, false);
    }
    if (playFX) {
      playSFX(st.player_won ? 'victory' : 'defeat');
      if (st.card_dropped) toast(`🎁 Manual Duel Drop: ${st.card_dropped.name}!`);
      refreshHUD(); loadDailyQuests();
    }
  }
}

async function sendManualAction(payload, fromAuto = false) {
  if (!manualState || manualState.finished || manualActionPending) return;
  // Taking a manual action while paused automatically unpauses the match cleanly
  if (!fromAuto && matchPaused) {
    setMatchPaused(false);
  }
  manualActionPending = true;
  try {
    const { duel } = await api(`/duels/pve/manual/${manualState.duel_id}/action`, 'POST', payload);
    renderManualBoard(duel);
  } catch (e) { playSFX('error'); toast(e.message); }
  finally { manualActionPending = false; }
}

// ==================== UNIFIED PvE DUEL + AUTO-DUEL SWITCH WITH AUTOMATIC PAUSE (PvE ONLY) ====================
let manualAutoOn = false;
async function checkResumeActiveDuel() {
  try {
    const res = await api('/duels/pve/manual/active');
    if (!res || !res.duel || res.duel.finished) return;
    const d = res.duel;
    if (d.slot === 'arena_auto') return; // Handled exclusively by pollBgArenaAuto()
    bgArenaAutoOutcomeUntil = 0;
    manualState = d;
    matchPaused = false;
    if (d.tower_floor > 0 && typeof window.openFloatingDuel === 'function') {
      window.openFloatingDuel(`🗼 Torre do Milênio — Andar ${d.tower_floor} • ${d.opponent_name}`);
    } else if (d.raid_id && typeof window.openFloatingDuel === 'function') {
      window.openFloatingDuel(`👹 Shadow Boss Raid • ${d.opponent_name}`);
    } else if (d.puzzle_id && typeof window.openFloatingDuel === 'function') {
      window.openFloatingDuel(`🧩 Puzzle • ${d.opponent_name}`);
    } else if (d.story_mode && typeof window.openFloatingDuel === 'function') {
      window.openFloatingDuel(`📖 História • ${d.opponent_name}`);
    } else if (typeof switchTab === 'function') {
      switchTab('farm');
    }
    if (typeof renderManualBoard === 'function') renderManualBoard(d);
    const lang = window.DW_I18N ? window.DW_I18N.getLang() : 'en';
    if (res.auto_mode) {
      toast(lang === 'pt-BR'
        ? '🔄 Duelo salvo recuperado! AUTO retomado de onde parou.'
        : lang === 'es'
          ? '🔄 ¡Duelo guardado recuperado! AUTO reanudado.'
          : '🔄 Saved duel recovered! AUTO resumed where it left off.');
      setManualAutoMode(true, true);
    } else {
      toast(lang === 'pt-BR'
        ? '🔄 Duelo em andamento recuperado! Continue sua jogada.'
        : lang === 'es'
          ? '🔄 ¡Duelo en curso recuperado! Continúa tu turno.'
          : '🔄 In-progress duel recovered! Continue your turn.');
    }
  } catch (_) {}
}

let matchPaused = false;
let manualAutoTimer = null;

function updateAutoSwitchUI() {
  const label = 'AUTO';
  ['manualAutoToggleBtn', 'autoDuelSwitchBtn'].forEach(id => {
    const btn = document.getElementById(id);
    if (!btn) return;
    btn.textContent = label;
    btn.classList.toggle('active', manualAutoOn);
    btn.classList.toggle('auto-on', manualAutoOn);
    btn.title = manualAutoOn ? 'AUTO: ON' : 'AUTO: OFF';
  });
  const pauseBanner = document.getElementById('matchPauseBanner');
  if (typeof window.syncArenaFarmBar === 'function') window.syncArenaFarmBar();
  if (typeof window.syncArenaModeSegment === 'function') window.syncArenaModeSegment();
  const pauseText = document.getElementById('matchPauseText');
  const activeDuel = !!(manualState && !manualState.finished);
  if (pauseBanner) pauseBanner.classList.toggle('hidden', !(matchPaused && activeDuel));
  if (pauseText && matchPaused && activeDuel) {
    pauseText.textContent = manualAutoOn
      ? '⏸ MATCH PAUSED — Auto-Duel switched ON. Click RESUME when ready for the AI to continue!'
      : '⏸ MATCH PAUSED — Auto-Duel switched OFF. Take your time to inspect the board, then click RESUME or play a card!';
  }
}

function setMatchPaused(paused) {
  matchPaused = !!paused;
  if (matchPaused && manualAutoTimer) {
    clearTimeout(manualAutoTimer);
    manualAutoTimer = null;
  }
  updateAutoSwitchUI();
  if (!matchPaused && manualAutoOn && manualState && !manualState.finished) {
    manualAutoTimer = setTimeout(runManualAutoStep, 320);
  }
}

function setManualAutoMode(enabled, silent = false, autoPauseIfInMatch = false) {
  manualAutoOn = !!enabled;
  if (manualAutoTimer) { clearTimeout(manualAutoTimer); manualAutoTimer = null; }
  const inActiveMatch = !!(manualState && !manualState.finished);

  if (inActiveMatch && autoPauseIfInMatch) {
    matchPaused = true;
    updateAutoSwitchUI();
    if (!silent) {
      playSFX('click');
      toast(manualAutoOn
        ? '⏸ Match paused — Auto-Duel switched ON. Click ▶ RESUME when ready!'
        : '⏸ Match paused — Auto-Duel switched OFF. Take your time!');
    }
    return;
  }

  if (!inActiveMatch) matchPaused = false;
  updateAutoSwitchUI();
  if (inActiveMatch && manualState?.duel_id) {
    api(`/duels/pve/manual/${manualState.duel_id}/auto-mode`, 'POST', { auto_mode: manualAutoOn }).catch(() => {});
  }
  const al = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  if (manualAutoOn && inActiveMatch && !matchPaused) {
    if (!silent) toast(al.startsWith('pt') ? '🤖 Auto-Duelo ATIVADO!' : al.startsWith('es') ? '🤖 ¡Auto-Duelo ACTIVADO!' : '🤖 Auto-Duel ON!');
    manualAutoTimer = setTimeout(runManualAutoStep, 380);
  } else if (!silent) {
    toast(manualAutoOn
      ? (al.startsWith('pt') ? '🤖 Auto-Duelo pré-ativado para o próximo duelo!' : al.startsWith('es') ? '🤖 ¡Auto-Duelo pre-activado!' : '🤖 Auto-Duel pre-enabled for your next PvE duel!')
      : (al.startsWith('pt') ? '🎮 Auto-Duelo DESATIVADO.' : al.startsWith('es') ? '🎮 Auto-Duelo DESACTIVADO.' : '🎮 Auto-Duel turned OFF.'));
  }
}

function getAutoStepDelay() {
  const speedVal = parseInt(document.getElementById('duelSpeedSelect')?.value || '280', 10);
  // Halved match speed: 1x (280) = 2200ms/step, 2x (160) = 1250ms/step
  return speedVal >= 240 ? 2200 : 1250;
}

let manualAutoRetryCount = 0;
async function runManualAutoStep() {
  if (!manualAutoOn || matchPaused || !manualState || manualState.finished) {
    if (!manualState || manualState.finished) setMatchPaused(false);
    return;
  }
  if (manualActionPending) {
    manualAutoTimer = setTimeout(runManualAutoStep, 280);
    return;
  }

  manualActionPending = true;
  const delay = getAutoStepDelay();
  try {
    const { duel, ai_decision } = await api(`/duels/pve/manual/${manualState.duel_id}/ai-step`, 'POST', {});
    manualAutoRetryCount = 0;
    renderManualBoard(duel);
    if (ai_decision && ai_decision.reason) {
      const infoEl = document.getElementById('manualTurnInfo');
      if (infoEl && !duel.finished) infoEl.textContent = ai_decision.reason;
    }
  } catch (e) {
    const em = String(e?.message || '').toLowerCase();
    if (em.includes('not found') || em.includes('expired')) {
      try {
        const rec = await api('/duels/pve/manual/active');
        if (rec && rec.duel && !rec.duel.finished) {
          renderManualBoard(rec.duel);
          if (manualAutoOn && !matchPaused) {
            manualAutoTimer = setTimeout(runManualAutoStep, 500);
          }
          return;
        }
        // Duel already finished/expired on server — stop looping dead duel_id cleanly!
        manualState = null;
        setManualAutoMode(false, true, false);
        setMatchPaused(false);
        document.getElementById('manualHandTray')?.classList.add('hidden');
        if (typeof refreshHUD === 'function') refreshHUD();
        const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
        toast(lang.startsWith('pt')
          ? 'ℹ️ Duelo encerrado no servidor! Clique em Iniciar Duelo para começar outro.'
          : (lang.startsWith('es')
            ? 'ℹ️ ¡Duelo finalizado en el servidor! Inicia otro duelo.'
            : 'ℹ️ Duel ended on server! Start a new duel to continue.'));
        return;
      } catch (_) {}
    }
    const isTransient = em.includes('failed to fetch') || em.includes('network') || em.includes('timeout') || em.includes('502') || em.includes('503') || em.includes('504') || em.includes('429');
    if (isTransient && manualAutoRetryCount < 3 && manualAutoOn && !matchPaused) {
      manualAutoRetryCount++;
      const backoffMs = manualAutoRetryCount * 900;
      manualAutoTimer = setTimeout(runManualAutoStep, backoffMs);
      return;
    }
    manualAutoRetryCount = 0;
    playSFX('error');
    toast(e.message);
    setMatchPaused(true);
    return;
  } finally {
    manualActionPending = false;
  }

  if (manualAutoOn && !matchPaused && manualState && !manualState.finished) {
    manualAutoTimer = setTimeout(runManualAutoStep, delay);
  }
}

document.getElementById('manualAutoToggleBtn')?.addEventListener('click', () => window.toggleUnifiedArenaAuto());
document.getElementById('autoDuelSwitchBtn')?.addEventListener('click', () => window.toggleUnifiedArenaAuto());
document.getElementById('resumeMatchBtn')?.addEventListener('click', () => {
  playSFX('click');
  setMatchPaused(false);
  toast(manualAutoOn ? '▶ Duel resumed (Auto-Duel ON)!' : '▶ Duel resumed (Manual control)!');
});

let startingManualDuel = false;
document.getElementById('startDuelBtn')?.addEventListener('click', async (e) => {
  if (startingManualDuel) return;
  const sl = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  if (window.LivePvP?.isActive()) {
    toast(sl.startsWith('pt') ? 'Finalize ou desista da sua partida PvP ao vivo primeiro!' : 'Finish or forfeit your active Live PvP match first!');
    return;
  }
  if (manualState && manualState.slot === 'arena_auto') {
    manualState = null;
  }
  const hasRealManualDuel = manualState && !manualState.finished && manualState.slot !== 'arena_auto';
  if (hasRealManualDuel && !(typeof e !== 'undefined' && e && e.isTrusted === false)) {
    const ok = await dwConfirm({
      title: sl.startsWith('pt') ? 'Duelo em Andamento' : 'Active Duel in Progress',
      message: sl.startsWith('pt')
        ? `Você já possui um duelo contra ${manualState.opponent_name || 'um oponente'} em andamento. Deseja encerrá-lo e iniciar um novo duelo na Arena?`
        : `You already have an active duel vs ${manualState.opponent_name || 'an opponent'}. Replace it and start a new Arena duel?`,
      okLabel: sl.startsWith('pt') ? 'Iniciar Novo Duelo' : 'Start New Duel',
    });
    if (!ok) {
      document.getElementById('manualHandTray')?.scrollIntoView({ behavior: 'smooth', block: 'center' });
      return;
    }
    window.closeFloatingDuel?.();
  }
  startingManualDuel = true;
  const startBtn = e.currentTarget;
  if (startBtn) startBtn.disabled = true;
  try {
    window.closeFloatingDuel?.();
    clearPendingDuelFX();
    if (manualAutoTimer) { clearTimeout(manualAutoTimer); manualAutoTimer = null; }
    matchPaused = false;
    playSFX('turnChange');
    setTimeout(() => playSFX('cardDraw'), 110);
    document.getElementById('duelOutcomeOverlay').classList.add('hidden');
    document.getElementById('duelLog').textContent = '';
    const difficulty = document.getElementById('duelDifficultySelect')?.value || 'normal';
    const startPayload = activeDuelistId
      ? { duelist_id: activeDuelistId, difficulty }
      : { zone_id: activeZoneId, subzone_id: activeSubZoneId, difficulty };
    const { duel } = await api('/duels/pve/manual/start', 'POST', startPayload);
    renderManualBoard(duel);
    updateAutoSwitchUI();
    refreshHUD();
    if (manualAutoOn) {
      manualAutoTimer = setTimeout(runManualAutoStep, 480);
    }
  } catch (err) { playSFX('error'); toast(err.message); }
  finally {
    startingManualDuel = false;
    if (startBtn) startBtn.disabled = false;
  }
});
document.getElementById('manualForfeitBtn')?.addEventListener('click', () => {
  const q = 'Forfeit this Manual PvE duel?';
  if (manualState && !manualState.finished && confirm(window.DW_I18N ? window.DW_I18N.tText(q) : q)) {
    sendManualAction({ action: 'forfeit' });
  }
});
document.getElementById('manualEndTurnBtn').onclick = () => sendManualAction({ action: 'end_turn' });

let activeQuestTab = 'all';
const QUEST_TITLES_I18N = {
  farm_collect: ['Collect Arena Farm Rewards', 'Coletar Recompensas de Farm', 'Recolectar Recompensas de Farm'],
  pve_duel:     ['Battle in Arena Duels (3x)', 'Duelar na Arena (3x)', 'Duelar en la Arena (3x)'],
  pvp_match:    ['Fight in Ranked PvP Arena', 'Jogar no PvP Ranqueado', 'Jugar en PvP Clasificatoria'],
  wk_pve_15:    ['Complete 15 PvE Duels', 'Completar 15 Duelos PvE', 'Completar 15 Duelos PvE'],
  wk_pvp_5:     ['Play 5 PvP Matches', 'Jogar 5 Partidas PvP', 'Jugar 5 Partidas PvP'],
  wk_wins_10:   ['Win 10 Duels', 'Vencer 10 Duelos', 'Ganar 10 Duelos'],
  mo_pve_60:    ['Complete 60 PvE Duels', 'Completar 60 Duelos PvE', 'Completar 60 Duelos PvE'],
  mo_pvp_20:    ['Play 20 PvP Matches', 'Jogar 20 Partidas PvP', 'Jugar 20 Partidas PvP'],
  mo_wins_40:   ['Win 40 Duels', 'Vencer 40 Duelos', 'Ganar 40 Duelos'],
  sn_pve_150:   ['Season Veteran: 150 PvE Duels', 'Veterano da Temporada: 150 Duelos PvE', 'Veterano: 150 Duelos PvE'],
  sn_pvp_50:    ['Season Competitor: 50 PvP Matches', 'Competidor da Temporada: 50 PvP', 'Competidor: 50 PvP'],
  sn_wins_100:  ['King of Games: 100 Wins', 'Rei dos Jogos: 100 Vitórias', 'Rey de los Juegos: 100 Victorias'],
};

async function loadDailyQuests() {
  try {
    const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    const li = lang.startsWith('pt') ? 1 : (lang.startsWith('es') ? 2 : 0);
    const L = (en, pt, es) => (li === 1 ? pt : (li === 2 ? es : en));

    const { quests } = await api('/quests/daily');
    const list = quests || [];
    const claimed = list.filter(q => q.completed).length;
    const readyCount = list.filter(q => !q.completed && q.progress >= q.target).length;
    const pct = list.length ? Math.round((claimed / list.length) * 100) : 0;

    const cEl = document.getElementById('missionsClaimedStat');
    if (cEl) cEl.textContent = `${claimed} / ${list.length}`;
    const rEl = document.getElementById('missionsReadyStat');
    if (rEl) rEl.textContent = String(readyCount);
    const fEl = document.getElementById('missionsProgressFill');
    if (fEl) fEl.style.width = `${pct}%`;

    const box = document.getElementById('dailyQuestsList');
    if (!box) return;

    // Ensure crisp category filter tabs exist right above the list
    let tabsBar = document.getElementById('questCategoryTabs');
    if (!tabsBar && box.parentElement) {
      tabsBar = document.createElement('div');
      tabsBar.id = 'questCategoryTabs';
      tabsBar.className = 'btn-row';
      tabsBar.style.cssText = 'margin-bottom:10px;flex-wrap:wrap;gap:6px;';
      box.parentElement.insertBefore(tabsBar, box);
    }
    if (tabsBar) {
      const defs = [
        ['all', L('All', 'Todas', 'Todas')],
        ['daily', L('Daily', 'Diárias', 'Diarias')],
        ['weekly', L('Weekly', 'Semanais', 'Semanales')],
        ['monthly', L('Monthly', 'Mensais', 'Mensuales')],
        ['season', L('Season', 'Temporada', 'Temporada')],
      ];
      tabsBar.innerHTML = defs.map(([k, lbl]) => {
        const cnt = k === 'all' ? readyCount : list.filter(q => (q.category || 'daily') === k && !q.completed && q.progress >= q.target).length;
        return `<button type="button" class="${activeQuestTab === k ? 'btn-gold' : 'btn-ghost'} sm" data-qtab="${k}">${lbl}${cnt > 0 ? ` (${cnt})` : ''}</button>`;
      }).join('');
      tabsBar.querySelectorAll('[data-qtab]').forEach(btn => {
        btn.onclick = () => { activeQuestTab = btn.dataset.qtab; loadDailyQuests(); };
      });
    }

    const filtered = activeQuestTab === 'all'
      ? list
      : list.filter(q => (q.category || 'daily') === activeQuestTab);

    box.innerHTML = '';
    if (!filtered.length) {
      box.innerHTML = `<div class="muted">${L('No missions active right now.', 'Nenhuma missão ativa no momento.', 'No hay misiones activas ahora.')}</div>`;
      return;
    }

    const catBadge = (cat) => {
      if (cat === 'weekly') return L('WEEKLY', 'SEMANAL', 'SEMANAL');
      if (cat === 'monthly') return L('MONTHLY', 'MENSAL', 'MENSUAL');
      if (cat === 'season') return L('SEASON', 'TEMPORADA', 'TEMPORADA');
      return L('DAILY', 'DIÁRIA', 'DIARIA');
    };

    filtered.forEach(q => {
      const div = document.createElement('div');
      const ready = !q.completed && q.progress >= q.target;
      const qPct = Math.min(100, Math.round((q.progress / Math.max(1, q.target)) * 100));
      const titleTuple = QUEST_TITLES_I18N[q.quest_type];
      const title = titleTuple ? titleTuple[li] : (window.DW_I18N ? window.DW_I18N.tText(q.title) : q.title);
      const cat = q.category || 'daily';
      div.className = `mission-card ${q.completed ? 'claimed' : ready ? 'ready' : ''}`;
      div.innerHTML = `
        <div class="row-between" style="gap:8px;flex-wrap:wrap;">
          <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;">
            <span class="pve-pill ${cat === 'season' ? 'hot' : ''}">${catBadge(cat)}</span>
            <strong class="cinzel" style="font-size:0.92rem;color:${q.completed ? 'var(--green)' : '#fff'};">${escapeHtml(title)}</strong>
          </div>
          <span class="pve-pill ${q.completed ? 'ok' : ready ? 'hot' : ''}">${q.completed ? L('✅ CLAIMED', '✅ RESGATADA', '✅ RECLAMADA') : ready ? L('🎁 READY', '🎁 PRONTA', '🎁 LISTA') : `${q.progress} / ${q.target}`}</span>
        </div>
        <div class="mode-progress-track" style="margin:8px 0;"><div class="mode-progress-fill" style="width:${qPct}%;"></div></div>
        <div class="row-between" style="gap:8px;margin-top:6px;">
          <div class="btn-row">
            <span class="pve-pill">💰 +${Number(q.reward_dp).toLocaleString()} DP</span>
            <span class="pve-pill" style="color:var(--cyan);">💎 +${q.reward_sc} SC</span>
          </div>
          ${q.completed ? `<span style="color:var(--green);font-weight:700;font-size:0.78rem;">${L('Completed', 'Concluída', 'Completada')}</span>` :
            ready ? `<button class="btn-gold sm claim-q">🎁 ${L('Claim', 'Resgatar', 'Reclamar')}</button>` : `<span class="muted" style="font-size:0.76rem;">${L('In Progress', 'Em progresso', 'En progreso')}</span>`}
        </div>
      `;
      const btn = div.querySelector('.claim-q');
      if (btn) btn.onclick = async () => {
        try {
          await api(`/quests/${q.id}/claim`, 'POST', {});
          playSFX('victory');
          toast(L(
            `Mission claimed! +${q.reward_dp} DP, +${q.reward_sc} SC`,
            `Missão resgatada! +${q.reward_dp} DP, +${q.reward_sc} SC`,
            `¡Misión reclamada! +${q.reward_dp} DP, +${q.reward_sc} SC`
          ));
          refreshHUD();
          loadDailyQuests();
        } catch (e) { playSFX('error'); toast(e.message); }
      };
      box.appendChild(div);
    });
  } catch (e) { console.warn('Quests:', e); }
}
document.getElementById('refreshQuestsBtn').onclick = loadDailyQuests;

// ==================== CARD ZOOM MODAL ====================
function renderModalCardContents(c) {
  if (!c) return;
  document.getElementById('modalCardImg').src = c.image_url || c.image_url_small || 'assets/card-back.jpg?v=ygo';
  document.getElementById('modalCardName').textContent = c.name || 'Card';
  document.getElementById('modalCardMeta').textContent = formatLocalizedCardMeta(c, true);
  document.getElementById('modalCardStats').textContent = c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}${c.level ? ' • LV ' + c.level : ''}` : '';
  const emptyFallback = window.DW_I18N ? window.DW_I18N.tText('No description available.') : 'No description available.';
  const locDesc = window.DW_I18N ? window.DW_I18N.cardDesc(c) : (c.desc || '');
  document.getElementById('modalCardDesc').textContent = locDesc || emptyFallback;
}

function openCardModal(c) {
  if (!c) return;
  playSFX('zoom');
  currentModalCard = c;
  hydrateCardFromI18nCache(c);
  renderModalCardContents(c);
  document.getElementById('cardModal').classList.remove('hidden');
  ensureCardLocalizedClient(c, (updated) => {
    const modal = document.getElementById('cardModal');
    if (currentModalCard === updated && modal && !modal.classList.contains('hidden')) {
      renderModalCardContents(updated);
    }
  });
}

window.addEventListener('dw:langchange', () => {
  const modal = document.getElementById('cardModal');
  if (currentModalCard && modal && !modal.classList.contains('hidden')) {
    renderModalCardContents(currentModalCard);
    ensureCardLocalizedClient(currentModalCard, (updated) => {
      if (currentModalCard === updated && !modal.classList.contains('hidden')) renderModalCardContents(updated);
    });
  }
  const prevBox = document.getElementById('duelCardPreview');
  if (currentPreviewCard && prevBox && !prevBox.classList.contains('hidden')) {
    showDuelCardPreview(currentPreviewCard);
  }
});
document.getElementById('closeModalBtn').onclick = () => document.getElementById('cardModal').classList.add('hidden');
document.getElementById('cardModal').onclick = (e) => { if (e.target.id === 'cardModal') e.target.classList.add('hidden'); };

// ==================== 2. BOOSTER PACKS, EDITIONS & VAULT ====================
let selectedEdition = { code: 'LOB', set_name: 'Legend of Blue Eyes White Dragon', pack_cost_dp: 200, pack_cost_sc: 50, era: 'Duel Monsters', season: 1 };

async function loadEditions() {
  try {
    const { editions } = await api('/editions');
    const shelf = document.getElementById('editionsShelf');
    const upcoming = document.getElementById('upcomingEditionsShelf');
    if (shelf) shelf.innerHTML = '';
    if (upcoming) upcoming.innerHTML = '';

    const packArtUrl = (code) => `https://images.ygoprodeck.com/images/sets/${encodeURIComponent(String(code || 'LOB').toUpperCase())}.jpg`;
    (editions || []).forEach(ed => {
      const card = document.createElement('div');
      card.className = `edition-card ${ed.is_unlocked ? '' : 'locked'} ${ed.code === selectedEdition.code ? 'selected' : ''}`;
      card.style.display = 'flex';
      card.style.gap = '10px';
      card.style.alignItems = 'center';
      const safeAccent = /^[#a-zA-Z0-9(),.\s%-]+$/.test(String(ed.accent_color || '')) ? ed.accent_color : '#b45309';
      card.innerHTML = `
        <img src="${packArtUrl(ed.code)}" alt="${escapeHtml(ed.code)}" loading="lazy" onerror="this.src='assets/booster-pack.jpg'" style="width:52px;height:76px;object-fit:contain;border-radius:5px;flex-shrink:0;box-shadow:0 4px 12px rgba(0,0,0,0.5);" />
        <div style="flex:1;min-width:0;">
          <div>
            <span class="edition-code" style="background:${safeAccent}">${escapeHtml(ed.code)}</span>
            <strong style="font-size:0.86rem;">${escapeHtml(ed.set_name)}</strong>
          </div>
          <div class="muted" style="font-size:0.74rem;margin-top:3px;">
            S${Number(ed.season) || 1} • ${escapeHtml(ed.era)} ${ed.is_unlocked ? `• ${Number(ed.card_count) || 0} cards • ${Number(ed.pack_cost_dp) || 0} DP` : '• 🔒 Coming Soon'}
          </div>
          <div class="edition-chase">${escapeHtml(ed.headline_cards)}</div>
        </div>
      `;
      if (ed.is_unlocked) {
        card.onclick = () => {
          window.DuelSFX.click();
          selectedEdition = ed;
          updateSelectedEditionUI();
          loadEditions();
        };
        if (shelf) shelf.appendChild(card);
        if (ed.code === selectedEdition.code) selectedEdition = ed;
      } else if (upcoming) {
        upcoming.appendChild(card);
      }
    });
    updateSelectedEditionUI();
  } catch (e) { console.warn('Editions:', e); }
}

function updateSelectedEditionUI() {
  const ed = selectedEdition;
  const foilImg = document.getElementById('packFoilImg');
  if (foilImg && ed.code) {
    foilImg.onerror = () => { foilImg.onerror = null; foilImg.src = 'assets/booster-pack.jpg'; };
    foilImg.src = `https://images.ygoprodeck.com/images/sets/${encodeURIComponent(String(ed.code).toUpperCase())}.jpg`;
  }
  document.getElementById('selectedEditionBanner').innerHTML = `
    <strong style="color:${ed.accent_color || 'var(--gold-bright)'};">[${ed.code}] ${ed.set_name}</strong>
    <div class="muted">Season ${ed.season} • ${ed.era}${ed.card_count ? ` • ${ed.card_count} Official Cards` : ''}</div>
    ${ed.headline_cards ? `<div style="font-size:0.78rem;color:var(--gold-bright);margin-top:3px;">★ Chase: ${ed.headline_cards}</div>` : ''}
  `;
  const qty = window.DWPackOpener ? window.DWPackOpener.getCount() : 1;
  const totalDP = Number(ed.pack_cost_dp || 200) * qty;
  const totalSC = Number(ed.pack_cost_sc || 50) * qty;
  const qtySuffix = qty > 1 ? ` ×${qty}` : '';
  document.getElementById('openPackDPBtn').textContent = `🎴 OPEN ${ed.code}${qtySuffix} (${totalDP} DP)`;
  document.getElementById('openPackSCBtn').textContent = `💎 ${ed.code} PREMIUM${qtySuffix} (${totalSC} SC)`;
}

function rarityClass(rarity) {
  const r = String(rarity || 'Common').toLowerCase();
  if (r.includes('secret')) return 'rarity-secret';
  if (r.includes('ultra')) return 'rarity-ultra';
  if (r.includes('super')) return 'rarity-super';
  if (r.includes('rare')) return 'rarity-rare';
  return 'rarity-common';
}

function rarityGlowClass(rarity) {
  const r = String(rarity || '').toLowerCase();
  if (r.includes('secret')) return 'rarity-glow-secret';
  if (r.includes('ultra')) return 'rarity-glow-ultra';
  return '';
}

function formatCraftLabel(cc) {
  if (!cc) return 'Craft';
  const parts = [`${cc.dust} CP`];
  if (cc.dp > 0) parts.push(`${cc.dp} DP`);
  return `Craft (${parts.join(' • ')})`;
}

async function openPack(currency, countOverride, editionOverride) {
  const normCur = String(currency || 'dp').toLowerCase().trim() === 'sc' ? 'sc' : 'dp';
  if (window.DWPackOpener && typeof window.DWPackOpener.openPack === 'function') {
    return window.DWPackOpener.openPack(normCur, countOverride, editionOverride || selectedEdition);
  }
  window.DuelSFX.packTear();
  const foil = document.getElementById('packFoilImg');
  const flash = document.getElementById('packFlash');
  foil.classList.remove('tearing'); void foil.offsetWidth; foil.classList.add('tearing');
  flash.classList.remove('hidden'); setTimeout(() => flash.classList.add('hidden'), 560);
  try {
    const archetype = document.getElementById('packArchetype').value.trim();
    const { cards } = await api('/cards/open-pack', 'POST', { currency: normCur, edition_code: selectedEdition.code, archetype });
    const grid = document.getElementById('packResultsGrid');
    grid.innerHTML = '';
    let hitChase = false;
    (cards || []).forEach((c, idx) => {
      const rar = c.rarity || 'Common';
      if (/ultra|secret/i.test(rar)) hitChase = true;
      const el = document.createElement('div');
      el.className = `ygo-card pack-reveal ${c.attribute ? 'attr-' + c.attribute : ''} ${rarityGlowClass(rar)}`;
      el.style.animationDelay = `${idx * 120}ms`;
      el.innerHTML = `
        <img src="${escapeHtml(c.image_url_small || '')}" alt="${escapeHtml(c.name)}" />
        <div class="card-rarity-row"><span class="rarity-badge ${rarityClass(rar)}">${escapeHtml(rar)}</span></div>
        <div class="name">${escapeHtml(c.name)}</div>
        <div class="meta">${escapeHtml(selectedEdition.code)} • ${escapeHtml(c.type)}</div>
        <div class="stats">${c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}` : escapeHtml(c.race || '')}</div>
      `;
      el.onclick = () => openCardModal(c);
      grid.appendChild(el);
    });
    if (hitChase) playSFX('victory');
    toast(`Pulled ${cards.length} cards from [${selectedEdition.code}] ${selectedEdition.set_name}!`);
    refreshHUD(); loadMyCards();
  } catch (e) { toast(e.message); }
}
document.getElementById('openPackDPBtn').onclick = () => openPack('dp');
document.getElementById('openPackSCBtn').onclick = () => openPack('sc');
document.getElementById('packPedestal').onclick = () => openPack('dp');

async function loadMyCards() {
  if (window.BinderUI && typeof window.BinderUI.load === 'function') {
    return window.BinderUI.load();
  }
  const { data } = await api('/me/cards');
  const grid = document.getElementById('myCardsGrid');
  grid.innerHTML = '';
  if (!data || !data.length) { grid.innerHTML = '<div class="muted">Your vault is empty — tear open a Booster Pack above!</div>'; return; }
  data.forEach(pc => {
    const c = pc.card || {};
    const rar = c.rarity || 'Common';
    const dustYield = c.disenchant_dust || 5;
    const ne = pc.next_evolve || null;
    const foilLevel = pc.foil_level || 0;
    const el = document.createElement('div');
    el.className = `ygo-card ${c.attribute ? 'attr-' + c.attribute : ''} ${rarityGlowClass(rar)}`;
    const foilHtml = foilLevel > 0 ? `<span class="foil-badge">✦ ${escapeHtml(pc.foil_tier_name || ('Foil ' + foilLevel))} (+${foilLevel * 5}%)</span>` : '';
    const evolveBtnHtml = ne
      ? `<button class="btn-cyan sm evolve-btn" title="Burns ${ne.copies_to_burn} duplicate(s) + ${ne.dp_cost} DP">🔮 Evolve (-${ne.copies_to_burn}x)</button>`
      : `<span class="foil-badge">✦ MAX</span>`;
    el.innerHTML = `
      <img src="${escapeHtml(c.image_url_small || '')}" alt="${escapeHtml(c.name || '')}" loading="lazy" />
      <div class="card-rarity-row"><span class="rarity-badge ${rarityClass(rar)}">${escapeHtml(rar)}</span>${foilHtml}</div>
      <div class="name">${escapeHtml(c.name || '')} <span style="color:var(--gold-bright)">x${pc.quantity}</span></div>
      <div class="meta">${escapeHtml(c.type || '')}${c.archetype ? ' • ' + escapeHtml(c.archetype) : ''}</div>
      <div class="btn-row" style="margin-top:auto;flex-wrap:wrap;">
        <button class="btn-ghost sm disenchant-btn">+${dustYield} Dust</button>
        ${evolveBtnHtml}
        <button class="btn-gold sm dp-list-btn">💹 Sell Market</button>
      </div>
    `;
    el.querySelector('.disenchant-btn').onclick = async (e) => {
      e.stopPropagation();
      const btn = e.currentTarget;
      const ok = await dwConfirm({
        title: 'Disenchant Card',
        message: `Disenchant 1x ${c.name} (${rar}) for +${dustYield} Card Dust? This cannot be undone.`,
        okLabel: `Disenchant (+${dustYield} Dust)`,
      });
      if (!ok) return;
      await withBtnLoading(btn, async () => {
        try {
          const res = await api('/cards/disenchant', 'POST', { card_id: pc.card_id, quantity: 1 });
          toast(`+${res.dust_awarded ?? dustYield} Card Dust!`);
          refreshHUD(); loadMyCards();
        } catch (err) { toast(err.message); }
      });
    };
    const evBtn = el.querySelector('.evolve-btn');
    if (evBtn && ne) {
      evBtn.onclick = async (e) => {
        e.stopPropagation();
        const btn = e.currentTarget;
        const ok = await dwConfirm({
          title: 'Card Evolution (Burns Duplicates)',
          message: `Permanently burn ${ne.copies_to_burn} duplicate(s) of ${c.name} + ${ne.dp_cost} DP to evolve?`,
          okLabel: `Evolve → ${ne.tier_name}`,
        });
        if (!ok) return;
        await withBtnLoading(btn, async () => {
          try {
            const { evolution } = await api('/cards/evolve', 'POST', { card_id: pc.card_id });
            playSFX('summon');
            toast(`Evolved ${c.name} → ${evolution.foil_tier_name} (burned ${evolution.copies_burned}x duplicate)!`);
            refreshHUD(); loadMyCards();
          } catch (err) { toast(err.message); }
        });
      };
    }
    el.querySelector('.dp-list-btn').onclick = async (e) => {
      e.stopPropagation();
      switchTab('market');
      await populateMarketCardPickers();
      const sel = document.getElementById('dpListCardSelect');
      if (sel) sel.value = String(pc.card_id);
      document.getElementById('dpListPrice')?.focus();
      toast(`Selected ${c.name} — choose currency (DP, SC, CP) & price to list!`);
    };
    el.onclick = () => openCardModal(c);
    grid.appendChild(el);
  });
}
document.getElementById('refreshCollectionBtn').onclick = loadMyCards;

// ==================== 3. DECK BUILDER → see deckmgr.js (Collection & Deck Manager window) ====================

// ==================== 4. CARD CODEX (WITH PAGINATION) ====================
let codexOffset = 0;
let codexTotal = 0;
const CODEX_LIMIT = 24;

async function loadCards(newOffset = null) {
  if (newOffset !== null) codexOffset = Math.max(0, newOffset);
  const ed = encodeURIComponent(document.getElementById('cardEditionFilter')?.value || '');
  const arch = encodeURIComponent(document.getElementById('cardArchetype').value.trim());
  const attr = encodeURIComponent(document.getElementById('cardAttribute').value);
  const { data, total } = await api(`/cards?limit=${CODEX_LIMIT}&offset=${codexOffset}&edition=${ed}&archetype=${arch}&attribute=${attr}`);
  codexTotal = total || 0;
  const page = Math.floor(codexOffset / CODEX_LIMIT) + 1;
  const maxPage = Math.max(1, Math.ceil(codexTotal / CODEX_LIMIT));
  const infoEl = document.getElementById('codexPageInfo');
  if (infoEl) infoEl.textContent = `Page ${page} / ${maxPage} (${codexTotal} cards)`;
  const prevBtn = document.getElementById('codexPrevBtn');
  const nextBtn = document.getElementById('codexNextBtn');
  if (prevBtn) prevBtn.disabled = codexOffset <= 0;
  if (nextBtn) nextBtn.disabled = codexOffset + CODEX_LIMIT >= codexTotal;

  const grid = document.getElementById('cardsGrid');
  grid.innerHTML = '';
  (data || []).forEach(c => {
    const rar = c.rarity || 'Common';
    const cc = c.craft_cost || { rarity: rar, dust: 60, dp: 150 };
    const craftBtnText = formatCraftLabel(cc);
    const el = document.createElement('div');
    el.className = `ygo-card ${c.attribute ? 'attr-' + c.attribute : ''} ${rarityGlowClass(rar)}`;
    el.innerHTML = `
      <img src="${escapeHtml(c.image_url_small || '')}" alt="${escapeHtml(c.name)}" loading="lazy" />
      <div class="card-rarity-row"><span class="rarity-badge ${rarityClass(rar)}">${escapeHtml(rar)}</span></div>
      <div class="name">${escapeHtml(c.name)}</div>
      <div class="meta">${escapeHtml(c.type)}${c.archetype ? ' • ' + escapeHtml(c.archetype) : ''}</div>
      <div class="stats">${c.atk != null ? `ATK ${c.atk} / DEF ${c.def ?? '?'}` : escapeHtml(c.race || '')}</div>
      <button class="btn-cyan sm craft-btn" style="margin-top:auto;">${escapeHtml(craftBtnText)}</button>
    `;
    el.querySelector('.craft-btn').onclick = async (e) => {
      e.stopPropagation();
      const btn = e.currentTarget;
      const ok = await dwConfirm({
        title: 'Craft Tradeable Card',
        message: `Spend ${cc.dust} Card Dust and ${cc.dp} DP to craft 1x tradeable ${c.name} (${rar})?`,
        okLabel: craftBtnText,
      });
      if (!ok) return;
      await withBtnLoading(btn, async () => {
        try { await api('/cards/craft', 'POST', { card_id: c.id }); toast(`Crafted tradeable ${c.name} (${rar})!`); refreshHUD(); }
        catch (err) { toast(err.message); }
      });
    };
    el.onclick = () => openCardModal(c);
    grid.appendChild(el);
  });
}
document.getElementById('searchCardsBtn').onclick = () => loadCards(0);
document.getElementById('codexPrevBtn')?.addEventListener('click', () => loadCards(codexOffset - CODEX_LIMIT));
document.getElementById('codexNextBtn')?.addEventListener('click', () => loadCards(codexOffset + CODEX_LIMIT));
document.getElementById('cardArchetype')?.addEventListener('keydown', (e) => { if (e.key === 'Enter') loadCards(0); });

// ==================== 5. RANKED PVP & CASUAL MATCH MODE ====================
async function loadRank() {
  const r = await api('/pvp/rank');
  const total = (r.total_wins || 0) + (r.total_losses || 0);
  const wr = total > 0 ? Math.round((r.total_wins / total) * 100) : 0;
  const nextRP = r.next_tier_rp || 100;
  const pct = Math.min(100, Math.round(((r.rank_points || 0) / Math.max(1, nextRP)) * 100));

  const emb = document.getElementById('pvpRankEmblem');
  if (emb) emb.textContent = rankIcons[r.rank_tier] || '🛡️';
  const titleEl = document.getElementById('pvpHeroTierTitle');
  if (titleEl) titleEl.textContent = `${(r.rank_tier || 'Rookie').toUpperCase()}${r.rank_division ? ' — DIVISION ' + r.rank_division : ''}`;
  const rpEl = document.getElementById('pvpRPStat');
  if (rpEl) rpEl.textContent = `${r.rank_points} RP`;
  const stEl = document.getElementById('pvpStreakStat');
  if (stEl) stEl.textContent = `🔥 ${r.win_streak || 0} (Best ${r.best_win_streak || 0})`;
  const wrEl = document.getElementById('pvpWinRateStat');
  if (wrEl) wrEl.textContent = `${wr}% (${r.total_wins}W/${r.total_losses}L)`;
  const peakEl = document.getElementById('pvpPeakStat');
  if (peakEl) peakEl.textContent = r.peak_rank_tier || 'Rookie';
  const lblEl = document.getElementById('pvpNextTierLabel');
  if (lblEl) lblEl.textContent = r.rank_points >= 2500 ? '👑 KING OF GAMES (MAX)' : `${r.rank_points} / ${nextRP} RP`;
  const fillEl = document.getElementById('pvpRPProgressFill');
  if (fillEl) fillEl.style.width = `${pct}%`;
  const casPill = document.getElementById('pvpCasualRecordPill');
  if (casPill) casPill.textContent = `Casual: ${r.casual_wins || 0}W / ${r.casual_losses || 0}L`;

  document.getElementById('pvpRankBox').innerHTML = `Active Standing: <strong style="color:var(--gold-bright)">${escapeHtml(r.rank_tier)} (Div ${r.rank_division})</strong> • Ranked: <strong>${r.total_wins}W / ${r.total_losses}L</strong>`;
}

async function loadLeaderboard() {
  const { leaderboard } = await api('/pvp/leaderboard?limit=20');
  const medals = ['🥇', '🥈', '🥉'];
  const box = document.getElementById('leaderboardList');
  if (!box) return;
  box.innerHTML = (leaderboard || []).map((e, i) => {
    const badge = medals[i] || `#${Number(e.position) || (i + 1)}`;
    const nameBtn = e.account_id
      ? `<button type="button" class="duelist-link-btn" data-profile-id="${escapeHtml(e.account_id)}">${escapeHtml(e.username)}</button>`
      : escapeHtml(e.username);
    return `<div class="list-item ${i < 3 ? 'top-rank-row' : ''}"><span><strong style="color:var(--gold-bright);margin-right:6px;">${badge}</strong>${nameBtn}</span><span><span class="pve-pill" style="margin-right:6px;">${escapeHtml(e.rank_tier)}</span><strong>${Number(e.rank_points) || 0} RP</strong></span></div>`;
  }).join('') || '<div class="muted">No ranked duelists yet.</div>';
  box.querySelectorAll('[data-profile-id]').forEach(btn => {
    btn.onclick = () => {
      const pid = btn.dataset.profileId;
      if (!pid) return;
      if (window.PlayerProfileUI?.open) window.PlayerProfileUI.open(pid);
      else if (window.openDuelistProfile) window.openDuelistProfile(pid);
    };
  });
}

async function loadPvPHistory() {
  const box = document.getElementById('pvpHistoryList');
  if (!box) return;
  try {
    const { history } = await api('/pvp/history');
    box.innerHTML = (history || []).map(h => {
      const modeBadge = h.mode === 'casual'
        ? '<span class="pve-pill ok" style="margin-right:6px;">CASUAL</span>'
        : '<span class="pve-pill hot" style="margin-right:6px;">RANKED</span>';
      const outcome = h.player_won ? '<strong style="color:var(--green);">WIN</strong>' : '<strong style="color:#f87171;">LOSS</strong>';
      return `<div class="list-item" style="padding:7px 10px;font-size:0.78rem;"><span>${modeBadge}${outcome} vs <strong>${escapeHtml(h.opponent_name)}</strong> (${h.turns_played}T)</span><span class="muted">+${h.dp_awarded} DP</span></div>`;
    }).join('') || '<div class="muted">No PvP matches played yet.</div>';
  } catch (e) { box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`; }
}

function renderPvPMatchReport(match) {
  const lines = [];
  const header = match.mode === 'casual' ? '🎲 CASUAL MATCH' : '👑 RANKED MATCH';
  lines.push(`=== ${header}: ${match.player_won ? '🏆 VICTORY' : '💀 DEFEAT'} vs ${match.opponent_name} (${match.turns_played} turns) ===`);
  if (match.play_by_play && match.play_by_play.length) {
    lines.push(...match.play_by_play);
  }
  lines.push(`LP Remaining: You ${match.player_lp_left} vs Opponent ${match.opponent_lp_left}`);
  if (match.mode === 'ranked') {
    const streakTxt = match.streak_bonus_rp ? ` (incl. +${match.streak_bonus_rp} 🔥 Streak Bonus!)` : '';
    lines.push(`Rank Points: ${match.rank_points_delta >= 0 ? '+' : ''}${match.rank_points_delta} RP${streakTxt} → ${match.new_rank_points} RP (${match.new_rank_tier} Div ${match.new_rank_division})`);
    if (match.promoted_to) {
      lines.push(`🎉 PROMOTED TO ${match.promoted_to.toUpperCase()}! First-time Bonus: +${match.promotion_sc} Soul Crystals!`);
      toast(`🎉 PROMOTED TO ${match.promoted_to}! +${match.promotion_sc} SC!`);
    }
    lines.push(`Rewards: +${match.dp_awarded} DP`);
  } else {
    lines.push(`Casual Mode (0 RP Risk) • Rewards: +${match.dp_awarded} DP • +${match.xp_awarded || 0} XP`);
  }
  const el = document.getElementById('pvpLastMatch');
  if (el) { el.textContent = lines.join('\n'); el.scrollTop = el.scrollHeight; }
}

document.getElementById('playPvPBtn').onclick = () => {
  playSFX('click');
  window.LivePvP?.startQueue('ranked');
};

document.getElementById('playCasualPvPBtn')?.addEventListener('click', () => {
  playSFX('click');
  window.LivePvP?.startQueue('casual');
});

document.getElementById('refreshLeaderboardBtn').onclick = loadLeaderboard;
document.getElementById('refreshPvPHistoryBtn')?.addEventListener('click', loadPvPHistory);

// ==================== 6. GUILDS ====================
async function loadGuilds() {
  const memBox = document.getElementById('guildMembersList');
  try {
    const { guild } = await api('/guilds/me');
    document.getElementById('myGuildBox').innerHTML = `<strong style="color:var(--gold-bright)">${escapeHtml(guild.name)} [${escapeHtml(guild.tag)}]</strong><br/>Members: ${guild.member_count}/${guild.max_members} • Pts: <strong>${guild.guild_rank_points}</strong> • Vault: <strong>${guild.vault_dp} DP</strong>`;
    if (memBox) {
      memBox.innerHTML = (guild.members || []).map(m =>
        `<div class="list-item" style="padding:5px 10px;font-size:0.78rem;"><span>${escapeHtml(m.username)}</span><span class="muted">${escapeHtml(m.role)}</span></div>`
      ).join('');
    }
  } catch {
    document.getElementById('myGuildBox').textContent = 'Not in a guild yet.';
    if (memBox) memBox.innerHTML = '';
  }
  const { guilds } = await api('/guilds?limit=20');
  const box = document.getElementById('guildsList');
  box.innerHTML = '';
  (guilds || []).forEach(g => {
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `<div><strong>${escapeHtml(g.name)} [${escapeHtml(g.tag)}]</strong><div class="muted">${g.member_count}/${g.max_members} • ${g.guild_rank_points} pts • Vault ${g.vault_dp} DP</div></div><button class="btn-cyan sm">Join</button>`;
    div.querySelector('button').onclick = async () => {
      try { await api(`/guilds/${g.id}/join`, 'POST', {}); toast(`Joined ${g.name}!`); refreshHUD(); loadGuilds(); }
      catch (e) { toast(e.message); }
    };
    box.appendChild(div);
  });
}
document.getElementById('createGuildBtn').onclick = async () => {
  try { await api('/guilds', 'POST', { name: document.getElementById('guildName').value.trim(), tag: document.getElementById('guildTag').value.trim() }); toast('Guild founded!'); refreshHUD(); loadGuilds(); }
  catch (e) { toast(e.message); }
};
document.getElementById('donateVaultBtn').onclick = async () => {
  try { await api('/guilds/vault/donate', 'POST', { amount_dp: 50 }); toast('Donated 50 DP!'); refreshHUD(); loadGuilds(); }
  catch (e) { toast(e.message); }
};
document.getElementById('leaveGuildBtn')?.addEventListener('click', async (e) => {
  const ok = await dwConfirm({
    title: 'Leave Guild',
    message: 'Leave your current guild? If you are the leader, leadership transfers to the longest-standing member (or disbands if you are the sole member).',
    okLabel: 'Leave Guild',
  });
  if (!ok) return;
  await withBtnLoading(e.currentTarget, async () => {
    try { await api('/guilds/leave', 'POST', {}); toast('Left guild.'); refreshHUD(); loadGuilds(); loadGuildChat(); }
    catch (err) { toast(err.message); }
  });
});
document.getElementById('warBattleBtn').onclick = async () => {
  try { const { war_battle } = await api('/guilds/war/battle', 'POST', {}); toast(`Guild War ${war_battle.won ? 'Victory' : 'Defeat'}! +${war_battle.points_earned} pts`); loadGuilds(); }
  catch (e) { toast(e.message); }
};
document.getElementById('refreshGuildsBtn').onclick = () => { loadGuilds(); loadGuildChat(); };

async function loadGuildChat() {
  try {
    const { messages } = await api('/guilds/chat');
    const box = document.getElementById('guildChatBox');
    box.textContent = (messages || []).map(m => `[${new Date(m.created_at).toLocaleTimeString()}] ${m.username}: ${m.message}`).join('\n') || 'No messages yet — say hello to your guild!';
    box.scrollTop = box.scrollHeight;
  } catch { document.getElementById('guildChatBox').textContent = 'Join or create a guild to use Guild Chat.'; }
}
document.getElementById('refreshGuildChatBtn').onclick = loadGuildChat;
async function sendGuildChat() {
  const input = document.getElementById('guildChatInput');
  const message = input.value.trim();
  if (!message) return;
  try { await api('/guilds/chat', 'POST', { message }); input.value = ''; loadGuildChat(); }
  catch (e) { toast(e.message); }
}
document.getElementById('sendGuildChatBtn').onclick = sendGuildChat;
document.getElementById('guildChatInput')?.addEventListener('keydown', (e) => { if (e.key === 'Enter') sendGuildChat(); });

// ==================== 7. PLAYER MARKETPLACE & DIRECT ESCROW TRADE ====================
let dpMarketModeFilter = '';
let dpMarketCurrencyFilter = '';
let watchedListingIds = new Set();

const MKT_CURRENCIES = {
  dp:   { label: 'DP', min: 100, inc: 10, color: 'var(--gold-bright)' },
  sc:   { label: 'SC', min: 10,  inc: 5,  color: '#38bdf8' },
  dust: { label: 'CP', min: 20,  inc: 5,  color: '#fbbf24' },
};

function mktCurMeta(code) {
  return MKT_CURRENCIES[String(code || 'dp').toLowerCase()] || MKT_CURRENCIES.dp;
}

function formatMarketExpiry(iso) {
  if (!iso) return '';
  const diffMs = new Date(iso).getTime() - Date.now();
  if (diffMs <= 0) return 'Expiring';
  const hrs = Math.floor(diffMs / 3600000);
  const mins = Math.floor((diffMs % 3600000) / 60000);
  if (hrs >= 24) return `${Math.floor(hrs / 24)}d ${hrs % 24}h left`;
  return `${hrs}h ${mins}m left`;
}

async function populateMarketCardPickers() {
  try {
    const { data } = await api('/me/cards');
    const tradeable = (data || []).filter(pc => pc.is_tradeable !== false && pc.quantity > 0);
    const dpSel = document.getElementById('dpListCardSelect');
    const trSel = document.getElementById('tradeOfferCardSelect');
    const fill = (sel, placeholder) => {
      if (!sel) return;
      const prev = sel.value;
      sel.innerHTML = `<option value="">${placeholder}</option>`;
      tradeable.forEach(pc => {
        const c = pc.card || {};
        const opt = document.createElement('option');
        opt.value = String(pc.card_id);
        opt.textContent = `${c.name || 'Card #' + pc.card_id} (x${pc.quantity}) [#${pc.card_id}]`;
        sel.appendChild(opt);
      });
      if (prev) sel.value = prev;
    };
    fill(dpSel, tradeable.length ? 'Select tradeable card from Vault...' : 'No tradeable cards in Vault');
    fill(trSel, tradeable.length ? 'Offer card (optional)...' : 'No tradeable cards in Vault');
  } catch { /* ignore if vault unavailable */ }
}

function updateDPListingFeeHint() {
  const hint = document.getElementById('dpListFeeHint');
  const cur = document.getElementById('dpListCurrency')?.value || 'dp';
  const meta = mktCurMeta(cur);
  const priceInput = document.getElementById('dpListPrice');
  if (priceInput) {
    priceInput.min = String(meta.min);
    priceInput.placeholder = `Price ${meta.label} (${meta.min}+)`;
  }
  const price = parseInt(priceInput?.value, 10);
  if (!hint) return;
  if (Number.isInteger(price) && price >= meta.min) {
    const fee = Math.max(1, Math.ceil(price * 0.02));
    const tax = Math.max(1, Math.floor(price * 0.05));
    const net = price - tax;
    hint.textContent = `Listing fee: ${fee} ${meta.label} (2%) • Net on sale: ${net} ${meta.label} (after 5% tax)`;
  } else {
    hint.textContent = `Min ${meta.min} ${meta.label} • 2% listing fee • 5% sale tax • Level 25+ to sell (Level 40+ for Auctions)`;
  }
}
document.getElementById('dpListPrice')?.addEventListener('input', updateDPListingFeeHint);
document.getElementById('dpListCurrency')?.addEventListener('change', updateDPListingFeeHint);

async function openPriceHistoryModal(cardId, cardName) {
  const modal = document.getElementById('priceHistoryModal');
  const titleEl = document.getElementById('priceHistoryTitle');
  const statsEl = document.getElementById('priceHistoryStats');
  const listEl = document.getElementById('priceHistoryList');
  if (!modal) return;
  titleEl.textContent = `📊 ${cardName || 'Card #' + cardId}`;
  statsEl.textContent = 'Loading 7-day sales history...';
  listEl.innerHTML = '';
  modal.classList.remove('hidden');
  try {
    const { history } = await api(`/market/cards/${cardId}/history`);
    const pts = history || [];
    if (!pts.length) {
      statsEl.textContent = 'No completed sales recorded in the last 7 days.';
      return;
    }
    statsEl.innerHTML = `Completed Sales (7d): <strong>${pts.length}</strong>`;
    pts.slice().reverse().forEach(p => {
      const m = mktCurMeta(p.currency);
      const amt = p.sold_price || p.sold_price_dp;
      const row = document.createElement('div');
      row.className = 'price-bar-row';
      row.innerHTML = `<strong style="color:${m.color}">${amt} ${m.label}</strong><span class="muted">${new Date(p.sold_at).toLocaleString()}</span>`;
      listEl.appendChild(row);
    });
  } catch (e) {
    statsEl.textContent = e.message || 'Failed to load price history.';
  }
}

async function loadDPMarket() {
  const searchVal = (document.getElementById('dpMarketSearch')?.value || '').trim();
  const box = document.getElementById('dpMarketList');
  box.innerHTML = '<div class="muted">Loading listings...</div>';

  let listings = [];
  try {
    const wlRes = await api('/market/watchlist').catch(() => ({ watchlist: [] }));
    const wl = wlRes.watchlist || [];
    watchedListingIds = new Set(wl.map(item => item.id));

    if (dpMarketModeFilter === 'watchlist') {
      listings = wl.filter(l => {
        if (dpMarketCurrencyFilter && (l.currency || 'dp') !== dpMarketCurrencyFilter) return false;
        if (searchVal && !(l.card_name || '').toLowerCase().includes(searchVal.toLowerCase())) return false;
        return true;
      });
    } else {
      const qs = new URLSearchParams({ limit: '30' });
      if (dpMarketModeFilter) qs.set('mode', dpMarketModeFilter);
      if (dpMarketCurrencyFilter) qs.set('currency', dpMarketCurrencyFilter);
      if (searchVal) qs.set('search', searchVal);
      const res = await api(`/market?${qs.toString()}`);
      listings = res.listings || [];
    }
  } catch (e) {
    box.innerHTML = `<div class="muted">${escapeHtml(e.message)}</div>`;
    return;
  }

  box.innerHTML = '';
  if (!listings.length) {
    box.innerHTML = `<div class="muted">${dpMarketModeFilter === 'watchlist' ? 'Your watchlist is empty — star any market listing to track it.' : 'No active listings match your filter.'}</div>`;
    return;
  }

  listings.forEach(l => {
    const isMine = currentAccountId && l.seller_id === currentAccountId;
    const isWatched = watchedListingIds.has(l.id);
    const exp = formatMarketExpiry(l.expires_at);
    const cur = mktCurMeta(l.currency);
    const priceAmt = l.price_amount || l.price_dp;
    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div class="market-row-card">
        <img class="market-thumb" src="${escapeHtml(l.card_image || 'assets/card-back.jpg')}" alt="${escapeHtml(l.card_name)}" loading="lazy" />
        <div style="min-width:0;">
          <div><strong>${escapeHtml(l.card_name)}</strong> x${l.quantity} <span class="pve-pill">${escapeHtml(l.mode.toUpperCase())}</span></div>
          <div class="muted" style="font-size:0.75rem;">${escapeHtml(l.seller_name || 'Duelist')}${exp ? ' • ' + escapeHtml(exp) : ''}</div>
        </div>
      </div>
      <div class="btn-row" style="flex-wrap:wrap;justify-content:flex-end;">
        <strong style="color:${cur.color}">${priceAmt.toLocaleString()} ${cur.label}</strong>
        <button class="btn-ghost sm market-watch-btn ${isWatched ? 'watching' : ''}" title="${isWatched ? 'Remove from Watchlist' : 'Add to Watchlist'}">${isWatched ? '⭐' : '☆'}</button>
        <button class="btn-ghost sm act-hist" title="7-Day Price History">📊</button>
        ${isMine ? '<button class="btn-ghost sm act-cancel">Cancel</button>' :
          l.mode === 'auction' ? '<button class="btn-cyan sm act-bid">Place Bid</button>' :
          '<button class="btn-gold sm act-buy">Buy</button>'}
      </div>
    `;
    div.querySelector('.market-watch-btn').onclick = async (e) => {
      await withBtnLoading(e.currentTarget, async () => {
        try {
          const r = await api(`/market/${l.id}/watch`, 'POST', {});
          toast(r.watching ? `Added ${l.card_name} to Watchlist.` : `Removed ${l.card_name} from Watchlist.`);
          loadDPMarket();
        } catch (err) { toast(err.message); }
      });
    };
    div.querySelector('.act-hist').onclick = () => openPriceHistoryModal(l.card_id, l.card_name);

    const buyBtn = div.querySelector('.act-buy');
    if (buyBtn) buyBtn.onclick = async (e) => {
      const ok = await dwConfirm({
        title: 'Confirm Market Purchase',
        message: `Buy ${l.quantity}x ${l.card_name} from ${l.seller_name} for ${priceAmt} ${cur.label}? (5% sale tax applies to seller)`,
        okLabel: `Buy (${priceAmt} ${cur.label})`,
      });
      if (!ok) return;
      await withBtnLoading(e.currentTarget, async () => {
        try { await api(`/market/${l.id}/buy`, 'POST', {}); toast(`Purchased ${l.card_name}!`); refreshHUD(); loadDPMarket(); populateMarketCardPickers(); }
        catch (err) { toast(err.message); }
      });
    };

    const bidBtn = div.querySelector('.act-bid');
    if (bidBtn) bidBtn.onclick = async (e) => {
      const minBid = priceAmt + cur.inc;
      const raw = await dwPrompt({
        title: `Bid on ${l.card_name}`,
        message: `Current bid is ${priceAmt} ${cur.label}. Your ${cur.label} is escrowed immediately and refunded if outbid.`,
        label: `Bid Amount (min ${minBid} ${cur.label})`,
        defaultValue: String(minBid),
        inputType: 'number',
        okLabel: 'Place Bid',
      });
      if (raw === null) return;
      const bidAmt = parseInt(raw, 10);
      if (!Number.isInteger(bidAmt) || bidAmt < minBid) { toast(`Bid must be at least ${minBid} ${cur.label}.`); return; }
      await withBtnLoading(e.currentTarget, async () => {
        try { await api(`/market/${l.id}/bid`, 'POST', { bid_amount: bidAmt }); toast(`Bid ${bidAmt} ${cur.label} placed!`); refreshHUD(); loadDPMarket(); }
        catch (err) { toast(err.message); }
      });
    };

    const cancelBtn = div.querySelector('.act-cancel');
    if (cancelBtn) cancelBtn.onclick = async (e) => {
      const ok = await dwConfirm({
        title: 'Cancel Listing',
        message: `Cancel your listing for ${l.quantity}x ${l.card_name}? The escrowed card will be returned to your Vault.`,
        okLabel: 'Cancel Listing',
      });
      if (!ok) return;
      await withBtnLoading(e.currentTarget, async () => {
        try { await api(`/market/${l.id}`, 'DELETE'); toast('Listing cancelled & card returned.'); loadDPMarket(); populateMarketCardPickers(); }
        catch (err) { toast(err.message); }
      });
    };
    box.appendChild(div);
  });
}

document.querySelectorAll('#dpMarketModeFilters [data-mkt-mode]').forEach(btn => {
  btn.addEventListener('click', () => {
    dpMarketModeFilter = btn.dataset.mktMode || '';
    document.querySelectorAll('#dpMarketModeFilters [data-mkt-mode]').forEach(b => b.classList.toggle('active', b === btn));
    loadDPMarket();
  });
});
document.querySelectorAll('#dpMarketCurrencyFilters [data-mkt-cur]').forEach(btn => {
  btn.addEventListener('click', () => {
    dpMarketCurrencyFilter = btn.dataset.mktCur || '';
    document.querySelectorAll('#dpMarketCurrencyFilters [data-mkt-cur]').forEach(b => b.classList.toggle('active', b === btn));
    loadDPMarket();
  });
});
document.getElementById('dpMarketSearch')?.addEventListener('keydown', (e) => {
  if (e.key === 'Enter') loadDPMarket();
});

document.getElementById('createDPListingBtn')?.addEventListener('click', async (e) => {
  const cardId = parseInt(document.getElementById('dpListCardSelect')?.value, 10);
  const currency = document.getElementById('dpListCurrency')?.value || 'dp';
  const meta = mktCurMeta(currency);
  const priceAmt = parseInt(document.getElementById('dpListPrice')?.value, 10);
  const mode = document.getElementById('dpListMode')?.value || 'buyout';
  if (!Number.isInteger(cardId) || cardId <= 0 || !Number.isInteger(priceAmt) || priceAmt < meta.min) {
    toast(`Select a card from your Vault and enter a price >= ${meta.min} ${meta.label}.`);
    return;
  }
  const fee = Math.max(1, Math.ceil(priceAmt * 0.02));
  const ok = await dwConfirm({
    title: `Create ${mode === 'auction' ? 'Auction' : 'Buyout'} Listing`,
    message: `List 1x card #${cardId} for ${priceAmt} ${meta.label} (${mode})? A ${fee} ${meta.label} listing fee (2%) will be deducted now.`,
    okLabel: 'List Card',
  });
  if (!ok) return;
  await withBtnLoading(e.currentTarget, async () => {
    try {
      await api('/market', 'POST', { card_id: cardId, quantity: 1, mode, currency, price_amount: priceAmt });
      toast(`Card listed on Player Market for ${priceAmt} ${meta.label}!`);
      refreshHUD(); loadDPMarket(); populateMarketCardPickers();
    } catch (err) { toast(err.message); }
  });
});

function formatTradeCurrencyParts(dp, sc, dust) {
  const parts = [];
  if (dp > 0) parts.push(`${dp} DP`);
  if (sc > 0) parts.push(`${sc} SC`);
  if (dust > 0) parts.push(`${dust} CP`);
  return parts;
}

async function loadTrades() {
  const { trades } = await api('/trades');
  const box = document.getElementById('tradesList');
  box.innerHTML = '';
  if (!trades || !trades.length) { box.innerHTML = '<div class="muted">No active or recent trades.</div>'; return; }
  trades.forEach(t => {
    const iAmInitiator = currentAccountId && t.initiator_id === currentAccountId;
    const partner = iAmInitiator ? (t.receiver_name || t.receiver_id.slice(0, 8)) : (t.initiator_name || t.initiator_id.slice(0, 8));
    const items = t.items || [];
    const offered = [
      ...items.filter(it => it.owner_id === t.initiator_id).map(it => `${it.card_name || '#' + it.card_id} x${it.quantity}`),
      ...formatTradeCurrencyParts(t.offered_dp, t.offered_sc, t.offered_dust),
    ];
    const requested = [
      ...items.filter(it => it.owner_id === t.receiver_id).map(it => `${it.card_name || '#' + it.card_id} x${it.quantity}`),
      ...formatTradeCurrencyParts(t.requested_dp, t.requested_sc, t.requested_dust),
    ];
    const taxParts = formatTradeCurrencyParts(t.tax_dp, t.tax_sc, t.tax_dust);
    const taxText = taxParts.length ? taxParts.join(' + ') : '0 DP';
    const myConfirmed = iAmInitiator ? t.initiator_confirmed : t.receiver_confirmed;
    const canAct = t.status !== 'completed' && t.status !== 'cancelled';

    const div = document.createElement('div');
    div.className = 'list-item';
    div.innerHTML = `
      <div style="min-width:0;">
        <div><strong>Trade ${escapeHtml(t.id.slice(0,8))}</strong> with <strong>${escapeHtml(partner)}</strong> — <span class="pve-pill">${escapeHtml(t.status.toUpperCase())}</span></div>
        <div class="trade-items-summary">
          ${offered.length ? `<strong>Offered:</strong> ${escapeHtml(offered.join(', '))}` : ''}
          ${offered.length && requested.length ? ' ⇄ ' : ''}
          ${requested.length ? `<strong>Requested:</strong> ${escapeHtml(requested.join(', '))}` : ''}
        </div>
        <div class="muted" style="font-size:0.74rem;">Tax Fee: ${escapeHtml(taxText)} • ${escapeHtml(formatMarketExpiry(t.expires_at))}</div>
      </div>
      <div class="btn-row">
        ${canAct && !myConfirmed ? '<button class="btn-cyan sm confirm-t">Confirm</button>' : ''}
        ${canAct ? '<button class="btn-ghost sm cancel-t">Cancel</button>' : ''}
      </div>
    `;
    const cBtn = div.querySelector('.confirm-t');
    if (cBtn) cBtn.onclick = async (e) => {
      const ok = await dwConfirm({
        title: 'Confirm Escrow Trade',
        message: `Confirm trade with ${partner}? Once both sides confirm, cards and currencies swap atomically (Tax Fee: ${taxText}; 24h card re-trade cooldown).`,
        okLabel: 'Confirm Trade',
      });
      if (!ok) return;
      await withBtnLoading(e.currentTarget, async () => {
        try { await api(`/trades/${t.id}/confirm`, 'PUT', {}); toast('Trade confirmed!'); refreshHUD(); loadTrades(); populateMarketCardPickers(); }
        catch (err) { toast(err.message); }
      });
    };
    const xBtn = div.querySelector('.cancel-t');
    if (xBtn) xBtn.onclick = async (e) => {
      const ok = await dwConfirm({
        title: 'Cancel Trade',
        message: `Cancel this trade offer with ${partner}?`,
        okLabel: 'Cancel Trade',
      });
      if (!ok) return;
      await withBtnLoading(e.currentTarget, async () => {
        try { await api(`/trades/${t.id}/cancel`, 'PUT', {}); toast('Trade cancelled.'); loadTrades(); }
        catch (err) { toast(err.message); }
      });
    };
    box.appendChild(div);
  });
}
document.getElementById('refreshMarketBtn').onclick = () => { populateMarketCardPickers(); loadDPMarket(); };
document.getElementById('refreshTradesBtn').onclick = loadTrades;
document.getElementById('copyAcctIdBtn')?.addEventListener('click', () => {
  if (!currentAccountId) { toast('Account UUID not loaded yet.'); return; }
  navigator.clipboard?.writeText(currentAccountId).then(() => toast(`Copied UUID: ${currentAccountId}`)).catch(() => toast(`Your UUID: ${currentAccountId}`));
});
document.getElementById('sendTradeBtn').onclick = async (e) => {
  const receiver_id = document.getElementById('tradeReceiverId').value.trim();
  const offerId = parseInt(document.getElementById('tradeOfferCardSelect')?.value, 10) || 0;
  const reqId = parseInt(document.getElementById('tradeRequestCardId')?.value, 10) || 0;
  const offCur = document.getElementById('tradeOfferCurrency')?.value || 'dp';
  const offAmt = Math.max(0, parseInt(document.getElementById('tradeOfferAmount')?.value, 10) || 0);
  const reqCur = document.getElementById('tradeRequestCurrency')?.value || 'dp';
  const reqAmt = Math.max(0, parseInt(document.getElementById('tradeRequestAmount')?.value, 10) || 0);

  if (!receiver_id) {
    toast('Enter a valid Receiver Account UUID.');
    return;
  }
  if (!offerId && !reqId && !offAmt && !reqAmt) {
    toast('Include at least one Card or Currency amount to negotiate a trade.');
    return;
  }
  const payload = {
    receiver_id,
    offered_cards: offerId > 0 ? [{ card_id: offerId, quantity: 1 }] : [],
    requested_cards: reqId > 0 ? [{ card_id: reqId, quantity: 1 }] : [],
    offered_dp: offCur === 'dp' ? offAmt : 0,
    offered_sc: offCur === 'sc' ? offAmt : 0,
    offered_dust: offCur === 'dust' ? offAmt : 0,
    offered_essence: 0,
    requested_dp: reqCur === 'dp' ? reqAmt : 0,
    requested_sc: reqCur === 'sc' ? reqAmt : 0,
    requested_dust: reqCur === 'dust' ? reqAmt : 0,
    requested_essence: 0,
  };
  const offDesc = [offerId > 0 ? `1x Card #${offerId}` : '', offAmt > 0 ? `${offAmt} ${mktCurMeta(offCur).label}` : ''].filter(Boolean).join(' + ') || 'Nothing';
  const reqDesc = [reqId > 0 ? `1x Card #${reqId}` : '', reqAmt > 0 ? `${reqAmt} ${mktCurMeta(reqCur).label}` : ''].filter(Boolean).join(' + ') || 'Nothing';
  const ok = await dwConfirm({
    title: 'Send Direct Trade Offer',
    message: `Offer [${offDesc}] in exchange for [${reqDesc}] with ${receiver_id.slice(0, 8)}...? (50 DP/card + 5% currency tax fee upon completion)`,
    okLabel: 'Send Offer',
  });
  if (!ok) return;
  await withBtnLoading(e.currentTarget, async () => {
    try {
      await api('/trades', 'POST', payload);
      toast('Trade offer sent!'); loadTrades();
    } catch (err) { toast(err.message); }
  });
};

// ==================== 8. STORE & DUEL PASS ====================
async function loadStorePacks() {
  const grid = document.getElementById('storePacksGrid');
  if (!grid) return;
  try {
    const { editions } = await api('/editions');
    const unlocked = (editions || []).filter(e => e.is_unlocked);
    grid.innerHTML = '';
    unlocked.forEach(ed => {
      const art = `https://images.ygoprodeck.com/images/sets/${encodeURIComponent(String(ed.code).toUpperCase())}.jpg`;
      const card = document.createElement('div');
      card.className = 'edition-card';
      card.style.cssText = 'display:flex;gap:12px;align-items:center;padding:12px;';
      card.innerHTML = `
        <img src="${art}" alt="${escapeHtml(ed.code)}" loading="lazy" onerror="this.src='assets/booster-pack.jpg'" style="width:62px;height:90px;object-fit:contain;border-radius:6px;flex-shrink:0;box-shadow:0 6px 16px rgba(0,0,0,0.55);" />
        <div style="flex:1;min-width:0;">
          <span class="edition-code" style="background:${ed.accent_color}">${escapeHtml(ed.code)}</span>
          <div style="font-weight:700;font-size:0.86rem;margin-top:4px;color:#fff;">${escapeHtml(ed.set_name)}</div>
          <div class="btn-row" style="margin-top:8px;gap:6px;flex-wrap:wrap;">
            <button type="button" class="btn-cyan sm shop-open-dp">🎴 1x • ${ed.pack_cost_dp} DP</button>
            <button type="button" class="btn-cyan sm shop-open-dp5">⚡ 5x • ${ed.pack_cost_dp * 5} DP</button>
            <button type="button" class="btn-gold sm shop-open-sc">💎 1x • ${ed.pack_cost_sc} SC</button>
          </div>
        </div>
      `;
      const buyFromShop = async (currency, qty = 1) => {
        selectedEdition = ed;
        updateSelectedEditionUI();
        await openPack(currency, qty, ed);
      };
      card.querySelector('.shop-open-dp').onclick = () => buyFromShop('dp', 1);
      card.querySelector('.shop-open-dp5').onclick = () => buyFromShop('dp', 5);
      card.querySelector('.shop-open-sc').onclick = () => buyFromShop('sc', 1);
      grid.appendChild(card);
    });
  } catch (e) { console.warn('Store packs:', e); }
}

let scMarketCurrency = ((window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase().startsWith('pt')) ? 'BRL' : 'USD';
let activeShopTab = 'all';

async function loadStore() {
  window.VIPHub?.loadVIP();
  loadStorePacks();
  if (typeof loadEditions === 'function') loadEditions();
  const [cat, pass] = await Promise.all([api('/store/catalog'), api('/pass/status')]);
  const scChip = document.getElementById('shopSCChip');
  const hudSC = document.getElementById('hudSC');
  if (scChip && hudSC) scChip.textContent = `💎 ${hudSC.textContent} SC`;
  document.getElementById('duelPassBox').innerHTML = `Season ${pass.season} • Active Tier: <strong style="color:var(--gold-bright)">${escapeHtml(pass.tier.toUpperCase())}</strong> • Level ${pass.tier_reached}`;

  const allItems = (cat.pay_to_fast_items || []).filter(it => !/essence|essência|foil/i.test(String(it.id || '') + ' ' + String(it.name || '')));
  const catColors = { boosts: '#38bdf8', resources: '#f4d27a', packs: '#c084fc' };

  const renderShopItems = () => {
    const filtered = (activeShopTab === 'boosts' || activeShopTab === 'resources' || activeShopTab === 'packs')
      ? allItems.filter(it => it.category === activeShopTab)
      : allItems;
    const countPill = document.getElementById('shopItemsCountPill');
    if (countPill) countPill.textContent = `${filtered.length} itens`;
    const box = document.getElementById('storeItemsList');
    if (!box) return;
    box.innerHTML = '';
    filtered.forEach(item => {
      const accent = catColors[item.category] || '#f4d27a';
      const div = document.createElement('div');
      div.style.cssText = `position:relative;display:flex;flex-direction:column;justify-content:space-between;gap:10px;padding:14px;border-radius:12px;background:radial-gradient(circle at top right,${accent}1f,rgba(15,12,8,0.96) 65%);border:1px solid ${accent}55;box-shadow:0 8px 22px rgba(0,0,0,0.45);`;
      const badgeHtml = item.badge
        ? `<span style="position:absolute;top:10px;right:10px;font-size:0.65rem;font-weight:800;padding:2px 7px;border-radius:999px;background:${accent};color:#0e0a05;letter-spacing:.05em;">${escapeHtml(item.badge)}</span>`
        : '';
      div.innerHTML = `
        ${badgeHtml}
        <div>
          <div style="width:44px;height:44px;border-radius:10px;display:flex;align-items:center;justify-content:center;font-size:1.45rem;background:${accent}22;border:1px solid ${accent}66;margin-bottom:8px;">${escapeHtml(item.icon || '🎁')}</div>
          <strong style="color:#fff;font-size:0.94rem;display:block;padding-right:52px;">${escapeHtml(item.name)}</strong>
          <div class="muted" style="font-size:0.78rem;line-height:1.4;margin-top:4px;">${escapeHtml(item.description)}</div>
        </div>
        <div class="btn-row" style="margin-top:4px;gap:6px;">
          <button type="button" class="btn-ghost sm shop-add-cart-btn" title="Adicionar ao carrinho">🛒 +</button>
          <button class="btn-gold full sm shop-buy-now-btn">💎 ${item.cost_sc} SC</button>
        </div>
      `;
      div.querySelector('.shop-add-cart-btn').onclick = () => {
        window.DWStoreCart?.addItem({
          item_type: 'sc_item',
          item_code: item.code,
          item_name: item.name,
          icon: item.icon || '🎁',
          quantity: 1,
          unit_cost_sc: item.cost_sc,
        });
      };
      div.querySelector('.shop-buy-now-btn').onclick = async (e) => {
        const ok = await dwConfirm({
          title: item.name,
          message: `Spend ${item.cost_sc} Soul Crystals on ${item.name}?`,
          okLabel: `Spend ${item.cost_sc} SC`,
        });
        if (!ok) return;
        await withBtnLoading(e.currentTarget, async () => {
          try {
            const r = await api('/store/spend', 'POST', { item_code: item.code });
            toast(r.effect || `Used ${item.name}! (${r.soul_crystals} SC left)`);
            await refreshHUD();
            if (scChip && document.getElementById('hudSC')) scChip.textContent = `💎 ${document.getElementById('hudSC').textContent} SC`;
            window.OfflineFarmUI?.refresh?.();
          } catch (err) { toast(err.message); }
        });
      };
      box.appendChild(div);
    });
  };

  const applyShopSectionVisibility = () => {
    const showItems = activeShopTab === 'all' || activeShopTab === 'boosts' || activeShopTab === 'resources' || activeShopTab === 'packs';
    const showPacks = activeShopTab === 'all' || activeShopTab === 'packs';
    const showVip = activeShopTab === 'all' || activeShopTab === 'vip';
    const showBundles = activeShopTab === 'all' || activeShopTab === 'bundles';
    document.getElementById('shopSecItems')?.classList.toggle('hidden', !showItems);
    document.getElementById('shopSecPacks')?.classList.toggle('hidden', !showPacks);
    document.getElementById('shopSecVip')?.classList.toggle('hidden', !showVip);
    document.getElementById('shopSecBundles')?.classList.toggle('hidden', !showBundles);
    window.ShopCarousel?.setVisible?.(activeShopTab === 'all');
    document.querySelectorAll('#shopFilterTabs [data-shop-tab]').forEach(btn => {
      btn.className = btn.dataset.shopTab === activeShopTab ? 'btn-gold sm' : 'btn-ghost sm';
    });
    renderShopItems();
  };

  document.querySelectorAll('#shopFilterTabs [data-shop-tab]').forEach(btn => {
    btn.onclick = () => {
      activeShopTab = btn.dataset.shopTab;
      applyShopSectionVisibility();
    };
  });
  applyShopSectionVisibility();

  const renderBundles = () => {
    const bBRL = document.getElementById('scMktBRL');
    const bUSD = document.getElementById('scMktUSD');
    if (bBRL) {
      bBRL.className = scMarketCurrency === 'BRL' ? 'btn-gold sm' : 'btn-ghost sm';
      bBRL.onclick = () => { scMarketCurrency = 'BRL'; renderBundles(); window.VIPHub?.rerender?.(); };
    }
    if (bUSD) {
      bUSD.className = scMarketCurrency === 'USD' ? 'btn-gold sm' : 'btn-ghost sm';
      bUSD.onclick = () => { scMarketCurrency = 'USD'; renderBundles(); window.VIPHub?.rerender?.(); };
    }
    const bBox = document.getElementById('scBundlesList');
    if (!bBox) return;
    bBox.innerHTML = '';
    (cat.sc_bundles || []).forEach((b, idx) => {
      const isBR = scMarketCurrency === 'BRL';
      const priceLabel = isBR
        ? `R$ ${((b.price_brl_cents || Math.round(b.price_usd_cents * 5)) / 100).toFixed(2).replace('.', ',')}`
        : `$${(b.price_usd_cents / 100).toFixed(2)}`;
      const methodsTxt = isBR ? 'Pix • Cartão' : 'Card • PayPal';
      const isBest = idx === (cat.sc_bundles.length - 1);
      const div = document.createElement('div');
      div.style.cssText = `position:relative;display:flex;flex-direction:column;justify-content:space-between;gap:10px;padding:16px;text-align:center;border-radius:12px;background:radial-gradient(circle at top,rgba(56,189,248,0.18),rgba(13,11,8,0.96) 68%);border:1px solid ${isBest ? '#f4d27a' : 'rgba(56,189,248,0.45)'};box-shadow:0 8px 24px rgba(0,0,0,0.45);`;
      div.innerHTML = `
        ${isBest ? '<span style="position:absolute;top:9px;right:9px;font-size:0.64rem;font-weight:800;padding:2px 7px;border-radius:999px;background:#f4d27a;color:#120d05;">BEST VALUE</span>' : ''}
        <div>
          <div style="font-size:1.7rem;margin-bottom:4px;">💎</div>
          <strong style="color:#fff;font-size:0.95rem;">${escapeHtml(b.name)}</strong>
          <div style="font-size:1.18rem;font-weight:800;color:var(--gold-bright);margin:6px 0 2px;">${b.soul_crystals.toLocaleString()} SC</div>
          ${b.bonus_sc ? `<div style="font-size:0.78rem;color:#4ade80;font-weight:700;">+${b.bonus_sc} Bônus SC</div>` : `<div class="muted" style="font-size:0.76rem;">&nbsp;</div>`}
          <div class="muted" style="font-size:0.72rem;margin-top:4px;">${methodsTxt}</div>
        </div>
        <div class="btn-row" style="gap:6px;">
          <button type="button" class="btn-ghost sm bundle-add-cart-btn" title="Adicionar ao carrinho">🛒 +</button>
          <button class="btn-gold full sm bundle-buy-now-btn">${priceLabel}</button>
        </div>
      `;
      div.querySelector('.bundle-add-cart-btn').onclick = () => {
        window.DWStoreCart?.addItem({
          item_type: 'sc_bundle',
          item_code: b.code,
          item_name: b.name,
          icon: '💎',
          quantity: 1,
          price_brl_cents: b.price_brl_cents || Math.round(b.price_usd_cents * 5),
          price_usd_cents: b.price_usd_cents,
        });
      };
      div.querySelector('.bundle-buy-now-btn').onclick = async (e) => {
        if (window.DWStoreCart && typeof window.DWStoreCart.addItem === 'function' && typeof window.DWStoreCart.open === 'function') {
          window.DWStoreCart.addItem({
            item_type: 'sc_bundle',
            item_code: b.code,
            item_name: b.name,
            icon: '💎',
            quantity: 1,
            price_brl_cents: b.price_brl_cents || Math.round(b.price_usd_cents * 5),
            price_usd_cents: b.price_usd_cents,
          });
          window.DWStoreCart.open('cart');
          return;
        }
        await withBtnLoading(e.currentTarget, async () => {
          try {
            const payMethod = isBR ? 'pix' : 'paypal';
            const res = await api('/store/orders', 'POST', {
              currency: scMarketCurrency,
              payment_method: payMethod,
              items: [{ item_type: 'sc_bundle', item_code: b.code, quantity: 1 }],
            });
            if (window.DWStoreCart && typeof window.DWStoreCart.openOrder === 'function') {
              window.DWStoreCart.openOrder(res.order);
            } else {
              toast(`Pedido ${res.order?.order_number || ''} criado!`);
            }
          } catch (err) { toast(err.message); }
        });
      };
      bBox.appendChild(div);
    });
  };
  renderBundles();
}
function dailyBonusStorageKey() {
  const acct = (typeof currentAccountId === 'string' && currentAccountId) ? currentAccountId : 'default';
  return `dw_daily_bonus_claimed_${acct}`;
}

function syncDailyBonusBtn() {
  const btn = document.getElementById('dailyBonusBtn');
  if (!btn) return;
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
  const L = (en, pt, es) => (lang.startsWith('pt') ? pt : lang.startsWith('es') ? es : en);
  const badge = document.getElementById('dailyBonusBadge');
  const kicker = document.getElementById('dailyBonusKicker');
  const reward = document.getElementById('dailyBonusReward');
  const icon = btn.querySelector('.db-icon-box');

  const ts = Number(localStorage.getItem(dailyBonusStorageKey()) || 0);
  const claimedToday = ts > 0 && (Date.now() - ts) < 24 * 60 * 60 * 1000;

  btn.classList.toggle('ready', !claimedToday);
  btn.classList.toggle('claimed', claimedToday);
  if (claimedToday) {
    if (icon) icon.textContent = '✅';
    if (badge) badge.textContent = L('OK', 'PAGO', 'LISTO');
    if (kicker) kicker.textContent = L('CLAIMED TODAY', 'RESGATADO HOJE', 'RECLAMADO HOY');
    if (reward) reward.textContent = L('Come back in 24h', 'Volte em 24h', 'Vuelve en 24h');
  } else {
    if (icon) icon.textContent = '🎁';
    if (badge) badge.textContent = L('FREE', 'GRÁTIS', 'GRATIS');
    if (kicker) kicker.textContent = L('DAILY BONUS', 'BÔNUS DIÁRIO', 'BONO DIARIO');
    if (reward) reward.textContent = '+5 💎 Soul Crystals';
  }
}
window.syncDailyBonusBtn = syncDailyBonusBtn;

document.getElementById('dailyBonusBtn')?.addEventListener('click', async (e) => {
  const btn = e.currentTarget;
  if (btn.classList.contains('claimed')) {
    const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    toast(lang.startsWith('pt') ? '✅ Bônus diário já resgatado! Volte em 24h.' : '✅ Daily bonus already claimed today!');
    return;
  }
  await withBtnLoading(btn, async () => {
    try {
      const r = await api('/store/daily-bonus', 'POST', {});
      localStorage.setItem(dailyBonusStorageKey(), String(Date.now()));
      if (typeof playSFX === 'function') playSFX('victory');
      const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
      toast(lang.startsWith('pt') ? `🎁 Resgatado +${r.claimed_sc} SC grátis!` : `🎁 Claimed +${r.claimed_sc} SC!`);
      refreshHUD();
      syncDailyBonusBtn();
    } catch (err) {
      if (/already claimed/i.test(String(err.message || ''))) {
        localStorage.setItem(dailyBonusStorageKey(), String(Date.now()));
        syncDailyBonusBtn();
      }
      toast(err.message);
    }
  });
});
document.addEventListener('DOMContentLoaded', () => setTimeout(syncDailyBonusBtn, 400));
document.getElementById('subGoldPassBtn').onclick = async (e) => {
  const ok = await dwConfirm({
    title: 'Activate Gold Duel Pass',
    message: 'Activate Gold Duel Pass (+500 Soul Crystals immediately)?',
    okLabel: 'Activate Gold Pass',
  });
  if (!ok) return;
  await withBtnLoading(e.currentTarget, async () => {
    try { await api('/pass/subscribe', 'POST', { tier: 'gold' }); toast('Gold Duel Pass Activated (+500 SC)!'); refreshHUD(); loadStore(); }
    catch (err) { toast(err.message); }
  });
};
document.getElementById('subShadowPassBtn').onclick = async (e) => {
  const ok = await dwConfirm({
    title: 'Activate Shadow Duel Pass',
    message: 'Activate Shadow Duel Pass (+1000 Soul Crystals immediately)?',
    okLabel: 'Activate Shadow Pass',
  });
  if (!ok) return;
  await withBtnLoading(e.currentTarget, async () => {
    try { await api('/pass/subscribe', 'POST', { tier: 'shadow' }); toast('Shadow Duel Pass Activated (+1000 SC)!'); refreshHUD(); loadStore(); }
    catch (err) { toast(err.message); }
  });
};

// Global Escape shortcut to close modals/drawers
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    if (dwConfirmResolver) closeDwConfirm(false);
    document.getElementById('priceHistoryModal')?.classList.add('hidden');
    document.getElementById('duelistDeckModal')?.classList.add('hidden');
    document.getElementById('cardModal')?.classList.add('hidden');
    document.getElementById('settingsModal')?.classList.add('hidden');
    document.getElementById('activityDrawer')?.classList.add('hidden');
    hideDuelCardPreview();
  }
});

if (token) enterApp();

// ==================== FLOATING POST-DUEL ACTION BUTTONS (REMATCH / CONTINUE / EXIT) ====================
window.setupDuelOutcomeActions = function (st, isLivePvP = false) {
  const rematchBtn = document.getElementById('outcomeRematchBtn');
  const continueBtn = document.getElementById('outcomeContinueBtn');
  const exitBtn = document.getElementById('outcomeExitBtn');
  const outEl = document.getElementById('duelOutcomeOverlay');
  if (!rematchBtn || !continueBtn || !exitBtn || !outEl) return;

  const lang = (window.DW_I18N?.getLang?.() || localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (lang.startsWith('pt') ? pt : (lang.startsWith('es') ? es : en));

  const hideOutcome = () => {
    outEl.classList.add('hidden');
    if (typeof window.stopOutcomeCountdown === 'function') window.stopOutcomeCountdown();
    bgArenaAutoOutcomeUntil = 0;
  };
  const launchManualDuel = async (url, toastMsg) => {
    try {
      hideOutcome();
      const logEl = document.getElementById('duelLog');
      if (logEl) logEl.textContent = '';
      if (typeof playSFX === 'function') playSFX('turnChange');
      const { duel } = await api(url, 'POST', {});
      if (duel.tower_floor > 0 && typeof window.openFloatingDuel === 'function') {
        window.openFloatingDuel(`🗼 Torre do Milênio — Andar ${duel.tower_floor} • ${duel.opponent_name}`);
      } else if (duel.raid_id && typeof window.openFloatingDuel === 'function') {
        window.openFloatingDuel(`👹 Shadow Boss Raid • ${duel.opponent_name}`);
      } else if (duel.puzzle_id && typeof window.openFloatingDuel === 'function') {
        window.openFloatingDuel(`🧩 Puzzle • ${duel.opponent_name}`);
      } else if (typeof switchTab === 'function') {
        switchTab('farm');
      }
      renderManualBoard(duel);
      document.getElementById('duelStage')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      if (toastMsg && typeof toast === 'function') toast(toastMsg);
    } catch (e) {
      if (typeof playSFX === 'function') playSFX('error');
      if (typeof toast === 'function') toast(e.message || 'Could not start duel');
    }
  };

  rematchBtn.textContent = L('🔁 Rematch', '🔁 Revanche', '🔁 Revancha');
  exitBtn.textContent = L('🏠 Exit', '🏠 Sair', '🏠 Salir');
  rematchBtn.classList.remove('hidden');
  continueBtn.classList.remove('hidden');
  exitBtn.classList.remove('hidden');

  if (isLivePvP) {
    if (st.mode === 'friendly') {
      rematchBtn.classList.add('hidden');
    } else {
      rematchBtn.onclick = (e) => {
        e.stopPropagation();
        hideOutcome();
        window.LivePvP?.startQueue(st.mode === 'casual' ? 'casual' : 'ranked');
      };
    }
    continueBtn.classList.add('hidden');
    exitBtn.onclick = (e) => {
      e.stopPropagation();
      hideOutcome();
      if (typeof switchTab === 'function') switchTab('pvp');
    };
    return;
  }

  if (st.tower_floor > 0) {
    const isBossCleared = st.player_won && (st.tower_floor % 5 === 0);
    const isTowerDone = st.player_won && st.tower_floor >= 50;
    rematchBtn.textContent = st.player_won
      ? L('🔁 Rematch', '🔁 Revanche', '🔁 Revancha')
      : L('🔁 Restart F1', '🔁 Recomeçar F1', '🔁 Reiniciar F1');
    rematchBtn.onclick = (e) => {
      e.stopPropagation();
      launchManualDuel('/pve/tower/duel', L('🗼 Millennium Tower duel started!', '🗼 Duelo na Torre iniciado!', '¡Duelo en la Torre iniciado!'));
    };
    if (st.player_won && !isTowerDone) {
      continueBtn.textContent = isBossCleared
        ? L('🏛️ Sanctuary Blessing', '🏛️ Escolher Bênção', '🏛️ Bendición')
        : L(`➡️ Floor ${st.tower_floor + 1}`, `➡️ Andar ${st.tower_floor + 1}`, `➡️ Piso ${st.tower_floor + 1}`);
      continueBtn.onclick = (e) => {
        e.stopPropagation();
        if (isBossCleared) {
          hideOutcome();
          window.closeFloatingDuel?.();
          if (typeof switchTab === 'function') switchTab('tower');
        } else {
          launchManualDuel('/pve/tower/duel', `🗼 Floor ${st.tower_floor + 1}!`);
        }
      };
    } else {
      continueBtn.classList.add('hidden');
    }
    exitBtn.onclick = (e) => {
      e.stopPropagation();
      hideOutcome();
      if (typeof switchTab === 'function') switchTab('tower');
    };
    return;
  }

  if (st.raid_id) {
    rematchBtn.onclick = (e) => {
      e.stopPropagation();
      launchManualDuel('/pve/raid/duel', L('👹 Challenging Shadow Boss again!', '👹 Enfrentando o Boss novamente!', '¡Desafiando al Jefe de nuevo!'));
    };
    continueBtn.textContent = L('👹 View Raid & Chests', '👹 Ver Raid e Baús', '👹 Ver Raid y Cofres');
    continueBtn.onclick = (e) => {
      e.stopPropagation();
      hideOutcome();
      if (typeof switchTab === 'function') switchTab('raid');
    };
    exitBtn.onclick = (e) => {
      e.stopPropagation();
      hideOutcome();
      if (typeof switchTab === 'function') switchTab('farm');
    };
    return;
  }

  if (st.puzzle_id) {
    rematchBtn.onclick = (e) => {
      e.stopPropagation();
      launchManualDuel(`/pve/puzzles/${st.puzzle_id}/start`, L('🧩 Puzzle restarted!', '🧩 Puzzle reiniciado!', '¡Puzzle reiniciado!'));
    };
    if (st.player_won) {
      continueBtn.textContent = L('➡️ Next Puzzle', '➡️ Próximo Puzzle', '➡️ Siguiente Puzzle');
      continueBtn.onclick = (e) => {
        e.stopPropagation();
        hideOutcome();
        if (typeof switchTab === 'function') switchTab('puzzles');
      };
    } else {
      continueBtn.classList.add('hidden');
    }
    exitBtn.onclick = (e) => {
      e.stopPropagation();
      hideOutcome();
      if (typeof switchTab === 'function') switchTab('puzzles');
    };
    return;
  }

  // Standard Arena / Campaign PvE duel
  rematchBtn.onclick = (e) => {
    e.stopPropagation();
    hideOutcome();
    document.getElementById('startDuelBtn')?.click();
  };
  if (st.player_won && (st.story_mode || st.subzone_id > 0)) {
    continueBtn.textContent = L('➡️ Campaign', '➡️ Prosseguir', '➡️ Continuar');
    continueBtn.onclick = (e) => {
      e.stopPropagation();
      hideOutcome();
      window.closeFloatingDuel?.();
      if (typeof switchTab === 'function') switchTab('campaign');
    };
  } else {
    continueBtn.classList.add('hidden');
  }
  exitBtn.onclick = (e) => {
    e.stopPropagation();
    hideOutcome();
  };
};

// ==================== PARALLEL BACKGROUND ARENA AUTO & SESSION STATS ====================
let bgArenaAuto = { running: false, wins: 0, losses: 0, dp_earned: 0, xp_earned: 0, drops: 0, current_opponent: '', current_turn: 0 };
let bgArenaAutoTimer = null;
let bgArenaAutoLastCount = 0;
let bgArenaAutoLastMirrorKey = '';
let bgArenaAutoCurrentInterval = 0;
let bgArenaAutoInFlight = false;
let bgArenaAutoOutcomeUntil = 0;
let bgArenaAutoInitialized = false;
let outcomeCountdownInterval = null;

window.stopOutcomeCountdown = function () {
  if (outcomeCountdownInterval) {
    clearInterval(outcomeCountdownInterval);
    outcomeCountdownInterval = null;
  }
  const cdEl = document.getElementById('outcomeCountdown');
  if (cdEl) {
    cdEl.classList.add('hidden');
    cdEl.textContent = '';
  }
};

window.startOutcomeCountdown = function (targetMs) {
  window.stopOutcomeCountdown();
  const cdEl = document.getElementById('outcomeCountdown');
  if (!cdEl) return;
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
  const update = () => {
    const remMs = Math.max(0, targetMs - Date.now());
    const remSec = (remMs / 1000).toFixed(1);
    cdEl.textContent = lang.startsWith('pt')
      ? `⏳ Próxima partida em ${remSec}s...`
      : lang.startsWith('es')
        ? `⏳ Próxima partida en ${remSec}s...`
        : `⏳ Next match in ${remSec}s...`;
    cdEl.classList.remove('hidden');
    if (remMs <= 0) {
      if (outcomeCountdownInterval) {
        clearInterval(outcomeCountdownInterval);
        outcomeCountdownInterval = null;
      }
      if ((typeof bgArenaAuto !== 'undefined' && bgArenaAuto.running) || (typeof manualAutoOn !== 'undefined' && manualAutoOn)) {
        document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
        cdEl.classList.add('hidden');
      }
    }
  };
  update();
  outcomeCountdownInterval = setInterval(update, 100);
};

function isArenaBoardMirrorSafe() {
  const farmTab = document.getElementById('tab-farm');
  const floatingModal = document.getElementById('floatingDuelModal');
  const floatingOpen = floatingModal && !floatingModal.classList.contains('hidden');
  const hasInteractiveDuel = manualState && !manualState.finished && manualState.slot !== 'arena_auto';
  const startingFg = typeof startingManualDuel !== 'undefined' && startingManualDuel;
  return !!(farmTab && farmTab.classList.contains('active') && !floatingOpen && !hasInteractiveDuel && !startingFg && !duelRunning && !window.LivePvP?.isActive?.());
}

window.toggleUnifiedArenaAuto = async function () {
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (lang.startsWith('pt') ? pt : lang.startsWith('es') ? es : en);
  try {
    if (bgArenaAuto.running) {
      const res = await api('/duels/pve/arena-auto/stop', 'POST', {});
      bgArenaAuto = res?.arena_auto || { running: false };
      manualAutoOn = false;
      bgArenaAutoLastMirrorKey = '';
      if (bgArenaAutoTimer) { clearInterval(bgArenaAutoTimer); bgArenaAutoTimer = null; bgArenaAutoCurrentInterval = 0; }
      if (window._autoNextDuelTimer) { clearTimeout(window._autoNextDuelTimer); window._autoNextDuelTimer = null; }
      window.stopOutcomeCountdown();
      bgArenaAutoOutcomeUntil = 0;
      if (manualState && manualState.slot === 'arena_auto') {
        manualState = null;
        document.getElementById('manualHandTray')?.classList.add('hidden');
      }
      toast(L('⏸ Arena AUTO stopped.', '⏸ Arena AUTO parado.', '⏸ Arena AUTO detenido.'));
    } else {
      // Stop any legacy foreground timer so there is only ever ONE Arena AUTO worker
      setManualAutoMode(false, true, false);
      if (window._autoNextDuelTimer) { clearTimeout(window._autoNextDuelTimer); window._autoNextDuelTimer = null; }
      bgArenaAutoLastMirrorKey = '';
      const logEl = document.getElementById('duelLog');
      if (logEl) logEl.textContent = '';
      const zone_id = (typeof activeZoneId === 'number' && activeZoneId > 0) ? activeZoneId : 1;
      const duelist_id = activeDuelistId || '';
      const diff = document.getElementById('duelDifficultySelect')?.value || 'normal';
      const speed = parseInt(document.getElementById('duelSpeedSelect')?.value || '280', 10) || 280;
      const res = await api('/duels/pve/arena-auto/start', 'POST', { zone_id, duelist_id, difficulty: diff, speed });
      bgArenaAuto = res?.arena_auto || { running: true };
      manualAutoOn = true;
      toast(L(
        '🤖 Arena AUTO active! Mirrors live here and keeps running in the background while you play other modes.',
        '🤖 Arena AUTO ativo! Espelha ao vivo aqui e continua farmando em segundo plano em outros modos.',
        '🤖 ¡Arena AUTO activo! Se refleja aquí y sigue en segundo plano.'
      ));
      startBgArenaAutoPoll();
      await pollBgArenaAuto();
    }
    updateAutoSwitchUI();
    window.syncArenaFarmBar();
  } catch (e) {
    toast(e.message);
  }
};

function startBgArenaAutoPoll() {
  const speedVal = parseInt(document.getElementById('duelSpeedSelect')?.value || '280', 10) || 280;
  const mirrorPollMs = speedVal >= 240 ? 900 : 550;
  const desiredMs = (bgArenaAuto.running && isArenaBoardMirrorSafe()) ? mirrorPollMs : 3500;
  if (bgArenaAutoTimer && bgArenaAutoCurrentInterval === desiredMs) return;
  if (bgArenaAutoTimer) clearInterval(bgArenaAutoTimer);
  bgArenaAutoCurrentInterval = desiredMs;
  bgArenaAutoTimer = setInterval(() => {
    if (!document.hidden && token) pollBgArenaAuto();
  }, desiredMs);
}

async function pollBgArenaAuto() {
  if (bgArenaAutoInFlight) return;
  bgArenaAutoInFlight = true;
  try {
    const mirrorBefore = isArenaBoardMirrorSafe();
    const shouldIncludeDuel = mirrorBefore && (bgArenaAuto.running || !bgArenaAutoInitialized);
    if (bgArenaAuto.running) startBgArenaAutoPoll();
    const res = await api(shouldIncludeDuel ? '/duels/pve/arena-auto/status?include_duel=1' : '/duels/pve/arena-auto/status');
    const mirror = isArenaBoardMirrorSafe();
    if (res && res.arena_auto) {
      const wasRunning = !!bgArenaAuto.running;
      const prevCount = bgArenaAutoLastCount;
      bgArenaAuto = res.arena_auto;
      if (bgArenaAuto.running && !wasRunning) startBgArenaAutoPoll();
      const hasInteractiveForeground = manualState && !manualState.finished && manualState.slot !== 'arena_auto';
      if (!hasInteractiveForeground) {
        manualAutoOn = !!bgArenaAuto.running;
      }
      const newCount = Number(bgArenaAuto.wins || 0) + Number(bgArenaAuto.losses || 0);
      bgArenaAutoLastCount = newCount;
      updateAutoSwitchUI();
      window.syncArenaFarmBar();

      if (!bgArenaAutoInitialized) {
        bgArenaAutoInitialized = true;
        // Safety retry right after update refresh in case server resumeArenaAutoWorker is still finishing
        if (!bgArenaAuto.running) {
          setTimeout(() => { if (token && !bgArenaAuto.running) pollBgArenaAuto(); }, 3000);
          setTimeout(() => { if (token && !bgArenaAuto.running) pollBgArenaAuto(); }, 7000);
        }
      } else if (newCount > prevCount) {
        if (typeof refreshHUD === 'function') refreshHUD();
        if (typeof loadDailyQuests === 'function') loadDailyQuests();
        if (mirror) {
          try { window.CardFX?.clear?.(); } catch (_) {}
          clearPhaseSequenceTimers();
          const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
          const isPT = lang.startsWith('pt');
          const isES = lang.startsWith('es');
          const won = !!bgArenaAuto.last_won;
          const opp = bgArenaAuto.last_opponent || 'Rival';
          const lastDP = Number(bgArenaAuto.last_dp || 0);
          const lastXP = Number(bgArenaAuto.last_xp || 0);
          const dropName = bgArenaAuto.last_card_drop || '';
          const dropTxt = dropName ? ` • 🎁 DROP: ${dropName}!` : '';
          const rawInMs = Number(bgArenaAuto.next_duel_in_ms);
          const delayMs = (Number.isFinite(rawInMs) && rawInMs > 0)
            ? Math.min(5000, rawInMs)
            : (bgArenaAuto.next_duel_at
              ? Math.min(5000, Math.max(0, bgArenaAuto.next_duel_at - Date.now()))
              : 4000);
          const nextMs = Date.now() + delayMs;
          bgArenaAutoOutcomeUntil = nextMs;

          const outEl = document.getElementById('duelOutcomeOverlay');
          if (outEl) {
            outEl.className = `duel-outcome ${won ? '' : 'defeat'}`;
            const titleEl = document.getElementById('outcomeTitle');
            if (titleEl) {
              titleEl.textContent = won
                ? (isPT ? 'VITÓRIA' : isES ? 'VICTORIA' : 'VICTORY')
                : (isPT ? 'DERROTA' : isES ? 'DERROTA' : 'DEFEAT');
            }
            const subEl = document.getElementById('outcomeSub');
            if (subEl) {
              subEl.textContent = `vs ${opp} • +${lastDP} DP • +${lastXP} XP${dropTxt}`;
            }
            if (typeof window.setupDuelOutcomeActions === 'function') {
              window.setupDuelOutcomeActions({
                zone_id: bgArenaAuto.zone_id,
                duelist_id: bgArenaAuto.duelist_id,
                difficulty: bgArenaAuto.difficulty,
                player_won: won,
              }, false);
            }
            if (bgArenaAuto.running) {
              window.startOutcomeCountdown(nextMs);
            } else {
              window.stopOutcomeCountdown();
            }
          }
          if (typeof playSFX === 'function') playSFX(won ? 'victory' : 'defeat');
          if (dropName && typeof toast === 'function') toast(`🎁 AUTO Drop: ${dropName}!`);
          // Reset log cleanly for the next mirrored match
          const logEl = document.getElementById('duelLog');
          if (logEl) logEl.textContent = '';
        }
      }

      if (mirror && res.current_duel && bgArenaAuto.running) {
        // Hold the board on the match result + countdown until the timer finishes
        if (bgArenaAutoOutcomeUntil > 0 && Date.now() < bgArenaAutoOutcomeUntil) {
          return;
        }
        if (bgArenaAutoOutcomeUntil > 0) {
          bgArenaAutoOutcomeUntil = 0;
        }
        const staleOutEl = document.getElementById('duelOutcomeOverlay');
        if (staleOutEl && !staleOutEl.classList.contains('hidden')) {
          staleOutEl.classList.add('hidden');
          window.stopOutcomeCountdown();
        }
        const d = res.current_duel;
        const evSig = (d.last_events || []).map(e => `${e.turn}:${e.action}:${e.details?.length || 0}`).join('|');
        const key = `${d.duel_id}|${d.turn}|${d.phase}|${d.player_lp}|${d.opponent_lp}|${(d.player_field || []).length}|${(d.opponent_field || []).length}|${(d.hand || []).length}|${evSig}`;
        if (key !== bgArenaAutoLastMirrorKey) {
          const isNewDuel = !bgArenaAutoLastMirrorKey.startsWith(`${d.duel_id}|`);
          bgArenaAutoLastMirrorKey = key;
          if (isNewDuel) {
            const logEl = document.getElementById('duelLog');
            if (logEl) logEl.textContent = '';
          }
          renderManualBoard(d, true);
        }
      } else if (mirror && Date.now() >= bgArenaAutoOutcomeUntil && bgArenaAutoOutcomeUntil > 0 && bgArenaAuto.running) {
        bgArenaAutoOutcomeUntil = 0;
        document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
        window.stopOutcomeCountdown();
      }

      if (bgArenaAuto.running && !bgArenaAutoTimer) startBgArenaAutoPoll();
      if (!bgArenaAuto.running && bgArenaAutoTimer) {
        clearInterval(bgArenaAutoTimer);
        bgArenaAutoTimer = null;
        bgArenaAutoCurrentInterval = 0;
        bgArenaAutoLastMirrorKey = '';
      }
    }
  } catch (_) {}
  finally {
    bgArenaAutoInFlight = false;
  }
}

// Automatically promotes foreground Arena AUTO into the independent server-side
// background slot before launching Tower, Story, Raid, or Puzzle duels.
window.handoffArenaAutoToBg = async function () {
  if (!manualAutoOn) return;
  if (manualState && (manualState.tower_floor || manualState.raid_id || manualState.puzzle_id || manualState.subzone_id || manualState.story_mode)) {
    return;
  }
  try {
    if (!bgArenaAuto.running) {
      const zone_id = parseInt(manualState?.zone_id || activeZoneId || '1', 10) || 1;
      const duelist_id = activeDuelistId || manualState?.duelist_id || '';
      const diff = document.getElementById('duelDifficultySelect')?.value || manualState?.difficulty || 'normal';
      const res = await api('/duels/pve/arena-auto/start', 'POST', { zone_id, duelist_id, difficulty: diff });
      bgArenaAuto = res?.arena_auto || { running: true };
      startBgArenaAutoPoll();
    }
    setManualAutoMode(false, true, false);
    if (window._autoNextDuelTimer) {
      clearTimeout(window._autoNextDuelTimer);
      window._autoNextDuelTimer = null;
    }
    window.syncArenaFarmBar();
    toast('🤖 Arena AUTO movido para segundo plano! Seu duelo especial começou sem interromper o farm.');
  } catch (_) {}
};

const arenaFarmStats = { wins: 0, losses: 0, dp: 0, xp: 0, drops: 0 };
window.syncArenaFarmBar = function () {
  const bar = document.getElementById('arenaFarmSessionBar');
  const isBg = !!bgArenaAuto.running;
  const totalW = arenaFarmStats.wins + Number(bgArenaAuto.wins || 0);
  const totalL = arenaFarmStats.losses + Number(bgArenaAuto.losses || 0);
  const totalDP = arenaFarmStats.dp + Number(bgArenaAuto.dp_earned || 0);
  const totalXP = arenaFarmStats.xp + Number(bgArenaAuto.xp_earned || 0);
  const totalDrops = arenaFarmStats.drops + Number(bgArenaAuto.drops || 0);
  const activeAny = manualAutoOn || isBg;
  const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const isPT = lang.startsWith('pt');
  const isES = lang.startsWith('es');

  if (bar) {
    bar.classList.toggle('hidden', !activeAny && (totalW + totalL) === 0);
    const pill = document.getElementById('afbStatusPill');
    if (pill) {
      pill.textContent = activeAny
        ? (isPT ? '🤖 FARMANDO' : (isES ? '🤖 FARMEANDO' : '🤖 FARMING'))
        : (isPT ? '⏸ PAUSADO' : (isES ? '⏸ PAUSADO' : '⏸ PAUSED'));
      pill.className = `pve-pill ${activeAny ? 'ok' : ''}`;
    }
    const rec = document.getElementById('afbRecord');
    const dpEl = document.getElementById('afbDP');
    const xpEl = document.getElementById('afbXP');
    const drEl = document.getElementById('afbDrops');
    if (rec) rec.textContent = `${totalW}W / ${totalL}L`;
    if (dpEl) dpEl.textContent = `+${totalDP.toLocaleString()} DP`;
    if (xpEl) xpEl.textContent = `+${totalXP.toLocaleString()} XP`;
    if (drEl) drEl.textContent = `🎁 ${totalDrops}`;
  }

  // Keep persistent bottom dock synced with background Arena AUTO (parallel with any mode!)
  const dockText = document.getElementById('dockAutoText');
  const dockRec = document.getElementById('dockAutoRecord');
  const dockDP = document.getElementById('dockAutoDP');
  const dockDot = document.getElementById('dockAutoDot');
  const dockToggle = document.getElementById('dockAutoToggleBtn');
  if (dockText) {
    if (isBg) {
      const opp = bgArenaAuto.current_opponent ? ` • ${bgArenaAuto.current_opponent} (T${bgArenaAuto.current_turn || 1})` : '';
      dockText.textContent = (isPT ? '🤖 AUTO BG: ATIVO' : (isES ? '🤖 AUTO BG: ACTIVO' : '🤖 AUTO BG: ON')) + opp;
    } else if (manualAutoOn) {
      dockText.textContent = isPT ? '🤖 Arena AUTO: ATIVO' : (isES ? '🤖 Arena AUTO: ACTIVO' : '🤖 Arena AUTO: ON');
    } else {
      dockText.textContent = isPT ? '⏸ Arena AUTO: Inativo' : (isES ? '⏸ Arena AUTO: Inactivo' : '⏸ Arena AUTO: OFF');
    }
  }
  if (dockRec) {
    dockRec.textContent = isPT ? `${totalW}V / ${totalL}D` : `${totalW}W / ${totalL}L`;
  }
  if (dockDP) dockDP.textContent = `+${totalDP.toLocaleString()} DP`;
  if (dockDot) dockDot.style.background = activeAny ? '#4ade80' : '#a99f8b';
  if (dockToggle) {
    const oppName = isBg ? (bgArenaAuto.current_opponent || 'Arena') : (manualState?.opponent_name || 'Arena');
    const oppTurn = isBg ? (bgArenaAuto.current_turn || 1) : (manualState?.turn || 1);
    const lbl = activeAny
      ? (isPT ? `AUTO (${totalW}V/${totalL}D)` : (isES ? `AUTO (${totalW}V/${totalL}D)` : `AUTO (${totalW}W/${totalL}L)`))
      : 'AUTO BG';
    dockToggle.innerHTML = `<img src="assets/ui/tb-auto.png?v=20261225p" class="tb-emblem-xs" alt="" /><span>${lbl}</span>`;
    dockToggle.title = activeAny
      ? `${isBg ? 'AUTO BG' : 'Arena AUTO'} • ${oppName} (T${oppTurn}) • +${totalDP.toLocaleString()} DP`
      : (isPT ? 'Iniciar Arena AUTO em segundo plano' : 'Start background Arena AUTO');
    dockToggle.className = activeAny ? 'dock-pill gold' : 'dock-pill';
    dockToggle.style.whiteSpace = 'nowrap';
  }
};
window.recordArenaFarmDuel = function (st) {
  if (!st) return;
  if (st.player_won) arenaFarmStats.wins++;
  else arenaFarmStats.losses++;
  arenaFarmStats.dp += Number(st.dp_awarded || 0);
  arenaFarmStats.xp += Number(st.xp_awarded || 0);
  if (st.card_dropped) arenaFarmStats.drops++;
  window.syncArenaFarmBar();
};
document.getElementById('afbResetBtn')?.addEventListener('click', () => {
  arenaFarmStats.wins = 0;
  arenaFarmStats.losses = 0;
  arenaFarmStats.dp = 0;
  arenaFarmStats.xp = 0;
  arenaFarmStats.drops = 0;
  window.syncArenaFarmBar();
});

// ==================== YGOIDLE-STYLE DUEL LOG TICKER + FULL HISTORY MODAL & EXTRA DECK POPOVER ====================
(function initArenaTickerAndExtraPopover() {
  const logEl = document.getElementById('duelLog');
  const tickerTxt = document.getElementById('duelLogTickerText');
  const tickerBtn = document.getElementById('duelLogTickerBtn');
  const logModal = document.getElementById('duelLogModal');
  const closeLogBtn = document.getElementById('closeDuelLogModalBtn');

  function syncTickerFromLog() {
    if (!logEl || !tickerTxt) return;
    const lines = String(logEl.textContent || '')
      .split('\n')
      .map(s => s.trim())
      .filter(s => s && !s.startsWith('==='));
    if (lines.length > 0) {
      tickerTxt.textContent = lines[lines.length - 1];
    }
  }

  if (logEl) {
    new MutationObserver(syncTickerFromLog).observe(logEl, {
      childList: true,
      characterData: true,
      subtree: true,
    });
    syncTickerFromLog();
  }

  tickerBtn?.addEventListener('click', () => {
    playSFX('click');
    logModal?.classList.remove('hidden');
    if (logEl) logEl.scrollTop = logEl.scrollHeight;
  });
  closeLogBtn?.addEventListener('click', () => logModal?.classList.add('hidden'));
  logModal?.addEventListener('click', (e) => {
    if (e.target === logModal) logModal.classList.add('hidden');
  });

  const toggleExtraPopover = () => {
    const tray = document.getElementById('manualExtraDeckTray');
    const cnt = Number(document.getElementById('manualExtraDeckCount')?.textContent || '0');
    if (!tray) return;
    if (cnt <= 0) {
      const lang = (window.DW_I18N?.getLang?.() || localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
      toast(lang.startsWith('pt') ? 'Nenhum monstro de Fusão no Extra Deck deste duelo.' : 'No Fusion monsters in Extra Deck for this duel.');
      return;
    }
    playSFX('click');
    tray.classList.toggle('hidden');
  };
  document.getElementById('youExtraZoneBtn')?.addEventListener('click', toggleExtraPopover);
  document.getElementById('arenaOpenExtraBtn')?.addEventListener('click', toggleExtraPopover);
  document.getElementById('closeExtraPopoverBtn')?.addEventListener('click', () => {
    document.getElementById('manualExtraDeckTray')?.classList.add('hidden');
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      logModal?.classList.add('hidden');
      document.getElementById('manualExtraDeckTray')?.classList.add('hidden');
    }
  });
})();
