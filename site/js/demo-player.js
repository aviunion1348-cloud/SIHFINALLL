/* ============================================================
   demo-player.js — SANJAYA narrated demos (dual-path narration)

   Path A: pre-baked deep-male MP3 clips (assets/audio/demos/*)
           with hard audio-clock sync.
   Path B: in-browser TTS (speechSynthesis) with a deep male voice,
           subtitles driven by word-level onboundary events — so
           the text aligns to what is actually heard.

   Two acts per demo: ACT 0 "field record" (what went wrong) and
   ACT 1 "SANJAYA narrator" (how the system stops it).
   ============================================================ */
(function () {
  "use strict";
  const F = window.fx;

  /* ---------------- manifests ---------------- */
  const L = (t, src) => ({ t, src });
  const SJ_Demos = {
    m01: {
      title: "M01 · Green Corridor Cascade",
      subtitle: "Gaurav Tower underpass → SMS Hospital",
      scenes: "scene-m01",
      lines: [
        L("Fourteenth August, two thousand twenty-four. Eight forty-seven at night. A black SUV hydroplanes inside the Gaurav Tower underpass. Two people die on the spot."),
        L("Fuel leaks across both carriageways. The control room starts making phone calls. The first ambulance takes sixteen minutes to reach SMS Hospital."),
        L("Sixteen minutes. The World Health Organization says serious trauma should reach a hospital in under eight."),
        L("Now the same crash, with Sanjaya on the road. The moment the car hits the water sheet, three sensors agree within zero point seven seconds."),
        L("Vision, the induction loop under the road, and a bystander ping. Three independent sources. One decision: a green corridor, eight signals locked."),
        L("Cross traffic gets a three second yellow, not a minute of red. The trauma bay, the blood bank and the surgeon are paged before the ambulance even moves. Arrival: four minutes, twenty-one seconds."),
      ],
      // phase boundaries match the baked MP3 timeline (m01-01..06, 33.9 s total)
      phases: [0, 14.9],
    },
    m02: {
      title: "M02 · Self-Healing Edge Mesh",
      subtitle: "Sikar Road OFC cut → relay promotion",
      scenes: "scene-m02",
      lines: [
        L("Nineteenth July, two thousand twenty-three. Before sunrise, a JCB digging on Sikar Road severs the optical fibre that carries the cloud-connected signals."),
        L("Four intersections go dark. For two hours and twelve minutes, those junctions have no traffic control at all. A three car pileup sends four riders to Khatipura Hospital."),
        L("Sanjaya does not wait on a fibre line. Every node is solar powered, with twelve hours of battery, and every node talks to its neighbours over LoRa."),
        L("When a node stops sending its five second heartbeat, the healthiest neighbour promotes itself to relay in one point eight seconds."),
        L("The sector keeps signalling. The mesh rides out the cut, the storm, the blackout, for up to seventy two hours. Nobody sees a dark signal."),
      ],
      // phase boundaries match the baked MP3 timeline (m02-01..05, 21.1 s total)
      phases: [0, 5.3, 11.5, 16.9],
    },
    m03: {
      title: "M03 · Adaptive Intersection",
      subtitle: "Jagatpura approach · 06:05",
      scenes: "scene-m03",
      lines: [
        L("Second January, two thousand twenty-five. Just past six in the morning. A cow freezes in the fast lane of the Jagatpura approach, right in the headlight glare."),
        L("A container truck brakes hard. The motorcycle rider behind does not stop in time. He survived, but with permanent spinal injury."),
        L("Western traffic cameras are trained on cars and buses. They do not know a cow from a nilgai. Sanjaya's classifier is fine-tuned on fourteen thousand Jaipur frames: cow, camel cart, tractor trolley, auto, e-rickshaw, helmetless rider, standing water."),
        L("Sixty milliseconds per frame, on the device. The moment the cow is classified, the approach strobe lights up red three hundred metres away. The rider brakes in a straight line. No swerve."),
        L("And nothing is recorded. No video leaves the node. No facial recognition. No number plate tracking. Just a detection, and a light, and a life."),
      ],
      phases: [0, 10, 22, 36],
    },
    m04: {
      title: "M04 · Priority Auction",
      subtitle: "MG Hospital → SMS organ run · 03:40",
      scenes: "scene-m04",
      lines: [
        L("Eleventh November, two thousand twenty-four. Three forty in the morning. A heart, out of Mahatma Gandhi Hospital, is moving to SMS. The corridor was arranged the old way: by radio call."),
        L("At one signal, the corridor was missed. The ambulance struck a tractor. The organ arrived two minutes past its cold time. The recipient died the next day."),
        L("Sanjaya settles every intersection with an auction that closes every twenty milliseconds. Four tiers: routine, VIP, emergency, transplant."),
        L("Here is the part no phone call can change: the tier table is compiled into the firmware. A VIP convoy cannot outrank a transplant. Not today, not ever, unless the code itself is rewritten and re-signed."),
        L("The transplant wins every crossing in the run. Two minutes, forty seconds end to end. Cold time held."),
      ],
      phases: [0, 10, 22, 33],
    },
    m05: {
      title: "M05 · Consensus Triage",
      subtitle: "Bypass corridor · 22:15",
      scenes: "scene-m05",
      lines: [
        L("Twenty second November, two thousand twenty-four. Ten past ten at night. A two wheeler crosses the bypass on a red and is struck. In the old system, he waits eleven minutes for anyone to even confirm it."),
        L("Sanjaya asks three independent rings: the camera, the loop, and the nearest bystander. Three votes, zero false dispatch. If only two agree, nothing happens, and the system says why."),
        L("All three agree in under one second. The hospital choice is not a pin on a map: it is live bed availability, trauma load, and blood bank, balanced across four hospitals."),
        L("One agentic dispatch: the nearest unit, the corridor, the bed, the surgeon. Four minutes, twelve seconds from impact to doors. The false-dispatch rate is capped at one point eight percent, and the log can prove it."),
      ],
      phases: [0, 10, 24, 38],
    },
  };

  /* ---------------- TTS path (fallback) ---------------- */
  const TTS = {
    voices: [],
    ready: false,
    voice: null,
    init() {
      const pick = () => {
        const vs = speechSynthesis.getVoices();
        if (!vs.length) return;
        const deep = [
          /david/i, /george/i, /male.*en/i, /en.*male/i, /arjun/i, /rishi/i, /guy/i, /ryan/i, /daniel/i,
        ];
        this.voice =
          vs.find((v) => v.lang === "en-IN" && deep.some((r) => r.test(v.name))) ||
          vs.find((v) => deep.some((r) => r.test(v.name)) && /en/i.test(v.lang)) ||
          vs.find((v) => v.lang === "en-IN") ||
          vs.find((v) => /^en/i.test(v.lang)) ||
          vs[0] || null;
        this.voices = vs;
        this.ready = true;
      };
      pick();
      if (!this.ready && "onvoiceschanged" in speechSynthesis) {
        speechSynthesis.onvoiceschanged = pick;
        setTimeout(pick, 600);
      }
    },
    speak(text, onWord, onEnd) {
      return new Promise((resolve) => {
        const u = new SpeechSynthesisUtterance(text);
        if (this.voice) u.voice = this.voice;
        u.rate = 0.94;
        u.pitch = 0.65; // deeper, within supported range
        u.volume = 1;
        let started = false;
        u.onstart = () => { started = true; };
        u.onboundary = (e) => {
          if (e.name === "word" && onWord) onWord(e.charIndex, e.charLength);
        };
        const done = () => { if (onEnd) onEnd(); resolve(); };
        u.onend = done;
        u.onerror = done;
        // safety: if voices load late, still speak with default
        speechSynthesis.speak(u);
      });
    },
    cancel() { try { speechSynthesis.cancel(); } catch (e) {} },
    pause() { try { speechSynthesis.pause(); } catch (e) {} },
    resume() { try { speechSynthesis.resume(); } catch (e) {} },
    get supported() { return "speechSynthesis" in window; }
  };
  TTS.init();

  /* ---------------- scenes (canvas renderers) ---------------- */
  const Scenes = {
    "scene-m01": function (ctx, w, h, t, phase) {
      // MP3 timeline (measured): L1 0→6.1 crash · L2 6.1→11.1 fuel/16:00 · L3 11.1→14.9 WHO
      // L4 14.9→20.2 three rings · L5 20.2→26.4 corridor locks · L6 26.4→33.9 surgeon/4:21
      const act1 = phase >= 1;
      ctx.fillStyle = act1 ? "#0d0d16" : "#0a0a12";
      ctx.fillRect(0, 0, w, h);
      // underpass silhouette
      ctx.fillStyle = "#11111c";
      ctx.fillRect(0, h * 0.18, w, h * 0.14);
      ctx.fillStyle = "#0a0a12";
      ctx.fillRect(w * 0.3, h * 0.18, w * 0.4, h * 0.30);
      // road
      ctx.fillStyle = "#16161f";
      ctx.fillRect(0, h * 0.55, w, h * 0.24);
      ctx.strokeStyle = "rgba(255,255,255,0.25)";
      ctx.setLineDash([22, 20]); ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(0, h * 0.67); ctx.lineTo(w, h * 0.67); ctx.stroke();
      ctx.setLineDash([]);
      if (!act1) {
        // standing water sheet (whole act 0)
        const a = 0.25 + 0.15 * Math.sin(t * 2);
        ctx.fillStyle = `rgba(120,180,255,${a * 0.35})`;
        ctx.beginPath();
        ctx.ellipse(w * 0.5, h * 0.66, w * 0.22, h * 0.05, 0, 0, 7);
        ctx.fill();
        // the SUV
        ctx.save();
        ctx.translate(w * 0.5, h * 0.64);
        ctx.rotate(-0.18);
        ctx.fillStyle = "#2b2b3d";
        ctx.fillRect(-34, -12, 68, 24);
        ctx.fillStyle = "rgba(255,120,60,0.8)";
        ctx.fillRect(-10, -8, 20, 6);
        ctx.restore();
        if (t > 0.7 && t < 6.1) {
          const a2 = Math.max(0, 1 - t / 6.1);
          ctx.strokeStyle = `rgba(255,59,85,${0.4 + a2 * 0.5})`;
          ctx.lineWidth = 3;
          ctx.beginPath(); ctx.arc(w * 0.5, h * 0.64, 24 + t * 10, 0, 7); ctx.stroke();
          ctx.fillStyle = "rgba(255,59,85,0.9)";
          ctx.font = "bold 12px 'JetBrains Mono', monospace";
          ctx.fillText("HARD IMPACT · 2 DEAD", w * 0.5 - 58, h * 0.64 - 28);
        }
        if (t >= 6.1) {
          // fuel leak + phone-call chaos
          ctx.fillStyle = "rgba(170,130,60,0.30)";
          ctx.beginPath();
          ctx.ellipse(w * 0.5, h * 0.71, w * 0.3, h * 0.028, 0, 0, 7);
          ctx.fill();
        }
        // HUD per line
        ctx.font = "bold 13px 'JetBrains Mono', monospace";
        if (t < 6.1) {
          ctx.fillStyle = "rgba(160,165,180,0.85)";
          ctx.fillText("FIELD RECORD · GOURAV TOWER UNDERPASS · 20:47", w * 0.06, h * 0.12);
        } else if (t < 11.1) {
          ctx.fillStyle = "rgba(255,194,71,0.9)";
          ctx.fillText("FIRST AMBULANCE ARRIVES AT 16:00 — BY PHONE CALL", w * 0.06, h * 0.12);
        } else {
          ctx.fillStyle = "rgba(255,59,85,0.95)";
          ctx.fillText("WHO GOLDEN TARGET: 8 MIN · MISSED", w * 0.06, h * 0.12);
        }
      } else {
        // act 1 — corridor. Locks begin at 15.3 (L4), ambulance rolls at 20.2 (L5)
        for (let i = 0; i < 8; i++) {
          const x = w * 0.06 + i * w * 0.115;
          const locked = t > 15.3 + i * 0.35;
          const c = locked ? "#34d399" : "#ff3b55";
          ctx.fillStyle = "rgba(0,0,0,0.55)";
          ctx.beginPath(); ctx.arc(x, h * 0.47, 8, 0, 7); ctx.fill();
          ctx.fillStyle = c;
          ctx.shadowColor = c; ctx.shadowBlur = 12;
          ctx.beginPath(); ctx.arc(x, h * 0.47, 4, 0, 7); ctx.fill();
          ctx.shadowBlur = 0;
        }
        const ap = Math.min(1, Math.max(0, (t - 20.2) / 8));
        const ax = w * 0.04 + ap * w * 0.92;
        ctx.fillStyle = "#e8f4ff";
        ctx.shadowColor = "#00e5ff"; ctx.shadowBlur = 16;
        ctx.fillRect(ax - 26, h * 0.65 - 10, 52, 20);
        ctx.shadowBlur = 0;
        ctx.fillStyle = "#ff2d55";
        ctx.fillRect(ax - 26, h * 0.65 - 10, 10, 20);
        ctx.font = "10px 'JetBrains Mono', monospace";
        ctx.fillStyle = "rgba(255,255,255,0.85)";
        ctx.fillText("EMS-01", ax - 13, h * 0.65 + 3);
        // HUD per line
        const lockedCount = Math.min(8, Math.max(0, Math.floor((t - 15.3) / 0.35)));
        ctx.font = "bold 13px 'JetBrains Mono', monospace";
        if (t < 20.2) {
          ctx.fillStyle = "rgba(0,229,255,0.9)";
          ctx.fillText("SANJAYA · 3 RINGS AGREE IN 0.7 s", w * 0.06, h * 0.12);
          if (lockedCount > 0) { ctx.fillStyle = "rgba(52,211,153,0.9)"; ctx.fillText(`CORRIDOR LOCKING · ${lockedCount}/8`, w * 0.06, h * 0.12 + 20); }
        } else if (t < 26.4) {
          ctx.fillStyle = "rgba(52,211,153,0.95)";
          ctx.fillText("CORRIDOR LOCKED · 8/8 · CROSS-TRAFFIC 3 s YELLOW", w * 0.06, h * 0.12);
        } else {
          ctx.fillStyle = "rgba(52,211,153,0.95)";
          ctx.fillText("SURGEON + BLOOD BANK PAGED · TRAUMA ETA 4:21", w * 0.06, h * 0.12);
          ctx.fillStyle = "rgba(0,229,255,0.9)";
          const eta = Math.max(4.35, 16 - ap * 11.65);
          ctx.fillText(`MODEL: 16:00 → ${Math.floor(eta)}:${String(Math.round((eta % 1) * 60)).padStart(2, "0")}`, w * 0.06, h * 0.12 + 20);
        }
      }
    },
    "scene-m02": function (ctx, w, h, t, phase) {
      // MP3 timeline (measured): L1 0→5.3 JCB cuts OFC · L2 5.3→11.5 dark + pileup
      // L3 11.5→16.9 solar+LoRa design · L4 16.9→21.1 relay promoted 1.8 s
      ctx.fillStyle = "#0a0a12";
      ctx.fillRect(0, 0, w, h);
      const N = 48;
      const nodes = [];
      for (let i = 0; i < N; i++) nodes.push({ x: (i % 8 + 0.5) / 8, y: (Math.floor(i / 8) + 0.5) / 6, i });
      const dead = 21, relay = 25;
      const cut = phase >= 1;       // t >= 5.3
      const relayOn = phase >= 3;   // t >= 16.9
      // OFC line across the top — intact until 5.3 s, severed after
      const ofcY = h * 0.09;
      ctx.strokeStyle = "rgba(127,142,163,0.5)";
      ctx.lineWidth = 2;
      ctx.beginPath(); ctx.moveTo(w * 0.08, ofcY);
      if (cut) {
        ctx.lineTo(w * 0.42, ofcY);
        ctx.moveTo(w * 0.58, ofcY);
        ctx.lineTo(w * 0.92, ofcY);
      } else {
        ctx.lineTo(w * 0.92, ofcY);
      }
      ctx.stroke();
      if (cut) {
        const a = 0.5 + 0.5 * Math.sin(t * 8);
        ctx.strokeStyle = `rgba(255,59,85,${a})`;
        ctx.lineWidth = 2.5;
        const x0 = w * 0.5;
        ctx.beginPath(); ctx.moveTo(x0 - 10, ofcY - 8); ctx.lineTo(x0 + 10, ofcY + 8); ctx.stroke();
        if (phase < 3) {
          ctx.font = "bold 11px 'JetBrains Mono', monospace";
          ctx.fillStyle = "#ff3b55";
          ctx.fillText("OFC SEVERED", x0 + 16, ofcY + 4);
        }
      }
      ctx.strokeStyle = "rgba(0,229,255,0.12)";
      ctx.lineWidth = 1;
      nodes.forEach((n, i) => {
        nodes.forEach((m, j) => {
          if (j <= i) return;
          if (Math.hypot(n.x - m.x, n.y - m.y) < 0.16) {
            ctx.beginPath(); ctx.moveTo(n.x * w, n.y * h); ctx.lineTo(m.x * w, m.y * h); ctx.stroke();
          }
        });
      });
      nodes.forEach((n) => {
        const isDeadNow = cut && !relayOn && n.i === dead;
        const isR = relayOn && n.i === relay;
        const beat = 0.5 + 0.5 * Math.sin(t * 2.4 + n.i);
        const dimmed = cut && !relayOn;
        ctx.beginPath();
        ctx.arc(n.x * w, n.y * h, isR ? 9 : 5.5, 0, 7);
        ctx.fillStyle = isDeadNow ? "rgba(255,59,85,0.15)" : isR ? "#34d399" : `rgba(0,229,255,${dimmed ? 0.12 + beat * 0.2 : 0.25 + beat * 0.5})`;
        if (isR) { ctx.shadowColor = "#34d399"; ctx.shadowBlur = 18; }
        ctx.fill(); ctx.shadowBlur = 0;
        if (isDeadNow) {
          const x = n.x * w, y = n.y * h;
          ctx.strokeStyle = "#ff3b55"; ctx.lineWidth = 2;
          ctx.beginPath(); ctx.moveTo(x - 8, y - 8); ctx.lineTo(x + 8, y + 8); ctx.moveTo(x + 8, y - 8); ctx.lineTo(x - 8, y + 8); ctx.stroke();
        }
        if (isR) {
          const p = Math.min(1, (t - 16.9) / 1.2);
          ctx.strokeStyle = `rgba(52,211,153,${0.7 * (1 - p)})`;
          ctx.lineWidth = 2;
          ctx.beginPath(); ctx.arc(n.x * w, n.y * h, 10 + p * 30, 0, 7); ctx.stroke();
        }
      });
      // HUD keyed to line starts
      ctx.font = "bold 13px 'JetBrains Mono', monospace";
      if (t < 5.3) {
        ctx.fillStyle = "rgba(160,165,180,0.85)";
        ctx.fillText("FIELD RECORD · SIKAR ROAD · JCB AT WORK 05:30", w * 0.06, h * 0.12);
      } else if (t < 11.5) {
        ctx.fillStyle = "rgba(255,59,85,0.95)";
        ctx.fillText("4 INTERSECTIONS DARK · 2 h 12 m LATER: 3-CAR PILEUP", w * 0.06, h * 0.12);
      } else if (t < 16.9) {
        ctx.fillStyle = "rgba(0,229,255,0.9)";
        ctx.fillText("SANJAYA · 15 W SOLAR + 12 h LiFePO4 · SIGNED LoRa HEARTBEATS", w * 0.06, h * 0.12);
      } else {
        ctx.fillStyle = "rgba(52,211,153,0.95)";
        ctx.fillText("RELAY PROMOTED IN 1.8 s · SECTOR NOMINAL · 72 h OFFLINE", w * 0.06, h * 0.12);
        const n = nodes.find((x) => x.i === relay);
        ctx.font = "bold 12px 'JetBrains Mono', monospace";
        ctx.fillText("RELAY", n.x * w - 18, n.y * h - 16);
      }
    },
    "scene-m03": function (ctx, w, h, t, phase) {
      ctx.fillStyle = "#0b0b13";
      ctx.fillRect(0, 0, w, h);
      // dawn gradient
      const g = ctx.createLinearGradient(0, 0, 0, h * 0.5);
      g.addColorStop(0, "rgba(255,150,80,0.16)");
      g.addColorStop(1, "rgba(0,0,0,0)");
      ctx.fillStyle = g; ctx.fillRect(0, 0, w, h * 0.5);
      ctx.fillStyle = "#16161f";
      ctx.fillRect(0, h * 0.55, w, h * 0.26);
      ctx.strokeStyle = "rgba(255,255,255,0.25)";
      ctx.setLineDash([22, 20]); ctx.lineWidth = 2.5;
      ctx.beginPath(); ctx.moveTo(0, h * 0.68); ctx.lineTo(w, h * 0.68); ctx.stroke();
      ctx.setLineDash([]);
      // headlight glare
      const gx = w * 0.88;
      const rg = ctx.createRadialGradient(gx, h * 0.58, 10, gx, h * 0.58, w * 0.3);
      rg.addColorStop(0, "rgba(255,240,200,0.35)");
      rg.addColorStop(1, "rgba(0,0,0,0)");
      ctx.fillStyle = rg; ctx.fillRect(0, 0, w, h);
      // truck
      const tx = phase < 2 ? w * 0.86 - t * 14 : w * 0.5;
      ctx.fillStyle = "#7f8ea3";
      ctx.fillRect(tx, h * 0.56, 84, 30);
      // cow
      const cw = phase < 2 ? { x: w * 0.46, y: h * 0.63 } : { x: w * 0.30, y: h * 0.63 };
      ctx.font = "30px serif";
      ctx.fillText("🐄", cw.x, cw.y);
      // detection box (act1)
      if (phase >= 2) {
        const p = Math.min(1, (t - 10) / 1.2);
        ctx.strokeStyle = `rgba(0,229,255,${0.5 + 0.5 * Math.sin(t * 5)})`;
        ctx.lineWidth = 2;
        ctx.strokeRect(cw.x - 26, cw.y - 34, 52, 46);
        ctx.font = "11px 'JetBrains Mono', monospace";
        ctx.fillStyle = "#00e5ff";
        ctx.fillText(`cow ${0.97.toFixed(2)} · 60ms · on-device`, cw.x - 26, cw.y - 40);
        // rider braking
        const rx = phase >= 2 ? w * 0.62 - Math.min(1, (t - 11) / 3) * w * 0.06 : w * 0.72;
        ctx.font = "20px serif";
        ctx.fillText("🏍️", rx, h * 0.66);
        if (p < 1) {
          ctx.strokeStyle = "rgba(255,59,85,0.6)";
          ctx.beginPath(); ctx.moveTo(rx + 18, h * 0.66); ctx.lineTo(rx + 40, h * 0.66); ctx.stroke();
        }
      } else {
        const rx = w * 0.72 - t * 10;
        ctx.font = "20px serif";
        ctx.fillText("🏍️", rx, h * 0.66);
        if (t > 4) {
          ctx.font = "bold 12px 'JetBrains Mono', monospace";
          ctx.fillStyle = "#ff3b55";
          ctx.fillText("RIDER DOWN · PERMANENT SPINAL INJURY", w * 0.06, h * 0.86);
        }
      }
      // strobe (act 1)
      if (phase >= 2) {
        const pulse = 0.5 + 0.5 * Math.sin(t * 10);
        for (let i = 0; i < 5; i++) {
          ctx.fillStyle = `rgba(255,59,85,${0.35 + pulse * 0.65})`;
          ctx.shadowColor = "#ff3b55"; ctx.shadowBlur = 12 * pulse;
          ctx.beginPath(); ctx.arc(w * 0.04 + i * 22, h * 0.52, 5, 0, 7); ctx.fill();
          ctx.shadowBlur = 0;
        }
        ctx.font = "10px 'JetBrains Mono', monospace";
        ctx.fillStyle = "rgba(255,107,129,0.9)";
        ctx.fillText("APPROACH STROBE · 300 m", w * 0.04, h * 0.47);
      }
    },
    "scene-m04": function (ctx, w, h, t, phase) {
      ctx.fillStyle = "#0a0a12";
      ctx.fillRect(0, 0, w, h);
      // night street
      ctx.fillStyle = "#14141e";
      ctx.fillRect(0, h * 0.55, w, h * 0.22);
      // four lanes of demand
      const tiers = [
        { n: "T0 ROUTINE", c: "rgba(143,148,163,0.8)" },
        { n: "T1 VIP", c: "rgba(255,194,71,0.9)" },
        { n: "T2 EMS", c: "rgba(255,59,85,0.9)" },
        { n: "T3 TRANSPLANT", c: "#00e5ff" },
      ];
      tiers.forEach((tr, i) => {
        const y = h * 0.14 + i * h * 0.13;
        ctx.fillStyle = "rgba(255,255,255,0.04)";
        ctx.fillRect(w * 0.06, y, w * 0.88, h * 0.09);
        ctx.font = "11px 'JetBrains Mono', monospace";
        ctx.fillStyle = tr.c;
        ctx.fillText(tr.n, w * 0.09, y + h * 0.058);
        // bids appear
        const bids = phase < 2 ? 1 : i === 3 ? 1 : 2;
        for (let b = 0; b < bids; b++) {
          const bx = w * 0.35 + b * w * 0.14 + (phase >= 2 ? 0 : Math.sin(t + b) * 4);
          ctx.fillStyle = tr.c;
          ctx.fillRect(bx, y + h * 0.015, w * 0.1, h * 0.055);
        }
      });
      // decision (act 1)
      if (phase >= 2) {
        const p = Math.min(1, (t - 10) / 2);
        ctx.font = "bold 14px 'JetBrains Mono', monospace";
        ctx.fillStyle = "#00e5ff";
        ctx.shadowColor = "#00e5ff"; ctx.shadowBlur = 14;
        ctx.fillText("AUCTION SETTLED · T3 WINS · 20 ms", w * 0.09, h * 0.78);
        ctx.shadowBlur = 0;
        // ambulance moving
        const ax = w * 0.08 + p * w * 0.75;
        ctx.fillStyle = "#e8f4ff";
        ctx.shadowColor = "#00e5ff"; ctx.shadowBlur = 16;
        ctx.fillRect(ax, h * 0.57 - 9, 44, 18);
        ctx.shadowBlur = 0;
        ctx.fillStyle = "#00e5ff";
        ctx.font = "10px 'JetBrains Mono', monospace";
        ctx.fillText("HEART · COLD TIME 10:00 · HOLDING", ax - 10, h * 0.54);
      } else {
        ctx.font = "bold 12px 'JetBrains Mono', monospace";
        ctx.fillStyle = "rgba(255,59,85,0.9)";
        ctx.fillText(t > 4 ? "CORRIDOR MISSED AT 1 SIGNAL · TRUCK STRUCK" : "FIELD RECORD · 03:40", w * 0.09, h * 0.78);
      }
    },
    "scene-m05": function (ctx, w, h, t, phase) {
      ctx.fillStyle = "#0a0a12";
      ctx.fillRect(0, 0, w, h);
      // bypass road
      ctx.fillStyle = "#16161f";
      ctx.fillRect(0, h * 0.62, w, h * 0.2);
      // crash point
      const cx = w * 0.42, cy = h * 0.7;
      ctx.font = "26px serif";
      ctx.fillText("🏍️", cx - 14, cy);
      if (t < 8 || phase < 1) {
        const a = Math.max(0, 1 - t / 8);
        ctx.strokeStyle = `rgba(255,59,85,${a})`;
        ctx.lineWidth = 3;
        ctx.beginPath(); ctx.arc(cx, cy - 10, 16 + t * 18, 0, 7); ctx.stroke();
        ctx.font = "bold 12px 'JetBrains Mono', monospace";
        ctx.fillStyle = "rgba(255,59,85,0.9)";
        ctx.fillText("CONFIRMED? 11:00 WAIT IN OLD SYSTEM", w * 0.55, h * 0.3);
      }
      // three rings
      const rings = [
        { x: w * 0.18, n: "VISION", on: phase >= 1 ? t > 10.5 : false, c: "#00e5ff" },
        { x: w * 0.5, n: "LOOP", on: phase >= 1 ? t > 12 : false, c: "#34d399" },
        { x: w * 0.82, n: "HUMAN", on: phase >= 1 ? t > 13.5 : false, c: "#ffc247" },
      ];
      const allOn = rings.every((r) => r.on);
      rings.forEach((r) => {
        ctx.beginPath();
        ctx.arc(r.x, h * 0.34, 26, 0, 7);
        ctx.fillStyle = r.on ? r.c : "rgba(255,255,255,0.05)";
        ctx.shadowColor = r.on ? r.c : "transparent";
        ctx.shadowBlur = r.on ? 18 : 0;
        ctx.fill(); ctx.shadowBlur = 0;
        ctx.font = "10px 'JetBrains Mono', monospace";
        ctx.fillStyle = r.on ? "#0a0a12" : "rgba(255,255,255,0.4)";
        ctx.fillText(r.n, r.x - 14, h * 0.34 + 3);
      });
      ctx.strokeStyle = "rgba(255,255,255,0.15)";
      ctx.lineWidth = 1.5;
      ctx.beginPath(); ctx.moveTo(rings[0].x, h * 0.36); ctx.lineTo(cx, cy - 20); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(rings[1].x, h * 0.38); ctx.lineTo(cx, cy - 20); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(rings[2].x, h * 0.36); ctx.lineTo(cx, cy - 20); ctx.stroke();
      if (allOn) {
        ctx.font = "bold 13px 'JetBrains Mono', monospace";
        ctx.fillStyle = "#34d399";
        ctx.fillText("3/3 · JOINT ≥ 99.7% → DISPATCH", w * 0.3, h * 0.14);
        // four hospitals load bars
        const hsp = [["SMS", 0.42], ["MG", 0.31], ["KHP", 0.66], ["DHC", 0.58]];
        hsp.forEach((hh, i) => {
          const y = h * 0.14 + i * 16;
          ctx.fillStyle = "rgba(255,255,255,0.12)";
          ctx.fillRect(w * 0.62, y, w * 0.2, 8);
          ctx.fillStyle = hh[1] < 0.45 ? "#34d399" : hh[1] < 0.6 ? "#ffc247" : "#ff6b81";
          ctx.fillRect(w * 0.62, y, w * 0.2 * hh[1], 8);
          ctx.fillStyle = "rgba(255,255,255,0.6)";
          ctx.font = "9px 'JetBrains Mono', monospace";
          ctx.fillText(hh[0], w * 0.56, y + 8);
        });
        ctx.font = "10px 'JetBrains Mono', monospace";
        ctx.fillStyle = "#00e5ff";
        ctx.fillText("→ SMS TRAUMA · LOAD 42% · BLOOD OK", w * 0.55, h * 0.14 - 2);
      }
    },
  };

  /* ---------------- player ---------------- */
  let state = null;

  function fmt(s) {
    if (!isFinite(s)) s = 0;
    s = Math.max(0, s);
    const m = Math.floor(s / 60);
    const ss = Math.floor(s % 60);
    return `${m}:${String(ss).padStart(2, "0")}`;
  }

  function buildLineSchedule(demo, durations) {
    // returns [{start, end, line, phase}]
    const out = [];
    const total = demo.lines.length;
    // durations: [d0..dN] seconds per line (measured MP3 or estimate)
    let t = 0;
    const phaseSpans = [];
    const ph = demo.phases; // phase start times (MP3 mode)
    demo.lines.forEach((line, i) => {
      const d = (durations && durations[i]) || 5;
      out.push({ start: t, end: t + d, line, phase: i });
      t += d;
    });
    return { schedule: out, total: t };
  }

  function estimateDur(line) {
    // ~15 words per 5s ≈ 0.33s/word at the narrator's pace
    const words = line.t.split(/\s+/).length;
    return Math.min(12, Math.max(3.2, words * 0.335 + 0.4));
  }

  async function probeAudio(id) {
    // returns true if the first clip exists
    try {
      const r = await fetch(`assets/audio/demos/${id}-01.mp3`, { method: "HEAD" });
      if (!r.ok) return null;
      return true;
    } catch (e) { return null; }
  }

  function probeDuration(id, i) {
    // exact duration of clip i (seconds), or null
    return new Promise((resolve) => {
      const a = new Audio(`assets/audio/demos/${id}-${String(i + 1).padStart(2, "0")}.mp3`);
      a.preload = "metadata";
      const done = (v) => { a.src = ""; resolve(v); };
      const to = setTimeout(() => done(null), 4000);
      a.onloadedmetadata = () => { clearTimeout(to); done(a.duration); };
      a.onerror = () => { clearTimeout(to); done(null); };
    });
  }

  function getDurations(id) {
    const D = window.SJ_DemoDurs && window.SJ_DemoDurs[id];
    if (D) return D;
    return null;
  }

  async function openDemo(id) {
    const demo = SJ_Demos[id];
    if (!demo) return;
    F.play("open");

    // build overlay
    const ov = document.createElement("div");
    ov.className = "demo-ov";
    ov.innerHTML = `
      <div class="demo-head">
        <div>
          <div class="label-cap red">${demo.title}</div>
          <div style="font-size:12.5px;color:var(--txt-3);margin-top:4px">${demo.subtitle} · two-act replay · narrated</div>
        </div>
        <div class="demo-acts" id="d-acts">
          <span class="act">ACT 0 · FIELD RECORD</span>
          <span class="act">ACT 1 · SANJAYA</span>
        </div>
        <button class="demo-close" id="d-close" title="Close (Esc)">✕</button>
      </div>
      <div class="demo-stage">
        <canvas id="d-cv"></canvas>
        <div class="demo-sub"><div class="txt" id="d-sub">▸ press play</div></div>
      </div>
      <div class="demo-bar">
        <button class="btn btn-ghost btn-sm" id="d-play">▶</button>
        <button class="btn btn-ghost btn-sm" id="d-restart">↺</button>
        <div class="demo-scrub"><input type="range" id="d-scrub" min="0" max="1000" value="0"></div>
        <span class="demo-time" id="d-time">0:00 / 0:00</span>
        <button class="btn btn-ghost btn-sm" id="d-mute">SOUND ON</button>
      </div>`;
    document.body.appendChild(ov);
    document.body.style.overflow = "hidden";
    ov.style.display = "none";

    const cv = ov.querySelector("#d-cv");
    const ctx = cv.getContext("2d");
    const subEl = ov.querySelector("#d-sub");
    const actsEl = ov.querySelectorAll(".act");
    const scrub = ov.querySelector("#d-scrub");
    const timeEl = ov.querySelector("#d-time");
    const playBtn = ov.querySelector("#d-play");
    const muteBtn = ov.querySelector("#d-mute");

    // decide path
    let path = "mp3";
    let dur = getDurations(id);
    if (!dur) {
      const ok = await probeAudio(id);
      path = ok ? "mp3" : "tts";
    }
    if (path === "mp3" && !dur) {
      // measure every clip's real duration so the timeline is exact
      dur = await Promise.all(demo.lines.map((_, i) => probeDuration(state ? id : id, i)));
      if (dur.some((d) => !d)) { path = "tts"; dur = null; } // a missing clip → TTS for the whole demo
    }

    const schedule = buildLineSchedule(demo, dur);
    const actSplit = id === "m01" ? 3 : 3; // lines 0..2 = act 0, 3.. = act 1 (m01 has 6 lines, others 5 → lines 3+ are act 1; m01 lines 3..5)
    const actOf = (i) => (i < actSplit ? 0 : 1);

    // audio handles
    let audio = null, audioIdx = -1;
    let ttsPromise = null, ttsLine = -1, ttsCancelled = false;

    function sizeCanvas() {
      const r = cv.parentElement.getBoundingClientRect();
      cv.width = Math.floor(r.width * devicePixelRatio);
      cv.height = Math.floor(r.height * devicePixelRatio);
      ctx.setTransform(devicePixelRatio, 0, 0, devicePixelRatio, 0, 0);
    }
    sizeCanvas();
    window.addEventListener("resize", sizeCanvas);

    state = {
      id, demo, schedule, path,
      t: 0, playing: false, muted: false, raf: 0, last: 0,
      lineIdx: -1,
      close() {
        cancelAll();
        ov.remove();
        document.body.style.overflow = "";
        state = null;
        F.play("tick");
      },
    };

    function cancelAll() {
      state.playing = false;
      cancelAnimationFrame(state.raf);
      if (audio) { try { audio.pause(); } catch (e) {} audio = null; }
      if (TTS.supported) TTS.cancel();
      ttsCancelled = true;
    }

    function subTextFor(i) {
      return state.demo.lines[i].t;
    }

    function showLine(i, wordIdx, wordLen) {
      const line = state.demo.lines[i];
      if (!line) return;
      if (wordIdx === undefined) {
        subEl.innerHTML = line.t;
      } else {
        const words = line.t.split(/(\s+)/);
        let w = 0, out = "";
        words.forEach((wk) => {
          if (!wk.trim()) { out += wk; return; }
          out += w === wordIdx ? `<mark>${wk}</mark>` : wk;
          w++;
        });
        subEl.innerHTML = out;
      }
      subEl.style.opacity = 1;
    }

    function loadAudio(i) {
      if (audio) { try { audio.pause(); } catch (e) {} }
      const a = new Audio(`assets/audio/demos/${state.id}-${String(i + 1).padStart(2, "0")}.mp3`);
      a.preload = "auto";
      audio = a;
      audioIdx = i;
      a.onended = () => nextLine(i + 1);
      a.onerror = () => nextLine(i + 1);
      if (!state.muted) a.play().catch(() => {});
    }

    async function speakLine(i) {
      ttsCancelled = false;
      showLine(i);
      F.play("ping");
      ttsLine = i;
      await TTS.speak(
        state.demo.lines[i].t,
        (charIdx, charLen) => {
          if (state && ttsLine === i && state.playing) {
            const up = state.demo.lines[i].t.slice(0, charIdx).split(/\s+/).length - 1;
            showLine(i, Math.max(0, up));
          }
        },
        () => { if (state && state.playing) nextLine(i + 1); }
      );
    }

    function nextLine(i) {
      if (!state) return;
      if (i >= state.demo.lines.length) {
        finish();
        return;
      }
      startLine(i);
    }

    function startLine(i) {
      if (!state || !state.playing) return;
      state.lineIdx = i;
      state.lineStartT = performance.now() / 1000;
      const act = actOf(i);
      actsEl.forEach((a, k) => a.classList.toggle("on", k === act));
      if (state.path === "mp3") {
        showLine(i);
        loadAudio(i);
      } else {
        speakLine(i);
      }
    }

    function play() {
      if (!state) return;
      state.playing = true;
      playBtn.textContent = "⏸";
      if (state.path === "tts" && TTS.supported) TTS.resume();
      state.last = performance.now();
      state.raf = requestAnimationFrame(tick);
    }

    function pause() {
      if (!state) return;
      state.playing = false;
      playBtn.textContent = "▶";
      cancelAnimationFrame(state.raf);
      if (audio) { try { audio.pause(); } catch (e) {} }
      if (state.path === "tts" && TTS.supported) TTS.pause();
    }

    function finish() {
      pause();
      subEl.innerHTML = `<b style="color:var(--green)">REPLAY COMPLETE</b> — press ↺ to run it again, or ✕ to close.`;
      F.play("success");
    }

    function tick(now) {
      if (!state || !state.playing) return;
      const dt = (now - state.last) / 1000;
      state.last = now;

      let t = state.t;
      if (state.path === "mp3" && audio) {
        const i = audioIdx;
        const lineDur = (state.schedule[i] && state.schedule[i].end - state.schedule[i].start) || 5;
        if (i >= 0) {
          t = state.schedule[i].start + Math.min(lineDur, audio.currentTime || 0);
        }
      } else {
        t += dt;
      }
      if (t > state.schedule.total) t = state.schedule.total;
      state.t = t;

      // find active line
      let li = -1;
      for (let i = 0; i < state.schedule.length; i++) {
        if (t >= state.schedule[i].start && t < state.schedule[i].end) { li = i; break; }
      }
      if (li === -1 && t >= state.schedule.total - 0.05) li = state.schedule.length - 1;
      if (li !== -1 && li !== state.lineIdx) startLine(li);

      // scene: phase from MP3 boundaries, or from line index in TTS mode
      const r = cv.parentElement.getBoundingClientRect();
      let phase, sceneT;
      if (state.path === "mp3") {
        phase = 0;
        demo.phases.forEach((pt, i) => { if (t >= pt) phase = i; });
        sceneT = t;
      } else {
        phase = li >= 0 ? Math.min(li, demo.phases.length - 1) : 0;
        const local = li >= 0 ? Math.min(8, performance.now() / 1000 - (state.lineStartT || 0)) : 0;
        sceneT = (li >= 0 ? li * 8 : 0) + local;
      }
      Scenes[demo.scenes](ctx, r.width, r.height, sceneT, phase);

      // scrub
      scrub.value = Math.round((t / state.schedule.total) * 1000);
      timeEl.textContent = `${fmt(t)} / ${fmt(state.schedule.total)}`;
      if (t >= state.schedule.total) { finish(); return; }
      state.raf = requestAnimationFrame(tick);
    }

    function seek(tNew) {
      if (!state) return;
      tNew = Math.max(0, Math.min(state.schedule.total - 0.01, tNew));
      state.t = tNew;
      if (audio) { try { audio.pause(); } catch (e) {} audio = null; audioIdx = -1; }
      if (TTS.supported) TTS.cancel();
      state.lineIdx = -1;
      subEl.style.opacity = 0;
      let li = -1;
      for (let i = 0; i < state.schedule.length; i++) {
        if (tNew >= state.schedule[i].start && tNew < state.schedule[i].end) { li = i; break; }
      }
      if (state.playing && li >= 0) startLine(li);
    }

    // controls
    ov.querySelector("#d-close").addEventListener("click", () => state && state.close());
    playBtn.addEventListener("click", () => (state.playing ? pause() : play()));
    ov.querySelector("#d-restart").addEventListener("click", () => {
      F.play("tick");
      if (audio) { try { audio.pause(); } catch (e) {} audio = null; audioIdx = -1; }
      if (TTS.supported) TTS.cancel();
      state.t = 0; state.lineIdx = -1;
      subEl.style.opacity = 0;
      actsEl.forEach((a) => a.classList.remove("on"));
      play();
    });
    muteBtn.addEventListener("click", () => {
      state.muted = !state.muted;
      muteBtn.textContent = state.muted ? "MUTED" : "SOUND ON";
      if (audio) audio.muted = state.muted;
      if (state.muted) { if (TTS.supported) TTS.cancel(); }
      else if (state.path === "tts" && state.playing) startLine(state.lineIdx < 0 ? 0 : state.lineIdx);
    });
    let scrubbing = false;
    scrub.addEventListener("input", () => {
      scrubbing = true;
      seek((scrub.value / 1000) * state.schedule.total);
    });
    scrub.addEventListener("change", () => { scrubbing = false; });
    document.addEventListener("keydown", function esc(e) {
      if (!state) return;
      if (e.key === "Escape") state.close();
      if (e.key === " " && e.target === document.body) { e.preventDefault(); state.playing ? pause() : play(); }
    });

    ov.style.display = "grid";
    requestAnimationFrame(() => ov.classList.add("open"));
    // auto-start
    setTimeout(() => play(), 250);
  }

  window.openDemo = openDemo;
  window.SJ_Demos = SJ_Demos;
})();
