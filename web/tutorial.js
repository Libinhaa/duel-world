// ==================== INTERACTIVE HOW-TO-PLAY TUTORIAL (MANDATORY FOR NEW USERS, REVISIT ANYTIME) ====================
(function () {
  const getLang = () => {
    const raw = (window.getLang ? window.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
    if (raw.startsWith('pt')) return 'pt';
    if (raw.startsWith('es')) return 'es';
    return 'en';
  };
  const L = (en, pt, es) => {
    const lang = getLang();
    return lang === 'pt' ? pt : (lang === 'es' ? es : en);
  };

  function getStorageKey() {
    const acct = (typeof currentAccountId === 'string' && currentAccountId)
      ? currentAccountId
      : (localStorage.getItem('dw_last_acct') || 'default');
    return `dw_tutorial_v1_done_${acct}`;
  }

  function hasCompleted() {
    return localStorage.getItem(getStorageKey()) === '1';
  }

  function markCompleted() {
    localStorage.setItem(getStorageKey(), '1');
  }

  const STEPS = [
    {
      tab: 'farm',
      selector: '.top-hud, #gameShell header',
      icon: '🏛️',
      title: () => L('Welcome to Duel World!', 'Bem-vindo ao Duel World!', '¡Bienvenido a Duel World!'),
      badge: () => L('STEP 1 • HUD & CURRENCIES', 'PASSO 1 • HUD E MOEDAS', 'PASO 1 • HUD Y MONEDAS'),
      body: () => L(
        'Your top bar tracks your Level, Duel Points (DP), Soul Crystals (SC), Card Dust, and Shadow Essence. Use the 🎓 button here anytime to replay this guide!',
        'A barra superior mostra seu Nível, Duel Points (DP), Soul Crystals (SC), Card Dust e Shadow Essence. Clique no botão 🎓 sempre que quiser rever este tutorial!',
        'La barra superior muestra tu Nivel, Duel Points (DP), Soul Crystals (SC), Card Dust y Shadow Essence. ¡Pulsa el botón 🎓 cuando quieras repetir esta guía!'
      ),
      tips: () => [
        L('DP: everyday currency for packs, market & tournaments', 'DP: moeda principal para pacotes, mercado e torneios', 'DP: moneda principal para sobres, mercado y torneos'),
        L('SC & Shadow Essence: rare rewards from Tower, Raid & Puzzles', 'SC e Shadow Essence: recompensas raras da Torre, Raid e Puzzles', 'SC y Shadow Essence: recompensas de Torre, Raid y Puzzles'),
        L('Card Dust: craft any card you are missing in the Vault', 'Card Dust: crie qualquer carta que faltar no Cofre', 'Card Dust: crea cualquier carta que te falte'),
      ],
    },
    {
      tab: 'decks',
      selector: '.side-btn[data-tab="decks"]',
      icon: '🃏',
      title: () => L('Build & Activate Your Deck', 'Monte e Ative Seu Deck', 'Arma y Activa Tu Mazo'),
      badge: () => L('STEP 2 • DECK BUILDER', 'PASSO 2 • DECKS', 'PASO 2 • MAZOS'),
      body: () => L(
        'A legal Main Deck needs 40–60 cards. Add Fusion Monsters to your Extra Deck to unlock Fusion Summons inside the Duel Arena. Remember to click Activate!',
        'Um Main Deck válido precisa de 40 a 60 cartas. Adicione Monstros de Fusão ao Extra Deck para liberar Invocações por Fusão na Arena. Lembre-se de ativar seu deck!',
        'Un Main Deck válido requiere 40–60 cartas. Añade Monstruos de Fusión al Extra Deck para Invocaciones por Fusión en la Arena. ¡No olvides activar tu mazo!'
      ),
      tips: () => [
        L('Respect the Banlist (Forbidden: 0, Limited: 1, Semi: 2)', 'Respeite a Banlist (Proibida: 0, Limitada: 1, Semi: 2)', 'Respeta la Banlist (Prohibida: 0, Limitada: 1, Semi: 2)'),
        L('Balance Level 1–4 monsters with Tribute/Fusion bosses', 'Equilibre monstros Nível 1–4 com chefes de Tributo/Fusão', 'Equilibra monstruos Nivel 1–4 con jefes de Tributo/Fusión'),
      ],
    },
    {
      tab: 'idlefarm',
      selector: '.side-btn[data-tab="idlefarm"]',
      icon: '🗺️',
      title: () => L('Expedition / AFK Farm', 'Expedição / AFK Farm', 'Expedición / Farm AFK'),
      badge: () => L('STEP 3 • PASSIVE REWARDS', 'PASSO 3 • RECOMPENSAS PASSIVAS', 'PASO 3 • RECOMPENSAS PASIVAS'),
      body: () => L(
        'Deploy your duelist to Duelist Kingdom zones to earn DP, XP, Card Dust, and random card drops automatically — even while offline!',
        'Envie seu duelista para zonas do Reino dos Duelistas para ganhar DP, XP, Card Dust e cartas aleatórias automaticamente — mesmo offline!',
        'Envía a tu duelista a zonas del Reino de los Duelistas para ganar DP, XP, Card Dust y cartas automáticamente — ¡incluso desconectado!'
      ),
      tips: () => [
        L('Check back and click Collect before hitting the offline cap', 'Volte e clique em Coletar antes de atingir o limite offline', 'Vuelve y pulsa Recolectar antes de llegar al límite offline'),
        L('Higher zones unlock as your Duelist Level increases', 'Zonas maiores liberam conforme seu Nível de Duelista sobe', 'Zonas superiores se desbloquean al subir tu Nivel'),
      ],
    },
    {
      tab: 'farm',
      selector: '#duelStage, .side-btn[data-tab="farm"]',
      icon: '⚔️',
      title: () => L('Duel Arena (Manual & Auto-Duel)', 'Arena de Duelo (Manual e Auto-Duel)', 'Arena de Duelo (Manual y Auto)'),
      badge: () => L('STEP 4 • COMBAT BASICS', 'PASSO 4 • REGRAS DE COMBATE', 'PASO 4 • REGLAS DE COMBATE'),
      body: () => L(
        'Play turn-by-turn on the official playmat! Each turn you get 1 Normal Summon/Set, can play Spells/Traps in Main Phase, and attack in Battle Phase (from Turn 2).',
        'Jogue turno a turno no tabuleiro oficial! A cada turno você tem 1 Invocação/Set Normal, pode usar Magias/Armadilhas na Main Phase e atacar na Battle Phase (a partir do Turno 2).',
        '¡Juega turno a turno en el tablero oficial! Cada turno tienes 1 Invocación/Set Normal, puedes jugar Magias/Trampas en Main Phase y atacar desde el Turno 2.'
      ),
      tips: () => [
        L('Only Quick-Play Spells work during the Battle Phase', 'Apenas Magias Rápidas funcionam na Battle Phase', 'Solo Magias Rápidas funcionan en la Battle Phase'),
        L('Use the ⚡ button on monsters to trigger Ignition Effects', 'Use o botão ⚡ nos monstros para ativar Efeitos', 'Usa el botón ⚡ en monstruos para activar Efectos'),
        L('Toggle Auto-Duel anytime for quick farming', 'Ative o Auto-Duel quando quiser farmar mais rápido', 'Activa Auto-Duel cuando quieras farmear más rápido'),
      ],
    },
    {
      tab: 'farm',
      selector: '#manualExtraTray, .side-btn[data-tab="farm"]',
      icon: '🌀',
      title: () => L('Extra Deck & Fusion Summons', 'Extra Deck e Invocação por Fusão', 'Extra Deck e Invocación por Fusión'),
      badge: () => L('STEP 5 • FUSIONS', 'PASSO 5 • FUSÕES', 'PASO 5 • FUSIONES'),
      body: () => L(
        'With Polymerization in hand or Fusion Gate active on the field, click a purple Fusion card in your Extra Deck tray to fuse materials directly!',
        'Com Polymerization na mão ou Fusion Gate ativo no campo, clique na carta roxa do seu Extra Deck para fundir os materiais na hora!',
        'Con Polymerization en mano o Fusion Gate activo, ¡pulsa la carta morada en tu Extra Deck para fusionar materiales al instante!'
      ),
      tips: () => [
        L('Fusion Gate banishes materials & preserves your Polymerization', 'Fusion Gate bane os materiais e poupa sua Polymerization', 'Fusion Gate destierra materiales y guarda tu Polymerization'),
      ],
    },
    {
      tab: 'campaign',
      selector: '.side-btn[data-tab="campaign"]',
      icon: '📖',
      title: () => L('Campaign, Quick-Sweep & Anime Duelists', 'Campanha, Varrer Rápido e Duelistas', 'Campaña, Barrido y Duelistas'),
      badge: () => L('STEP 6 • PvE PROGRESSION', 'PASSO 6 • PROGRESSÃO PvE', 'PASO 6 • PROGRESIÓN PvE'),
      body: () => L(
        'Defeat Story Guardians across Normal, Hard, and Shadow tiers. Reach 3★ Mastery to unlock instant Quick-Sweep (1x / 3x) and farm guaranteed UR Pity (10/10)!',
        'Derrote guardiões nos modos Normal, Hard e Shadow. Conquiste 3★ para liberar Varrer Rápido (1x / 3x) e garantir carta no UR Pity (10/10)!',
        'Derrota guardianes en Normal, Hard y Shadow. ¡Consigue 3★ para desbloquear Barrido Rápido (1x / 3x) y el Pity UR garantizado (10/10)!'
      ),
      tips: () => [
        L('Visit the Duelists tab to challenge iconic anime decks', 'Visite a aba Duelistas para enfrentar decks clássicos do anime', 'Visita Duelistas para enfrentar mazos clásicos del anime'),
      ],
    },
    {
      tab: 'tower',
      selector: '.side-btn[data-tab="tower"]',
      icon: '🗼',
      title: () => L('Millennium Tower & Shadow Boss Raid', 'Torre do Milênio e Shadow Boss Raid', 'Torre del Milenio y Raid Sombrío'),
      badge: () => L('STEP 7 • ENDGAME CHALLENGES', 'PASSO 7 • DESAFIOS ENDGAME', 'PASO 7 • DESAFÍOS ENDGAME'),
      body: () => L(
        'Climb 50 floors with carry-over LP and real floor modifiers (Jinzo Aura, Spellcaster Surge, Chaos Realm). Every 5th Boss Floor grants a Sanctuary blessing!',
        'Suba 50 andares mantendo seu LP e enfrentando modificadores reais (Jinzo Aura, Spellcaster Surge, Chaos Realm). A cada 5 andares escolha uma bênção!',
        'Sube 50 pisos conservando tus LP con modificadores reales. ¡Cada 5 pisos jefe recibes una bendición del Santuario!'
      ),
      tips: () => [
        L('Shadow Boss Raid: spend 3 daily Keys to open 5k/15k/25k chests', 'Shadow Boss Raid: use 3 chaves diárias para abrir baús de 5k/15k/25k', 'Raid Sombrío: usa 3 llaves diarias para abrir cofres de 5k/15k/25k'),
      ],
    },
    {
      tab: 'puzzles',
      selector: '.side-btn[data-tab="puzzles"]',
      icon: '🧩',
      title: () => L('Duel Puzzles (1-Turn Lethal)', 'Puzzles de Duelo (Vitória em 1 Turno)', 'Puzzles de Duelo (1 Turno)'),
      badge: () => L('STEP 8 • TACTICAL TRAINING', 'PASSO 8 • TREINO TÁTICO', 'PASO 8 • ENTRENAMIENTO'),
      body: () => L(
        'Solve curated 1-turn lethal boards to earn one-time Soul Crystals (+50 SC) and Card Dust (+100 Dust). Think carefully — ending the turn fails the puzzle!',
        'Resolva desafios de vitória em 1 turno para ganhar +50 SC e +100 Card Dust na primeira vez. Pense bem — passar o turno encerra o puzzle!',
        'Resuelve tableros de victoria en 1 turno para ganar +50 SC y +100 Card Dust. ¡Cuidado: terminar el turno falla el puzzle!'
      ),
      tips: () => [
        L('Great way to learn card combos and Spell/Trap timing', 'Ótimo jeito de aprender combos e timing de Magias/Armadilhas', 'Ideal para aprender combos y tiempos de Magias/Trampas'),
      ],
    },
    {
      tab: 'pvp',
      selector: '.side-btn[data-tab="pvp"]',
      icon: '🏆',
      title: () => L('Live PvP, Friendly 1v1 & Mini-Tournaments', 'PvP Ao Vivo, Amistoso 1v1 e Torneios', 'PvP en Vivo, Amistoso 1v1 y Torneos'),
      badge: () => L('STEP 9 • COMPETITIVE', 'PASSO 9 • COMPETITIVO', 'PASO 9 • COMPETITIVO'),
      body: () => L(
        'Battle real players in Ranked or Casual with a 60-second turn timer! Challenge friends via private 1v1 rooms or join 4/8-player Community Mini-Tournaments.',
        'Enfrente jogadores reais no Ranqueado ou Casual com timer de 60s por turno! Desafie amigos em salas privadas 1v1 ou entre em Mini-Torneios de 4/8 jogadores.',
        '¡Compite en Clasificatoria o Casual con temporizador de 60s! Reta amigos en salas privadas 1v1 o únete a Mini-Torneos de 4/8 jugadores.'
      ),
      tips: () => [
        L('Open tournaments can be left/cancelled for a full DP refund', 'Torneios abertos podem ser cancelados/saídos com reembolso total', 'Torneos abiertos permiten salir/cancelar con reembolso total'),
      ],
    },
    {
      tab: 'market',
      selector: '.side-btn[data-tab="market"]',
      icon: '⚖️',
      title: () => L('Player Economy, Guilds & Floating Chat', 'Economia de Jogadores, Guildas e Chat', 'Economía, Gremios y Chat Flotante'),
      badge: () => L('STEP 10 • YOU ARE READY!', 'PASSO 10 • TUDO PRONTO!', 'PASO 10 • ¡LISTO!'),
      body: () => L(
        'Trade cards directly or list them on the Grand Bazaar Market, join a Guild for Guild Wars, and use the draggable floating Chat to link cards and find duels.',
        'Troque cartas diretamente ou venda no Mercado, entre em uma Guilda para Guild Wars e use o Chat flutuante para compartilhar cartas e chamar duelos.',
        'Intercambia cartas o véndelas en el Mercado, únete a un Gremio y usa el Chat flotante para compartir cartas y duelos.'
      ),
      tips: () => [
        L('Click Finish to start your Duel World journey!', 'Clique em Concluir para começar sua jornada!', '¡Pulsa Finalizar para comenzar tu aventura!'),
      ],
    },
  ];

  let curStep = 0;
  let mandatoryMode = false;
  let overlayEl = null;
  let lastSpotlightEl = null;

  function clearSpotlight() {
    if (lastSpotlightEl) {
      lastSpotlightEl.classList.remove('tut-spotlight');
      lastSpotlightEl = null;
    }
  }

  function applySpotlight(step) {
    clearSpotlight();
    if (!step.selector) return;
    const el = document.querySelector(step.selector);
    if (el) {
      el.classList.add('tut-spotlight');
      lastSpotlightEl = el;
      try { el.scrollIntoView({ behavior: 'smooth', block: 'nearest' }); } catch (_) {}
    }
  }

  function ensureOverlay() {
    if (overlayEl) return overlayEl;
    overlayEl = document.createElement('div');
    overlayEl.id = 'tutorialOverlay';
    overlayEl.className = 'tut-backdrop hidden';
    overlayEl.setAttribute('role', 'dialog');
    overlayEl.setAttribute('aria-modal', 'true');
    overlayEl.innerHTML = `
      <div class="tut-card chamfer-panel">
        <div class="tut-top">
          <div class="tut-badges">
            <span class="pve-pill hot" id="tutStepBadge"></span>
            <span class="pve-pill tut-mandatory-pill hidden" id="tutMandatoryPill"></span>
          </div>
          <button type="button" class="btn-ghost sm" id="tutCloseBtn" title="Close">✕</button>
        </div>
        <div class="tut-header">
          <span class="tut-icon" id="tutIcon"></span>
          <h3 class="cinzel tut-title" id="tutTitle"></h3>
        </div>
        <p class="tut-body" id="tutBody"></p>
        <ul class="tut-tips" id="tutTips"></ul>
        <div class="tut-progress-bar"><div class="tut-progress-fill" id="tutProgressFill"></div></div>
        <div class="tut-footer">
          <button type="button" class="btn-ghost sm" id="tutPrevBtn"></button>
          <div class="tut-dots" id="tutDots"></div>
          <button type="button" class="btn-gold sm" id="tutNextBtn"></button>
        </div>
      </div>
    `;
    document.body.appendChild(overlayEl);

    overlayEl.querySelector('#tutCloseBtn').addEventListener('click', () => {
      if (mandatoryMode) return;
      close();
    });
    overlayEl.addEventListener('click', (e) => {
      if (e.target === overlayEl && !mandatoryMode) close();
    });
    overlayEl.querySelector('#tutPrevBtn').addEventListener('click', () => {
      if (curStep > 0) {
        curStep--;
        renderStep();
      }
    });
    overlayEl.querySelector('#tutNextBtn').addEventListener('click', () => {
      if (curStep < STEPS.length - 1) {
        curStep++;
        renderStep();
      } else {
        markCompleted();
        mandatoryMode = false;
        close();
        if (typeof toast === 'function') {
          toast(L('🎓 Tutorial complete! You can revisit it anytime via the 🎓 button.', '🎓 Tutorial concluído! Você pode revê-lo quando quiser pelo botão 🎓.', '🎓 ¡Tutorial completado! Puedes repetirlo con el botón 🎓.'));
        }
      }
    });

    document.addEventListener('keydown', (e) => {
      if (!overlayEl || overlayEl.classList.contains('hidden')) return;
      if (e.key === 'Escape' && !mandatoryMode) close();
      if (e.key === 'ArrowRight' && curStep < STEPS.length - 1) { curStep++; renderStep(); }
      if (e.key === 'ArrowLeft' && curStep > 0) { curStep--; renderStep(); }
    });

    return overlayEl;
  }

  function renderStep() {
    const ov = ensureOverlay();
    const step = STEPS[curStep];
    if (step.tab && typeof switchTab === 'function') {
      try { switchTab(step.tab); } catch (_) {}
    }

    ov.querySelector('#tutStepBadge').textContent = step.badge();
    const mandPill = ov.querySelector('#tutMandatoryPill');
    mandPill.textContent = L('MANDATORY', 'OBRIGATÓRIO', 'OBLIGATORIO');
    mandPill.classList.toggle('hidden', !mandatoryMode);

    const closeBtn = ov.querySelector('#tutCloseBtn');
    closeBtn.classList.toggle('hidden', mandatoryMode);

    ov.querySelector('#tutIcon').textContent = step.icon;
    ov.querySelector('#tutTitle').textContent = step.title();
    ov.querySelector('#tutBody').textContent = step.body();
    ov.querySelector('#tutTips').innerHTML = step.tips().map(t => `<li>${t}</li>`).join('');

    const pct = Math.round(((curStep + 1) / STEPS.length) * 100);
    ov.querySelector('#tutProgressFill').style.width = `${pct}%`;

    const prevBtn = ov.querySelector('#tutPrevBtn');
    prevBtn.textContent = L('← Back', '← Voltar', '← Atrás');
    prevBtn.disabled = curStep === 0;

    const nextBtn = ov.querySelector('#tutNextBtn');
    const isLast = curStep === STEPS.length - 1;
    nextBtn.textContent = isLast
      ? L('✓ Finish Tutorial', '✓ Concluir Tutorial', '✓ Finalizar Tutorial')
      : L('Next →', 'Próximo →', 'Siguiente →');

    const dotsBox = ov.querySelector('#tutDots');
    dotsBox.innerHTML = STEPS.map((_, idx) =>
      `<button type="button" class="tut-dot ${idx === curStep ? 'active' : (idx < curStep ? 'done' : '')}" data-step="${idx}" title="${idx + 1}/${STEPS.length}"></button>`
    ).join('');
    dotsBox.querySelectorAll('.tut-dot').forEach(b => {
      b.addEventListener('click', () => {
        const target = parseInt(b.dataset.step, 10);
        if (!mandatoryMode || target <= curStep) {
          curStep = target;
          renderStep();
        }
      });
    });

    setTimeout(() => applySpotlight(step), 120);
  }

  function open(isMandatory = false) {
    curStep = 0;
    mandatoryMode = !!isMandatory;
    const ov = ensureOverlay();
    ov.classList.remove('hidden');
    renderStep();
  }

  function close() {
    clearSpotlight();
    if (overlayEl) overlayEl.classList.add('hidden');
  }

  function checkAutoLaunch() {
    const shell = document.getElementById('gameShell');
    if (!shell || shell.classList.contains('hidden')) return;
    if (typeof currentAccountId === 'string' && currentAccountId) {
      localStorage.setItem('dw_last_acct', currentAccountId);
    }
    if (!hasCompleted()) {
      open(true);
    }
  }

  function init() {
    const btn = document.getElementById('hudTutorialBtn');
    if (btn) {
      btn.addEventListener('click', () => open(false));
    }

    const shell = document.getElementById('gameShell');
    if (shell) {
      const obs = new MutationObserver(() => {
        if (!shell.classList.contains('hidden')) {
          setTimeout(checkAutoLaunch, 350);
        }
      });
      obs.observe(shell, { attributes: true, attributeFilter: ['class'] });
      if (!shell.classList.contains('hidden')) {
        setTimeout(checkAutoLaunch, 350);
      }
    }
  }

  window.DuelTutorial = {
    open: () => open(false),
    openMandatory: () => open(true),
    reset: () => {
      localStorage.removeItem(getStorageKey());
      open(true);
    },
    isCompleted: hasCompleted,
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
