// ==================== DUEL WORLD — FULL i18n ENGINE (EN / PT-BR / ES) ====================
(function () {
  const STORAGE_KEY = 'dw_lang';
  const SUPPORTED = ['en', 'pt-BR', 'es'];

  const LANG_META = {
    en: { code: 'EN', flag: '🇺🇸', name: 'English', htmlLang: 'en' },
    'pt-BR': { code: 'PT-BR', flag: '🇧🇷', name: 'Português (BR)', htmlLang: 'pt-BR' },
    es: { code: 'ES', flag: '🇪🇸', name: 'Español', htmlLang: 'es' },
  };

  function detectInitialLang() {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved && SUPPORTED.includes(saved)) return saved;
    const nav = (navigator.language || 'en').toLowerCase();
    if (nav.startsWith('pt')) return 'pt-BR';
    if (nav.startsWith('es')) return 'es';
    return 'en';
  }

  let currentLang = detectInitialLang();

  // Exact string dictionary: English -> { 'pt-BR': ..., es: ... }
  const EXACT = {
    // Page title & Auth screen
    '⚔️ DUEL WORLD — Yu-Gi-Oh! Idle Auto-Duel TCG': {
      'pt-BR': '⚔️ DUEL WORLD — Yu-Gi-Oh! TCG Idle Auto-Duelo',
      es: '⚔️ DUEL WORLD — Yu-Gi-Oh! TCG Idle Auto-Duelo',
    },
    'MILLENNIUM IDLE AUTO-DUEL TCG • 14,709+ OFFICIAL CARDS': {
      'pt-BR': 'TCG IDLE AUTO-DUELO DO MILÊNIO • 14.709+ CARTAS OFICIAIS',
      es: 'TCG IDLE AUTO-DUELO DEL MILENIO • 14,709+ CARTAS OFICIALES',
    },
    'NEW DUELIST': { 'pt-BR': 'NOVO DUELISTA', es: 'NUEVO DUELISTA' },
    'SIGN IN': { 'pt-BR': 'ENTRAR', es: 'INICIAR SESIÓN' },
    'DUELIST NAME': { 'pt-BR': 'NOME DO DUELISTA', es: 'NOMBRE DE DUELISTA' },
    'EMAIL ADDRESS': { 'pt-BR': 'ENDEREÇO DE E-MAIL', es: 'CORREO ELECTRÓNICO' },
    'PASSWORD': { 'pt-BR': 'SENHA', es: 'CONTRASEÑA' },
    'Min 8 characters': { 'pt-BR': 'Mín. 8 caracteres', es: 'Mín. 8 caracteres' },
    'Register as Alt Account (2 max per device)': {
      'pt-BR': 'Registrar como Conta Alt (máx. 2 por dispositivo)',
      es: 'Registrar como Cuenta Alt (máx. 2 por dispositivo)',
    },
    '⚔️ ENTER THE ARENA': { 'pt-BR': '⚔️ ENTRAR NA ARENA', es: '⚔️ ENTRAR A LA ARENA' },
    '⚔️ SIGN IN TO ARENA': { 'pt-BR': '⚔️ ENTRAR NA ARENA', es: '⚔️ INICIAR SESIÓN EN LA ARENA' },

    // Top HUD & Tooltips
    'Millennium Network Active': { 'pt-BR': 'Rede do Milênio Ativa', es: 'Red del Milenio Activa' },
    'Duel Points (DP)': { 'pt-BR': 'Pontos de Duelo (DP)', es: 'Puntos de Duelo (DP)' },
    'Soul Crystals (SC)': { 'pt-BR': 'Cristais da Alma (SC)', es: 'Cristales del Alma (SC)' },
    'Card Dust (CP)': { 'pt-BR': 'Pó de Carta (CP)', es: 'Polvo de Carta (CP)' },
    'Shadow Essence (ESS)': { 'pt-BR': 'Essência das Sombras (ESS)', es: 'Esencia de las Sombras (ESS)' },
    'VIP Auto-Farm Status — Click to open VIP Center': {
      'pt-BR': 'Status VIP — Clique para abrir o Centro VIP',
      es: 'Estado VIP — Haz clic para abrir el Centro VIP',
    },
    'FREE': { 'pt-BR': 'GRÁTIS', es: 'GRATIS' },
    'Toggle Sound FX': { 'pt-BR': 'Ativar/Desativar Efeitos Sonoros', es: 'Activar/Desactivar Efectos de Sonido' },
    'Settings & Content Timers': { 'pt-BR': 'Configurações e Cronômetros', es: 'Ajustes y Temporizadores' },
    'Language': { 'pt-BR': 'Idioma', es: 'Idioma' },
    'Change Language': { 'pt-BR': 'Alterar Idioma', es: 'Cambiar Idioma' },
    'Activity Feed': { 'pt-BR': 'Feed de Atividades', es: 'Registro de Actividad' },
    'Sync HUD': { 'pt-BR': 'Sincronizar HUD', es: 'Sincronizar HUD' },
    'Logout': { 'pt-BR': 'Sair', es: 'Cerrar Sesión' },
    '🔔 BATTLE & ECONOMY FEED': { 'pt-BR': '🔔 FEED DE BATALHA E ECONOMIA', es: '🔔 FEED DE BATALLA Y ECONOMÍA' },
    'Clear': { 'pt-BR': 'Limpar', es: 'Limpiar' },
    'No recent events yet.': { 'pt-BR': 'Nenhum evento recente ainda.', es: 'Aún no hay eventos recientes.' },
    'Sound FX enabled': { 'pt-BR': 'Efeitos sonoros ativados', es: 'Efectos de sonido activados' },
    'Sound FX muted': { 'pt-BR': 'Efeitos sonoros silenciados', es: 'Efectos de sonido silenciados' },
    'HUD synchronized!': { 'pt-BR': 'HUD sincronizado!', es: '¡HUD sincronizado!' },

    // Sidebar Navigation
    'NAVIGATION': { 'pt-BR': 'NAVEGAÇÃO', es: 'NAVEGACIÓN' },
    'Collapse / Expand Menu': { 'pt-BR': 'Recolher / Expandir Menu', es: 'Contraer / Expandir Menú' },
    'GAME MODES': { 'pt-BR': 'MODOS DE JOGO', es: 'MODOS DE JUEGO' },
    'Duel Arena': { 'pt-BR': 'Arena de Duelo', es: 'Arena de Duelo' },
    'Campaign': { 'pt-BR': 'Campanha', es: 'Campaña' },
    'Campaign Mastery': { 'pt-BR': 'Maestria de Campanha', es: 'Maestría de Campaña' },
    'Anime Duelists': { 'pt-BR': 'Duelistas do Anime', es: 'Duelistas del Anime' },
    'Anime Duelists & Signature Decks': { 'pt-BR': 'Duelistas do Anime e Decks Clássicos', es: 'Duelistas del Anime y Mazos Icónicos' },
    'ALL YU-GI-OH! ANIME DUELISTS • SIGNATURE DECKS • VERSION 1.0 GATING': {
      'pt-BR': 'TODOS OS DUELISTAS DO ANIME • DECKS ORIGINAIS • VERSÃO 1.0',
      es: 'TODOS LOS DUELISTAS DEL ANIME • MAZOS ICÓNICOS • VERSIÓN 1.0',
    },
    '🎭 ANIME DUELISTS ROSTER': { 'pt-BR': '🎭 ELENCO DE DUELISTAS DO ANIME', es: '🎭 LISTA DE DUELISTAS DEL ANIME' },
    'Every iconic duelist from the Yu-Gi-Oh! anime with their authentic signature deck. Only duelists whose cards belong to Version 1.0 editions (LOB, MRD, SRL, PSV, LON, IOC) are unlocked to duel!': {
      'pt-BR': 'Todos os duelistas icônicos do anime Yu-Gi-Oh! com seus decks originais. Apenas duelistas cujas cartas pertencem às edições da Versão 1.0 (LOB, MRD, SRL, PSV, LON, IOC) estão desbloqueados para duelar!',
      es: 'Todos los duelistas icónicos del anime Yu-Gi-Oh! con sus mazos originales. ¡Solo los duelistas cuyas cartas pertenecen a las ediciones de la Versión 1.0 (LOB, MRD, SRL, PSV, LON, IOC) están desbloqueados para duelar!',
    },
    'UNLOCKED (v1.0)': { 'pt-BR': 'DESBLOQUEADOS (v1.0)', es: 'DESBLOQUEADOS (v1.0)' },
    '1.0 EDITIONS': { 'pt-BR': 'EDIÇÕES 1.0', es: 'EDICIONES 1.0' },
    '✅ Unlocked (1.0)': { 'pt-BR': '✅ Desbloqueados (1.0)', es: '✅ Desbloqueados (1.0)' },
    '🔒 Locked': { 'pt-BR': '🔒 Bloqueados', es: '🔒 Bloqueados' },
    '🔒 LOCKED': { 'pt-BR': '🔒 BLOQUEADO', es: '🔒 BLOQUEADO' },
    'Filter duelist, archetype, or ace card...': { 'pt-BR': 'Filtrar duelista, arquétipo ou carta ás...', es: 'Filtrar duelista, arquetipo o carta as...' },
    'No anime duelists match the current filter.': { 'pt-BR': 'Nenhum duelista do anime corresponde ao filtro atual.', es: 'Ningún duelista del anime coincide con el filtro actual.' },
    'Close': { 'pt-BR': 'Fechar', es: 'Cerrar' },
    'SIGNATURE ANIME DECK': { 'pt-BR': 'DECK ORIGINAL DO ANIME', es: 'MAZO ICÓNICO DEL ANIME' },
    'Millennium Tower': { 'pt-BR': 'Torre do Milênio', es: 'Torre del Milenio' },
    'Millennium Tower (50 Floors)': { 'pt-BR': 'Torre do Milênio (50 Andares)', es: 'Torre del Milenio (50 Pisos)' },
    'Shadow Raid': { 'pt-BR': 'Raid das Sombras', es: 'Asalto Sombrío' },
    'Shadow Boss Raid': { 'pt-BR': 'Chefe de Raid das Sombras', es: 'Jefe de Asalto Sombrío' },
    'Weekly Shadow Boss Raid': { 'pt-BR': 'Chefe Semanal de Raid das Sombras', es: 'Jefe Semanal de Asalto Sombrío' },
    'Duel Puzzles': { 'pt-BR': 'Desafios de Duelo', es: 'Puzles de Duelo' },
    '1-Turn Lethal Manual Puzzles': { 'pt-BR': 'Puzzles Manuais de Vitória em 1 Turno', es: 'Puzles Manuales de Victoria en 1 Turno' },
    'Ranked & Casual PvP': { 'pt-BR': 'PvP Ranqueado e Casual', es: 'PvP Clasificatorio y Casual' },
    'Ranked PvP': { 'pt-BR': 'PvP Ranqueado', es: 'PvP Clasificatorio' },
    'Ranked PvP & Casual Match': { 'pt-BR': 'PvP Ranqueado e Partida Casual', es: 'PvP Clasificatorio y Partida Casual' },
    'Idle Farm': { 'pt-BR': 'Farm Idle', es: 'Granja Idle' },
    'Idle Farm Zones': { 'pt-BR': 'Zonas de Farm Idle', es: 'Zonas de Granja Idle' },
    'Story-Arc Idle Farm Zones': { 'pt-BR': 'Zonas de Farm Idle da História', es: 'Zonas de Granja Idle de Historia' },
    'Daily Missions': { 'pt-BR': 'Missões Diárias', es: 'Misiones Diarias' },
    'Daily Missions & Rewards': { 'pt-BR': 'Missões Diárias e Recompensas', es: 'Misiones Diarias y Recompensas' },
    'CARDS': { 'pt-BR': 'CARTAS', es: 'CARTAS' },
    'Packs & Vault': { 'pt-BR': 'Pacotes e Cofre', es: 'Sobres y Bóveda' },
    'Deck Builder': { 'pt-BR': 'Construtor de Deck', es: 'Editor de Mazos' },
    'Card Codex': { 'pt-BR': 'Códice de Cartas', es: 'Códice de Cartas' },
    'WORLD': { 'pt-BR': 'MUNDO', es: 'MUNDO' },
    'Guild Hall': { 'pt-BR': 'Salão de Guildas', es: 'Salón de Gremios' },
    'Market & Trade': { 'pt-BR': 'Mercado e Trocas', es: 'Mercado e Intercambios' },
    'Shop & VIP': { 'pt-BR': 'Loja e VIP', es: 'Tienda y VIP' },
    'Shop, VIP & Pass': { 'pt-BR': 'Loja, VIP e Passe', es: 'Tienda, VIP y Pase' },

    // Duel Arena & Playmat
    'DUELIST': { 'pt-BR': 'DUELISTA', es: 'DUELISTA' },
    '🔍 Hover or right-click any card to inspect • Click 🔍 for full zoom': {
      'pt-BR': '🔍 Passe o mouse ou clique com o botão direito para inspecionar • Clique em 🔍 para zoom',
      es: '🔍 Pasa el cursor o haz clic derecho para inspeccionar • Haz clic en 🔍 para ampliar',
    },
    'Zoom Out Board': { 'pt-BR': 'Diminuir Zoom do Tabuleiro', es: 'Alejar Tablero' },
    'Zoom In Board': { 'pt-BR': 'Aumentar Zoom do Tabuleiro', es: 'Acercar Tablero' },
    'Reset Board Zoom': { 'pt-BR': 'Redefinir Zoom do Tabuleiro', es: 'Restablecer Zoom' },
    'Toggle 3D Perspective / 2D Flat View': { 'pt-BR': 'Alternar Perspectiva 3D / Visão Plana 2D', es: 'Alternar Vista 3D / Vista Plana 2D' },
    'OPP DECK': { 'pt-BR': 'DECK OP.', es: 'MAZO OP.' },
    'OPP EXTRA': { 'pt-BR': 'EXTRA OP.', es: 'EXTRA OP.' },
    'OPP GY': { 'pt-BR': 'CEM. OP.', es: 'CEM. OP.' },
    'FIELD': { 'pt-BR': 'CAMPO', es: 'CAMPO' },
    'GY': { 'pt-BR': 'CEM.', es: 'CEM.' },
    '⚔️ DIRECT ATTACK!': { 'pt-BR': '⚔️ ATAQUE DIRETO!', es: '⚔️ ¡ATAQUE DIRECTO!' },
    'VICTORY': { 'pt-BR': 'VITÓRIA', es: 'VICTORIA' },
    'DEFEAT': { 'pt-BR': 'DERROTA', es: 'DERROTA' },
    'Click anywhere to continue': { 'pt-BR': 'Clique em qualquer lugar para continuar', es: 'Haz clic en cualquier lugar para continuar' },
    '⚔️ ACTIVE PvE DUEL': { 'pt-BR': '⚔️ DUELO PvE ATIVO', es: '⚔️ DUELO PvE ACTIVO' },
    'Turn 1 • Click a card in Hand to Play, or toggle AUTO-DUEL ON/OFF anytime!': {
      'pt-BR': 'Turno 1 • Clique em uma carta na Mão para jogar ou alterne o AUTO-DUELO quando quiser!',
      es: 'Turno 1 • ¡Haz clic en una carta de tu Mano para jugarla o alterna AUTO-DUELO en cualquier momento!',
    },
    '🤖 AUTO-DUEL: OFF': { 'pt-BR': '🤖 AUTO-DUELO: OFF', es: '🤖 AUTO-DUELO: OFF' },
    '🤖 AUTO-DUEL: ON': { 'pt-BR': '🤖 AUTO-DUELO: ON', es: '🤖 AUTO-DUELO: ON' },
    'Toggle Auto-Duel ON/OFF (automatically pauses match to give you time)': {
      'pt-BR': 'Alternar Auto-Duelo ON/OFF (pausa a partida automaticamente para você pensar)',
      es: 'Alternar Auto-Duelo ON/OFF (pausa la partida automáticamente para darte tiempo)',
    },
    'Toggle Auto-Duel ON or OFF (PvE only — pauses active match when switched)': {
      'pt-BR': 'Alternar Auto-Duelo ON ou OFF (somente PvE — pausa a partida ativa ao trocar)',
      es: 'Alternar Auto-Duelo ON u OFF (solo PvE — pausa la partida activa al cambiar)',
    },
    '🏳️ FORFEIT': { 'pt-BR': '🏳️ RENDER-SE', es: '🏳️ RENDIRSE' },
    '⏭️ END TURN': { 'pt-BR': '⏭️ FIM DO TURNO', es: '⏭️ FIN DE TURNO' },
    '⏸ MATCH PAUSED — Take your time to inspect the board.': {
      'pt-BR': '⏸ PARTIDA PAUSADA — Aproveite o tempo para inspecionar o campo.',
      es: '⏸ PARTIDA PAUSADA — Tómate tu tiempo para inspeccionar el campo.',
    },
    '▶ RESUME DUEL': { 'pt-BR': '▶ RETOMAR DUELO', es: '▶ REANUDAR DUELO' },
    '⚔️ Duel Arena — Pick your Rival & Difficulty, then click START DUEL!': {
      'pt-BR': '⚔️ Arena de Duelo — Escolha seu Rival e Dificuldade e clique em INICIAR DUELO!',
      es: '⚔️ Arena de Duelo — ¡Elige tu Rival y Dificultad y haz clic en INICIAR DUELO!',
    },
    'Select Zone Guardian Rival': { 'pt-BR': 'Selecionar Guardião Rival da Zona', es: 'Seleccionar Guardián Rival de Zona' },
    'PvE Difficulty Tier': { 'pt-BR': 'Nível de Dificuldade PvE', es: 'Nivel de Dificultad PvE' },
    'Auto-Duel Animation Speed': { 'pt-BR': 'Velocidade da Animação do Auto-Duelo', es: 'Velocidad de Animación de Auto-Duelo' },
    'Normal (1.0x)': { 'pt-BR': 'Normal (1.0x)', es: 'Normal (1.0x)' },
    'Hard (2.2x)': { 'pt-BR': 'Difícil (2.2x)', es: 'Difícil (2.2x)' },
    'Shadow (3.8x)': { 'pt-BR': 'Sombras (3.8x)', es: 'Sombras (3.8x)' },
    '⚔️ START DUEL': { 'pt-BR': '⚔️ INICIAR DUELO', es: '⚔️ INICIAR DUELO' },
    'Ready in the Duel Arena. Click START DUEL to challenge the active zone guardian — toggle AUTO-DUEL ON or OFF anytime!': {
      'pt-BR': 'Pronto na Arena de Duelo. Clique em INICIAR DUELO para desafiar o guardião da zona — alterne o AUTO-DUELO ON ou OFF a qualquer momento!',
      es: 'Listo en la Arena de Duelo. ¡Haz clic en INICIAR DUELO para desafiar al guardián de zona — alterna AUTO-DUELO ON u OFF cuando quieras!',
    },
    '✨ ACTIVATE': { 'pt-BR': '✨ ATIVAR', es: '✨ ACTIVAR' },
    '🟣 SET TRAP': { 'pt-BR': '🟣 BAIXAR ARM.', es: '🟣 COLOCAR TR.' },
    '🛡️ SET': { 'pt-BR': '🛡️ BAIXAR', es: '🛡️ COLOCAR' },
    'Click to target': { 'pt-BR': 'Clique para mirar', es: 'Clic para apuntar' },
    'Switch ATK/DEF': { 'pt-BR': 'Trocar ATQ/DEF', es: 'Cambiar ATQ/DEF' },
    'Opponent Face-Down Card': { 'pt-BR': 'Carta Virada para Baixo do Oponente', es: 'Carta Boca Abajo del Oponente' },

    // Idle Farm tab
    'PASSIVE OFFLINE PROGRESSION • STORY-ARC ZONES': {
      'pt-BR': 'PROGRESSÃO PASSIVA OFFLINE • ZONAS DE ARCO DA HISTÓRIA',
      es: 'PROGRESIÓN PASIVA OFFLINE • ZONAS DE ARCO DE HISTORIA',
    },
    '🌾 STORY-ARC IDLE FARM': { 'pt-BR': '🌾 FARM IDLE DA HISTÓRIA', es: '🌾 GRANJA IDLE DE HISTORIA' },
    'No active farm session — deploy to a Story-Arc Zone below to earn Duel Points & Card Dust while offline.': {
      'pt-BR': 'Nenhuma sessão de farm ativa — envie para uma Zona abaixo para ganhar Pontos de Duelo e Pó de Carta enquanto estiver offline.',
      es: 'Sin sesión de granja activa — despliégate en una Zona abajo para ganar Puntos de Duelo y Polvo de Carta sin conexión.',
    },
    '🌾 COLLECT IDLE REWARDS': { 'pt-BR': '🌾 COLETAR RECOMPENSAS IDLE', es: '🌾 RECOGER RECOMPENSAS IDLE' },
    '🗺️ DEPLOY TO A STORY-ARC FARM ZONE': { 'pt-BR': '🗺️ ENVIAR PARA UMA ZONA DE FARM IDLE', es: '🗺️ DESPLEGAR EN UNA ZONA DE GRANJA IDLE' },
    'VIP Boosts Speed & Offline Cap': { 'pt-BR': 'VIP Aumenta Velocidade e Limite Offline', es: 'VIP Mejora Velocidad y Límite Offline' },
    '🌾 Idle Farm: Inactive': { 'pt-BR': '🌾 Farm Idle: Inativo', es: '🌾 Granja Idle: Inactiva' },
    'COLLECT': { 'pt-BR': 'COLETAR', es: 'RECOGER' },
    'Deploy Here': { 'pt-BR': 'Enviar Aqui', es: 'Desplegar Aquí' },
    'DEPLOY': { 'pt-BR': 'ENVIAR', es: 'DESPLEGAR' },

    // Daily Missions tab
    'DAILY OBJECTIVES • DUEL POINTS & SOUL CRYSTALS': {
      'pt-BR': 'OBJETIVOS DIÁRIOS • PONTOS DE DUELO E CRISTAIS DA ALMA',
      es: 'OBJETIVOS DIARIOS • PUNTOS DE DUELO Y CRISTALES DEL ALMA',
    },
    '📋 DAILY MISSIONS': { 'pt-BR': '📋 MISSÕES DIÁRIAS', es: '📋 MISIONES DIARIAS' },
    'Complete daily dueling, pack opening, and farming milestones to claim Duel Points and Soul Crystals.': {
      'pt-BR': 'Complete metas diárias de duelos, abertura de pacotes e farm para resgatar Pontos de Duelo e Cristais da Alma.',
      es: 'Completa metas diarias de duelos, apertura de sobres y granja para reclamar Puntos de Duelo y Cristales del Alma.',
    },
    'CLAIMED': { 'pt-BR': 'RESGATADAS', es: 'RECLAMADAS' },
    'READY TO CLAIM': { 'pt-BR': 'PRONTAS', es: 'LISTAS' },
    '🔄 Refresh': { 'pt-BR': '🔄 Atualizar', es: '🔄 Actualizar' },
    'Refresh': { 'pt-BR': 'Atualizar', es: 'Actualizar' },
    'Claim': { 'pt-BR': 'Resgatar', es: 'Reclamar' },
    'Claimed': { 'pt-BR': 'Resgatado', es: 'Reclamado' },
    'In Progress': { 'pt-BR': 'Em Progresso', es: 'En Progreso' },

    // Campaign Mastery tab
    'STORY-ARC PROGRESSION • 3★ MASTERY & QUICK-SWEEP': {
      'pt-BR': 'PROGRESSÃO DA HISTÓRIA • MAESTRIA 3★ E VARREDURA RÁPIDA',
      es: 'PROGRESIÓN DE HISTORIA • MAESTRÍA 3★ Y BARRIDO RÁPIDO',
    },
    '🗺️ CAMPAIGN MASTERY': { 'pt-BR': '🗺️ MAESTRIA DE CAMPANHA', es: '🗺️ MAESTRÍA DE CAMPAÑA' },
    'Defeat Story-Arc Guardians across Normal, Hard, and Shadow tiers to earn 3★ Mastery and unlock instant Quick-Sweep farming.': {
      'pt-BR': 'Derrote Guardiões da História nos modos Normal, Difícil e Sombras para ganhar Maestria 3★ e desbloquear a Varredura Rápida.',
      es: 'Derrota a los Guardianes en Normal, Difícil y Sombras para obtener Maestría 3★ y desbloquear el Barrido Rápido.',
    },
    'TOTAL STARS': { 'pt-BR': 'ESTRELAS TOTAIS', es: 'ESTRELLAS TOTALES' },
    '3★ MASTERED': { 'pt-BR': 'DOMINADAS 3★', es: 'DOMINADAS 3★' },
    '2x SPOTLIGHT': { 'pt-BR': 'DESTAQUE 2x', es: 'DESTACADO 2x' },
    'All Tiers': { 'pt-BR': 'Todos os Tiers', es: 'Todos los Niveles' },
    'Tier 1': { 'pt-BR': 'Tier 1', es: 'Nivel 1' },
    'Tier 2': { 'pt-BR': 'Tier 2', es: 'Nivel 2' },
    'Tier 3': { 'pt-BR': 'Tier 3', es: 'Nivel 3' },
    'Tier 4': { 'pt-BR': 'Tier 4', es: 'Nivel 4' },
    'Tier 5': { 'pt-BR': 'Tier 5', es: 'Nivel 5' },
    '🔥 2x Spotlight': { 'pt-BR': '🔥 Destaque 2x', es: '🔥 Destacado 2x' },
    '🔥 2x SPOTLIGHT': { 'pt-BR': '🔥 DESTAQUE 2x', es: '🔥 DESTACADO 2x' },
    '⚡ Sweepable': { 'pt-BR': '⚡ Varredura', es: '⚡ Barrido' },
    'Filter guardian or archetype...': { 'pt-BR': 'Filtrar guardião ou arquétipo...', es: 'Filtrar guardián o arquetipo...' },
    'No guardians match the current filter.': { 'pt-BR': 'Nenhum guardião corresponde ao filtro atual.', es: 'Ningún guardián coincide con el filtro actual.' },
    '⚔️ Duel in Arena': { 'pt-BR': '⚔️ Duelar na Arena', es: '⚔️ Duelar en Arena' },
    '⚡ Sweep 1x': { 'pt-BR': '⚡ Varrer 1x', es: '⚡ Barrer 1x' },
    '3★ unlocks Sweep': { 'pt-BR': '3★ libera Varredura', es: '3★ desbloquea Barrido' },
    'Normal': { 'pt-BR': 'Normal', es: 'Normal' },
    'Hard': { 'pt-BR': 'Difícil', es: 'Difícil' },
    'Shadow': { 'pt-BR': 'Sombras', es: 'Sombras' },

    // Millennium Tower tab
    'ENDURANCE CLIMB • CARRY-OVER LP • SANCTUARY BLESSINGS': {
      'pt-BR': 'ESCALADA DE RESISTÊNCIA • LP CUMULATIVO • BÊNÇÃOS DO SANTUÁRIO',
      es: 'ASCENSO DE RESISTENCIA • LP ACUMULADO • BENDICIONES DEL SANTUARIO',
    },
    '🗼 MILLENNIUM TOWER': { 'pt-BR': '🗼 TORRE DO MILÊNIO', es: '🗼 TORRE DEL MILENIO' },
    'Ascend 50 floors with carry-over Life Points. Every 5th floor features a Boss Guardian, Soul Crystals, Shadow Essence, and a Sanctuary Blessing.': {
      'pt-BR': 'Suba 50 andares mantendo seus Pontos de Vida. A cada 5 andares há um Chefe Guardião, Cristais da Alma, Essência das Sombras e uma Bênção do Santuário.',
      es: 'Asciende 50 pisos conservando tus Puntos de Vida. Cada 5 pisos hay un Jefe Guardián, Cristales del Alma, Esencia de las Sombras y una Bendición del Santuario.',
    },
    'CURRENT FLOOR': { 'pt-BR': 'ANDAR ATUAL', es: 'PISO ACTUAL' },
    'PERSONAL BEST': { 'pt-BR': 'RECORDE PESSOAL', es: 'RÉCORD PERSONAL' },
    'CARRY-OVER LP': { 'pt-BR': 'LP ACUMULADO', es: 'LP ACUMULADO' },
    'Carry-Over Life Points': { 'pt-BR': 'Pontos de Vida Acumulados', es: 'Puntos de Vida Acumulados' },
    '⚔️ CURRENT FLOOR CHALLENGE': { 'pt-BR': '⚔️ DESAFIO DO ANDAR ATUAL', es: '⚔️ DESAFÍO DEL PISO ACTUAL' },
    '↺ Reset Run': { 'pt-BR': '↺ Reiniciar Subida', es: '↺ Reiniciar Ascenso' },
    '⚔️ CLIMB FLOOR': { 'pt-BR': '⚔️ SUBIR ANDAR', es: '⚔️ SUBIR PISO' },
    'Loading Millennium Tower...': { 'pt-BR': 'Carregando Torre do Milênio...', es: 'Cargando Torre del Milenio...' },
    '🏛️ SANCTUARY UNLOCKED! Choose 1 Blessing before continuing:': {
      'pt-BR': '🏛️ SANTUÁRIO DESBLOQUEADO! Escolha 1 Bênção antes de continuar:',
      es: '🏛️ ¡SANTUARIO DESBLOQUEADO! Elige 1 Bendición antes de continuar:',
    },
    '💚 Restore +3,000 LP': { 'pt-BR': '💚 Restaurar +3.000 LP', es: '💚 Restaurar +3,000 LP' },
    '⚔️ +250 ATK (Next 3 Floors)': { 'pt-BR': '⚔️ +250 ATQ (Próx. 3 Andares)', es: '⚔️ +250 ATQ (Próx. 3 Pisos)' },
    '📜 TOWER COMBAT LOG': { 'pt-BR': '📜 REGISTRO DE COMBATE DA TORRE', es: '📜 REGISTRO DE COMBATE DE LA TORRE' },
    'Climb all 50 floors with carry-over LP. Every 5th floor awards Soul Crystals, Shadow Essence & a Sanctuary Blessing!': {
      'pt-BR': 'Suba todos os 50 andares com LP acumulado. A cada 5 andares ganhe Cristais da Alma, Essência das Sombras e uma Bênção do Santuário!',
      es: 'Asciende los 50 pisos con LP acumulado. ¡Cada 5 pisos otorga Cristales del Alma, Esencia de las Sombras y una Bendición del Santuario!',
    },
    '🗺️ 50-FLOOR ASCENT MAP': { 'pt-BR': '🗺️ MAPA DE ASCENSÃO (50 ANDARES)', es: '🗺️ MAPA DE ASCENSO (50 PISOS)' },
    'Boss every 5F': { 'pt-BR': 'Chefe a cada 5F', es: 'Jefe cada 5F' },
    '🏛️ SANCTUARY + SC REWARD': { 'pt-BR': '🏛️ SANTUÁRIO + RECOMPENSA SC', es: '🏛️ SANTUARIO + RECOMPENSA SC' },
    'Standard Floor': { 'pt-BR': 'Andar Padrão', es: 'Piso Estándar' },
    '👑 Boss & Sanctuary': { 'pt-BR': '👑 Chefe e Santuário', es: '👑 Jefe y Santuario' },
    'Guardian Floor': { 'pt-BR': 'Andar de Guardião', es: 'Piso de Guardián' },
    '⚔️ NOW': { 'pt-BR': '⚔️ ATUAL', es: '⚔️ ACTUAL' },

    // Weekly Shadow Boss Raid tab
    'Loading Weekly Shadow Boss Raid...': { 'pt-BR': 'Carregando Raid Semanal do Chefe das Sombras...', es: 'Cargando Asalto Semanal del Jefe Sombrío...' },
    'WEEKLY WORLD BOSS • 8-TURN MAXIMUM DAMAGE ASSAULT': {
      'pt-BR': 'CHEFE MUNDIAL SEMANAL • ATAQUE DE DANO MÁXIMO EM 8 TURNOS',
      es: 'JEFE MUNDIAL SEMANAL • ASALTO DE DAÑO MÁXIMO EN 8 TURNOS',
    },
    'DAILY KEYS': { 'pt-BR': 'CHAVES DIÁRIAS', es: 'LLAVES DIARIAS' },
    'YOUR DAMAGE': { 'pt-BR': 'SEU DANO', es: 'TU DAÑO' },
    'BOSS STATE': { 'pt-BR': 'ESTADO DO CHEFE', es: 'ESTADO DEL JEFE' },
    '🔥 ENRAGED': { 'pt-BR': '🔥 ENFURECIDO', es: '🔥 ENFURECIDO' },
    '👹 RAID ASSAULT COMMAND': { 'pt-BR': '👹 COMANDO DE ATAQUE DA RAID', es: '👹 COMANDO DE ASALTO' },
    '👹 ATTACK RAID BOSS (1 Key)': { 'pt-BR': '👹 ATACAR CHEFE DA RAID (1 Chave)', es: '👹 ATACAR JEFE DE ASALTO (1 Llave)' },
    'How Shadow Boss Raid Works:': { 'pt-BR': 'Como Funciona a Raid do Chefe das Sombras:', es: 'Cómo Funciona el Asalto al Jefe Sombrío:' },
    '📜 ASSAULT LOG': { 'pt-BR': '📜 REGISTRO DO ATAQUE', es: '📜 REGISTRO DE ASALTO' },
    'Ready to challenge the Weekly Shadow Boss. Click ATTACK RAID BOSS to spend 1 Raid Key!': {
      'pt-BR': 'Pronto para desafiar o Chefe Semanal das Sombras. Clique em ATACAR CHEFE DA RAID para usar 1 Chave!',
      es: 'Listo para desafiar al Jefe Semanal Sombrío. ¡Haz clic en ATACAR JEFE DE ASALTO para usar 1 Llave!',
    },
    '🏆 SERVER RAID DAMAGE LEADERBOARD': { 'pt-BR': '🏆 RANKING DE DANO DA RAID NO SERVIDOR', es: '🏆 CLASIFICACIÓN DE DAÑO DEL SERVIDOR' },
    'No raid damage recorded yet — be the first!': { 'pt-BR': 'Nenhum dano de raid registrado ainda — seja o primeiro!', es: 'Aún no hay daño registrado — ¡sé el primero!' },
    'Bronze Shadow Chest': { 'pt-BR': 'Baú das Sombras de Bronze', es: 'Cofre Sombrío de Bronce' },
    'Silver Shadow Chest': { 'pt-BR': 'Baú das Sombras de Prata', es: 'Cofre Sombrío de Plata' },
    'Millennium Boss Chest': { 'pt-BR': 'Baú de Chefe do Milênio', es: 'Cofre de Jefe del Milenio' },
    'OPENED': { 'pt-BR': 'ABERTO', es: 'ABIERTO' },
    'LOCKED': { 'pt-BR': 'BLOQUEADO', es: 'BLOQUEADO' },

    // Duel Puzzles tab
    'OFFICIAL TCG MECHANICS • 1-TURN LETHAL CHALLENGES': {
      'pt-BR': 'MECÂNICAS OFICIAIS DO TCG • DESAFIOS LETAIS EM 1 TURNO',
      es: 'MECÁNICAS OFICIALES DEL TCG • DESAFÍOS LETALES EN 1 TURNO',
    },
    '🧩 DUEL PUZZLES (MANUAL)': { 'pt-BR': '🧩 DESAFIOS DE DUELO (MANUAL)', es: '🧩 PUZLES DE DUELO (MANUAL)' },
    'Solve curated Season 1 lethal board states in a single turn using exact spell, trap, and monster effect sequencing. Earn one-time Soul Crystals & Card Dust!': {
      'pt-BR': 'Resolva tabuleiros letais da Temporada 1 em um único turno usando a sequência exata de magias, armadilhas e efeitos. Ganhe Cristais da Alma e Pó de Carta!',
      es: 'Resuelve tableros letales de la Temporada 1 en un solo turno usando la secuencia exacta de magias, trampas y monstruos. ¡Gana Cristales del Alma y Polvo de Carta!',
    },
    'PUZZLES SOLVED': { 'pt-BR': 'DESAFIOS RESOLVIDOS', es: 'PUZLES RESUELTOS' },
    'COMPLETION': { 'pt-BR': 'CONCLUSÃO', es: 'PROGRESO' },
    '✅ SOLVED': { 'pt-BR': '✅ RESOLVIDO', es: '✅ RESUELTO' },
    '🎮 Launch Puzzle': { 'pt-BR': '🎮 Iniciar Desafio', es: '🎮 Iniciar Puzle' },
    '🎮 Replay Puzzle': { 'pt-BR': '🎮 Jogar Novamente', es: '🎮 Rejugar Puzle' },

    // Booster Packs & Vault tab
    'Click to open a 5-card Booster Pack!': { 'pt-BR': 'Clique para abrir um Booster com 5 cartas!', es: '¡Haz clic para abrir un Sobre de 5 cartas!' },
    '🎁 MILLENNIUM BOOSTER CHAMBER': { 'pt-BR': '🎁 CÂMARA DE BOOSTERS DO MILÊNIO', es: '🎁 CÁMARA DE SOBRES DEL MILENIO' },
    'Season 1 • Duel Monsters Era': { 'pt-BR': 'Temporada 1 • Era Duel Monsters', es: 'Temporada 1 • Era Duel Monsters' },
    'ARCHETYPE FOCUS (OPTIONAL)': { 'pt-BR': 'FOCO DE ARQUÉTIPO (OPCIONAL)', es: 'ENFOQUE DE ARQUETIPO (OPCIONAL)' },
    'e.g. Blue-Eyes, Dark Magician, Toon': { 'pt-BR': 'ex.: Blue-Eyes, Dark Magician, Toon', es: 'ej.: Blue-Eyes, Dark Magician, Toon' },
    '📦 SEASON 1 — DUEL MONSTERS EDITIONS (SELECT PACK)': {
      'pt-BR': '📦 TEMPORADA 1 — EDIÇÕES DUEL MONSTERS (ESCOLHA O PACOTE)',
      es: '📦 TEMPORADA 1 — EDICIONES DUEL MONSTERS (ELIGE SOBRE)',
    },
    '🔒 UPCOMING CHRONOLOGICAL ERA ROADMAP': { 'pt-BR': '🔒 PRÓXIMAS ERAS CRONOLÓGICAS (ROADMAP)', es: '🔒 PRÓXIMAS ERAS CRONOLÓGICAS (HOJA DE RUTA)' },
    '🎒 DUELIST CARD VAULT': { 'pt-BR': '🎒 COFRE DE CARTAS DO DUELISTA', es: '🎒 BÓVEDA DE CARTAS DEL DUELISTA' },
    '🗂️ Manage Collection & Decks': { 'pt-BR': '🗂️ Gerenciar Coleção e Decks', es: '🗂️ Gestionar Colección y Mazos' },
    'Your vault is empty — tear open a Booster Pack above!': {
      'pt-BR': 'Seu cofre está vazio — abra um Booster acima!',
      es: 'Tu bóveda está vacía — ¡abre un Sobre arriba!',
    },
    '+25 Dust': { 'pt-BR': '+25 Pó', es: '+25 Polvo' },
    '🔮 Evolve': { 'pt-BR': '🔮 Evoluir', es: '🔮 Evolucionar' },
    '💹 Sell Market': { 'pt-BR': '💹 Vender no Mercado', es: '💹 Vender en Mercado' },

    // Deck Builder & Deck Manager
    '🏗️ DECK LOADOUTS': { 'pt-BR': '🏗️ SLOTS DE DECK', es: '🏗️ ESPACIOS DE MAZO' },
    'Loading collection...': { 'pt-BR': 'Carregando coleção...', es: 'Cargando colección...' },
    '🎁 Choose Original Starter Deck': { 'pt-BR': '🎁 Escolher Deck Inicial Original', es: '🎁 Elegir Mazo Inicial Original' },
    '🗂️ Open Collection & Deck Manager': { 'pt-BR': '🗂️ Abrir Gerenciador de Coleção e Decks', es: '🗂️ Abrir Gestor de Colección y Mazos' },
    'Empty — build a new deck': { 'pt-BR': 'Vazio — monte um novo deck', es: 'Vacío — arma un mazo nuevo' },
    'Build': { 'pt-BR': 'Montar', es: 'Crear' },
    'Edit': { 'pt-BR': 'Editar', es: 'Editar' },
    'Activate': { 'pt-BR': 'Ativar', es: 'Activar' },
    'ACTIVE': { 'pt-BR': 'ATIVO', es: 'ACTIVO' },
    'UNLOCKED': { 'pt-BR': 'DESBLOQUEADO', es: 'DESBLOQUEADO' },
    'Delete deck': { 'pt-BR': 'Excluir deck', es: 'Eliminar mazo' },
    'Deck deleted.': { 'pt-BR': 'Deck excluído.', es: 'Mazo eliminado.' },
    '🗂️ COLLECTION & DECK MANAGER': { 'pt-BR': '🗂️ GERENCIADOR DE COLEÇÃO E DECKS', es: '🗂️ GESTOR DE COLECCIÓN Y MAZOS' },
    'Deck slot': { 'pt-BR': 'Slot do deck', es: 'Espacio de mazo' },
    'Deck name': { 'pt-BR': 'Nome do deck', es: 'Nombre del mazo' },
    'Auto-duel strategy': { 'pt-BR': 'Estratégia do Auto-Duelo', es: 'Estrategia de Auto-Duelo' },
    'Balanced': { 'pt-BR': 'Equilibrado', es: 'Equilibrado' },
    'Aggressive (+10% ATK)': { 'pt-BR': 'Agressivo (+10% ATQ)', es: 'Agresivo (+10% ATQ)' },
    'Control (ATK/DEF avg)': { 'pt-BR': 'Controle (média ATQ/DEF)', es: 'Control (promedio ATQ/DEF)' },
    '● Unsaved changes': { 'pt-BR': '● Alterações não salvas', es: '● Cambios sin guardar' },
    '✨ Auto-Fill': { 'pt-BR': '✨ Autopreencher', es: '✨ Autocompletar' },
    '📋 Export': { 'pt-BR': '📋 Exportar', es: '📋 Exportar' },
    '🧹 Clear': { 'pt-BR': '🧹 Limpar', es: '🧹 Vaciar' },
    '💾 Save': { 'pt-BR': '💾 Salvar', es: '💾 Guardar' },
    '⚔️ Save & Activate': { 'pt-BR': '⚔️ Salvar e Ativar', es: '⚔️ Guardar y Activar' },
    '🎒 YOUR COLLECTION': { 'pt-BR': '🎒 SUA COLEÇÃO', es: '🎒 TU COLECCIÓN' },
    'Search name / archetype...': { 'pt-BR': 'Buscar nome / arquétipo...', es: 'Buscar nombre / arquetipo...' },
    'All': { 'pt-BR': 'Todas', es: 'Todas' },
    'Monsters': { 'pt-BR': 'Monstros', es: 'Monstruos' },
    'Spells': { 'pt-BR': 'Magias', es: 'Magias' },
    'Traps': { 'pt-BR': 'Armadilhas', es: 'Trampas' },
    'Any attribute': { 'pt-BR': 'Qualquer atributo', es: 'Cualquier atributo' },
    'Sort: Name': { 'pt-BR': 'Ordenar: Nome', es: 'Ordenar: Nombre' },
    'Sort: ATK': { 'pt-BR': 'Ordenar: ATQ', es: 'Ordenar: ATQ' },
    'Sort: Level': { 'pt-BR': 'Ordenar: Nível', es: 'Ordenar: Nivel' },
    'Sort: Copies owned': { 'pt-BR': 'Ordenar: Cópias', es: 'Ordenar: Copias' },
    'Show: All': { 'pt-BR': 'Mostrar: Todas', es: 'Mostrar: Todas' },
    'Not in this deck': { 'pt-BR': 'Fora deste deck', es: 'Fuera de este mazo' },
    'In this deck': { 'pt-BR': 'Neste deck', es: 'En este mazo' },
    'Click a collection card to add • Click a deck card to remove • Drag & drop between panels • Right-click or 🔍 to inspect': {
      'pt-BR': 'Clique numa carta da coleção para adicionar • Clique no deck para remover • Arraste entre os painéis • Botão direito ou 🔍 para inspecionar',
      es: 'Clic en una carta de la colección para añadir • Clic en el mazo para quitar • Arrastra entre paneles • Clic derecho o 🔍 para inspeccionar',
    },
    '✅ Deck is valid and ready for duels.': { 'pt-BR': '✅ Deck válido e pronto para duelos.', es: '✅ El mazo es válido y está listo para duelos.' },
    'Very few monsters — consider adding more.': { 'pt-BR': 'Poucos monstros — considere adicionar mais.', es: 'Muy pocos monstruos — considera añadir más.' },
    'Give your deck a name.': { 'pt-BR': 'Dê um nome ao seu deck.', es: 'Ponle un nombre a tu mazo.' },
    'Main Deck already has 40+ cards.': { 'pt-BR': 'O Deck Principal já tem 40+ cartas.', es: 'El Mazo Principal ya tiene 40+ cartas.' },
    'No more eligible cards in your collection — open more Booster Packs!': {
      'pt-BR': 'Sem mais cartas elegíveis na coleção — abra mais Boosters!',
      es: 'No hay más cartas elegibles en tu colección — ¡abre más Sobres!',
    },
    'Deck list copied to clipboard!': { 'pt-BR': 'Lista do deck copiada!', es: '¡Lista del mazo copiada!' },
    'Your collection is empty — open Booster Packs or claim your Starter Deck first!': {
      'pt-BR': 'Sua coleção está vazia — abra Boosters ou resgate seu Deck Inicial primeiro!',
      es: 'Tu colección está vacía — ¡abre Sobres o reclama tu Mazo Inicial primero!',
    },
    'No cards match these filters.': { 'pt-BR': 'Nenhuma carta corresponde aos filtros.', es: 'Ninguna carta coincide con estos filtros.' },
    'Click or drag cards from your collection to build your Main Deck (40–60 cards).': {
      'pt-BR': 'Clique ou arraste cartas da sua coleção para montar seu Deck Principal (40–60 cartas).',
      es: 'Haz clic o arrastra cartas de tu colección para armar tu Mazo Principal (40–60 cartas).',
    },
    'Fusion / Synchro / Xyz / Link monsters go here (max 15).': {
      'pt-BR': 'Monstros Fusão / Sincro / Xyz / Link ficam aqui (máx. 15).',
      es: 'Los monstruos Fusión / Sincro / Xyz / Enlace van aquí (máx. 15).',
    },
    'Optional Side Deck (max 15). Shift+Click a card to add it here.': {
      'pt-BR': 'Deck Adicional opcional (máx. 15). Shift+Clique em uma carta para adicioná-la aqui.',
      es: 'Mazo Adicional opcional (máx. 15). Shift+Clic en una carta para añadirla aquí.',
    },

    // Starter Deck Modal
    'ORIGINAL RETAIL TCG STARTER DECKS • 40 OFFICIAL CARDS': {
      'pt-BR': 'DECKS INICIAIS ORIGINAIS DO TCG • 40 CARTAS OFICIAIS',
      es: 'MAZOS INICIALES ORIGINALES DEL TCG • 40 CARTAS OFICIALES',
    },
    '🎁 CHOOSE YOUR STARTER DECK': { 'pt-BR': '🎁 ESCOLHA SEU DECK INICIAL', es: '🎁 ELIGE TU MAZO INICIAL' },
    'Select one of the 4 iconic 2002–2003 Yu-Gi-Oh! retail Starter Decks. All 40 cards are added to your Vault and equipped to Deck Slot 1!': {
      'pt-BR': 'Escolha um dos 4 Decks Iniciais clássicos de Yu-Gi-Oh! (2002–2003). Todas as 40 cartas vão para o seu Cofre e são equipadas no Slot 1!',
      es: 'Elige uno de los 4 Mazos Iniciales clásicos de Yu-Gi-Oh! (2002–2003). ¡Las 40 cartas se añaden a tu Bóveda y se equipan en el Espacio 1!',
    },
    'You have already claimed your free Starter Deck. Here are the 4 classic retail Starter Deck sets for reference:': {
      'pt-BR': 'Você já resgatou seu Deck Inicial grátis. Veja abaixo os 4 Decks Iniciais clássicos para referência:',
      es: 'Ya reclamaste tu Mazo Inicial gratis. Aquí tienes los 4 Mazos Iniciales clásicos como referencia:',
    },
    '✓ STARTER ALREADY CLAIMED': { 'pt-BR': '✓ DECK INICIAL JÁ RESGATADO', es: '✓ MAZO INICIAL YA RECLAMADO' },
    'Claiming 40 Cards...': { 'pt-BR': 'Resgatando 40 Cartas...', es: 'Reclamando 40 Cartas...' },

    // Card Codex tab
    '🃏 OFFICIAL CARD CODEX': { 'pt-BR': '🃏 CÓDICE OFICIAL DE CARTAS', es: '🃏 CÓDICE OFICIAL DE CARTAS' },
    'All Editions': { 'pt-BR': 'Todas as Edições', es: 'Todas las Ediciones' },
    'Search archetype...': { 'pt-BR': 'Buscar arquétipo...', es: 'Buscar arquetipo...' },
    'All Attributes': { 'pt-BR': 'Todos os Atributos', es: 'Todos los Atributos' },
    'Search': { 'pt-BR': 'Buscar', es: 'Buscar' },
    '◀ Prev': { 'pt-BR': '◀ Anterior', es: '◀ Anterior' },
    'Next ▶': { 'pt-BR': 'Próxima ▶', es: 'Siguiente ▶' },
    'Craft (100 Dust)': { 'pt-BR': 'Forjar (100 Pó)', es: 'Crear (100 Polvo)' },

    // Ranked & Casual PvP tab
    'RANKED LADDER & CASUAL MATCH • ZERO PAY-TO-WIN • NO AUTO-DUEL SWITCH': {
      'pt-BR': 'RANKING COMPETITIVO E PARTIDA CASUAL • ZERO PAY-TO-WIN • SEM AUTO-DUELO',
      es: 'CLASIFICATORIA Y PARTIDA CASUAL • CERO PAY-TO-WIN • SIN AUTO-DUELO',
    },
    'RANKED PVP ARENA': { 'pt-BR': 'ARENA PVP RANQUEADA', es: 'ARENA PVP CLASIFICATORIA' },
    'Loading rank...': { 'pt-BR': 'Carregando ranking...', es: 'Cargando rango...' },
    'RANK POINTS': { 'pt-BR': 'PONTOS DE RANK', es: 'PUNTOS DE RANGO' },
    'WIN STREAK': { 'pt-BR': 'SEQUÊNCIA', es: 'RACHA' },
    'WIN RATE': { 'pt-BR': 'TAXA DE VITÓRIA', es: 'VICTORIAS %' },
    'PEAK TIER': { 'pt-BR': 'MAIOR ELO', es: 'RANGO MÁXIMO' },
    'Next Tier Promotion Progress': { 'pt-BR': 'Progresso para Promoção de Elo', es: 'Progreso para Promoción de Rango' },
    '👑 RANKED MATCH': { 'pt-BR': '👑 PARTIDA RANQUEADA', es: '👑 PARTIDA CLASIFICATORIA' },
    'COMPETITIVE LADDER': { 'pt-BR': 'RANKING COMPETITIVO', es: 'LIGA COMPETITIVA' },
    '👑 PLAY RANKED MATCH': { 'pt-BR': '👑 JOGAR RANQUEADA', es: '👑 JUGAR CLASIFICATORIA' },
    '🎲 CASUAL MATCH': { 'pt-BR': '🎲 PARTIDA CASUAL', es: '🎲 PARTIDA CASUAL' },
    'ZERO RP RISK': { 'pt-BR': 'SEM RISCO DE RP', es: 'SIN RIESGO DE RP' },
    '🎲 PLAY CASUAL MATCH': { 'pt-BR': '🎲 JOGAR CASUAL', es: '🎲 JUGAR CASUAL' },
    'Win: +30 RP • +300 DP': { 'pt-BR': 'Vitória: +30 RP • +300 DP', es: 'Victoria: +30 RP • +300 DP' },
    'Loss: -15 RP • +75 DP': { 'pt-BR': 'Derrota: -15 RP • +75 DP', es: 'Derrota: -15 RP • +75 DP' },
    'Win: +150 DP • +50 XP': { 'pt-BR': 'Vitória: +150 DP • +50 XP', es: 'Victoria: +150 DP • +50 XP' },
    'Loss: +60 DP • +20 XP': { 'pt-BR': 'Derrota: +60 DP • +20 XP', es: 'Derrota: +60 DP • +20 XP' },
    '📜 LIVE MATCH PLAY-BY-PLAY': { 'pt-BR': '📜 LANCE A LANCE DA PARTIDA', es: '📜 JUGADA A JUGADA EN VIVO' },
    'Select Ranked Match or Casual Match above to duel!': {
      'pt-BR': 'Selecione Partida Ranqueada ou Casual acima para duelar!',
      es: '¡Elige Partida Clasificatoria o Casual arriba para duelar!',
    },
    '🕘 RECENT PVP MATCH HISTORY': { 'pt-BR': '🕘 HISTÓRICO RECENTE DE PVP', es: '🕘 HISTORIAL RECIENTE DE PVP' },
    '👑 KING OF GAMES LEADERBOARD': { 'pt-BR': '👑 RANKING REI DOS JOGOS', es: '👑 CLASIFICACIÓN REY DE LOS JUEGOS' },
    'No ranked duelists yet.': { 'pt-BR': 'Nenhum duelista ranqueado ainda.', es: 'Aún no hay duelistas clasificados.' },
    'LIVE WEBSOCKET MATCHMAKING': { 'pt-BR': 'BUSCA DE PARTIDA AO VIVO', es: 'EMPAREJAMIENTO EN VIVO' },
    '👑 RANKED PvP MATCHMAKING': { 'pt-BR': '👑 BUSCANDO PARTIDA RANQUEADA', es: '👑 BUSCANDO PARTIDA CLASIFICATORIA' },
    '🎲 CASUAL MATCHMAKING': { 'pt-BR': '🎲 BUSCANDO PARTIDA CASUAL', es: '🎲 BUSCANDO PARTIDA CASUAL' },
    'Searching for Live Opponent...': { 'pt-BR': 'Procurando Oponente ao Vivo...', es: 'Buscando Oponente en Vivo...' },
    'Connecting to Live Duel Server...': { 'pt-BR': 'Conectando ao Servidor de Duelos...', es: 'Conectando al Servidor de Duelos...' },
    '⚡ Battle Tactical AI Now': { 'pt-BR': '⚡ Enfrentar IA Tática Agora', es: '⚡ Enfrentar IA Táctica Ahora' },
    '✕ Cancel Queue': { 'pt-BR': '✕ Cancelar Fila', es: '✕ Cancelar Cola' },
    'Matchmaking cancelled.': { 'pt-BR': 'Busca de partida cancelada.', es: 'Emparejamiento cancelado.' },
    'Live PvP connection closed.': { 'pt-BR': 'Conexão do PvP ao vivo encerrada.', es: 'Conexión de PvP en vivo cerrada.' },
    'Live PvP WebSocket connection failed.': { 'pt-BR': 'Falha na conexão WebSocket do PvP.', es: 'Error de conexión WebSocket en PvP.' },

    // Guilds tab
    '🏰 MY GUILD': { 'pt-BR': '🏰 MINHA GUILDA', es: '🏰 MI GREMIO' },
    'Not in a guild yet.': { 'pt-BR': 'Ainda não faz parte de uma guilda.', es: 'Aún no perteneces a un gremio.' },
    '⚔️ Fight Guild War': { 'pt-BR': '⚔️ Guerra de Guilda', es: '⚔️ Guerra de Gremios' },
    'Donate 50 DP': { 'pt-BR': 'Doar 50 DP', es: 'Donar 50 DP' },
    '🚪 Leave Guild': { 'pt-BR': '🚪 Sair da Guilda', es: '🚪 Salir del Gremio' },
    'FOUND A NEW GUILD': { 'pt-BR': 'FUNDAR UMA NOVA GUILDA', es: 'FUNDAR UN NUEVO GREMIO' },
    'Guild Name': { 'pt-BR': 'Nome da Guilda', es: 'Nombre del Gremio' },
    'Create': { 'pt-BR': 'Criar', es: 'Crear' },
    '🌐 TOP GUILDS': { 'pt-BR': '🌐 MELHORES GUILDAS', es: '🌐 MEJORES GREMIOS' },
    '💬 GUILD HALL CHAT': { 'pt-BR': '💬 CHAT DO SALÃO DA GUILDA', es: '💬 CHAT DEL SALÓN DEL GREMIO' },
    'Join or create a guild to chat with your members.': {
      'pt-BR': 'Entre ou crie uma guilda para conversar com seus membros.',
      es: 'Únete o crea un gremio para chatear con tus miembros.',
    },
    'Type a message to your guild...': { 'pt-BR': 'Digite uma mensagem para sua guilda...', es: 'Escribe un mensaje para tu gremio...' },
    'Send': { 'pt-BR': 'Enviar', es: 'Enviar' },
    'Join': { 'pt-BR': 'Entrar', es: 'Unirse' },
    'Left guild.': { 'pt-BR': 'Você saiu da guilda.', es: 'Saliste del gremio.' },
    'Donated 50 DP!': { 'pt-BR': '50 DP doados!', es: '¡50 DP donados!' },
    'Leave Guild': { 'pt-BR': 'Sair da Guilda', es: 'Salir del Gremio' },

    // Player Marketplace & Direct Trade tab
    '💹 PLAYER MARKETPLACE': { 'pt-BR': '💹 MERCADO DE JOGADORES', es: '💹 MERCADO DE JUGADORES' },
    'All Currencies': { 'pt-BR': 'Todas as Moedas', es: 'Todas las Monedas' },
    'CP (Dust)': { 'pt-BR': 'CP (Pó)', es: 'CP (Polvo)' },
    'Search card name...': { 'pt-BR': 'Buscar nome da carta...', es: 'Buscar nombre de carta...' },
    'Buyout': { 'pt-BR': 'Compra Direta', es: 'Compra Directa' },
    'Auction': { 'pt-BR': 'Leilão', es: 'Subasta' },
    'BUYOUT': { 'pt-BR': 'COMPRA DIRETA', es: 'COMPRA DIRECTA' },
    'AUCTION': { 'pt-BR': 'LEILÃO', es: 'SUBASTA' },
    '⭐ Watchlist': { 'pt-BR': '⭐ Favoritos', es: '⭐ Favoritos' },
    'Select card from Vault...': { 'pt-BR': 'Escolha uma carta do Cofre...', es: 'Elige una carta de tu Bóveda...' },
    'Select tradeable card from Vault...': { 'pt-BR': 'Escolha uma carta negociável do Cofre...', es: 'Elige una carta intercambiable de tu Bóveda...' },
    'No tradeable cards in Vault': { 'pt-BR': 'Sem cartas negociáveis no Cofre', es: 'Sin cartas intercambiables en tu Bóveda' },
    'Price': { 'pt-BR': 'Preço', es: 'Precio' },
    'List Card': { 'pt-BR': 'Anunciar Carta', es: 'Publicar Carta' },
    '2% listing fee • 5% sale tax • Level 25+ to sell (Level 40+ for Auctions)': {
      'pt-BR': 'Taxa de anúncio 2% • Imposto de venda 5% • Nível 25+ para vender (Nível 40+ para Leilões)',
      es: 'Comisión de publicación 2% • Impuesto de venta 5% • Nivel 25+ para vender (Nivel 40+ para Subastas)',
    },
    'Trade Cards, DP, SC, CP & ESS directly • 50 DP/card + 5% currency tax fee on completion': {
      'pt-BR': 'Negocie Cartas, DP, SC, CP e ESS diretamente • Taxa de 50 DP/carta + 5% sobre moedas ao concluir',
      es: 'Negocia Cartas, DP, SC, CP y ESS directamente • Comisión de 50 DP/carta + 5% sobre monedas al completar',
    },
    'Loading listings...': { 'pt-BR': 'Carregando anúncios...', es: 'Cargando anuncios...' },
    'No active listings match your filter.': {
      'pt-BR': 'Nenhum anúncio ativo corresponde ao filtro.',
      es: 'No hay anuncios activos que coincidan con tu filtro.',
    },
    'Your watchlist is empty — star any market listing to track it.': {
      'pt-BR': 'Sua lista de favoritos está vazia — marque ★ em qualquer anúncio para acompanhar.',
      es: 'Tu lista de favoritos está vacía — marca ★ en cualquier anuncio para seguirlo.',
    },
    'Buy': { 'pt-BR': 'Comprar', es: 'Comprar' },
    'Place Bid': { 'pt-BR': 'Dar Lance', es: 'Pujar' },
    'Cancel': { 'pt-BR': 'Cancelar', es: 'Cancelar' },
    'Confirm': { 'pt-BR': 'Confirmar', es: 'Confirmar' },
    'Listing cancelled & card returned.': { 'pt-BR': 'Anúncio cancelado e carta devolvida.', es: 'Anuncio cancelado y carta devuelta.' },
    '7-Day Price History': { 'pt-BR': 'Histórico de Preços (7 dias)', es: 'Historial de Precios (7 días)' },
    '7-DAY PLAYER MARKET': { 'pt-BR': 'MERCADO DE JOGADORES • ÚLTIMOS 7 DIAS', es: 'MERCADO DE JUGADORES • ÚLTIMOS 7 DÍAS' },
    'Loading 7-day sales history...': { 'pt-BR': 'Carregando histórico de vendas de 7 dias...', es: 'Cargando historial de ventas de 7 días...' },
    'No completed sales recorded in the last 7 days.': {
      'pt-BR': 'Nenhuma venda concluída nos últimos 7 dias.',
      es: 'No hay ventas completadas en los últimos 7 días.',
    },
    '🤝 DIRECT ESCROW TRADE': { 'pt-BR': '🤝 TROCA DIRETA COM CUSTÓDIA', es: '🤝 INTERCAMBIO DIRECTO CON CUSTODIA' },
    '📋 Copy My UUID': { 'pt-BR': '📋 Copiar Meu UUID', es: '📋 Copiar Mi UUID' },
    'Receiver Account UUID': { 'pt-BR': 'UUID da Conta Destinatária', es: 'UUID de Cuenta Receptora' },
    'Offer card (optional)...': { 'pt-BR': 'Oferecer carta (opcional)...', es: 'Ofrecer carta (opcional)...' },
    'Req. Card ID (optional)': { 'pt-BR': 'ID da Carta Pedida (opcional)', es: 'ID Carta Solicitada (opcional)' },
    'Offer Amt': { 'pt-BR': 'Qtd. Oferta', es: 'Cant. Oferta' },
    'Req. Amt': { 'pt-BR': 'Qtd. Pedida', es: 'Cant. Pedida' },
    'Offer DP': { 'pt-BR': 'Oferecer DP', es: 'Ofrecer DP' },
    'Offer SC': { 'pt-BR': 'Oferecer SC', es: 'Ofrecer SC' },
    'Offer CP': { 'pt-BR': 'Oferecer CP', es: 'Ofrecer CP' },
    'Offer ESS': { 'pt-BR': 'Oferecer ESS', es: 'Ofrecer ESS' },
    'Req. DP': { 'pt-BR': 'Pedir DP', es: 'Pedir DP' },
    'Req. SC': { 'pt-BR': 'Pedir SC', es: 'Pedir SC' },
    'Req. CP': { 'pt-BR': 'Pedir CP', es: 'Pedir CP' },
    'Req. ESS': { 'pt-BR': 'Pedir ESS', es: 'Pedir ESS' },
    'Send Offer': { 'pt-BR': 'Enviar Oferta', es: 'Enviar Oferta' },
    'No active or recent trades.': { 'pt-BR': 'Nenhuma troca ativa ou recente.', es: 'Sin intercambios activos o recientes.' },
    'Trade offer sent!': { 'pt-BR': 'Oferta de troca enviada!', es: '¡Oferta de intercambio enviada!' },
    'Trade confirmed!': { 'pt-BR': 'Troca confirmada!', es: '¡Intercambio confirmado!' },
    'Trade cancelled.': { 'pt-BR': 'Troca cancelada.', es: 'Intercambio cancelado.' },

    // Store, VIP & Duel Pass tab
    '👑 VIP CENTER': { 'pt-BR': '👑 CENTRO VIP', es: '👑 CENTRO VIP' },
    'Unlock up to 3.0x Idle Farm Speed, 72h Offline Cap, and +75% DP Bonus (1 SC = 1 VIP Pt • +25 Free Daily VIP Pts). VIP Auto-Farm is disabled for an upcoming VIP feature rework.': {
      'pt-BR': 'Desbloqueie até 3,0x de Velocidade no Farm Idle, 72h de Limite Offline e +75% de Bônus de DP (1 SC = 1 Pt VIP • +25 Pts VIP Diários Grátis). O Auto-Farm VIP está desativado para uma futura reformulação.',
      es: 'Desbloquea hasta 3.0x de Velocidad en Granja Idle, 72h de Límite Offline y +75% de Bono de DP (1 SC = 1 Pt VIP • +25 Pts VIP Diarios Gratis). El Auto-Farm VIP está desactivado por una futura mejora.',
    },
    '🎁 Daily +25 VIP Pts': { 'pt-BR': '🎁 Diário +25 Pts VIP', es: '🎁 Diario +25 Pts VIP' },
    '✓ Daily VIP Claimed': { 'pt-BR': '✓ VIP Diário Resgatado', es: '✓ VIP Diario Reclamado' },
    '⬆️ Upgrade +100 SC': { 'pt-BR': '⬆️ Subir +100 SC', es: '⬆️ Mejorar +100 SC' },
    '⬆️ Upgrade +250 SC': { 'pt-BR': '⬆️ Subir +250 SC', es: '⬆️ Mejorar +250 SC' },
    'Loading VIP status...': { 'pt-BR': 'Carregando status VIP...', es: 'Cargando estado VIP...' },
    '🔜 VIP Perk Rework Coming Soon': { 'pt-BR': '🔜 Novo Benefício VIP em Breve', es: '🔜 Nuevo Beneficio VIP Pronto' },
    '🔜 Exclusive VIP Perk (Coming Soon)': { 'pt-BR': '🔜 Benefício VIP Exclusivo (Em Breve)', es: '🔜 Beneficio VIP Exclusivo (Pronto)' },
    'Free Duelist Tier': { 'pt-BR': 'Nível Duelista Grátis', es: 'Nivel Duelista Gratis' },
    'MAX VIP TIER REACHED': { 'pt-BR': 'NÍVEL VIP MÁXIMO ATINGIDO', es: 'NIVEL VIP MÁXIMO ALCANZADO' },
    '💎 SOUL CRYSTAL SHOP': { 'pt-BR': '💎 LOJA DE CRISTAIS DA ALMA', es: '💎 TIENDA DE CRISTALES DEL ALMA' },
    '🎁 CLAIM DAILY +15 SOUL CRYSTALS': { 'pt-BR': '🎁 RESGATAR +15 CRISTAIS DA ALMA DIÁRIOS', es: '🎁 RECLAMAR +15 CRISTALES DIARIOS' },
    '🎫 SEASONAL DUEL PASS': { 'pt-BR': '🎫 PASSE DE DUELO DA TEMPORADA', es: '🎫 PASE DE DUELO DE TEMPORADA' },
    'Loading Duel Pass...': { 'pt-BR': 'Carregando Passe de Duelo...', es: 'Cargando Pase de Duelo...' },
    'Activate Gold Pass ($9.99 / +500 SC)': { 'pt-BR': 'Ativar Passe Ouro ($9.99 / +500 SC)', es: 'Activar Pase Oro ($9.99 / +500 SC)' },
    'Activate Shadow Pass ($19.99 / +1000 SC)': { 'pt-BR': 'Ativar Passe Sombras ($19.99 / +1000 SC)', es: 'Activar Pase Sombras ($19.99 / +1000 SC)' },
    '💳 SOUL CRYSTAL BUNDLES (STRIPE)': { 'pt-BR': '💳 PACOTES DE CRISTAIS DA ALMA (STRIPE)', es: '💳 PAQUETES DE CRISTALES DEL ALMA (STRIPE)' },
    'Gold Duel Pass Activated (+500 SC)!': { 'pt-BR': 'Passe de Duelo Ouro ativado (+500 SC)!', es: '¡Pase de Duelo Oro activado (+500 SC)!' },
    'Shadow Duel Pass Activated (+1000 SC)!': { 'pt-BR': 'Passe de Duelo Sombras ativado (+1000 SC)!', es: '¡Pase de Duelo Sombras activado (+1000 SC)!' },

    // Bottom Dock & Modals & Settings
    'No Active Deck': { 'pt-BR': 'Sem Deck Ativo', es: 'Sin Mazo Activo' },
    'PREFERENCES & LIVE CONTENT SCHEDULE': { 'pt-BR': 'PREFERÊNCIAS E AGENDA DE CONTEÚDO', es: 'PREFERENCIAS Y HORARIO DE CONTENIDO' },
    '⚙️ GAME SETTINGS & TIMERS': { 'pt-BR': '⚙️ CONFIGURAÇÕES E CRONÔMETROS', es: '⚙️ AJUSTES Y TEMPORIZADORES' },
    '🌐 INTERFACE LANGUAGE': { 'pt-BR': '🌐 IDIOMA DA INTERFACE', es: '🌐 IDIOMA DE LA INTERFAZ' },
    'Choose your preferred display language. Applied instantly without reloading.': {
      'pt-BR': 'Escolha o idioma de exibição preferido. Aplicado instantaneamente sem recarregar.',
      es: 'Elige tu idioma preferido. Se aplica al instante sin recargar.',
    },
    '🔔 FLOATING CONTENT NOTIFICATIONS': { 'pt-BR': '🔔 NOTIFICAÇÕES FLUTUANTES DE CONTEÚDO', es: '🔔 NOTIFICACIONES FLOTANTES DE CONTENIDO' },
    'Show floating ready alerts when game content timers finish or rewards are ready to claim.': {
      'pt-BR': 'Mostra alertas flutuantes quando os cronômetros terminam ou há recompensas prontas para resgate.',
      es: 'Muestra alertas flotantes cuando los temporizadores terminan o hay recompensas listas para reclamar.',
    },
    '🌾 Idle Farm Ready': { 'pt-BR': '🌾 Farm Idle Pronto', es: '🌾 Granja Idle Lista' },
    '📋 Daily Missions Ready': { 'pt-BR': '📋 Missões Diárias Prontas', es: '📋 Misiones Diarias Listas' },
    '👹 Shadow Boss Raid Keys': { 'pt-BR': '👹 Chaves da Raid das Sombras', es: '👹 Llaves de Asalto Sombrío' },
    '🗼 Millennium Tower Ready': { 'pt-BR': '🗼 Torre do Milênio Pronta', es: '🗼 Torre del Milenio Lista' },
    '🎁 Daily SC & VIP Check-In': { 'pt-BR': '🎁 Resgate Diário de SC e VIP', es: '🎁 Recompensa Diaria SC y VIP' },
    '🗺️ Campaign 2x Spotlight': { 'pt-BR': '🗺️ Destaque 2x da Campanha', es: '🗺️ Destacado 2x de Campaña' },
    '⏱️ LIVE CONTENT TIMERS': { 'pt-BR': '⏱️ CRONÔMETROS AO VIVO', es: '⏱️ TEMPORIZADORES EN VIVO' },
    '🔔 Test Alert': { 'pt-BR': '🔔 Testar Alerta', es: '🔔 Probar Alerta' },
    'Go →': { 'pt-BR': 'Ir →', es: 'Ir →' },
    'Dismiss': { 'pt-BR': 'Dispensar', es: 'Descartar' },
    'IDLE': { 'pt-BR': 'INATIVO', es: 'INACTIVO' },
    'FULL!': { 'pt-BR': 'CHEIO!', es: '¡LLENO!' },
    'READY': { 'pt-BR': 'PRONTO', es: 'LISTO' },
    'Deploy to a Story-Arc Zone to start earning': {
      'pt-BR': 'Envie para uma Zona da História para começar a ganhar',
      es: 'Despliégate en una Zona de Historia para empezar a ganar',
    },
    'Offline cap reached — collect rewards now!': {
      'pt-BR': 'Limite offline atingido — colete as recompensas agora!',
      es: '¡Límite offline alcanzado — recoge las recompensas ahora!',
    },
    'Daily +25 VIP Pts & Daily +15 SC check-in ready!': {
      'pt-BR': 'Check-in diário de +25 Pts VIP e +15 SC pronto!',
      es: '¡Recompensa diaria de +25 Pts VIP y +15 SC lista!',
    },
    '🔔 Floating content notifications enabled.': {
      'pt-BR': '🔔 Notificações flutuantes ativadas.',
      es: '🔔 Notificaciones flotantes activadas.',
    },
    '🔕 Floating content notifications disabled.': {
      'pt-BR': '🔕 Notificações flutuantes desativadas.',
      es: '🔕 Notificaciones flotantes desactivadas.',
    },
    'Content Ready Alert!': { 'pt-BR': 'Alerta de Conteúdo Pronto!', es: '¡Alerta de Contenido Listo!' },
    'You will receive alerts like this whenever content timers finish.': {
      'pt-BR': 'Você receberá alertas como este sempre que os cronômetros terminarem.',
      es: 'Recibirás alertas como esta cuando los temporizadores terminen.',
    },
    'Story-Arc Idle Farm': { 'pt-BR': 'Farm Idle da História', es: 'Granja Idle de Historia' },
    'Shop & Daily VIP': { 'pt-BR': 'Loja e VIP Diário', es: 'Tienda y VIP Diario' },
    'Campaign 2x Spotlight': { 'pt-BR': 'Destaque 2x da Campanha', es: 'Destacado 2x de Campaña' },

    // Confirm modal titles & actions
    'Confirm Action': { 'pt-BR': 'Confirmar Ação', es: 'Confirmar Acción' },
    'Disenchant Card': { 'pt-BR': 'Desencantar Carta', es: 'Desencantar Carta' },
    'Disenchant (+25 Dust)': { 'pt-BR': 'Desencantar (+25 Pó)', es: 'Desencantar (+25 Polvo)' },
    'Confirm Market Purchase': { 'pt-BR': 'Confirmar Compra no Mercado', es: 'Confirmar Compra en el Mercado' },
    'Cancel Listing': { 'pt-BR': 'Cancelar Anúncio', es: 'Cancelar Anuncio' },
    'Create Buyout Listing': { 'pt-BR': 'Criar Anúncio de Compra Direta', es: 'Crear Anuncio de Compra Directa' },
    'Create Auction Listing': { 'pt-BR': 'Criar Anúncio de Leilão', es: 'Crear Anuncio de Subasta' },
    'Confirm Escrow Trade': { 'pt-BR': 'Confirmar Troca com Custódia', es: 'Confirmar Intercambio' },
    'Confirm Trade': { 'pt-BR': 'Confirmar Troca', es: 'Confirmar Intercambio' },
    'Cancel Trade': { 'pt-BR': 'Cancelar Troca', es: 'Cancelar Intercambio' },
    'Send Direct Trade Offer': { 'pt-BR': 'Enviar Oferta de Troca Direta', es: 'Enviar Oferta de Intercambio Directo' },
    'Activate Gold Duel Pass': { 'pt-BR': 'Ativar Passe de Duelo Ouro', es: 'Activar Pase de Duelo Oro' },
    'Activate Gold Pass': { 'pt-BR': 'Ativar Passe Ouro', es: 'Activar Pase Oro' },
    'Activate Shadow Duel Pass': { 'pt-BR': 'Ativar Passe de Duelo Sombras', es: 'Activar Pase de Duelo Sombras' },
    'Activate Shadow Pass': { 'pt-BR': 'Ativar Passe Sombras', es: 'Activar Pase Sombras' },
    'Forfeit this Manual PvE duel?': { 'pt-BR': 'Desistir deste duelo PvE manual?', es: '¿Rendirse en este duelo PvE manual?' },
    'Forfeit this Live PvP match?': { 'pt-BR': 'Desistir desta partida PvP ao vivo?', es: '¿Rendirse en esta partida PvP en vivo?' },
    'You have unsaved deck changes. Close without saving?': {
      'pt-BR': 'Você tem alterações não salvas no deck. Fechar sem salvar?',
      es: 'Tienes cambios sin guardar en el mazo. ¿Cerrar sin guardar?',
    },
    'Discard unsaved changes and switch slot?': {
      'pt-BR': 'Descartar alterações não salvas e trocar de slot?',
      es: '¿Descartar cambios sin guardar y cambiar de espacio?',
    },
    'Remove every card from this deck?': { 'pt-BR': 'Remover todas as cartas deste deck?', es: '¿Quitar todas las cartas de este mazo?' },
    'Sign in first!': { 'pt-BR': 'Faça login primeiro!', es: '¡Inicia sesión primero!' },
    'No description available.': { 'pt-BR': 'Sem descrição disponível.', es: 'Sin descripción disponible.' },
    'Expiring': { 'pt-BR': 'Expirando', es: 'Expirando' },
    'Sandbox Mode': { 'pt-BR': 'Modo Sandbox', es: 'Modo Sandbox' },
    '✅ Verified': { 'pt-BR': '✅ Verificado', es: '✅ Verificado' },
    '❌ Required > $500/mo': { 'pt-BR': '❌ Obrigatório > $500/mês', es: '❌ Requerido > $500/mes' },
  };

  // Parameterized regex patterns: [RegExp, pt-BR replacement, es replacement]
  const PATTERNS = [
    [/^Deck:\s*(\d+)$/, 'Deck: $1', 'Mazo: $1'],
    [/^DECK\s+(\d+)$/, 'DECK $1', 'MAZO $1'],
    [/^GY:\s*(\d+)\s*\/\s*(\d+)$/, 'CEM: $1 / $2', 'CEM: $1 / $2'],
    [/^Traps:\s*(\d+)\/(\d+)$/, 'Armadilhas: $1/$2', 'Trampas: $1/$2'],
    [/^Page\s+(\d+)\s*\/\s*(\d+)\s*\((\d+)\s*cards\)$/, 'Página $1 / $2 ($3 cartas)', 'Página $1 / $2 ($3 cartas)'],
    [/^Page\s+(\d+)$/, 'Página $1', 'Página $1'],
    [/^FLOOR\s+(\d+)\s*\/\s*50$/, 'ANDAR $1 / 50', 'PISO $1 / 50'],
    [/^👑 BOSS FLOOR (\d+):\s*(.+)$/, '👑 ANDAR CHEFE $1: $2', '👑 PISO JEFE $1: $2'],
    [/^⚔️ FLOOR (\d+):\s*(.+)$/, '⚔️ ANDAR $1: $2', '⚔️ PISO $1: $2'],
    [/^(\d+)\s*\/\s*(\d+)\s*Stages$/, '$1 / $2 Fases', '$1 / $2 Fases'],
    [/^(\d+)\s*Stages$/, '$1 Fases', '$1 Fases'],
    [/^Wins:\s*(\d+)$/, 'Vitórias: $1', 'Victorias: $1'],
    [/^UR Pity:\s*(\d+\/\d+)$/, 'Pity UR: $1', 'Pity UR: $1'],
    [/^Slot (\d+)$/, 'Slot $1', 'Espacio $1'],
    [/^Slot (\d+):\s*(.+)$/, 'Slot $1: $2', 'Espacio $1: $2'],
    [/^Collection:\s*(\d+)\s*unique cards\s*•\s*(\d+)\s*total copies$/, 'Coleção: $1 cartas únicas • $2 cópias no total', 'Colección: $1 cartas únicas • $2 copias en total'],
    [/^(\d+)\s*card types? shown$/, '$1 tipos de carta exibidos', '$1 tipos de carta mostrados'],
    [/^Show (\d+) more…$/, 'Mostrar mais $1…', 'Mostrar $1 más…'],
    [/^🐉 (\d+) Monsters$/, '🐉 $1 Monstros', '🐉 $1 Monstruos'],
    [/^✨ (\d+) Spells$/, '✨ $1 Magias', '✨ $1 Magias'],
    [/^🟣 (\d+) Traps$/, '🟣 $1 Armadilhas', '🟣 $1 Trampas'],
    [/^Avg Lv (.+)$/, 'Nív. Méd. $1', 'Niv. Prom. $1'],
    [/^Avg ATK (.+)$/, 'ATQ Méd. $1', 'ATQ Prom. $1'],
    [/^🎴 OPEN ([A-Z0-9]+) PACK \((\d+) DP\)$/, '🎴 ABRIR PACOTE $1 ($2 DP)', '🎴 ABRIR SOBRE $1 ($2 DP)'],
    [/^💎 ([A-Z0-9]+) PREMIUM \((\d+) SC\)$/, '💎 $1 PREMIUM ($2 SC)', '💎 $1 PREMIUM ($2 SC)'],
    [/^💎 PREMIUM PULL \((\d+) SC\)$/, '💎 PACOTE PREMIUM ($1 SC)', '💎 SOBRE PREMIUM ($1 SC)'],
    [/^⚔️ CLAIM ([A-Z0-9]+) \(40 CARDS\)$/, '⚔️ RESGATAR $1 (40 CARTAS)', '⚔️ RECLAMAR $1 (40 CARTAS)'],
    [/^Listing fee:\s*(\d+)\s*DP \(2%\) • Net on sale:\s*(\d+)\s*DP \(after 5% tax\)$/, 'Taxa de anúncio: $1 DP (2%) • Líquido na venda: $2 DP (após 5% de imposto)', 'Comisión: $1 DP (2%) • Neto en venta: $2 DP (tras 5% impuesto)'],
    [/^(\d+)d (\d+)h left$/, '$1d $2h restantes', '$1d $2h restantes'],
    [/^(\d+)h (\d+)m left$/, '$1h $2m restantes', '$1h $2m restantes'],
    [/^READY \((\d+)\)$/, 'PRONTO ($1)', 'LISTO ($1)'],
    [/^(\d+)\/3 READY$/, '$1/3 PRONTAS', '$1/3 LISTAS'],
    [/^Rewards ready • Cap in (.+)$/, 'Recompensas prontas • Limite em $1', 'Recompensas listas • Límite en $1'],
    [/^Accruing • Ready in (.+) \(Cap:\s*(.+)\)$/, 'Acumulando • Pronto em $1 (Limite: $2)', 'Acumulando • Listo en $1 (Límite: $2)'],
    [/^(\d+) mission reward\(s\) ready to claim!$/, '$1 recompensa(s) de missão pronta(s) para resgate!', '¡$1 recompensa(s) de misión lista(s) para reclamar!'],
    [/^Resets in (.+)$/, 'Reinicia em $1', 'Se reinicia en $1'],
    [/^(\d+)\/3 Daily Raid Keys available$/, '$1/3 Chaves Diárias de Raid disponíveis', '$1/3 Llaves Diarias de Asalto disponibles'],
    [/^Keys refill in (.+)$/, 'Chaves recarregam em $1', 'Llaves se recargan en $1'],
    [/^Floor (\d+)\/50 ready \((\d+) LP\) • Reset in (.+)$/, 'Andar $1/50 pronto ($2 LP) • Reinício em $3', 'Piso $1/50 listo ($2 LP) • Reinicio en $3'],
    [/^📜 View Deck \((\d+)\)$/, '📜 Ver Deck ($1)', '📜 Ver Mazo ($1)'],
    [/^🔒 Requires (.+)$/, '🔒 Requer $1', '🔒 Requiere $1'],
    [/^🔒 Locked in Version 1\.0 — requires expansion\(s\):\s*(.+)$/, '🔒 Bloqueado na Versão 1.0 — requer expansão(ões): $1', '🔒 Bloqueado en la Versión 1.0 — requiere expansión(es): $1'],
    [/^Weekly reset in (.+)$/, 'Reinício semanal em $1', 'Reinicio semanal en $1'],
    [/^Next daily bonus in (.+)$/, 'Próximo bônus diário em $1', 'Próximo bono diario en $1'],
    [/^Next 2x Spotlight Guardian rotates in (.+)$/, 'Próximo Guardião Destaque 2x em $1', 'Próximo Guardián Destacado 2x en $1'],
    [/^(.+) is READY!$/, '$1 está PRONTO!', '¡$1 está LISTO!'],
    [/^⚡ ([\d.]+)x Farm Speed$/, '⚡ $1x Veloc. Farm', '⚡ $1x Veloc. Granja'],
    [/^⏳ (\d+)h Cap$/, '⏳ Limite $1h', '⏳ Límite $1h'],
    [/^Unlock \((\d+) SC\)$/, 'Desbloquear ($1 SC)', 'Desbloquear ($1 SC)'],
    [/^Spend (\d+) Soul Crystals for \+(\d+) VIP Points\?$/, 'Gastar $1 Cristais da Alma por +$2 Pontos VIP?', '¿Gastar $1 Cristales del Alma por +$2 Puntos VIP?'],
    [/^Buy \((\d+) DP\)$/, 'Comprar ($1 DP)', 'Comprar ($1 DP)'],
    [/^Buy (\$\d+\.\d{2})$/, 'Comprar $1', 'Comprar $1'],
    [/^Buy \((\$\d+\.\d{2})\)$/, 'Comprar ($1)', 'Comprar ($1)'],
    [/^Pay (\$\d+\.\d{2})$/, 'Pagar $1', 'Pagar $1'],
    [/^Withdraw (\$\d+\.\d{2})$/, 'Sacar $1', 'Retirar $1'],
    [/^Spend (\d+) SC$/, 'Gastar $1 SC', 'Gastar $1 SC'],
    [/^Purchase (.+)$/, 'Comprar $1', 'Comprar $1'],
    [/^Bid on (.+)$/, 'Dar Lance em $1', 'Pujar por $1'],
    [/^Bid Amount \(min (\d+) DP\)$/, 'Valor do Lance (mín. $1 DP)', 'Monto de Puja (mín. $1 DP)'],
    [/^Spend (\d+) Soul Crystals on (.+)\?$/, 'Gastar $1 Cristais da Alma em $2?', '¿Gastar $1 Cristales del Alma en $2?'],
    [/^Disenchant 1x (.+) for \+25 Card Dust\? This cannot be undone\.$/, 'Desencantar 1x $1 por +25 Pó de Carta? Isso não pode ser desfeito.', '¿Desencantar 1x $1 por +25 Polvo de Carta? Esto no se puede deshacer.'],
    [/^Spend 100 Card Dust to craft 1x (.+)\?$/, 'Gastar 100 Pó de Carta para forjar 1x $1?', '¿Gastar 100 Polvo de Carta para crear 1x $1?'],
    [/^Searching for Live ([A-Z]+) Opponent \((\d+) in queue\)\.\.\.$/, 'Procurando Oponente $1 ao Vivo ($2 na fila)...', 'Buscando Oponente $1 en Vivo ($2 en cola)...'],
    [/^Tactical AI Opponent fallback in$/, 'IA Tática de reserva em', 'IA Táctica de respaldo en'],
    [/^Casual:\s*(\d+)W \/ (\d+)L$/, 'Casual: $1V / $2D', 'Casual: $1V / $2D'],
    [/^🔥 (\d+) \(Best (\d+)\)$/, '🔥 $1 (Melhor $2)', '🔥 $1 (Mejor $2)'],
    [/^Main Deck needs at least 40 cards \((\d+)\/40\)\.$/, 'O Deck Principal precisa de pelo menos 40 cartas ($1/40).', 'El Mazo Principal necesita al menos 40 cartas ($1/40).'],
    [/^Main Deck can have at most 60 cards \((\d+)\/60\)\.$/, 'O Deck Principal pode ter no máximo 60 cartas ($1/60).', 'El Mazo Principal puede tener máximo 60 cartas ($1/60).'],
    [/^Extra Deck max is 15 \((\d+)\)\.$/, 'O limite do Deck Extra é 15 ($1).', 'El máximo del Mazo Extra es 15 ($1).'],
    [/^Side Deck max is 15 \((\d+)\)\.$/, 'O limite do Deck Adicional é 15 ($1).', 'El máximo del Mazo Adicional es 15 ($1).'],
    [/^Main (\d+) (.+)$/, 'Principal $1 $2', 'Principal $1 $2'],
    [/^Progress to VIP (\d+):$/, 'Progresso para VIP $1:', 'Progreso hacia VIP $1:'],
    [/^Cumulative Damage Progress:$/, 'Progresso de Dano Acumulado:', 'Progreso de Daño Acumulado:'],
    [/^Passive Skill:$/, 'Habilidade Passiva:', 'Habilidad Pasiva:'],
    [/^Active Floor Modifier:$/, 'Modificador de Andar Ativo:', 'Modificador de Piso Activo:'],
    [/^Tax Fee:\s*(.+)$/, 'Taxa: $1', 'Comisión: $1'],
    [/^🌾 COLLECT \(\+(.+) DP\)$/, '🌾 COLETAR (+$1 DP)', '🌾 RECOGER (+$1 DP)'],
    [/^⏳ Accruing\.\.\. \((\d+)s\)$/, '⏳ Acumulando... ($1s)', '⏳ Acumulando... ($1s)'],
    [/^🌾 DEPLOY TO A ZONE FIRST$/, '🌾 ENVIE PARA UMA ZONA PRIMEIRO', '🌾 DESPLIEGA EN UNA ZONA PRIMERO'],
    [/^🌾 COLLECT REWARDS$/, '🌾 COLETAR RECOMPENSAS', '🌾 RECOGER RECOMPENSAS'],
    [/^⏳ Gathering \((\d+)s\)\.\.\.$/, '⏳ Coletando ($1s)...', '⏳ Recolectando ($1s)...'],
    [/^⏳ Collecting\.\.\.$/, '⏳ Coletando...', '⏳ Recogiendo...'],
    [/^DUELIST KINGDOM SAGA • AFK EXPEDITION MODE$/, 'SAGA REINO DOS DUELISTAS • MODO EXPEDIÇÃO AFK', 'SAGA REINO DE LOS DUELISTAS • MODO EXPEDICIÓN AFK'],
    [/^🏰 DUELIST KINGDOM EXPEDITION$/, '🏰 EXPEDIÇÃO: REINO DOS DUELISTAS', '🏰 EXPEDICIÓN: REINO DE LOS DUELISTAS'],
    [/^🗺️ DUELIST KINGDOM SAGA — EXPEDITION ACTS \(I–V\)$/, '🗺️ SAGA REINO DOS DUELISTAS — ATOS DE EXPEDIÇÃO (I–V)', '🗺️ SAGA REINO DE LOS DUELISTAS — ACTOS DE EXPEDICIÓN (I–V)'],
    [/^Explore Pegasus's island from the S\.S\. Duelist voyage to the Castle Sanctum\. Switching regions automatically collects your accrued loot!$/, 'Explore a ilha de Pegasus da viagem no S.S. Duelist até o Santuário do Castelo. Trocar de região coleta automaticamente seus ganhos acumulados!', '¡Explora la isla de Pegasus desde el viaje en el S.S. Duelist hasta el Santuario del Castillo. Cambiar de región recoge automáticamente tu botín acumulado!'],
    [/^No active Expedition — deploy to a Duelist Kingdom Act below to earn DP, Card Dust, Shadow Essence, XP & Cards while offline\.$/, 'Nenhuma Expedição ativa — envie para um Ato do Reino dos Duelistas abaixo para ganhar DP, Pó de Carta, Essência Sombria, XP e Cartas offline.', 'Ninguna Expedición activa — despliega en un Acto del Reino de los Duelistas abajo para ganar DP, Polvo de Carta, Esencia Sombría, XP y Cartas sin conexión.'],
    [/^🔄 SWITCH AREA$/, '🔄 TROCAR ÁREA', '🔄 CAMBIAR ÁREA'],
    [/^AFK EXPEDITION COMMAND • PASSIVE OFFLINE PROGRESSION$/, 'COMANDO DE EXPEDIÇÃO AFK • PROGRESSÃO OFFLINE PASSIVA', 'COMANDO DE EXPEDICIÓN AFK • PROGRESIÓN OFFLINE PASIVA'],
    [/^🔥 WEEKLY 2x SPOTLIGHT \(\+50% DP & 2x DROPS\)$/, '🔥 DESTAQUE SEMANAL 2x (+50% DP E 2x DROPS)', '🔥 DESTACADO SEMANAL 2x (+50% DP Y 2x DROPS)'],
    [/^⏹ Recall$/, '⏹ Recolher', '⏹ Retirar'],
    [/^🎁 LAST COLLECTED HAUL$/, '🎁 ÚLTIMA COLETA REALIZADA', '🎁 ÚLTIMO BOTÍN RECOGIDO'],
    [/^🗺️ STORY-ARC FARM ZONES & SUB-ZONES$/, '🗺️ ZONAS E SUBZONAS DE FARM DA HISTÓRIA', '🗺️ ZONAS Y SUBZONAS DE GRANJA DE HISTORIA'],
    [/^🔥 Weekly Spotlight: \+50% DP & 2x Card Drops$/, '🔥 Destaque Semanal: +50% DP e 2x Drops de Cartas', '🔥 Destacado Semanal: +50% DP y 2x Drops de Cartas'],
    [/^✅ FARMING HERE$/, '✅ FARMANDO AQUI', '✅ FARMEANDO AQUÍ'],
    [/^🔄 SWITCH SUB-ZONE$/, '🔄 TROCAR SUBZONA', '🔄 CAMBIAR SUBZONA'],
    [/^🚀 DEPLOY$/, '🚀 ENVIAR', '🚀 DESPLEGAR'],
    [/^Recall AFK Expedition$/, 'Recolher Expedição AFK', 'Retirar Expedición AFK'],
    [/^Recall Expedition$/, 'Recolher Expedição', 'Retirar Expedición'],
    [/^DUEL POINTS$/, 'PONTOS DE DUELO', 'PUNTOS DE DUELO'],
    [/^CARD DUST$/, 'PÓ DE CARTA', 'POLVO DE CARTA'],
    [/^SHADOW ESSENCE$/, 'ESSÊNCIA SOMBRIA', 'ESENCIA SOMBRÍA'],
    [/^DUELIST XP$/, 'XP DE DUELISTA', 'XP DE DUELISTA'],
    [/^CARD DROPS$/, 'DROPS DE CARTAS', 'DROPS DE CARTAS'],
    [/^Pending:$/, 'Pendente:', 'Pendiente:'],
    [/^Monthly:$/, 'Mensal:', 'Mensual:'],
    [/^Offered:$/, 'Oferecido:', 'Ofrecido:'],
    [/^Requested:$/, 'Pedido:', 'Solicitado:'],
    [/^Duelist:$/, 'Duelista:', 'Duelista:'],
    [/^Ace:$/, 'Ás:', 'As:'],
    [/^Season (\d+)$/, 'Temporada $1', 'Temporada $1'],
    [/^Active Tier:$/, 'Nível Ativo:', 'Nivel Activo:'],
    [/^Level (\d+)$/, 'Nível $1', 'Nivel $1'],
    [/^Trade ([a-f0-9-]+)$/, 'Troca $1', 'Intercambio $1'],
    [/^with$/, 'com', 'con'],
    [/^Tax:\s*(\d+)\s*DP$/, 'Imposto: $1 DP', 'Impuesto: $1 DP'],
    [/^Cards$/, 'Cartas', 'Cartas'],
    [/^Quests:$/, 'Missões:', 'Misiones:'],
    [/^🟢 YOUR TURN — Play cards or Attack!$/, '🟢 SEU TURNO — Jogue cartas ou Ataque!', '🟢 TU TURNO — ¡Juega cartas o Ataca!'],
    [/^🔴 (.+)'S TURN — Waiting\.\.\.$/, '🔴 TURNO DE $1 — Aguardando...', '🔴 TURNO DE $1 — Esperando...'],
    [/^👑 LIVE RANKED PvP$/, '👑 PvP RANQUEADO AO VIVO', '👑 PvP CLASIFICATORIO EN VIVO'],
    [/^🎲 LIVE CASUAL PvP$/, '🎲 PvP CASUAL AO VIVO', '🎲 PvP CASUAL EN VIVO'],
    [/^Turn (\d+)$/, 'Turno $1', 'Turno $1'],
    [/^🔒 Req\. Lv\. (\d+)$/, '🔒 Req. Nv. $1', '🔒 Req. Nv. $1'],
    [/^✅ Lv\.(\d+)\+$/, '✅ Nv.$1+', '✅ Nv.$1+'],
    [/^🔒 Lv\.(\d+)\+$/, '🔒 Nv.$1+', '🔒 Nv.$1+'],
    [/^🔒 Requires Duelist Level (\d+) \(Your Level: (\d+)\)$/, '🔒 Requer Nível de Duelista $1 (Seu Nível: $2)', '🔒 Requiere Nivel de Duelista $1 (Tu Nivel: $2)'],
    [/^🔒 Requires Duelist Level (\d+) to challenge (.+) \(current: Lv\.(\d+)\)$/, '🔒 Requer Nível de Duelista $1 para desafiar $2 (atual: Nv.$3)', '🔒 Requiere Nivel de Duelista $1 para desafiar a $2 (actual: Nv.$3)'],
    [/^🔒 Requires (.+)$/, '🔒 Requer $1', '🔒 Requiere $1'],
    [/^🔒 Locked in Version 1\.0 — requires expansion\(s\): (.+)$/, '🔒 Bloqueado na Versão 1.0 — requer expansão(ões): $1', '🔒 Bloqueado en la Versión 1.0 — requiere expansión(es): $1'],
    [/^📜 View Deck \((\d+)\)$/, '📜 Ver Deck ($1)', '📜 Ver Mazo ($1)'],
    [/^Anime Duelists \(v1\.0 — Ascending Difficulty\)$/, 'Duelistas do Anime (v1.0 — Dificuldade Crescente)', 'Duelistas del Anime (v1.0 — Dificultad Creciente)'],
    [/^Craft Tradeable Card$/, 'Forjar Carta Negociável', 'Crear Carta Intercambiable'],
    [/^Foil Evolution \(Burns Duplicates\)$/, 'Evolução Foil (Consome Cópias)', 'Evolución Foil (Consume Copias)'],
    [/^🔮 Evolve \(-(\d+)x\)$/, '🔮 Evoluir (-$1x)', '🔮 Evolucionar (-$1x)'],
    [/^\+(\d+) Dust$/, '+$1 Pó', '+$1 Polvo'],
    [/^Disenchant \(\+(\d+) Dust\)$/, 'Desencantar (+$1 Pó)', 'Desencantar (+$1 Polvo)'],
    [/^Disenchant 1x (.+) \((.+)\) for \+(\d+) Card Dust\? This cannot be undone\.$/, 'Desencantar 1x $1 ($2) por +$3 Pó de Carta? Isso não pode ser desfeito.', '¿Desencantar 1x $1 ($2) por +$3 Polvo de Carta? Esto no se puede deshacer.'],
    [/^Spend (\d+) Card Dust, (\d+) Shadow Essence, and (\d+) DP to craft 1x tradeable (.+) \((.+)\)\?$/, 'Gastar $1 Pó de Carta, $2 Essência Sombria e $3 DP para forjar 1x $4 negociável ($5)?', '¿Gastar $1 Polvo de Carta, $2 Esencia Sombría y $3 DP para crear 1x $4 intercambiable ($5)?'],
    [/^Permanently burn (\d+) duplicate\(s\) of (.+) \+ (\d+) Shadow Essence \+ (\d+) DP to evolve into (.+) \(\+(\d+)% ATK\)\?$/, 'Consumir permanentemente $1 cópia(s) de $2 + $3 Essência Sombria + $4 DP para evoluir para $5 (+$6% ATQ)?', '¿Consumir permanentemente $1 copia(s) de $2 + $3 Esencia Sombría + $4 DP para evolucionar a $5 (+$6% ATQ)?'],
    [/^Craft \((.+)\)$/, 'Forjar ($1)', 'Crear ($1)'],
    [/^delete deck "(.+)"\? This cannot be undone\.$/i, 'Excluir o deck "$1"? Isso não pode ser desfeito.', '¿Eliminar el mazo "$1"? Esto no se puede deshacer.'],
  ];

  function translateSingle(raw, lang) {
    if (!raw || lang === 'en') return raw;
    const trimmed = raw.trim();
    if (!trimmed) return raw;
    const lead = raw.slice(0, raw.indexOf(trimmed));
    const trail = raw.slice(raw.indexOf(trimmed) + trimmed.length);

    if (EXACT[trimmed] && EXACT[trimmed][lang]) {
      return lead + EXACT[trimmed][lang] + trail;
    }
    for (let i = 0; i < PATTERNS.length; i++) {
      const [re, pt, es] = PATTERNS[i];
      if (re.test(trimmed)) {
        return lead + trimmed.replace(re, lang === 'pt-BR' ? pt : es) + trail;
      }
    }
    // Try segment split by " • " so compound HUD badges translate cleanly
    if (trimmed.includes(' • ')) {
      const parts = trimmed.split(' • ');
      let changed = false;
      const mapped = parts.map(p => {
        const out = translateSingle(p, lang);
        if (out !== p) changed = true;
        return out;
      });
      if (changed) return lead + mapped.join(' • ') + trail;
    }
    return raw;
  }

  const SKIP_TAGS = new Set(['SCRIPT', 'STYLE', 'SVG', 'PATH', 'CIRCLE', 'POLYGON', 'POLYLINE', 'LINE', 'RECT', 'G', 'DEFS', 'LINEARGRADIENT', 'STOP', 'CODE']);
  const SKIP_IDS = new Set(['hudUser', 'hudDuelistId', 'hudGuildChip', 'youArenaName', 'guildChatBox', 'duelLog', 'langMenu', 'authLangMenu']);

  function isSkippedElement(el) {
    if (!el || el.nodeType !== 1) return false;
    if (SKIP_TAGS.has(el.tagName)) return true;
    if (el.id && SKIP_IDS.has(el.id)) return true;
    if (el.hasAttribute('data-no-i18n')) return true;
    return false;
  }

  let observing = false;
  let observer = null;

  function translateElementAttributes(el) {
    if (isSkippedElement(el)) return;
    ['placeholder', 'title', 'data-label'].forEach(attr => {
      if (!el.hasAttribute(attr)) return;
      const key = 'i18nOrig_' + attr.replace(/[^a-z]/gi, '');
      const cur = el.getAttribute(attr);
      const lastKey = 'i18nLast_' + attr.replace(/[^a-z]/gi, '');
      if (el.dataset[key] === undefined || (cur !== el.dataset[lastKey] && cur !== el.dataset[key])) {
        el.dataset[key] = cur;
      }
      const orig = el.dataset[key];
      const next = translateSingle(orig, currentLang);
      if (next !== cur) {
        el.dataset[lastKey] = next;
        el.setAttribute(attr, next);
      }
    });
  }

  function translateTextNode(node) {
    const parent = node.parentElement;
    if (!parent || isSkippedElement(parent)) return;
    if (parent.closest('[data-no-i18n]')) return;
    const cur = node.nodeValue;
    if (!cur || !cur.trim()) return;
    if (node.__i18nOrig === undefined || (cur !== node.__i18nLast && cur !== node.__i18nOrig)) {
      node.__i18nOrig = cur;
    }
    const next = translateSingle(node.__i18nOrig, currentLang);
    if (next !== cur) {
      node.__i18nLast = next;
      node.nodeValue = next;
    }
  }

  // Rich HTML paragraphs containing inline <strong> tags (keyed via data-i18n-html)
  const RICH_HTML = {
    arena_hint: {
      en: '⚔️ Duel Arena — Pick your Rival &amp; Difficulty, then click <strong>START DUEL</strong>!',
      'pt-BR': '⚔️ Arena de Duelo — Escolha seu Rival e Dificuldade e clique em <strong>INICIAR DUELO</strong>!',
      es: '⚔️ Arena de Duelo — ¡Elige tu Rival y Dificultad y haz clic en <strong>INICIAR DUELO</strong>!',
    },
    raid_how: {
      en: 'Use up to <strong>3 Daily Raid Keys</strong> to deal maximum cumulative damage across an 8-turn assault. Hit <strong>5,000</strong>, <strong>15,000</strong>, and <strong>25,000</strong> total weekly damage to automatically open Milestone Chests!',
      'pt-BR': 'Use até <strong>3 Chaves Diárias de Raid</strong> para causar o máximo de dano acumulado em um ataque de 8 turnos. Atinja <strong>5.000</strong>, <strong>15.000</strong> e <strong>25.000</strong> de dano semanal total para abrir Baús de Marco automaticamente!',
      es: 'Usa hasta <strong>3 Llaves Diarias de Asalto</strong> para infligir el máximo daño acumulado en 8 turnos. ¡Alcanza <strong>5,000</strong>, <strong>15,000</strong> y <strong>25,000</strong> de daño semanal total para abrir Cofres de Hito automáticamente!',
    },
    pvp_ranked_desc: {
      en: 'Battle rank-matched duelists to climb from <strong>Rookie</strong> to <strong>King of Games</strong>. Earn <strong>+10 Streak Bonus RP</strong> on 3+ win streaks and one-time <strong>Soul Crystal Promotion Bonuses</strong> (+25 to +150 SC)!',
      'pt-BR': 'Enfrente duelistas do mesmo elo para subir de <strong>Novato</strong> a <strong>Rei dos Jogos</strong>. Ganhe <strong>+10 RP Bônus de Sequência</strong> com 3+ vitórias seguidas e <strong>Bônus de Promoção em Cristais da Alma</strong> (+25 a +150 SC)!',
      es: 'Enfrenta duelistas de tu rango para subir de <strong>Novato</strong> a <strong>Rey de los Juegos</strong>. ¡Gana <strong>+10 RP de Bono de Racha</strong> con 3+ victorias seguidas y <strong>Bonos de Promoción en Cristales del Alma</strong> (+25 a +150 SC)!',
    },
    pvp_casual_desc: {
      en: 'Test new deck builds and off-meta archetypes against random duelists with <strong>0 RP gained or lost</strong>. Still earns Duel Points &amp; Duelist XP every match!',
      'pt-BR': 'Teste novos decks e arquétipos alternativos contra duelistas aleatórios com <strong>0 RP ganho ou perdido</strong>. Você ainda ganha Pontos de Duelo e XP a cada partida!',
      es: 'Prueba mazos nuevos y arquetipos alternativos contra duelistas aleatorios con <strong>0 RP ganado o perdido</strong>. ¡Aún ganas Puntos de Duelo y XP en cada partida!',
    },
  };

  function translateRichHtml(root) {
    if (!root || !root.querySelectorAll) return;
    root.querySelectorAll('[data-i18n-html]').forEach(el => {
      const key = el.getAttribute('data-i18n-html');
      const entry = RICH_HTML[key];
      if (entry && entry[currentLang]) {
        el.innerHTML = entry[currentLang];
      }
    });
  }

  function translateTree(root) {
    if (!root) return;
    const wasObserving = observing;
    if (observer && wasObserving) { observer.disconnect(); observing = false; }
    try {
      if (root.nodeType === 3) {
        translateTextNode(root);
      } else if (root.nodeType === 1) {
        if (isSkippedElement(root)) return;
        translateRichHtml(root);
        translateElementAttributes(root);
        const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
          acceptNode(n) {
            if (n.nodeType === 1 && (isSkippedElement(n) || n.hasAttribute('data-i18n-html'))) return NodeFilter.FILTER_REJECT;
            return NodeFilter.FILTER_ACCEPT;
          },
        });
        let cur;
        while ((cur = walker.nextNode())) {
          if (cur.nodeType === 1) translateElementAttributes(cur);
          else if (cur.nodeType === 3) translateTextNode(cur);
        }
      }
    } finally {
      if (observer && wasObserving) startObserver();
    }
  }

  function updateSwitcherUI() {
    const meta = LANG_META[currentLang] || LANG_META.en;
    document.documentElement.lang = meta.htmlLang;
    document.title = translateSingle('⚔️ DUEL WORLD — Yu-Gi-Oh! Idle Auto-Duel TCG', currentLang);

    ['hudLangBtn', 'authLangBtn'].forEach(id => {
      const btn = document.getElementById(id);
      if (btn) btn.textContent = `${meta.flag} ${meta.code} ▾`;
    });

    document.querySelectorAll('[data-set-lang]').forEach(btn => {
      btn.classList.toggle('active', btn.dataset.setLang === currentLang);
    });
  }

  function setLang(lang) {
    if (!SUPPORTED.includes(lang)) lang = 'en';
    currentLang = lang;
    localStorage.setItem(STORAGE_KEY, lang);
    updateSwitcherUI();
    translateTree(document.body);
    if (typeof window.toast === 'function') {
      const labels = {
        en: '🇺🇸 Language set to English',
        'pt-BR': '🇧🇷 Idioma alterado para Português (Brasil)',
        es: '🇪🇸 Idioma cambiado a Español',
      };
      window.toast(labels[lang]);
    }
  }

  function startObserver() {
    if (!observer || !document.body) return;
    observer.observe(document.body, {
      childList: true,
      subtree: true,
      characterData: true,
    });
    observing = true;
  }

  function bindLanguageControls() {
    const setupDropdown = (btnId, menuId) => {
      const btn = document.getElementById(btnId);
      const menu = document.getElementById(menuId);
      if (!btn || !menu) return;
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        document.querySelectorAll('.lang-dropdown-menu').forEach(m => {
          if (m !== menu) m.classList.add('hidden');
        });
        menu.classList.toggle('hidden');
      });
    };

    setupDropdown('hudLangBtn', 'langMenu');
    setupDropdown('authLangBtn', 'authLangMenu');

    document.addEventListener('click', () => {
      document.querySelectorAll('.lang-dropdown-menu').forEach(m => m.classList.add('hidden'));
    });

    document.querySelectorAll('[data-set-lang]').forEach(btn => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const chosen = btn.dataset.setLang;
        document.querySelectorAll('.lang-dropdown-menu').forEach(m => m.classList.add('hidden'));
        setLang(chosen);
      });
    });
  }

  function init() {
    bindLanguageControls();
    updateSwitcherUI();
    if (currentLang !== 'en') translateTree(document.body);

    observer = new MutationObserver((mutations) => {
      if (currentLang === 'en') return;
      for (const m of mutations) {
        if (m.type === 'characterData') {
          translateTree(m.target);
        } else if (m.type === 'childList') {
          m.addedNodes.forEach(n => translateTree(n));
        }
      }
    });
    startObserver();
  }

  window.DW_I18N = {
    getLang: () => currentLang,
    setLang,
    tText: (str) => translateSingle(String(str ?? ''), currentLang),
    apply: (root) => translateTree(root || document.body),
    supported: SUPPORTED,
    meta: LANG_META,
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
