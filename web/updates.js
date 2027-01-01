// ==================== AUTO-UPDATE DETECTOR, HARD REFRESH & FLOATING CHANGELOG ====================
(function () {
  const CLIENT_VERSION = '20270101a';
  const $ = (id) => document.getElementById(id);

  let changelogCache = [];
  let fullChangelogLoaded = false;
  let latestVersion = CLIENT_VERSION;
  let updateDismissedFor = '';

  async function hardRefreshNow() {
    playSFX?.('click');
    try {
      if ('caches' in window && caches.keys) {
        const keys = await caches.keys();
        await Promise.all(keys.map(k => caches.delete(k)));
      }
    } catch (_) {}
    try { window.DW_SINGLE_TAB?.releaseLock?.(); } catch (_) {}
    const url = new URL(window.location.href);
    url.searchParams.set('_dwv', `${latestVersion}-${Date.now()}`);
    window.location.replace(url.toString());
  }

  function renderChangelog() {
    const body = $('changelogBody');
    const verBadge = $('changelogVerBadge');
    if (verBadge) verBadge.textContent = `v${latestVersion}`;
    if (!body) return;
    if (!changelogCache.length) {
      body.innerHTML = '<div class="muted">No changelog entries available yet.</div>';
      return;
    }
    body.innerHTML = changelogCache.map((entry, idx) => `
      <div class="changelog-entry ${idx === 0 ? 'latest' : ''}">
        <div class="row-between" style="gap:8px;flex-wrap:wrap;margin-bottom:5px;">
          <strong class="cinzel" style="color:var(--gold-bright);font-size:0.92rem;">${escapeHtml(entry.title)}</strong>
          <div class="btn-row" style="gap:4px;">
            ${idx === 0 ? '<span class="pve-pill hot">LATEST</span>' : ''}
            <span class="pve-pill">v${escapeHtml(entry.version)}</span>
            <span class="muted" style="font-size:0.72rem;">${escapeHtml(entry.date)}</span>
          </div>
        </div>
        <ul class="changelog-list">
          ${(entry.items || []).map(it => `<li>${escapeHtml(it)}</li>`).join('')}
        </ul>
      </div>
    `).join('');
  }

  async function openChangelogModal() {
    const modal = $('changelogModal');
    if (!modal) return;
    modal.classList.remove('hidden');
    if (!fullChangelogLoaded) {
      await checkForUpdates(false, true);
    }
    renderChangelog();
  }

  function showUpdateBanner(serverVer) {
    const banner = $('updateBanner');
    const txt = $('updateBannerText');
    if (!banner || updateDismissedFor === serverVer) return;
    if (txt) {
      const lang = window.DW_I18N ? window.DW_I18N.getLang() : 'en';
      txt.textContent = lang === 'pt-BR'
        ? `Nova atualização disponível (v${serverVer})! Clique para atualizar agora.`
        : lang === 'es'
          ? `¡Nueva actualización disponible (v${serverVer})! Haz clic para actualizar ahora.`
          : `New update available (v${serverVer})! Click to refresh now.`;
    }
    banner.classList.remove('hidden');
  }

  async function checkForUpdates(notifyIfNew = true, fetchAll = false) {
    try {
      const qs = fetchAll ? `all=1&_t=${Date.now()}` : `_t=${Date.now()}`;
      const resp = await fetch(`/api/v1/version?${qs}`, { cache: 'no-store' });
      if (!resp.ok) return;
      const data = await resp.json();
      if (!data || !data.version) return;
      latestVersion = data.version;
      if (Array.isArray(data.changelog)) {
        if (fetchAll || !fullChangelogLoaded) changelogCache = data.changelog;
        if (fetchAll) fullChangelogLoaded = true;
      }
      if (notifyIfNew && data.version !== CLIENT_VERSION) {
        showUpdateBanner(data.version);
      }
      if (!$('changelogModal')?.classList.contains('hidden')) {
        renderChangelog();
      }
    } catch (_) {}
  }

  function init() {
    $('hudChangelogBtn')?.addEventListener('click', () => { playSFX?.('click'); openChangelogModal(); });
    $('updateBannerChangelogBtn')?.addEventListener('click', () => { playSFX?.('click'); openChangelogModal(); });
    $('updateBannerRefreshBtn')?.addEventListener('click', hardRefreshNow);
    $('changelogHardRefreshBtn')?.addEventListener('click', hardRefreshNow);
    $('updateBannerDismissBtn')?.addEventListener('click', () => {
      updateDismissedFor = latestVersion;
      $('updateBanner')?.classList.add('hidden');
    });
    $('closeChangelogBtn')?.addEventListener('click', () => $('changelogModal')?.classList.add('hidden'));
    $('changelogModal')?.addEventListener('click', (e) => {
      if (e.target.id === 'changelogModal') $('changelogModal').classList.add('hidden');
    });
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') $('changelogModal')?.classList.add('hidden');
    });
    document.addEventListener('visibilitychange', () => {
      if (!document.hidden) checkForUpdates(true);
    });

    setTimeout(() => checkForUpdates(true), 2000);
    setInterval(() => { if (!document.hidden) checkForUpdates(true); }, 60000);
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();

  window.DW_UPDATES = { version: CLIENT_VERSION, check: checkForUpdates, openChangelog: openChangelogModal, hardRefresh: hardRefreshNow };
})();
