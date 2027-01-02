# Duel World — Guia Técnico de Layout & HUD (Referência para IAs)

> **Versão atual do projeto:** `v20270102a`
> **Repositório:** `https://github.com/Libinhaa/duel-world` (`main`)
> **Produção (Render):** `https://duelworld-api.onrender.com` (Service ID: `srv-dcc5lvvavr4c738653p0`)
> **Idioma de comunicação com o dono:** Português (BR). Interface multi-idioma (`en`, `pt-BR`, `es`) via `web/i18n.js`.

Este documento descreve **exatamente como o layout atual do Duel World está estruturado**, suas convenções de CSS, assets, módulos JS, regras obrigatórias de UI e armadilhas conhecidas — pronto para qualquer outro modelo de IA continuar trabalhando sem quebrar o visual ou a lógica.

---

## 1. Direção de Arte Atual — *Sovereign Cartouche & Basalt*

O jogo adota uma estética **TCG clássico sombrio / basalto fosco + latão antigo** (inspirada em *Master Duel* / relíquias egípcias sóbrias, **sem** neon excessivo nem aspecto genérico de IA).

### Fontes carregadas ([web/index.html](web/index.html))
- **Display / Títulos:** `Cinzel Decorative`, `Cinzel`, `Spectral SC`
- **UI / Texto:** `Plus Jakarta Sans`, `Cormorant Garamond`
- **Números / Stats / Timers:** `Chakra Petch` (tabular-nums)

### Tokens CSS base (`:root` em [web/styles.css](web/styles.css))
| Token | Valor base | Uso |
|---|---|---|
| `--bg` | `#050811` | Fundo global |
| `--obsidian` | `rgba(11, 16, 31, 0.86)` | Fundo translúcido dos painéis |
| `--steel` | `rgba(19, 28, 51, 0.92)` | Superfícies secundárias |
| `--border-gold` | `rgba(245, 185, 53, 0.45)` | Bordas metálicas douradas |
| `--border-cyan` | `rgba(56, 189, 248, 0.35)` | Destaques secundários |
| `--text` | `#eef3ff` | Texto principal |
| `--muted` | `#8ea1c7` | Texto secundário |
| `--gold` / `--gold-bright` | `#f5b935` / `#fde047` | Acentos e botões principais |
| `--cyan` / `--cyan-deep` | `#38bdf8` / `#0284c7` | Ações alternativas / links |
| `--green` | `#22c55e` | Disponível / vitória / voto pronto |
| `--red` | `#ef4444` | Perigo / derrota / logout |
| `--purple` | `#a855f7` | Raridades altas / eventos |

> ⚠️ **Atenção:** `web/styles.css` possui **~4.713 linhas** e usa overrides progressivos no final do arquivo para aplicar o acabamento *Sovereign Cartouche & Basalt*. Antes de alterar `.chamfer-panel`, `.cur-plate`, `.side-btn` ou `.hud-topbar`, **sempre pesquise a última ocorrência** no arquivo.

### Armadilha conhecida de CSS
- **NUNCA** use o shorthand `background:` em `.chamfer-panel` quando houver camadas de `background-image` decorativa de cantos — o shorthand reseta `background-repeat` e gera uma grade repetida. Use sempre propriedades explícitas: `background-color`, `background-image`, `background-size`, `background-repeat: no-repeat`.

---

## 2. Regras Obrigatórias do Projeto (NÃO QUEBRAR)

1. **Modais de confirmação sempre no topo absoluto:**
   - `#dwConfirmModal` e `.dw-confirm-top` têm `z-index: 2147483000 !important` e são sempre reanexados no final de `document.body` via `dwConfirm()` / `dwPrompt()`.
2. **Economia TCG pura (SEM Foil `+ATK` e SEM Essência/ESS):**
   - Toda menção, ícone, custo e recompensa de `Shadow Essence` / `Essência` / `ESS` foi **removida** do jogo (`v20261225e`).
   - As moedas ativas são apenas: **DP (Duel Points)**, **SC (Soul Crystals)** e **Dust / CP (Card Dust)**.
   - Sem bônus `+5% ATK` de Foil nos duelos.
3. **Chat apenas como balão flutuante (`v20261225h`):**
   - **Não existe** botão de chat na barra superior (`#hudChatToggleBtn` foi removido).
   - O chat vive exclusivamente no balão flutuante **`#floatingChatRestoreFab`** (`right: 18px; bottom: 58px; z-index: 94`), que minimiza/fecha sempre de volta para a mesma posição e fica oculto na tela de login (`body:has(#gameShell.hidden)`).
4. **Sidebar minimizada:**
   - Largura colapsada de `68px`, ícones PNG de latão centralizados em botões `44×44`.
   - Estado ativo usa borda dourada translúcida (sem fundo amarelo chapado atrás dos PNGs).
5. **Versionamento / Cache-busting obrigatório em TODA alteração de frontend:**
   - Sempre incrementar a versão (próxima após `20261225o` → `20261225p`) simultaneamente em:
     1. `backend/cmd/server/main.go` (`version` e topo do `changelog`)
     2. `web/updates.js` (`CLIENT_VERSION`)
     3. `web/index.html` (`styles.css?v=`, `#changelogVerBadge` e todos os `<script src="...?v=">`)
6. **Tela de resultado (`#duelOutcomeOverlay`):**
   - Fica em `z-index: 40`, acima do tabuleiro e efeitos (`CardFX` / `PhaseFlash`).
   - Fecha automaticamente ao zerar o countdown no modo AUTO e também sempre que `renderManualBoard()` ou `pollBgArenaAuto()` renderizam um duelo ativo (`!finished`).
   - Contagem regressiva usa **`next_duel_in_ms`** relativo do servidor (limitado a `0..5000ms`), nunca confiando apenas no relógio local do cliente.

---

## 3. Estrutura da Tela & Navegação

### A. Tela de Login / Cadastro (`#authSection`)
- Emblem flutuante + Logo `DUEL WORLD` + seletor de idioma (`#authLangBtn`).
- Painel `#authForm` com abas `NEW DUELIST` / `SIGN IN`.
- Painel `#authForm` com abas `NEW DUELIST` / `SIGN IN` e checkbox **`#authRemember` ("Lembrar e-mail e senha para o próximo acesso")** com suporte a `PasswordCredential`. *(Botão de convidado e checkbox de conta Alt foram removidos em `v20261225n`.)*
- Convites `?ref=criador` são capturados por `web/growth.js` e salvos em `localStorage` (`dw_pending_ref_v1`).

### B. Barra Superior (`header.hud-topbar.ygo-hud`)
Ordem da esquerda para a direita:
1. **Identidade:** avatar circular com anel de XP (`#hudXPRing`), badge de nível (`#hudLevelBadge`), nome (`#hudUser`), `#hudDuelistId`, chip de guilda (`#hudGuildChip`) e barra de XP (`#hudXPBar`).
2. **Placa de Rank:** `#hudRankBox` (`#hudRankIcon`, `#hudRank`, `#hudRP`). *(Apenas PvP conta para rank/RP.)*
3. **Carteira (Currency Plates):** DP (`#hudDP`), SC (`#hudSC`) e Dust/CP (`#hudDust`).
4. **Ações rápidas / Ícones:**
   - Botão **VIP** (`#hudVipBtn`) e **Battle Pass** (`#hudPassBtn`)
   - Dropdown de idioma (`#langBtn` / `#langMenu`)
   - `#hudSfxBtn` (🔇/🔊 som)
   - `#hudGrowthBtn` (🎁 Vote & Ganhe, Cupons, Indicação & Vincular Conta de Convidado — exibe ponto verde pulsante `.dw-vote-dot` quando há voto disponível no TopIdle ou IdleHub)
   - `#hudChangelogBtn` (📜 notas de atualização)
   - `#hudSettingsBtn` (⚙️ configurações e timers)
   - `#hudBellBtn` (🔔 feed de atividade / `#activityDrawer`)
   - `#hudRefreshBtn` (🔄 sync HUD)
   - `#logoutBtn` (⏻ logout)
   - *(Sem botão de Tutorial e sem botão de Chat na topbar.)*

### C. Barra Lateral (`aside.sidebar`) — 16/16 Ícones PNG de Latão

| Grupo | `data-tab` | Seção DOM | Rótulo | Ícone (`web/assets/ui/`) |
|---|---|---|---|---|
| **JOGAR** | `farm` | `#tab-farm` | Arena | `icon-arena.png` |
| **JOGAR** | `campaign` | `#tab-campaign` | Story | `icon-story.png` |
| **JOGAR** | `tower` | `#tab-tower` | Tower | `icon-tower.png` |
| **JOGAR** | `raid` | `#tab-raid` | Raid | `icon-raid.png` |
| **JOGAR** | `puzzles` | `#tab-puzzles` | Academy | `icon-academy.png` |
| **JOGAR** | `pvp` | `#tab-pvp` | PvP | `icon-pvp.png` |
| **JOGAR** | `missions` | `#tab-missions` | Quests | `icon-quests.png` |
| **CARTAS** | `collection` | `#tab-collection` | Binder | `icon-binder.png` |
| **CARTAS** | `backpack` | `#tab-backpack` | Backpack | `icon-backpack.png` |
| **CARTAS** | `decks` | `#tab-decks` | Decks | `icon-decks.png` |
| **CARTAS** | `cards` | `#tab-cards` | Cards | `icon-cards.png` |
| **SOCIAL** | `guilds` | `#tab-guilds` | Guild | `icon-guild.png` |
| **SOCIAL** | `friends` | `#tab-friends` | Friends | `icon-friends.png` |
| **SOCIAL** | `tournaments` | `#tab-tournaments` | Cups | `icon-cups.png` |
| **SOCIAL** | `market` | `#tab-market` | Market | `icon-market.png` |
| **SOCIAL** | `store` | `#tab-store` | Shop | `icon-shop.png` |

*(Existe ainda `#tab-duelists` no HTML como seção interna de duelistas; `#tab-idlefarm` e todo o sistema de Farm Offline foram removidos em `v20270102c`.)*

### D. Destaques de Layout por Tela
- **Arena (`#tab-farm` — reorganizada em 4 cantos inspirada no YGOIdle em `v20270102a`):**
  - **Canto Superior Esquerdo:** fita de Rival / Dificuldade / Duelo + toggle `[Idle | Jogar]` e seletor de velocidade (`1x / 2x`, `v20270102b`).
  - **Topo Central:** pílula das 6 fases (`DP`, `SP`, `MP1`, `BP`, `MP2`, `EP`).
  - **Canto Superior Direito / Inferior Esquerdo:** placas de Oponente e Jogador (mão + barra de LP segmentada em 10 blocos) + ticker de histórico abrindo `#duelLogModal`.
  - **Centro:** playmat 3D simétrico 2×7 com rio central brilhante, cartas em DEF/Set rotacionadas `90°`, badges `⚔ ATK / 🛡 DEF` e **setas SVG animadas de alvo e efeito** (`web/card_fx.js`).
  - **Meio Esquerdo:** Inspetor de Carta horizontal em 2 colunas; **Base Central:** mão em leque + popover de Extra Deck; **Canto Inferior Direito:** dock de comandos de turno.
- **História (`#tab-campaign`):** Visual Novel (`web/story_vn.js`) com 3 sagas jogáveis (24 capítulos) + roadmap bloqueado (`GX`, `5D's`, `ZEXAL`).
- **Fichário (`#tab-collection`):** manuseio físico (`web/binder.js`) com busca em tempo real, 8 filtros, drag-and-drop, setas `◀ ▶`, fixar/resetar ordem salva por conta no `localStorage`.
- **Mochila (`#tab-backpack`):** exibe boosts ativos e itens (`web/backpack.js`).
- **Códice (`#tab-cards`):** filtrado estritamente para `editions.is_unlocked = TRUE`.
- **Loja (`#tab-store`):** barra de carteira fixa no topo, ordem de destaque: **1º Soul Crystals (com Mini Pack mín. 50 SC — R$ 2,50 / US$ 0,49)** → **2º VIP & Passe** → **3º Boosters** → **4º Itens**. Quadro de transparência lado a lado com probabilidades reais do **Slot 5 (DP vs SC)**:
  - **DP (F2P):** Rara `76%` / Super `17%` / Ultra `5,8%` / Secreta `1,2%`
  - **SC (Premium):** Rara `48%` / Super `33%` / Ultra `15%` / Secreta `4%`
  - Compra direta de SC abre o modal de carrinho (`web/store_cart.js`) para escolher **Pix vs Cartão** (BRL) ou **Card vs PayPal** (USD).
- **Modais / Janelas Flutuantes:**
  - `#floatingChatWindow` + `#floatingChatRestoreFab` (chat global/trade/guild/dm, arrastável e redimensionável)
  - `#floatingDuelModal` (duelos de História / Torre / Raid / Academy)
  - `#packOpener` (`web/pack_opener.js` — abertura animada de 1 ou múltiplos boosters)
  - `#dwGrowthModal` (`web/growth.js` — Vote & Ganhe, Cupons, Indicação e Vincular Conta de Convidado)
  - `#changelogModal` (`web/updates.js` — notas de versão + botão Hard Refresh)
  - `#tournamentBracketModal` (`web/tournaments.js`)
  - `#dwConfirmModal` (sempre acima de tudo: `z-index: 2147483000 !important`)

---

## 4. Inventário Completo de Assets (`web/assets/`)

### Imagens principais
- `assets/app-icon.jpg`
- `assets/arena-playmat.jpg` *(basalto fosco + escaravelho de latão antigo, 1600×900)*
- `assets/bg-arena.jpg`
- `assets/booster-pack.jpg`
- `assets/card-back.jpg`
- `assets/duelist-emblem.jpg`
- `assets/hud-banner-bg.jpg`
- `assets/mode-campaign.jpg`
- `assets/mode-market.jpg`
- `assets/mode-raid.jpg`
- `assets/mode-tower.jpg`

### Ícones & Retratos de UI (`web/assets/ui/`)
- **Moedas / Medallions:** `dp-coin.png`, `sc-crystal.png`, `dust-vial.png`, `vs-medallion.png`
- **Ícones da Sidebar (16/16 completos):** `icon-arena.png`, `icon-story.png`, `icon-tower.png`, `icon-raid.png`, `icon-academy.png`, `icon-pvp.png`, `icon-quests.png`, `icon-binder.png`, `icon-backpack.png`, `icon-decks.png`, `icon-cards.png`, `icon-guild.png`, `icon-friends.png`, `icon-cups.png`, `icon-market.png`, `icon-shop.png`
- **Retratos editoriais de perfil:** `portrait-strategist.jpg`, `portrait-rival.jpg`, `portrait-veteran.jpg`, `portrait-shadow.jpg`

---

## 5. Mapa de Módulos JavaScript (`web/`)

| Arquivo | Tamanho | Responsabilidade |
|---|---|---|
| `app.js` | ~193 KB | Core do jogo, auth, guest login, HUD, Arena, `renderManualBoard`, `pollBgArenaAuto`, mercado, trocas, craft/evolve |
| `i18n.js` | ~136 KB | Traduções EN / PT-BR / ES e logs de duelo |
| `story_vn.js` | ~51 KB | Modo História Visual Novel (3 sagas / 24 capítulos) |
| `social.js` | ~36 KB | Guilds, amigos, feed e **janela/balão flutuante de chat** |
| `deckmgr.js` | ~34 KB | Construtor de decks |
| `pve.js` | ~34 KB | Torre, Raid, Academy, Sweep e duelistas do anime |
| `tutorial.js` | ~31 KB | Guia/academia interativa |
| `store_cart.js` | ~30 KB | Carrinho, checkout Pix/Cartão/PayPal, pedidos e polling |
| `pack_opener.js` | ~28 KB | Animação flutuante de abertura de 1 ou múltiplos boosters |
| `profile.js` | ~26 KB | Perfil de jogador e seleção dos 4 retratos editoriais |
| `binder.js` | ~19 KB | Fichário físico com filtros, busca e drag-and-drop |
| `livepvp.js` | ~15 KB | PvP ao vivo (WebSocket) |
| `battlepass.js` | ~14 KB | Passe de Batalha |
| `timers.js` | ~11 KB | Timers e badges de modos ativos |
| `growth.js` | ~11 KB | Vote & Ganhe (TopIdle/IdleHub), cupons, `?ref=`, bind de convidado e ponto verde no HUD |
| `vip.js` | ~10 KB | Centro VIP |
| `shop_carousel.js` | ~10 KB | Vitrine de itens/boosts da loja |
| `arena_controls.js` | ~9 KB | Controles estilizados da Arena (rival, dificuldade, velocidade 1x/2x) |
| `floating_duel.js` | ~9 KB | Modal flutuante de duelos especiais |
| `tournaments.js` | ~8 KB | Torneios e bracket |
| `backpack.js` | ~6 KB | Menu Mochila |
| `fx.js` | ~6 KB | SFX e efeitos de duelo |
| `card_fx.js` | ~9 KB | Animações de embaralhar (`shuffle`), comprar cartas (`draw`) e **setas SVG de alvo/efeito** (`arrow` / `previewArrow`) |
| `updates.js` | ~5 KB | Detecção de versão, Hard Refresh e modal de changelog |
| `single_tab.js` | ~5 KB | Proteção de aba única por conta (com `sessionStorage`) |

---

## 6. Checklist Rápido Antes de Fazer Deploy de UI

1. Rodar `node --check web/<arquivos-alterados>.js`.
2. Se mexer em backend Go: `go test ./internal/...` e `go build -o NUL ./cmd/server`.
3. Atualizar versão nos 4 lugares (`backend/cmd/server/version.go`, `backend/cmd/server/changelog.json`, `web/updates.js`, `web/index.html`).
4. Garantir que nenhum `dwConfirm` fique atrás de outro modal e que nenhuma menção a `ESS` / `Essência` ou `Farm Offline` reapareça.
5. Fazer `git push origin main` e disparar o deploy no Render.
