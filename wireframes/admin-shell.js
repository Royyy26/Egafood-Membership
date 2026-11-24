// Wireframe helper only (bukan kode aplikasi): menyisipkan sidebar dan top bar yang sama ke setiap layar.
(function () {
  var NAV = [
    ['overview', 'Overview'],
    ['#', 'Member'],
    ['member', 'Daftar member'], ['member-verif', 'Verifikasi member', 4],
    ['#', 'Customer mapping'],
    ['map-verif', 'Verifikasi mapping', 7], ['map-conflict', 'Konflik & duplikat', 2], ['map-customers', 'Customer Accurate'], ['map-history', 'Riwayat mapping'],
    ['#', 'Transaksi'],
    ['do', 'Monitoring DO'], ['unclaimed', 'Belum diklaim'], ['review', 'Perlu ditinjau', 5], ['activation', 'Validasi poin'],
    ['#', 'Poin'],
    ['ledger', 'Ledger poin'], ['adjust', 'Adjustment & bonus'], ['rules', 'Aturan poin'], ['products', 'Produk program'], ['point-settings', 'Pengaturan poin'],
    ['#', 'Reward'],
    ['catalog', 'Katalog reward'], ['redemption', 'Redemption', 12],
    ['#', 'Marketing'],
    ['campaign', 'Campaign & banner'],
    ['#', 'Laporan'],
    ['reports', 'Laporan'],
    ['#', 'Integrasi Accurate'],
    ['acc-conn', 'Koneksi akun'], ['acc-db', 'Database'], ['acc-logs', 'Log & error sinkron', 3],
    ['#', 'Sistem'],
    ['approval', 'Approval', 3], ['users', 'Pengguna & role'], ['audit', 'Audit log'], ['config', 'Konfigurasi sistem']
  ];
  function side(active) {
    // Sidebar akordeon: hanya grup yang aktif yang terbuka (±35 menu tidak muat sekaligus).
    var groups = [], g = null;
    NAV.forEach(function (n) {
      if (n[0] === '#') { g = { name: n[1], items: [] }; groups.push(g); return; }
      if (!g) { groups.push({ name: null, items: [n] }); return; }
      g.items.push(n);
    });
    var h = '<nav class="side"><div class="ph lg">Logo Egafood</div>';
    groups.forEach(function (gr) {
      var open = gr.items.some(function (n) { return n[0] === active; });
      var badge = gr.items.reduce(function (a, n) { return a + (n[2] || 0); }, 0);
      if (gr.name) h += '<div class="it" style="font-weight:600;color:var(--ink)">' + (open ? '▾ ' : '▸ ') + gr.name + (!open && badge ? ' <span class="cnt">' + badge + '</span>' : '') + '</div>';
      if (open || !gr.name) gr.items.forEach(function (n) {
        h += '<div class="it' + (gr.name ? ' sub' : '') + (n[0] === active ? ' on' : '') + '">' + n[1] + (n[2] ? ' <span class="cnt">' + n[2] + '</span>' : '') + '</div>';
      });
    });
    return h + '</nav>';
  }
  document.querySelectorAll('.scr[data-nav]').forEach(function (s) {
    var body = s.innerHTML;
    var top = '<div class="top"><span class="crumb">' + (s.dataset.crumb || '') + '</span><span class="sp"></span>' +
      (s.dataset.scope === 'none' ? '' : '<span class="scope">' + (s.dataset.scope || 'Semua perusahaan') + ' ▾</span>') +
      '<div class="usr"><div class="av"></div>' + (s.dataset.user || 'Super Admin') + '</div></div>';
    var drawer = s.dataset.drawer === '1';
    s.innerHTML = side(s.dataset.nav) + '<div class="main"' + (drawer ? ' style="display:grid;grid-template-columns:minmax(0,1fr) 380px;grid-template-rows:56px 1fr"' : '') + '>' +
      (drawer ? top.replace('<div class="top">', '<div class="top" style="grid-column:1/3">') : top) + body + '</div>';
  });
})();
