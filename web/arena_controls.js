// ==================== YGOIDLE-INSPIRED TOP-LEFT ARENA CONTROLS (RIVAL RIBBON + [IDLE | JOGAR] & SPEED) ====================
(function () {
  const getLang = () => {
    const raw = (window.DW_I18N?.getLang?.() || localStorage.getItem('dw_lang') || 'en').toLowerCase();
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
    wrap.className = 'yg-tl-controls-stack';
    wrap.innerHTML = `
      <div class="yg-tl-row1">
        <div class="arena-rival-dropdown">
          <button type="button" class="arena-rival-trigger yg-rival-pill" id="acRivalTrigger" title="Escolher Oponente">
            <span class="yg-rival-ico">⚔️</span>
            <span id="acRivalCurrent">Select Rival</span>
            <span class="arena-caret">▾</span>
          </button>
        </div>

        <div class="arena-seg-group yg-diff-pills" id="acDiffGroup">
          <button type="button" class="arena-seg-btn diff-normal" data-diff="normal" title="Normal (1.0x Recompensas)">
            <span>Normal</span>
          </button>
          <button type="button" class="arena-seg-btn diff-hard" data-diff="hard" title="Difícil (2.2x Recompensas)">
            <span>Hard</span>
          </button>
          <button type="button" class="arena-seg-btn diff-shadow" data-diff="shadow" title="Sombrio (3.8x Recompensas)">
            <span>Shadow</span>
          </button>
        </div>
      </div>

      <div class="yg-tl-row2">
        <div class="yg-mode-segmented" id="acModeGroup" role="group" aria-label="Duel Mode">
          <button type="button" class="yg-mode-btn" id="acModeIdleBtn" data-mode="idle" title="Auto-Duel contínuo (Idle)">
            Idle
          </button>
          <button type="button" class="yg-mode-btn active" id="acModePlayBtn" data-mode="play" title="Controle manual turno a turno (Jogar)">
            Jogar
          </button>
        </div>

        <div class="arena-seg-group yg-speed-pills" id="acSpeedGroup">
          <button type="button" class="arena-seg-btn speed-btn" data-speed="280"><span>1×</span></button>
          <button type="button" class="arena-seg-btn speed-btn" data-speed="160"><span>2×</span></button>
          <button type="button" class="arena-seg-btn speed-btn" data-speed="70"><span>4×</span></button>
        </div>
      </div>
    `;

    const btnRow = stageControls.querySelector('.btn-row');
    if (btnRow) {
      stageControls.insertBefore(wrap, btnRow);
      // Move #startDuelBtn cleanly into Row 1 right next to Difficulty pills!
      const startBtn = document.getElementById('startDuelBtn');
      const row1 = wrap.querySelector('.yg-tl-row1');
      if (startBtn && row1) {
        row1.appendChild(startBtn);
      }
    } else {
      stageControls.appendChild(wrap);
    }

    const trigger = wrap.querySelector('#acRivalTrigger');
    const curTxt = wrap.querySelector('#acRivalCurrent');
    const menu = document.createElement('div');
    menu.id = 'acRivalMenu';
    menu.className = 'arena-rival-menu hidden';
    document.body.appendChild(menu);

    function positionMenu() {
      const rect = trigger.getBoundingClientRect();
      const maxH = 300;
      const spaceBelow = window.innerHeight - rect.bottom - 12;
      const spaceAbove = rect.top - 12;
      menu.style.left = `${Math.max(8, Math.min(rect.left, window.innerWidth - Math.max(rect.width, 260) - 8))}px`;
      menu.style.width = `${Math.min(window.innerWidth - 16, Math.max(rect.width, 260))}px`;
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
      const dN = wrap.querySelector('[data-diff="normal"] span');
      const dH = wrap.querySelector('[data-diff="hard"] span');
      const dS = wrap.querySelector('[data-diff="shadow"] span');
      if (dN) dN.textContent = L('Normal', 'Normal', 'Normal');
      if (dH) dH.textContent = L('Hard', 'Difícil', 'Difícil');
      if (dS) dS.textContent = L('Shadow', 'Sombrio', 'Sombrío');
      const playBtn = wrap.querySelector('#acModePlayBtn');
      if (playBtn) playBtn.textContent = L('Play', 'Jogar', 'Jugar');
      const startBtn = document.getElementById('startDuelBtn');
      if (startBtn) startBtn.textContent = L('⚔️ DUEL', '⚔️ DUELAR', '⚔️ DUELO');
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

    function isAutoActiveNow() {
      const autoBtn = document.getElementById('autoDuelSwitchBtn');
      return !!(autoBtn && (autoBtn.classList.contains('active') || autoBtn.classList.contains('auto-on')));
    }

    function syncModeSegment() {
      const isLivePvP = !!(window.LivePvP?.isActive?.());
      const modeGroup = wrap.querySelector('#acModeGroup');
      if (modeGroup) modeGroup.classList.toggle('hidden', isLivePvP);
      const idleOn = isAutoActiveNow();
      wrap.querySelector('#acModeIdleBtn')?.classList.toggle('active', idleOn);
      wrap.querySelector('#acModePlayBtn')?.classList.toggle('active', !idleOn);
    }
    window.syncArenaModeSegment = syncModeSegment;

    function syncRivals() {
      const opts = Array.from(rivalSel.options || []);
      const selOpt = opts[rivalSel.selectedIndex] || opts[0];
      curTxt.textContent = selOpt ? selOpt.textContent.trim().split(' (')[0] : L('Select Rival', 'Escolher Duelista', 'Elegir Rival');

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

    // Segmented [Idle | Jogar] Switch (exact YGOIdle ergonomics!)
    wrap.querySelector('#acModeIdleBtn')?.addEventListener('click', () => {
      if (!isAutoActiveNow() && typeof window.toggleUnifiedArenaAuto === 'function') {
        window.toggleUnifiedArenaAuto();
      }
      setTimeout(syncModeSegment, 40);
    });
    wrap.querySelector('#acModePlayBtn')?.addEventListener('click', () => {
      if (isAutoActiveNow() && typeof window.toggleUnifiedArenaAuto === 'function') {
        window.toggleUnifiedArenaAuto();
      }
      setTimeout(syncModeSegment, 40);
    });

    const autoBtn = document.getElementById('autoDuelSwitchBtn');
    if (autoBtn) {
      new MutationObserver(syncModeSegment).observe(autoBtn, { attributes: true, attributeFilter: ['class'] });
    }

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
    syncModeSegment();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', () => setTimeout(buildControls, 150));
  } else {
    setTimeout(buildControls, 150);
  }
})();
