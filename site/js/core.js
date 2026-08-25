/* ============================================================
   core.js — SANJAYA chrome
   Nav / footer / cursor / scroll progress / reveals / page-wipe
   navigation / per-page video background / per-page ambient /
   live-engine detection (falls back to replay mode) / sound
   toggle / cookie bar / back-to-top.
   ============================================================ */
(function () {
  "use strict";
  const SJ = window.SJ_DATA || {};
  const GRAPH = window.SJ_GRAPH || null;

  const PAGES = [
    ["index.html", "00_home"],
    ["modules.html", "01_modules"],
    ["m01.html", "02_m01"],
    ["m02.html", "03_m02"],
    ["m03.html", "04_m03"],
    ["m04.html", "05_m04"],
    ["m05.html", "06_m05"],
    ["cases.html", "07_cases"],
    ["map.html", "08_map"],
    ["insights.html", "09_insights"],
    ["console.html", "10_console"],
    ["faq.html", "11_faq"],
    ["team.html", "12_team"],
    ["terms.html", "13_terms"],
  ];
  const here = (document.body.getAttribute("data-page") || "index").replace(".html", "") + ".html";

  /* ---------------- live engine ---------------- */
  const live = { on: false, info: null };
  window.SJ_LIVE = live;
  async function detectLive() {
    try {
      const ctl = new AbortController();
      const to = setTimeout(() => ctl.abort(), 1500);
      const r = await fetch("/api/health", { signal: ctl.signal });
      clearTimeout(to);
      if (r.ok) {
        live.on = true;
        const s = await fetch("/api/status").then((x) => x.json()).catch(() => null);
        live.info = s;
        paintLive();
      }
    } catch (e) { /* replay mode */ }
  }
  function paintLive() {
    document.querySelectorAll("[data-live-pill]").forEach((el) => {
      el.classList.add("on");
      const d = live.info || {};
      el.innerHTML = `<span class="dot"></span>LIVE · ${d.nodes_online || "—"}/${d.nodes_total || "—"} NODES`;
    });
  }

  /* ---------------- nav ---------------- */
  function buildNav() {
    const nav = document.createElement("header");
    nav.className = "sj-nav";
    nav.innerHTML = `
      <div class="inner">
        <a class="wordmark" href="index.html">SAN<b>▮</b>YA<span class="tail">Jaipur · ${SJ.meta?.version || "v10"}</span></a>
        <nav aria-label="Primary">
          ${PAGES.map(([h, l]) =>
            `<a href="${h}" data-nav="${h}" class="${h === here ? "active" : ""}">${l}</a>`).join("")}
        </nav>
        <div class="nav-right">
          <span class="live-pill" data-live-pill><span class="dot"></span>REPLAY</span>
          <button class="btn btn-ghost btn-sm" id="sound-toggle" title="Toggle sound">Sound off</button>
        </div>
      </div>`;
    document.body.prepend(nav);

    const onScroll = () => nav.classList.toggle("scrolled", window.scrollY > 14);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });

    // sound toggle
    const btn = nav.querySelector("#sound-toggle");
    const paint = () => {
      btn.textContent = window.fx.enabled ? "Sound on" : "Sound off";
    };
    btn.addEventListener("click", () => {
      window.fx.setEnabled(!window.fx.enabled);
      if (window.fx.enabled) {
        window.fx.play("chime");
        const amb = document.body.getAttribute("data-ambient") || "core";
        window.fx.startAmbient(amb);
      }
      paint();
    });
    paint();
  }

  /* ---------------- footer ---------------- */
  function buildFooter() {
    const f = document.createElement("footer");
    f.className = "sj-footer";
    const srcCount = (SJ.sources || []).length;
    f.innerHTML = `
      <div class="inner">
        <div>
          <a class="wordmark" href="index.html" style="margin-bottom:14px">SAN<b>▮</b>YA</a>
          <p style="color:var(--txt-3);font-size:13.5px;max-width:44ch;margin-top:10px">
            An edge-native, agentic nervous system for Indian city roads.
            142 solar + LoRa nodes, Jaipur pilot. Every number on this site
            carries a citation (${srcCount} sources, verified 25 Aug 2026).
          </p>
          <p class="fine" style="margin-top:16px">SMART INDIA HACKATHON 2025 · TEAM SANJAYA<br>
          EDGE-AI · DECENTRALIZED · EMERGENCY GREEN CORRIDORS</p>
        </div>
        <div>
          <h4>Modules</h4>
          ${SJ.modules.map((m) => `<a href="${m.href}">${m.num} · ${m.name}</a>`).join("")}
        </div>
        <div>
          <h4>System</h4>
          <a href="cases.html">Case file</a>
          <a href="map.html">Deployment map</a>
          <a href="deployment.html">Deployment plan</a>
          <a href="insights.html">Data & insights</a>
          <a href="console.html">Control room</a>
        </div>
        <div>
          <h4>Project</h4>
          <a href="faq.html">FAQ</a>
          <a href="team.html">Team</a>
          <a href="docs/loophole-ledger.html">Loophole ledger</a>
          <a href="terms.html">Terms & privacy</a>
          <a href="docs-link" data-doc>Architecture docs</a>
        </div>
      </div>`;
    document.body.appendChild(f);
    const dl = f.querySelector("[data-doc]");
    dl.addEventListener("click", (e) => {
      e.preventDefault();
      window.open("docs/architecture.html", "_blank");
    });
  }

  /* ---------------- video background ---------------- */
  function buildVideoBg() {
    const src = document.body.getAttribute("data-video") || "assets/video/hero.mp4";
    const wrap = document.createElement("div");
    wrap.className = "video-bg";
    wrap.setAttribute("aria-hidden", "true");
    wrap.innerHTML = `
      <video autoplay muted loop playsinline preload="auto" src="${src}"></video>
      <div class="veil"></div>`;
    document.body.prepend(wrap);
    const v = wrap.querySelector("video");
    const fade = (el, to, ms) => {
      const from = parseFloat(el.style.opacity || "0");
      const t0 = performance.now();
      const step = (now) => {
        const p = Math.min(1, (now - t0) / ms);
        el.style.opacity = String(from + (to - from) * p);
        if (p < 1) requestAnimationFrame(step);
      };
      requestAnimationFrame(step);
    };
    const play = () => { v.play().catch(() => {}); fade(v, 0.85, 900); };
    v.addEventListener("loadeddata", () => { v.style.opacity = "0"; play(); }, { once: true });
    if (v.readyState >= 2) play();
    v.addEventListener("error", () => { /* canvas field still covers */ });
  }

  /* ---------------- generative field ---------------- */
  function buildField() {
    const c = document.createElement("canvas");
    c.className = "field-canvas";
    c.setAttribute("aria-hidden", "true");
    document.body.appendChild(c);
    const ctx = c.getContext("2d");
    let w, h, raf;
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const P = Array.from({ length: 70 }, () => ({
      x: Math.random(), y: Math.random(),
      r: 0.5 + Math.random() * 1.6,
      vx: (Math.random() - 0.5) * 0.00012,
      vy: -0.00006 - Math.random() * 0.00018,
      tw: Math.random() * Math.PI * 2,
    }));
    const resize = () => { w = c.width = innerWidth; h = c.height = innerHeight; };
    resize();
    addEventListener("resize", resize);
    const draw = (t) => {
      ctx.clearRect(0, 0, w, h);
      // aurora band
      const g = ctx.createLinearGradient(0, 0, w, h);
      g.addColorStop(0, "rgba(235,0,40,0.045)");
      g.addColorStop(0.45, "rgba(123,31,162,0.035)");
      g.addColorStop(0.75, "rgba(0,229,255,0.035)");
      g.addColorStop(1, "rgba(235,0,40,0.05)");
      ctx.fillStyle = g;
      ctx.fillRect(0, 0, w, h);
      for (const p of P) {
        p.x += p.vx; p.y += p.vy; p.tw += 0.02;
        if (p.y < -0.02) { p.y = 1.02; p.x = Math.random(); }
        if (p.x < -0.02) p.x = 1.02;
        if (p.x > 1.02) p.x = -0.02;
        const a = 0.2 + 0.35 * Math.abs(Math.sin(p.tw));
        ctx.beginPath();
        ctx.arc(p.x * w, p.y * h, p.r, 0, Math.PI * 2);
        ctx.fillStyle = `rgba(255,255,255,${a})`;
        ctx.fill();
      }
      // slow light streak
      const sx = ((t * 0.018) % (w + 400)) - 200;
      const sg = ctx.createLinearGradient(sx - 140, 0, sx + 140, 0);
      sg.addColorStop(0, "rgba(255,255,255,0)");
      sg.addColorStop(0.5, "rgba(255,255,255,0.09)");
      sg.addColorStop(1, "rgba(255,255,255,0)");
      ctx.fillStyle = sg;
      ctx.fillRect(sx - 140, h * 0.42, 280, 1.2);
      if (!reduced) raf = requestAnimationFrame(draw);
    };
    if (!reduced) raf = requestAnimationFrame(draw); else draw(0);
  }

  /* ---------------- mist / blobs / streaks ---------------- */
  function buildMist() {
    const m = document.createElement("div");
    m.className = "mist-field";
    m.setAttribute("aria-hidden", "true");
    const puffs = [
      [480, "-6%", "-8%", 0, 19], [620, "14%", "58%", 4, 23],
      [400, "58%", "-10%", 8, 21, true], [680, "66%", "58%", 12, 25],
      [360, "30%", "34%", 16, 18, true],
    ];
    puffs.forEach(([s, t, l, d, dur, soft]) => {
      const s1 = document.createElement("span");
      s1.className = "mist-puff" + (soft ? " soft" : "");
      s1.style.cssText = `width:${s}px;height:${s}px;top:${t};left:${l};animation-delay:${d}s;animation-duration:${dur}s`;
      m.appendChild(s1);
    });
    const blob = document.createElement("div");
    blob.className = "liquid-field";
    blob.style.cssText = "position:fixed;inset:0;z-index:0;overflow:hidden;pointer-events:none";
    blob.setAttribute("aria-hidden", "true");
    const b1 = document.createElement("span");
    b1.className = "ink-blob";
    b1.style.cssText = "width:46vw;height:46vw;top:-16%;left:-10%";
    const b2 = document.createElement("span");
    b2.className = "ink-blob";
    b2.style.cssText = "width:58vw;height:58vw;top:36%;left:58%;animation-delay:-12s";
    const st1 = document.createElement("span");
    st1.className = "light-streak"; st1.style.top = "24%";
    const st2 = document.createElement("span");
    st2.className = "light-streak"; st2.style.cssText = "top:66%;animation-delay:5s";
    blob.append(b1, b2, st1, st2);
    document.body.append(m, blob);
  }

  /* ---------------- grain + cursor + progress + btt ---------------- */
  function buildOverlays() {
    const grain = document.createElement("div");
    grain.className = "grain";
    grain.setAttribute("aria-hidden", "true");
    document.body.appendChild(grain);

    const prog = document.createElement("div");
    prog.className = "scroll-progress";
    prog.innerHTML = "<i></i>";
    document.body.appendChild(prog);
    const bar = prog.querySelector("i");
    const onScroll = () => {
      const h = document.documentElement;
      const p = h.scrollHeight > h.clientHeight ? (h.scrollTop / (h.scrollHeight - h.clientHeight)) * 100 : 0;
      bar.style.width = p + "%";
    };
    onScroll();
    addEventListener("scroll", onScroll, { passive: true });

    const btt = document.createElement("button");
    btt.className = "btt";
    btt.textContent = "↑";
    btt.setAttribute("aria-label", "Back to top");
    btt.addEventListener("click", () => { window.fx.play("whoosh"); scrollTo({ top: 0, behavior: "smooth" }); });
    document.body.appendChild(btt);
    const onScroll2 = () => btt.classList.toggle("show", scrollY > 700);
    addEventListener("scroll", onScroll2, { passive: true });

    // custom cursor (fine pointers only)
    if (matchMedia("(pointer:fine)").matches) {
      const cur = document.createElement("div");
      cur.className = "sj-cursor";
      cur.innerHTML = '<span class="dot"></span><span class="ring"></span>';
      document.body.appendChild(cur);
      let x = 0, y = 0, rx = 0, ry = 0, raf = 0;
      addEventListener("pointermove", (e) => { x = e.clientX; y = e.clientY; }, { passive: true });
      const loop = () => {
        rx += (x - rx) * 0.18; ry += (y - ry) * 0.18;
        cur.style.transform = `translate(${x}px,${y}px)`;
        cur.querySelector(".ring").style.transform = `translate(${rx - x}px,${ry - y}px) translate(-50%,-50%)`;
        raf = requestAnimationFrame(loop);
      };
      loop();
      document.addEventListener("pointerover", (e) => {
        cur.classList.toggle("hov", !!e.target.closest("a,button,summary,input,select,textarea,[data-tilt]"));
      });
    }
  }

  /* ---------------- reveals ---------------- */
  function buildReveals() {
    const io = new IntersectionObserver((es) => {
      es.forEach((e) => { if (e.isIntersecting) { e.target.classList.add("is-in"); io.unobserve(e.target); } });
    }, { threshold: 0.12 });
    document.querySelectorAll(".reveal-up").forEach((el) => io.observe(el));

    const io2 = new IntersectionObserver((es) => {
      es.forEach((e) => {
        if (e.isIntersecting) {
          e.target.classList.add("is-visible");
          if (window.fx && window.fx.enabled) window.fx.play("swipe");
          io2.unobserve(e.target);
        }
      });
    }, { threshold: 0.15 });
    document.querySelectorAll(".section-reveal").forEach((el) => io2.observe(el));
  }

  /* ---------------- page-wipe navigation ---------------- */
  function buildPageWipe() {
    const wipe = document.createElement("div");
    wipe.className = "page-wipe";
    wipe.innerHTML = '<div class="page-wipe-panel"></div>';
    document.body.appendChild(wipe);
    let busy = false;
    document.addEventListener("click", (e) => {
      const a = e.target.closest("a[href]");
      if (!a || e.ctrlKey || e.metaKey || a.target === "_blank") return;
      const href = a.getAttribute("href");
      if (!href || href.startsWith("#") || href.startsWith("http") || href.startsWith("mailto")) return;
      e.preventDefault();
      if (busy) return;
      busy = true;
      window.fx.play("warp");
      wipe.classList.add("go");
      setTimeout(() => { location.href = href; }, 430);
      setTimeout(() => { busy = false; wipe.classList.remove("go"); }, 700);
    });
  }

  /* ---------------- click ripple + hover sfx ---------------- */
  function buildSfx() {
    let last = 0;
    document.addEventListener("pointerover", (e) => {
      const t = e.target;
      if (!t.closest || !t.closest("button, a.btn, .btn, .nav-arrow")) return;
      const now = Date.now();
      if (now - last < 70) return;
      last = now;
      window.fx.play("hover");
    });
    let lc = 0;
    document.addEventListener("click", (e) => {
      const t = e.target;
      if (!t.closest || !t.closest("button, a.btn, .btn")) return;
      const now = Date.now();
      if (now - lc < 130) return;
      lc = now;
      window.fx.play("whoosh");
      const el = t.closest("button, a.btn, .btn");
      const r = el.getBoundingClientRect();
      const ri = document.createElement("span");
      ri.className = "click-ripple";
      ri.style.left = (e.clientX - r.left) + "px";
      ri.style.top = (e.clientY - r.top) + "px";
      el.style.position = el.style.position || "relative";
      el.style.overflow = "hidden";
      el.appendChild(ri);
      setTimeout(() => ri.remove(), 650);
    });
  }

  /* ---------------- tilt (3D) ---------------- */
  function buildTilt() {
    if (!matchMedia("(pointer:fine)").matches) return;
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    document.addEventListener("pointermove", (e) => {
      const el = e.target.closest("[data-tilt]");
      if (!el) return;
      const r = el.getBoundingClientRect();
      const px = (e.clientX - r.left) / r.width - 0.5;
      const py = (e.clientY - r.top) / r.height - 0.5;
      el.style.transform = `perspective(900px) rotateX(${(-py * 7).toFixed(2)}deg) rotateY(${(px * 7).toFixed(2)}deg)`;
    });
    document.addEventListener("pointerout", (e) => {
      const el = e.target.closest ? e.target.closest("[data-tilt]") : null;
      if (el) el.style.transform = "";
    });
  }

  /* ---------------- cookie bar ---------------- */
  function buildCookie() {
    if (localStorage.getItem("sj-cookie")) return;
    const bar = document.createElement("div");
    bar.className = "cookie-bar";
    bar.innerHTML = `
      <p>This site stores one local preference (sound on/off) and your team-bio edits in your browser. Nothing leaves the machine. No trackers.</p>
      <button class="btn btn-primary btn-sm" style="width:100%">Got it</button>`;
    document.body.appendChild(bar);
    requestAnimationFrame(() => bar.classList.add("show"));
    bar.querySelector("button").addEventListener("click", () => {
      localStorage.setItem("sj-cookie", "1");
      window.fx.play("success");
      bar.remove();
    });
  }

  /* ---------------- boot ---------------- */
  buildNav();
  buildFooter();
  buildVideoBg();
  buildField();
  buildMist();
  buildOverlays();
  buildReveals();
  buildPageWipe();
  buildSfx();
  buildTilt();
  buildCookie();
  detectLive();
  if (window.fx.enabled) {
    window.fx.startAmbient(document.body.getAttribute("data-ambient") || "core");
  }
})();
