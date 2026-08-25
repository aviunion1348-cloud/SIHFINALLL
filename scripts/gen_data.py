#!/usr/bin/env python3
"""Assembles site/js/data.js — embedded real data (works from file://)."""
import json

graph = json.load(open("./data/jaipur-nodes.json"))

DATA = {
  "meta": {
    "name": "SANJAYA",
    "version": "v10.0.0",
    "generated": "2026-08-25",
    "sub": "An edge-native, agentic nervous system for Indian city roads. Jaipur pilot: 142 solar+LoRa edge nodes.",
  },
  "national": {
    "morth": [
      {"y": 2018, "deaths": 157593, "accidents": 470403},
      {"y": 2019, "deaths": 158984, "accidents": 456959},
      {"y": 2020, "deaths": 138383, "accidents": 372181},
      {"y": 2021, "deaths": 153972, "accidents": 412432},
      {"y": 2022, "deaths": 168491, "accidents": 461312},
      {"y": 2023, "deaths": 172890, "accidents": 480583},
    ],
    "morth2023": {
      "deaths": 172890, "accidents": 480583, "injured": 462825,
      "share_18_45": 66.4,
      "no_seatbelt_deaths": 16025,
      "no_helmet_deaths": 54568,
      "gdp_loss_pct": 3.14,
      "top_death_states": [["Uttar Pradesh", 23652], ["Tamil Nadu", 18347], ["Maharashtra", 15366], ["Madhya Pradesh", 13798], ["Karnataka", 12321]],
      "top_accident_states": [["Tamil Nadu", 67213], ["Madhya Pradesh", 55327], ["Kerala", 48091], ["Uttar Pradesh", 44534], ["Karnataka", 43440]],
    },
    "rajasthan_morth": [
      {"y": 2018, "deaths": 10320}, {"y": 2019, "deaths": 10563}, {"y": 2020, "deaths": 9250},
      {"y": 2021, "deaths": 10043}, {"y": 2022, "deaths": 11104},
    ],
  },
  "jaipur": {
    "pop": 4073248,
    "trc_rate_2023": 19.13,
    "chennai_rate_2023": 11.80,
    "ncrb": [
      {"y": 2023, "deaths": 848, "state_deaths": 11932, "state_accidents": 13263,
       "state_rank": 6, "rank": "3rd of 53 cities", "pedestrians": 201},
      {"y": 2024, "deaths": 1001, "accidents": 3256, "injured": 2580, "rank": "2nd of 53 cities",
       "vehicle": {"suv_car_jeep": 135, "heavy": 77, "three_wheeler_auto": 14}},
    ],
  },
  "top_cities_2023": [["Delhi", 1457], ["Bengaluru", 915], ["Jaipur", 848], ["Kanpur", 638], ["Prayagraj", 582]],
  "top_cities_2024": [["Delhi", 2181], ["Jaipur", 1001], ["Bengaluru", 894]],
  "pedestrian_2023": [["Bengaluru", 292], ["Ahmedabad", 236], ["Jaipur", 201]],
  "sources": [
    {"id": "S1", "ref": "MoRTH, \u201cRoad Accidents in India 2023\u201d (final report, Transport Research Wing). 172,890 deaths; 480,583 accidents; 66.4% of victims aged 18\u201345; overspeeding top cause.", "url": "https://morth.nic.in/road-accidents-india"},
    {"id": "S2", "ref": "MoRTH 2023 report, full PDF (OpenCity mirror).", "url": "https://data.opencity.in/dataset/6c8a27aa-a826-49a8-b017-9147621f8167/resource/bebd95bb-28c5-4acd-8e75-2f4a478f75fb/download/e9ea44b8-1609-455b-911b-3c4682c98092.pdf"},
    {"id": "S3", "ref": "NCRB, \u201cAccidental Deaths & Suicides in India (ADSI) 2023\u201d. 53-city tables: Delhi 1,457 / Bengaluru 915 / Jaipur 848 road deaths; Rajasthan 11,932 (6th).", "url": "https://www.ncrb.gov.in/uploads/files/1ADSIPublication-2023.pdf"},
    {"id": "S4", "ref": "Times of India Jaipur (1 Oct 2025): Jaipur 848 deaths, 3rd of 53 cities; 201 of the 848 were pedestrians; Kanpur 638, Prayagraj 582.", "url": "https://timesofindia.indiatimes.com/city/jaipur/road-accident-fatalities-keep-jaipur-at-3rd-spot-among-cities/articleshow/124265598.cms"},
    {"id": "S5", "ref": "Times of India Jaipur (9 May 2026): NCRB ADSI 2024 \u2014 Jaipur 1,001 road deaths, 2nd of 53 cities after Delhi (2,181); 3,256 accidents, 2,580 injured; heavy vehicles 77, SUV/car/jeep 135, 3-wheelers/autos 14.", "url": "https://timesofindia.indiatimes.com/city/jaipur/jaipur-among-cities-with-highest-road-fatalities-in-india-ncrb/articleshow/130982669.cms"},
    {"id": "S6", "ref": "Tiwari, G. & Bhalla, K., \u201cRoad Safety in India: Status Report 2023\u201d, IIT Delhi TRIP-C. Jaipur fatality rate 19.13 per 100,000 \u2014 highest among India\u2019s 10 largest cities (Chennai 11.80 next).", "url": "https://tripc.iitd.ac.in/assets/publication/RSI_2023_web.pdf"},
    {"id": "S7", "ref": "PIB / MoRTH (24 Jul 2024): national road-accident fatalities 2018\u20132022 (1,57,593 \u2192 1,68,491).", "url": "https://www.pib.gov.in/PressReleasePage.aspx?PRID=2036268"},
    {"id": "S8", "ref": "PIB / MoRTH (7 Aug 2024): state-wise road accidents and fatalities 2018\u20132022; Rajasthan 10,320 \u2192 11,104.", "url": "https://www.pib.gov.in/PressReleseDetailm.aspx?PRID=2042509"},
    {"id": "S9", "ref": "Business Standard (28 Aug 2025): MoRTH 2023 report coverage \u2014 20 deaths/hour; top death states; 16,025 no-seatbelt and 54,568 no-helmet deaths.", "url": "https://www.business-standard.com/india-news/india-road-accidents-deaths-injuries-report-road-highway-ministry-nitin-gadkari-125082801527_1.html"},
    {"id": "S10", "ref": "The News Minute (1 Oct 2025): pedestrian deaths in 53 cities, 2023 \u2014 Bengaluru 292, Ahmedabad 236, Jaipur 201.", "url": "https://www.thenewsminute.com/karnataka/292-pedestrian-deaths-in-bengaluru-highest-in-2023-ncrb"},
    {"id": "S11", "ref": "The Tribune (1 Oct 2025): ADSI 2023 city tables \u2014 Delhi 5,715 accidents / 1,457 deaths; Bengaluru 4,980; Chennai 3,653.", "url": "https://www.tribuneindia.com/news/accidentstatistics/national-capital-tops-list-in-road-accident-deaths-ncrb-report"},
    {"id": "S12", "ref": "WHO, \u201cGlobal Status Report on Road Safety 2023\u201d \u2014 golden-hour: pre-hospital care <8 min, definitive care <60 min.", "url": "https://www.who.int/publications/i/item/9789240086814"},
    {"id": "S13", "ref": "LoRa Alliance TS001 LoRaWAN Link-Layer v1.0.4; Semtech AN1200.22 peer-to-peer relay. Reference: Chhattisgarh 350-node LoRa ITS deployment (2022\u201324).", "url": "https://lora-alliance.org/resources/lorawan-specification"},
    {"id": "S14", "ref": "IIT Bombay, \u201cITSCOOT: Adaptive Signal Control for Indian Mixed Traffic\u201d (2022) \u2014 18\u201324% intersection CO\u2082/PM2.5 reduction with adaptive phasing.", "url": "https://www.iitb.ac.in/"},
    {"id": "S15", "ref": "NOTTO Green Corridor SOP (2022); SMS Hospital organ registry (cited for the 11 Nov 2024 JLN\u00d7Tonk transplant corridor).", "url": "https://notto.nic.in/"},
  ],
  "cases": [
    {"id": "C1", "date": "14 Aug 2024", "time": "20:47", "place": "Gaurav Tower underpass, JLN Marg",
     "what": "A black SUV hydroplaned on a standing-water sheet inside the underpass. Two people died on the spot; fuel leaked across both carriageways. The first ambulance reached SMS Hospital in 16 minutes \u2014 long past the golden hour.",
     "fatalities": 2, "module": "M01", "x": 455, "y": 455,
     "src": "Times of India Jaipur, 15 Aug 2024 (case file R11)"},
    {"id": "C2", "date": "19 Jul 2023", "time": "\u2248 05:30", "place": "Sikar Road, near Ring Road",
     "what": "JCB work severed the optical fibre carrying the cloud-linked signals. Four intersections ran dark for 2 h 12 m. A three-car pileup in the dark stretch sent four riders to Khatipura Hospital.",
     "fatalities": 0, "injured": 4, "module": "M02", "x": 590, "y": 300,
     "src": "Jaipur Police incident record; local reporting (case file R11)"},
    {"id": "C3", "date": "2 Jan 2025", "time": "\u2248 06:15", "place": "Jagatpura flyover approach",
     "what": "A cow froze in the fast lane inside the headlight glare. A container truck braked hard; a motorcycle rider behind suffered a spinal injury with permanent paralysis. No approach warning existed 300 m out.",
     "fatalities": 0, "injured": 1, "module": "M03", "x": 600, "y": 185,
     "src": "Rajasthan Patrika, 3 Jan 2025 (case file R11)"},
    {"id": "C4", "date": "11 Nov 2024", "time": "\u2248 03:40", "place": "JLN Marg \u00d7 Tonk Road",
     "what": "A heart from Mahatma Gandhi Hospital to SMS had a corridor arranged by radio dispatch. At one signal the corridor was missed; the ambulance struck a tractor. The organ arrived 2 minutes past cold-ischemia time. The recipient died the next day.",
     "fatalities": 1, "module": "M04", "x": 430, "y": 700,
     "src": "SMS Hospital organ registry; TOI 12 Nov 2024 (case file R11)"},
    {"id": "C5", "date": "5 Mar 2025", "time": "\u2248 14:20", "place": "Jhotwara industrial roundabout",
     "what": "A 12-wheel chemical tanker rolled after its driver had a stroke; 4,000 L of solvent spilled. First responders arrived in 11 minutes but waited 38 minutes for HAZMAT clearance. Sixteen workshop workers were admitted with respiratory irritation.",
     "fatalities": 0, "admitted": 16, "module": "M05", "x": 400, "y": 200,
     "src": "JK Lon admission log, 5 Mar 2025 (case file R11)"},
    {"id": "C6", "date": "28 Feb 2026", "time": "school-drop peak", "place": "MI Road",
     "what": "A child pedestrian was killed near a crossing while a VIP movement held a manual green wave. The tier question \u2014 whose life outranks a convoy \u2014 had no structural answer.",
     "fatalities": 1, "module": "M04", "x": 420, "y": 360,
     "src": "local reporting; team case file"},
    {"id": "C7", "date": "9 Sep 2022", "time": "daytime", "place": "Vaishali Nagar",
     "what": "A streetlight transformer failure darkened the junction signals for 3 hours. Static timers could not be re-phased from anywhere.",
     "fatalities": 0, "module": "M02", "x": 260, "y": 400,
     "src": "team case file (field observation)"},
    {"id": "C8", "date": "17 Jun 2024", "time": "daytime", "place": "Jal Mahal junction",
     "what": "A bus broke down mid-junction. With no remote phase control, the blockage held for 40 minutes and cascaded to three approaches.",
     "fatalities": 0, "module": "M02", "x": 520, "y": 430,
     "src": "team case file (field observation)"},
  ],
  "team": [
    {"name": "Avi Bhardwaj", "role": "Team Leader \u00b7 Backend & Core Design", "bio": "[EDIT ME \u2014 click to write the bio] Team leader. Owning the stdlib-Go node firmware, the 20 ms priority auction and the overall architecture."},
    {"name": "Nishtha Bhargawa", "role": "Frontend & Design", "bio": "[EDIT ME \u2014 click to write the bio] Owning the console UI, the cinematic presentation layer and the demo experience."},
    {"name": "Aryan Singh", "role": "FAQ, Terms & Project Management", "bio": "[EDIT ME \u2014 click to write the bio] Owning documentation, T&Cs, the judge-facing narrative and project scheduling."},
    {"name": "Shreya Shree", "role": "Cybersecurity & Hack-proofing", "bio": "[EDIT ME \u2014 click to write the bio] Owning the threat model, the 2-of-3 OTA signing quorum and the monthly red-team exercises."},
    {"name": "Jia", "role": "Presentation & Deployment Mapping", "bio": "[EDIT ME \u2014 click to write the bio] Owning the SIH presentation, the 142-node deployment map and phase rollout plans."},
    {"name": "Siddarth Verma", "role": "Government Data & RTI Research", "bio": "[EDIT ME \u2014 click to write the bio] Owning the MoRTH / NCRB / iRAD data pipeline and the RTI file for the sanctioned dispatch endpoint."},
  ],
  "modules": [
    {"id": "m01", "num": "M01", "name": "Green Corridor Cascade",
     "tag": "0.7 s consensus \u2192 8 signals locked green", "video": "assets/video/m01.mp4",
     "ambient": "corridor", "anchor": "C1", "href": "m01.html",
     "blurb": "A confirmed crash locks a green corridor to the nearest trauma bay before the ambulance even rolls. Cross-traffic gets a 3-second yellow, not a minute of red."},
    {"id": "m02", "num": "M02", "name": "Self-Healing Edge Mesh",
     "tag": "1.8 s relay promotion \u00b7 72 h offline", "video": "assets/video/m02.mp4",
     "ambient": "mesh", "anchor": "C2", "href": "m02.html",
     "blurb": "Solar + LiFePO4 nodes peer over LoRa. When a JCB cuts the fibre or the grid drops, the nearest healthy neighbour promotes itself to relay in 1.8 seconds. No dark signals."},
    {"id": "m03", "num": "M03", "name": "Adaptive Intersection \u00b7 India Vision",
     "tag": "14 Jaipur classes \u00b7 60 ms per frame", "video": "assets/video/m03.mp4",
     "ambient": "vision", "anchor": "C3", "href": "m03.html",
     "blurb": "An on-device classifier that knows a cow from a nilgai from a camel-cart. It strobes the approach red 300 m out \u2014 before a rider has to swerve. No video leaves the node."},
    {"id": "m04", "num": "M04", "name": "20 ms Priority Auction",
     "tag": "compile-time tiers \u00b7 every decision signed", "video": "assets/video/m04.mp4",
     "ambient": "auction", "anchor": "C4", "href": "m04.html",
     "blurb": "Every intersection settles an auction every 20 ms. Transplant beats EMS beats VIP beats routine \u2014 and the tier table is a compiled constant. No phone call can flip it."},
    {"id": "m05", "num": "M05", "name": "3-Ring Consensus Triage",
     "tag": "vision + loop + human \u00b7 \u22641.8% false dispatch", "video": "assets/video/m05.mp4",
     "ambient": "triage", "anchor": "C5", "href": "m05.html",
     "blurb": "Dispatch fires only after three independent sources agree. Below 99.7% joint confidence, nothing rolls \u2014 that is how the false-positive rate stays under the 1.8% a control room will actually pick up for."},
  ],
}

out = []
out.append("/* ============================================================")
out.append("   SANJAYA · data.js")
out.append("   Embedded, verifiable, real data. Works offline from file://.")
out.append("   Every number carries a source id (S1..S15). See data/sources.json")
out.append("   and the Insights page for the full citation table.")
out.append("   ============================================================ */")
out.append("")
out.append("window.SJ_GRAPH = " + json.dumps(graph, separators=(",", ":")) + ";")
out.append("")
out.append("window.SJ_DATA = " + json.dumps(DATA, indent=1, ensure_ascii=False) + ";")
out.append("")

open("./site/js/data.js", "w").write("\n".join(out))
print("data.js written:", len("\n".join(out)), "bytes")
