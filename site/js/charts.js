/* ============================================================
   charts.js — hand-rolled SVG charts for the Insights page.
   No chart library. Every datum comes from window.SJ_DATA.
   ============================================================ */
(function () {
  "use strict";
  const D = () => window.SJ_DATA;

  const NS = "http://www.w3.org/2000/svg";
  function el(name, attrs, parent) {
    const n = document.createElementNS(NS, name);
    for (const k in attrs) n.setAttribute(k, attrs[k]);
    if (parent) parent.appendChild(n);
    return n;
  }
  function svgBox(w, h, parent) {
    const s = el("svg", { viewBox: `0 0 ${w} ${h}`, width: "100%", style: "display:block;overflow:visible" }, parent);
    return s;
  }
  const fmt = (n) => n.toLocaleString("en-IN");

  /* bar chart (vertical) */
  function bars(parent, data, opts = {}) {
    const W = 560, H = 300, P = { l: 64, r: 16, t: 26, b: 44 };
    const s = svgBox(W, H, parent);
    const max = Math.max(...data.map((d) => d.v)) * 1.15;
    const cw = (W - P.l - P.r) / data.length;
    data.forEach((d, i) => {
      const bh = (H - P.t - P.b) * (d.v / max);
      const x = P.l + i * cw + cw * 0.18;
      const y = H - P.b - bh;
      const r = el("rect", { x, y, width: cw * 0.64, height: bh, fill: d.hot ? "var(--red)" : "var(--steel)", rx: 2 }, s);
      const anim = document.createElementNS(NS, "animate");
      anim.setAttribute("attributeName", "height"); anim.setAttribute("from", "0"); anim.setAttribute("to", bh);
      anim.setAttribute("dur", "0.8s"); anim.setAttribute("fill", "freeze");
      anim.setAttribute("begin", `${i * 0.07}s`);
      r.appendChild(anim);
      el("text", { x: x + cw * 0.32, y: y - 8, "text-anchor": "middle", fill: d.hot ? "var(--red-soft)" : "var(--txt-2)", style: "font:600 12px 'JetBrains Mono',monospace" }, s).textContent = fmt(d.v);
      el("text", { x: x + cw * 0.32, y: H - P.b + 18, "text-anchor": "middle", fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = d.k;
    });
    el("line", { x1: P.l, y1: H - P.b, x2: W - P.r, y2: H - P.b, stroke: "var(--line)", "stroke-width": 1 }, s);
    if (opts.cap) el("text", { x: W - P.r, y: H - 6, "text-anchor": "end", fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = opts.cap;
  }

  /* horizontal ranking bars */
  function hbars(parent, data, opts = {}) {
    const W = 560, rowH = 40, H = data.length * rowH + 30;
    const s = svgBox(W, H, parent);
    const max = Math.max(...data.map((d) => d.v));
    data.forEach((d, i) => {
      const y = 14 + i * rowH;
      const bw = (W - 200) * (d.v / max);
      el("text", { x: 0, y: y + 14, fill: d.hot ? "var(--red-soft)" : "var(--txt-2)", style: "font:600 13px 'Archivo',sans-serif" }, s).textContent = d.k;
      el("rect", { x: 150, y: y + 2, width: W - 200, height: 16, fill: "rgba(255,255,255,0.04)", rx: 2 }, s);
      const r = el("rect", { x: 150, y: y + 2, width: 0, height: 16, fill: d.hot ? "var(--red)" : "var(--steel)", rx: 2 }, s);
      const a = document.createElementNS(NS, "animate");
      a.setAttribute("attributeName", "width"); a.setAttribute("from", "0"); a.setAttribute("to", bw);
      a.setAttribute("dur", "0.9s"); a.setAttribute("fill", "freeze"); a.setAttribute("begin", `${i * 0.08}s`);
      r.appendChild(a);
      el("text", { x: 150 + bw + 10, y: y + 14, fill: d.hot ? "var(--red-soft)" : "var(--txt-2)", style: "font:600 12px 'JetBrains Mono',monospace" }, s).textContent = fmt(d.v);
    });
    if (opts.cap) el("text", { x: 0, y: H - 8, fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = opts.cap;
  }

  /* donut */
  function donut(parent, data, total) {
    const W = 320, H = 300, cx = 130, cy = 150, R = 105, r = 68;
    const s = svgBox(W, H, parent);
    let a0 = -Math.PI / 2;
    const colors = ["#eb0028", "#7f8ea3", "#00e5ff", "#ffc247", "#34d399", "#b18cff"];
    data.forEach((d, i) => {
      const frac = d.v / total;
      const a1 = a0 + frac * Math.PI * 2;
      const large = a1 - a0 > Math.PI ? 1 : 0;
      const x0 = cx + R * Math.cos(a0), y0 = cy + R * Math.sin(a0);
      const x1 = cx + R * Math.cos(a1), y1 = cy + R * Math.sin(a1);
      const x2 = cx + r * Math.cos(a1), y2 = cy + r * Math.sin(a1);
      const x3 = cx + r * Math.cos(a0), y3 = cy + r * Math.sin(a0);
      el("path", {
        d: `M ${x0} ${y0} A ${R} ${R} 0 ${large} 1 ${x1} ${y1} L ${x2} ${y2} A ${r} ${r} 0 ${large} 0 ${x3} ${y3} Z`,
        fill: colors[i % colors.length], opacity: 0.88,
      }, s);
      a0 = a1;
      const lx = cx + (R + 22) * Math.cos((a0 - frac * Math.PI) ), ly = cy + (R + 22) * Math.sin((a0 - frac * Math.PI));
      el("text", { x: 250, y: 40 + i * 26, fill: "var(--txt-2)", style: "font:12px 'Archivo',sans-serif" }, s).textContent = `■ ${d.k}  ${Math.round(d.v / total * 100)}%`;
      s.lastChild.firstChild && null;
      s.lastChild.previousSibling; // noop
    });
    // legend swatches
    data.forEach((d, i) => {
      const t = s.querySelectorAll("text")[data.length + i];
      if (t) { const sw = el("tspan", {}, t); sw.textContent = ""; }
    });
    el("text", { x: cx, y: cy - 4, "text-anchor": "middle", fill: "#fff", style: "font:700 22px 'Archivo Expanded',sans-serif" }, s).textContent = fmt(total);
    el("text", { x: cx, y: cy + 16, "text-anchor": "middle", fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = "DEATHS 2023";
  }

  /* heat strip */
  function heat(parent, data, labels, W) {
    const H = 90, cw = (W - 40) / data.length;
    const s = svgBox(W, H, parent);
    const max = Math.max(...data.map((d) => d.v));
    data.forEach((d, i) => {
      const a = d.v / max;
      el("rect", { x: 20 + i * cw, y: 18, width: cw - 3, height: 40, rx: 2, fill: `rgba(235,0,40,${0.06 + a * 0.85})` }, s);
      if (labels && i % 3 === 0) el("text", { x: 20 + i * cw, y: 74, fill: "var(--txt-3)", style: "font:9px 'JetBrains Mono',monospace" }, s).textContent = labels[i];
    });
    el("text", { x: 20, y: 12, fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = "▢ low";
    el("text", { x: W - 20, y: 12, "text-anchor": "end", fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = "high ▣";
  }

  /* line chart (2 series) */
  function line2(parent, series, labels) {
    const W = 560, H = 280, P = { l: 64, r: 16, t: 20, b: 36 };
    const s = svgBox(W, H, parent);
    const all = series.flatMap((x) => x.d);
    const max = Math.max(...all) * 1.12;
    const X = (i) => P.l + (i / (labels.length - 1)) * (W - P.l - P.r);
    const Y = (v) => H - P.b - (v / max) * (H - P.t - P.b);
    for (let g = 0; g <= 4; g++) {
      const v = (max / 4) * g;
      el("line", { x1: P.l, y1: Y(v), x2: W - P.r, y2: Y(v), stroke: "var(--line)", "stroke-width": 0.6 }, s);
      el("text", { x: P.l - 8, y: Y(v) + 3, "text-anchor": "end", fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = Math.round(v / 100) / 10 + "k";
    }
    labels.forEach((l, i) => {
      el("text", { x: X(i), y: H - P.b + 16, "text-anchor": "middle", fill: "var(--txt-3)", style: "font:10px 'JetBrains Mono',monospace" }, s).textContent = l;
    });
    series.forEach((sr) => {
      let dpath = "";
      sr.d.forEach((v, i) => { dpath += (i ? " L " : "M ") + X(i) + " " + Y(v); });
      const p = el("path", { d: dpath, fill: "none", stroke: sr.c, "stroke-width": 2.2 }, s);
      const len = 1200;
      p.setAttribute("stroke-dasharray", len);
      p.setAttribute("stroke-dashoffset", len);
      const a = document.createElementNS(NS, "animate");
      a.setAttribute("attributeName", "stroke-dashoffset"); a.setAttribute("from", len); a.setAttribute("to", 0);
      a.setAttribute("dur", "1.4s"); a.setAttribute("fill", "freeze");
      p.appendChild(a);
      sr.d.forEach((v, i) => el("circle", { cx: X(i), cy: Y(v), r: 3, fill: sr.c }, s));
    });
  }

  window.SJ_Charts = { bars, hbars, donut, heat, line2 };
})();
