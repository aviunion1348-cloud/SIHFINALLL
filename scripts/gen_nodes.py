#!/usr/bin/env python3
"""Generates the 142-node SANJAYA Jaipur deployment graph.
Schematic (not to scale) coordinates in a 1000x1000 space.
Single source of truth: used by both the static site (map) and the Go backend (routing graph).
"""
import json, math

W, H = 1000, 1000

# --- key landmarks (schematic) ---
LM = {
    "hawa_mahal": (470, 440), "sms": (540, 480), "mg_hosp": (500, 500),
    "jk_lon": (430, 490), "fortis": (350, 520), "khatipura": (300, 820),
    "mnit": (430, 860), "airport": (640, 700), "jhotwara": (400, 190),
    "jagatpura": (600, 190), "gaurav_tower": (455, 455), "jln_tonk": (430, 700),
    "mi_road": (420, 360), "vaishali": (260, 400), "jal_mahal": (520, 430),
    "mansi": (740, 420), "ajmer_cross": (400, 500), "agra_cross": (500, 780),
}

# --- Ring Road polyline (clockwise from Jhotwara) ---
RING = [
    (400, 180), (500, 165), (600, 170), (700, 260), (745, 340), (750, 470),
    (720, 600), (650, 730), (540, 790), (430, 795), (330, 745), (255, 640),
    (235, 520), (245, 395), (295, 270), (350, 205), (400, 180),
]
RING_SEGS = [  # (point_a, point_b, name)
    (0, 1, "Jhotwara stretch"), (1, 2, "Jhotwara stretch"),
    (2, 3, "Jagatpura stretch"), (3, 4, "Jagatpura stretch"),
    (4, 5, "Mansi stretch"), (5, 6, "Mansi stretch"),
    (6, 7, "Sanganer stretch"), (7, 8, "Sanganer stretch"),
    (8, 9, "Agra Road stretch"), (9, 10, "Agra Road stretch"),
    (10, 11, "Ajmer Road stretch"), (11, 12, "Ajmer Road stretch"),
    (12, 13, "Malviya stretch"),
    (13, 14, "Vaishali stretch"), (14, 15, "Vaishali stretch"), (15, 0, "Vaishali stretch"),
]

# --- arterial polylines: (code, name, points, n_nodes) ---
ARTERIALS = [
    ("SIK", "Sikar Road", [(770, 130), (680, 220), (590, 300), (500, 380), (420, 450), (350, 510)], 9),
    ("AJM", "Ajmer Road", [(500, 790), (470, 700), (445, 620), (420, 540), (395, 455), (360, 370), (300, 280)], 9),
    ("DEL", "Delhi Road", [(470, 455), (540, 455), (610, 452), (680, 450), (750, 448), (795, 447)], 8),
    ("AGR", "Agra Road (spoke)", [(500, 790), (505, 840), (510, 890), (515, 940)], 6),
    ("TNK", "Tonk Road", [(430, 795), (425, 845), (420, 895), (415, 945)], 6),
    ("JLN", "JLN Marg", [(790, 430), (700, 440), (610, 448), (520, 452), (430, 455), (340, 462), (250, 470)], 9),
    ("MIR", "MI Road", [(470, 448), (455, 410), (440, 372), (425, 335), (410, 300)], 5),
    ("KHA", "Khatipura Road", [(350, 520), (330, 600), (315, 700), (305, 790), (300, 860)], 6),
    ("MNR", "Mansarovar Road", [(745, 470), (700, 520), (650, 570), (600, 620), (560, 660)], 5),
    ("MNS", "Malviya Road", [(240, 520), (300, 515), (360, 512), (420, 508)], 4),
]

def lerp_pts(a, b, n):
    """n points between a and b inclusive of b, exclusive of a (to avoid dup)."""
    out = []
    for i in range(1, n + 1):
        t = i / n
        out.append((round(a[0] + (b[0] - a[0]) * t), round(a[1] + (b[1] - a[1]) * t)))
    return out

nodes = []
seen = set()
nid = 0

def add(x, y, arterial, name, kind="signal"):
    global nid
    key = (x // 14, y // 14)  # dedupe near-coincident nodes
    if key in seen:
        return None
    seen.add(key)
    nid += 1
    nodes.append({
        "id": f"SJ-{nid:03d}", "x": x, "y": y,
        "arterial": arterial, "name": name, "kind": kind,
        "solar": round(12 + (nid * 7 % 10) * 0.8, 1),        # W available (schematic seed)
        "bat": 88 + (nid * 13 % 12),                          # % (schematic seed)
        "rssi": -70 - (nid * 5 % 25),                          # dBm (schematic seed)
    })
    return nodes[-1]

# ring: 92 nodes
ring_n = 92
segs = []
total = 0.0
for s, e, nm in RING_SEGS:
    a, b = RING[s], RING[e]
    L = math.hypot(b[0] - a[0], b[1] - a[1])
    segs.append((a, b, nm, L))
    total += L
# distribute ring_n proportionally per segment
placed = 0
for i, (a, b, nm, L) in enumerate(segs):
    share = math.floor(ring_n * L / total)
    if i == len(segs) - 1:
        share = ring_n - placed
    placed += share
    for (x, y) in lerp_pts(a, b, share):
        add(x, y, "RING", f"Ring Rd · {nm}", "signal")

# arterials: fill to 142
for code, name, pts, n in ARTERIALS:
    per = max(1, math.ceil(n / (len(pts) - 1)))
    for a, b in zip(pts[:-1], pts[1:]):
        for (x, y) in lerp_pts(a, b, per):
            add(x, y, code, f"{name}", "signal")
            if len(nodes) >= 142:
                break
        if len(nodes) >= 142:
            break
    if len(nodes) >= 142:
        break

# top up if short
ti = 0
while len(nodes) < 142:
    x = 400 + (ti * 37) % 500
    y = 200 + (ti * 53) % 500
    add(x, y, "RING", "Ring Rd · service node", "gateway")
    ti += 1

nodes = nodes[:142]
# mark a few special nodes
for nd in nodes:
    if nd["x"] in () : pass
special = {
    "SJ-001": ("gateway", "Jhotwara sector gateway"),
}
for i, nd in enumerate(nodes):
    if nd["name"].startswith("Ring Rd") and i % 12 == 5:
        nd["kind"] = "gateway"
        nd["name"] += " · sector gateway"

# hospitals + landmarks (not counted in the 142)
hospitals = [
    {"id": "SMS", "name": "SMS Medical College Hospital", "x": 540, "y": 480, "trauma": True},
    {"id": "MGH", "name": "Mahatma Gandhi Hospital", "x": 500, "y": 500, "trauma": True},
    {"id": "JKL", "name": "JK Lon Hospital", "x": 430, "y": 490, "trauma": False},
    {"id": "FRT", "name": "Fortis Hospital (Mansi)", "x": 350, "y": 520, "trauma": False},
    {"id": "KHP", "name": "Khatipura Hospital", "x": 300, "y": 820, "trauma": False},
]

cases = [
    {"id": "C1", "x": 455, "y": 455, "label": "Gaurav Tower underpass"},
    {"id": "C2", "x": 590, "y": 300, "label": "Sikar Road OFC cut"},
    {"id": "C3", "x": 600, "y": 185, "label": "Jagatpura flyover"},
    {"id": "C4", "x": 430, "y": 700, "label": "JLN Marg × Tonk Rd"},
    {"id": "C5", "x": 400, "y": 200, "label": "Jhotwara industrial roundabout"},
    {"id": "C6", "x": 420, "y": 360, "label": "MI Road"},
    {"id": "C7", "x": 260, "y": 400, "label": "Vaishali Nagar"},
    {"id": "C8", "x": 520, "y": 430, "label": "Jal Mahal junction"},
]

# edges: connect consecutive ring nodes + arterial runs
edges = []
ring_nodes = [n for n in nodes if n["arterial"] == "RING"]
for a, b in zip(ring_nodes, ring_nodes[1:] + ring_nodes[:1]):
    edges.append([a["id"], b["id"]])
for code, name, pts, n in ARTERIALS:
    run = [nd for nd in nodes if nd["arterial"] == code]
    for a, b in zip(run, run[1:]):
        edges.append([a["id"], b["id"]])
# cross-links: connect nearby nodes across arterials (greedy)
ids = {n["id"]: n for n in nodes}
added = set()
for n1 in nodes:
    best, bd = None, 46 ** 2
    for n2 in nodes:
        if n1["arterial"] == n2["arterial"] or n2 is n1:
            continue
        d = (n1["x"] - n2["x"]) ** 2 + (n1["y"] - n2["y"]) ** 2
        if d < bd:
            bd, best = d, n2
    if best:
        k = tuple(sorted((n1["id"], best["id"])))
        if k not in added:
            added.add(k)
            edges.append([n1["id"], best["id"]])

out = {
    "version": 3,
    "generated": "2026-08-25",
    "space": {"w": W, "h": H, "note": "schematic deployment geometry, not to scale"},
    "nodes": nodes,
    "edges": edges,
    "hospitals": hospitals,
    "landmarks": LM,
    "cases": cases,
}
with open("./data/jaipur-nodes.json", "w") as f:
    json.dump(out, f, indent=1)
print("nodes:", len(nodes), "edges:", len(edges))
print("arterial counts:", {c: sum(1 for n in nodes if n["arterial"] == c) for c, _, _, _ in ARTERIALS})
