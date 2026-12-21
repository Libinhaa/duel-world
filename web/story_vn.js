// ==================== VISUAL NOVEL STORY MODE (MULTI-SAGA ANIME CAMPAIGN • 24 CHAPTERS) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const langKey = () => {
    const l = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    return l.startsWith('pt') ? 'pt' : (l.startsWith('es') ? 'es' : 'en');
  };
  const L = (en, pt, es) => {
    const k = langKey();
    return k === 'pt' ? pt : (k === 'es' ? es : en);
  };
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

  const clearedKey = () => {
    const acct = (typeof currentAccountId === 'string' && currentAccountId) ? currentAccountId : 'default';
    return `dw_vn_cleared_${acct}`;
  };
  const getCleared = () => {
    try { return JSON.parse(localStorage.getItem(clearedKey()) || '[]'); } catch (_) { return []; }
  };
  const markCleared = (id) => {
    const arr = new Set(getCleared());
    arr.add(id);
    localStorage.setItem(clearedKey(), JSON.stringify([...arr]));
  };

  const SAGAS = [
    {
      id: 'duelist-kingdom',
      icon: '🏝️',
      season: 1,
      locked: false,
      accent: '#f59e0b',
      title: { en: 'Duelist Kingdom', pt: 'Reino dos Duelistas', es: 'Reino de los Duelistas' },
      desc: {
        en: 'The iconic island tournament where legends were born.',
        pt: 'O torneio lendário na ilha de Pegasus — baseado nos duelos clássicos do anime.',
        es: 'El torneo legendario en la isla de Pegasus.',
      },
    },
    {
      id: 'battle-city',
      icon: '🏙️',
      season: 1,
      locked: false,
      accent: '#38bdf8',
      title: { en: 'Battle City', pt: 'Batalha da Cidade', es: 'Ciudad Batallas' },
      desc: {
        en: 'Domino City becomes a battlefield for the Egyptian God Cards.',
        pt: 'Domino City vira um campo de guerra pelos Deuses Egípcios e pelos Caçadores Raros.',
        es: 'Domino City se convierte en un campo de batalla por los Dioses Egipcios.',
      },
    },
    {
      id: 'millennium-legacy',
      icon: '🏺',
      season: 1,
      locked: false,
      accent: '#c084fc',
      title: { en: 'Millennium Legacy', pt: 'Legado do Milênio', es: 'Legado del Milenio' },
      desc: {
        en: 'Special trials, Virtual World, Orichalcos & Dawn of the Duel.',
        pt: 'Desafios especiais, Mundo Virtual, Orichalcos e os segredos finais do Faraó.',
        es: 'Pruebas especiales, Mundo Virtual y secretos finales del Faraón.',
      },
    },
    { id: 'gx', icon: '🎓', season: 2, locked: true, accent: '#f97316', title: { en: 'GX: Duel Academy', pt: 'GX: Academia de Duelos', es: 'GX: Academia de Duelos' }, desc: { en: 'Coming in Season 2', pt: 'Em breve na Temporada 2', es: 'Próximamente en Temporada 2' } },
    { id: '5ds', icon: '🏍️', season: 3, locked: true, accent: '#60a5fa', title: { en: "5D's: New Domino", pt: "5D's: Nova Domino", es: "5D's: Nueva Domino" }, desc: { en: 'Coming in Season 3', pt: 'Em breve na Temporada 3', es: 'Próximamente en Temporada 3' } },
    { id: 'zexal', icon: '🌌', season: 4, locked: true, accent: '#eab308', title: { en: 'ZEXAL: World Carnival', pt: 'ZEXAL: Carnaval Mundial', es: 'ZEXAL: Carnaval Mundial' }, desc: { en: 'Coming in Season 4', pt: 'Em breve na Temporada 4', es: 'Próximamente en Temporada 4' } },
  ];

  // Helper to keep chapter definitions concise, localized and faithful to anime battles
  function makeCh({ id, saga, num, duelistId, difficulty = 'normal', rival, icon, accent, bg, title, loc, intro, win, lose, choice }) {
    return {
      id, saga, num, duelistId, difficulty, rival, icon, accent, bg,
      title,
      subtitle: {
        en: `Ch. ${num} • ${loc.en}`,
        pt: `Cap. ${num} • ${loc.pt}`,
        es: `Cap. ${num} • ${loc.es}`,
      },
      lines: intro,
      choice: choice || {
        prompt: { en: `How do you face ${rival}?`, pt: `Como você encara ${rival}?`, es: `¿Cómo enfrentas a ${rival}?` },
        a: {
          label: { en: 'Trust the heart of the cards!', pt: 'Confio no coração das cartas!', es: '¡Confío en el corazón de las cartas!' },
          reply: { en: 'Then prove it in this duel!', pt: 'Então prove isso neste duelo!', es: '¡Pruébalo en este duelo!' },
        },
        b: {
          label: { en: "I'm ready — draw!", pt: 'Estou pronto — compre!', es: '¡Estoy listo — roba!' },
          reply: { en: "Let's see how long you last!", pt: 'Vamos ver quanto tempo você aguenta!', es: '¡Veamos cuánto resistes!' },
        },
      },
      win,
      lose,
    };
  }

  const CHAPTERS = [
    // ==================== SAGA 1: REINO DOS DUELISTAS (10 CAPÍTULOS) ====================
    makeCh({
      id: 'ch1', saga: 'duelist-kingdom', num: 1, duelistId: 'mokuba-kaiba', difficulty: 'normal',
      rival: 'Mokuba Kaiba', icon: '🍔', accent: '#f59e0b',
      bg: 'linear-gradient(135deg, rgba(180,83,9,0.55), rgba(12,10,8,0.96) 62%, rgba(56,189,248,0.22))',
      title: { en: 'Arrival on the Island', pt: 'A Chegada à Ilha', es: 'Llegada a la Isla' },
      loc: { en: 'S.S. Duelist', pt: 'Navio p/ o Reino', es: 'Barco' },
      intro: [
        { s: 'NARRATOR', i: '⛵', en: 'The ferry docks at Duelist Kingdom. Waves crash against the cliffs as golden banners flutter overhead.', pt: 'O navio atraca no Reino dos Duelistas. As ondas batem nos penhascos enquanto bandeiras douradas tremulam sobre a ilha.', es: 'El barco atraca en el Reino de los Duelistas.' },
        { s: 'Mokuba Kaiba', i: '🍔', en: 'Hey, newcomer! Prove you deserve your Star Chips before my brother Seto shows up!', pt: 'Ei, novato! Prove que merece suas Estrelas antes que o meu irmão Seto apareça!', es: '¡Demuestra que mereces tus Estrellas!' },
      ],
      win: { en: 'Whoa! You actually beat me! Keep going toward the castle!', pt: 'Uau! Você realmente me venceu! Siga rumo ao castelo!', es: '¡Me venciste! ¡Sigue al castillo!' },
      lose: { en: 'Haha! Told you this island is tough! Try again!', pt: 'Haha! Eu avisei que essa ilha é difícil! Tente de novo!', es: '¡Inténtalo otra vez!' },
    }),
    makeCh({
      id: 'dk-weevil', saga: 'duelist-kingdom', num: 2, duelistId: 'weevil-underwood', difficulty: 'normal',
      rival: 'Weevil Underwood', icon: '🐛', accent: '#84cc16',
      bg: 'linear-gradient(135deg, rgba(77,124,15,0.52), rgba(10,12,8,0.96) 62%, rgba(234,179,8,0.16))',
      title: { en: 'Insect Forest Trap', pt: 'Armadilha da Floresta', es: 'Trampa del Bosque' },
      loc: { en: 'Whispering Woods', pt: 'Floresta Sussurrante', es: 'Bosque' },
      intro: [
        { s: 'NARRATOR', i: '🌲', en: 'Thick webbing blocks the forest path. Weevil grins from behind a massive cocoon.', pt: 'Teias espessas bloqueiam a trilha da floresta. Weevil sorri atrás de um casulo gigante.', es: 'Weevil te espera tras un capullo gigante.' },
        { s: 'Weevil Underwood', i: '🐛', en: 'Heh heh! Welcome to my turf! My Great Moth will devour your deck!', pt: 'Heh heh! Bem-vindo ao meu território! Minha Grande Mariposa vai devorar seu deck!', es: '¡Mi Gran Polilla devorará tu mazo!' },
      ],
      win: { en: 'No! My precious insects! This isn’t over!', pt: 'Não! Meus preciosos insetos! Isso ainda não acabou!', es: '¡Mis insectos!' },
      lose: { en: 'Caught in my web! Come back when you grow wings!', pt: 'Preso na minha teia! Volte quando criar asas!', es: '¡Atrapado en mi telaraña!' },
    }),
    makeCh({
      id: 'ch2', saga: 'duelist-kingdom', num: 3, duelistId: 'rex-raptor', difficulty: 'normal',
      rival: 'Rex Raptor', icon: '🦖', accent: '#22c55e',
      bg: 'linear-gradient(135deg, rgba(21,128,61,0.55), rgba(12,10,8,0.96) 62%, rgba(234,179,8,0.18))',
      title: { en: 'Jurassic Fury', pt: 'Fúria Jurássica', es: 'Furia Jurásica' },
      loc: { en: 'Dino Meadows', pt: 'Campos dos Dinossauros', es: 'Pradera Dino' },
      intro: [
        { s: 'NARRATOR', i: '🌿', en: 'Heavy footsteps shake the clearing. Rex Raptor slams his duel mat down.', pt: 'Passos pesados estremecem a clareira. Rex Raptor bate seu tabuleiro no chão.', es: 'Rex Raptor te desafía.' },
        { s: 'Rex Raptor', i: '🦖', en: 'Stand aside! My Dinosaurs stomp every weak deck on this island!', pt: 'Sai da frente! Meus Dinossauros esmagam qualquer deck fraco desta ilha!', es: '¡Mis Dinosaurios aplastan a todos!' },
      ],
      win: { en: 'No way! My Dinosaurs... defeated?! Head toward the ocean cliffs!', pt: 'Não pode ser! Meus Dinossauros... derrotados?! Siga para os penhascos!', es: '¡Mis Dinosaurios derrotados!' },
      lose: { en: 'King of Dinosaurs still rules here!', pt: 'O Rei dos Dinossauros ainda manda aqui!', es: '¡Inténtalo de nuevo!' },
    }),
    makeCh({
      id: 'ch4', saga: 'duelist-kingdom', num: 4, duelistId: 'mako-tsunami', difficulty: 'normal',
      rival: 'Mako Tsunami', icon: '🌊', accent: '#0ea5e9',
      bg: 'linear-gradient(135deg, rgba(3,105,161,0.58), rgba(10,12,16,0.96) 62%, rgba(56,189,248,0.22))',
      title: { en: 'Deep Ocean Tide', pt: 'Mares Profundos', es: 'Marea del Océano' },
      loc: { en: 'Umi Coast', pt: 'Costa de Umi', es: 'Costa Umi' },
      intro: [
        { s: 'NARRATOR', i: '🌊', en: 'Moonlight reflects off the surging tide as Mako stands beside the roaring surf.', pt: 'O luar reflete na maré agitada enquanto Mako aguarda diante das ondas.', es: 'Mako te espera junto al mar.' },
        { s: 'Mako Tsunami', i: '🌊', en: 'Respect the ocean, duelist! Beneath these waves hide ancient sea legends!', pt: 'Respeite o oceano, duelista! Sob essas ondas vivem lendas dos mares!', es: '¡Respeta el océano!' },
      ],
      win: { en: 'The sea calms before you... Go onward to the cliffs!', pt: 'O mar se acalma diante de você... Siga para os penhascos!', es: 'El mar se calma ante ti.' },
      lose: { en: 'Never underestimate the power of the seven seas!', pt: 'Nunca subestime o poder dos sete mares!', es: '¡El océano es invencible!' },
    }),
    makeCh({
      id: 'ch3', saga: 'duelist-kingdom', num: 5, duelistId: 'mai-valentine', difficulty: 'normal',
      rival: 'Mai Valentine', icon: '🦅', accent: '#ec4899',
      bg: 'linear-gradient(135deg, rgba(157,23,77,0.52), rgba(12,10,8,0.96) 62%, rgba(244,210,122,0.18))',
      title: { en: 'Wings of the Harpie', pt: 'Asas da Harpia', es: 'Alas de la Arpía' },
      loc: { en: 'Sky Cliffs', pt: 'Penhascos do Vento', es: 'Acantilados' },
      intro: [
        { s: 'NARRATOR', i: '🌬️', en: 'Sharp winds sweep across the cliffside arena as pink feathers drift through the sky.', pt: 'Ventos cortantes cruzam a arena nos penhascos enquanto penas voam pelo céu.', es: 'El viento sopla sobre los acantilados.' },
        { s: 'Mai Valentine', i: '🦅', en: 'Darling, let us see if you can dance with my Harpie Ladies!', pt: 'Querido, vamos ver se consegue acompanhar minhas Harpias!', es: '¡Veamos si puedes con mis Arpías!' },
      ],
      win: { en: 'Impressive... you truly earned my respect!', pt: 'Impressionante... você conquistou meu respeito!', es: '¡Te ganaste mi respeto!' },
      lose: { en: 'Better luck next time! My Harpies own the sky!', pt: 'Mais sorte na próxima! Minhas Harpias dominam o céu!', es: '¡Mis Arpías dominan el cielo!' },
    }),
    makeCh({
      id: 'dk-bonz', saga: 'duelist-kingdom', num: 6, duelistId: 'bonz', difficulty: 'normal',
      rival: 'Bonz', icon: '🎃', accent: '#64748b',
      bg: 'linear-gradient(135deg, rgba(71,85,105,0.55), rgba(8,8,12,0.97) 62%, rgba(168,85,247,0.22))',
      title: { en: 'Crypt of the Undead', pt: 'Cripta dos Zumbis', es: 'Cripta de los No Muertos' },
      loc: { en: 'Haunted Cave', pt: 'Caverna Assombrada', es: 'Cueva Maldita' },
      intro: [
        { s: 'NARRATOR', i: '💀', en: 'Cold fog crawls over ancient tombstones inside the cavern.', pt: 'Uma névoa gelada cobre lápides antigas dentro da caverna escura.', es: 'Una niebla helada cubre la cueva.' },
        { s: 'Bonz', i: '🎃', en: 'Boo! My zombies keep rising from the graveyard! Ready to be scared?', pt: 'Buh! Meus zumbis sempre voltam do cemitério! Pronto para tremer?', es: '¡Mis zombis nunca caen!' },
      ],
      win: { en: 'Oh no! My Pumpking crumbled! Run along before the others find you!', pt: 'Oh não! Meu Rei Fantasma desmoronou! Fuja antes que os outros te achem!', es: '¡Mi Rey Fantasma cayó!' },
      lose: { en: 'Hee hee! The graveyard claims another duelist!', pt: 'Hi hi! O cemitério levou mais um duelista!', es: '¡El cementerio gana!' },
    }),
    makeCh({
      id: 'dk-panik', saga: 'duelist-kingdom', num: 7, duelistId: 'panik', difficulty: 'hard',
      rival: 'PaniK', icon: '🏰', accent: '#7c3aed',
      bg: 'linear-gradient(135deg, rgba(91,33,182,0.56), rgba(7,6,12,0.97) 62%, rgba(239,68,68,0.18))',
      title: { en: 'Castle of Dark Illusions', pt: 'Castelo das Ilusões Sombrias', es: 'Castillo de Ilusiones' },
      loc: { en: 'Shadow Canyon', pt: 'Desfiladeiro Sombrio', es: 'Cañón Sombrío' },
      intro: [
        { s: 'NARRATOR', i: '🌑', en: 'Darkness swallows the arena as PaniK steps out under a hovering nightmare fortress.', pt: 'A escuridão engole a arena quando PaniK surge sob sua fortaleza flutuante.', es: 'La oscuridad cubre la arena.' },
        { s: 'PaniK', i: '🏰', en: 'I eliminate duelists in the dead of night. Your Star Chips are mine!', pt: 'Eu elimino duelistas na calada da noite. Suas Estrelas são minhas!', es: '¡Tus Estrellas serán mías!' },
      ],
      win: { en: 'Grr! How did you shatter the darkness of my Castle?!', pt: 'Grr! Como você estilhaçou a escuridão do meu Castelo?!', es: '¡Destruiste mi Castillo!' },
      lose: { en: 'Swallowed by the dark! Nobody escapes PaniK!', pt: 'Engolido pela escuridão! Ninguém escapa de PaniK!', es: '¡Nadie escapa!' },
    }),
    makeCh({
      id: 'dk-paradox', saga: 'duelist-kingdom', num: 8, duelistId: 'paradox-brothers', difficulty: 'hard',
      rival: 'Paradox Brothers', icon: '⚡', accent: '#eab308',
      bg: 'linear-gradient(135deg, rgba(161,98,7,0.55), rgba(8,10,12,0.97) 62%, rgba(56,189,248,0.22))',
      title: { en: 'The Underground Labyrinth', pt: 'Labirinto dos Irmãos Paradoxo', es: 'El Laberinto Subterráneo' },
      loc: { en: 'Labyrinth Wall', pt: 'Paredes do Labirinto', es: 'Laberinto' },
      intro: [
        { s: 'NARRATOR', i: '🧱', en: 'Twin guardians block the stone gate leading directly to Pegasus’s castle.', pt: 'Os guardiões gêmeos bloqueiam o portão de pedra que leva ao castelo de Pegasus.', es: 'Los hermanos bloquean la puerta.' },
        { s: 'Paradox Brothers', i: '⚡', en: 'Pick the right door, or face our mighty Gate Guardian!', pt: 'Escolha a porta certa, ou enfrente nosso poderoso Guardião do Portão!', es: '¡Enfrenta al Guardián de la Puerta!' },
      ],
      win: { en: 'Bravo! You solved our labyrinth and earned passage to the castle!', pt: 'Bravo! Você venceu o labirinto e conquistou passagem ao castelo!', es: '¡Venciste el laberinto!' },
      lose: { en: 'Trapped inside the walls! Solve our riddle next time!', pt: 'Preso nas paredes do labirinto! Tente novamente!', es: '¡Atrapado en el laberinto!' },
    }),
    makeCh({
      id: 'ch6', saga: 'duelist-kingdom', num: 9, duelistId: 'seto-kaiba', difficulty: 'hard',
      rival: 'Seto Kaiba', icon: '🐉', accent: '#38bdf8',
      bg: 'linear-gradient(135deg, rgba(29,78,216,0.58), rgba(8,10,16,0.97) 62%, rgba(56,189,248,0.28))',
      title: { en: 'Duel on the Castle Tower', pt: 'O Duelo na Torre do Castelo', es: 'Duelo en la Torre' },
      loc: { en: 'Castle Parapet', pt: 'Topo do Castelo', es: 'Azotea del Castillo' },
      intro: [
        { s: 'NARRATOR', i: '⚡', en: 'Lightning splits the sky above the towering parapet. Seto Kaiba stands unmoving.', pt: 'Raios cortam o céu sobre a torre do castelo. Seto Kaiba aguarda em silêncio.', es: 'Seto Kaiba te espera en la cima.' },
        { s: 'Seto Kaiba', i: '🐉', en: 'Only one duelist belongs at the top. Kneel before my Blue-Eyes White Dragon!', pt: 'Só existe espaço para um no topo. Testemunhe meu Dragão Branco de Olhos Azuis!', es: '¡Mira a mi Dragón Blanco de Ojos Azules!' },
      ],
      win: { en: 'Impossible...! Enjoy this victory while it lasts. Pegasus awaits inside.', pt: 'Impossível...! Aproveite enquanto dura. Pegasus espera lá dentro.', es: '¡Pegasus te espera adentro!' },
      lose: { en: 'Third-rate duelist with a fourth-rate deck!', pt: 'Duelista de terceira categoria com um deck de quarta!', es: '¡Duelista de tercera!' },
    }),
    makeCh({
      id: 'ch7', saga: 'duelist-kingdom', num: 10, duelistId: 'maximillion-pegasus', difficulty: 'shadow',
      rival: 'Maximillion Pegasus', icon: '👁️', accent: '#c084fc',
      bg: 'linear-gradient(135deg, rgba(126,34,206,0.58), rgba(10,6,14,0.97) 60%, rgba(244,210,122,0.28))',
      title: { en: 'The Millennium Eye', pt: 'O Olho do Milênio', es: 'El Ojo del Milenio' },
      loc: { en: 'Throne Room', pt: 'Sala do Trono', es: 'Sala del Trono' },
      intro: [
        { s: 'NARRATOR', i: '👁️', en: 'The golden doors swing open. The Millennium Eye gleams in the dark.', pt: 'As portas douradas se abrem. O Olho do Milênio brilha na escuridão.', es: 'El Ojo del Milenio brilla.' },
        { s: 'Maximillion Pegasus', i: '👁️', en: 'Marvelous! You conquered my entire island. Now face the creator of Duel Monsters!', pt: 'Maravilhoso! Você conquistou toda a minha ilha. Agora enfrente o criador do Duelo de Monstros!', es: '¡Enfrenta al creador de Duelo de Monstruos!' },
      ],
      win: { en: 'Bravo! Champion of Duelist Kingdom! Battle City awaits you!', pt: 'Bravo! Campeão do Reino dos Duelistas! A Batalha da Cidade espera por você!', es: '¡Campeón del Reino! ¡Ciudad Batallas te espera!' },
      lose: { en: 'So close, my boy! Challenge the throne once more!', pt: 'Tão perto! Desafie o trono novamente!', es: '¡Desafía el trono otra vez!' },
    }),

    // ==================== SAGA 2: BATALHA DA CIDADE (9 CAPÍTULOS) ====================
    makeCh({
      id: 'bc-rare-hunter', saga: 'battle-city', num: 1, duelistId: 'rare-hunter', difficulty: 'normal',
      rival: 'Rare Hunter (Seeker)', icon: '🎭', accent: '#6366f1',
      bg: 'linear-gradient(135deg, rgba(67,56,202,0.52), rgba(8,10,16,0.97) 62%, rgba(244,210,122,0.18))',
      title: { en: 'The Exodia Collector', pt: 'O Ladrão de Exodia', es: 'El Coleccionista de Exodia' },
      loc: { en: 'Domino Streets', pt: 'Ruas de Domino', es: 'Calles de Domino' },
      intro: [
        { s: 'NARRATOR', i: '🏙️', en: 'Battle City begins! Under the neon lights, a hooded Rare Hunter blocks your way.', pt: 'A Batalha da Cidade começou! Sob o neon de Domino, um Caçador Raro bloqueia seu caminho.', es: '¡Comienza Ciudad Batallas!' },
        { s: 'Rare Hunter (Seeker)', i: '🎭', en: 'Master Marik wants your rarest cards. Prepare to face the Forbidden One!', pt: 'O Mestre Marik quer suas cartas mais raras. Prepare-se para enfrentar o Proibido!', es: '¡Prepárate para Exodia!' },
      ],
      win: { en: 'Impossible! My Exodia strategy failed!', pt: 'Impossível! Minha estratégia de Exodia falhou!', es: '¡Falló mi estrategia!' },
      lose: { en: 'Hand over your rarest card!', pt: 'Entregue sua carta mais rara!', es: '¡Entrega tu carta!' },
    }),
    makeCh({
      id: 'bc-espa', saga: 'battle-city', num: 2, duelistId: 'espa-roba', difficulty: 'normal',
      rival: 'Espa Roba', icon: '🤖', accent: '#10b981',
      bg: 'linear-gradient(135deg, rgba(5,150,105,0.52), rgba(8,12,12,0.97) 62%, rgba(148,163,184,0.22))',
      title: { en: 'Mind Reader & Jinzo', pt: 'O Duelista Psíquico e Jinzo', es: 'El Duelista Psíquico' },
      loc: { en: 'City Plaza', pt: 'Praça de Domino', es: 'Plaza' },
      intro: [
        { s: 'NARRATOR', i: '📡', en: 'Static crackles in the air as Espa Roba claims he can read every trap you set.', pt: 'Estática corta o ar enquanto Espa Roba garante ler todas as suas armadilhas.', es: 'Espa Roba afirma leer tu mente.' },
        { s: 'Espa Roba', i: '🤖', en: 'My cosmic powers see through your hand! Rise, Jinzo!', pt: 'Meus poderes cósmicos enxergam sua mão! Erga-se, Jinzo!', es: '¡Surge, Jinzo!' },
      ],
      win: { en: 'My brothers’ signals... jammed! Fine, take my Locator Card!', pt: 'Os sinais... travaram! Tudo bem, fique com minha Carta Localizadora!', es: '¡Toma mi carta!' },
      lose: { en: 'I predicted your defeat before the draw!', pt: 'Previ sua derrota antes mesmo da primeira compra!', es: '¡Preví tu derrota!' },
    }),
    makeCh({
      id: 'bc-arkana', saga: 'battle-city', num: 3, duelistId: 'arkana', difficulty: 'hard',
      rival: 'Arkana (Pandora)', icon: '🪄', accent: '#dc2626',
      bg: 'linear-gradient(135deg, rgba(185,28,28,0.55), rgba(10,6,10,0.97) 62%, rgba(168,85,247,0.22))',
      title: { en: 'Clash of Dark Magicians', pt: 'Duelo dos Magos Negros', es: 'Choque de Magos Oscuros' },
      loc: { en: 'Magic Theater', pt: 'Teatro das Sombras', es: 'Teatro' },
      intro: [
        { s: 'NARRATOR', i: '🎭', en: 'Chains rattle inside an abandoned theater lit by crimson spotlights.', pt: 'Correntes ecoam dentro de um teatro abandonado iluminado por luzes vermelhas.', es: 'Cadenas suenan en el teatro.' },
        { s: 'Arkana (Pandora)', i: '🪄', en: 'Only one Master of Magicians will leave this stage!', pt: 'Apenas um Mestre dos Magos sairá deste palco!', es: '¡Solo uno saldrá de aquí!' },
      ],
      win: { en: 'My Dark Magician... outmatched?! Impossible!', pt: 'Meu Mago Negro... superado?! Impossível!', es: '¡Imposible!' },
      lose: { en: 'Curtain call for you, duelist!', pt: 'As cortinas se fecham para você, duelista!', es: '¡Fin de la función!' },
    }),
    makeCh({
      id: 'bc-lumis', saga: 'battle-city', num: 4, duelistId: 'lumis-umbra', difficulty: 'hard',
      rival: 'Lumis & Umbra', icon: '🎭', accent: '#06b6d4',
      bg: 'linear-gradient(135deg, rgba(8,145,178,0.54), rgba(6,10,16,0.97) 62%, rgba(239,68,68,0.2))',
      title: { en: 'Masked Beasts in the Sky', pt: 'As Máscaras nas Alturas', es: 'Bestias Enmascaradas' },
      loc: { en: 'Skyscraper Glass', pt: 'Topo do Arranha-Céu', es: 'Rascacielos' },
      intro: [
        { s: 'NARRATOR', i: '🏙️', en: 'High above Domino City, glass panels hover over the abyss.', pt: 'Muito acima de Domino City, painéis de vidro flutuam sobre o abismo.', es: 'Sobre los rascacielos de Domino.' },
        { s: 'Lumis & Umbra', i: '🎭', en: 'Two minds, one nightmare! Behold The Masked Beast!', pt: 'Duas mentes, um só pesadelo! Contemple a Besta Mascarada!', es: '¡Contempla la Bestia!' },
      ],
      win: { en: 'Our masks shattered! You’ve earned your spot in the finals!', pt: 'Nossas máscaras se quebraram! Você garantiu vaga nas finais!', es: '¡Pasas a las finales!' },
      lose: { en: 'Fall beneath the power of our masks!', pt: 'Caia perante o poder das nossas máscaras!', es: '¡Caíste ante las máscaras!' },
    }),
    makeCh({
      id: 'bc-odion', saga: 'battle-city', num: 5, duelistId: 'odion', difficulty: 'hard',
      rival: 'Odion (Rishid)', icon: '🛡️', accent: '#b45309',
      bg: 'linear-gradient(135deg, rgba(180,83,9,0.55), rgba(10,8,6,0.97) 62%, rgba(244,210,122,0.22))',
      title: { en: 'Guardian of the Tomb', pt: 'O Guardião da Tumba', es: 'Guardián de la Tumba' },
      loc: { en: 'Battle Blimp', pt: 'Dirigível da Final', es: 'Dirigible' },
      intro: [
        { s: 'NARRATOR', i: '🚁', en: 'The KaibaCorp Blimp roars across the night sky toward the finals.', pt: 'O dirigível da KaibaCorp corta o céu noturno rumo às finais.', es: 'El dirigible vuela sobre la ciudad.' },
        { s: 'Odion (Rishid)', i: '🛡️', en: 'Every trap I set is absolute. None shall pass before Master Marik!', pt: 'Cada armadilha minha é absoluta. Ninguém passará até o Mestre Marik!', es: '¡Nadie pasará!' },
      ],
      win: { en: 'You fought with true honor... Beware the darkness inside Marik.', pt: 'Você lutou com honra verdadeira... Cuidado com a escuridão dentro de Marik.', es: '¡Cuidado con Marik!' },
      lose: { en: 'My traps seal your fate!', pt: 'Minhas armadilhas selam seu destino!', es: '¡Mis trampas te vencen!' },
    }),
    makeCh({
      id: 'bc-strings', saga: 'battle-city', num: 6, duelistId: 'strings', difficulty: 'hard',
      rival: 'Strings', icon: '🐉', accent: '#ef4444',
      bg: 'linear-gradient(135deg, rgba(185,28,28,0.6), rgba(12,6,8,0.97) 62%, rgba(245,158,11,0.24))',
      title: { en: 'Sky Dragon Unleashed', pt: 'O Dragão Celeste', es: 'Dragón del Cielo' },
      loc: { en: 'Pier Arena', pt: 'Arena do Cais', es: 'Muelle' },
      intro: [
        { s: 'NARRATOR', i: '⚡', en: 'Thunder cracks overhead as Marik’s silent puppet reveals a God Card.', pt: 'Trovões rasgam o céu quando a marionete de Marik revela uma Carta Deus.', es: 'Un Dios Egipcio despierta.' },
        { s: 'Strings', i: '🐉', en: '...Slifer the Sky Dragon descends upon the field.', pt: '...Slifer, o Dragão Celeste, desce ao campo de batalha.', es: '...Slifer desciende al campo.' },
      ],
      win: { en: 'The strings are cut! You stood tall against a God Card!', pt: 'Os fios foram cortados! Você resistiu a um Deus Egípcio!', es: '¡Resististe a un Dios!' },
      lose: { en: 'None can withstand the wrath of the Sky Dragon!', pt: 'Ninguém resiste à fúria do Dragão Celeste!', es: '¡Slifer te derrota!' },
    }),
    makeCh({
      id: 'bc-ishizu', saga: 'battle-city', num: 7, duelistId: 'ishizu-ishtar', difficulty: 'hard',
      rival: 'Ishizu Ishtar', icon: '📿', accent: '#f4d27a',
      bg: 'linear-gradient(135deg, rgba(202,138,4,0.52), rgba(10,10,14,0.97) 62%, rgba(56,189,248,0.22))',
      title: { en: 'Prophecy of the Necklace', pt: 'A Profecia do Colar', es: 'Profecía del Collar' },
      loc: { en: 'Alcatraz Tower', pt: 'Torre de Alcatraz', es: 'Torre' },
      intro: [
        { s: 'NARRATOR', i: '✨', en: 'The Millennium Necklace shimmers as Ishizu gazes into the future.', pt: 'O Colar do Milênio brilha enquanto Ishizu observa os caminhos do futuro.', es: 'Ishizu mira hacia el futuro.' },
        { s: 'Ishizu Ishtar', i: '📿', en: 'My vision already showed your defeat... unless you rewrite destiny itself.', pt: 'Minha visão já mostrou sua derrota... a menos que você reescreva o próprio destino.', es: '¡Reescribe tu destino!' },
      ],
      win: { en: 'Incredible! You defied the Millennium Necklace itself!', pt: 'Incrível! Você desafiou o próprio Colar do Milênio!', es: '¡Desafiaste el destino!' },
      lose: { en: 'The future remains unchanged.', pt: 'O futuro permanece inalterado.', es: 'El futuro no cambia.' },
    }),
    makeCh({
      id: 'ch5', saga: 'battle-city', num: 8, duelistId: 'joey-wheeler', difficulty: 'hard',
      rival: 'Joey Wheeler', icon: '🔥', accent: '#f97316',
      bg: 'linear-gradient(135deg, rgba(194,65,12,0.55), rgba(12,10,8,0.96) 62%, rgba(244,210,122,0.22))',
      title: { en: 'Promise of Red-Eyes', pt: 'A Promessa do Olhos Vermelhos', es: 'Promesa de Ojos Rojos' },
      loc: { en: 'Semifinal Ring', pt: 'Semifinal', es: 'Semifinal' },
      intro: [
        { s: 'NARRATOR', i: '🔥', en: 'Friends become rivals under the blinding stadium lights of the semifinals.', pt: 'Amigos viram rivais sob os holofotes da semifinal.', es: 'Amigos se enfrentan en la semifinal.' },
        { s: 'Joey Wheeler', i: '🔥', en: 'No holding back! Let’s make this a duel we’ll never forget!', pt: 'Sem segurar nada! Vamos fazer um duelo inesquecível!', es: '¡Démoslo todo!' },
      ],
      win: { en: 'What a duel! Go take down Marik for both of us!', pt: 'Que duelo incrível! Vá derrotar Marik por nós dois!', es: '¡Derrota a Marik!' },
      lose: { en: 'Haha! Got lucky! Run it back anytime!', pt: 'Haha! Dei sorte nessa! Vamos revanche!', es: '¡Revancha cuando quieras!' },
    }),
    makeCh({
      id: 'bc-marik', saga: 'battle-city', num: 9, duelistId: 'yami-marik', difficulty: 'shadow',
      rival: 'Yami Marik', icon: '☀️', accent: '#f59e0b',
      bg: 'linear-gradient(135deg, rgba(217,119,6,0.62), rgba(12,4,4,0.97) 60%, rgba(239,68,68,0.28))',
      title: { en: 'Wrath of the Sun God Ra', pt: 'A Fúria de Rá', es: 'Ira de Ra' },
      loc: { en: 'Final Tower', pt: 'Final da Cidade', es: 'Final' },
      intro: [
        { s: 'NARRATOR', i: '🔥', en: 'Golden flames engulf the Duel Tower as the Shadow Game begins!', pt: 'Chamas douradas envolvem a Torre de Duelos quando o Jogo das Sombras começa!', es: '¡El Juego de las Sombras comienza!' },
        { s: 'Yami Marik', i: '☀️', en: 'Tremble before The Winged Dragon of Ra! Your defeat fuels my victory!', pt: 'Trema perante o Dragão Alado de Rá! Sua derrota alimenta a minha vitória!', es: '¡Trema ante Ra!' },
      ],
      win: { en: 'NO! The darkness is fading...! You are the Champion of Battle City!', pt: 'NÃO! A escuridão se desfaz...! Você é o Campeão da Batalha da Cidade!', es: '¡Eres el Campeón de Ciudad Batallas!' },
      lose: { en: 'Consumed by the golden flames of Ra!', pt: 'Consumido pelas chamas douradas de Rá!', es: '¡Consumido por Ra!' },
    }),

    // ==================== SAGA 3: LEGADO DO MILÊNIO (5 CAPÍTULOS) ====================
    makeCh({
      id: 'ml-duke', saga: 'millennium-legacy', num: 1, duelistId: 'duke-devlin', difficulty: 'normal',
      rival: 'Duke Devlin', icon: '🎲', accent: '#a855f7',
      bg: 'linear-gradient(135deg, rgba(126,34,206,0.5), rgba(10,10,14,0.97) 62%, rgba(56,189,248,0.2))',
      title: { en: 'Dungeon Dice Challenge', pt: 'O Desafio dos Dados', es: 'Desafío de Dados' },
      loc: { en: 'Game Parlor', pt: 'Salão de Jogos', es: 'Salón' },
      intro: [
        { s: 'NARRATOR', i: '🎲', en: 'Duke Devlin tosses glittering dice across the table with a confident smirk.', pt: 'Duke Devlin lança dados reluzentes sobre a mesa com um sorriso confiante.', es: 'Duke lanza los dados.' },
        { s: 'Duke Devlin', i: '🎲', en: 'Think your cards can beat pure strategy and luck? Bring it on!', pt: 'Acha que suas cartas vencem estratégia e sorte? Pode vir!', es: '¡Demuestra tu suerte!' },
      ],
      win: { en: 'Alright, alright! Cards have their charm too!', pt: 'Tudo bem, tudo bem! As cartas também têm seu valor!', es: '¡Buen duelo!' },
      lose: { en: 'Looks like the dice favored me today!', pt: 'Parece que os dados ficaram do meu lado hoje!', es: '¡Ganaron los dados!' },
    }),
    makeCh({
      id: 'ml-grandpa', saga: 'millennium-legacy', num: 2, duelistId: 'solomon-muto', difficulty: 'hard',
      rival: 'Solomon Muto', icon: '👴', accent: '#f4d27a',
      bg: 'linear-gradient(135deg, rgba(161,98,7,0.52), rgba(12,10,8,0.97) 62%, rgba(244,210,122,0.22))',
      title: { en: "Grandpa's Final Lesson", pt: 'A Lição do Avô', es: 'Lección del Abuelo' },
      loc: { en: 'Game Shop', pt: 'Loja de Jogos', es: 'Tienda' },
      intro: [
        { s: 'NARRATOR', i: '🃏', en: 'The warm scent of old cards fills the Kame Game Shop.', pt: 'O aroma nostálgico de cartas antigas enche a loja do avô.', es: 'La tienda del abuelo.' },
        { s: 'Solomon Muto', i: '👴', en: 'A deck has no weak cards — only duelists who stop believing in them.', pt: 'Não existem cartas fracas — apenas duelistas que deixam de acreditar nelas.', es: '¡Cree en tus cartas!' },
      ],
      win: { en: 'Splendid! You truly carry the spirit of a Master Duelist!', pt: 'Esplêndido! Você realmente carrega o espírito de um Mestre Duelista!', es: '¡Eres un verdadero maestro!' },
      lose: { en: 'There is still more to learn, young duelist.', pt: 'Ainda há muito a aprender, jovem duelista.', es: 'Sigue practicando.' },
    }),
    makeCh({
      id: 'ml-noah', saga: 'millennium-legacy', num: 3, duelistId: 'noah-kaiba', difficulty: 'hard',
      rival: 'Noah Kaiba', icon: '💠', accent: '#06b6d4',
      bg: 'linear-gradient(135deg, rgba(8,145,178,0.58), rgba(6,10,18,0.97) 62%, rgba(192,132,252,0.22))',
      title: { en: 'Prison of the Virtual World', pt: 'Prisão do Mundo Virtual', es: 'Mundo Virtual' },
      loc: { en: 'Digital Citadel', pt: 'Cidadela Digital', es: 'Ciudadela' },
      intro: [
        { s: 'NARRATOR', i: '💻', en: 'Digital grids flicker around you as Noah descends from the sky.', pt: 'Grades digitais cintilam ao seu redor enquanto Noah desce do céu.', es: 'Noah aparece en el mundo virtual.' },
        { s: 'Noah Kaiba', i: '💠', en: 'In my virtual realm, every rule bends to my will!', pt: 'No meu mundo virtual, todas as regras se curvam à minha vontade!', es: '¡Aquí yo dicto las reglas!' },
      ],
      win: { en: 'My virtual empire... crashing down! You broke free!', pt: 'Meu império virtual... caindo! Você se libertou!', es: '¡Te liberaste!' },
      lose: { en: 'Forever trapped inside my code!', pt: 'Preso para sempre dentro do meu código!', es: '¡Atrapado para siempre!' },
    }),
    makeCh({
      id: 'ml-rafael', saga: 'millennium-legacy', num: 4, duelistId: 'rafael', difficulty: 'shadow',
      rival: 'Rafael', icon: '🛡️', accent: '#22c55e',
      bg: 'linear-gradient(135deg, rgba(21,128,61,0.58), rgba(8,10,10,0.97) 62%, rgba(16,185,129,0.26))',
      title: { en: 'Guardian of the Seal', pt: 'O Guardião do Selo', es: 'Guardián del Sello' },
      loc: { en: 'Orichalcos Circle', pt: 'Círculo de Orichalcos', es: 'Orichalcos' },
      intro: [
        { s: 'NARRATOR', i: '🔰', en: 'An emerald seal ignites beneath your feet. Rafael stands calm and unyielding.', pt: 'Um selo esmeralda se acende sob seus pés. Rafael permanece firme.', es: 'El sello brilla bajo tus pies.' },
        { s: 'Rafael', i: '🛡️', en: 'I will never send a single monster to the Graveyard without honor. Duel!', pt: 'Nunca sacrifico um monstro sem honra. É hora do duelo!', es: '¡Duelo con honor!' },
      ],
      win: { en: 'You showed me light beyond the Seal of Orichalcos.', pt: 'Você me mostrou luz além do Selo de Orichalcos.', es: '¡Me mostraste la luz!' },
      lose: { en: 'Guardian Eatos guards the balance!', pt: 'Guardian Eatos protege o equilíbrio!', es: '¡Eatos me protege!' },
    }),
    makeCh({
      id: 'ml-thief-bakura', saga: 'millennium-legacy', num: 5, duelistId: 'thief-king-bakura', difficulty: 'shadow',
      rival: 'Thief King Bakura', icon: '👑', accent: '#e11d48',
      bg: 'linear-gradient(135deg, rgba(159,18,57,0.6), rgba(8,4,10,0.98) 60%, rgba(126,34,206,0.28))',
      title: { en: 'Dawn of the Shadow King', pt: 'A Sombra do Rei Ladrão', es: 'El Rey Ladrón' },
      loc: { en: 'Ancient Egypt', pt: 'Egito Antigo', es: 'Egipto Antiguo' },
      intro: [
        { s: 'NARRATOR', i: '🏺', en: 'Sandstorms howl across ancient pyramids as the Millennium Ring awakens.', pt: 'Tempestades de areia varrem as pirâmides enquanto o Anel do Milênio desperta.', es: 'Las pirámides despiertan.' },
        { s: 'Thief King Bakura', i: '👑', en: 'All seven Millennium Items will belong to darkness!', pt: 'Todos os sete Itens do Milênio pertencerão às trevas!', es: '¡Las tinieblas vencerán!' },
      ],
      win: { en: 'Impossible! You conquered the entire Legend of Duel Monsters! Season 2 coming soon!', pt: 'Impossível! Você concluiu toda a Lenda de Duel Monsters! Temporada 2 (GX) em breve!', es: '¡Conquistaste la Temporada 1!' },
      lose: { en: 'The shadows swallow the sands of time!', pt: 'As sombras engolem as areias do tempo!', es: '¡Las sombras vencen!' },
    }),
  ];

  let activeSagaId = 'duelist-kingdom';
  let activeCh = null;
  let stepIdx = 0;
  let choiceMade = false;
  let phase = 'intro';
  let replyText = '';
  let typingTimer = null;
  let fullLineText = '';
  let typingDone = true;
  let pendingStoryDuelId = null;

  function injectStyles() {
    if ($('vnStyles')) return;
    const s = document.createElement('style');
    s.id = 'vnStyles';
    s.textContent = `
      .vn-saga-bar { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 12px; }
      .vn-saga-pill {
        display: inline-flex; align-items: center; gap: 7px; padding: 7px 12px;
        border-radius: 999px; border: 1px solid rgba(244,210,122,0.28);
        background: rgba(18,14,10,0.9); color: #e2e8f0; cursor: pointer;
        font-size: 0.78rem; font-weight: 700; transition: all 0.14s ease;
      }
      .vn-saga-pill:hover:not(.locked) { border-color: #f4d27a; transform: translateY(-1px); }
      .vn-saga-pill.active {
        background: linear-gradient(120deg, rgba(212,169,66,0.34), rgba(168,85,247,0.22));
        border-color: #f4d27a; color: #fff8e1; box-shadow: 0 0 14px rgba(244,210,122,0.24);
      }
      .vn-saga-pill.locked { opacity: 0.5; cursor: not-allowed; }
      .vn-saga-head {
        padding: 10px 14px; border-radius: 10px; margin-bottom: 12px;
        background: rgba(15,12,8,0.88); border: 1px solid rgba(244,210,122,0.22);
      }
      .vn-chapters-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(225px, 1fr)); gap: 12px; margin-bottom: 16px; }
      .vn-card {
        position: relative; padding: 14px; border-radius: 12px; cursor: pointer;
        border: 1.5px solid rgba(244,210,122,0.32); display: flex; flex-direction: column; gap: 6px;
        transition: transform 0.14s ease, box-shadow 0.18s ease, border-color 0.18s ease;
      }
      .vn-card:hover { transform: translateY(-2px); border-color: #f4d27a; box-shadow: 0 10px 26px rgba(0,0,0,0.55); }
      .vn-card.cleared { border-color: rgba(74,222,128,0.6); }
      .vn-backdrop {
        position: fixed; inset: 0; z-index: 980;
        display: flex; align-items: center; justify-content: center;
        padding: 18px; background: rgba(4,4,8,0.88); backdrop-filter: blur(8px);
      }
      .vn-backdrop.hidden { display: none !important; }
      .vn-stage {
        width: min(920px, 96vw); min-height: 500px; border-radius: 16px;
        border: 2px solid #f4d27a; box-shadow: 0 28px 90px rgba(0,0,0,0.92);
        display: flex; flex-direction: column; justify-content: space-between;
        padding: 20px; position: relative; overflow: hidden; color: #f5efe0;
      }
      .vn-top { display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap; }
      .vn-portrait-area {
        display: flex; flex-direction: column; align-items: center; justify-content: center;
        padding: 18px 0; text-align: center;
      }
      .vn-portrait {
        width: 112px; height: 112px; border-radius: 50%;
        display: flex; align-items: center; justify-content: center;
        font-size: 3.4rem; background: radial-gradient(circle, rgba(255,255,255,0.12), rgba(10,8,6,0.92));
        box-shadow: 0 0 36px rgba(244,210,122,0.45);
        margin-bottom: 10px;
      }
      .vn-dialog {
        background: rgba(10,8,6,0.92); border: 1.5px solid rgba(244,210,122,0.58);
        border-radius: 12px; padding: 16px 18px; min-height: 136px;
        display: flex; flex-direction: column; justify-content: space-between; gap: 10px;
        cursor: pointer;
      }
      .vn-speaker { font-family: 'Cinzel', serif; font-weight: 800; color: #f4d27a; font-size: 0.95rem; letter-spacing: 0.05em; }
      .vn-text { font-size: 0.98rem; line-height: 1.55; color: #f3ede0; min-height: 46px; }
      .vn-choices { display: flex; gap: 10px; flex-wrap: wrap; margin-top: 6px; }
    `;
    document.head.appendChild(s);
  }

  function ensureModal() {
    let m = $('storyVNModal');
    if (m) return m;
    injectStyles();
    m = document.createElement('div');
    m.id = 'storyVNModal';
    m.className = 'vn-backdrop hidden';
    m.innerHTML = `<div class="vn-stage" id="vnStage"></div>`;
    document.body.appendChild(m);
    return m;
  }

  function stopTyping() {
    if (typingTimer) { clearInterval(typingTimer); typingTimer = null; }
    typingDone = true;
  }

  function typeText(el, text) {
    stopTyping();
    fullLineText = text;
    el.textContent = '';
    typingDone = false;
    let i = 0;
    typingTimer = setInterval(() => {
      i += 2;
      el.textContent = text.slice(0, i);
      if (i >= text.length) stopTyping();
    }, 18);
  }

  function findNextChapter(ch) {
    const idx = CHAPTERS.findIndex(c => c.id === ch.id);
    if (idx === -1 || idx + 1 >= CHAPTERS.length) return null;
    return CHAPTERS[idx + 1];
  }

  function renderStage() {
    const ch = activeCh;
    if (!ch) return;
    const lk = langKey();
    const st = $('vnStage');
    st.style.background = ch.bg;

    let speaker = ch.rival;
    let icon = ch.icon;
    let text = '';
    let footerHtml = '';

    if (phase === 'intro') {
      const ln = ch.lines[stepIdx];
      speaker = ln.s === 'NARRATOR' ? L('Narrator', 'Narrador', 'Narrador') : ln.s;
      icon = ln.i;
      text = ln[lk];
      footerHtml = `<div style="display:flex;justify-content:flex-end;gap:8px;">
        <button type="button" class="btn-gold sm" id="vnNextBtn">${L('Next ▸', 'Próximo ▸', 'Siguiente ▸')}</button>
      </div>`;
    } else if (phase === 'choice') {
      speaker = L('Your Choice', 'Sua Escolha', 'Tu Elección');
      icon = '❓';
      text = ch.choice.prompt[lk];
      footerHtml = `<div class="vn-choices">
        <button type="button" class="btn-cyan sm" id="vnChoiceA">A) ${esc(ch.choice.a.label[lk])}</button>
        <button type="button" class="btn-gold sm" id="vnChoiceB">B) ${esc(ch.choice.b.label[lk])}</button>
      </div>`;
    } else if (phase === 'reply') {
      speaker = ch.rival;
      icon = ch.icon;
      text = replyText;
      footerHtml = `<div style="display:flex;justify-content:flex-end;gap:8px;">
        <button type="button" class="btn-gold" id="vnStartDuelBtn">⚔️ ${L("IT'S TIME TO DUEL!", 'É HORA DO DUELO!', '¡ES HORA DEL DUELO!')}</button>
      </div>`;
    } else if (phase === 'win') {
      speaker = ch.rival;
      icon = '🏆';
      text = ch.win[lk];
      const nextCh = findNextChapter(ch);
      footerHtml = `<div style="display:flex;justify-content:flex-end;gap:8px;flex-wrap:wrap;">
        <button type="button" class="btn-ghost sm" id="vnDoneBtn">${L('Back to Chapters', 'Voltar aos Capítulos', 'Volver a Capítulos')}</button>
        ${nextCh ? `<button type="button" class="btn-gold sm" id="vnNextChBtn">${L('Next Chapter ▸', 'Próximo Capítulo ▸', 'Siguiente Capítulo ▸')}</button>` : ''}
      </div>`;
    } else if (phase === 'lose') {
      speaker = ch.rival;
      icon = '💀';
      text = ch.lose[lk];
      footerHtml = `<div style="display:flex;justify-content:flex-end;gap:8px;flex-wrap:wrap;">
        <button type="button" class="btn-ghost sm" id="vnDoneBtn">${L('Back to Chapters', 'Voltar aos Capítulos', 'Volver a Capítulos')}</button>
        <button type="button" class="btn-gold sm" id="vnRetryBtn">🔁 ${L('Try Again', 'Tentar Novamente', 'Reintentar')}</button>
      </div>`;
    }

    st.innerHTML = `
      <div class="vn-top">
        <div>
          <span class="pve-pill hot">${esc(ch.subtitle[lk])}</span>
          <strong style="margin-left:8px;font-size:1.05rem;color:#fff;">${esc(ch.title[lk])}</strong>
        </div>
        <div class="btn-row" style="gap:6px;">
          ${(phase === 'intro' || phase === 'choice' || phase === 'reply') ? `<button type="button" class="btn-cyan sm" id="vnSkipBtn">⏭ ${L('Skip to Duel', 'Pular p/ Duelo', 'Ir al Duelo')}</button>` : ''}
          <button type="button" class="btn-ghost sm" id="vnCloseBtn">✕</button>
        </div>
      </div>

      <div class="vn-portrait-area">
        <div class="vn-portrait" style="border:3px solid ${ch.accent};">${icon}</div>
        <div class="vn-speaker">${esc(speaker)}</div>
      </div>

      <div class="vn-dialog" id="vnDialogBox">
        <div class="vn-text" id="vnText"></div>
        ${footerHtml}
      </div>
    `;

    const textEl = $('vnText');
    typeText(textEl, text);

    $('vnCloseBtn')?.addEventListener('click', closeModal);
    $('vnSkipBtn')?.addEventListener('click', launchChapterDuel);
    $('vnStartDuelBtn')?.addEventListener('click', launchChapterDuel);
    $('vnRetryBtn')?.addEventListener('click', launchChapterDuel);
    $('vnDoneBtn')?.addEventListener('click', () => { closeModal(); renderChaptersGrid(); });
    $('vnNextChBtn')?.addEventListener('click', () => {
      const nextCh = findNextChapter(ch);
      if (nextCh) {
        activeSagaId = nextCh.saga;
        openChapter(nextCh.id);
      }
    });
    $('vnChoiceA')?.addEventListener('click', () => {
      replyText = ch.choice.a.reply[lk];
      phase = 'reply';
      renderStage();
    });
    $('vnChoiceB')?.addEventListener('click', () => {
      replyText = ch.choice.b.reply[lk];
      phase = 'reply';
      renderStage();
    });
    $('vnNextBtn')?.addEventListener('click', () => advanceIntro());
    $('vnDialogBox')?.addEventListener('click', (e) => {
      if (e.target.closest('button')) return;
      if (!typingDone) { stopTyping(); textEl.textContent = fullLineText; return; }
      if (phase === 'intro') advanceIntro();
    });
  }

  function advanceIntro() {
    if (stepIdx + 1 < activeCh.lines.length) {
      stepIdx++;
      renderStage();
    } else if (!choiceMade && activeCh.choice) {
      phase = 'choice';
      choiceMade = true;
      renderStage();
    } else {
      launchChapterDuel();
    }
  }

  async function launchChapterDuel() {
    if (!activeCh) return;
    stopTyping();
    closeModal();
    try {
      playSFX?.('turnChange');
      if (typeof window.handoffArenaAutoToBg === 'function') await window.handoffArenaAutoToBg();
      const { duel } = await api('/duels/pve/manual/start', 'POST', {
        zone_id: 1,
        duelist_id: activeCh.duelistId,
        difficulty: activeCh.difficulty,
        story_mode: true,
      });
      pendingStoryDuelId = duel.duel_id;
      const lk = langKey();
      if (typeof window.openFloatingDuel === 'function') {
        window.openFloatingDuel(`📖 ${activeCh.title[lk]} • ${duel.opponent_name}`);
      } else if (typeof switchTab === 'function') {
        switchTab('farm');
      }
      document.getElementById('duelOutcomeOverlay')?.classList.add('hidden');
      const logEl = document.getElementById('duelLog');
      if (logEl) logEl.textContent = '';
      renderManualBoard(duel);
    } catch (e) {
      playSFX?.('error');
      toast(e.message);
    }
  }

  function onDuelFinished(st) {
    if (!st || (!pendingStoryDuelId && !st.story_mode)) return;
    if (pendingStoryDuelId && st.duel_id !== pendingStoryDuelId) return;
    pendingStoryDuelId = null;
    if (window._autoNextDuelTimer) {
      clearTimeout(window._autoNextDuelTimer);
      window._autoNextDuelTimer = null;
    }
    if (st.player_won && activeCh) {
      markCleared(activeCh.id);
      renderChaptersGrid();
    }
    setTimeout(() => {
      window.closeFloatingDuel?.();
      ensureModal().classList.remove('hidden');
      phase = st.player_won ? 'win' : 'lose';
      renderStage();
    }, 900);
  }

  function openChapter(id) {
    const ch = CHAPTERS.find(c => c.id === id);
    if (!ch) return;
    activeCh = ch;
    stepIdx = 0;
    choiceMade = false;
    phase = 'intro';
    ensureModal().classList.remove('hidden');
    renderStage();
  }

  function closeModal() {
    stopTyping();
    $('storyVNModal')?.classList.add('hidden');
  }

  function renderChaptersGrid() {
    injectStyles();
    const box = $('storyVNChaptersGrid');
    if (!box) return;
    const lk = langKey();
    const cleared = new Set(getCleared());
    const doneTotal = CHAPTERS.filter(ch => cleared.has(ch.id)).length;

    const pill = $('vnProgressPill');
    const fill = $('vnProgressFill');
    if (pill) {
      pill.textContent = `${doneTotal} / ${CHAPTERS.length} ${L('Cleared', 'Concluídos', 'Completados')}`;
    }
    if (fill) {
      fill.style.width = `${Math.round((doneTotal / CHAPTERS.length) * 100)}%`;
    }

    const activeSaga = SAGAS.find(s => s.id === activeSagaId) || SAGAS[0];
    const sagaChapters = CHAPTERS.filter(ch => ch.saga === activeSaga.id);
    const sagaDone = sagaChapters.filter(ch => cleared.has(ch.id)).length;

    const sagaBarHtml = `
      <div class="vn-saga-bar" style="grid-column:1/-1;">
        ${SAGAS.map(s => {
          const chs = CHAPTERS.filter(c => c.saga === s.id);
          const sd = chs.filter(c => cleared.has(c.id)).length;
          return `
            <button type="button" class="vn-saga-pill ${s.id === activeSaga.id ? 'active' : ''} ${s.locked ? 'locked' : ''}" ${s.locked ? 'disabled' : `data-vn-saga="${s.id}"`}>
              <span>${s.icon}</span>
              <span>${esc(s.title[lk])}</span>
              <span style="opacity:0.75;font-size:0.7rem;">${s.locked ? '🔒 S' + s.season : `${sd}/${chs.length}`}</span>
            </button>
          `;
        }).join('')}
      </div>
      <div class="vn-saga-head row-between" style="grid-column:1/-1;flex-wrap:wrap;gap:8px;">
        <div>
          <strong style="color:${activeSaga.accent};font-size:0.95rem;">${activeSaga.icon} ${esc(activeSaga.title[lk])}</strong>
          <div class="muted" style="font-size:0.76rem;margin-top:2px;">${esc(activeSaga.desc[lk])}</div>
        </div>
        <span class="pve-pill ok">${sagaDone} / ${sagaChapters.length} ${L('Chapters', 'Capítulos', 'Capítulos')}</span>
      </div>
    `;

    const cardsHtml = sagaChapters.map(ch => {
      const done = cleared.has(ch.id);
      return `
        <div class="vn-card ${done ? 'cleared' : ''}" style="background:${ch.bg};" data-vn-ch="${ch.id}">
          <div style="display:flex;justify-content:space-between;align-items:center;">
            <span style="font-size:1.8rem;">${ch.icon}</span>
            <span class="pve-pill ${done ? 'ok' : 'hot'}">${done ? '✅ ' + L('Cleared', 'Concluído', 'Completado') : 'Cap. ' + ch.num}</span>
          </div>
          <strong style="color:#fff;font-size:0.95rem;margin-top:4px;">${esc(ch.title[lk])}</strong>
          <div class="muted" style="font-size:0.76rem;">vs ${esc(ch.rival)} • ${ch.difficulty.toUpperCase()}</div>
          <div style="margin-top:6px;">
            <span style="font-size:0.76rem;color:#f4d27a;font-weight:700;">▶ ${done ? L('Replay Chapter', 'Rever Capítulo', 'Repetir') : L('Play Story', 'Jogar História', 'Jugar Historia')}</span>
          </div>
        </div>
      `;
    }).join('');

    box.innerHTML = sagaBarHtml + cardsHtml;
    box.querySelectorAll('[data-vn-saga]').forEach(el => {
      el.addEventListener('click', () => {
        activeSagaId = el.dataset.vnSaga;
        playSFX?.('click');
        renderChaptersGrid();
      });
    });
    box.querySelectorAll('[data-vn-ch]').forEach(el => {
      el.addEventListener('click', () => openChapter(el.dataset.vnCh));
    });
  }

  document.addEventListener('DOMContentLoaded', renderChaptersGrid);
  window.StoryVN = { render: renderChaptersGrid, openChapter, onDuelFinished };
})();
