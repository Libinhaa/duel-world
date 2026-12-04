// ==================== CONTENT TIMERS, FLOATING NOTIFICATIONS & SETTINGS ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const STORAGE_KEY = 'dw_notif_settings_v1';

  const DEFAULT_SETTINGS = {
    enabled: true,
    idlefarm: true,
    missions: true,
    raid: true,
    tower: true,
    store: true,
    campaign: true,
  };

  function loadSettings() {
    try {
      const raw = JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}');
      return { ...DEFAULT_SETTINGS, ...raw };
    } catch (_) {
      return { ...DEFAULT_SETTINGS };
    }
  }

  let settings = loadSettings();
  function saveSettings() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
  }

  // Live readiness state fetched from backend
  const state = {
    farmStart: null,
    farmCapHrs: 12,
    farmActive: false,
    missionsReady: 0,
    raidKeys: 0,
    towerFloor: 1,
    towerLP: 8000,
    vipDailyReady: false,
    scDailyClaimedAt: null,
  };

  const notifiedThisSession = new Set();
  let tickInterval = null;
  let syncInterval = null;

  function fmtHMS(sec) {
    const s = Math.max(0, Math.floor(sec));
    const h = Math.floor(s / 3600);
    const m = Math.floor((s % 3600) / 60);
    const r = s % 60;
    if (h >= 24) {
      const d = Math.floor(h / 24);
      return `${d}d ${h % 24}h`;
    }
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(r).padStart(2, '0')}`;
  }

  function secsUntilNextUTCMidnight() {
    const now = new Date();
    const next = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate() + 1, 0, 0, 0);
    return Math.max(0, Math.floor((next - now.getTime()) / 1000));
  }

  function secsUntilNextMondayUTC() {
    const now = new Date();
    const day = now.getUTCDay(); // 0=Sun..6=Sat
    const daysUntilMon = (8 - day) % 7 || 7;
    const next = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate() + daysUntilMon, 0, 0, 0);
    return Math.max(0, Math.floor((next - now.getTime()) / 1000));
  }

  function setNavTimer(key, text, isReady) {
    const el = $('navTimer-' + key);
    if (!el) return;
    el.textContent = text;
    el.classList.toggle('ready', !!isReady);
  }

  function pushFloatingNotification(key, icon, title, subtitle, targetTab) {
    if (!settings.enabled || !settings[key]) return;
    if (notifiedThisSession.has(key)) return;
    notifiedThisSession.add(key);

    const stack = $('floatingNotifStack');
    if (!stack) return;
    const card = document.createElement('div');
    card.className = 'float-notif-card';
    card.innerHTML = `
      <div class="fn-icon">${icon}</div>
      <div class="fn-body">
        <div class="fn-title">${escapeHtml(title)}</div>
        <div class="fn-sub">${escapeHtml(subtitle)}</div>
      </div>
      <div class="fn-actions">
        <button class="btn-gold sm fn-go">Go →</button>
        <button class="btn-ghost sm fn-close" title="Dismiss">✕</button>
      </div>
    `;
    card.querySelector('.fn-go').onclick = () => {
      playSFX('click');
      card.remove();
      if (typeof switchTab === 'function' && targetTab) switchTab(targetTab);
    };
    card.querySelector('.fn-close').onclick = () => card.remove();
    stack.appendChild(card);

    // Auto-dismiss after 14s so screen stays clean
    setTimeout(() => {
      if (card.parentNode) {
        card.classList.add('fade-out');
        setTimeout(() => card.remove(), 260);
      }
    }, 14000);
  }

  function computeItems() {
    const dailyResetSec = secsUntilNextUTCMidnight();
    const weeklyResetSec = secsUntilNextMondayUTC();

    // 1. Idle Farm
    let farmReady = false;
    let farmPill = 'IDLE';
    let farmDetail = 'Deploy to a Story-Arc Zone to start earning';
    if (state.farmActive && state.farmStart) {
      const elapsedSec = Math.max(0, Math.floor((Date.now() - state.farmStart.getTime()) / 1000));
      const capSec = (state.farmCapHrs || 12) * 3600;
      const remSec = Math.max(0, capSec - elapsedSec);
      if (remSec === 0) {
        farmReady = true;
        farmPill = 'FULL!';
        farmDetail = 'Offline cap reached — collect rewards now!';
      } else if (elapsedSec >= 600) {
        farmReady = true;
        farmPill = 'READY';
        farmDetail = `Rewards ready • Cap in ${fmtHMS(remSec)}`;
      } else {
        farmPill = fmtHMS(600 - elapsedSec);
        farmDetail = `Accruing • Ready in ${fmtHMS(600 - elapsedSec)} (Cap: ${fmtHMS(remSec)})`;
      }
    }

    // 2. Daily Missions
    const mReady = state.missionsReady > 0;
    const mPill = mReady ? `READY (${state.missionsReady})` : fmtHMS(dailyResetSec);
    const mDetail = mReady
      ? `${state.missionsReady} mission reward(s) ready to claim!`
      : `Resets in ${fmtHMS(dailyResetSec)}`;

    // 3. Shadow Boss Raid
    const rReady = state.raidKeys > 0;
    const rPill = rReady ? `${state.raidKeys}/3 READY` : fmtHMS(dailyResetSec);
    const rDetail = rReady
      ? `${state.raidKeys}/3 Daily Raid Keys available`
      : `Keys refill in ${fmtHMS(dailyResetSec)}`;

    // 4. Millennium Tower
    const tReady = state.towerLP > 0 && state.towerFloor <= 50;
    const tPill = tReady ? `F${state.towerFloor}` : fmtHMS(weeklyResetSec);
    const tDetail = tReady
      ? `Floor ${state.towerFloor}/50 ready (${state.towerLP} LP) • Reset in ${fmtHMS(weeklyResetSec)}`
      : `Weekly reset in ${fmtHMS(weeklyResetSec)}`;

    // 5. Shop & VIP Daily Check-In
    const sReady = state.vipDailyReady;
    const sPill = sReady ? 'READY' : fmtHMS(dailyResetSec);
    const sDetail = sReady
      ? 'Daily +25 VIP Pts & Daily +15 SC check-in ready!'
      : `Next daily bonus in ${fmtHMS(dailyResetSec)}`;

    // 6. Campaign 2x Spotlight
    const cPill = fmtHMS(dailyResetSec);
    const cDetail = `Next 2x Spotlight Guardian rotates in ${fmtHMS(dailyResetSec)}`;

    return [
      { key: 'idlefarm', tab: 'idlefarm', icon: '🌾', name: 'Story-Arc Idle Farm', pill: farmPill, detail: farmDetail, ready: farmReady },
      { key: 'missions', tab: 'missions', icon: '📋', name: 'Daily Missions', pill: mPill, detail: mDetail, ready: mReady },
      { key: 'raid', tab: 'raid', icon: '👹', name: 'Shadow Boss Raid', pill: rPill, detail: rDetail, ready: rReady },
      { key: 'tower', tab: 'tower', icon: '🗼', name: 'Millennium Tower', pill: tPill, detail: tDetail, ready: tReady },
      { key: 'store', tab: 'store', icon: '🎁', name: 'Shop & Daily VIP', pill: sPill, detail: sDetail, ready: sReady },
      { key: 'campaign', tab: 'campaign', icon: '🗺️', name: 'Campaign 2x Spotlight', pill: cPill, detail: cDetail, ready: false },
    ];
  }

  function renderAllTimers(allowNotify = false) {
    const items = computeItems();
    items.forEach(it => {
      setNavTimer(it.key, it.pill, it.ready);
      if (allowNotify && it.ready) {
        pushFloatingNotification(it.key, it.icon, `${it.name} is READY!`, it.detail, it.tab);
      }
    });

    const listEl = $('settingsTimersList');
    if (listEl && !$('settingsModal')?.classList.contains('hidden')) {
      listEl.innerHTML = items.map(it => `
        <div class="list-item" style="padding:8px 11px;font-size:0.8rem;">
          <div>
            <strong>${it.icon} ${escapeHtml(it.name)}</strong>
            <div class="muted" style="font-size:0.74rem;">${escapeHtml(it.detail)}</div>
          </div>
          <span class="pve-pill ${it.ready ? 'ok' : ''}">${escapeHtml(it.pill)}</span>
        </div>
      `).join('');
    }
  }

  async function syncFromServer(allowNotify = false) {
    if (!token) return;
    const [hudRes, questRes, raidRes, towerRes, vipRes] = await Promise.allSettled([
      api('/me/hud'),
      api('/quests/daily'),
      api('/pve/raid'),
      api('/pve/tower'),
      api('/vip/status'),
    ]);

    if (hudRes.status === 'fulfilled' && hudRes.value) {
      const h = hudRes.value;
      state.farmActive = !!(h.active_farm_zone && h.farm_last_collected);
      state.farmStart = h.farm_last_collected ? new Date(h.farm_last_collected) : null;
      state.farmCapHrs = h.farm_offline_cap_hours || 12;
    }
    if (questRes.status === 'fulfilled' && questRes.value?.quests) {
      state.missionsReady = questRes.value.quests.filter(q => !q.completed && q.progress >= q.target).length;
    }
    if (raidRes.status === 'fulfilled' && raidRes.value?.raid) {
      state.raidKeys = raidRes.value.raid.keys_remaining || 0;
    }
    if (towerRes.status === 'fulfilled' && towerRes.value?.tower) {
      state.towerFloor = towerRes.value.tower.current_floor || 1;
      state.towerLP = towerRes.value.tower.current_lp ?? 8000;
    }
    if (vipRes.status === 'fulfilled' && vipRes.value?.vip) {
      state.vipDailyReady = !!vipRes.value.vip.can_daily_claim;
    }

    renderAllTimers(allowNotify);
  }

  function syncSettingsUI() {
    const master = $('notifMasterToggle');
    if (master) master.checked = !!settings.enabled;
    const grid = $('notifPerContentToggles');
    if (grid) {
      grid.classList.toggle('disabled-section', !settings.enabled);
      grid.querySelectorAll('input[data-notif]').forEach(inp => {
        inp.checked = !!settings[inp.dataset.notif];
        inp.disabled = !settings.enabled;
      });
    }
  }

  function openSettings() {
    syncSettingsUI();
    $('settingsModal')?.classList.remove('hidden');
    renderAllTimers(false);
  }

  $('hudSettingsBtn')?.addEventListener('click', () => { playSFX('click'); openSettings(); });
  $('closeSettingsModalBtn')?.addEventListener('click', () => $('settingsModal')?.classList.add('hidden'));
  $('notifMasterToggle')?.addEventListener('change', (e) => {
    settings.enabled = e.target.checked;
    saveSettings();
    syncSettingsUI();
    if (!settings.enabled && $('floatingNotifStack')) $('floatingNotifStack').innerHTML = '';
    toast(settings.enabled ? '🔔 Floating content notifications enabled.' : '🔕 Floating content notifications disabled.');
  });
  $('notifPerContentToggles')?.addEventListener('change', (e) => {
    const inp = e.target.closest('input[data-notif]');
    if (!inp) return;
    settings[inp.dataset.notif] = inp.checked;
    saveSettings();
  });
  $('testNotifBtn')?.addEventListener('click', () => {
    if (!settings.enabled) {
      toast('Enable Floating Content Notifications above to test alerts.');
      return;
    }
    notifiedThisSession.delete('_test');
    settings._test = true;
    pushFloatingNotification('_test', '🔔', 'Content Ready Alert!', 'You will receive alerts like this whenever content timers finish.', 'farm');
    delete settings._test;
  });

  function start() {
    stop();
    notifiedThisSession.clear();
    syncSettingsUI();
    syncFromServer(true);
    tickInterval = setInterval(() => renderAllTimers(false), 1000);
    syncInterval = setInterval(() => syncFromServer(true), 60000);
  }

  function stop() {
    if (tickInterval) { clearInterval(tickInterval); tickInterval = null; }
    if (syncInterval) { clearInterval(syncInterval); syncInterval = null; }
    if ($('floatingNotifStack')) $('floatingNotifStack').innerHTML = '';
  }

  window.ContentTimers = {
    start,
    stop,
    sync: () => syncFromServer(false),
    openSettings,
  };
})();
