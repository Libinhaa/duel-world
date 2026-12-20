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
          <button type="button" class="arena-seg-btn diff-normal" data-diff="normal">
            <span>🛡️ Normal</span><small>1.0x</small>
          </button>
          <button type="button" class="arena-seg-btn diff-hard" data-diff="hard">
            <span>⚔️ Hard</span><small>2.2x</small>
          </button>
          <button type="button" class="arena-seg-btn diff-shadow" data-diff="shadow">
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
    const menu = wrap.querySelector('#acRivalMenu');
    const curTxt = wrap.querySelector('#acRivalCurrent');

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
      menu.classList.toggle('hidden');
      if (typeof playSFX === 'function') playSFX('click');
    });
    document.addEventListener('click', () => menu.classList.add('hidden'));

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
