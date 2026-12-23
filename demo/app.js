(function () {
  'use strict';

  /* ============================================================
     Artwork — procedural cinematic posters / backdrops (offline)
     ============================================================ */
  var uid = 0;
  var ART = {};
  var PALETTES = {
    dune:     { a: '#2a1207', b: '#d97a3e', c: '#ffdba3', d: '#170b05', motif: 'dunes' },
    space:    { a: '#040812', b: '#1c3d78', c: '#a9c9ff', d: '#03050b', motif: 'space' },
    neon:     { a: '#07061a', b: '#5b2596', c: '#ff6bd6', d: '#07102c', motif: 'city' },
    ocean:    { a: '#03131c', b: '#0f6074', c: '#a6eef6', d: '#021018', motif: 'ocean' },
    forest:   { a: '#05130c', b: '#1f6040', c: '#c2efcf', d: '#030e08', motif: 'forest' },
    eclipse:  { a: '#17060a', b: '#872232', c: '#ffb27a', d: '#0c0406', motif: 'eclipse' },
    glacier:  { a: '#091521', b: '#3f789c', c: '#dcf2ff', d: '#060f19', motif: 'peaks' },
    amber:    { a: '#1a1005', b: '#96601f', c: '#ffd27a', d: '#0f0a03', motif: 'dunes' },
    violet:   { a: '#0e0719', b: '#50308e', c: '#d3b0ff', d: '#080411', motif: 'aurora' },
    teal:     { a: '#04141a', b: '#117370', c: '#93f2e0', d: '#021014', motif: 'ocean' },
    steel:    { a: '#0a0e13', b: '#3c5166', c: '#e0edf7', d: '#06090d', motif: 'peaks' },
    ember:    { a: '#1a0805', b: '#a83e1e', c: '#ffb876', d: '#0d0503', motif: 'city' },
    indigo:   { a: '#060a1a', b: '#2c44a8', c: '#c0ccff', d: '#04060f', motif: 'space' },
    crimson:  { a: '#140409', b: '#92223d', c: '#ffa3b8', d: '#0a0204', motif: 'eclipse' },
    moss:     { a: '#0a1206', b: '#406a28', c: '#dcebb0', d: '#060c04', motif: 'forest' }
  };

  function hashStr(s) {
    var h = 2166136261;
    for (var i = 0; i < s.length; i++) { h ^= s.charCodeAt(i); h = Math.imul(h, 16777619); }
    return h >>> 0;
  }
  function makeRng(seed) {
    var s = seed >>> 0;
    return function () {
      s = (s + 0x6D2B79F5) >>> 0;
      var t = Math.imul(s ^ (s >>> 15), 1 | s);
      t = t + Math.imul(t ^ (t >>> 7), 61 | t) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  function stars(w, h, rnd, count, maxY) {
    var s = '';
    for (var i = 0; i < count; i++) {
      var x = (rnd() * w).toFixed(1);
      var y = (rnd() * (maxY || h * 0.7)).toFixed(1);
      var r = (0.5 + rnd() * 1.3 * (w / 900)).toFixed(2);
      s += '<circle cx="' + x + '" cy="' + y + '" r="' + r + '" fill="#ffffff" opacity="' + (0.18 + rnd() * 0.65).toFixed(2) + '"/>';
    }
    return s;
  }

  function scene(palKey, seedKey, w, h) {
    var p = PALETTES[palKey] || PALETTES.space;
    var id = 'g' + (++uid);
    var seed = hashStr(seedKey);
    var rnd = makeRng(seed);
    var min = Math.min(w, h);
    var parts = [];
    var defs = [];
    defs.push('<linearGradient id="' + id + 'bg" x1="0" y1="0" x2="0.85" y2="1"><stop offset="0" stop-color="' + p.a + '"/><stop offset="0.55" stop-color="' + p.b + '"/><stop offset="1" stop-color="' + p.d + '"/></linearGradient>');
    defs.push('<radialGradient id="' + id + 'glow"><stop offset="0" stop-color="' + p.c + '" stop-opacity="0.9"/><stop offset="1" stop-color="' + p.c + '" stop-opacity="0"/></radialGradient>');
    defs.push('<radialGradient id="' + id + 'vig" cx="0.5" cy="0.45" r="0.78"><stop offset="0.5" stop-color="#000000" stop-opacity="0"/><stop offset="1" stop-color="#000000" stop-opacity="0.74"/></radialGradient>');
    defs.push('<radialGradient id="' + id + 'planet" cx="0.35" cy="0.3" r="0.85"><stop offset="0" stop-color="' + p.c + '"/><stop offset="0.45" stop-color="' + p.b + '"/><stop offset="1" stop-color="' + p.d + '"/></radialGradient>');
    defs.push('<filter id="' + id + 'blur" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="' + Math.round(min * 0.07) + '"/></filter>');
    defs.push('<filter id="' + id + 'soft" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation="' + (min * 0.012).toFixed(1) + '"/></filter>');
    defs.push('<filter id="' + id + 'grain"><feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves="2" seed="' + (seed % 97) + '"/><feColorMatrix type="saturate" values="0"/></filter>');

    parts.push('<rect width="' + w + '" height="' + h + '" fill="url(#' + id + 'bg)"/>');

    var motif = p.motif;
    var i, j, x, y;

    if (motif === 'dunes') {
      var sunX = w * 0.7, sunY = h * 0.34, sunR = min * 0.17;
      parts.push('<circle cx="' + sunX + '" cy="' + sunY + '" r="' + (sunR * 1.9) + '" fill="url(#' + id + 'glow)" filter="url(#' + id + 'blur)" opacity="0.9"/>');
      parts.push('<circle cx="' + sunX + '" cy="' + sunY + '" r="' + sunR + '" fill="' + p.c + '" opacity="0.96"/>');
      var layers = [
        { y: h * 0.56, amp: h * 0.085, col: p.b, op: 0.52 },
        { y: h * 0.68, amp: h * 0.09, col: p.d, op: 0.84 },
        { y: h * 0.83, amp: h * 0.075, col: p.d, op: 1 }
      ];
      for (i = 0; i < layers.length; i++) {
        var L = layers[i];
        var d = 'M 0 ' + L.y +
          ' C ' + (w * 0.2) + ' ' + (L.y - L.amp) + ', ' + (w * 0.34) + ' ' + (L.y + L.amp * 0.5) + ', ' + (w * 0.52) + ' ' + (L.y - L.amp * 0.25) +
          ' S ' + (w * 0.82) + ' ' + (L.y + L.amp * 0.55) + ', ' + w + ' ' + (L.y - L.amp * 0.2) +
          ' L ' + w + ' ' + h + ' L 0 ' + h + ' Z';
        parts.push('<path d="' + d + '" fill="' + L.col + '" opacity="' + L.op + '"/>');
      }
    }

    else if (motif === 'space') {
      parts.push(stars(w, h, rnd, 110, h * 0.86));
      parts.push('<ellipse cx="' + (w * 0.3) + '" cy="' + (h * 0.32) + '" rx="' + (w * 0.34) + '" ry="' + (h * 0.2) + '" fill="' + p.c + '" opacity="0.16" filter="url(#' + id + 'blur)"/>');
      var px = w * 0.68, py = h * 0.42, pr = min * 0.22;
      parts.push('<ellipse cx="' + px + '" cy="' + py + '" rx="' + (pr * 1.75) + '" ry="' + (pr * 0.42) + '" fill="none" stroke="' + p.c + '" stroke-opacity="0.28" stroke-width="' + (pr * 0.05) + '" transform="rotate(-18 ' + px + ' ' + py + ')"/>');
      parts.push('<circle cx="' + px + '" cy="' + py + '" r="' + pr + '" fill="url(#' + id + 'planet)"/>');
      parts.push('<ellipse cx="' + px + '" cy="' + py + '" rx="' + (pr * 1.78) + '" ry="' + (pr * 0.44) + '" fill="none" stroke="' + p.c + '" stroke-opacity="0.5" stroke-width="' + (pr * 0.032) + '" stroke-dasharray="' + (pr * 3.2) + ' ' + (pr * 1.1) + '" transform="rotate(-18 ' + px + ' ' + py + ')"/>');
      parts.push('<circle cx="' + (w * 0.22) + '" cy="' + (h * 0.22) + '" r="' + (min * 0.045) + '" fill="' + p.c + '" opacity="0.82"/>');
      var base = h * 0.82;
      parts.push('<path d="M 0 ' + base + ' Q ' + (w * 0.25) + ' ' + (base - h * 0.08) + ' ' + (w * 0.5) + ' ' + base + ' T ' + w + ' ' + base + ' L ' + w + ' ' + h + ' L 0 ' + h + ' Z" fill="' + p.d + '" opacity="0.96"/>');
    }

    else if (motif === 'city') {
      var horizon = h * 0.76;
      parts.push(stars(w, h, rnd, 45, horizon * 0.7));
      var gx = w * 0.62, gy = h * 0.52;
      parts.push('<circle cx="' + gx + '" cy="' + gy + '" r="' + (min * 0.46) + '" fill="url(#' + id + 'glow)" filter="url(#' + id + 'blur)" opacity="0.62"/>');
      for (var layer = 0; layer < 2; layer++) {
        x = -w * 0.03;
        while (x < w) {
          var bw = w * (0.022 + rnd() * 0.05);
          var bh = h * (layer ? (0.14 + rnd() * 0.38) : (0.1 + rnd() * 0.22));
          y = horizon - bh;
          parts.push('<rect x="' + x.toFixed(1) + '" y="' + y.toFixed(1) + '" width="' + bw.toFixed(1) + '" height="' + bh.toFixed(1) + '" fill="' + (layer ? p.d : p.a) + '" opacity="' + (layer ? 0.96 : 0.6) + '"/>');
          if (layer) {
            var cols = Math.max(1, Math.min(3, Math.floor(bw / (w * 0.015))));
            var rows = Math.max(1, Math.min(6, Math.floor(bh / (h * 0.042))));
            for (var r = 0; r < rows; r++) {
              for (var c = 0; c < cols; c++) {
                if (rnd() > 0.42) {
                  var wx = x + bw * (c + 0.7) / (cols + 0.6);
                  var wy = y + bh * (r + 0.6) / (rows + 0.9);
                  parts.push('<rect x="' + wx.toFixed(1) + '" y="' + wy.toFixed(1) + '" width="' + (w * 0.005).toFixed(1) + '" height="' + (h * 0.0085).toFixed(1) + '" fill="' + (rnd() > 0.72 ? p.c : '#ffcf8a') + '" opacity="' + (0.3 + rnd() * 0.55).toFixed(2) + '"/>');
                }
              }
            }
          }
          x += bw + w * 0.006;
        }
      }
      parts.push('<rect x="0" y="' + horizon + '" width="' + w + '" height="' + (h - horizon) + '" fill="' + p.d + '" opacity="0.94"/>');
      parts.push('<rect x="0" y="' + horizon + '" width="' + w + '" height="' + (h * 0.018) + '" fill="' + p.c + '" opacity="0.24"/>');
      for (var k = 0; k < 9; k++) {
        var lx = gx + (rnd() - 0.5) * w * 0.45;
        parts.push('<rect x="' + lx.toFixed(1) + '" y="' + (horizon + h * 0.03).toFixed(1) + '" width="' + (2 + rnd() * 4).toFixed(1) + '" height="' + (h * 0.05 + rnd() * h * 0.12).toFixed(1) + '" fill="' + p.c + '" opacity="' + (0.08 + rnd() * 0.18).toFixed(2) + '"/>');
      }
    }

    else if (motif === 'ocean') {
      var hy = h * 0.56;
      var mx = w * 0.72, my = h * 0.26, mr = min * 0.115;
      parts.push(stars(w, h, rnd, 40, hy * 0.8));
      parts.push('<circle cx="' + mx + '" cy="' + my + '" r="' + (mr * 2.7) + '" fill="url(#' + id + 'glow)" filter="url(#' + id + 'blur)" opacity="0.72"/>');
      parts.push('<circle cx="' + mx + '" cy="' + my + '" r="' + mr + '" fill="' + p.c + '" opacity="0.95"/>');
      parts.push('<rect x="0" y="' + hy + '" width="' + w + '" height="' + (h - hy) + '" fill="' + p.d + '" opacity="0.8"/>');
      parts.push('<rect x="0" y="' + hy + '" width="' + w + '" height="' + (h - hy) + '" fill="' + p.b + '" opacity="0.2"/>');
      for (i = 0; i < 26; i++) {
        var sy = hy + (i + 1) * (h - hy) / 31;
        var sw = w * (0.03 + 0.09 * (1 - i / 31)) * (0.6 + rnd() * 0.7);
        var sx = mx - sw / 2 + (rnd() - 0.5) * w * 0.03;
        parts.push('<rect x="' + sx.toFixed(1) + '" y="' + sy.toFixed(1) + '" width="' + sw.toFixed(1) + '" height="' + (h * 0.0035 + 1.2).toFixed(1) + '" rx="2" fill="' + p.c + '" opacity="' + (0.08 + rnd() * 0.26).toFixed(2) + '"/>');
      }
      for (j = 0; j < 6; j++) {
        var wy2 = hy + (h - hy) * (0.12 + j * 0.15);
        parts.push('<path d="M 0 ' + wy2 + ' Q ' + (w * 0.25) + ' ' + (wy2 - h * 0.022) + ' ' + (w * 0.5) + ' ' + wy2 + ' T ' + w + ' ' + wy2 + '" fill="none" stroke="' + p.c + '" stroke-opacity="0.15" stroke-width="1.6"/>');
      }
      parts.push('<path d="M 0 ' + (h * 0.88) + ' Q ' + (w * 0.22) + ' ' + (h * 0.82) + ' ' + (w * 0.45) + ' ' + (h * 0.9) + ' T ' + w + ' ' + (h * 0.86) + ' L ' + w + ' ' + h + ' L 0 ' + h + ' Z" fill="' + p.d + '"/>');
    }

    else if (motif === 'forest') {
      var fhy = h * 0.78;
      parts.push('<circle cx="' + (w * 0.7) + '" cy="' + (h * 0.24) + '" r="' + (min * 0.1) + '" fill="' + p.c + '" opacity="0.86"/>');
      parts.push('<circle cx="' + (w * 0.7) + '" cy="' + (h * 0.24) + '" r="' + (min * 0.36) + '" fill="url(#' + id + 'glow)" filter="url(#' + id + 'blur)" opacity="0.55"/>');
      parts.push(stars(w, h, rnd, 32, h * 0.5));
      parts.push('<rect x="0" y="' + (h * 0.42) + '" width="' + w + '" height="' + (h * 0.42) + '" fill="' + p.b + '" opacity="0.14"/>');
      for (var fl = 0; fl < 3; fl++) {
        var baseY = fhy + fl * h * 0.075;
        var count = fl === 0 ? 22 : (fl === 1 ? 18 : 14);
        for (i = 0; i < count; i++) {
          var tx = rnd() * w;
          var th = h * (0.2 - fl * 0.035 + rnd() * 0.09);
          var hw = th * (0.26 + rnd() * 0.1);
          var col = fl === 0 ? p.b : p.d;
          parts.push('<polygon points="' + tx.toFixed(1) + ',' + (baseY - th).toFixed(1) + ' ' + (tx - hw).toFixed(1) + ',' + baseY.toFixed(1) + ' ' + (tx + hw).toFixed(1) + ',' + baseY.toFixed(1) + '" fill="' + col + '" opacity="' + (fl === 0 ? 0.5 : (fl === 1 ? 0.8 : 1)) + '"/>');
        }
        parts.push('<rect x="0" y="' + baseY + '" width="' + w + '" height="' + (h - baseY) + '" fill="' + p.d + '" opacity="' + (fl === 0 ? 0.5 : (fl === 1 ? 0.78 : 1)) + '"/>');
      }
    }

    else if (motif === 'eclipse') {
      parts.push(stars(w, h, rnd, 55, h * 0.82));
      var cx = w * 0.5, cy = h * 0.42, er = min * 0.25;
      parts.push('<circle cx="' + cx + '" cy="' + cy + '" r="' + (er * 1.55) + '" fill="url(#' + id + 'glow)" filter="url(#' + id + 'blur)" opacity="0.95"/>');
      for (i = 0; i < 28; i++) {
        var a = rnd() * Math.PI * 2;
        var r1 = er * 1.12, r2 = er * (1.4 + rnd() * 0.6);
        parts.push('<line x1="' + (cx + Math.cos(a) * r1).toFixed(1) + '" y1="' + (cy + Math.sin(a) * r1).toFixed(1) + '" x2="' + (cx + Math.cos(a) * r2).toFixed(1) + '" y2="' + (cy + Math.sin(a) * r2).toFixed(1) + '" stroke="' + p.c + '" stroke-opacity="' + (0.08 + rnd() * 0.16).toFixed(2) + '" stroke-width="' + (1 + rnd() * 2).toFixed(1) + '"/>');
      }
      parts.push('<circle cx="' + cx + '" cy="' + cy + '" r="' + er + '" fill="' + p.c + '" opacity="0.92" filter="url(#' + id + 'soft)"/>');
      parts.push('<circle cx="' + cx + '" cy="' + cy + '" r="' + (er * 0.962) + '" fill="#070406"/>');
      parts.push('<path d="M 0 ' + (h * 0.8) + ' L ' + (w * 0.12) + ' ' + (h * 0.74) + ' L ' + (w * 0.22) + ' ' + (h * 0.79) + ' L ' + (w * 0.38) + ' ' + (h * 0.68) + ' L ' + (w * 0.52) + ' ' + (h * 0.78) + ' L ' + (w * 0.68) + ' ' + (h * 0.72) + ' L ' + (w * 0.82) + ' ' + (h * 0.8) + ' L ' + w + ' ' + (h * 0.76) + ' L ' + w + ' ' + h + ' L 0 ' + h + ' Z" fill="' + p.d + '"/>');
    }

    else if (motif === 'peaks') {
      parts.push(stars(w, h, rnd, 45, h * 0.6));
      parts.push('<circle cx="' + (w * 0.72) + '" cy="' + (h * 0.24) + '" r="' + (min * 0.07) + '" fill="' + p.c + '" opacity="0.9"/>');
      parts.push('<circle cx="' + (w * 0.72) + '" cy="' + (h * 0.24) + '" r="' + (min * 0.3) + '" fill="url(#' + id + 'glow)" filter="url(#' + id + 'blur)" opacity="0.5"/>');
      var pkLayers = [
        { base: h * 0.6, n: 3, amp: h * 0.22, op: 0.42 },
        { base: h * 0.7, n: 4, amp: h * 0.2, op: 0.7 },
        { base: h * 0.82, n: 5, amp: h * 0.15, op: 1 }
      ];
      for (i = 0; i < pkLayers.length; i++) {
        var PL = pkLayers[i];
        var pts = '0,' + h + ' ';
        var ridge = '';
        for (j = 0; j <= PL.n; j++) {
          var qx = w * j / PL.n + ((j > 0 && j < PL.n) ? (rnd() - 0.5) * w * 0.08 : 0);
          var qy = PL.base - ((j === 0 || j === PL.n) ? 0 : rnd() * PL.amp);
          pts += qx.toFixed(1) + ',' + qy.toFixed(1) + ' ';
          ridge += (j === 0 ? 'M ' : 'L ') + qx.toFixed(1) + ' ' + qy.toFixed(1) + ' ';
        }
        pts += w + ',' + h;
        parts.push('<polygon points="' + pts + '" fill="' + (i === 0 ? p.b : p.d) + '" opacity="' + PL.op + '"/>');
        parts.push('<path d="' + ridge + '" fill="none" stroke="' + p.c + '" stroke-opacity="' + (i === 0 ? 0.25 : 0.16) + '" stroke-width="2"/>');
      }
      parts.push('<rect x="0" y="' + (h * 0.74) + '" width="' + w + '" height="' + (h * 0.26) + '" fill="' + p.b + '" opacity="0.16" filter="url(#' + id + 'soft)"/>');
    }

    else if (motif === 'aurora') {
      parts.push(stars(w, h, rnd, 80, h * 0.82));
      var ribbons = [
        { y: h * 0.28, amp: h * 0.1, col: p.c, op: 0.5, sw: w * 0.055 },
        { y: h * 0.4, amp: h * 0.12, col: p.b, op: 0.45, sw: w * 0.08 },
        { y: h * 0.2, amp: h * 0.08, col: p.c, op: 0.28, sw: w * 0.035 }
      ];
      for (i = 0; i < ribbons.length; i++) {
        var RB = ribbons[i];
        var rd = 'M ' + (-w * 0.05) + ' ' + RB.y +
          ' C ' + (w * 0.2) + ' ' + (RB.y - RB.amp) + ', ' + (w * 0.35) + ' ' + (RB.y + RB.amp * 0.8) + ', ' + (w * 0.55) + ' ' + (RB.y - RB.amp * 0.4) +
          ' S ' + (w * 0.85) + ' ' + (RB.y + RB.amp) + ', ' + (w * 1.05) + ' ' + (RB.y - RB.amp * 0.5);
        parts.push('<path d="' + rd + '" fill="none" stroke="' + RB.col + '" stroke-opacity="' + RB.op + '" stroke-width="' + RB.sw + '" stroke-linecap="round" filter="url(#' + id + 'blur)"/>');
      }
      parts.push('<path d="M 0 ' + (h * 0.82) + ' L ' + (w * 0.18) + ' ' + (h * 0.68) + ' L ' + (w * 0.34) + ' ' + (h * 0.8) + ' L ' + (w * 0.55) + ' ' + (h * 0.66) + ' L ' + (w * 0.72) + ' ' + (h * 0.8) + ' L ' + (w * 0.88) + ' ' + (h * 0.7) + ' L ' + w + ' ' + (h * 0.82) + ' L ' + w + ' ' + h + ' L 0 ' + h + ' Z" fill="' + p.d + '"/>');
    }

    parts.push('<rect width="' + w + '" height="' + h + '" fill="url(#' + id + 'vig)"/>');
    parts.push('<rect width="' + w + '" height="' + h + '" filter="url(#' + id + 'grain)" opacity="0.11"/>');

    return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ' + w + ' ' + h + '" preserveAspectRatio="xMidYMid slice"><defs>' + defs.join('') + '</defs>' + parts.join('') + '</svg>';
  }

  function art(pal, seed, kind) {
    var key = pal + '|' + seed + '|' + kind;
    if (ART[key]) return ART[key];
    var w = 1600, h = 760;
    if (kind === 'poster') { w = 600; h = 900; }
    else if (kind === 'cw') { w = 800; h = 450; }
    var svg = scene(pal, seed, w, h);
    var url = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg)
      .replace(/'/g, '%27').replace(/\(/g, '%28').replace(/\)/g, '%29');
    ART[key] = url;
    return url;
  }

  /* ============================================================
     Data
     ============================================================ */
  var MEDIA = [
    { id: 'dune', title: '沙丘：预言', en: 'DUNE: PROPHECY', type: 'tv', year: 2024, score: 8.4, genres: ['科幻', '冒险', '剧情'], pal: 'dune', progress: 0.42, epNum: 3, seasons: 2, continueWatching: true, epTitles: ['沙海初现', '预言之声', '姐妹会', '风起', '觉醒', '归途'], overview: '厄拉科斯的沙海之下，古老的预言正在苏醒。姐妹会的起源，藏在权力与信仰的缝隙里。' },
    { id: 'space', title: '星际穿越', en: 'INTERSTELLAR', type: 'movie', year: 2014, score: 9.4, genres: ['科幻', '冒险'], pal: 'space', runtime: 169, progress: 0.68, continueWatching: true, overview: '一支探险队穿越虫洞，为人类寻找新的家园。时间在星海彼岸，成了最昂贵的代价。' },
    { id: 'neon', title: '霓虹之城', en: 'NEON CITY', type: 'tv', year: 2025, score: 8.7, genres: ['悬疑', '犯罪'], pal: 'neon', progress: 0.18, epNum: 2, seasons: 2, continueWatching: true, overview: '雨夜、霓虹与一桩未解的失踪案。每一盏灯背后，都有人在说谎。' },
    { id: 'ocean', title: '深海回声', en: 'ECHOES OF THE DEEP', type: 'movie', year: 2023, score: 8.1, genres: ['科幻', '悬疑'], pal: 'ocean', runtime: 126, overview: '海面之下，信号来自三十年前。潜水员循着回声，走进了不该被打开的舱门。' },
    { id: 'forest', title: '迷雾森林', en: 'THE MIST WOODS', type: 'tv', year: 2022, score: 8.0, genres: ['悬疑', '奇幻'], pal: 'forest', progress: 0.77, epNum: 6, seasons: 1, continueWatching: true, overview: '小镇边缘的森林终年起雾，走进去的人，总会带回一个不属于自己的故事。' },
    { id: 'eclipse', title: '日蚀', en: 'ECLIPSE', type: 'movie', year: 2024, score: 8.6, genres: ['惊悚', '科幻'], pal: 'eclipse', runtime: 118, overview: '当最后一道光被吞没，城市陷入十二分钟的黑暗，也露出了另一副面孔。' },
    { id: 'glacier', title: '冰川纪元', en: 'GLACIER AGE', type: 'tv', year: 2025, score: 8.3, genres: ['剧情', '冒险'], pal: 'glacier', seasons: 1, overview: '极北科考站失联的第七天，一支搜救队踏上了没有归途的冰原。' },
    { id: 'amber', title: '沙海往事', en: 'AMBER SANDS', type: 'movie', year: 2021, score: 7.9, genres: ['剧情', '历史'], pal: 'amber', runtime: 134, overview: '一封迟到了四十年的信，让老人重新踏上穿越沙海的旧路。' },
    { id: 'violet', title: '极光以北', en: 'NORTH OF AURORA', type: 'movie', year: 2022, score: 8.2, genres: ['爱情', '剧情'], pal: 'violet', runtime: 112, overview: '在世界尽头的观测站，两个错过彼此的人，等来了一场极光。' },
    { id: 'teal', title: '潮汐', en: 'TIDE', type: 'tv', year: 2023, score: 7.8, genres: ['剧情', '家庭'], pal: 'teal', seasons: 1, overview: '海边小镇的夏天，潮水每天带走一点秘密，也带回一些旧人。' },
    { id: 'steel', title: '雪线之上', en: 'ABOVE THE SNOWLINE', type: 'movie', year: 2020, score: 8.5, genres: ['冒险', '纪录'], pal: 'steel', runtime: 98, overview: '六个人，一条没有地图的山脊，和一场提前到来的暴风雪。' },
    { id: 'ember', title: '余烬', en: 'EMBERS', type: 'tv', year: 2024, score: 8.4, genres: ['犯罪', '剧情'], pal: 'ember', seasons: 1, overview: '火灾之后的第三年，幸存者陆续收到同一封匿名信。' },
    { id: 'indigo', title: '星海彼岸', en: 'BEYOND THE STARS', type: 'movie', year: 2025, score: 8.8, genres: ['科幻', '剧情'], pal: 'indigo', runtime: 141, overview: '最后一艘方舟驶向未知星系，船上的人开始怀疑目的地是否真的存在。' },
    { id: 'crimson', title: '绯红之夏', en: 'CRIMSON SUMMER', type: 'tv', year: 2023, score: 7.6, genres: ['悬疑', '青春'], pal: 'crimson', seasons: 1, overview: '毕业那年的暑假，五个朋友约定保守一个秘密，直到第二年夏天。' },
    { id: 'moss', title: '苔原', en: 'THE TUNDRA', type: 'movie', year: 2019, score: 8.0, genres: ['剧情', '文艺'], pal: 'moss', runtime: 104, overview: '摄影师在苔原上住了一整年，只为了拍下同一块石头的四季。' },
    { id: 'unmatched', title: '未匹配文件', type: 'unknown', year: 2024, score: 0, genres: ['待整理'], pal: 'steel', pending: true, overview: 'Movie.2024.1080p.WEB-DL.H264-Unknown.mkv' }
  ];

  var PENDING_INIT = [
    { id: 'pm1', raw: 'Movie.2024.1080p.WEB-DL.H264-Unknown.mkv', hint: '文件名无法识别', conf: 38, char: '?' },
    { id: 'pm2', raw: '某段旅程.2024.4K.HDR.mkv', hint: '标题相似度偏低', conf: 52, char: '旅', pal: 'amber' }
  ];

  var state = {
    view: 'home',
    heroIndex: 0,
    filter: 'all',
    sort: 'recent',
    query: '',
    detailId: null,
    season: 1,
    pending: PENDING_INIT.slice(),
    bindingPid: null
  };

  /* ============================================================
     Helpers
     ============================================================ */
  function $(sel, root) { return (root || document).querySelector(sel); }
  function $$(sel, root) { return Array.prototype.slice.call((root || document).querySelectorAll(sel)); }
  function byId(id) { for (var i = 0; i < MEDIA.length; i++) if (MEDIA[i].id === id) return MEDIA[i]; return null; }
  function esc(s) { return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;'); }
  function ic(name, cls) { return '<svg class="icon' + (cls ? ' ' + cls : '') + '"><use href="#i-' + name + '"/></svg>'; }
  function pad2(n) { return (n < 10 ? '0' : '') + n; }
  function fmtTime(sec) {
    sec = Math.max(0, Math.floor(sec));
    var m = Math.floor(sec / 60), s = sec % 60;
    return (m < 60 ? pad2(m) : m) + ':' + pad2(s);
  }

  function toast(msg) {
    var root = $('#toastRoot');
    var el = document.createElement('div');
    el.className = 'toast';
    el.innerHTML = ic('check') + '<span>' + esc(msg) + '</span>';
    root.appendChild(el);
    setTimeout(function () {
      el.style.transition = 'opacity .3s, transform .3s';
      el.style.opacity = '0';
      el.style.transform = 'translateY(6px)';
      setTimeout(function () { if (el.parentNode) el.parentNode.removeChild(el); }, 320);
    }, 2200);
  }

  function updatePendingBadge() {
    var badge = $('#pendingBtn .dot-badge');
    if (!badge) return;
    if (state.pending.length) { badge.style.display = 'grid'; badge.textContent = state.pending.length; }
    else { badge.style.display = 'none'; }
  }

  function updateQueryBadge() {}

  /* ============================================================
     Home
     ============================================================ */
  var heroTimer = null;

  function heroSlide(m, i) {
    var epLabel = m.type === 'tv' ? 'S01E0' + (m.epNum || 1) : '';
    var cta = m.type === 'tv' ? (m.progress > 0 ? '继续观看 ' + epLabel : '立即播放') : '立即播放';
    var runtime = m.type === 'tv' ? '全 6 集' : m.runtime + ' 分钟';
    return '<article class="hero-slide' + (i === 0 ? ' active' : '') + '">' +
      '<div class="hero-bg" style="background-image:url(' + art(m.pal, m.id + '-bd', 'wide') + ')"></div>' +
      '<div class="hero-inner"><div class="hero-content">' +
        '<div class="hero-kicker">' + (m.type === 'tv' ? '本周精选 · 剧集' : '本周精选 · 电影') + '</div>' +
        '<h1>' + m.title + '</h1>' +
        '<p class="hero-en">' + m.en + '</p>' +
        '<div class="hero-meta">' +
          '<span class="score">' + ic('star') + m.score.toFixed(1) + '</span><span class="meta-dot"></span>' +
          '<span>' + m.year + '</span><span class="meta-dot"></span>' +
          '<span>' + m.genres.join(' / ') + '</span><span class="meta-dot"></span>' +
          '<span>' + runtime + '</span>' +
        '</div>' +
        '<p class="hero-overview">' + m.overview + '</p>' +
        '<div class="hero-actions">' +
          '<button class="btn btn-primary" data-play="' + m.id + '" data-ep="' + (m.epNum || 1) + '">' + ic('play') + cta + '</button>' +
          '<button class="btn btn-ghost" data-detail="' + m.id + '">' + ic('info') + '了解更多</button>' +
        '</div>' +
      '</div></div></article>';
  }

  function cwCard(m) {
    var pct = Math.round((m.progress || 0) * 100);
    var epLabel = m.type === 'tv' ? 'S01E0' + (m.epNum || 1) : '';
    return '<button class="cw-card" data-play="' + m.id + '" data-ep="' + (m.epNum || 1) + '">' +
      '<div class="cw-thumb">' +
        '<img src="' + art(m.pal, m.id + '-cw', 'cw') + '" alt="" loading="lazy"/>' +
        (epLabel ? '<span class="cw-ep">' + epLabel + '</span>' : '') +
        '<div class="cw-play"><span>' + ic('play') + '</span></div>' +
        '<div class="cw-progress"><i style="width:' + pct + '%"></i></div>' +
      '</div>' +
      '<div class="cw-title">' + m.title + '</div>' +
      '<div class="cw-meta"><span>' + (m.type === 'tv' ? '剧集 · ' + epLabel : '电影') + '</span><span class="meta-dot"></span><span>已看 ' + pct + '%</span></div>' +
    '</button>';
  }

  function posterCard(m) {
    if (m.pending) {
      return '<button class="pcard" data-pending-open>' +
        '<div class="poster" style="background:linear-gradient(160deg,#161b24,#0c0f15);display:grid;place-items:center;border:1px dashed rgba(255,255,255,.14)">' +
          '<div style="text-align:center;padding:16px"><div style="font-size:42px;font-weight:800;color:#445066;line-height:1">?</div><div style="margin-top:8px;font-size:11px;color:#66738a;letter-spacing:.08em">未匹配</div></div>' +
          '<span class="pbadge warn">未匹配</span>' +
        '</div>' +
        '<div class="pmeta"><div class="ptitle">未匹配文件</div><div class="psub"><span>Movie.2024.1080p…</span></div></div>' +
      '</button>';
    }
    return '<button class="pcard" data-detail="' + m.id + '">' +
      '<div class="poster">' +
        '<img src="' + art(m.pal, m.id, 'poster') + '" alt="" loading="lazy"/>' +
        '<span class="pbadge tl">' + (m.type === 'tv' ? '剧集' : '电影') + '</span>' +
        '<span class="pbadge tr">' + ic('star') + m.score.toFixed(1) + '</span>' +
        '<div class="poster-shade">' +
          '<div class="poster-overview">' + m.overview + '</div>' +
          '<div class="poster-cta"><span class="play-dot">' + ic('play') + '</span>' + (m.type === 'tv' ? '查看选集' : '播放') + '</div>' +
        '</div>' +
      '</div>' +
      '<div class="pmeta"><div class="ptitle">' + m.title + '</div>' +
        '<div class="psub"><span>' + m.year + '</span><span class="meta-dot"></span><span>' + m.genres[0] + '</span><span class="meta-dot"></span><span class="score">' + m.score.toFixed(1) + '</span></div>' +
      '</div>' +
    '</button>';
  }

  function startHeroTimer() {
    if (heroTimer) clearInterval(heroTimer);
    heroTimer = setInterval(function () {
      var slides = $$('.hero-slide');
      if (!slides.length) return;
      var next = (state.heroIndex + 1) % slides.length;
      setHero(next);
    }, 8000);
  }
  function stopHeroTimer() { if (heroTimer) { clearInterval(heroTimer); heroTimer = null; } }
  function setHero(i) {
    state.heroIndex = i;
    $$('.hero-slide').forEach(function (s, idx) { s.classList.toggle('active', idx === i); });
    $$('.hero-dot').forEach(function (d, idx) { d.classList.toggle('active', idx === i); });
  }
  function restartHeroTimer() { stopHeroTimer(); startHeroTimer(); }

  function renderHome() {
    var view = $('#view-home');
    var heroItems = [byId('dune'), byId('space'), byId('neon'), byId('indigo')];
    var cont = MEDIA.filter(function (m) { return m.continueWatching; });
    var recent = MEDIA.slice();
    state.heroIndex = 0;
    view.innerHTML =
      '<div class="hero" id="hero">' +
        heroItems.map(heroSlide).join('') +
        '<div class="hero-dots">' + heroItems.map(function (m, i) { return '<button class="hero-dot' + (i === 0 ? ' active' : '') + '" data-hero="' + i + '" aria-label="第' + (i + 1) + '个推荐"></button>'; }).join('') + '</div>' +
      '</div>' +
      '<div class="home-body">' +
        '<section class="section">' +
          '<div class="section-head"><h2 class="section-title">继续观看</h2><span class="section-sub">' + cont.length + ' 部未看完</span></div>' +
          '<div class="cw-row">' + cont.map(cwCard).join('') + '</div>' +
        '</section>' +
        '<section class="section">' +
          '<div class="section-head"><h2 class="section-title">最近添加</h2><span class="section-sub">' + recent.length + ' 部影片</span><span class="spacer"></span>' +
            '<button class="link-more" data-view="library">查看全部 ' + ic('arrow') + '</button></div>' +
          '<div class="poster-grid">' + recent.slice(0, 15).map(posterCard).join('') + '</div>' +
        '</section>' +
      '</div>';
    var hero = $('#hero');
    if (hero) {
      hero.addEventListener('mouseenter', stopHeroTimer);
      hero.addEventListener('mouseleave', startHeroTimer);
    }
    startHeroTimer();
  }

  /* ============================================================
     Library
     ============================================================ */
  function sortedFiltered() {
    var q = state.query.trim().toLowerCase();
    var arr = MEDIA.filter(function (m) {
      if (state.filter === 'pending') { if (!m.pending) return false; }
      else if (state.filter === 'movie') { if (m.type !== 'movie') return false; }
      else if (state.filter === 'tv') { if (m.type !== 'tv') return false; }
      if (q) {
        var hay = (m.title + ' ' + (m.en || '') + ' ' + (m.genres || []).join(' ') + ' ' + (m.overview || '')).toLowerCase();
        if (hay.indexOf(q) < 0) return false;
      }
      return true;
    });
    if (state.sort === 'score') arr.sort(function (a, b) { return b.score - a.score; });
    else if (state.sort === 'year') arr.sort(function (a, b) { return b.year - a.year; });
    else if (state.sort === 'title') arr.sort(function (a, b) { return a.title.localeCompare(b.title, 'zh'); });
    return arr;
  }

  var FILTERS = [['all', '全部'], ['movie', '电影'], ['tv', '剧集'], ['pending', '未匹配']];
  var SORTS = [['recent', '最近添加'], ['score', '评分最高'], ['year', '年份最新'], ['title', '标题排序']];

  function renderLibrary() {
    var view = $('#view-library');
    var items = sortedFiltered();
    var chips = FILTERS.map(function (f) {
      return '<button class="chip' + (state.filter === f[0] ? ' active' : '') + '" data-filter="' + f[0] + '">' + f[1] + '</button>';
    }).join('');
    var opts = SORTS.map(function (s) {
      return '<option value="' + s[0] + '"' + (state.sort === s[0] ? ' selected' : '') + '>' + s[1] + '</option>';
    }).join('');
    view.innerHTML =
      '<div class="page-head"><h1>片库</h1><p>共 ' + MEDIA.length + ' 部影片 · 本地整理，按需加载</p></div>' +
      '<section class="section" style="margin-top:0;margin-bottom:90px">' +
        '<div class="lib-bar">' +
          '<div class="chips">' + chips + '</div>' +
          '<select class="sort-select" id="sortSelect" aria-label="排序">' + opts + '</select>' +
          '<span class="lib-count">' + (state.query ? '搜索 “' + esc(state.query) + '” · ' : '') + '找到 ' + items.length + ' 部</span>' +
        '</div>' +
        (items.length
          ? '<div class="poster-grid">' + items.map(posterCard).join('') + '</div>'
          : '<div class="empty-state"><div class="big">没有找到相关影片</div><div>换个关键词，或清空搜索条件再试</div></div>') +
      '</section>';
  }

  /* ============================================================
     Detail
     ============================================================ */
  var EP_DESC = ['新的线索浮出水面，所有人的选择开始偏离原本的轨道。', '一段被刻意隐藏的往事，终于在这一集被翻开。', '风暴来临之前，最平静的那一刻往往最危险。', '当信任出现裂缝，真相反而成了最伤人的东西。', '退无可退的人，终于决定不再沉默。', '所有伏笔在此刻汇合，故事走向了意想不到的方向。'];

  function episodesFor(m, season) {
    var names = m.epTitles || ['序幕', '回声', '裂缝', '暗涌', '抉择', '归途'];
    return names.map(function (n, i) {
      var num = i + 1;
      var prog = 0;
      if (m.progress > 0) {
        if (num < (m.epNum || 1)) prog = 1;
        if (num === (m.epNum || 1)) prog = m.progress;
      }
      return { n: num, title: n, dur: 42 + ((i * 5 + season * 3) % 15), bound: num <= 5, progress: prog };
    });
  }

  function epRow(m, ep) {
    var pct = Math.round((ep.progress || 0) * 100);
    var seasonNo = m.seasons > 1 ? state.season : 1;
    return '<button class="ep-row" data-play="' + m.id + '" data-ep="' + ep.n + '">' +
      '<div class="ep-thumb"><img src="' + art(m.pal, m.id + '-s' + seasonNo + '-e' + ep.n, 'cw') + '" alt="" loading="lazy"/><span class="ep-num">EP ' + ep.n + '</span></div>' +
      '<div class="ep-main"><div class="ep-title">第 ' + ep.n + ' 集 · ' + ep.title + '</div>' +
        '<div class="ep-desc">S0' + seasonNo + 'E0' + ep.n + ' · ' + EP_DESC[(ep.n - 1) % EP_DESC.length] + '</div></div>' +
      '<div class="ep-side"><span class="ep-dur">' + ep.dur + ' 分钟</span>' +
        '<span class="ep-dm' + (ep.bound ? ' on' : '') + '"><i></i>' + (ep.bound ? '弹幕已就绪' : '无弹幕') + '</span></div>' +
      (pct > 0 ? '<span class="ep-progress" style="width:' + pct + '%"></span>' : '') +
    '</button>';
  }

  function renderDetail(id) {
    var m = byId(id);
    if (!m) return;
    var view = $('#view-detail');
    var isTv = m.type === 'tv';
    var epNow = m.epNum || 1;
    var ctaLabel = isTv ? (m.progress > 0 ? '继续观看 S01E0' + epNow : '从第一集播放') : '立即播放';
    var seasons = m.seasons || 1;
    if (state.season > seasons) state.season = 1;

    var hero =
      '<div class="detail-hero">' +
        '<div class="detail-bg" style="background-image:url(' + art(m.pal, m.id + '-bd', 'wide') + ')"></div>' +
        '<div class="detail-inner">' +
          '<div class="detail-poster"><img src="' + art(m.pal, m.id, 'poster') + '" alt=""/></div>' +
          '<div class="detail-info">' +
            '<div class="detail-kicker">' + (isTv ? '剧集' : '电影') + ' · TMDB 已匹配</div>' +
            '<h1 class="detail-title">' + m.title + '</h1>' +
            '<div class="detail-en">' + m.en + '</div>' +
            '<div class="detail-meta">' +
              '<span style="color:var(--gold);font-weight:700;display:inline-flex;align-items:center;gap:5px">' + ic('star') + m.score.toFixed(1) + '</span>' +
              '<span class="meta-dot"></span><span>' + m.year + '</span><span class="meta-dot"></span>' +
              '<span>' + (isTv ? '全 6 集 · 45 分钟/集' : m.runtime + ' 分钟') + '</span>' +
              m.genres.map(function (g) { return '<span class="tag">' + g + '</span>'; }).join('') +
            '</div>' +
            '<p class="detail-overview">' + m.overview + '</p>' +
            '<div class="detail-actions">' +
              '<button class="btn btn-primary" data-play="' + m.id + '" data-ep="' + (isTv ? epNow : 0) + '">' + ic('play') + ctaLabel + '</button>' +
              (isTv ? '<button class="btn btn-ghost" data-play="' + m.id + '" data-ep="1">' + ic('refresh') + '从第一集开始</button>' : '') +
            '</div>' +
          '</div>' +
        '</div>' +
      '</div>';

    var body = '';
    if (isTv) {
      var seasonChips = '';
      for (var s = 1; s <= seasons; s++) {
        seasonChips += '<button class="season-chip' + (state.season === s ? ' active' : '') + '" data-season="' + s + '">第 ' + s + ' 季</button>';
      }
      body = '<div class="detail-body">' +
        '<h2>选集</h2>' +
        '<div class="season-row">' + seasonChips + '</div>' +
        '<div class="ep-list">' + episodesFor(m, state.season).map(function (ep) { return epRow(m, ep); }).join('') + '</div>' +
      '</div>';
    } else {
      var similar = MEDIA.filter(function (x) { return !x.pending && x.id !== m.id && x.type === 'movie'; }).slice(0, 6);
      body = '<div class="detail-body">' +
        '<h2>你可能也喜欢</h2>' +
        '<div class="poster-grid">' + similar.map(posterCard).join('') + '</div>' +
      '</div>';
    }
    view.innerHTML = hero + body;
  }

  /* ============================================================
     Settings
     ============================================================ */
  function pendingRow(p) {
    var thumb = p.pal ? '<img src="' + art(p.pal, p.id + '-p', 'poster') + '" alt=""/>' : esc(p.char);
    return '<div class="pending-item">' +
      '<div class="pending-thumb">' + thumb + '</div>' +
      '<div><div class="pending-name">' + esc(p.raw) + '</div>' +
        '<div class="pending-reason"><span class="dot-amber"></span>' + p.hint + ' · 置信度 ' + p.conf + '%</div></div>' +
      '<button class="btn btn-soft btn-sm" data-bind="' + p.id + '">搜索匹配</button>' +
    '</div>';
  }

  function renderSettings() {
    var view = $('#view-settings');
    var pendingHtml = state.pending.length
      ? state.pending.map(pendingRow).join('')
      : '<div class="empty-state" style="padding:34px 10px"><div class="big" style="font-size:15px">全部整理完毕</div><div>没有待确认的影片了</div></div>';
    view.innerHTML =
      '<div class="settings-wrap">' +
        '<div class="page-head"><h1>设置与整理</h1><p>个人影库 · 只保留必要的管理项</p></div>' +
        '<div class="settings-grid">' +
          '<div>' +
            '<div class="panel">' +
              '<div class="panel-head"><h3>待整理</h3><span class="hint">' + state.pending.length + ' 条待确认</span></div>' +
              pendingHtml +
            '</div>' +
            '<div class="panel">' +
              '<div class="panel-head"><h3>任务</h3><span class="hint">后台自动运行</span></div>' +
              '<div class="task-row"><span style="width:68px">媒体刮削</span><div class="task-bar"><i style="width:62%"></i></div><span class="task-val">62%</span></div>' +
              '<div class="task-row"><span style="width:68px">待整理</span><div class="task-bar"><i style="width:' + Math.max(4, state.pending.length * 22) + '%;background:linear-gradient(90deg,var(--amber),#ff8a4c)"></i></div><span class="task-val">' + state.pending.length + ' 条</span></div>' +
              '<div class="task-row"><span style="width:68px">弹幕缓存</span><div class="task-bar"><i style="width:82%"></i></div><span class="task-val">82%</span></div>' +
            '</div>' +
          '</div>' +
          '<div>' +
            '<div class="panel">' +
              '<div class="panel-head"><h3>刮削与弹幕</h3><span class="hint">仅保存在服务端</span></div>' +
              '<div class="field"><label>TMDB API Key</label><div class="secret-row"><input class="input" type="password" value="8f2a7fcc7d4e6b10" readonly/><button class="btn btn-soft btn-sm" data-toast="已进入编辑模式（演示）">修改</button></div></div>' +
              '<div class="field-row">' +
                '<div class="field"><label>海报语言</label><select class="input" style="padding:0 10px"><option>简体中文 (zh-CN)</option><option>繁体中文 (zh-TW)</option><option>English (en-US)</option></select></div>' +
                '<div class="field"><label>最低匹配分</label><input class="input" value="0.60"/></div>' +
              '</div>' +
              '<div class="field"><label>LogVar 地址</label><input class="input" value="https://danmu-api.example.com/••••••" readonly/></div>' +
              '<div class="field" style="margin-bottom:4px"><label>LogVar Token</label><div class="secret-row"><input class="input" type="password" value="token-demo-xxxxxxxx" readonly/><button class="btn btn-soft btn-sm" data-toast="已进入编辑模式（演示）">修改</button></div></div>' +
              '<div class="toggle-row"><div><div class="t-title">新片自动刮削</div><div class="t-desc">入库后自动匹配 TMDB 元信息</div></div><button class="switch on" data-toggle></button></div>' +
              '<div class="toggle-row"><div><div class="t-title">默认开启弹幕</div><div class="t-desc">已绑定剧集开始播放时显示弹幕</div></div><button class="switch on" data-toggle></button></div>' +
              '<div class="panel-actions">' +
                '<button class="btn btn-soft btn-sm" data-toast="TMDB 连接正常 · 延迟 182ms">测试连接</button>' +
                '<button class="btn btn-accent btn-sm" data-toast="设置已保存">保存设置</button>' +
              '</div>' +
            '</div>' +
            '<div class="panel">' +
              '<div class="panel-head"><h3>缓存</h3><span class="hint">弹幕有效期 7 天</span></div>' +
              '<div class="toggle-row"><div><div class="t-title">已缓存 12 集弹幕</div><div class="t-desc">约 8.4 MB · 最早一条 3 天后过期</div></div>' +
                '<button class="btn btn-soft btn-sm" data-clean-cache>清理过期</button></div>' +
            '</div>' +
          '</div>' +
        '</div>' +
      '</div>';
  }

  /* ============================================================
     Pending bind modal
     ============================================================ */
  function openBindModal(pid) {
    var p = null;
    for (var i = 0; i < state.pending.length; i++) if (state.pending[i].id === pid) p = state.pending[i];
    if (!p) return;
    state.bindingPid = pid;
    var root = $('#modalRoot');
    root.innerHTML =
      '<div class="modal-mask">' +
        '<div class="modal" role="dialog" aria-modal="true">' +
          '<h3>搜索匹配</h3>' +
          '<p class="modal-sub">原文件：' + esc(p.raw) + '</p>' +
          '<div class="modal-search"><input class="input" id="bindSearch" placeholder="输入片名关键词，例如 沙丘" autocomplete="off"/></div>' +
          '<div id="candList"></div>' +
          '<div style="display:flex;justify-content:flex-end;margin-top:12px"><button class="btn btn-soft btn-sm" data-close-modal>取消</button></div>' +
        '</div>' +
      '</div>';
    renderCandidates('');
    var inp = $('#bindSearch');
    if (inp) { inp.focus(); inp.addEventListener('input', function () { renderCandidates(inp.value); }); }
  }

  function renderCandidates(q) {
    q = String(q || '').trim().toLowerCase();
    var list = MEDIA.filter(function (m) {
      if (m.pending) return false;
      if (!q) return true;
      return (m.title + ' ' + m.en + ' ' + m.genres.join(' ')).toLowerCase().indexOf(q) >= 0;
    }).slice(0, 6);
    var box = $('#candList');
    if (!box) return;
    if (!list.length) {
      box.innerHTML = '<div class="empty-state" style="padding:26px 10px"><div>没有匹配的候选</div><div style="font-size:12px;margin-top:4px">换个关键词再试</div></div>';
      return;
    }
    box.innerHTML = list.map(function (m) {
      return '<button class="cand" data-pick="' + m.id + '">' +
        '<div class="cand-poster"><img src="' + art(m.pal, m.id, 'poster') + '" alt=""/></div>' +
        '<div><div class="cand-name">' + m.title + '</div>' +
          '<div class="cand-sub">' + m.year + ' · ' + (m.type === 'tv' ? '剧集' : '电影') + ' · ' + m.genres.join(' / ') + ' · ' + m.score.toFixed(1) + ' 分</div></div>' +
        '<span class="cand-pick">选择</span>' +
      '</button>';
    }).join('');
  }

  function closeModal() { $('#modalRoot').innerHTML = ''; }

  function bindPending(pickId) {
    var m = byId(pickId);
    if (!m) return;
    var pid = state.bindingPid;
    state.pending = state.pending.filter(function (p) { return p.id !== pid; });
    if (pid === 'pm1') {
      MEDIA = MEDIA.filter(function (x) { return x.id !== 'unmatched'; });
    }
    state.bindingPid = null;
    closeModal();
    updatePendingBadge();
    renderSettings();
    toast('已绑定《' + m.title + '》');
  }

  /* ============================================================
     Player
     ============================================================ */
  var P = {
    item: null, ep: 0, time: 0, duration: 0, playing: false, skipped: false,
    introEnd: 0, outroStart: 0, skipEnabled: true, outroDone: false, skip: null,
    dmOn: true, dmOpacity: 0.8, dmSize: 1, dmSpeed: 1,
    dm: [], cursor: 0, active: [], raf: 0, lastTs: 0, idleTimer: 0,
    cv: null, ctx: null, cw: 0, ch: 0, keyHandler: null
  };

  var SKIP_MAP = {};
  function skipKey(m, ep) { return m.id + '-e' + ep; }
  function defaultSkip(m, ep, duration) {
    var intro = m.type === 'tv' ? (72 + (ep * 7) % 28) : 0;
    var outro = duration - (78 + (ep * 11) % 36);
    if (outro < duration * 0.8) outro = duration * 0.9;
    return { introEnd: intro, outroStart: outro, enabled: true };
  }
  function getSkip(m, ep, duration) {
    var k = skipKey(m, ep);
    if (!SKIP_MAP[k]) SKIP_MAP[k] = defaultSkip(m, ep, duration);
    return SKIP_MAP[k];
  }

  function makeDanmaku(seedKey, duration) {
    var rnd = makeRng(hashStr(seedKey));
    var texts = ['前方高能', '来了来了', '这段配乐绝了', '名场面', '细节拉满', '泪目', '太美了', '镜头语言满分', '刷第二遍', '这里伏笔', '高能预警', '演技炸裂', '就等这一幕', '封神', '起鸡皮疙瘩了', '这段节奏真好', '终于等到', '配色太舒服了', '好演员', '封神制作'];
    var colors = ['#FFFFFF', '#FFFFFF', '#FFFFFF', '#FFFFFF', '#FFD166', '#7FD1FF', '#FF9AD5'];
    var arr = [];
    var limit = Math.min(duration, 720);
    for (var i = 0; i < 150; i++) {
      arr.push({
        time: 3 + rnd() * (limit - 3),
        text: texts[Math.floor(rnd() * texts.length)],
        color: colors[Math.floor(rnd() * colors.length)],
        size: rnd() > 0.85 ? 22 : 17,
        lane: Math.floor(rnd() * 6),
        speed: 95 + rnd() * 70
      });
    }
    arr.sort(function (a, b) { return a.time - b.time; });
    return arr;
  }

  function dmPopHTML(m, ep) {
    return '<div class="dm-pop hidden" id="dmPop">' +
      '<h4>弹幕设置<button class="pbtn" id="dmPopClose" style="width:28px;height:28px">' + ic('x') + '</button></h4>' +
      '<div class="dm-row"><span>不透明度</span><input class="dm-slider" id="dmOpacity" type="range" min="20" max="100" value="80"/><span class="dm-value" id="dmOpacityVal">80%</span></div>' +
      '<div class="dm-row"><span>字号</span><div class="dm-seg" id="dmSizeSeg"><button data-size="0">小</button><button data-size="1" class="active">中</button><button data-size="2">大</button></div></div>' +
      '<div class="dm-row"><span>速度</span><div class="dm-seg" id="dmSpeedSeg"><button data-speed="0">慢</button><button data-speed="1" class="active">中</button><button data-speed="2">快</button></div></div>' +
      '<div class="dm-row" style="margin-bottom:0"><span>关键词</span><input class="input" style="height:34px;font-size:12.5px" placeholder="屏蔽关键词，逗号分隔"/></div>' +
      '<div class="pop-foot"><span>' + (m.type === 'tv' ? 'S01E0' + ep : '正片') + ' · 已绑定 LogVar · ' + '150 条</span><span style="color:var(--accent)">自动保存</span></div>' +
    '</div>';
  }

  function skipPopHTML(m, ep) {
    var label = m.type === 'tv' ? 'S01E0' + ep : '正片';
    return '<div class="dm-pop skip-pop hidden" id="skipPop">' +
      '<h4>片头片尾 · ' + label + '<button class="pbtn" id="skipPopClose" style="width:28px;height:28px">' + ic('x') + '</button></h4>' +
      '<div class="skip-note">按单集保存，每一集可以单独设置。播放到片头或片尾区间时会出现跳过提示。</div>' +
      '<div class="skip-field">' +
        '<div class="skip-field-head"><span>片头结束</span><span class="skip-val" id="skipIntroVal">未设置</span></div>' +
        '<div class="skip-field-row">' +
          '<button class="btn btn-soft btn-sm" id="markIntro">以当前时间为片头结束</button>' +
          '<button class="btn btn-soft btn-sm icon-only" id="clearIntro" aria-label="清除片头">' + ic('x') + '</button>' +
        '</div>' +
      '</div>' +
      '<div class="skip-field">' +
        '<div class="skip-field-head"><span>片尾开始</span><span class="skip-val" id="skipOutroVal">未设置</span></div>' +
        '<div class="skip-field-row">' +
          '<button class="btn btn-soft btn-sm" id="markOutro">以当前时间为片尾开始</button>' +
          '<button class="btn btn-soft btn-sm icon-only" id="clearOutro" aria-label="清除片尾">' + ic('x') + '</button>' +
        '</div>' +
      '</div>' +
      '<div class="toggle-row"><div><div class="t-title">启用跳过</div><div class="t-desc">片头自动跳过，片尾倒计时进入下一集</div></div><button class="switch on" id="skipEnable"></button></div>' +
      '<div class="pop-foot"><span>仅对当前集生效</span><button class="link-btn" id="applySeason">应用到整季</button></div>' +
    '</div>';
  }

  function updateSkipUI() {
    if (!P.item) return;
    var iv = $('#skipIntroVal'), ov = $('#skipOutroVal');
    if (iv) iv.textContent = P.skip.introEnd > 0 ? fmtTime(P.skip.introEnd) : '未设置';
    if (ov) ov.textContent = P.skip.outroStart > 0 ? fmtTime(P.skip.outroStart) : '未设置';
    var iseg = $('#introSeg'), oseg = $('#outroSeg');
    if (iseg) iseg.style.width = (P.introEnd > 0 ? (P.introEnd / P.duration * 100) : 0) + '%';
    if (oseg) oseg.style.width = (P.outroStart > 0 ? ((P.duration - P.outroStart) / P.duration * 100) : 0) + '%';
    var sw = $('#skipEnable'); if (sw) sw.classList.toggle('on', P.skipEnabled);
    var ol = $('#outroLabel'); if (ol) ol.textContent = P.item.type === 'tv' ? '下一集' : '跳过片尾';
  }

  function goNextFromOutro() {
    if (!P.item) return;
    if (P.item.type === 'tv') {
      var next = P.ep >= 6 ? 1 : P.ep + 1;
      var title = P.item.title;
      openPlayer(P.item.id, next);
      toast('正在播放 ' + title + ' · S01E0' + next);
    } else {
      P.time = P.duration;
      setPlaying(false);
      updatePlayerUI();
      toast('正片已结束');
    }
  }

  function openPlayer(id, ep) {
    var m = byId(id);
    if (!m || m.pending) return;
    stopHeroTimer();
    var isTv = m.type === 'tv';
    ep = isTv ? Math.max(1, ep || m.epNum || 1) : 0;
    P.item = m; P.ep = ep;
    P.duration = isTv ? 45 * 60 + 20 : (m.runtime || 118) * 60;
    P.skip = getSkip(m, ep, P.duration);
    P.introEnd = P.skip.introEnd || 0;
    P.outroStart = P.skip.outroStart || 0;
    P.skipEnabled = P.skip.enabled !== false;
    P.outroDone = false;
    P.time = 0;
    P.playing = true;
    P.skipped = false;
    P.lastTs = 0;
    P.dm = makeDanmaku(m.id + '-e' + ep, P.duration);
    P.cursor = 0;
    P.active = [];
    P.cw = 0; P.ch = 0;

    var epTitle = isTv ? '第 ' + ep + ' 集' : '';
    var view = $('#playerView');
    view.innerHTML =
      '<div class="player-stage" id="stage">' +
        '<div class="player-video" style="background-image:url(' + art(m.pal, m.id + '-s1-e' + ep + '-bd', 'wide') + ')"></div>' +
        '<div class="player-vignette"></div>' +
        '<canvas class="dm-canvas" id="dmCanvas"></canvas>' +
        '<div class="player-center"><button class="big-play" id="bigPlay" aria-label="播放或暂停">' + ic('pause') + '</button></div>' +
      '</div>' +
      '<div class="player-top">' +
        '<button class="player-back" id="playerBack" aria-label="返回">' + ic('back') + '</button>' +
        '<div class="player-head-info"><div class="player-head-title">' + m.title + (isTv ? ' · S01E0' + ep : '') + '</div>' +
          '<div class="player-head-sub">' + m.year + ' · ' + m.genres.join(' / ') + ' · ' + (isTv ? epTitle + ' · ' + P.dm.length + ' 条弹幕' : '正片') + '</div></div>' +
        '<span class="spacer"></span>' +
        '<span class="player-chip">LogVar 弹幕</span>' +
        '<span class="player-chip">1080P · 直链</span>' +
      '</div>' +
      '<button class="skip-pill" id="skipPill">跳过片头 <span class="cnt">3</span></button>' +
      '<button class="skip-pill hidden" id="outroPill"><span id="outroLabel">下一集</span> <span class="cnt" id="outroCnt">5</span></button>' +
      dmPopHTML(m, ep) +
      skipPopHTML(m, ep) +
      '<div class="player-bottom">' +
        '<div class="player-progress" id="prog"><div class="track">' +
          '<span class="buffered" style="width:74%"></span>' +
          '<span class="intro" id="introSeg" style="width:' + (P.introEnd / P.duration * 100) + '%"></span>' +
          '<span class="outro" id="outroSeg" style="width:' + (P.outroStart ? ((P.duration - P.outroStart) / P.duration * 100) : 0) + '%"></span>' +
          '<span class="played" id="played"></span><span class="knob" id="knob"></span>' +
        '</div></div>' +
        '<div class="player-controls">' +
          '<button class="pbtn" id="playBtn" aria-label="播放或暂停">' + ic('pause') + '</button>' +
          '<button class="pbtn" id="nextBtn" aria-label="下一集">' + ic('next') + '</button>' +
          '<button class="pbtn" id="volBtn" aria-label="音量">' + ic('volume') + '</button>' +
          '<span class="p-time"><span id="tCur">00:00</span> / <span id="tDur">' + fmtTime(P.duration) + '</span></span>' +
          '<span class="p-spacer"></span>' +
          '<button class="pbtn" id="skipCfg" aria-label="片头片尾设置">' + ic('cut') + '</button>' +
          '<button class="pbtn dm-on" id="dmBtn" aria-label="弹幕开关">' + ic('dm') + '</button>' +
          '<button class="pbtn" id="dmCfg" aria-label="弹幕设置">' + ic('sliders') + '</button>' +
          '<button class="pbtn" id="fsBtn" aria-label="全屏">' + ic('full') + '</button>' +
        '</div>' +
      '</div>';

    if (P.keyHandler) { document.removeEventListener('keydown', P.keyHandler); P.keyHandler = null; }
    if (P.idleTimer) { clearTimeout(P.idleTimer); P.idleTimer = 0; }
    view.classList.remove('hidden');
    view.classList.add('playing');
    view.classList.remove('paused', 'idle');
    document.body.classList.add('no-scroll');

    P.cv = $('#dmCanvas');
    P.ctx = P.cv ? P.cv.getContext('2d') : null;
    resizeCanvas();

    bindPlayerEvents();
    updateSkipUI();
    updatePlayerUI();
    if (P.raf) cancelAnimationFrame(P.raf);
    P.lastTs = 0;
    P.raf = requestAnimationFrame(playerLoop);
  }

  function closePlayer() {
    if (P.raf) { cancelAnimationFrame(P.raf); P.raf = 0; }
    if (P.idleTimer) { clearTimeout(P.idleTimer); P.idleTimer = 0; }
    if (P.keyHandler) { document.removeEventListener('keydown', P.keyHandler); P.keyHandler = null; }
    var view = $('#playerView');
    view.classList.add('hidden');
    view.innerHTML = '';
    view.classList.remove('playing', 'paused', 'idle');
    document.body.classList.remove('no-scroll');
    P.item = null; P.playing = false; P.active = []; P.cv = null; P.ctx = null;
    if (document.fullscreenElement) { try { document.exitFullscreen(); } catch (err) {} }
  }

  function resizeCanvas() {
    if (!P.cv || !P.ctx) return;
    var stage = $('#stage');
    if (!stage) return;
    var rect = stage.getBoundingClientRect();
    var dpr = Math.min(2, window.devicePixelRatio || 1);
    P.cv.width = Math.round(rect.width * dpr);
    P.cv.height = Math.round(rect.height * dpr);
    P.ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    P.cw = rect.width; P.ch = rect.height;
  }

  function firstIndexAfter(t) {
    for (var i = 0; i < P.dm.length; i++) if (P.dm[i].time > t) return i;
    return P.dm.length;
  }

  function resetDanmaku() {
    P.active = [];
    P.cursor = firstIndexAfter(P.time);
    if (P.ctx && P.cw) P.ctx.clearRect(0, 0, P.cw, P.ch);
  }

  function setPlaying(on) {
    P.playing = on;
    var view = $('#playerView');
    view.classList.toggle('playing', on);
    view.classList.toggle('paused', !on);
    var icon = on ? 'pause' : 'play';
    var pb = $('#playBtn'), bp = $('#bigPlay');
    if (pb) pb.innerHTML = ic(icon);
    if (bp) bp.innerHTML = ic(icon);
    if (on) { P.lastTs = 0; pushIdle(); } else { view.classList.remove('idle'); }
  }

  function seekTo(t) {
    P.time = Math.max(0, Math.min(P.duration, t));
    P.skipped = true;
    P.outroDone = false;
    resetDanmaku();
    updatePlayerUI();
  }

  function skipIntro() {
    if (P.introEnd <= 0) return;
    P.skipped = true;
    P.time = P.introEnd;
    resetDanmaku();
    updatePlayerUI();
    var pill = $('#skipPill');
    if (pill) pill.classList.add('hidden');
    toast('已跳过片头');
  }

  function updatePlayerUI() {
    if (!P.item) return;
    var played = $('#played'), knob = $('#knob'), tCur = $('#tCur');
    var ratio = P.duration ? P.time / P.duration : 0;
    if (played) played.style.width = (ratio * 100).toFixed(2) + '%';
    if (knob) knob.style.left = (ratio * 100).toFixed(2) + '%';
    if (tCur) tCur.textContent = fmtTime(P.time);
    var pill = $('#skipPill');
    if (pill) {
      if (P.skipEnabled && P.introEnd > 0 && !P.skipped && P.time < P.introEnd) {
        pill.classList.remove('hidden');
        var cnt = pill.querySelector('.cnt');
        if (cnt) cnt.textContent = String(Math.max(1, Math.ceil(Math.min(3, P.introEnd) - P.time)));
      } else {
        pill.classList.add('hidden');
      }
    }
    var opill = $('#outroPill');
    if (opill) {
      if (P.skipEnabled && P.outroStart > 0 && P.time >= P.outroStart && P.time < P.duration && !P.outroDone) {
        opill.classList.remove('hidden');
        var ocnt = $('#outroCnt');
        if (ocnt) ocnt.textContent = String(Math.max(1, Math.ceil(P.outroStart + 5 - P.time)));
      } else {
        opill.classList.add('hidden');
      }
    }
  }

  function drawDanmaku(dt) {
    if (!P.ctx || !P.cw) return;
    var ctx = P.ctx, w = P.cw, h = P.ch;
    ctx.clearRect(0, 0, w, h);
    if (!P.dmOn) return;
    var speedMul = P.dmSpeed === 0 ? 0.78 : (P.dmSpeed === 2 ? 1.35 : 1);
    var sizeMul = P.dmSize === 0 ? 0.84 : (P.dmSize === 2 ? 1.24 : 1);
    if (P.playing) {
      while (P.cursor < P.dm.length && P.dm[P.cursor].time <= P.time) {
        var d = P.dm[P.cursor++];
        P.active.push({ text: d.text, color: d.color, size: d.size, lane: d.lane, x: w + 30, speed: d.speed * (w / 1280) });
      }
      for (var i = P.active.length - 1; i >= 0; i--) {
        var a = P.active[i];
        a.x -= a.speed * speedMul * dt;
        if (a.x < -420) P.active.splice(i, 1);
      }
    }
    var scale = Math.max(0.72, w / 1280);
    var baseY = h * 0.12;
    var laneH = Math.min(46, h * 0.072);
    for (var j = 0; j < P.active.length; j++) {
      var it = P.active[j];
      var fs = it.size * scale * sizeMul;
      ctx.font = '600 ' + fs.toFixed(1) + 'px "PingFang SC","Microsoft YaHei",sans-serif';
      ctx.textBaseline = 'middle';
      ctx.globalAlpha = P.dmOpacity;
      ctx.lineWidth = Math.max(2, fs * 0.15);
      ctx.strokeStyle = 'rgba(0,0,0,0.62)';
      ctx.strokeText(it.text, it.x, baseY + it.lane * laneH);
      ctx.fillStyle = it.color;
      ctx.fillText(it.text, it.x, baseY + it.lane * laneH);
    }
    ctx.globalAlpha = 1;
  }

  function playerLoop(ts) {
    if (!P.item) return;
    if (!P.lastTs) P.lastTs = ts;
    var dt = Math.min(0.05, (ts - P.lastTs) / 1000);
    P.lastTs = ts;
    if (P.playing) {
      P.time += dt;
      if (P.time >= P.duration) { P.time = P.duration; setPlaying(false); }
      if (P.skipEnabled && P.introEnd > 0 && !P.skipped && P.time >= Math.min(3, P.introEnd)) {
        P.skipped = true;
        P.time = P.introEnd;
        resetDanmaku();
        toast('已自动跳过片头');
      }
      if (P.skipEnabled && P.outroStart > 0 && P.time >= P.outroStart && !P.outroDone && P.time >= P.outroStart + 5) {
        P.outroDone = true;
        goNextFromOutro();
        return;
      }
      updatePlayerUI();
    }
    drawDanmaku(dt);
    P.raf = requestAnimationFrame(playerLoop);
  }

  function pushIdle() {
    var view = $('#playerView');
    view.classList.remove('idle');
    if (P.idleTimer) clearTimeout(P.idleTimer);
    P.idleTimer = setTimeout(function () {
      if (P.playing && P.item) view.classList.add('idle');
    }, 2800);
  }

  function bindPlayerEvents() {
    var view = $('#playerView');
    var back = $('#playerBack'), playBtn = $('#playBtn'), bigPlay = $('#bigPlay');
    var nextBtn = $('#nextBtn'), volBtn = $('#volBtn'), dmBtn = $('#dmBtn'), dmCfg = $('#dmCfg'), fsBtn = $('#fsBtn');
    var skipPill = $('#skipPill'), prog = $('#prog'), stage = $('#stage');
    var dmPop = $('#dmPop'), dmPopClose = $('#dmPopClose');
    var skipCfg = $('#skipCfg'), skipPop = $('#skipPop'), skipPopClose = $('#skipPopClose');
    var outroPill = $('#outroPill');

    if (back) back.addEventListener('click', closePlayer);
    if (playBtn) playBtn.addEventListener('click', function () { setPlaying(!P.playing); });
    if (bigPlay) bigPlay.addEventListener('click', function (e) { e.stopPropagation(); setPlaying(!P.playing); });
    if (stage) stage.addEventListener('click', function (e) {
      if (e.target.closest('.big-play')) return;
      setPlaying(!P.playing);
    });
    if (skipPill) skipPill.addEventListener('click', function (e) { e.stopPropagation(); skipIntro(); });
    if (outroPill) outroPill.addEventListener('click', function (e) {
      e.stopPropagation();
      P.outroDone = true;
      goNextFromOutro();
    });

    if (nextBtn) nextBtn.addEventListener('click', function () {
      if (!P.item || P.item.type !== 'tv') { toast('这已经是正片啦'); return; }
      var eps = 6;
      var next = P.ep >= eps ? 1 : P.ep + 1;
      openPlayer(P.item.id, next);
      toast('正在播放 S01E0' + next);
    });

    if (volBtn) volBtn.addEventListener('click', function () {
      volBtn.style.opacity = volBtn.style.opacity === '0.45' ? '1' : '0.45';
      toast(volBtn.style.opacity === '0.45' ? '已静音' : '已恢复音量');
    });

    if (dmBtn) dmBtn.addEventListener('click', function () {
      P.dmOn = !P.dmOn;
      dmBtn.classList.toggle('dm-on', P.dmOn);
      if (!P.dmOn && P.ctx && P.cw) P.ctx.clearRect(0, 0, P.cw, P.ch);
      toast(P.dmOn ? '弹幕已开启' : '弹幕已关闭');
    });

    if (dmCfg) dmCfg.addEventListener('click', function (e) {
      e.stopPropagation();
      if (skipPop) skipPop.classList.add('hidden');
      if (dmPop) dmPop.classList.toggle('hidden');
    });
    if (dmPopClose) dmPopClose.addEventListener('click', function () { if (dmPop) dmPop.classList.add('hidden'); });
    if (dmPop) dmPop.addEventListener('click', function (e) { e.stopPropagation(); });

    if (skipCfg) skipCfg.addEventListener('click', function (e) {
      e.stopPropagation();
      if (dmPop) dmPop.classList.add('hidden');
      if (skipPop) skipPop.classList.toggle('hidden');
    });
    if (skipPopClose) skipPopClose.addEventListener('click', function () { if (skipPop) skipPop.classList.add('hidden'); });
    if (skipPop) skipPop.addEventListener('click', function (e) { e.stopPropagation(); });

    var markIntro = $('#markIntro'), clearIntro = $('#clearIntro');
    var markOutro = $('#markOutro'), clearOutro = $('#clearOutro');
    if (markIntro) markIntro.addEventListener('click', function () {
      P.skip.introEnd = Math.round(P.time);
      P.introEnd = P.skip.introEnd;
      P.skipped = P.time >= P.introEnd;
      updateSkipUI();
      updatePlayerUI();
      toast('片头结束已设为 ' + fmtTime(P.introEnd) + '（仅当前集）');
    });
    if (clearIntro) clearIntro.addEventListener('click', function () {
      P.skip.introEnd = 0;
      P.introEnd = 0;
      P.skipped = true;
      updateSkipUI();
      updatePlayerUI();
      toast('已清除当前集的片头设置');
    });
    if (markOutro) markOutro.addEventListener('click', function () {
      P.skip.outroStart = Math.round(P.time);
      P.outroStart = P.skip.outroStart;
      P.outroDone = P.time >= P.outroStart;
      updateSkipUI();
      updatePlayerUI();
      toast('片尾开始已设为 ' + fmtTime(P.outroStart) + '（仅当前集）');
    });
    if (clearOutro) clearOutro.addEventListener('click', function () {
      P.skip.outroStart = 0;
      P.outroStart = 0;
      P.outroDone = false;
      updateSkipUI();
      updatePlayerUI();
      toast('已清除当前集的片尾设置');
    });
    var skipEnable = $('#skipEnable');
    if (skipEnable) skipEnable.addEventListener('click', function () {
      P.skipEnabled = !P.skipEnabled;
      P.skip.enabled = P.skipEnabled;
      updateSkipUI();
      updatePlayerUI();
      toast(P.skipEnabled ? '已启用本集跳过' : '已关闭本集跳过');
    });
    var applySeason = $('#applySeason');
    if (applySeason) applySeason.addEventListener('click', function () {
      if (!P.item || P.item.type !== 'tv') { toast('电影没有整季可应用'); return; }
      for (var e = 1; e <= 6; e++) {
        SKIP_MAP[skipKey(P.item, e)] = { introEnd: P.skip.introEnd, outroStart: P.skip.outroStart, enabled: P.skipEnabled };
      }
      toast('已应用到《' + P.item.title + '》第 1 季全部 6 集');
    });

    var op = $('#dmOpacity'), opVal = $('#dmOpacityVal');
    if (op) op.addEventListener('input', function () {
      P.dmOpacity = Number(op.value) / 100;
      if (opVal) opVal.textContent = op.value + '%';
    });
    var sizeSeg = $('#dmSizeSeg');
    if (sizeSeg) sizeSeg.addEventListener('click', function (e) {
      var b = e.target.closest('button[data-size]');
      if (!b) return;
      P.dmSize = Number(b.getAttribute('data-size'));
      $$('button', sizeSeg).forEach(function (x) { x.classList.toggle('active', x === b); });
    });
    var speedSeg = $('#dmSpeedSeg');
    if (speedSeg) speedSeg.addEventListener('click', function (e) {
      var b = e.target.closest('button[data-speed]');
      if (!b) return;
      P.dmSpeed = Number(b.getAttribute('data-speed'));
      $$('button', speedSeg).forEach(function (x) { x.classList.toggle('active', x === b); });
    });

    if (fsBtn) fsBtn.addEventListener('click', function () {
      if (document.fullscreenElement) { try { document.exitFullscreen(); } catch (err) {} }
      else if (view.requestFullscreen) { view.requestFullscreen().catch(function () { toast('当前环境不支持全屏'); }); }
      else { toast('当前环境不支持全屏'); }
    });

    if (prog) prog.addEventListener('click', function (e) {
      e.stopPropagation();
      var rect = prog.getBoundingClientRect();
      var ratio = (e.clientX - rect.left) / rect.width;
      seekTo(ratio * P.duration);
    });

    P.keyHandler = function (e) {
      if (!P.item) return;
      var tag = (e.target && e.target.tagName) || '';
      if (tag === 'INPUT' || tag === 'TEXTAREA') return;
      if (e.code === 'Space') { e.preventDefault(); setPlaying(!P.playing); }
      else if (e.code === 'ArrowRight') { seekTo(P.time + 5); }
      else if (e.code === 'ArrowLeft') { seekTo(P.time - 5); }
      else if (e.key === 'Escape') { closePlayer(); }
      else if (e.key === 'd' || e.key === 'D') { if (dmBtn) dmBtn.click(); }
      else if (e.key === 's' || e.key === 'S') { skipIntro(); }
    };
    document.addEventListener('keydown', P.keyHandler);
    pushIdle();
    // Big play icon matches state
    var icon = P.playing ? 'pause' : 'play';
    if (playBtn) playBtn.innerHTML = ic(icon);
    if (bigPlay) bigPlay.innerHTML = ic(icon);
  }

  /* ============================================================
     Navigation + global events
     ============================================================ */
  function hideAllViews() {
    ['home', 'library', 'detail', 'settings'].forEach(function (v) {
      var el = $('#view-' + v);
      if (el) el.classList.toggle('hidden', true);
    });
  }

  function showView(name) {
    stopHeroTimer();
    state.view = name;
    hideAllViews();
    var target = $('#view-' + name);
    if (target) target.classList.remove('hidden');
    $$('.navlink').forEach(function (b) { b.classList.toggle('active', b.getAttribute('data-view') === name); });
    window.scrollTo(0, 0);
    if (name === 'home') { state.heroIndex = 0; renderHome(); }
    else if (name === 'library') renderLibrary();
    else if (name === 'settings') renderSettings();
    updatePendingBadge();
  }

  function showDetail(id) {
    stopHeroTimer();
    state.view = 'detail';
    state.detailId = id;
    state.season = 1;
    hideAllViews();
    var target = $('#view-detail');
    if (target) target.classList.remove('hidden');
    $$('.navlink').forEach(function (b) { b.classList.remove('active'); });
    window.scrollTo(0, 0);
    renderDetail(id);
    updatePendingBadge();
  }

  function init() {
    updatePendingBadge();
    renderHome();

    var topbar = $('#topbar');
    window.addEventListener('scroll', function () {
      if (topbar) topbar.classList.toggle('scrolled', window.scrollY > 24);
    }, { passive: true });

    var searchWrap = $('#searchWrap'), searchInput = $('#globalSearch'), searchBtn = $('#searchBtn');
    if (searchBtn) searchBtn.addEventListener('click', function (e) {
      e.stopPropagation();
      if (searchWrap.classList.contains('open') && !searchInput.value) {
        searchWrap.classList.remove('open');
      } else {
        searchWrap.classList.add('open');
        searchInput.focus();
      }
    });
    if (searchInput) searchInput.addEventListener('input', function () {
      state.query = searchInput.value;
      if (state.view !== 'library') showView('library');
      else renderLibrary();
    });
    document.addEventListener('click', function (e) {
      if (searchWrap && !e.target.closest('#searchWrap') && !searchInput.value) searchWrap.classList.remove('open');
    });

    var pv = $('#playerView');
    if (pv) {
      pv.addEventListener('mousemove', function () { if (P.item) pushIdle(); });
      pv.addEventListener('click', function (e) {
        var pop = $('#dmPop'), spop = $('#skipPop');
        if (!P.item) return;
        if (pop && !pop.classList.contains('hidden') && !e.target.closest('#dmPop') && !e.target.closest('#dmCfg')) pop.classList.add('hidden');
        if (spop && !spop.classList.contains('hidden') && !e.target.closest('#skipPop') && !e.target.closest('#skipCfg')) spop.classList.add('hidden');
      });
    }

    var pendingBtn = $('#pendingBtn'), settingsBtn = $('#settingsBtn');
    if (pendingBtn) pendingBtn.addEventListener('click', function () { showView('settings'); });
    if (settingsBtn) settingsBtn.addEventListener('click', function () { showView('settings'); });

    document.addEventListener('click', function (e) {
      var el;
      if ((el = e.target.closest('[data-view]'))) { showView(el.getAttribute('data-view')); return; }
      if ((el = e.target.closest('[data-hero]'))) { setHero(parseInt(el.getAttribute('data-hero'), 10)); restartHeroTimer(); return; }
      if ((el = e.target.closest('[data-detail]'))) { showDetail(el.getAttribute('data-detail')); return; }
      if ((el = e.target.closest('[data-play]'))) { openPlayer(el.getAttribute('data-play'), parseInt(el.getAttribute('data-ep') || '0', 10)); return; }
      if ((el = e.target.closest('[data-filter]'))) { state.filter = el.getAttribute('data-filter'); renderLibrary(); return; }
      if ((el = e.target.closest('[data-season]'))) { state.season = parseInt(el.getAttribute('data-season'), 10); renderDetail(state.detailId); return; }
      if ((el = e.target.closest('[data-pending-open]'))) { showView('settings'); return; }
      if ((el = e.target.closest('[data-bind]'))) { openBindModal(el.getAttribute('data-bind')); return; }
      if ((el = e.target.closest('[data-pick]'))) { bindPending(el.getAttribute('data-pick')); return; }
      if ((el = e.target.closest('[data-close-modal]'))) { closeModal(); return; }
      if (e.target.classList && e.target.classList.contains('modal-mask')) { closeModal(); return; }
      if ((el = e.target.closest('[data-toast]'))) { toast(el.getAttribute('data-toast')); return; }
      if ((el = e.target.closest('[data-toggle]'))) { el.classList.toggle('on'); return; }
      if ((el = e.target.closest('[data-clean-cache]'))) { toast('已清理 3 条过期弹幕缓存'); return; }
    });

    document.addEventListener('change', function (e) {
      if (e.target && e.target.id === 'sortSelect') {
        state.sort = e.target.value;
        renderLibrary();
      }
    });

    window.addEventListener('resize', function () {
      if (P.item && P.cv) resizeCanvas();
    });

    // Optional deep links for demo previews: ?view=library / ?detail=dune / ?play=dune&ep=3
    try {
      var qp = new URLSearchParams(location.search);
      if (qp.get('play')) {
        openPlayer(qp.get('play'), parseInt(qp.get('ep') || '0', 10));
        if (qp.get('pop') === 'skip') { var scBtn = $('#skipCfg'); if (scBtn) scBtn.click(); }
        if (qp.get('pop') === 'dm') { var dmBtn2 = $('#dmCfg'); if (dmBtn2) dmBtn2.click(); }
      }
      else if (qp.get('detail')) showDetail(qp.get('detail'));
      else if (qp.get('view')) showView(qp.get('view'));
    } catch (err) {}
  }

  init();
})();