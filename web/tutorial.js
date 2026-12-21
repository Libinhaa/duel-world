// ==================== INTERACTIVE YU-GI-OH! RULES & DUEL WORLD TUTORIAL ====================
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
    return `dw_ygo_tutorial_v2_done_${acct}`;
  }
  const hasCompleted = () => localStorage.getItem(getStorageKey()) === '1';
  const markCompleted = () => localStorage.setItem(getStorageKey(), '1');

  // ---------- TRACK A: LEARN HOW TO PLAY YU-GI-OH! (DEFAULT, MANDATORY FOR NEW PLAYERS) ----------
  const YGO_STEPS = [
    {
      tab: 'farm',
      selector: '#duelStage, .top-hud',
      icon: '🎯',
      badge: () => L('LESSON 1 • OBJECTIVE', 'LIÇÃO 1 • OBJETIVO', 'LECCIÓN 1 • OBJETIVO'),
      title: () => L('How Do You Win a Duel?', 'Como Você Vence um Duelo?', '¿Cómo Ganas un Duelo?'),
      body: () => L(
        'Both duelists start with 8,000 Life Points (LP) and draw 5 cards. Your goal is simple: reduce your opponent\'s LP to 0 before they do the same to you!',
        'Os dois duelistas começam com 8.000 Pontos de Vida (LP) e compram 5 cartas. Seu objetivo é simples: reduzir o LP do oponente a 0 antes que ele faça o mesmo com você!',
        'Ambos duelistas empiezan con 8.000 Puntos de Vida (LP) y roban 5 cartas. Tu objetivo es simple: ¡reducir los LP del oponente a 0!'
      ),
      visual: () => `
        <div class="tut-mini-grid">
          <div class="tut-mini-box gold"><strong>❤️ 8,000 LP</strong><span>${L('Start of Duel', 'Início do Duelo', 'Inicio del Duelo')}</span></div>
          <div class="tut-mini-box cyan"><strong>🃏 5 ${L('Cards', 'Cartas', 'Cartas')}</strong><span>${L('Opening Hand', 'Mão Inicial', 'Mano Inicial')}</span></div>
          <div class="tut-mini-box red"><strong>💀 0 LP / Deck Out</strong><span>${L('Loss Condition', 'Derrota', 'Derrota')}</span></div>
        </div>
      `,
      tips: () => [
        L('If you must draw a card and your deck is empty, you lose by Deck Out!', 'Se precisar comprar uma carta e o deck acabar, você perde por Deck Out!', '¡Si debes robar carta y tu mazo está vacío, pierdes por Deck Out!'),
      ],
    },
    {
      tab: 'farm',
      icon: '🃏',
      badge: () => L('LESSON 2 • CARD TYPES', 'LIÇÃO 2 • TIPOS DE CARTAS', 'LECCIÓN 2 • TIPOS DE CARTAS'),
      title: () => L('The 3 Core Card Types', 'Os 3 Tipos Principais de Cartas', 'Los 3 Tipos de Cartas'),
      body: () => L(
        'Every Yu-Gi-Oh! Main Deck is built from three card colors. Learn to recognize each one at a glance:',
        'Todo deck principal de Yu-Gi-Oh! é feito de três tipos de cartas. Aprenda a reconhecer cada uma pela cor:',
        'Todo mazo principal se compone de tres tipos de cartas. Reconócelas por su color:'
      ),
      visual: () => `
        <div class="tut-mini-grid">
          <div class="tut-mini-box mon"><strong>🟠 ${L('MONSTER', 'MONSTRO', 'MONSTRUO')}</strong><span>${L('Fights & defends your LP', 'Ataca e defende seu LP', 'Ataca y defiende tus LP')}</span></div>
          <div class="tut-mini-box spell"><strong>🟢 ${L('SPELL', 'MAGIA', 'MAGIA')}</strong><span>${L('Instant power-ups & removal', 'Efeitos, buffs e remoção', 'Efectos, mejoras y destrucción')}</span></div>
          <div class="tut-mini-box trap"><strong>🟣 ${L('TRAP', 'ARMADILHA', 'TRAMPA')}</strong><span>${L('Set face-down to surprise!', 'Setada virada p/ baixo!', '¡Colocada boca abajo!')}</span></div>
        </div>
      `,
      tips: () => [
        L('Purple Extra Deck cards are Fusion Monsters — they don\'t go in your Main Deck.', 'Cartas roxas do Extra Deck são Fusões — ficam separadas do Main Deck.', 'Las cartas moradas son Monstruos de Fusión — van en el Extra Deck.'),
      ],
    },
    {
      tab: 'farm',
      icon: '⭐',
      badge: () => L('LESSON 3 • MONSTER STATS', 'LIÇÃO 3 • STATUS DO MONSTRO', 'LECCIÓN 3 • ATRIBUTOS'),
      title: () => L('Reading Level, ATK & DEF', 'Lendo Nível, ATK e DEF', 'Leyendo Nivel, ATK y DEF'),
      body: () => L(
        'Every monster card shows three key numbers that tell you how strong it is and how to summon it:',
        'Todo monstro mostra três informações essenciais que definem a força dele e como invocá-lo:',
        'Cada monstruo muestra tres datos clave que definen su fuerza y cómo invocarlo:'
      ),
      visual: () => `
        <div class="tut-mini-grid">
          <div class="tut-mini-box gold"><strong>⭐ ${L('LEVEL (1–12)', 'NÍVEL (1–12)', 'NIVEL (1–12)')}</strong><span>${L('Stars decide if Tributes are needed', 'Estrelas definem se exige Tributo', 'Las estrellas indican si pide Tributo')}</span></div>
          <div class="tut-mini-box red"><strong>⚔️ ATK</strong><span>${L('Used when Attacking', 'Usado ao Atacar', 'Usado al Atacar')}</span></div>
          <div class="tut-mini-box cyan"><strong>🛡️ DEF</strong><span>${L('Used in Defense Position', 'Usado em Posição de Defesa', 'Usado en Posición de Defensa')}</span></div>
        </div>
      `,
      tips: () => [
        L('Tip: Effect Monsters (orange border) have special abilities written in their text box.', 'Dica: Monstros de Efeito (borda laranja) têm habilidades especiais no texto.', 'Consejo: Monstruos de Efecto (borde naranja) tienen habilidades especiales.'),
      ],
    },
    {
      tab: 'farm',
      icon: '👑',
      badge: () => L('LESSON 4 • SUMMONING', 'LIÇÃO 4 • INVOCAÇÃO', 'LECCIÓN 4 • INVOCACIÓN'),
      title: () => L('Normal Summon & Tributes', 'Invocação Normal e Tributos', 'Invocación Normal y Tributos'),
      body: () => L(
        'You get 1 Normal Summon (or Set) per turn. Stronger monsters require Tributing (sending) monsters already on your field to the Graveyard:',
        'Você tem 1 Invocação Normal (ou Set) por turno. Monstros mais fortes exigem Tributar (enviar ao Cemitério) monstros que já estão no seu campo:',
        'Tienes 1 Invocación Normal (o Set) por turno. Los monstruos fuertes requieren Sacrificar monstruos ya en tu campo:'
      ),
      visual: () => `
        <div class="tut-mini-grid">
          <div class="tut-mini-box green"><strong>⭐ 1–4</strong><span>${L('0 Tributes — Play directly!', '0 Tributos — Direto!', '0 Sacrificios — ¡Directo!')}</span></div>
          <div class="tut-mini-box gold"><strong>⭐ 5–6</strong><span>${L('1 Tribute required', '1 Tributo obrigatório', '1 Sacrificio requerido')}</span></div>
          <div class="tut-mini-box red"><strong>⭐ 7+</strong><span>${L('2 Tributes required', '2 Tributos obrigatórios', '2 Sacrificios requeridos')}</span></div>
        </div>
      `,
      tips: () => [
        L('Special Summons (like Fusion or Monster Reborn) do NOT use your 1 Normal Summon!', 'Invocações Especiais (como Fusão ou Monster Reborn) NÃO gastam sua Invocação Normal!', '¡Las Invocaciones Especiales NO gastan tu Invocación Normal!'),
      ],
      quiz: {
        q: () => L('Quick check: How many Tributes to Normal Summon Blue-Eyes White Dragon (Level 8)?', 'Teste rápido: Quantos Tributos para invocar Blue-Eyes White Dragon (Nível 8)?', 'Prueba rápida: ¿Cuántos Sacrificios pide Blue-Eyes White Dragon (Nivel 8)?'),
        options: [
          { label: () => '0', ok: false },
          { label: () => '1', ok: false },
          { label: () => '2', ok: true },
        ],
        okMsg: () => L('✅ Correct! Level 7+ monsters require 2 Tributes.', '✅ Correto! Monstros Nível 7+ exigem 2 Tributos.', '✅ ¡Correcto! Nivel 7+ pide 2 Sacrificios.'),
        errMsg: () => L('Try again — Level 7 and above need 2 monsters tributed.', 'Tente de novo — Nível 7 ou mais precisa de 2 monstros tributados.', 'Inténtalo de nuevo — Nivel 7+ necesita 2 sacrificios.'),
      },
    },
    {
      tab: 'farm',
      icon: '🛡️',
      badge: () => L('LESSON 5 • POSITIONS', 'LIÇÃO 5 • POSIÇÕES', 'LECCIÓN 5 • POSICIONES'),
      title: () => L('Attack vs Defense Position', 'Posição de Ataque vs Defesa', 'Posición de Ataque vs Defensa'),
      body: () => L(
        'Place monsters vertically in Attack Position (⚔️) to deal damage — or horizontally in Defense Position (🛡️) to protect your LP!',
        'Coloque monstros na vertical em Ataque (⚔️) para causar dano — ou na horizontal em Defesa (🛡️) para proteger seus Pontos de Vida!',
        'Coloca monstruos verticalmente en Ataque (⚔️) para hacer daño — ¡o horizontalmente en Defensa (🛡️) para proteger tus LP!'
      ),
      visual: () => `
        <div class="tut-mini-grid">
          <div class="tut-mini-box red"><strong>⚔️ ${L('FACE-UP ATK', 'ATAQUE', 'ATAQUE')}</strong><span>${L('Can attack; you take excess damage if destroyed', 'Pode atacar; se perder, sofre a diferença em LP', 'Puede atacar; recibes la diferencia en LP')}</span></div>
          <div class="tut-mini-box cyan"><strong>🛡️ ${L('DEFENSE (SET/UP)', 'DEFESA', 'DEFENSA')}</strong><span>${L('Cannot attack; protects your LP from normal hits', 'Não ataca; protege seu LP de dano normal', 'No ataca; protege tus LP')}</span></div>
        </div>
      `,
      tips: () => [
        L('Use the ⇄ button on your summoned monster in the Arena to switch between ATK and DEF once per turn (not on the turn it was summoned).', 'Use o botão ⇄ no seu monstro na Arena para alternar ATK/DEF 1 vez por turno (exceto no turno em que foi invocado).', 'Usa el botón ⇄ en tu monstruo para cambiar entre ATK/DEF.'),
      ],
    },
    {
      tab: 'farm',
      icon: '⏭️',
      badge: () => L('LESSON 6 • TURN PHASES', 'LIÇÃO 6 • FASES DO TURNO', 'LECCIÓN 6 • FASES DEL TURNO'),
      title: () => L('Flow of a Yu-Gi-Oh! Turn', 'Como Funciona Um Turno', 'Flujo de un Turno'),
      body: () => L(
        'Every turn follows the same official sequence. Note: the player going FIRST cannot attack on Turn 1!',
        'Todo turno segue a mesma ordem oficial. Atenção: quem joga PRIMEIRO não pode atacar no Turno 1!',
        'Todo turno sigue el mismo orden oficial. ¡El jugador que empieza NO puede atacar en el Turno 1!'
      ),
      visual: () => `
        <div class="tut-phase-strip">
          <span>1. DRAW</span><b>→</b>
          <span>2. MAIN 1</span><b>→</b>
          <span>3. BATTLE (T2+)</span><b>→</b>
          <span>4. END</span>
        </div>
      `,
      tips: () => [
        L('Play monsters, Spells & Set Traps in Main Phase 1.', 'Invoque monstros, ative Magias e sete Armadilhas na Main Phase 1.', 'Juega monstruos, Magias y Trampas en Main Phase 1.'),
        L('End Phase limit: if you hold more than 6 cards, discard down to 6.', 'Limite da End Phase: se tiver mais de 6 cartas na mão, descarte até ficar com 6.', 'Límite al final del turno: máximo 6 cartas en la mano.'),
      ],
    },
    {
      tab: 'farm',
      icon: '💥',
      badge: () => L('LESSON 7 • BATTLE MATH', 'LIÇÃO 7 • CÁLCULO DE BATALHA', 'LECCIÓN 7 • CÁLCULO DE BATALLA'),
      title: () => L('Who Wins the Clash?', 'Quem Vence o Combate?', '¿Quién Gana el Combate?'),
      body: () => L(
        'When your monster attacks an opponent\'s Attack Position monster, subtract the weaker ATK from the stronger ATK. The loser is destroyed and its controller loses that LP difference!',
        'Quando seu monstro ataca outro em Ataque, subtraia o menor ATK do maior. O perdedor é destruído e seu dono perde a diferença em LP!',
        'Al atacar un monstruo en Ataque, resta el ATK menor del mayor. ¡El perdedor es destruido y su dueño pierde la diferencia en LP!'
      ),
      tips: () => [
        L('Equal ATK = both monsters are destroyed, 0 LP damage.', 'ATK igual = os dois monstros são destruídos, 0 de dano.', 'ATK igual = ambos destruidos, 0 daño.'),
        L('No opponent monsters on field? You can attack their LP directly!', 'Sem monstros do oponente? Ataque os Pontos de Vida direto!', '¿Sin monstruos enemigos? ¡Ataca los LP directamente!'),
      ],
      quiz: {
        q: () => L('Practice: Your Dark Magician (2500 ATK) attacks an ATK monster with 1800 ATK. Damage to opponent?', 'Prática: Seu Dark Magician (2500 ATK) ataca um monstro em ATK com 1800 ATK. Qual o dano no oponente?', 'Práctica: Tu Dark Magician (2500 ATK) ataca un monstruo con 1800 ATK. ¿Daño al oponente?'),
        options: [
          { label: () => '700 LP', ok: true },
          { label: () => '1800 LP', ok: false },
          { label: () => '2500 LP', ok: false },
        ],
        okMsg: () => L('✅ Nailed it! 2500 − 1800 = 700 LP direct damage.', '✅ Acertou! 2500 − 1800 = 700 LP de dano.', '✅ ¡Exacto! 2500 − 1800 = 700 LP de daño.'),
        errMsg: () => L('Not quite! Subtract 1800 from 2500 = 700 LP.', 'Quase! Subtraia 1800 de 2500 = 700 LP.', 'Casi: resta 1800 de 2500 = 700 LP.'),
      },
    },
    {
      tab: 'farm',
      icon: '🟢',
      badge: () => L('LESSON 8 • SPELLS', 'LIÇÃO 8 • MAGIAS', 'LECCIÓN 8 • MAGIAS'),
      title: () => L('Using Spell Cards', 'Usando Cartas de Magia', 'Usando Cartas Mágicas'),
      body: () => L(
        'Green Spell Cards give you huge advantages — drawing cards (Pot of Greed), destroying monsters (Raigeki), reviving (Monster Reborn), or boosting ATK!',
        'Cartas de Magia (verdes) dão vantagens enormes — comprar cartas (Pot of Greed), destruir monstros (Raigeki), reviver (Monster Reborn) ou aumentar ATK!',
        'Las Magias (verdes) dan gran ventaja: robar cartas, destruir monstruos, revivir o subir ATK.'
      ),
      tips: () => [
        L('Most Spells work only in Main Phase — only Quick-Play Spells work during the Battle Phase!', 'A maioria só funciona na Main Phase — apenas Magias Rápidas funcionam na Battle Phase!', '¡Solo las Magias Rápidas pueden usarse en la Battle Phase!'),
        L('Field Spells affect monsters on BOTH sides of the field.', 'Magias de Campo afetam monstros dos DOIS lados do tabuleiro.', 'Las Magias de Campo afectan a AMBOS lados.'),
      ],
    },
    {
      tab: 'farm',
      icon: '🟣',
      badge: () => L('LESSON 9 • TRAPS', 'LIÇÃO 9 • ARMADILHAS', 'LECCIÓN 9 • TRAMPAS'),
      title: () => L('Setting & Triggering Traps', 'Usando Armadilhas (Traps)', 'Colocando y Activando Trampas'),
      body: () => L(
        'Purple Trap Cards cannot be played directly from hand like Spells. You must Set them face-down during your Main Phase, and they activate starting on the next turn!',
        'Armadilhas (roxas) não ativam direto da mão. Você precisa Setá-las viradas para baixo na Main Phase, e elas ficam prontas a partir do próximo turno!',
        'Las Trampas deben colocarse boca abajo en tu Main Phase y se activan desde el siguiente turno.'
      ),
      tips: () => [
        L('Classic staples like Mirror Force & Magic Cylinder automatically trigger when your opponent attacks!', 'Clássicas como Mirror Force e Magic Cylinder disparam automaticamente quando o oponente ataca!', '¡Clásicas como Mirror Force y Magic Cylinder se activan al recibir un ataque!'),
      ],
    },
    {
      tab: 'puzzles',
      icon: '🌀',
      badge: () => L('LESSON 10 • FUSIONS & PRACTICE', 'LIÇÃO 10 • FUSÕES E PRÁTICA', 'LECCIÓN 10 • FUSIONES'),
      title: () => L('Extra Deck Fusions — Ready to Duel!', 'Fusões do Extra Deck — Hora de Duelar!', 'Fusiones — ¡Listo para Duelar!'),
      body: () => L(
        'Combine specific Fusion Material monsters using Polymerization (in hand) or Fusion Gate (on field) to Fusion Summon powerful purple Extra Deck bosses!',
        'Combine monstros de Material de Fusão usando Polymerization (na mão) ou Fusion Gate (no campo) para invocar chefes roxos do Extra Deck!',
        '¡Combina materiales con Polymerization o Fusion Gate para invocar poderosos jefes de Fusión desde el Extra Deck!'
      ),
      tips: () => [
        L('Want to practice right away? Try the Duel Puzzles tab for 1-turn lethal combos (+50 SC)!', 'Quer praticar agora? Teste a aba Puzzles com combos de vitória em 1 turno (+50 SC)!', '¡Prueba la pestaña Puzzles para practicar combos de 1 turno (+50 SC)!'),
        L('You can switch to the "App Guide" tab above anytime or reopen with 🎓!', 'Use a aba "Guia do Jogo" acima ou reabra pelo botão 🎓 quando quiser!', '¡Puedes cambiar a "Guía del Juego" o reabrir con el botón 🎓!'),
      ],
    },
  ];

  // ---------- TRACK B: DUEL WORLD APP GUIDE (MENUS & MODES) ----------
  const APP_STEPS = [
    {
      tab: 'decks',
      selector: '.side-btn[data-tab="decks"]',
      icon: '🃏',
      badge: () => L('GUIDE 1 • DECKS', 'GUIA 1 • DECKS', 'GUÍA 1 • MAZOS'),
      title: () => L('Build & Activate Your Deck', 'Monte e Ative Seu Deck', 'Arma y Activa Tu Mazo'),
      body: () => L('Keep 40–60 cards in your Main Deck, add Fusions to your Extra Deck, respect the Banlist, and click Activate.', 'Mantenha 40–60 cartas no Main Deck, adicione Fusões no Extra Deck, siga a Banlist e clique em Ativar.', 'Mantén 40–60 cartas, añade Fusiones al Extra Deck, respeta la Banlist y pulsa Activar.'),
      tips: () => [],
    },
    {
      tab: 'idlefarm',
      selector: '.side-btn[data-tab="idlefarm"]',
      icon: '🗺️',
      badge: () => L('GUIDE 2 • EXPEDITION', 'GUIA 2 • EXPEDIÇÃO', 'GUÍA 2 • EXPEDICIÓN'),
      title: () => L('Expedition / AFK Farm', 'Expedição / AFK Farm', 'Expedición / Farm AFK'),
      body: () => L('Deploy your duelist to Duelist Kingdom zones to earn DP, XP, Card Dust, and card drops even while offline.', 'Envie seu duelista para ganhar DP, XP, Card Dust e cartas automaticamente mesmo offline.', 'Envía a tu duelista para ganar DP, XP, Card Dust y cartas incluso offline.'),
      tips: () => [],
    },
    {
      tab: 'campaign',
      selector: '.side-btn[data-tab="campaign"]',
      icon: '📖',
      badge: () => L('GUIDE 3 • PvE MODES', 'GUIA 3 • MODOS PvE', 'GUÍA 3 • MODOS PvE'),
      title: () => L('Campaign, Tower, Raid & Puzzles', 'Campanha, Torre, Raid e Puzzles', 'Campaña, Torre, Raid y Puzzles'),
      body: () => L('Earn 3★ Mastery to unlock Quick-Sweep (1x/3x), climb 50 Tower floors with modifiers, spend 3 daily Raid keys, and solve 1-turn Puzzles (+50 SC).', 'Faça 3★ para liberar Varrer Rápido (1x/3x), suba 50 andares da Torre, use 3 chaves diárias no Raid e vença Puzzles (+50 SC).', 'Consigue 3★ para Barrido Rápido, sube 50 pisos de Torre, usa 3 llaves diarias de Raid y resuelve Puzzles (+50 SC).'),
      tips: () => [],
    },
    {
      tab: 'pvp',
      selector: '.side-btn[data-tab="pvp"]',
      icon: '🏆',
      badge: () => L('GUIDE 4 • PvP & ECONOMY', 'GUIA 4 • PvP E ECONOMIA', 'GUÍA 4 • PvP Y ECONOMÍA'),
      title: () => L('PvP, Tournaments, Market & Chat', 'PvP, Torneios, Mercado e Chat', 'PvP, Torneos, Mercado y Chat'),
      body: () => L('Play Live Ranked/Casual (60s turn timer), private 1v1 rooms, 4/8-player Mini-Tournaments (refundable while open), Market/Trades, Guilds, and Floating Chat.', 'Jogue PvP Ao Vivo (60s/turno), salas 1v1 privadas, Mini-Torneios (com reembolso se abertos), Mercado, Guildas e Chat flutuante.', 'Juega PvP en Vivo (60s/turno), salas 1v1, Mini-Torneos reembolsables, Mercado, Gremios y Chat flotante.'),
      tips: () => [],
    },
  ];

  let activeTrack = 'ygo'; // 'ygo' | 'app'
  let curStep = 0;
  let mandatoryMode = false;
  let quizSolved = {};
  let overlayEl = null;
  let lastSpotlightEl = null;

  const getSteps = () => (activeTrack === 'ygo' ? YGO_STEPS : APP_STEPS);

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
          <div class="tut-track-tabs">
            <button type="button" class="tut-track-btn active" data-track="ygo" id="tutTrackYgo"></button>
            <button type="button" class="tut-track-btn" data-track="app" id="tutTrackApp"></button>
          </div>
          <div class="tut-badges">
            <span class="pve-pill tut-mandatory-pill hidden" id="tutMandatoryPill"></span>
            <button type="button" class="btn-ghost sm" id="tutCloseBtn" title="Close">✕</button>
          </div>
        </div>
        <div class="tut-badges" style="margin-bottom:8px;">
          <span class="pve-pill hot" id="tutStepBadge"></span>
        </div>
        <div class="tut-header">
          <span class="tut-icon" id="tutIcon"></span>
          <h3 class="cinzel tut-title" id="tutTitle"></h3>
        </div>
        <p class="tut-body" id="tutBody"></p>
        <div id="tutVisual"></div>
        <div id="tutQuiz"></div>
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

    overlayEl.querySelectorAll('.tut-track-btn').forEach(btn => {
      btn.addEventListener('click', () => {
        if (mandatoryMode && btn.dataset.track === 'app') return; // complete Yu-Gi-Oh! basics first on mandatory run
        activeTrack = btn.dataset.track;
        curStep = 0;
        renderStep();
      });
    });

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
      const steps = getSteps();
      const step = steps[curStep];
      if (step.quiz && !quizSolved[`${activeTrack}:${curStep}`]) {
        if (typeof toast === 'function') {
          toast(L('Answer the quick check above to continue!', 'Responda o teste rápido acima para continuar!', '¡Responde la prueba rápida para continuar!'));
        }
        return;
      }
      if (curStep < steps.length - 1) {
        curStep++;
        renderStep();
      } else {
        if (activeTrack === 'ygo') {
          markCompleted();
          mandatoryMode = false;
        }
        close();
        if (typeof window.onTutorialCompleted === 'function') {
          window.onTutorialCompleted();
        }
        if (typeof toast === 'function') {
          toast(L('🎓 Ready to duel! Revisit anytime via the 🎓 button.', '🎓 Pronto para duelar! Reveja quando quiser pelo botão 🎓.', '🎓 ¡Listo para duelar! Repítelo con el botón 🎓.'));
        }
      }
    });

    document.addEventListener('keydown', (e) => {
      if (!overlayEl || overlayEl.classList.contains('hidden')) return;
      if (e.key === 'Escape' && !mandatoryMode) close();
      if (e.key === 'ArrowLeft' && curStep > 0) { curStep--; renderStep(); }
    });

    return overlayEl;
  }

  function renderStep() {
    const ov = ensureOverlay();
    const steps = getSteps();
    const step = steps[curStep];
    if (step.tab && typeof switchTab === 'function') {
      try { switchTab(step.tab); } catch (_) {}
    }

    const tYgo = ov.querySelector('#tutTrackYgo');
    const tApp = ov.querySelector('#tutTrackApp');
    tYgo.textContent = L('📘 How to Play Yu-Gi-Oh!', '📘 Como Jogar Yu-Gi-Oh!', '📘 Cómo Jugar Yu-Gi-Oh!');
    tApp.textContent = L('🗺️ App Guide', '🗺️ Guia do Jogo', '🗺️ Guía de la App');
    tYgo.classList.toggle('active', activeTrack === 'ygo');
    tApp.classList.toggle('active', activeTrack === 'app');
    tApp.disabled = mandatoryMode;

    ov.querySelector('#tutStepBadge').textContent = step.badge();
    const mandPill = ov.querySelector('#tutMandatoryPill');
    mandPill.textContent = L('MANDATORY', 'OBRIGATÓRIO', 'OBLIGATORIO');
    mandPill.classList.toggle('hidden', !mandatoryMode);

    ov.querySelector('#tutCloseBtn').classList.toggle('hidden', mandatoryMode);
    ov.querySelector('#tutIcon').textContent = step.icon;
    ov.querySelector('#tutTitle').textContent = step.title();
    ov.querySelector('#tutBody').textContent = step.body();

    const visBox = ov.querySelector('#tutVisual');
    visBox.innerHTML = step.visual ? step.visual() : '';

    const quizBox = ov.querySelector('#tutQuiz');
    const qKey = `${activeTrack}:${curStep}`;
    if (step.quiz) {
      const solved = !!quizSolved[qKey];
      quizBox.innerHTML = `
        <div class="tut-quiz-box">
          <div class="tut-quiz-q">${step.quiz.q()}</div>
          <div class="tut-quiz-opts">
            ${step.quiz.options.map((opt, idx) =>
              `<button type="button" class="tut-quiz-opt ${solved && opt.ok ? 'correct' : ''}" data-opt="${idx}">${opt.label()}</button>`
            ).join('')}
          </div>
          <div class="tut-quiz-feedback" id="tutQuizFeedback">${solved ? step.quiz.okMsg() : ''}</div>
        </div>
      `;
      quizBox.querySelectorAll('.tut-quiz-opt').forEach(btn => {
        btn.addEventListener('click', () => {
          const opt = step.quiz.options[parseInt(btn.dataset.opt, 10)];
          const fb = quizBox.querySelector('#tutQuizFeedback');
          quizBox.querySelectorAll('.tut-quiz-opt').forEach(b => b.classList.remove('wrong'));
          if (opt.ok) {
            quizSolved[qKey] = true;
            btn.classList.add('correct');
            fb.textContent = step.quiz.okMsg();
            fb.style.color = '#86efac';
            if (typeof playSFX === 'function') playSFX('victory');
            ov.querySelector('#tutNextBtn').disabled = false;
          } else {
            btn.classList.add('wrong');
            fb.textContent = step.quiz.errMsg();
            fb.style.color = '#fca5a5';
            if (typeof playSFX === 'function') playSFX('error');
          }
        });
      });
    } else {
      quizBox.innerHTML = '';
    }

    const tips = step.tips ? step.tips() : [];
    const tipsEl = ov.querySelector('#tutTips');
    tipsEl.innerHTML = tips.map(t => `<li>${t}</li>`).join('');
    tipsEl.style.display = tips.length ? 'grid' : 'none';

    const pct = Math.round(((curStep + 1) / steps.length) * 100);
    ov.querySelector('#tutProgressFill').style.width = `${pct}%`;

    const prevBtn = ov.querySelector('#tutPrevBtn');
    prevBtn.textContent = L('← Back', '← Voltar', '← Atrás');
    prevBtn.disabled = curStep === 0;

    const nextBtn = ov.querySelector('#tutNextBtn');
    const isLast = curStep === steps.length - 1;
    nextBtn.textContent = isLast
      ? L('✓ Start Dueling!', '✓ Começar a Duelar!', '✓ ¡Empezar a Duelar!')
      : L('Next →', 'Próximo →', 'Siguiente →');
    nextBtn.disabled = !!(step.quiz && !quizSolved[qKey]);

    const dotsBox = ov.querySelector('#tutDots');
    dotsBox.innerHTML = steps.map((_, idx) =>
      `<button type="button" class="tut-dot ${idx === curStep ? 'active' : (idx < curStep ? 'done' : '')}" data-step="${idx}" title="${idx + 1}/${steps.length}"></button>`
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

  function open(isMandatory = false, track = 'ygo') {
    if (overlayEl && !overlayEl.classList.contains('hidden') && activeTrack === track && mandatoryMode === !!isMandatory) {
      return;
    }
    activeTrack = track;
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
      open(true, 'ygo');
    }
  }

  function init() {
    const btn = document.getElementById('hudTutorialBtn');
    if (btn) btn.addEventListener('click', () => open(false, 'ygo'));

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
    open: (track = 'ygo') => open(false, track),
    openMandatory: () => open(true, 'ygo'),
    close,
    checkAutoLaunch,
    isCompleted: hasCompleted,
    reset: () => {
      localStorage.removeItem(getStorageKey());
      quizSolved = {};
      open(true, 'ygo');
    },
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
