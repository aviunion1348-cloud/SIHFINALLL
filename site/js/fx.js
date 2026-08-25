/* ============================================================
   fx.js — SANJAYA sound engine
   Pure WebAudio: oscillators + noise buffers. Zero audio files.
   Hover / click / tick / open / success / warp + per-page ambient
   drones. A master gain makes effects clearly audible; the mute
   toggle kills both FX and ambient.
   ============================================================ */
(function () {
  "use strict";

  const AC = () => window.AudioContext || (window && window.webkitAudioContext);

  class AudioEngine {
    constructor() {
      this.ctx = null;
      this.master = null;
      this.enabled = false; // browsers require a gesture first
      this.volume = 0.9;
      this.ambientNodes = null;
      this._started = false;
    }

    _ensure() {
      if (typeof window === "undefined") return null;
      if (!this.ctx) {
        const Ctx = AC();
        if (!Ctx) return null;
        this.ctx = new Ctx();
        this.master = this.ctx.createGain();
        this.master.gain.value = this.volume;
        this.master.connect(this.ctx.destination);
      }
      if (this.ctx.state === "suspended") void this.ctx.resume();
      return this.ctx;
    }

    setEnabled(v) {
      this.enabled = v;
      if (this.ctx) {
        if (v) void this.ctx.resume();
        else void this.ctx.suspend();
      }
    }

    noiseBuffer(ctx, seconds) {
      const len = Math.floor(ctx.sampleRate * seconds);
      const buf = ctx.createBuffer(1, len, ctx.sampleRate);
      const d = buf.getChannelData(0);
      for (let i = 0; i < len; i++) d[i] = Math.random() * 2 - 1;
      return buf;
    }

    play(name) {
      if (!this.enabled) return;
      const ctx = this._ensure();
      if (!ctx) return;
      const t = ctx.currentTime;
      const out = this.master || ctx.destination;
      const env = (g, peak, atk, dec) => {
        g.gain.setValueAtTime(0.0001, t);
        g.gain.linearRampToValueAtTime(peak, t + atk);
        g.gain.exponentialRampToValueAtTime(0.0001, t + atk + dec);
      };
      const osc = (type, freq) => {
        const o = ctx.createOscillator();
        o.type = type;
        o.frequency.value = freq;
        return o;
      };

      switch (name) {
        case "hover": {
          const o = osc("sine", 1250);
          const g = ctx.createGain();
          env(g, 0.018, 0.004, 0.05);
          o.connect(g).connect(out); o.start(t); o.stop(t + 0.07);
          break;
        }
        case "tick": {
          const o = osc("square", 880);
          const g = ctx.createGain();
          env(g, 0.04, 0.004, 0.055);
          o.connect(g).connect(out); o.start(t); o.stop(t + 0.09);
          break;
        }
        case "thunk": {
          const o = osc("sine", 140);
          o.frequency.exponentialRampToValueAtTime(52, t + 0.12);
          const g = ctx.createGain();
          env(g, 0.28, 0.004, 0.12);
          o.connect(g).connect(out); o.start(t); o.stop(t + 0.15);
          break;
        }
        case "chime": {
          [1320, 1760].forEach((f, i) => {
            const o = osc("sine", f);
            const g = ctx.createGain();
            env(g, 0.08, 0.004, 0.3);
            o.connect(g).connect(out); o.start(t + i * 0.06); o.stop(t + 0.36 + i * 0.06);
          });
          break;
        }
        case "open": {
          const o1 = osc("sine", 220), o2 = osc("sine", 440);
          const g = ctx.createGain();
          env(g, 0.13, 0.02, 0.24);
          o1.connect(g); o2.connect(g); g.connect(out);
          o1.start(t); o2.start(t); o1.stop(t + 0.3); o2.stop(t + 0.3);
          break;
        }
        case "success": {
          [660, 990].forEach((f, i) => {
            const o = osc("sine", f);
            const g = ctx.createGain();
            env(g, 0.12, 0.004, 0.3);
            o.connect(g).connect(out); o.start(t + i * 0.07); o.stop(t + 0.36 + i * 0.07);
          });
          break;
        }
        case "swipe": {
          const n = ctx.createBufferSource();
          n.buffer = this.noiseBuffer(ctx, 0.35);
          const f = ctx.createBiquadFilter();
          f.type = "bandpass"; f.Q.value = 1.3;
          f.frequency.setValueAtTime(320, t);
          f.frequency.exponentialRampToValueAtTime(2600, t + 0.2);
          const g = ctx.createGain();
          env(g, 0.12, 0.01, 0.28);
          n.connect(f); f.connect(g).connect(out);
          n.start(t); n.stop(t + 0.34);
          break;
        }
        case "warp": {
          const n = ctx.createBufferSource();
          n.buffer = this.noiseBuffer(ctx, 0.7);
          const f = ctx.createBiquadFilter();
          f.type = "bandpass"; f.Q.value = 1.2;
          f.frequency.setValueAtTime(180, t);
          f.frequency.exponentialRampToValueAtTime(2800, t + 0.4);
          f.frequency.exponentialRampToValueAtTime(140, t + 0.68);
          const g = ctx.createGain();
          env(g, 0.35, 0.01, 0.6);
          n.connect(f); f.connect(g).connect(out);
          n.start(t); n.stop(t + 0.72);
          const o = osc("sine", 68);
          o.frequency.exponentialRampToValueAtTime(34, t + 0.6);
          const og = ctx.createGain();
          env(og, 0.3, 0.01, 0.55);
          o.connect(og).connect(out); o.start(t); o.stop(t + 0.62);
          break;
        }
        case "whoosh": {
          const n = ctx.createBufferSource();
          n.buffer = this.noiseBuffer(ctx, 0.3);
          const f = ctx.createBiquadFilter();
          f.type = "bandpass"; f.Q.value = 1.1;
          f.frequency.setValueAtTime(500, t);
          f.frequency.exponentialRampToValueAtTime(2400, t + 0.18);
          const g = ctx.createGain();
          env(g, 0.1, 0.01, 0.22);
          n.connect(f); f.connect(g).connect(out);
          n.start(t); n.stop(t + 0.28);
          break;
        }
        case "alarm": {
          for (let i = 0; i < 3; i++) {
            const o = osc("square", 950);
            const g = ctx.createGain();
            env(g, 0.06, 0.003, 0.09);
            o.connect(g).connect(out);
            o.start(t + i * 0.16); o.stop(t + 0.13 + i * 0.16);
          }
          break;
        }
        case "ping": {
          const o = osc("sine", 1760);
          const g = ctx.createGain();
          env(g, 0.09, 0.003, 0.24);
          o.connect(g).connect(out); o.start(t); o.stop(t + 0.27);
          break;
        }
        default:
          return;
      }
    }

    /* ---- per-page ambient drones (distinct per section) ---- */
    startAmbient(kind) {
      this.stopAmbient();
      if (!this.enabled) return;
      const ctx = this._ensure();
      if (!ctx) return;
      const nodes = [];
      const t = ctx.currentTime;
      const tone = (freq, type, gain, detune = 0) => {
        const o = ctx.createOscillator();
        const g = ctx.createGain();
        const lfo = ctx.createOscillator();
        const lfoG = ctx.createGain();
        o.type = type;
        o.frequency.value = freq;
        o.detune.value = detune;
        g.gain.setValueAtTime(0.0001, t);
        g.gain.linearRampToValueAtTime(gain, t + 2.5);
        lfo.frequency.value = 0.07 + Math.random() * 0.06;
        lfoG.gain.value = gain * 0.4;
        lfo.connect(lfoG).connect(g.gain);
        o.connect(g).connect(this.master);
        o.start(); lfo.start();
        nodes.push(o, lfo);
      };
      const hum = (freq, gain = 0.015) => {
        const n = ctx.createBufferSource();
        n.buffer = this.noiseBuffer(ctx, 2.5);
        n.loop = true;
        const f = ctx.createBiquadFilter();
        f.type = "lowpass"; f.frequency.value = freq;
        const g = ctx.createGain();
        g.gain.setValueAtTime(0.0001, t);
        g.gain.linearRampToValueAtTime(gain, t + 3);
        n.connect(f); f.connect(g).connect(this.master);
        n.start();
        nodes.push(n);
      };

      switch (kind) {
        case "core": tone(82, "sine", 0.055); tone(164, "sine", 0.026, 4); hum(180); break;
        case "corridor": tone(98, "sine", 0.05); tone(196, "sine", 0.02, 3); hum(220, 0.012); break;
        case "mesh": tone(110, "sine", 0.05); tone(165, "triangle", 0.014); hum(160, 0.014); break;
        case "vision": tone(66, "sine", 0.055); tone(99, "sine", 0.02, -4); hum(140, 0.01); break;
        case "auction": tone(55, "sine", 0.06); tone(110, "sine", 0.018, 6); hum(200, 0.01); break;
        case "triage": tone(87, "sine", 0.05); tone(130, "sine", 0.016, 5); hum(170, 0.013); break;
        case "data": tone(73, "sine", 0.05); tone(146, "sine", 0.02); hum(240, 0.011); break;
        default: tone(82, "sine", 0.05); hum(180); break;
      }
      this.ambientNodes = nodes;
    }

    stopAmbient() {
      if (!this.ambientNodes) return;
      this.ambientNodes.forEach((n) => { try { n.stop(); } catch (e) {} });
      this.ambientNodes = null;
    }
  }

  const fx = new AudioEngine();
  window.fx = fx;

  // Unlock on first user gesture (browser autoplay policy).
  const unlock = () => {
    if (!fx._started) {
      fx._started = true;
      fx.setEnabled(true);
    }
  };
  window.addEventListener("pointerdown", unlock, { once: true });
  window.addEventListener("keydown", unlock, { once: true });
})();
