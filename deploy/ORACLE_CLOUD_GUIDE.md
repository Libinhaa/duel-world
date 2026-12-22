# Guia de Migração — Oracle Cloud Always Free (24/7, R$ 0/mês)

Este kit sobe o **Duel World completo** (`Go API + PostgreSQL 16 + Redis 7 + Caddy HTTPS automático`) em uma VM **Always Free** da Oracle Cloud (`VM.Standard.A1.Flex`, até **4 OCPU ARM + 24 GB RAM**).

---

## Passo 1 — Criar conta e VM Always Free na Oracle Cloud
1. Crie a conta em https://www.oracle.com/cloud/free/ (pede cartão apenas para verificação, **não cobra** no Always Free).
2. Vá em **Compute → Instances → Create Instance**:
   - **Image:** `Ubuntu 24.04 Minimal` (ou `22.04`)
   - **Shape:** `Ampere` → **`VM.Standard.A1.Flex`** (`2 OCPUs` e `12 GB RAM` já sobra muito — e ainda deixa folga para sempre ficar no Always Free)
   - **Networking:** marque **Assign a public IPv4 address**
   - **SSH Keys:** clique em **Save private key** (guarde o arquivo `.key`!)
3. Anote o **Public IP** da VM (ex.: `129.153.10.20`).

> 💡 Se der **"Out of capacity"** ao criar a VM ARM, tente outro Availability Domain ou mais tarde — ou use `VM.Standard.E2.1.Micro` (1 GB RAM x86, também Always Free) enquanto espera vaga ARM.

---

## Passo 2 — Liberar portas 80 e 443 (HTTP/HTTPS)
### 2.1 No painel da Oracle Cloud:
1. Abra a instância → clique na **Subnet** → **Default Security List** → **Add Ingress Rules**:
   - **Source CIDR:** `0.0.0.0/0`
   - **IP Protocol:** `TCP`
   - **Destination Port Range:** `80,443`

### 2.2 Dentro da VM (Ubuntu):
Conecte via SSH e rode:
```bash
sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 80 -j ACCEPT
sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 443 -j ACCEPT
sudo netfilter-persistent save || true
```

---

## Passo 3 — Instalar Docker e subir o Duel World
Ainda conectado via SSH na VM:
```bash
# 1. Instalar Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
newgrp docker

# 2. Baixar o projeto
git clone https://github.com/Libinhaa/duel-world.git
cd duel-world

# 3. Configurar variáveis (.env.oracle)
cp deploy/env.oracle.example .env.oracle
nano .env.oracle
```
No `.env.oracle`, preencha:
- `SITE_ADDRESS=<SEU_IP>.sslip.io` *(funciona com HTTPS automático na hora, mesmo sem comprar domínio!)*
- `PUBLIC_BASE_URL=https://<SEU_IP>.sslip.io`
- `POSTGRES_PASSWORD` (uma senha forte qualquer)
- `JWT_SECRET` (pode gerar com `openssl rand -hex 32`)
- `MP_ACCESS_TOKEN`, `MP_WEBHOOK_URL`, `PAYPAL_CLIENT_ID`, `PAYPAL_CLIENT_SECRET` (copie do painel do Render)

Depois suba tudo em 1 comando:
```bash
docker compose -f docker-compose.oracle.yml --env-file .env.oracle up -d --build
```
Teste no navegador:
- `https://<SEU_IP>.sslip.io/health` → deve responder OK!
- `https://<SEU_IP>.sslip.io` → o jogo já estará online 24/7 com cadeado HTTPS!

---

## Passo 4 — (Opcional) Migrar os dados/contas existentes do Render/Postgres
Se você quiser trazer **todas as contas, cartas, pedidos e rankings atuais** para o Postgres da Oracle:
```bash
# No seu PC ou na VM (usando a DATABASE_URL antiga):
pg_dump "<DATABASE_URL_ANTIGA>" --no-owner --no-acl -Fc -f duelworld_backup.dump

# Copiar e restaurar no container da Oracle:
docker cp duelworld_backup.dump duelworld_pg:/tmp/backup.dump
docker exec duelworld_pg pg_restore -U duelworld -d duelworld --clean --if-exists /tmp/backup.dump
docker compose -f docker-compose.oracle.yml restart api
```

---

## Passo 5 — Atualizar Webhooks
Depois que `https://<SEU_IP>.sslip.io` estiver no ar, atualize a URL de webhook em:
- **Mercado Pago:** `https://<SEU_IP>.sslip.io/api/v1/webhooks/mercadopago`
- **PayPal:** `https://<SEU_IP>.sslip.io/api/v1/webhooks/paypal`
- **TopIdle / IdleHub:** `https://<SEU_IP>.sslip.io/api/v1/webhooks/topidle` e `/idlehub`

---

## Comandos úteis do dia a dia
```bash
# Ver logs ao vivo da API
docker logs -f duelworld_api

# Atualizar o jogo após git push
cd ~/duel-world
git pull origin main
docker compose -f docker-compose.oracle.yml --env-file .env.oracle up -d --build api
```
