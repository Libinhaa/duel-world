// ==================== FLOATING DEDICATED DUEL BOARD WINDOW (TOWER / RAID / STORY / PUZZLES) ====================
(function () {
  const $ = (id) => document.getElementById(id);

  function injectStyles() {
    if ($('floatingDuelStyles')) return;
    const style = document.createElement('style');
    style.id = 'floatingDuelStyles';
    style.textContent = `
      .floating-duel-modal {
        position: fixed;
        inset: 0;
        z-index: 920;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 18px;
        background: rgba(6, 5, 3, 0.72);
        backdrop-filter: blur(5px);
      }
      .floating-duel-modal.hidden { display: none !important; }
      .floating-duel-modal.minimized {
        inset: auto 18px 66px auto;
        padding: 0;
        background: transparent;
        backdrop-filter: none;
        pointer-events: none;
      }
      .floating-duel-window {
        width: min(1240px, 96vw);
        max-height: 92vh;
        display: flex;
        flex-direction: column;
        background: radial-gradient(circle at top, #1f1910, #0d0a06);
        border: 1.5px solid #f4d27a;
        border-radius: 14px;
        box-shadow: 0 24px 80px rgba(0, 0, 0, 0.88), 0 0 28px rgba(244, 210, 122, 0.16);
        overflow: hidden;
        pointer-events: auto;
      }
      .floating-duel-modal.minimized .floating-duel-window {
        width: 340px;
        max-height: none;
      }
      .floating-duel-modal.minimized #floatingDuelMount { display: none; }
      .floating-duel-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 10px;
        padding: 10px 14px;
        background: linear-gradient(90deg, rgba(212, 169, 66, 0.22), rgba(20, 15, 9, 0.96), rgba(56, 189, 248, 0.12));
        border-bottom: 1px solid rgba(244, 210, 122, 0.35);
        cursor: move;
        user-select: none;
      }
      .floating-duel-title {
        display: flex;
        align-items: center;
        gap: 8px;
        color: #f4d27a;
        font-weight: 800;
        font-size: 0.9rem;
        letter-spacing: 0.06em;
        text-transform: uppercase;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }
      .floating-duel-actions { display: flex; gap: 6px; align-items: center; }
      .floating-duel-actions button {
        padding: 4px 9px;
        font-size: 0.78rem;
        border-radius: 6px;
        border: 1px solid rgba(244, 210, 122, 0.45);
        background: rgba(15, 11, 7, 0.9);
        color: #f4d27a;
        cursor: pointer;
        font-weight: 700;
      }
      .floating-duel-actions button:hover { background: rgba(244, 210, 122, 0.18); }
      .floating-duel-actions .fd-close { border-color: rgba(248, 113, 113, 0.6); color: #fca5a5; }
      .floating-duel-actions .fd-close:hover { background: rgba(127, 29, 29, 0.7); }
      #floatingDuelMount {
        padding: 10px;
        overflow-y: auto;
        max-height: calc(92vh - 50px);
      }
      #floatingDuelMount .duel-stage {
        margin: 0 !important;
        width: 100%;
      }
      #floatingDuelMount .stage-controls,
      #floatingDuelMount #arenaFarmSessionBar {
        display: none !important;
      }
      .duel-stage-docked-placeholder {
        padding: 28px 18px;
        text-align: center;
        border: 1px dashed rgba(244, 210, 122, 0.4);
        border-radius: 12px;
        background: rgba(18, 14, 9, 0.6);
        color: #c9bfa9;
        margin-bottom: 14px;
      }
    `;
    document.head.appendChild(style);
  }

  function ensureModal() {
    let modal = $('floatingDuelModal');
    if (modal) return modal;
    injectStyles();
    modal = document.createElement('div');
    modal.id = 'floatingDuelModal';
    modal.className = 'floating-duel-modal hidden';
    modal.innerHTML = `
      <div class="floating-duel-window" id="floatingDuelWindow">
        <div class="floating-duel-header" id="floatingDuelHeader">
          <div class="floating-duel-title" id="floatingDuelTitle">⚔️ DUEL</div>
          <div class="floating-duel-actions">
            <button type="button" id="fdMinBtn" title="Minimize / Expand">_</button>
            <button type="button" id="fdCloseBtn" class="fd-close" title="Close">✕</button>
          </div>
        </div>
        <div id="floatingDuelMount"></div>
      </div>
    `;
    document.body.appendChild(modal);

    $('fdMinBtn')?.addEventListener('click', () => {
      modal.classList.toggle('minimized');
      const isMin = modal.classList.contains('minimized');
      $('fdMinBtn').textContent = isMin ? '▢' : '_';
    });
    $('fdCloseBtn')?.addEventListener('click', closeFloatingDuel);

    // Subtle drag support on desktop when not minimized (clamped so it stays reachable)
    let dragging = false, sx = 0, sy = 0, ox = 0, oy = 0;
    const hdr = $('floatingDuelHeader');
    const win = $('floatingDuelWindow');
    hdr?.addEventListener('mousedown', (e) => {
      if (e.target.closest('button') || modal.classList.contains('minimized')) return;
      dragging = true;
      sx = e.clientX - ox;
      sy = e.clientY - oy;
    });
    window.addEventListener('mousemove', (e) => {
      if (!dragging) return;
      const maxX = Math.max(80, Math.floor(window.innerWidth * 0.42));
      const maxY = Math.max(60, Math.floor(window.innerHeight * 0.42));
      ox = Math.max(-maxX, Math.min(maxX, e.clientX - sx));
      oy = Math.max(-maxY, Math.min(maxY, e.clientY - sy));
      win.style.transform = `translate(${ox}px, ${oy}px)`;
    });
    window.addEventListener('mouseup', () => { dragging = false; });
    win._resetDrag = () => { ox = 0; oy = 0; win.style.transform = ''; };

    return modal;
  }

  function showPlaceholder(show) {
    let ph = $('duelStagePlaceholder');
    const anchor = $('duelStageHomeAnchor');
    if (!anchor) return;
    if (show) {
      if (!ph) {
        ph = document.createElement('div');
        ph.id = 'duelStagePlaceholder';
        ph.className = 'duel-stage-docked-placeholder';
        const lang = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
        const msg = lang.startsWith('pt')
          ? '🎮 O tabuleiro está aberto em uma janela flutuante para outro modo de jogo.'
          : lang.startsWith('es')
            ? '🎮 El tablero está abierto en una ventana flotante para otro modo de juego.'
            : '🎮 The Duel Board is open in a floating window for another game mode.';
        const btnTxt = lang.startsWith('pt') ? 'Trazer de volta para a Arena' : (lang.startsWith('es') ? 'Traer de vuelta a la Arena' : 'Return Board to Arena');
        ph.innerHTML = `<div style="margin-bottom:10px;">${msg}</div><button type="button" class="btn-gold sm" id="returnBoardToArenaBtn">${btnTxt}</button>`;
        anchor.after(ph);
        $('returnBoardToArenaBtn')?.addEventListener('click', closeFloatingDuel);
      }
      ph.classList.remove('hidden');
    } else if (ph) {
      ph.classList.add('hidden');
    }
  }

  function openFloatingDuel(titleLabel) {
    const stage = $('duelStage');
    if (!stage) return;
    const modal = ensureModal();
    const mount = $('floatingDuelMount');
    const title = $('floatingDuelTitle');
    const win = $('floatingDuelWindow');
    if (win) {
      if (typeof win._resetDrag === 'function') win._resetDrag();
      else win.style.transform = '';
    }
    if (title && titleLabel) title.textContent = titleLabel;
    if (stage.parentElement !== mount) {
      mount.appendChild(stage);
      showPlaceholder(true);
    }
    modal.classList.remove('minimized');
    modal.classList.remove('hidden');
    if ($('fdMinBtn')) $('fdMinBtn').textContent = '_';
  }

  function updateFloatingDuelTitle(titleLabel) {
    const title = $('floatingDuelTitle');
    if (title && titleLabel) title.textContent = titleLabel;
  }

  function closeFloatingDuel() {
    const modal = $('floatingDuelModal');
    const stage = $('duelStage');
    const anchor = $('duelStageHomeAnchor');
    if (modal) {
      modal.classList.add('hidden');
      modal.classList.remove('minimized');
    }
    if (stage && anchor && anchor.parentElement && stage.parentElement !== anchor.parentElement) {
      anchor.after(stage);
    }
    showPlaceholder(false);
  }

  // Use capture phase (true) so stopPropagation() on outcomeExitBtn never blocks closing the floating modal!
  document.addEventListener('click', (e) => {
    if (e.target && e.target.id === 'outcomeExitBtn') {
      setTimeout(closeFloatingDuel, 20);
    }
  }, true);

  window.openFloatingDuel = openFloatingDuel;
  window.closeFloatingDuel = closeFloatingDuel;
  window.updateFloatingDuelTitle = updateFloatingDuelTitle;
})();
