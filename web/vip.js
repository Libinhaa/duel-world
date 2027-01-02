// ==================== UNIFIED TIME-BASED VIP MEMBERSHIP (FREE vs VIP • 7 / 30 / 90 DAYS) ====================
(function () {
  const $ = (id) => document.getElementById(id);
  const getLang = () => (window.DW_I18N ? window.DW_I18N.getLang() : localStorage.getItem('dw_lang') || 'en').toLowerCase();
  const L = (en, pt, es) => (getLang().startsWith('pt') ? pt : (getLang().startsWith('es') ? es : en));

  let lastVIP = null;

  function renderVIPCenter(v) {
    lastVIP = v;
    const hudBtn = $('hudVipBtn');
    if (hudBtn) {
      hudBtn.innerHTML = `<img src="assets/ui/tb-vip.png?v=20261225p" class="tb-emblem-sm" alt="" /><span>VIP</span>`;
      hudBtn.classList.toggle('active-vip', !!v.is_active);
    }

    const statusBox = $('vipStatusBox');
    if (statusBox) {
      const expStr = v.is_active
        ? `<strong style="color:#4ade80;">${L(`Active • ${v.days_remaining} day(s) remaining`, `Ativo • ${v.days_remaining} dia(s) restante(s)`, `Activo • ${v.days_remaining} día(s) restante(s)`)}</strong>`
        : `<span class="muted">${L('Free Duelist — Activate a VIP pass below to unlock all perks', 'Duelista Free — Ative um passe VIP abaixo para liberar todas as vantagens', 'Duelista Gratis — Activa un pase VIP abajo')}</span>`;

      statusBox.innerHTML = `
        <div class="row-between" style="flex-wrap:wrap;gap:10px;">
          <div>
            <strong class="cinzel" style="font-size:1.05rem;color:var(--gold-bright);">👑 ${v.is_active ? L('VIP Duelist (Active)', 'Duelista VIP (Ativo)', 'Duelista VIP (Activo)') : L('Free Duelist', 'Duelista Free', 'Duelista Gratis')}</strong>
            <div style="font-size:0.8rem;margin-top:3px;">${expStr}</div>
          </div>
          <div class="btn-row" style="flex-wrap:wrap;gap:6px;">
            <span class="pve-pill hot">⚡ ${Number(v.farm_speed_mult || 1).toFixed(1)}x Farm</span>
            <span class="pve-pill">⏳ ${v.offline_cap_hours || 12}h Cap</span>
            <span class="pve-pill">🕒 ${v.offline_cooldown_min || 30}m</span>
            <span class="pve-pill ok">+${v.dp_bonus_pct || 0}% DP</span>
            ${v.is_active ? `<span class="pve-pill ok">+${v.xp_bonus_pct || 35}% XP</span><span class="pve-pill ok">+${v.drop_bonus_pct || 20}% Drops</span><span class="pve-pill hot">-${v.shop_discount_pct || 20}% Boosts</span>` : ''}
          </div>
        </div>
        <div style="margin-top:12px;overflow-x:auto;">
          <table style="width:100%;border-collapse:collapse;font-size:0.78rem;">
            <thead>
              <tr style="border-bottom:1px solid rgba(244,210,122,0.28);color:var(--gold);">
                <th style="text-align:left;padding:6px 4px;">${L('Perk', 'Vantagem', 'Ventaja')}</th>
                <th style="text-align:center;padding:6px 4px;">${L('Free', 'Free', 'Gratis')}</th>
                <th style="text-align:center;padding:6px 4px;color:#4ade80;">👑 VIP</th>
              </tr>
            </thead>
            <tbody>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('Offline Farm Speed', 'Velocidade Farm Offline', 'Velocidad Farm Offline')}</td><td style="text-align:center;" class="muted">1.0x</td><td style="text-align:center;color:#4ade80;font-weight:700;">2.0x</td></tr>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('Offline Cap', 'Limite Offline', 'Límite Offline')}</td><td style="text-align:center;" class="muted">12h</td><td style="text-align:center;color:#4ade80;font-weight:700;">36h</td></tr>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('Collect Cooldown', 'Cooldown de Coleta', 'Espera de Cobro')}</td><td style="text-align:center;" class="muted">30 min</td><td style="text-align:center;color:#4ade80;font-weight:700;">15 min</td></tr>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('AUTO BG Speed', 'Velocidade AUTO BG', 'Velocidad AUTO BG')}</td><td style="text-align:center;" class="muted">Normal</td><td style="text-align:center;color:#4ade80;font-weight:700;">+50% ${L('Faster', 'Mais Rápido', 'Más Rápido')}</td></tr>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('DP & XP Bonus', 'Bônus de DP e XP', 'Bono de DP y XP')}</td><td style="text-align:center;" class="muted">+0%</td><td style="text-align:center;color:#4ade80;font-weight:700;">+30% DP • +35% XP</td></tr>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('Card Drop & Boost Discount', 'Drop & Desconto em Boosts', 'Drop y Descuento Boosts')}</td><td style="text-align:center;" class="muted">—</td><td style="text-align:center;color:#4ade80;font-weight:700;">+20% Drop • -20% SC</td></tr>
              <tr style="border-bottom:1px solid rgba(255,255,255,0.06);"><td style="padding:5px 4px;">${L('Player Market Sale Tax', 'Taxa de Venda no Mercado', 'Impuesto de Venta Mercado')}</td><td style="text-align:center;" class="muted">5%</td><td style="text-align:center;color:#4ade80;font-weight:700;">2%</td></tr>
              <tr><td style="padding:5px 4px;">${L('Daily VIP Gift', 'Resgate Diário VIP', 'Regalo Diario VIP')}</td><td style="text-align:center;" class="muted">—</td><td style="text-align:center;color:var(--gold-bright);font-weight:700;">250 DP • 5 SC • 75 Dust</td></tr>
            </tbody>
          </table>
        </div>
      `;
    }

    const dailyBtn = $('vipDailyClaimBtn');
    if (dailyBtn) {
      dailyBtn.disabled = !v.can_daily_claim;
      dailyBtn.textContent = v.is_active
        ? (v.can_daily_claim
            ? L('🎁 Daily VIP Gift', '🎁 Resgate Diário VIP', '🎁 Regalo Diario VIP')
            : L('✓ Claimed Today', '✓ Resgatado Hoje', '✓ Reclamado Hoy'))
        : L('🔒 VIP Required', '🔒 Requer VIP', '🔒 Requiere VIP');
    }

    const grid = $('vipTiersGrid');
    if (grid) {
      grid.innerHTML = '';

      // 1. Featured Direct Real-Money Hybrid Offer (30 Days VIP + 150 Bonus SC)
      const direct = v.direct_offer || {
        code: 'vip_30d_direct',
        name: 'Passe VIP 30 Dias + 150 SC Bônus',
        vip_days: 30,
        bonus_sc: 150,
        price_brl_cents: 2490,
        price_usd_cents: 499,
      };
      const cur = (typeof scMarketCurrency !== 'undefined' && scMarketCurrency)
        ? scMarketCurrency
        : (getLang().startsWith('pt') ? 'BRL' : 'USD');
      const isBR = cur === 'BRL';
      const directPriceTxt = isBR
        ? `R$ ${((direct.price_brl_cents || 2490) / 100).toFixed(2).replace('.', ',')}`
        : `$${((direct.price_usd_cents || 499) / 100).toFixed(2)}`;
      const directCard = document.createElement('div');
      directCard.className = 'vip-tier-card current';
      directCard.style.cssText = 'border:1.5px solid #f4d27a;background:linear-gradient(155deg,rgba(244,210,122,0.18),rgba(14,12,8,0.97) 64%);box-shadow:0 10px 28px rgba(0,0,0,0.5),0 0 18px rgba(244,210,122,0.18);';
      directCard.innerHTML = `
        <div class="row-between" style="gap:6px;flex-wrap:wrap;">
          <strong class="cinzel" style="color:var(--gold-bright);">👑 ${L('30 Days VIP + 150 SC', 'VIP 30 Dias + 150 SC', 'VIP 30 Días + 150 SC')}</strong>
          <span class="pve-pill hot">${L('DIRECT • +150 SC BONUS', 'DIRETO • +150 SC BÔNUS', 'DIRECTO • +150 SC')}</span>
        </div>
        <div class="muted" style="font-size:0.78rem;margin:8px 0;">
          ${L(
            `Instant 30 VIP days + <strong style="color:#4ade80;">150 Bonus SC</strong> (${isBR ? 'Pix • Card' : 'Card • PayPal'})`,
            `30 dias de VIP na hora + <strong style="color:#4ade80;">150 SC de Bônus</strong> (${isBR ? 'Pix • Cartão' : 'Card • PayPal'})`,
            `30 días VIP al instante + <strong style="color:#4ade80;">150 SC de Bono</strong>`
          )}
        </div>
        <div class="row-between" style="margin-top:10px;gap:6px;">
          <button type="button" class="btn-ghost sm vip-direct-cart-btn" title="${L('Add to cart', 'Adicionar ao carrinho', 'Añadir al carrito')}">🛒 +</button>
          <button type="button" class="btn-gold full sm vip-direct-buy-btn">💳 ${directPriceTxt}</button>
        </div>
      `;
      const directItemPayload = () => ({
        item_type: 'sc_bundle',
        item_code: direct.code || 'vip_30d_direct',
        item_name: L('30 Days VIP Pass + 150 Bonus SC', 'Passe VIP 30 Dias + 150 SC Bônus', 'Pase VIP 30 Días + 150 SC'),
        icon: '👑',
        quantity: 1,
        price_brl_cents: direct.price_brl_cents || 2490,
        price_usd_cents: direct.price_usd_cents || 499,
      });
      directCard.querySelector('.vip-direct-cart-btn').onclick = () => {
        window.DWStoreCart?.addItem?.(directItemPayload());
      };
      directCard.querySelector('.vip-direct-buy-btn').onclick = () => {
        if (window.DWStoreCart?.addItem && window.DWStoreCart?.open) {
          window.DWStoreCart.addItem(directItemPayload());
          window.DWStoreCart.open('cart');
        }
      };
      grid.appendChild(directCard);

      // 2. Wallet Soul Crystal Options (7d / 30d / 90d)
      const passes = v.passes || [
        { code: 'vip_7d', name: 'VIP 7 Days', duration_days: 7, cost_sc: 200, badge: 'Starter' },
        { code: 'vip_30d', name: 'VIP 30 Days', duration_days: 30, cost_sc: 550, badge: 'Popular • -36%' },
        { code: 'vip_90d', name: 'VIP 90 Days', duration_days: 90, cost_sc: 1350, badge: 'Best Value • -48%' },
      ];
      passes.forEach(p => {
        const perDay = (p.cost_sc / p.duration_days).toFixed(1);
        const div = document.createElement('div');
        div.className = 'vip-tier-card unlocked';
        const label = L(`${p.duration_days} Days VIP`, `${p.duration_days} Dias VIP`, `${p.duration_days} Días VIP`);
        div.innerHTML = `
          <div class="row-between">
            <strong class="cinzel" style="color:var(--gold-bright);">⏳ ${label}</strong>
            <span class="pve-pill ${p.code === 'vip_90d' ? 'hot' : 'ok'}">${escapeHtml(p.badge)}</span>
          </div>
          <div class="muted" style="font-size:0.78rem;margin:8px 0;">
            ${L(`~${perDay} SC/day • All VIP perks unlocked`, `~${perDay} SC/dia • Todas as vantagens liberadas`, `~${perDay} SC/día • Todas las ventajas`)}
          </div>
          <div class="row-between" style="margin-top:10px;gap:8px;">
            <span class="muted" style="font-size:0.72rem;">${L('Stacks with active time', 'Soma ao tempo restante', 'Se suma al tiempo activo')}</span>
            <button type="button" class="btn-gold sm vip-pass-btn" data-code="${escapeHtml(p.code)}" data-cost="${p.cost_sc}" data-days="${p.duration_days}">
              💎 ${p.cost_sc} SC
            </button>
          </div>
        `;
        div.querySelector('.vip-pass-btn').onclick = async () => {
          const ok = await dwConfirm({
            title: L('Activate Timed VIP', 'Ativar VIP por Tempo', 'Activar VIP Temporal'),
            message: L(
              `Spend ${p.cost_sc} SC to add ${p.duration_days} days of VIP membership?`,
              `Usar ${p.cost_sc} SC para adicionar ${p.duration_days} dias de VIP?`,
              `¿Usar ${p.cost_sc} SC para añadir ${p.duration_days} días de VIP?`
            ),
            okLabel: L(`Activate (${p.cost_sc} SC)`, `Ativar (${p.cost_sc} SC)`, `Activar (${p.cost_sc} SC)`),
          });
          if (!ok) return;
          try {
            const r = await api('/vip/activate-pass', 'POST', { pass_code: p.code });
            playSFX('victory');
            toast(L(
              `👑 Added ${p.duration_days} VIP days! (${r.vip.days_remaining}d left)`,
              `👑 +${p.duration_days} dias de VIP ativados! (${r.vip.days_remaining}d restantes)`,
              `👑 ¡+${p.duration_days} días de VIP activados! (${r.vip.days_remaining}d restantes)`
            ));
            renderVIPCenter(r.vip);
            refreshHUD();
            window.OfflineFarmUI?.refresh?.();
          } catch (e) { playSFX('error'); toast(e.message); }
        };
        grid.appendChild(div);
      });
    }
  }

  async function loadVIP() {
    try {
      const { vip } = await api('/vip/status');
      renderVIPCenter(vip);
    } catch (e) { console.warn('VIP load:', e); }
  }

  $('hudVipBtn')?.addEventListener('click', () => { playSFX('click'); switchTab('store'); loadVIP(); });
  $('vipDailyClaimBtn')?.addEventListener('click', async () => {
    try {
      const r = await api('/vip/daily-claim', 'POST', {});
      playSFX('victory');
      const dustAmt = r.dust_awarded || 75;
      toast(L(
        `🎁 VIP Gift: +${r.dp_awarded} DP, +${r.sc_awarded} SC & +${dustAmt} Dust!`,
        `🎁 Presente VIP: +${r.dp_awarded} DP, +${r.sc_awarded} SC e +${dustAmt} Dust!`,
        `🎁 Regalo VIP: +${r.dp_awarded} DP, +${r.sc_awarded} SC y +${dustAmt} Dust!`
      ));
      renderVIPCenter(r.vip);
      refreshHUD();
    } catch (e) { playSFX('error'); toast(e.message); }
  });

  window.VIPHub = { loadVIP, renderVIPCenter, rerender: () => { if (lastVIP) renderVIPCenter(lastVIP); } };
})();
