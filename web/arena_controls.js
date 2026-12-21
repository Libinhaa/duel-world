// ==================== STYLIZED ARENA CONTROLS (RIVAL PICKER, DIFFICULTY & SPEED BUTTONS) ====================
(function () {
  const getLang = () => {
    const raw = (window.getLang ? window.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    if (raw.startsWith('pt')) return 'pt';
    if (raw.startsWith('es')) return 'es';
    return 'en';
  };
  const L = (en, pt, es) => (getLang() === 'pt' ? pt : (getLang() === 'es' ? es : en));

  function buildControls() {
    const rivalSel = document.getElementById('rivalSelect');
    const diffSel = document.getElementById('duelDifficultySelect');
    const speedSel = document.getElementById('duelSpeedSelect');
    const stageControls = document.querySelector('.stage-controls');
    if (!rivalSel || !diffSel || !speedSel || !stageControls) return;
    if (document.getElementById('arenaRichControls')) return;

    // Keep native selects hidden as single source of truth so all existing handlers stay 100% intact
    rivalSel.classList.add('arena-native-hidden');
    diffSel.classList.add('arena-native-hidden');
    speedSel.classList.add('arena-native-hidden');

    const wrap = document.createElement('div');
    wrap.id = 'arenaRichControls';
    wrap.className = 'arena-rich-bar';
    wrap.innerHTML = `
      <div class="arena-ctrl-group arena-rival-group">
        <span class="arena-ctrl-label" id="acRivalLbl">🎭 RIVAL</span>
        <div class="arena-rival-dropdown">
          <button type="button" class="arena-rival-trigger" id="acRivalTrigger">
            <span id="acRivalCurrent">Select Rival</span>
            <span class="arena-caret">▾</span>
          </button>
          <div class="arena-rival-menu hidden" id="acRivalMenu"></div>
        </div>
      </div>

      <div class="arena-ctrl-group">
        <span class="arena-ctrl-label" id="acDiffLbl">⚖️ DIFFICULTY</span>
        <div class="arena-seg-group" id="acDiffGroup">
          <button type="button" class="arena-seg-btn diff-normal" data-diff="normal" title="Base: ~75 DP / 140 XP (+VIP/Tier)">
            <span>🛡️ Normal</span><small>1.0x</small>
          </button>
          <button type="button" class="arena-seg-btn diff-hard" data-diff="hard" title="Base: ~165 DP / 308 XP (+VIP/Tier)">
            <span>⚔️ Hard</span><small>2.2x</small>
          </button>
          <button type="button" class="arena-seg-btn diff-shadow" data-diff="shadow" title="Base: ~285 DP / 532 XP (+VIP/Tier)">
            <span>👁️ Shadow</span><small>3.8x</small>
          </button>
        </div>
      </div>

      <div class="arena-ctrl-group">
        <span class="arena-ctrl-label" id="acSpeedLbl">⏱️ SPEED</span>
        <div class="arena-seg-group" id="acSpeedGroup">
          <button type="button" class="arena-seg-btn speed-btn" data-speed="280"><span>▶ 1x</span></button>
          <button type="button" class="arena-seg-btn speed-btn" data-speed="160"><span>⏩ 2x</span></button>
          <button type="button" class="arena-seg-btn speed-btn" data-speed="70"><span>⚡ 4x</span></button>
        </div>
      </div>
    `;

    const btnRow = stageControls.querySelector('.btn-row');
    if (btnRow) {
      stageControls.insertBefore(wrap, btnRow);
    } else {
      stageControls.appendChild(wrap);
    }

    const trigger = wrap.querySelector('#acRivalTrigger');
    const curTxt = wrap.querySelector('#acRivalCurrent');
    // Portal menu directly onto <body> so parent overflow:hidden / clip-path can NEVER clip it!
    const oldLocalMenu = wrap.querySelector('#acRivalMenu');
    if (oldLocalMenu) oldLocalMenu.remove();
    const menu = document.createElement('div');
    menu.id = 'acRivalMenu';
    menu.className = 'arena-rival-menu hidden';
    document.body.appendChild(menu);

    function positionMenu() {
      const rect = trigger.getBoundingClientRect();
      const maxH = 300;
      const spaceBelow = window.innerHeight - rect.bottom - 12;
      const spaceAbove = rect.top - 12;
      menu.style.left = `${Math.max(8, Math.min(rect.left, window.innerWidth - Math.max(rect.width, 280) - 8))}px`;
      menu.style.width = `${Math.min(window.innerWidth - 16, Math.max(rect.width, 280))}px`;
      if (spaceBelow < 180 && spaceAbove > spaceBelow) {
        menu.style.top = 'auto';
        menu.style.bottom = `${window.innerHeight - rect.top + 6}px`;
        menu.style.maxHeight = `${Math.min(maxH, Math.max(140, spaceAbove))}px`;
      } else {
        menu.style.bottom = 'auto';
        menu.style.top = `${rect.bottom + 6}px`;
        menu.style.maxHeight = `${Math.min(maxH, Math.max(140, spaceBelow))}px`;
      }
    }

    function syncLabels() {
      wrap.querySelector('#acRivalLbl').textContent = L('🎭 RIVAL', '🎭 DUELISTA', '🎭 RIVAL');
      wrap.querySelector('#acDiffLbl').textContent = L('⚖️ DIFFICULTY', '⚖️ DIFICULDADE', '⚖️ DIFICULTAD');
      wrap.querySelector('#acSpeedLbl').textContent = L('⏱️ SPEED', '⏱️ VELOCIDADE', '⏱️ VELOCIDAD');
      const dN = wrap.querySelector('[data-diff="normal"] span');
      const dH = wrap.querySelector('[data-diff="hard"] span');
      const dS = wrap.querySelector('[data-diff="shadow"] span');
      if (dN) dN.textContent = L('🛡️ Normal', '🛡️ Normal', '🛡️ Normal');
      if (dH) dH.textContent = L('⚔️ Hard', '⚔️ Difícil', '⚔️ Difícil');
      if (dS) dS.textContent = L('👁️ Shadow', '👁️ Sombrio', '👁️ Sombrío');
    }

    function syncDiff() {
      const val = diffSel.value || 'normal';
      wrap.querySelectorAll('#acDiffGroup .arena-seg-btn').forEach(b => {
        b.classList.toggle('active', b.dataset.diff === val);
      });
    }

    function syncSpeed() {
      const val = speedSel.value || '160';
      wrap.querySelectorAll('#acSpeedGroup .arena-seg-btn').forEach(b => {
        b.classList.toggle('active', b.dataset.speed === val);
      });
    }

    function syncRivals() {
      const opts = Array.from(rivalSel.options || []);
      const selOpt = opts[rivalSel.selectedIndex] || opts[0];
      curTxt.textContent = selOpt ? selOpt.textContent.trim() : L('Select Rival', 'Escolher Duelista', 'Elegir Rival');

      if (!opts.length) {
        menu.innerHTML = `<div class="arena-rival-empty">${L('Loading duelists...', 'Carregando duelistas...', 'Cargando duelistas...')}</div>`;
        return;
      }
      menu.innerHTML = opts.map(o => {
        const isActive = o.value === rivalSel.value;
        const safeText = o.textContent.replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
        const safeVal = o.value.replace(/"/g, '&quot;');
        return `<button type="button" class="arena-rival-opt ${isActive ? 'active' : ''}" data-val="${safeVal}">
          <span class="aro-icon">${isActive ? '⚔️' : '◈'}</span>
          <span class="aro-name">${safeText}</span>
        </button>`;
      }).join('');
      menu.querySelectorAll('.arena-rival-opt').forEach(btn => {
        btn.addEventListener('click', (e) => {
          e.stopPropagation();
          rivalSel.value = btn.dataset.val;
          rivalSel.dispatchEvent(new Event('change', { bubbles: true }));
          menu.classList.add('hidden');
          if (typeof playSFX === 'function') playSFX('click');
          syncRivals();
        });
      });
    }

    trigger.addEventListener('click', (e) => {
      e.stopPropagation();
      syncRivals();
      const opening = menu.classList.contains('hidden');
      menu.classList.toggle('hidden');
      if (opening) positionMenu();
      if (typeof playSFX === 'function') playSFX('click');
    });
    document.addEventListener('click', () => menu.classList.add('hidden'));
    window.addEventListener('resize', () => { if (!menu.classList.contains('hidden')) positionMenu(); });
    window.addEventListener('scroll', () => { if (!menu.classList.contains('hidden')) positionMenu(); }, true);

    wrap.querySelectorAll('#acDiffGroup .arena-seg-btn').forEach(btn => {
      btn.addEventListener('click', () => {
        diffSel.value = btn.dataset.diff;
        diffSel.dispatchEvent(new Event('change', { bubbles: true }));
        if (typeof playSFX === 'function') playSFX('click');
        syncDiff();
      });
    });

    wrap.querySelectorAll('#acSpeedGroup .arena-seg-btn').forEach(btn => {
      btn.addEventListener('click', () => {
        speedSel.value = btn.dataset.speed;
        speedSel.dispatchEvent(new Event('change', { bubbles: true }));
        if (typeof playSFX === 'function') playSFX('click');
        syncSpeed();
      });
    });

    // Keep rich UI synced when code mutates the underlying selects
    const obs = new MutationObserver(() => syncRivals());
    obs.observe(rivalSel, { childList: true, subtree: true });
    rivalSel.addEventListener('change', syncRivals);
    diffSel.addEventListener('change', syncDiff);
    speedSel.addEventListener('change', syncSpeed);

    if (typeof window.applyArenaPrefs === 'function') window.applyArenaPrefs();
    syncLabels();
    syncDiff();
    syncSpeed();
    syncRivals();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => setTimeout(buildControls, 150));
  } else {
    setTimeout(buildControls, 150);
  }
})();
