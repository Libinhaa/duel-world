# Guia Rápido de Desenvolvimento — Duel World

Você já tem todo o projeto no seu computador e conectado ao GitHub, pronto para editar fora do chat com **VS Code**, **Cursor** ou **Antigravity IDE**.

---

## 1. Onde está o projeto
```
C:\Users\galax\.gemini\antigravity\scratch\duel-world
```
- **Repositório GitHub:** https://github.com/Libinhaa/duel-world (branch `main`)
- **Produção (Render):** https://duelworld-api.onrender.com
- **Banco (Neon PostgreSQL):** `duel-world` (conectado via `DATABASE_URL` no `.env` / Render)

> **Dica:** Para abrir direto no VS Code pelo terminal:
> ```powershell
> code C:\Users\galax\.gemini\antigravity\scratch\duel-world
> ```
> Se quiser um lugar mais fácil no dia a dia, você também pode clonar o repo em `C:\Projetos\duel-world` com:
> ```powershell
> git clone https://github.com/Libinhaa/duel-world.git C:\Projetos\duel-world
> ```

---

## 2. Estrutura do projeto
- `backend/cmd/server/main.go` — Rotas da API, versão (`/api/v1/version`), changelog e middlewares.
- `backend/internal/battle/` — Arena manual, IA, Fusões/Extra Deck, Campanha, Millennium Tower, Raid e Puzzles.
- `backend/internal/pvp/` — PvP Ranqueado, Casual, WebSocket Live 1v1 e Salas Privadas.
- `backend/internal/tournament/` — Mini-torneios comunitários (4/8 jogadores) e reembolsos.
- `backend/internal/farming/` — Expedição / AFK Farm (Duelist Kingdom).
- `backend/internal/cards/` — Cartas, decks, validação e banlist.
- `backend/internal/guild/` — Guildas, chat e Guild Wars.
- `backend/internal/social/` — Amigos, perfis públicos, feed e chat flutuante.
- `backend/internal/market/` & `trade/` — Mercado e trocas diretas entre jogadores.
- `backend/migrations/` — Migrations SQL (executadas automaticamente ao subir o servidor).
- `web/` — Frontend em **HTML/CSS/JS puro** (sem build step! Editou, salvou, recarregou o navegador).
  - `index.html` — Estrutura e tags de versão (`?v=...`).
  - `styles.css` — Visual/HUD/tema.
  - `app.js`, `pve.js`, `livepvp.js`, `tournaments.js`, `social.js`, `deckmgr.js`, `timers.js`, `updates.js`, `i18n.js`.

---

## 3. Comandos rápidos (`dev.ps1`)
No PowerShell, dentro da pasta do projeto:

| Comando | O que faz |
|---|---|
| `.\dev.ps1 run` | Sobe o servidor local em `http://localhost:8080` |
| `.\dev.ps1 test` | Checa sintaxe de todos os `.js`, roda `go vet ./...` e `go test ./...` |
| `.\dev.ps1 check-js` | Valida apenas a sintaxe de todos os arquivos `.js` em `web/` |
| `.\dev.ps1 status` | Mostra `git status` e últimos 5 commits |

---

## 4. Fluxo de publicação (do seu PC para produção)
1. Faça suas edições em `web/` ou `backend/`.
2. Rode `.\dev.ps1 test` para garantir que nada quebrou.
3. Atualize a versão em 3 lugares (opcional, mas ativa o banner **🔄 Atualizar Agora** para os jogadores):
   - `backend/cmd/server/main.go` (`/api/v1/version` + changelog)
   - `web/updates.js` (`CLIENT_VERSION`)
   - `web/index.html` (`?v=...`)
4. Envie para o GitHub:
   ```powershell
   git add -A
   git commit -m "feat: minha alteracao"
   git push origin main
   ```
5. Faça o deploy no **Render**:
   - Abra https://dashboard.render.com/web/srv-dcc5lvvavr4c738653p0 → clique em **Manual Deploy → Deploy latest commit**.
   - *(Opcional)* você pode configurar **Auto-Deploy** no Render para publicar automaticamente a cada `git push`.

---

## 5. Usando este workspace no Antigravity
Defina `C:\Users\galax\.gemini\antigravity\scratch\duel-world` como **Active Workspace** no IDE para editar os arquivos manualmente no editor e usar o chat apenas quando quiser acelerar uma tarefa específica.
