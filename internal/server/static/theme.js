/* Tema (chiaro/scuro) e colore dell'app applicati prima del primo disegno. È un file a parte perché la CSP della pagina
   blocca gli script inline: prima il tema scelto non veniva applicato all'apertura. I colori sono quelli dell'app
   Wellness Booking (AppIconColor): intestazione con sfumatura verso il colore più scuro; il Nero ha l'intestazione quasi
   nera e testi e pulsanti verde acqua. */
(function () {
  var COLORS = [
    { key: 'teal', label: 'Verde acqua (originale)', hdr: '#0da3a6', tint: '#0da3a6' },
    { key: 'blu', label: 'Blu', hdr: '#2e70e3', tint: '#2e70e3' },
    { key: 'verde', label: 'Verde', hdr: '#3d9e57', tint: '#3d9e57' },
    { key: 'arancione', label: 'Arancione', hdr: '#e8590d', tint: '#e8590d' },
    { key: 'viola', label: 'Viola', hdr: '#7d4ce0', tint: '#7d4ce0' },
    { key: 'rosso', label: 'Rosso', hdr: '#d64540', tint: '#d64540' },
    { key: 'grafite', label: 'Grafite', hdr: '#596673', tint: '#596673' },
    { key: 'nero', label: 'Nero', hdr: '#292929', tint: '#0da3a6' },
  ];
  var d = document.documentElement;
  function find(k) { for (var i = 0; i < COLORS.length; i++) if (COLORS[i].key === k) return COLORS[i]; return COLORS[0]; }
  function apply(k) {
    var c = find(k);
    if (c.key === 'teal') delete d.dataset.color; else d.dataset.color = c.key;
    var m = document.querySelector('meta[name="theme-color"]');
    if (m) m.setAttribute('content', c.hdr);
  }
  var th = null, col = null;
  try { th = localStorage.getItem('wg.theme'); col = localStorage.getItem('wg.color'); } catch (e) {}
  if (th && th !== 'system') d.dataset.theme = th;
  apply(col || 'teal');
  window.wgColor = {
    list: COLORS,
    get: function () { var k = null; try { k = localStorage.getItem('wg.color'); } catch (e) {} return find(k).key; },
    set: function (k) { try { localStorage.setItem('wg.color', k); } catch (e) {} apply(k); },
  };
})();
