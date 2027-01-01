// ==================== STORE CART, ORDER, PAYMENT, CONFIRMATION & DELIVERY ====================
(function () {
  const CART_KEY = 'dw_store_cart_v1';
  let cart = loadCart();
  let activeTab = 'cart'; // 'cart' | 'order' | 'orders'
  let activeOrder = null;
  let ordersCache = [];
  let pollTimer = null;

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer);
      pollTimer = null;
    }
  }

  function startPollingOrder(orderId) {
    stopPolling();
    if (!orderId) return;
    pollTimer = setInterval(async () => {
      const m = document.getElementById('dwCartModal');
      if (!m || m.classList.contains('hidden') || activeTab !== 'order' || !activeOrder || activeOrder.id !== orderId) {
        stopPolling();
        return;
      }
      if (activeOrder.status !== 'awaiting_payment') {
        stopPolling();
        return;
      }
      try {
        const res = await api(`/store/orders/${orderId}`);
        if (res.order && res.order.status !== activeOrder.status) {
          activeOrder = res.order;
          if (activeOrder.status === 'delivered') {
            stopPolling();
            if (typeof refreshHUD === 'function') await refreshHUD();
            window.VIPHub?.loadVIP?.();
            window.OfflineFarmUI?.refresh?.();
            if (typeof playSFX === 'function') playSFX('victory');
            const hasDirectVIP = (activeOrder.items || []).some(it => it.item_code === 'vip_30d_direct');
            toast(hasDirectVIP
              ? L('👑 30 Days VIP activated & bonus Soul Crystals delivered!', '👑 VIP 30 Dias ativado + Soul Crystals entregues!', '¡👑 VIP 30 Días activado y cristales entregados!')
              : L('Payment confirmed & Soul Crystals delivered!', 'Pagamento confirmado e Soul Crystals entregues!', '¡Pago confirmado y cristales entregados!'));
          }
          render();
        }
      } catch (_) {}
    }, 4000);
  }

  function lang() {
    const l = (window.DW_I18N && window.DW_I18N.getLang ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'pt-BR').toLowerCase();
    if (l.startsWith('pt')) return 'pt';
    if (l.startsWith('es')) return 'es';
    return 'en';
  }
  const L = (en, pt, es) => (lang() === 'pt' ? pt : lang() === 'es' ? es : en);

  function loadCart() {
    try {
      const raw = localStorage.getItem(CART_KEY);
      const parsed = raw ? JSON.parse(raw) : [];
      return Array.isArray(parsed) ? parsed : [];
    } catch { return []; }
  }
  function saveCart() {
    try { localStorage.setItem(CART_KEY, JSON.stringify(cart)); } catch {}
    updateFloatingBadge();
  }

  function injectStyles() {
    if (document.getElementById('dwStoreCartStyles')) return;
    const style = document.createElement('style');
    style.id = 'dwStoreCartStyles';
    style.textContent = `
      #dwCartFab {
        position: fixed;
        right: 20px;
        bottom: 20px;
        z-index: 9500;
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 10px 16px;
        border-radius: 999px;
        background: linear-gradient(135deg, #f7d475 0%, #c98e1e 100%);
        color: #161004;
        font-weight: 900;
        font-size: 0.85rem;
        border: 2px solid #fff3c4;
        box-shadow: 0 10px 28px rgba(0,0,0,0.6), 0 0 20px rgba(244,210,122,0.45);
        cursor: pointer;
        transition: transform 0.16s ease;
      }
      #dwCartFab:hover { transform: translateY(-2px) scale(1.03); }
      #dwCartFab.hidden { display: none !important; }
      #dwCartFabCount {
        background: #141008;
        color: #fde047;
        padding: 2px 8px;
        border-radius: 999px;
        font-size: 0.74rem;
      }

      #dwCartModal {
        position: fixed;
        inset: 0;
        z-index: 10035;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 16px;
        background: rgba(5, 8, 16, 0.86);
        backdrop-filter: blur(7px);
      }
      #dwCartModal.hidden { display: none !important; }
      .dw-cart-box {
        width: min(760px, 95vw);
        max-height: 88vh;
        display: flex;
        flex-direction: column;
        background: linear-gradient(160deg, rgba(17,22,34,0.98) 0%, rgba(10,13,22,0.99) 100%);
        border: 1.5px solid rgba(244, 210, 122, 0.5);
        border-radius: 16px;
        box-shadow: 0 24px 64px rgba(0,0,0,0.75);
        overflow: hidden;
      }
      .dw-cart-head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 10px;
        padding: 14px 18px;
        background: rgba(244,210,122,0.08);
        border-bottom: 1px solid rgba(244,210,122,0.22);
        flex-wrap: wrap;
      }
      .dw-cart-body {
        flex: 1;
        overflow-y: auto;
        padding: 16px 18px;
        display: flex;
        flex-direction: column;
        gap: 12px;
      }
      .dw-cart-row {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 10px;
        padding: 10px 12px;
        border-radius: 10px;
        background: rgba(255,255,255,0.04);
        border: 1px solid rgba(255,255,255,0.09);
        flex-wrap: wrap;
      }
      .dw-order-steps {
        display: grid;
        grid-template-columns: repeat(4, 1fr);
        gap: 6px;
        margin-bottom: 6px;
      }
      .dw-step {
        text-align: center;
        padding: 7px 6px;
        border-radius: 8px;
        font-size: 0.72rem;
        font-weight: 800;
        background: rgba(255,255,255,0.05);
        color: #8b9bb4;
        border: 1px solid rgba(255,255,255,0.08);
      }
      .dw-step.done {
        background: rgba(74, 222, 128, 0.14);
        color: #86efac;
        border-color: rgba(74, 222, 128, 0.45);
      }
      .dw-step.active {
        background: rgba(244, 210, 122, 0.16);
        color: #fde047;
        border-color: rgba(244, 210, 122, 0.55);
      }
      .dw-status-pill {
        font-size: 0.7rem;
        font-weight: 800;
        padding: 3px 9px;
        border-radius: 999px;
        text-transform: uppercase;
        letter-spacing: 0.04em;
      }
      .dw-status-pending { background: rgba(148,163,184,0.2); color: #cbd5e1; }
      .dw-status-awaiting_payment { background: rgba(250,204,21,0.18); color: #fde047; border: 1px solid rgba(250,204,21,0.45); }
      .dw-status-paid, .dw-status-delivered { background: rgba(74,222,128,0.16); color: #86efac; border: 1px solid rgba(74,222,128,0.45); }
      .dw-status-cancelled { background: rgba(248,113,113,0.16); color: #fca5a5; border: 1px solid rgba(248,113,113,0.4); }
      .dw-pix-box {
        padding: 12px;
        border-radius: 10px;
        background: rgba(56,189,248,0.08);
        border: 1px solid rgba(56,189,248,0.4);
      }
      .dw-pix-code {
        width: 100%;
        font-family: monospace;
        font-size: 0.72rem;
        background: rgba(0,0,0,0.45);
        color: #bae6fd;
        border: 1px solid rgba(56,189,248,0.3);
        border-radius: 6px;
        padding: 8px;
        margin-top: 6px;
        word-break: break-all;
      }
      .dw-timeline-item {
        font-size: 0.76rem;
        padding: 6px 10px;
        border-left: 2px solid rgba(244,210,122,0.45);
        background: rgba(255,255,255,0.03);
        border-radius: 0 6px 6px 0;
      }
    `;
    document.head.appendChild(style);
  }

  function ensureUI() {
    injectStyles();
    if (!document.getElementById('dwCartFab')) {
      const fab = document.createElement('button');
      fab.id = 'dwCartFab';
      fab.type = 'button';
      fab.className = 'hidden';
      fab.innerHTML = `🛒 <span>${L('Cart', 'Carrinho', 'Carrito')}</span> <span id="dwCartFabCount">0</span>`;
      fab.onclick = () => open('cart');
      document.body.appendChild(fab);
    }
    if (!document.getElementById('dwCartModal')) {
      const m = document.createElement('div');
      m.id = 'dwCartModal';
      m.className = 'hidden';
      m.innerHTML = `
        <div class="dw-cart-box">
          <div class="dw-cart-head">
            <div class="btn-row" style="gap:6px;flex-wrap:wrap;">
              <button type="button" class="btn-gold sm" id="dwCartTabBtn">🛒 ${L('Cart', 'Carrinho', 'Carrito')} (<span id="dwCartTabCount">0</span>)</button>
              <button type="button" class="btn-ghost sm" id="dwOrderTabBtn">🧾 ${L('Checkout / Order', 'Pedido Atual', 'Pedido Actual')}</button>
              <button type="button" class="btn-ghost sm" id="dwOrdersTabBtn">📦 ${L('My Orders', 'Meus Pedidos', 'Mis Pedidos')}</button>
            </div>
            <button type="button" class="fch-btn" id="dwCartCloseX">✕</button>
          </div>
          <div class="dw-cart-body" id="dwCartBody"></div>
        </div>
      `;
      m.addEventListener('click', (e) => { if (e.target === m) close(); });
      m.querySelector('#dwCartCloseX').onclick = close;
      m.querySelector('#dwCartTabBtn').onclick = () => { activeTab = 'cart'; render(); };
      m.querySelector('#dwOrderTabBtn').onclick = () => { activeTab = 'order'; render(); };
      m.querySelector('#dwOrdersTabBtn').onclick = async () => { activeTab = 'orders'; await loadOrders(); render(); };
      document.body.appendChild(m);
    }
    updateFloatingBadge();
  }

  function updateFloatingBadge() {
    const qty = cart.reduce((s, x) => s + (x.quantity || 1), 0);
    const fab = document.getElementById('dwCartFab');
    const fc = document.getElementById('dwCartFabCount');
    const tc = document.getElementById('dwCartTabCount');
    const hc = document.getElementById('shopCartCount');
    if (fc) fc.textContent = String(qty);
    if (tc) tc.textContent = String(qty);
    if (hc) hc.textContent = String(qty);
    if (fab) fab.classList.toggle('hidden', qty === 0);
  }

  function fmtMoney(cents, currency) {
    const cur = String(currency || 'USD').toUpperCase();
    const val = (Number(cents || 0) / 100).toFixed(2);
    if (cur === 'BRL') return `R$ ${val.replace('.', ',')}`;
    return `$${val}`;
  }

  function statusLabel(st) {
    const map = {
      pending: L('Pending', 'Pendente', 'Pendiente'),
      awaiting_payment: L('Awaiting Payment', 'Aguardando Pagamento', 'Esperando Pago'),
      paid: L('Paid', 'Pago', 'Pagado'),
      delivered: L('Delivered', 'Entregue', 'Entregado'),
      cancelled: L('Cancelled', 'Cancelado', 'Cancelado'),
    };
    return map[st] || st;
  }

  function addItem(item) {
    ensureUI();
    const itemType = item.item_type; // 'sc_item' | 'sc_bundle'
    const existingType = cart.length ? cart[0].item_type : null;
    if (existingType && existingType !== itemType) {
      toast(L(
        'Cannot mix SC items and real-money bundles in the same cart. Clear or finish your current cart first.',
        'Não é possível misturar itens de SC e pacotes em dinheiro no mesmo carrinho. Finalize ou limpe o carrinho atual.',
        'No puedes mezclar ítems de SC y paquetes de dinero real.'
      ));
      open('cart');
      return;
    }
    const existing = cart.find(x => x.item_type === itemType && x.item_code === item.item_code);
    if (existing) {
      existing.quantity = Math.min(20, (existing.quantity || 1) + (item.quantity || 1));
    } else {
      cart.push({
        item_type: itemType,
        item_code: item.item_code,
        item_name: item.item_name,
        icon: item.icon || (itemType === 'sc_bundle' ? '💎' : '🎁'),
        quantity: item.quantity || 1,
        unit_cost_sc: item.unit_cost_sc || 0,
        price_brl_cents: item.price_brl_cents || 0,
        price_usd_cents: item.price_usd_cents || 0,
      });
    }
    saveCart();
    window.DuelSFX?.click?.();
    toast(L(`Added to cart: ${item.item_name}`, `Adicionado ao carrinho: ${item.item_name}`, `Añadido al carrito: ${item.item_name}`));
  }

  function removeItem(idx) {
    cart.splice(idx, 1);
    saveCart();
    render();
  }

  function changeQty(idx, delta) {
    if (!cart[idx]) return;
    const next = (cart[idx].quantity || 1) + delta;
    if (next <= 0) cart.splice(idx, 1);
    else cart[idx].quantity = Math.min(20, next);
    saveCart();
    render();
  }

  function clearCart() {
    cart = [];
    saveCart();
    render();
  }

  async function loadOrders() {
    try {
      const res = await api('/store/orders');
      ordersCache = res.orders || [];
    } catch (e) {
      ordersCache = [];
      toast(e.message);
    }
  }

  async function open(tab = 'cart') {
    ensureUI();
    activeTab = tab;
    document.getElementById('dwCartModal').classList.remove('hidden');
    if (tab === 'orders') await loadOrders();
    render();
  }

  function close() {
    stopPolling();
    document.getElementById('dwCartModal')?.classList.add('hidden');
  }

  function renderCartTab(body) {
    if (!cart.length) {
      body.innerHTML = `
        <div class="muted" style="text-align:center;padding:34px 12px;">
          <div style="font-size:2.2rem;margin-bottom:8px;">🛒</div>
          <div>${L('Your cart is empty. Add items or Soul Crystal bundles from the Shop!', 'Seu carrinho está vazio. Adicione itens ou pacotes de Soul Crystals na Loja!', 'Tu carrito está vacío.')}</div>
        </div>
      `;
      return;
    }

    const isSC = cart[0].item_type === 'sc_item';
    const cur = isSC ? 'SC' : (typeof scMarketCurrency !== 'undefined' ? scMarketCurrency : 'BRL');
    let totalSC = 0;
    let totalCents = 0;

    cart.forEach((it, idx) => {
      const qty = it.quantity || 1;
      const lineLabel = isSC
        ? `${it.unit_cost_sc * qty} SC`
        : fmtMoney((cur === 'BRL' ? it.price_brl_cents : it.price_usd_cents) * qty, cur);
      if (isSC) totalSC += it.unit_cost_sc * qty;
      else totalCents += (cur === 'BRL' ? it.price_brl_cents : it.price_usd_cents) * qty;

      const row = document.createElement('div');
      row.className = 'dw-cart-row';
      row.innerHTML = `
        <div style="display:flex;align-items:center;gap:10px;min-width:180px;flex:1;">
          <span style="font-size:1.35rem;">${escapeHtml(it.icon || '🎁')}</span>
          <div>
            <strong style="color:#fff;font-size:0.88rem;">${escapeHtml(it.item_name)}</strong>
            <div class="muted" style="font-size:0.74rem;">${isSC ? `${it.unit_cost_sc} SC` : fmtMoney(cur === 'BRL' ? it.price_brl_cents : it.price_usd_cents, cur)} / un.</div>
          </div>
        </div>
        <div class="btn-row" style="gap:6px;align-items:center;">
          <button type="button" class="btn-ghost sm" data-dec="${idx}">−</button>
          <strong style="min-width:22px;text-align:center;">${qty}</strong>
          <button type="button" class="btn-ghost sm" data-inc="${idx}">+</button>
          <strong style="min-width:86px;text-align:right;color:var(--gold-bright);">${lineLabel}</strong>
          <button type="button" class="btn-ghost sm" data-del="${idx}" title="Remover">🗑️</button>
        </div>
      `;
      body.appendChild(row);
    });

    const payOpts = isSC
      ? `<div class="muted" style="font-size:0.78rem;">💳 ${L('Payment method: Soul Crystals Wallet (instant delivery)', 'Forma de pagamento: Carteira de Soul Crystals (entrega imediata)', 'Pago: Cartera SC (entrega inmediata)')}</div>`
      : `
        <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">
          <span class="muted" style="font-size:0.78rem;font-weight:700;">${L('Payment Method:', 'Pagamento:', 'Método de pago:')}</span>
          <select id="dwCartPayMethod" style="background:#0f1420;color:#fff;border:1px solid rgba(244,210,122,0.4);border-radius:8px;padding:6px 10px;">
            ${cur === 'BRL'
              ? `<option value="pix">Pix (BRL)</option><option value="card">Cartão de Crédito (BRL)</option>`
              : `<option value="card">Credit Card (USD)</option><option value="paypal">PayPal (USD)</option>`}
          </select>
        </div>
      `;

    const summary = document.createElement('div');
    summary.style.cssText = 'padding:14px;border-radius:12px;background:rgba(244,210,122,0.08);border:1px solid rgba(244,210,122,0.35);display:flex;flex-direction:column;gap:10px;';
    summary.innerHTML = `
      <div class="row-between" style="flex-wrap:wrap;gap:8px;">
        ${payOpts}
        <div style="text-align:right;">
          <div class="muted" style="font-size:0.72rem;">${L('ESTIMATED TOTAL', 'TOTAL ESTIMADO', 'TOTAL ESTIMADO')}</div>
          <div style="font-size:1.2rem;font-weight:900;color:var(--gold-bright);">${isSC ? `💎 ${totalSC} SC` : fmtMoney(totalCents, cur)}</div>
          ${isSC ? `<div class="muted" style="font-size:0.68rem;">${L('VIP 20% discount applied on server for Boosts', 'Desconto VIP de 20% em Boosts aplicado no servidor', 'Descuento VIP 20% en Boosts')}</div>` : ''}
        </div>
      </div>
      <div class="btn-row" style="justify-content:flex-end;gap:8px;flex-wrap:wrap;">
        <button type="button" class="btn-ghost sm" id="dwCartClearBtn">🗑️ ${L('Clear Cart', 'Limpar', 'Vaciar')}</button>
        <button type="button" class="btn-gold sm" id="dwCartCheckoutBtn">✅ ${L('Create Order & Checkout', 'Finalizar Pedido', 'Crear Pedido')}</button>
      </div>
    `;
    body.appendChild(summary);

    body.querySelectorAll('[data-dec]').forEach(b => b.onclick = () => changeQty(+b.dataset.dec, -1));
    body.querySelectorAll('[data-inc]').forEach(b => b.onclick = () => changeQty(+b.dataset.inc, 1));
    body.querySelectorAll('[data-del]').forEach(b => b.onclick = () => removeItem(+b.dataset.del));
    body.querySelector('#dwCartClearBtn').onclick = clearCart;
    body.querySelector('#dwCartCheckoutBtn').onclick = async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      try {
        const payMethod = isSC ? 'wallet_sc' : (body.querySelector('#dwCartPayMethod')?.value || (cur === 'BRL' ? 'pix' : 'card'));
        const res = await api('/store/orders', 'POST', {
          currency: cur,
          payment_method: payMethod,
          items: cart.map(x => ({ item_type: x.item_type, item_code: x.item_code, quantity: x.quantity || 1 })),
        });
        activeOrder = res.order;
        cart = [];
        saveCart();
        activeTab = 'order';
        toast(L(`Order ${activeOrder.order_number} created!`, `Pedido ${activeOrder.order_number} criado!`, `¡Pedido ${activeOrder.order_number} creado!`));
        render();
      } catch (err) {
        toast(err.message);
        btn.disabled = false;
      }
    };
  }

  function renderOrderTab(body) {
    if (!activeOrder) {
      body.innerHTML = `<div class="muted" style="text-align:center;padding:30px;">${L('No active order selected. Open "My Orders" or create one from your Cart.', 'Nenhum pedido ativo selecionado. Veja "Meus Pedidos" ou crie um pelo Carrinho.', 'No hay pedido activo.')}</div>`;
      return;
    }
    const o = activeOrder;
    const isSC = o.currency === 'SC';
    const st = o.status;
    const stepOrder = ['pending', 'awaiting_payment', 'paid', 'delivered'];
    const curIdx = st === 'cancelled' ? -1 : stepOrder.indexOf(st);

    const stepHtml = (label, idx) => {
      const cls = st === 'delivered' || curIdx > idx ? 'done' : curIdx === idx ? 'active' : '';
      return `<div class="dw-step ${cls}">${label}</div>`;
    };

    const totalTxt = isSC ? `💎 ${o.total_sc} SC` : fmtMoney(o.total_cents, o.currency);

    const itemsHtml = (o.items || []).map(it => `
      <div class="dw-cart-row" style="padding:8px 10px;">
        <div>
          <strong style="color:#fff;font-size:0.86rem;">${it.quantity}x ${escapeHtml(it.item_name)}</strong>
          ${it.delivered && it.delivery_summary ? `<div style="font-size:0.75rem;color:#86efac;margin-top:2px;">✅ ${escapeHtml(it.delivery_summary)}</div>` : ''}
        </div>
        <strong style="color:var(--gold-bright);font-size:0.84rem;">${isSC ? `${it.unit_cost_sc * it.quantity} SC` : fmtMoney(it.unit_price_cents * it.quantity, o.currency)}</strong>
      </div>
    `).join('');

    let actionArea = '';
    if (st === 'pending') {
      actionArea = `
        <div class="btn-row" style="justify-content:flex-end;gap:8px;flex-wrap:wrap;">
          <button type="button" class="btn-ghost sm" id="dwOrdCancelBtn">❌ ${L('Cancel', 'Cancelar', 'Cancelar')}</button>
          <button type="button" class="btn-gold sm" id="dwOrdPayBtn">💳 ${isSC ? L(`Pay ${o.total_sc} SC & Deliver`, `Pagar ${o.total_sc} SC e Receber`, `Pagar ${o.total_sc} SC`) : L('Proceed to Payment', 'Gerar Pagamento', 'Generar Pago')}</button>
        </div>
      `;
    } else if (st === 'awaiting_payment') {
      startPollingOrder(o.id);
      actionArea = `
        ${o.pix_code ? `
          <div class="dw-pix-box">
            <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;">
              <strong style="color:#7dd3fc;">💠 Pix ${o.provider === 'mercadopago' ? '(Mercado Pago)' : '(Copia e Cola)'}</strong>
              <button type="button" class="btn-cyan sm" id="dwCopyPixBtn">📋 ${L('Copy Pix Code', 'Copiar Código Pix', 'Copiar Pix')}</button>
            </div>
            ${o.pix_qr_base64 ? `<div style="text-align:center;margin:10px 0;"><img src="data:image/png;base64,${escapeHtml(o.pix_qr_base64)}" alt="Pix QR Code" style="width:180px;height:180px;border-radius:10px;background:#fff;padding:6px;box-shadow:0 6px 20px rgba(0,0,0,0.4);" /></div>` : ''}
            <div class="dw-pix-code">${escapeHtml(o.pix_code)}</div>
            <div class="muted" style="font-size:0.71rem;margin-top:6px;">🔄 ${L('Checking automatically every 4s for payment confirmation...', 'Verificando confirmação automaticamente a cada 4s...', 'Verificando confirmación automáticamente...')}</div>
          </div>
        ` : (o.approve_url && /^https?:\/\//i.test(String(o.approve_url).trim())) ? `
          <div class="dw-pix-box" style="text-align:center;">
            <strong style="color:#7dd3fc;display:block;margin-bottom:8px;">${o.provider === 'mercadopago' ? '💳 Cartão de Crédito / Débito (Mercado Pago)' : `🌍 PayPal Checkout (${escapeHtml(o.currency)})`}</strong>
            <a href="${escapeHtml(String(o.approve_url).trim())}" target="_blank" rel="noopener noreferrer" class="btn-gold sm" style="display:inline-flex;align-items:center;gap:6px;text-decoration:none;padding:9px 18px;">💳 ${o.provider === 'mercadopago' ? L('Pay Now by Card →', 'Pagar com Cartão →', 'Pagar con Tarjeta →') : L('Pay Now with PayPal →', 'Pagar com PayPal →', 'Pagar con PayPal →')}</a>
            <div class="muted" style="font-size:0.71rem;margin-top:8px;">🔄 ${o.provider === 'mercadopago' ? L('Checking automatically every 4s for Mercado Pago confirmation...', 'Aguardando confirmação do Mercado Pago (verificação a cada 4s)...', 'Esperando confirmación de Mercado Pago...') : L('Checking automatically every 4s for confirmation...', 'Aguardando confirmação do PayPal (verificação a cada 4s)...', 'Esperando confirmación de PayPal...')}</div>
          </div>
        ` : `<div class="muted" style="font-size:0.8rem;">💳 ${L('Payment reference:', 'Referência de pagamento:', 'Referencia:')} <code>${escapeHtml(o.payment_ref)}</code></div>`}
        <div class="btn-row" style="justify-content:flex-end;gap:8px;flex-wrap:wrap;margin-top:8px;">
          <button type="button" class="btn-ghost sm" id="dwOrdCancelBtn">❌ ${L('Cancel', 'Cancelar', 'Cancelar')}</button>
          ${o.can_sandbox_pay
            ? `<button type="button" class="btn-gold sm" id="dwOrdConfirmBtn">✅ ${L('Confirm Payment & Deliver (Sandbox)', 'Confirmar Pagamento e Entregar (Sandbox)', 'Confirmar Pago (Sandbox)')}</button>`
            : `<button type="button" class="btn-cyan sm" id="dwOrdRefreshBtn">🔄 ${L('Check Status', 'Verificar Pagamento', 'Verificar Estado')}</button>`}
        </div>
      `;
    } else if (st === 'delivered') {
      actionArea = `
        <div style="padding:12px;border-radius:10px;background:rgba(74,222,128,0.12);border:1px solid rgba(74,222,128,0.45);color:#bbf7d0;font-weight:700;font-size:0.86rem;">
          🎉 ${L('Payment confirmed and all items delivered to your account!', 'Pagamento confirmado e todos os itens foram entregues na sua conta!', '¡Pago confirmado y todos los ítems entregados!')}
        </div>
      `;
    }

    const timelineHtml = (o.events || []).map(ev => `
      <div class="dw-timeline-item">
        <strong style="color:#fde047;">${escapeHtml(ev.event_type.replace(/_/g, ' ').toUpperCase())}</strong>
        <span class="muted"> • ${new Date(ev.created_at).toLocaleString()}</span>
        <div>${escapeHtml(ev.message)}</div>
      </div>
    `).join('');

    body.innerHTML = `
      <div class="row-between" style="flex-wrap:wrap;gap:8px;">
        <div>
          <strong style="font-size:1.02rem;color:#fff;">${escapeHtml(o.order_number)}</strong>
          <span class="dw-status-pill dw-status-${escapeHtml(st)}" style="margin-left:8px;">${escapeHtml(statusLabel(st))}</span>
          <div class="muted" style="font-size:0.75rem;margin-top:2px;">${escapeHtml(o.currency)} • ${escapeHtml((o.payment_method || '').toUpperCase())}${o.payment_ref ? ` • ${escapeHtml(o.payment_ref)}` : ''}</div>
        </div>
        <div style="font-size:1.15rem;font-weight:900;color:var(--gold-bright);">${totalTxt}</div>
      </div>
      <div class="dw-order-steps">
        ${stepHtml(`1. ${L('Order', 'Pedido', 'Pedido')}`, 0)}
        ${stepHtml(`2. ${L('Payment', 'Pagamento', 'Pago')}`, 1)}
        ${stepHtml(`3. ${L('Confirmed', 'Confirmado', 'Confirmado')}`, 2)}
        ${stepHtml(`4. ${L('Delivered', 'Entregue', 'Entregado')}`, 3)}
      </div>
      <div style="display:flex;flex-direction:column;gap:6px;">${itemsHtml}</div>
      ${actionArea}
      <div style="margin-top:6px;">
        <div class="muted" style="font-size:0.72rem;font-weight:800;margin-bottom:6px;">📜 ${L('ORDER TIMELINE', 'HISTÓRICO DO PEDIDO', 'HISTORIAL DEL PEDIDO')}</div>
        <div style="display:flex;flex-direction:column;gap:5px;">${timelineHtml}</div>
      </div>
    `;

    body.querySelector('#dwOrdPayBtn')?.addEventListener('click', async (e) => {
      e.currentTarget.disabled = true;
      try {
        const res = await api(`/store/orders/${o.id}/pay`, 'POST', { payment_method: o.payment_method });
        activeOrder = res.order;
        if (typeof refreshHUD === 'function') await refreshHUD();
        window.OfflineFarmUI?.refresh?.();
        toast(activeOrder.status === 'delivered'
          ? L('Order paid & items delivered!', 'Pedido pago e itens entregues!', '¡Pedido pagado y entregado!')
          : L('Payment initiated! Awaiting confirmation.', 'Pagamento gerado! Aguardando confirmação.', '¡Pago iniciado!'));
        render();
      } catch (err) { toast(err.message); e.currentTarget.disabled = false; }
    });
    body.querySelector('#dwOrdConfirmBtn')?.addEventListener('click', async (e) => {
      e.currentTarget.disabled = true;
      try {
        const res = await api(`/store/orders/${o.id}/confirm-payment`, 'POST', {});
        activeOrder = res.order;
        if (typeof refreshHUD === 'function') await refreshHUD();
        window.VIPHub?.loadVIP?.();
        window.OfflineFarmUI?.refresh?.();
        if (typeof playSFX === 'function') playSFX('victory');
        const hasDirectVIP = (activeOrder?.items || []).some(it => it.item_code === 'vip_30d_direct');
        toast(hasDirectVIP
          ? L('👑 30 Days VIP activated & bonus Soul Crystals delivered!', '👑 VIP 30 Dias ativado + Soul Crystals entregues!', '¡👑 VIP 30 Días activado y cristales entregados!')
          : L('Payment confirmed & Soul Crystals delivered!', 'Pagamento confirmado e Soul Crystals entregues!', '¡Pago confirmado y cristales entregados!'));
        render();
      } catch (err) { toast(err.message); e.currentTarget.disabled = false; }
    });
    body.querySelector('#dwOrdCancelBtn')?.addEventListener('click', async (e) => {
      e.currentTarget.disabled = true;
      try {
        const res = await api(`/store/orders/${o.id}/cancel`, 'POST', {});
        activeOrder = res.order;
        toast(L('Order cancelled.', 'Pedido cancelado.', 'Pedido cancelado.'));
        render();
      } catch (err) { toast(err.message); e.currentTarget.disabled = false; }
    });
    body.querySelector('#dwOrdRefreshBtn')?.addEventListener('click', async () => {
      try {
        const prevSt = activeOrder?.status;
        const res = await api(`/store/orders/${o.id}`);
        activeOrder = res.order;
        if (activeOrder?.status === 'delivered' && prevSt !== 'delivered') {
          if (typeof refreshHUD === 'function') await refreshHUD();
          window.VIPHub?.loadVIP?.();
          window.OfflineFarmUI?.refresh?.();
          if (typeof playSFX === 'function') playSFX('victory');
        }
        render();
      } catch (err) { toast(err.message); }
    });
    body.querySelector('#dwCopyPixBtn')?.addEventListener('click', () => {
      navigator.clipboard?.writeText(o.pix_code).then(() => toast(L('Pix code copied!', 'Código Pix copiado!', '¡Código Pix copiado!')));
    });
  }

  function renderOrdersTab(body) {
    if (!ordersCache.length) {
      body.innerHTML = `<div class="muted" style="text-align:center;padding:30px;">${L('No orders yet.', 'Você ainda não fez nenhum pedido.', 'Aún no tienes pedidos.')}</div>`;
      return;
    }
    ordersCache.forEach(o => {
      const isSC = o.currency === 'SC';
      const totalTxt = isSC ? `💎 ${o.total_sc} SC` : fmtMoney(o.total_cents, o.currency);
      const row = document.createElement('div');
      row.className = 'dw-cart-row';
      row.style.cursor = 'pointer';
      row.innerHTML = `
        <div>
          <strong style="color:#fff;">${escapeHtml(o.order_number)}</strong>
          <span class="dw-status-pill dw-status-${escapeHtml(o.status)}" style="margin-left:6px;">${escapeHtml(statusLabel(o.status))}</span>
          <div class="muted" style="font-size:0.74rem;margin-top:2px;">${(o.items || []).length} item(s) • ${new Date(o.created_at).toLocaleString()}</div>
        </div>
        <div style="text-align:right;">
          <strong style="color:var(--gold-bright);">${totalTxt}</strong>
          <div class="muted" style="font-size:0.7rem;">${L('View details →', 'Ver detalhes →', 'Ver detalles →')}</div>
        </div>
      `;
      row.onclick = () => {
        activeOrder = o;
        activeTab = 'order';
        render();
      };
      body.appendChild(row);
    });
  }

  function render() {
    ensureUI();
    const body = document.getElementById('dwCartBody');
    if (!body) return;
    body.innerHTML = '';
    document.getElementById('dwCartTabBtn').className = activeTab === 'cart' ? 'btn-gold sm' : 'btn-ghost sm';
    document.getElementById('dwOrderTabBtn').className = activeTab === 'order' ? 'btn-gold sm' : 'btn-ghost sm';
    document.getElementById('dwOrdersTabBtn').className = activeTab === 'orders' ? 'btn-gold sm' : 'btn-ghost sm';
    updateFloatingBadge();

    if (activeTab === 'cart') renderCartTab(body);
    else if (activeTab === 'order') renderOrderTab(body);
    else renderOrdersTab(body);
  }

  window.DWStoreCart = {
    open,
    close,
    addItem,
    getCart: () => cart,
    openOrders: () => open('orders'),
    openOrder: (order) => {
      ensureUI();
      activeOrder = order;
      activeTab = 'order';
      document.getElementById('dwCartModal').classList.remove('hidden');
      render();
    },
  };

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', ensureUI);
  else ensureUI();
})();
