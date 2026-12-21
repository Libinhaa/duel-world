// ==================== SINGLE ACTIVE TAB LOCK (PREVENT MULTI-TAB CONFLICTS) ====================
(function () {
  const TAB_ID_KEY = 'dw_tab_id_v1';
  let TAB_ID = '';
  try {
    TAB_ID = sessionStorage.getItem(TAB_ID_KEY) || '';
    if (!TAB_ID) {
      TAB_ID = `${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
      sessionStorage.setItem(TAB_ID_KEY, TAB_ID);
    }
  } catch {
    TAB_ID = `${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
  }
  const LOCK_KEY = 'dw_active_tab_lock_v1';
  const CHANNEL_NAME = 'dw_single_tab_channel_v1';
  const HEARTBEAT_MS = 2500;
  const STALE_MS = 7000;

  let isLockedOut = false;
  let bc = null;

  function lang() {
    const l = (window.DW_I18N && window.DW_I18N.getLang ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    if (l.startsWith('pt')) return 'pt';
    if (l.startsWith('es')) return 'es';
    return 'en';
  }
  const L = (en, pt, es) => (lang() === 'pt' ? pt : lang() === 'es' ? es : en);

  function showLockOverlay() {
    isLockedOut = true;
    let ov = document.getElementById('dwSingleTabOverlay');
    if (!ov) {
      ov = document.createElement('div');
      ov.id = 'dwSingleTabOverlay';
      ov.style.cssText = [
        'position:fixed',
        'inset:0',
        'z-index:10080',
        'display:flex',
        'align-items:center',
        'justify-content:center',
        'padding:20px',
        'background:rgba(5,7,14,0.96)',
        'backdrop-filter:blur(10px)',
      ].join(';');
      ov.innerHTML = `
        <div class="chamfer-panel" style="width:min(460px,94vw);text-align:center;padding:26px 22px;border:1.5px solid rgba(244,210,122,0.55);border-radius:16px;">
          <div style="font-size:2.4rem;margin-bottom:10px;">⚠️</div>
          <h3 class="cinzel" style="margin:0 0 8px;color:#fde047;">${L('Account Open in Another Tab', 'Conta já aberta em outra aba', 'Cuenta abierta en otra pestaña')}</h3>
          <p class="muted" style="font-size:0.86rem;line-height:1.5;margin:0 0 18px;">
            ${L(
              'Only one active tab is allowed per account at a time to prevent duel, reward, and farm conflicts.',
              'Apenas uma aba ativa por conta é permitida por vez para evitar conflitos em duelos, recompensas e farm.',
              'Solo se permite una pestaña activa por cuenta para evitar conflictos.'
            )}
          </p>
          <button type="button" class="btn-gold sm" id="dwTakeOverTabBtn">🔄 ${L('Use This Tab Instead', 'Usar esta aba aqui', 'Usar esta pestaña aquí')}</button>
        </div>
      `;
      document.body.appendChild(ov);
      ov.querySelector('#dwTakeOverTabBtn').onclick = () => {
        claimLock(true);
        window.location.reload();
      };
    }
    ov.style.display = 'flex';
  }

  function hideLockOverlay() {
    isLockedOut = false;
    const ov = document.getElementById('dwSingleTabOverlay');
    if (ov) ov.style.display = 'none';
  }

  function readLock() {
    try {
      const raw = localStorage.getItem(LOCK_KEY);
      return raw ? JSON.parse(raw) : null;
    } catch { return null; }
  }

  function writeLock() {
    try {
      localStorage.setItem(LOCK_KEY, JSON.stringify({ tabId: TAB_ID, ts: Date.now() }));
    } catch {}
  }

  function claimLock(force = false) {
    if (!force) {
      const cur = readLock();
      if (cur && cur.tabId !== TAB_ID && Date.now() - (cur.ts || 0) < STALE_MS) {
        showLockOverlay();
        return false;
      }
    }
    writeLock();
    hideLockOverlay();
    if (bc) {
      try { bc.postMessage({ type: 'claim', tabId: TAB_ID }); } catch {}
    }
    return true;
  }

  try {
    if (typeof BroadcastChannel !== 'undefined') {
      bc = new BroadcastChannel(CHANNEL_NAME);
      bc.onmessage = (ev) => {
        const msg = ev.data;
        if (!msg || msg.tabId === TAB_ID) return;
        if (msg.type === 'claim') {
          showLockOverlay();
        }
      };
    }
  } catch {}

  window.addEventListener('storage', (e) => {
    if (e.key !== LOCK_KEY || !e.newValue) return;
    try {
      const data = JSON.parse(e.newValue);
      if (data && data.tabId && data.tabId !== TAB_ID) {
        showLockOverlay();
      }
    } catch {}
  });

  function releaseLock() {
    const cur = readLock();
    if (cur && cur.tabId === TAB_ID) {
      try { localStorage.removeItem(LOCK_KEY); } catch {}
    }
  }

  window.addEventListener('beforeunload', releaseLock);
  window.addEventListener('pagehide', releaseLock);

  // Initial check + heartbeat keepalive
  claimLock(false);
  setInterval(() => {
    if (!isLockedOut) writeLock();
  }, HEARTBEAT_MS);

  window.DW_SINGLE_TAB = { claimLock, releaseLock, tabId: TAB_ID };
})();
