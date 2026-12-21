// ==================== VISUAL NOVEL STORY MODE (DUELIST KINGDOM SAGA • 7 CHAPTERS) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const langKey = () => {
    const l = (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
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

  const CHAPTERS = [
    {
      id: 'ch1', num: 1, duelistId: 'mokuba-kaiba', difficulty: 'normal',
      rival: 'Mokuba Kaiba', icon: '🍔', accent: '#f59e0b',
      bg: 'linear-gradient(135deg, rgba(180,83,9,0.55), rgba(12,10,8,0.96) 62%, rgba(56,189,248,0.22))',
      title: { en: 'Island of the Kingdom', pt: 'A Ilha do Reino', es: 'La Isla del Reino' },
      subtitle: { en: 'Chapter 1 • First Duel', pt: 'Capítulo 1 • Primeiro Duelo', es: 'Capítulo 1 • Primer Duelo' },
      lines: [
        { s: 'NARRATOR', i: '⛵', en: 'The ferry docks at Duelist Kingdom. Waves crash against the cliffs as golden banners flutter over the island.', pt: 'O navio atraca no Reino dos Duelistas. As ondas batem nos penhascos enquanto bandeiras douradas tremulam sobre a ilha.', es: 'El barco atraca en el Reino de los Duelistas bajo banderas doradas.' },
        { s: 'Mokuba Kaiba', i: '🍔', en: 'Hey, newcomer! Think you can survive on this island? My brother Seto runs the real game!', pt: 'Ei, novato! Acha mesmo que aguenta sobreviver nesta ilha? Meu irmão Seto é quem manda no jogo de verdade!', es: '¡Oye, novato! ¿Crees que puedes sobrevivir en esta isla?' },
        { s: 'Mokuba Kaiba', i: '🍔', en: 'First, prove you deserve your Star Chips against my deck!', pt: 'Primeiro, prove que merece suas Estrelas contra o meu deck!', es: '¡Primero demuestra que mereces tus Estrellas contra mi mazo!' },
      ],
      choice: {
        prompt: { en: 'How do you answer Mokuba?', pt: 'Como você responde a Mokuba?', es: '¿Cómo respondes a Mokuba?' },
        a: { label: { en: 'Show me what you got!', pt: 'Mostre o que você tem!', es: '¡Muéstrame lo que tienes!' }, reply: { en: 'Heh! I like your confidence. Get ready!', pt: 'Hehe! Gostei da confiança. Se prepare!', es: '¡Jeje! Me gusta tu confianza. ¡Prepárate!' } },
        b: { label: { en: 'Where is Seto Kaiba?', pt: 'Onde está Seto Kaiba?', es: '¿Dónde está Seto Kaiba?' }, reply: { en: 'Beat me first if you want to earn his attention!', pt: 'Me vença primeiro se quiser chamar a atenção dele!', es: '¡Vénceme primero si quieres su atención!' } },
      },
      win: { en: 'Whoa! You actually beat me! Fine... keep going toward the castle!', pt: 'Uau! Você realmente me venceu! Tudo bem... continue rumo ao castelo!', es: '¡Guau! Me venciste. ¡Sigue hacia el castillo!' },
      lose: { en: 'Haha! Told you this island is tough! Fix your deck and try again!', pt: 'Haha! Eu avisei que essa ilha é difícil! Ajuste seu deck e tente de novo!', es: '¡Jaja! Te dije que la isla era dura. ¡Inténtalo otra vez!' },
    },
    {
      id: 'ch2', num: 2, duelistId: 'rex-raptor', difficulty: 'normal',
      rival: 'Rex Raptor', icon: '🦖', accent: '#22c55e',
      bg: 'linear-gradient(135deg, rgba(21,128,61,0.55), rgba(12,10,8,0.96) 62%, rgba(234,179,8,0.18))',
      title: { en: 'Jurassic Fury', pt: 'Fúria Jurássica', es: 'Furia Jurásica' },
      subtitle: { en: 'Chapter 2 • Ancient Forest', pt: 'Capítulo 2 • Floresta Antiga', es: 'Capítulo 2 • Bosque Antiguo' },
      lines: [
        { s: 'NARRATOR', i: '🌿', en: 'Deep inside the misty forest, the ground trembles under heavy footsteps.', pt: 'No fundo da floresta enevoada, o chão treme com passos pesados.', es: 'En lo profundo del bosque brumoso, la tierra tiembla.' },
        { s: 'Rex Raptor', i: '🦖', en: 'Stand aside! My Dinosaurs stomp every weak deck that enters this forest!', pt: 'Sai da frente! Meus Dinossauros esmagam qualquer deck fraco que entra nesta floresta!', es: '¡Apártate! ¡Mis Dinosaurios aplastan a todos aquí!' },
      ],
      choice: {
        prompt: { en: 'Choose your stance:', pt: 'Escolha sua postura:', es: 'Elige tu postura:' },
        a: { label: { en: 'Strategy beats brute force.', pt: 'Estratégia vence força bruta.', es: 'La estrategia vence la fuerza.' }, reply: { en: 'Big words! Wait till Serpent Night Dragon roars!', pt: 'Boas palavras! Espere até meu Dragão rugir!', es: '¡Buenas palabras! ¡Ya verás a mi Dragón!' } },
        b: { label: { en: 'Bring out your strongest!', pt: 'Traga o seu mais forte!', es: '¡Saca a tu mejor monstruo!' }, reply: { en: 'Now you are talking! Prepare to get flattened!', pt: 'Agora sim! Prepare-se para ser esmagado!', es: '¡Así se habla! ¡Prepárate!' } },
      },
      win: { en: 'No way! My Dinosaurs... defeated?! Take the path to the cliffs!', pt: 'Não pode ser! Meus Dinossauros... derrotados?! Siga para os penhascos!', es: '¡No puede ser! ¡Mis Dinosaurios fueron derrotados!' },
      lose: { en: 'King of Dinosaurs still rules the forest! Come back stronger!', pt: 'O Rei dos Dinossauros ainda manda na floresta! Volte mais forte!', es: '¡El Rey de los Dinosaurios sigue reinando!' },
    },
    {
      id: 'ch3', num: 3, duelistId: 'mai-valentine', difficulty: 'normal',
      rival: 'Mai Valentine', icon: '🦅', accent: '#ec4899',
      bg: 'linear-gradient(135deg, rgba(157,23,77,0.52), rgba(12,10,8,0.96) 62%, rgba(244,210,122,0.18))',
      title: { en: 'Wings of the Harpie', pt: 'Asas da Harpia', es: 'Alas de la Arpía' },
      subtitle: { en: 'Chapter 3 • Sky Cliffs', pt: 'Capítulo 3 • Penhascos do Vento', es: 'Capítulo 3 • Acantilados del Viento' },
      lines: [
        { s: 'NARRATOR', i: '🌬️', en: 'High above the clouds, sharp winds sweep across a cliffside dueling arena.', pt: 'No alto das nuvens, ventos cortantes atravessam a arena nos penhascos.', es: 'En lo alto de los acantilados, el viento sopla fuerte.' },
        { s: 'Mai Valentine', i: '🦅', en: 'Darling, you made it this far? Let us see if you can dance with my Harpie Ladies!', pt: 'Querido, chegou até aqui? Vamos ver se consegue acompanhar minhas Harpias!', es: '¿Llegaste hasta aquí? ¡Veamos si puedes con mis Arpías!' },
      ],
      choice: {
        prompt: { en: 'Your reply to Mai:', pt: 'Sua resposta para Mai:', es: 'Tu respuesta a Mai:' },
        a: { label: { en: 'I never underestimate a rival.', pt: 'Nunca subestimo um rival.', es: 'Nunca subestimo a un rival.' }, reply: { en: 'Smart! That makes this duel even more fun.', pt: 'Esperto! Isso torna o duelo ainda mais divertido.', es: '¡Listo! Esto será muy divertido.' } },
        b: { label: { en: 'My deck will clear the skies!', pt: 'Meu deck vai limpar os céus!', es: '¡Mi mazo despejará los cielos!' }, reply: { en: 'Confident, aren’t we? Let’s duel!', pt: 'Confiante, hein? É hora do duelo!', es: '¡Confiado! ¡A jugar!' } },
      },
      win: { en: 'Impressive... you truly earned my respect. Watch out near the coast!', pt: 'Impressionante... você conquistou meu respeito. Cuidado perto da costa!', es: 'Impresionante... ¡te ganaste mi respeto!' },
      lose: { en: 'Better luck next time, darling. My Harpies own the sky!', pt: 'Mais sorte na próxima! Minhas Harpias dominam o céu!', es: '¡Más suerte la próxima vez!' },
    },
    {
      id: 'ch4', num: 4, duelistId: 'mako-tsunami', difficulty: 'normal',
      rival: 'Mako Tsunami', icon: '🌊', accent: '#0ea5e9',
      bg: 'linear-gradient(135deg, rgba(3,105,161,0.58), rgba(10,12,16,0.96) 62%, rgba(56,189,248,0.22))',
      title: { en: 'Deep Ocean Tide', pt: 'Mares Profundos', es: 'Marea del Océano' },
      subtitle: { en: 'Chapter 4 • Midnight Coast', pt: 'Capítulo 4 • Costa da Meia-Noite', es: 'Capítulo 4 • Costa de Medianoche' },
      lines: [
        { s: 'NARRATOR', i: '🌊', en: 'Moonlight reflects off the surging tide as a lone fisherman blocks the shoreline.', pt: 'O luar reflete na maré agitada enquanto um pescador solitário bloqueia a praia.', es: 'La luna se refleja en las olas junto al pescador.' },
        { s: 'Mako Tsunami', i: '🌊', en: 'Respect the ocean, duelist! Beneath these waves hide legends no land-dweller expects!', pt: 'Respeite o oceano, duelista! Sob essas ondas vivem lendas que ninguém espera!', es: '¡Respeta el océano, duelista!' },
      ],
      choice: {
        prompt: { en: 'Facing the ocean tide:', pt: 'Diante da maré:', es: 'Ante la marea:' },
        a: { label: { en: 'I honor your spirit!', pt: 'Eu respeito seu espírito!', es: '¡Honro tu espíritu!' }, reply: { en: 'A worthy foe! May the best tide win!', pt: 'Um oponente digno! Que vença a melhor maré!', es: '¡Un rival digno! ¡A luchar!' } },
        b: { label: { en: 'No wave can stop me!', pt: 'Nenhuma onda vai me parar!', es: '¡Ninguna ola me detendrá!' }, reply: { en: 'Then brace yourself for the storm!', pt: 'Então se prepare para a tempestade!', es: '¡Prepárate para la tormenta!' } },
      },
      win: { en: 'The sea calms before you... Go! Your true rivals await ahead.', pt: 'O mar se acalma diante de você... Vá! Seus verdadeiros rivais esperam adiante.', es: 'El mar se calma... ¡tus verdaderos rivales te esperan!' },
      lose: { en: 'Never underestimate the power of the seven seas!', pt: 'Nunca subestime o poder dos sete mares!', es: '¡Nunca subestimes los siete mares!' },
    },
    {
      id: 'ch5', num: 5, duelistId: 'joey-wheeler', difficulty: 'hard',
      rival: 'Joey Wheeler', icon: '🔥', accent: '#f97316',
      bg: 'linear-gradient(135deg, rgba(194,65,12,0.55), rgba(12,10,8,0.96) 62%, rgba(244,210,122,0.22))',
      title: { en: 'Trial of Friendship', pt: 'O Desafio da Amizade', es: 'Prueba de Amistad' },
      subtitle: { en: 'Chapter 5 • Castle Gate', pt: 'Capítulo 5 • Portões do Castelo', es: 'Capítulo 5 • Puertas del Castillo' },
      lines: [
        { s: 'NARRATOR', i: '🔥', en: 'Torchlight blazes in front of Pegasus’s colossal castle gates.', pt: 'Tochas iluminam a entrada colossal do castelo de Pegasus.', es: 'Las antorchas iluminan las puertas del castillo.' },
        { s: 'Joey Wheeler', i: '🔥', en: 'Yo! You made it to the finals too? Let’s give it everything we’ve got — no holding back!', pt: 'E aí! Você também chegou às finais? Vamos com tudo — sem segurar nada!', es: '¡También llegaste a las finales! ¡Démoslo todo!' },
      ],
      choice: {
        prompt: { en: 'Before drawing your hand:', pt: 'Antes de comprar sua mão:', es: 'Antes de robar tu mano:' },
        a: { label: { en: 'May the best duelist win!', pt: 'Que vença o melhor duelista!', es: '¡Que gane el mejor!' }, reply: { en: 'Count on it! Watch my Red-Eyes shine!', pt: 'Pode apostar! Veja meu Olhos Vermelhos brilhar!', es: '¡Cuenta con ello! ¡Mira a mi Ojos Rojos!' } },
        b: { label: { en: 'Let’s test our true limits!', pt: 'Vamos testar nossos limites!', es: '¡Probemos nuestros límites!' }, reply: { en: 'Aw yeah! IT’S TIME TO DUEL!', pt: 'Isso aí! É HORA DO DUELO!', es: '¡Así se habla! ¡ES HORA DEL DUELO!' } },
      },
      win: { en: 'Man, what a duel! Go take down Kaiba and Pegasus for both of us!', pt: 'Cara, que duelo incrível! Vá derrotar Kaiba e Pegasus por nós dois!', es: '¡Qué gran duelo! ¡Derrota a Kaiba y Pegasus!' },
      lose: { en: 'Haha! Got lucky on that roll! Run it back whenever you’re ready!', pt: 'Haha! Dei sorte nessa! Vamos uma revanche quando quiser!', es: '¡Jaja! ¡Revancha cuando quieras!' },
    },
    {
      id: 'ch6', num: 6, duelistId: 'seto-kaiba', difficulty: 'hard',
      rival: 'Seto Kaiba', icon: '🐉', accent: '#38bdf8',
      bg: 'linear-gradient(135deg, rgba(29,78,216,0.58), rgba(8,10,16,0.97) 62%, rgba(56,189,248,0.28))',
      title: { en: 'The Eternal Rival', pt: 'O Rival Eterno', es: 'El Rival Eterno' },
      subtitle: { en: 'Chapter 6 • Rooftop Arena', pt: 'Capítulo 6 • Arena do Terraço', es: 'Capítulo 6 • Arena de la Azotea' },
      lines: [
        { s: 'NARRATOR', i: '⚡', en: 'Lightning splits the sky above the towering castle parapet. Seto Kaiba stands unmoving.', pt: 'Raios cortam o céu sobre o topo do castelo. Seto Kaiba aguarda em silêncio.', es: 'Relámpagos cruzan el cielo. Seto Kaiba te espera.' },
        { s: 'Seto Kaiba', i: '🐉', en: 'Only one duelist belongs at the top. Kneel before the unmatched power of my Blue-Eyes White Dragon!', pt: 'Só existe espaço para um duelista no topo. Testemunhe o poder invencível do meu Dragão Branco de Olhos Azuis!', es: '¡Solo hay espacio para uno en la cima! ¡Mira a mi Dragón Blanco de Ojos Azules!' },
      ],
      choice: {
        prompt: { en: 'How do you face Kaiba?', pt: 'Como você encara Kaiba?', es: '¿Cómo enfrentas a Kaiba?' },
        a: { label: { en: 'I believe in the heart of the cards.', pt: 'Eu confio no coração das cartas.', es: 'Confío en el corazón de las cartas.' }, reply: { en: 'Pathetic fairy tales! Show me real power!', pt: 'Contos de fadas patéticos! Mostre poder de verdade!', es: '¡Cuentos patéticos! ¡Muéstrame poder real!' } },
        b: { label: { en: 'Blue-Eyes won’t stop me.', pt: 'Seu Dragão não vai me parar.', es: 'Tu Dragón no me detendrá.' }, reply: { en: 'Arrogant fool! Duel!', pt: 'Tolo arrogante! Comece o duelo!', es: '¡Necio arrogante! ¡A luchar!' } },
      },
      win: { en: 'Impossible...! Enjoy this victory while it lasts. Pegasus awaits inside.', pt: 'Impossível...! Aproveite essa vitória enquanto dura. Pegasus espera lá dentro.', es: '¡Imposible...! Pegasus te espera adentro.' },
      lose: { en: 'Third-rate duelist with a fourth-rate deck. Try again!', pt: 'Duelista de terceira categoria com um deck de quarta. Tente de novo!', es: '¡Duelista de tercera! ¡Inténtalo de nuevo!' },
    },
    {
      id: 'ch7', num: 7, duelistId: 'maximillion-pegasus', difficulty: 'shadow',
      rival: 'Maximillion Pegasus', icon: '👁️', accent: '#c084fc',
      bg: 'linear-gradient(135deg, rgba(126,34,206,0.58), rgba(10,6,14,0.97) 60%, rgba(244,210,122,0.28))',
      title: { en: 'Castle of Pegasus', pt: 'O Castelo de Pegasus', es: 'El Castillo de Pegasus' },
      subtitle: { en: 'Chapter 7 • Saga Finale', pt: 'Capítulo 7 • Final da Saga', es: 'Capítulo 7 • Final de la Saga' },
      lines: [
        { s: 'NARRATOR', i: '👁️', en: 'The golden doors of the throne room swing open. A shimmering Millennium Eye gleams in the dark.', pt: 'As portas douradas da sala do trono se abrem. O Olho do Milênio brilha na escuridão.', es: 'Las puertas doradas se abren. El Ojo del Milenio brilla.' },
        { s: 'Maximillion Pegasus', i: '👁️', en: 'Marvelous, simply marvelous! You conquered my entire island. Now face the creator of Duel Monsters himself!', pt: 'Maravilhoso, simplesmente maravilhoso! Você conquistou toda a minha ilha. Agora enfrente o criador do Duelo de Monstros!', es: '¡Maravilloso! ¡Ahora enfrenta al creador de Duelo de Monstruos!' },
      ],
      choice: {
        prompt: { en: 'Final confrontation:', pt: 'Confronto final:', es: 'Confrontación final:' },
        a: { label: { en: 'Your reign ends tonight!', pt: 'Seu reinado acaba hoje!', es: '¡Tu reinado termina hoy!' }, reply: { en: 'Oh, how dramatic! Let the final duel begin!', pt: 'Oh, que dramático! Que comece o duelo final!', es: '¡Qué dramático! ¡Que comience el duelo final!' } },
        b: { label: { en: 'My spirit cannot be read!', pt: 'Você não pode ler o meu coração!', es: '¡No puedes leer mi mente!' }, reply: { en: 'Then prove it on the Duel Field!', pt: 'Então prove isso no campo de duelo!', es: '¡Pruébalo en el campo de duelo!' } },
      },
      win: { en: 'Bravo! A true Champion of Duelist Kingdom has risen! You have completed Season 1!', pt: 'Bravo! Um verdadeiro Campeão do Reino dos Duelistas nasceu! Você concluiu a Temporada 1!', es: '¡Bravo! ¡Has conquistado la Temporada 1!' },
      lose: { en: 'So close, my boy! Sharpen your deck and challenge the throne once more!', pt: 'Tão perto! Aprimore seu deck e desafie o trono novamente!', es: '¡Tan cerca! ¡Desafía el trono otra vez!' },
    },
  ];

  let activeCh = null;
  let stepIdx = 0;
  let choiceMade = false;
  let phase = 'intro'; // 'intro' | 'choice' | 'reply' | 'win' | 'lose'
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
      .vn-chapters-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: 12px; margin-bottom: 16px; }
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
      if (i >= text.length) {
        stopTyping();
      }
    }, 18);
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
      const nextCh = CHAPTERS.find(c => c.num === ch.num + 1);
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
      const nextCh = CHAPTERS.find(c => c.num === ch.num + 1);
      if (nextCh) openChapter(nextCh.id);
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
        window.openFloatingDuel(`📖 Cap. ${activeCh.num}: ${activeCh.title[lk]} • ${duel.opponent_name}`);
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
    const doneCount = CHAPTERS.filter(ch => cleared.has(ch.id)).length;
    const pill = $('vnProgressPill');
    const fill = $('vnProgressFill');
    if (pill) {
      pill.textContent = `${doneCount} / ${CHAPTERS.length} ${L('Cleared', 'Concluídos', 'Completados')}`;
    }
    if (fill) {
      fill.style.width = `${Math.round((doneCount / CHAPTERS.length) * 100)}%`;
    }
    box.innerHTML = CHAPTERS.map(ch => {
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
    box.querySelectorAll('[data-vn-ch]').forEach(el => {
      el.addEventListener('click', () => openChapter(el.dataset.vnCh));
    });
  }

  document.addEventListener('DOMContentLoaded', renderChaptersGrid);
  window.StoryVN = { render: renderChaptersGrid, openChapter, onDuelFinished };
})();
