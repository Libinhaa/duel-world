# Duel World

Jogo web Yu-Gi-Oh! TCG com progressão idle.

## Stack

- Backend: Go (Fiber), PostgreSQL e Redis opcional (`backend/`)
- Frontend: HTML, CSS e JavaScript sem bundler (`web/`), servido pelo próprio backend
- Pagamentos: Mercado Pago (Pix) e PayPal
- Hospedagem: Render

## Desenvolvimento

Defina `DATABASE_URL` e `JWT_SECRET`, e use `SERVER_ENV` diferente de `production` para testar pagamentos em sandbox.

```bash
cd backend
go run ./cmd/server
```

As migrations são aplicadas no boot. Veja também `DEV_GUIDE.md`.

## Testes

```bash
cd backend && go vet ./... && go test ./...
for f in ../web/*.js; do node --check "$f"; done
```
