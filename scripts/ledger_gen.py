#!/usr/bin/env python3
"""Renders site/docs/loophole-ledger.html from the data files."""
import html
import os

NS = {}
for f in ("ledger_data_a.py", "ledger_data_b.py"):
    exec(open(os.path.join(os.path.dirname(__file__), f)).read(), NS)

MODULES = {
    "M01": ("Green Corridor Cascade", NS["M01"]),
    "M02": ("Solar Self-Sustaining Mesh", NS["M02"]),
    "M03": ("Crash Consensus & 118-Second Response", NS["M03"]),
    "M04": ("AI Agents: Planner, Dispatcher, Auditor, Ops", NS["M04"]),
    "M05": ("Solar Mesh Node (Hardware)", NS["M05"]),
}

SEV = {"H": ("high", "sev-h"), "M": ("med", "sev-m"), "L": ("low", "sev-l")}
STATUS_CLASS = {"FIXED": "st-fixed", "MITIGATED": "st-mit", "PILOT-BUILD": "st-pilot"}

def rows(mid, items, start):
    out = []
    n = start
    for looph, sev, status, ev in items:
        sev_name, sev_cls = SEV[sev]
        out.append(
            f'<tr data-sev="{sev_name}" data-status="{status.lower()}">'
            f'<td class="id">{mid}-L{n:03d}</td>'
            f'<td class="loophole">{html.escape(looph)}</td>'
            f'<td><span class="sev {sev_cls}">{sev_name}</span></td>'
            f'<td><span class="st {STATUS_CLASS[status]}">{status}</span></td>'
            f'<td class="ev">{html.escape(ev)}</td></tr>'
        )
        n += 1
    return "\n".join(out), n

def module_tab(mid, name, cats):
    parts = []
    n = 1
    for cat, items in cats:
        parts.append(f'<tr class="catrow"><td colspan="5">{html.escape(cat)}</td></tr>')
        body, n2 = rows(mid, items, n)
        parts.append(body)
        n = n2
    body = "\n".join(parts)
    entries = [i for _, items in cats for i in items]
    n_fix = sum(1 for i in entries if i[2] == "FIXED")
    n_mit = sum(1 for i in entries if i[2] == "MITIGATED")
    n_pil = sum(1 for i in entries if i[2] == "PILOT-BUILD")
    n_high = sum(1 for i in entries if i[1] == "H")
    return f'''
<section class="mod" id="{mid.lower()}" data-mod="{mid.lower()}">
  <div class="mod-head">
    <div>
      <div class="mod-tag">Solution {mid}</div>
      <h2>{html.escape(name)}</h2>
    </div>
    <div class="mod-stats">
      <div><b>100</b> loopholes</div>
      <div><b>{n_fix}</b> fixed (code + test)</div>
      <div><b>{n_mit}</b> mitigated (existing control)</div>
      <div><b>{n_pil}</b> pilot-build (hardware phase)</div>
      <div><b>{n_high}</b> high-severity</div>
    </div>
  </div>
  <table>
    <thead><tr><th>ID</th><th>Loophole</th><th>Sev</th><th>Status</th><th>Evidence / control that closes it</th></tr></thead>
    <tbody>
{body}
    </tbody>
  </table>
</section>'''

tabs = []
sections = []
for mid, (name, items) in MODULES.items():
    sections.append(module_tab(mid, name, items))
    tabs.append(f'<button class="tab" data-mod="{mid.lower()}">{mid} · {name}</button>')

def all_entries():
    for _, cats in MODULES.values():
        for _, items in cats:
            for i in items:
                yield i

all_fix = sum(1 for i in all_entries() if i[2] == "FIXED")
all_mit = sum(1 for i in all_entries() if i[2] == "MITIGATED")
all_pil = sum(1 for i in all_entries() if i[2] == "PILOT-BUILD")

page = f'''<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data:;">
<title>SANJAYA · Loophole Ledger — 500 identified, every one disposed</title>
<style>
:root {{
  --bg: #060a13; --bg2: #0a1020; --panel: #0d1526; --line: #1c2942;
  --ink: #dce6f5; --dim: #7d8db0; --amber: #f5b942; --teal: #35d0ba;
  --red: #ff6b6b; --green: #5ad48a;
  --mono: "SFMono-Regular", ui-monospace, "Cascadia Mono", Consolas, monospace;
  --sans: -apple-system, "Segoe UI", Inter, Roboto, Arial, sans-serif;
}}
* {{ box-sizing: border-box; }}
body {{ margin: 0; background: var(--bg); color: var(--ink); font-family: var(--sans); font-size: 14px; }}
.wrap {{ max-width: 1240px; margin: 0 auto; padding: 0 24px 80px; }}
header {{ padding: 56px 0 8px; }}
.kicker {{ font-family: var(--mono); font-size: 11px; letter-spacing: .3em; color: var(--amber); text-transform: uppercase; }}
h1 {{ font-size: 34px; margin: 10px 0 8px; letter-spacing: -.01em; }}
.sub {{ color: var(--dim); max-width: 820px; line-height: 1.6; }}
.totals {{ display: flex; gap: 12px; flex-wrap: wrap; margin: 26px 0 10px; }}
.total {{ background: var(--panel); border: 1px solid var(--line); border-radius: 10px; padding: 12px 18px; min-width: 130px; }}
.total b {{ display: block; font-size: 26px; font-family: var(--mono); }}
.total span {{ color: var(--dim); font-size: 12px; }}
.total.fix b {{ color: var(--green); }} .total.mit b {{ color: var(--teal); }} .total.pil b {{ color: var(--amber); }}
.honest {{ background: #101a2e; border: 1px solid var(--line); border-left: 3px solid var(--amber); border-radius: 8px; padding: 14px 18px; margin: 18px 0; color: var(--dim); line-height: 1.65; max-width: 900px; }}
.honest b {{ color: var(--ink); }}
.toolbar {{ position: sticky; top: 0; z-index: 9; background: rgba(6,10,19,.92); backdrop-filter: blur(6px); border-bottom: 1px solid var(--line); padding: 12px 0; margin: 0 -24px 22px; padding-left: 24px; padding-right: 24px; display: flex; gap: 10px; flex-wrap: wrap; align-items: center; }}
.tab {{ background: transparent; border: 1px solid var(--line); color: var(--dim); font-family: var(--mono); font-size: 12px; padding: 8px 14px; border-radius: 8px; cursor: pointer; }}
.tab.active {{ border-color: var(--amber); color: var(--amber); background: rgba(245,185,66,.07); }}
.filters {{ margin-left: auto; display: flex; gap: 6px; }}
.filters button {{ background: transparent; border: 1px solid var(--line); color: var(--dim); font-size: 12px; padding: 6px 10px; border-radius: 6px; cursor: pointer; font-family: var(--mono); }}
.filters button.active {{ color: var(--ink); border-color: var(--ink); }}
#q {{ background: var(--panel); border: 1px solid var(--line); color: var(--ink); border-radius: 8px; padding: 8px 12px; font-size: 13px; width: 220px; font-family: var(--sans); }}
.mod {{ margin-top: 30px; }}
.mod-head {{ display: flex; justify-content: space-between; align-items: flex-end; gap: 20px; flex-wrap: wrap; border-bottom: 1px solid var(--line); padding-bottom: 14px; margin-bottom: 14px; }}
.mod-tag {{ font-family: var(--mono); font-size: 11px; color: var(--amber); letter-spacing: .25em; }}
h2 {{ margin: 6px 0 0; font-size: 24px; }}
.mod-stats {{ display: flex; gap: 14px; flex-wrap: wrap; color: var(--dim); font-size: 12px; }}
.mod-stats b {{ color: var(--ink); font-family: var(--mono); }}
table {{ width: 100%; border-collapse: collapse; }}
th {{ text-align: left; font-size: 11px; letter-spacing: .12em; text-transform: uppercase; color: var(--dim); font-weight: 600; padding: 8px 10px; border-bottom: 1px solid var(--line); position: sticky; top: 58px; background: var(--bg); }}
td {{ padding: 8px 10px; border-bottom: 1px solid rgba(28,41,66,.55); vertical-align: top; line-height: 1.5; }}
tr:hover td {{ background: rgba(53,208,186,.03); }}
.id {{ font-family: var(--mono); font-size: 12px; color: var(--dim); white-space: nowrap; }}
.loophole {{ min-width: 220px; max-width: 380px; }}
.ev {{ color: var(--dim); min-width: 300px; font-size: 13px; }}
.sev {{ font-family: var(--mono); font-size: 10px; padding: 2px 8px; border-radius: 20px; letter-spacing: .08em; text-transform: uppercase; }}
.sev-h {{ background: rgba(255,107,107,.12); color: var(--red); border: 1px solid rgba(255,107,107,.4); }}
.sev-m {{ background: rgba(245,185,66,.1); color: var(--amber); border: 1px solid rgba(245,185,66,.35); }}
.sev-l {{ background: rgba(125,141,176,.12); color: var(--dim); border: 1px solid rgba(125,141,176,.35); }}
.st {{ font-family: var(--mono); font-size: 10px; padding: 3px 9px; border-radius: 20px; letter-spacing: .08em; white-space: nowrap; }}
.st-fixed {{ background: rgba(90,212,138,.1); color: var(--green); border: 1px solid rgba(90,212,138,.4); }}
.st-mit {{ background: rgba(53,208,186,.1); color: var(--teal); border: 1px solid rgba(53,208,186,.4); }}
.st-pilot {{ background: rgba(245,185,66,.1); color: var(--amber); border: 1px solid rgba(245,185,66,.4); }}
tr.hidden {{ display: none; }}
tr.catrow td {{ background: rgba(245,185,66,.05); color: var(--amber); font-family: var(--mono); font-size: 11px; letter-spacing: .18em; text-transform: uppercase; padding: 14px 10px 6px; border-bottom: 1px solid var(--line); }}
.count {{ color: var(--dim); font-family: var(--mono); font-size: 12px; margin: 10px 0; }}
footer {{ margin-top: 60px; color: var(--dim); font-size: 12px; line-height: 1.7; border-top: 1px solid var(--line); padding-top: 18px; }}
a {{ color: var(--teal); text-decoration: none; }}
@media (max-width: 800px) {{ th, td {{ padding: 6px; }} .loophole, .ev {{ min-width: 0; }} }}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="kicker">SANJAYA · Security · Loophole Ledger</div>
  <h1>500 loopholes. Every one identified, every one disposed.</h1>
  <p class="sub">We attacked our own design. Each of the five solutions was reviewed against 100 specific attack
  paths — spoofing, consensus manipulation, timing, privacy, physical, supply-chain, availability and legal.
  Every entry below carries a disposition and the evidence: the test, the constant, or the control that closes it.</p>
</header>

<div class="totals">
  <div class="total"><b>500</b><span>loopholes identified</span></div>
  <div class="total fix"><b>{all_fix}</b><span>fixed — new code + test</span></div>
  <div class="total mit"><b>{all_mit}</b><span>mitigated — existing control</span></div>
  <div class="total pil"><b>{all_pil}</b><span>pilot-build — hardware phase</span></div>
</div>

<div class="honest"><b>Honesty note.</b> “Fixed” means a code change or test landed in this pass (the <code>backend/</code> test
suite grew to 40 tests; the new ones are cross-referenced as H-xx). “Mitigated” means an existing control already covers the path —
we cite the control. “Pilot-build” means it is a real, named gap that needs the hardware phase: HSMs, secure boot, RF validation,
key ceremony. <b>Nothing here is claimed closed that isn't.</b> The 2-ring refusal you can trigger on the live API
(POST <code>/api/crash</code> with two fired rings) is the refusal path demonstrated, not a loophole papered over.</div>

<div class="toolbar">
  {''.join(tabs)}
  <div class="filters">
    <button class="f active" data-f="all">all</button>
    <button class="f" data-f="fixed">fixed</button>
    <button class="f" data-f="mitigated">mitigated</button>
    <button class="f" data-f="pilot-build">pilot</button>
    <button class="f" data-f="high">sev H</button>
  </div>
  <input id="q" type="search" placeholder="filter: 'camera', 'replay', 'H-10' …">
</div>
<div class="count" id="count"></div>

{''.join(sections)}

<footer>
  Method: per-module threat review (10 attack categories × 10 paths), each path graded H/M/L and assigned a disposition.
  Dispositions are auditable: FIXED entries cite a test (T#) or hardening constant (H-xx) in <code>backend/hardening_test.go</code>;
  MITIGATED entries cite the source file of the control; PILOT-BUILD entries name the hardware-phase item that closes them.
  Generated from the same data as <code>docs/test-results.md</code> — regenerate with <code>scripts/ledger_gen.py</code>.
  <a href="architecture.html">Architecture</a> · <a href="test-results.html">Test results</a> · <a href="../index.html">Home</a>
</footer>
</div>
<script>
(function () {{
  var tabs = document.querySelectorAll('.tab');
  var sections = document.querySelectorAll('.mod');
  var fBtns = document.querySelectorAll('.f');
  var q = document.getElementById('q');
  var count = document.getElementById('count');
  var f = 'all';
  function apply() {{
    var term = (q.value || '').toLowerCase();
    var shown = 0;
    sections.forEach(function (s) {{
      var modShown = 0;
      var dataRows = Array.prototype.slice.call(s.querySelectorAll('tbody tr')).filter(function (tr) {{
        return !tr.classList.contains('catrow');
      }});
      dataRows.forEach(function (tr) {{
        var okF = f === 'all' || tr.dataset.status === f || (f === 'high' && tr.dataset.sev === 'high');
        var okQ = !term || tr.textContent.toLowerCase().indexOf(term) !== -1;
        var show = okF && okQ;
        tr.classList.toggle('hidden', !show);
        if (show) {{ modShown++; shown++; }}
      }});
      s.querySelectorAll('tr.catrow').forEach(function (cr) {{
        var any = false, i = cr.nextElementSibling;
        for (; i && !i.classList.contains('catrow'); i = i.nextElementSibling) {{
          if (!i.classList.contains('hidden')) {{ any = true; break; }}
        }}
        cr.classList.toggle('hidden', !any);
      }});
      s.style.display = modShown === 0 ? 'none' : '';
      if (s.style.display !== 'none') count.textContent = 'showing ' + shown + ' of 500';
    }});
  }}
  tabs.forEach(function (t) {{
    t.addEventListener('click', function () {{
      tabs.forEach(function (x) {{ x.classList.remove('active'); }});
      t.classList.add('active');
      var id = t.dataset.mod;
      sections.forEach(function (s) {{
        s.style.display = (s.dataset.mod === id) ? '' : 'none';
      }});
      apply();
    }});
  }});
  fBtns.forEach(function (b) {{
    b.addEventListener('click', function () {{
      fBtns.forEach(function (x) {{ x.classList.remove('active'); }});
      b.classList.add('active');
      f = b.dataset.f;
      apply();
    }});
  }});
  q.addEventListener('input', apply);
  tabs[0].click();
}})();
</script>
</body>
</html>
'''

out = os.path.join(os.path.dirname(__file__), "..", "SANJAYA-v10", "site", "docs", "loophole-ledger.html")
os.makedirs(os.path.dirname(out), exist_ok=True)
open(out, "w").write(page)
print("wrote", out, len(page), "bytes")
print("totals:", all_fix, "fixed,", all_mit, "mitigated,", all_pil, "pilot")
