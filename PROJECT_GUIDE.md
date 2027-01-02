# Duel World — Documento Mestre do Projeto (Atualizado até `v20270102d`)

> **Versão atual:** `v20270102d`
> **Repositório:** `https://github.com/Libinhaa/duel-world` (`main`)
> **Produção (Render — 24/7 `0.5c-512mb`):** `https://duelworld-api.onrender.com`
> **Render Service ID:** `srv-dcc5lvvavr4c738653p0`
> **Guia complementar de UI/Layout:** [LAYOUT_GUIDE.md](LAYOUT_GUIDE.md)

Este documento reúne o estado **completo e atualizado** de toda a arquitetura do Duel World (backend Go, banco PostgreSQL, pagamentos, webhooks, crescimento/onboarding, economia, segurança, arena de duelos e deploy) para continuidade em qualquer modelo de IA ou por qualquer desenvolvedor.

---

## 1. Stack & Arquitetura Geral

- **Backend:** Go + Fiber v2 + PostgreSQL (`pgxpool`) + Redis (`go-redis`)
- **Frontend:** HTML / CSS / Vanilla JS (zero build step, arquivos estáticos servidos pelo próprio Go com cache-busting `?v=YYYYMMDDx`)
- **Hospedagem:** Render Web Service (`srv-dcc5lvvavr4c738653p0`)
- **Multi-idioma:** `en`, `pt-BR`, `es` via `web/i18n.js`
- **Comunicação com o dono:** sempre em **Português (BR)**

### Pacotes internos (`backend/internal/`)
`account`, `admin`, `auth`, `battle`, `cards`, `db`, `farming`, `guild`, `market`, `monetization`, `pvp`, `social`, `tournament`, `trade`

### Estrutura de migrations (`backend/migrations/`, últimas 11)
- `029_arena_auto_slot.sql` — slot paralelo `arena_auto`
- `030_battle_pass_claims.sql` — tabela de resgates do Battle Pass
- `031_player_profiles.sql` — perfis de jogadores
- `032_profile_banners_showcase.sql` — banners e vitrine de perfil
- `033_separate_pve_pvp_stats.sql` — separa vitórias/derrotas de PvE e PvP (apenas PvP conta no rank)
- `034_store_orders.sql` — pedidos e itens da loja (`store_orders`, `store_order_items`, eventos)
- `035_order_payment_gateways.sql` — campos de Mercado Pago / PayPal nos pedidos
- `036_single_active_session.sql` — `active_session_id` para sessão única por conta
- `037_fix_duel_pass_claims_schema.sql` — correção do schema de resgates do Battle Pass
- `038_vote_and_referrals.sql` — `vote_logs`, `redeem_codes`, `redeem_code_claims`, `accounts.referred_by`
- `039_unique_player_cards.sql` — deduplicação e índice `UNIQUE (account_id, card_id, foil_level, is_tradeable)` em `player_cards`

---

## 2. Variáveis de Ambiente (Render)

> ⚠️ **NUNCA** commitar valores/segredos no Git. Editar sempre em:
> `https://dashboard.render.com/web/srv-dcc5lvvavr4c738653p0/env`

| Variável | Finalidade |
|---|---|
| `DATABASE_URL` | Conexão PostgreSQL |
| `SERVER_ENV` | Ambiente (`production` bloqueia pagamentos sandbox) |
| `PUBLIC_BASE_URL` | Base pública para callbacks/retornos (`https://duelworld-api.onrender.com`) |
| `MP_ACCESS_TOKEN` | Token do Mercado Pago (Pix + Checkout Pro Cartão BRL) |
| `MP_WEBHOOK_URL` | URL explícita do webhook Mercado Pago (`/api/v1/webhooks/mercadopago`) |
| `MP_TEST_PAYER_EMAIL` | *(Opcional)* E-mail de teste apenas se usando sandbox |
| `PAYPAL_CLIENT_ID` | Client ID do PayPal Orders v2 (USD) |
| `PAYPAL_CLIENT_SECRET` | Secret do PayPal Orders v2 (USD) |
| `PAYPAL_ENV` | `live` ou `sandbox` |
| `STRIPE_SECRET_KEY` / `STRIPE_WEBHOOK_SECRET` | Legado Stripe (desativado na loja em favor de MP + PayPal) |
| `TOPIDLE_VOTE_URL` / `TOPIDLE_WEBHOOK_SECRET` | Voto e validação do webhook TopIdle |
| `IDLEHUB_VOTE_URL` / `IDLEHUB_WEBHOOK_SECRET` | Voto e validação do webhook IdleHub |

*(Configurações extras recomendadas após validar compra real: manter `ALLOW_SANDBOX_PAYMENTS=false` em produção.)*

---

## 3. Autenticação, Sessão & Segurança

- **Registro / Login:** `POST /api/v1/auth/register`, `POST /api/v1/auth/login` (rate limiter: 15 req/min por IP).
- **Login de Convidado (removido em `v20261225n` / `v20261225o`):**
  - Botão de convidado, checkbox de conta Alt e rota pública `POST /api/v1/auth/guest` foram **removidos**.
  - Tela de login conta com **Lembrar e-mail e senha** (`dw_saved_creds_v1` + `PasswordCredential`).
- **Vincular Conta de Convidado legada (`v20261225a`):**
  - `GET /api/v1/me` retorna `is_guest: true/false`.
  - `POST /api/v1/auth/upgrade-guest` foi mantido apenas para contas convidadas antigas poderem vincular nick, e-mail real e senha **sem perder cartas, DP, SC, XP ou ranking**.
- **Sessão única por conta:**
  - `active_session_id` validado no `middleware.JWTAuth`.
  - `POST /api/v1/auth/logout` limpa `active_session_id` no banco e invalida o cache.
  - `single_tab.js` usa `sessionStorage` para evitar falso positivo após *Hard Refresh* de atualização.
- **Patch de segurança v2 (`duel_world_seguranca_v2.patch`):**
  - Verificação obrigatória de pagamento + `paidInFull` (moeda e valor exato).
  - Sandbox proibido em produção (`TestSandboxNeverInProduction`).
  - PayPal verificado/capturado via API antes da entrega.
- **Webhooks Públicos (`v20261225f` — CRÍTICO):**
  - Todos os webhooks **DEVEM** ser registrados **ANTES** de `p := api.Group("", middleware.JWTAuth(...))` em `backend/cmd/server/main.go`. No Fiber v2, grupo com prefixo vazio `""` intercepta rotas `api.*` registradas depois dele e devolvia `401 Unauthorized`.

---

## 4. Pagamentos, Carrinho & Webhooks

- **Fluxo Brasil (BRL):**
  - **Pix:** Mercado Pago `/v1/payments` com `X-Idempotency-Key` e QR Code embutido.
  - **Cartão Crédito/Débito (BRL):** Mercado Pago **Checkout Pro** (`/checkout/preferences`) — zero dado de cartão toca o nosso servidor.
- **Fluxo Internacional (USD):**
  - **PayPal Orders v2** (`/v2/checkout/orders`) com `NO_SHIPPING`.
- **Compra direta de Soul Crystals:** abre o modal de carrinho (`web/store_cart.js`) para o jogador escolher **Pix vs Cartão** (BRL) ou **Card vs PayPal** (USD).
- **Webhooks públicos:**
  - `POST /api/v1/webhooks/mercadopago`
  - `POST /api/v1/webhooks/paypal`
  - `POST /api/v1/webhooks/topidle`
  - `POST /api/v1/webhooks/idlehub`
  - `POST /api/v1/stripe/webhook`
- **Reconciliação automática (`v20261225f`):**
  - `GET /api/v1/store/orders/:id` verifica automaticamente pagamentos `awaiting_payment` do Mercado Pago direto na API; se `status == "approved"` e `paidInFull`, entrega na hora mesmo se o webhook tiver atrasado.
- **Destaques da Loja:** `1º Soul Crystals (Mini Pack mín. 50 SC — R$ 2,50 / US$ 0,49)` → `2º VIP & Passe` → `3º Boosters` → `4º Itens`.

---

## 5. Economia, Drops & Boosters

- **Economia TCG Pura (`v20261224l` + `v20261225e`):**
  - **Moedas ativas:** `DP` (Duel Points), `SC` (Soul Crystals) e `Dust / CP` (Card Dust).
  - **Removidos definitivamente:** `Shadow Essence / Essência / ESS` (UI, custos, recompensas e textos; coluna legada mantida apenas no DB para segurança de migração), bônus `+5% ATK` de Foil nos duelos e **Farm Offline / Expedição AFK** (`v20270102c` — o progresso automático ocorre exclusivamente via **Arena AUTO / AUTO BG**).
- **VIP Híbrido & Bônus Diário (`v20270101a`):**
  - Bônus diário grátis da loja: `+5 SC/dia`; presente diário VIP: `+250 DP, +75 Dust, +5 SC/dia`.
  - Passe **VIP 30 Dias + 150 SC Bônus (`vip_30d_direct`, R$ 24,90 / US$ 4,99)** por dinheiro real + passes em carteira (`7d = 200 SC`, `30d = 550 SC`, `90d = 1.350 SC`), com `+30% DP`, `+35% XP`, `+20% drops`, `AUTO` mais rápido e taxa reduzida de `2%` no Mercado.
- **Drops unificados (`backend/internal/battle/drops.go`):**
  - Todas as fontes de drop (incluindo Códice e Battle Pass) filtram estritamente `editions.is_unlocked = TRUE`.
- **Odds dos Boosters (`backend/internal/cards/economy.go` — `v20261225g`):**

| Slot | **Pacote DP (F2P)** | **Pacote SC (Cristais)** |
|---|---|---|
| **Slots 1–3** | 95% Comum / 5% Rara | 92% Comum / 8% Rara |
| **Slot 4 (Garantido)** | 93% Rara / 7% Super | 82% Rara / 18% Super |
| **Slot 5 (Destaque)** | 76% Rara / 17% Super / **5,8% Ultra** / **1,2% Secreta** | 48% Rara / 33% Super / **15% Ultra** / **4,0% Secreta** |

- Quadro de transparência na Loja (`web/index.html`) exibe exatamente esses valores lado a lado.

---

## 6. Arena de Duelos & AUTO Unificado

- **Worker de servidor (`backend/internal/battle/arena_auto.go`):**
  - `GET /api/v1/duels/pve/arena-auto/status` (`?include_duel=1` para espelhar ao vivo no tabuleiro).
  - `POST /api/v1/duels/pve/arena-auto/start` (recebe `zone_id`, `duelist_id`, `difficulty`, `speed`).
  - `POST /api/v1/duels/pve/arena-auto/stop`.
  - **`POST /api/v1/duels/pve/arena-auto/speed` (`v20270102b`):** altera a velocidade ao vivo durante a partida (apenas `1x` e `2x`, `4x` removido):
    - **1x (`280`, padrão):** `2400ms` (VIP: `1600ms`) • frontend `2200ms`
    - **2x (`160`):** `1500ms` (VIP: `960ms`) • frontend `1250ms`
- **Sem bug de 40s por relógio dessincronizado (`v20261225c`):**
  - Servidor envia **`next_duel_in_ms`** relativo (`0..5000ms`), eliminando o skew com `Date.now()`.
- **Tela de resultado (`v20261225d`):**
  - Fecha automaticamente ao zerar o countdown no AUTO e também sempre que um duelo ativo (`!finished`) é renderizado.
- **Setas visuais SVG (`v20261225i`):**
  - `web/card_fx.js` desenha curvas Bézier animadas para ataques, ataques diretos (mirando `#oppLPBar` / `#youLPBar`), magias (`DESTRÓI`, `+LP`, `BUFF`, `COMPRA`, `EFEITO`) e traps (`COUNTER`), além de prévia dourada tracejada ao passar o mouse em turno manual.
- **Ranking:** apenas duelos **PvP** contam para vitórias/derrotas/RP do ranking.
- **Preferências salvas:** duelista, dificuldade e velocidade salvos por conta em `localStorage`.

---

## 7. Crescimento, Aquisição & Comunidade (`web/growth.js`)

- **Vote & Ganhe:** TopIdle + IdleHub com cooldown, idempotência, `+150 DP`, extensão do buff `+50% XP` e **combo diário** (`+250 DP + 25 SC` votando nos dois).
- **Lembrete no HUD:** ponto verde pulsante (`.dw-vote-dot`) no ícone `🎁` (`#hudGrowthBtn`) sempre que houver voto disponível.
- **Cupons promocionais:** `POST /api/v1/growth/redeem` (ex.: `LAUNCH2026`, `DUELWORLD`).
- **Indicação / Criadores (`?ref=`):** captura automática na URL e atribuição em `accounts.referred_by` via `POST /api/v1/growth/referral/attach`.
- **Moderação / Chat:** chat unificado no balão flutuante `#floatingChatRestoreFab` (`v20261225h`), sem botão duplicado na topbar.

---

## 8. Fluxo de Desenvolvimento, Testes & Deploy

1. **Testes & Build (Backend):**
   ```powershell
   cd C:\Users\galax\.gemini\antigravity\scratch\duel-world\backend
   go test ./internal/...
   go build -o NUL ./cmd/server
   ```
2. **Checagem de sintaxe (Frontend):**
   ```powershell
   cd C:\Users\galax\.gemini\antigravity\scratch\duel-world
   node --check web/app.js web/card_fx.js web/social.js web/growth.js web/updates.js
   ```
3. **Bump de versão obrigatório (4 arquivos):**
   - `backend/cmd/server/version.go` (`serverVersion`)
   - `backend/cmd/server/changelog.json` (topo do changelog)
   - `web/updates.js` (`CLIENT_VERSION`)
   - `web/index.html` (`styles.css?v=`, `#changelogVerBadge` e todos os `<script src="...?v=">`)
4. **Push & Deploy no Render:**
   ```powershell
   git add ...
   git commit -m "tipo: descrição curta (vYYYYMMDDx)"
   git push origin main
   render.exe deploys create srv-dcc5lvvavr4c738653p0 --confirm --output json
   ```
   *(Caminho do CLI: `C:\Users\galax\.gemini\antigravity\brain\3c424404-3043-4000-9edf-645c7844f946\scratch\tools\render\render.exe`)*

---

## 9. Próximos Passos Operacionais Recomendados

1. ✅ **Pagamentos validados:** pedido do `jarvito` (`52c28657-1a12-4ac3-bae5-8b1590a4ee2e`) confirmado e entregue em produção; webhooks MP e PayPal respondendo `200 OK`; sandbox travado em produção (`SERVER_ENV=production`).
2. ✅ **Hospedagem 24/7:** Render atualizado para plano **`0.5c-512mb`** (sem spin-down e sem suspensão de horas Free).
3. Cadastrar o jogo no **TopIdle** e **IdleHub** configurando `TOPIDLE_WEBHOOK_SECRET`, `IDLEHUB_WEBHOOK_SECRET`, `TOPIDLE_VOTE_URL` e `IDLEHUB_VOTE_URL`.
4. Recrutar primeiros microcriadores com cupons nominais e links `?ref=criador`.
5. *(Opcional futuro)* Implementar **Pity Timer** nos pacotes SC (ex.: 1 Ultra+ garantida a cada 15 pacotes SC).
