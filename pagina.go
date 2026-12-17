package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1076 — Bridge Guide</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#5a3a08,transparent),radial-gradient(820px 520px at 112% 112%,#4a2405,transparent),#070d16;color:#eef6ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#d7e9f7;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#ffb340,#ff8a3d);color:#081018}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#a9c2d8;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);margin-top:18px}
.grid{display:grid;grid-template-columns:minmax(300px,1.25fr) minmax(260px,1fr);gap:18px}
@media(max-width:840px){.grid{grid-template-columns:1fr}}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9c2d8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.big{font-size:clamp(42px,7vw,68px);font-weight:800;line-height:1}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #ffb340;cursor:pointer}
.row.sel{outline:2px solid #ffb340}
.row.critical,.row.avoid{border-left-color:#ff5a5a}.row.alert,.row.caution{border-left-color:#ffb340}
.row.attention{border-left-color:#facc15}.row.normal,.row.proceed{border-left-color:#34d399}
.bar{height:12px;border-radius:99px;background:rgba(255,255,255,.15);overflow:hidden;margin-top:8px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#ffb340,#ff8a3d)}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050b13;color:#eef6ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#ffb340,#ff8a3d);color:#081018;cursor:pointer;margin-top:12px}
.note{color:#93aec4;font-size:14px;line-height:1.55;margin-top:16px}
ul.check{list-style:none;padding:0}ul.check li{padding:10px 14px;margin-top:8px;border-radius:14px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.1)}
ul.check li:before{content:"✓ ";color:#ffb340;font-weight:800}
.steps{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px}
.step{border-radius:22px;padding:18px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12)}
.step .n{width:44px;height:44px;border-radius:50%;display:grid;place-items:center;font-weight:800;font-size:20px;background:linear-gradient(135deg,#ffb340,#ff8a3d);color:#081018}
.matrix{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:14px}
.risk{border-radius:22px;padding:18px;background:rgba(255,255,255,.06);border:2px solid #666}
.risk.red{border-color:#ff5a5a}.risk.amber{border-color:#ffb340}.risk.green{border-color:#34d399}
.risk b{font-size:40px;display:block;margin-top:6px}
svg.hero{width:100%;height:auto;display:block}
.chips{display:flex;flex-wrap:wrap;gap:8px}.chip{border:1px solid rgba(255,255,255,.2);background:rgba(255,255,255,.07);color:#eef6ff;border-radius:999px;padding:8px 14px;cursor:pointer;font-weight:700}
.chip.on{background:linear-gradient(90deg,#ffb340,#ff8a3d);color:#081018;border-color:transparent}
</style></head>
<body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1076</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="steps"></h2><div class="steps">
<div class="step"><div class="n">1</div><h3 data-i18n="step1"></h3><p class="note" data-i18n="step1t"></p></div>
<div class="step"><div class="n">2</div><h3 data-i18n="step2"></h3><p class="note" data-i18n="step2t"></p></div>
<div class="step"><div class="n">3</div><h3 data-i18n="step3"></h3><p class="note" data-i18n="step3t"></p></div></div>
<div style="display:flex;flex-wrap:wrap;gap:18px;align-items:center;margin-top:18px">
<div class="big" id="decision">–</div>
<div style="flex:1;min-width:220px"><span data-i18n="decision"></span> · <span data-i18n="score"></span> <b id="score">–</b>/100
<div class="bar"><i id="scorebar" style="width:0%"></i></div>
<p class="note"><span data-i18n="signlist"></span>: <span id="signs">–</span></p></div></div></section>
<section class="card"><h2 data-i18n="bytype"></h2><div class="chips" id="types"></div>
<p class="note"><span data-i18n="interval"></span> <b id="interval">–</b> <span data-i18n="months"></span></p>
<ul class="check" id="checks"></ul></section>
<section class="card"><h2 data-i18n="tryit"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en":{"title":"Bridge Guide","subtitle":"Practical guidance for crossing and preventive maintenance by bridge type, with warning signs — private and offline.","decision":"Crossing decision","score":"Risk score","steps":"Three steps before crossing","step1":"Observe","step1t":"Look for warning signs: cracks, rust, sagging, loose railings.","step2":"Weigh","step2t":"Consider weather, load and who is crossing with you.","step3":"Decide","step3t":"Proceed, take caution, or avoid and report what you saw.","bytype":"Preventive maintenance by type","interval":"every","months":"months","signlist":"Warning signs seen","tryit":"Guide my crossing","tryhint":"Paste JSON like the example ({\"bridge_type\":\"cable-stayed\",\"signs\":[...],\"crossing\":\"vehicle\",\"weather\":\"wind\"}) and get guidance locally.","analyze":"Get guidance","proceed":"proceed","caution":"caution","avoid":"avoid","limits":"Honest limits: general practical guidance from the signs you report. It does not replace structural inspection, official signage or the responsible authority; when in doubt, do not cross and report the signs.","ok":"Guidance updated.","err":"Invalid JSON or options.","suspension":"Suspension","arch":"Arch","beam":"Beam","cable_stayed":"Cable-stayed","truss":"Truss","cables":"Inspect cables and anchorages","deck":"Check deck joints and drainage","bearings":"Check bearings and movement","paint":"Touch up protective paint","arch_ribs":"Inspect arch ribs and hangers","masonry":"Check masonry joints and weep holes","scour":"Check scour at foundations","vegetation":"Clear vegetation from joints","beams":"Inspect beams and girders","bearings2":"Check bearings and expansion joints","guardrails":"Check guardrails and signage","lighting":"Test lighting and reflectors","truss_nodes":"Inspect truss nodes and gussets","bolts":"Torque-check bolts and rivets","corrosion":"Treat corrosion spots","walkway":"Check walkway and handrails","towers":"Inspect towers and saddles","dampers":"Check dampers and guides","exposed_rebar":"Exposed rebar","sagging":"Visible sagging","cracks":"Structural cracks","rust_stains":"Rust stains","cracked_asphalt":"Cracked asphalt","loose_railing":"Loose railing","flooding":"Water over the deck","ice":"Ice on the deck"},"pt":{"title":"Guia de Pontes","subtitle":"Orientação prática de travessia e manutenção preventiva por tipo de ponte, com sinais de alerta — privado e offline.","decision":"Decisão de travessia","score":"Pontuação de risco","steps":"Três passos antes de atravessar","step1":"Observar","step1t":"Procure sinais de alerta: fissuras, ferrugem, flecha, guarda-corpo solto.","step2":"Ponderar","step2t":"Considere clima, carga e quem atravessa com você.","step3":"Decidir","step3t":"Atravesse, tenha cautela ou evite e relate o que viu.","bytype":"Manutenção preventiva por tipo","interval":"a cada","months":"meses","signlist":"Sinais de alerta vistos","tryit":"Oriente minha travessia","tryhint":"Cole JSON como o exemplo ({\"bridge_type\":\"cable-stayed\",\"signs\":[...],\"crossing\":\"vehicle\",\"weather\":\"wind\"}) e receba orientação localmente.","analyze":"Receber orientação","proceed":"atravessar","caution":"cautela","avoid":"evitar","limits":"Limites honestos: orientação prática geral a partir dos sinais que você relata. Não substitui inspeção estrutural, sinalização oficial nem o órgão responsável; na dúvida, não atravesse e relate os sinais.","ok":"Orientação atualizada.","err":"JSON ou opções inválidas.","suspension":"Suspensa","arch":"Arco","beam":"Viga","cable_stayed":"Estaiada","truss":"Treliça","cables":"Inspecionar cabos e ancoragens","deck":"Verificar juntas do tabuleiro e drenagem","bearings":"Verificar aparelhos de apoio e movimentação","paint":"Retocar pintura de proteção","arch_ribs":"Inspecionar arcos e pendurais","masonry":"Verificar juntas da alvenaria e drenos","scour":"Verificar erosão nas fundações","vegetation":"Limpar vegetação das juntas","beams":"Inspecionar vigas e longarinas","bearings2":"Verificar apoios e juntas de dilatação","guardrails":"Verificar defensas e sinalização","lighting":"Testar iluminação e refletores","truss_nodes":"Inspecionar nós e chapas da treliça","bolts":"Conferir torque de parafusos e rebites","corrosion":"Tratar pontos de corrosão","walkway":"Verificar passarela e corrimãos","towers":"Inspecionar torres e selas","dampers":"Verificar amortecedores e guias","exposed_rebar":"Armadura exposta","sagging":"Flecha visível","cracks":"Fissuras estruturais","rust_stains":"Manchas de ferrugem","cracked_asphalt":"Asfalto trincado","loose_railing":"Guarda-corpo solto","flooding":"Água sobre o tabuleiro","ice":"Gelo no tabuleiro"},"es":{"title":"Guía de Puentes","subtitle":"Orientación práctica de cruce y mantenimiento preventivo por tipo de puente, con señales de alerta — privado y sin conexión.","decision":"Decisión de cruce","score":"Puntuación de riesgo","steps":"Tres pasos antes de cruzar","step1":"Observar","step1t":"Busca señales de alerta: grietas, óxido, flecha, barandilla suelta.","step2":"Ponderar","step2t":"Considera clima, carga y quién cruza contigo.","step3":"Decidir","step3t":"Cruza, ten cautela o evita y reporta lo que viste.","bytype":"Mantenimiento preventivo por tipo","interval":"cada","months":"meses","signlist":"Señales de alerta vistas","tryit":"Guía mi cruce","tryhint":"Pega JSON como el ejemplo ({\"bridge_type\":\"cable-stayed\",\"signs\":[...],\"crossing\":\"vehicle\",\"weather\":\"wind\"}) y recibe orientación localmente.","analyze":"Recibir orientación","proceed":"cruzar","caution":"cautela","avoid":"evitar","limits":"Límites honestos: orientación práctica general desde las señales que reportas. No sustituye la inspección estructural, la señalización oficial ni al organismo responsable; ante la duda, no cruces y reporta las señales.","ok":"Orientación actualizada.","err":"JSON u opciones no válidas.","suspension":"Colgante","arch":"Arco","beam":"Viga","cable_stayed":"Atirantado","truss":"Celosía","cables":"Inspeccionar cables y anclajes","deck":"Revisar juntas del tablero y drenaje","bearings":"Revisar apoyos y movimiento","paint":"Retocar pintura de protección","arch_ribs":"Inspeccionar arcos y péndolas","masonry":"Revisar juntas de mampostería y drenajes","scour":"Revisar erosión en cimentaciones","vegetation":"Limpiar vegetación de las juntas","beams":"Inspeccionar vigas y largueros","bearings2":"Revisar apoyos y juntas de dilatación","guardrails":"Revisar defensas y señalización","lighting":"Probar iluminación y reflectores","truss_nodes":"Inspeccionar nudos y cartelas de la celosía","bolts":"Verificar torque de pernos y remaches","corrosion":"Tratar puntos de corrosión","walkway":"Revisar pasarela y barandillas","towers":"Inspeccionar torres y sillas","dampers":"Revisar amortiguadores y guías","exposed_rebar":"Armadura expuesta","sagging":"Flecha visible","cracks":"Grietas estructurales","rust_stains":"Manchas de óxido","cracked_asphalt":"Asfalto agrietado","loose_railing":"Barandilla suelta","flooding":"Agua sobre el tablero","ice":"Hielo en el tablero"}};
let lang=localStorage.getItem("ara1076-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
let selType=null;
function render(){const d=data,t=I18N[lang];
 if(!selType)selType=d.bridge_type;
 document.getElementById("decision").textContent=t[d.decision];
 document.getElementById("score").textContent=d.risk_score;
 document.getElementById("scorebar").style.width=Math.min(100,d.risk_score)+"%";
 document.getElementById("signs").textContent=d.signs.map(s=>t[s]).join(" · ")||"—";
 document.getElementById("types").innerHTML=d.guides.map(g=>
  '<button class="chip'+(g.type===selType?" on":"")+'" data-type="'+g.type+'">'+t[g.type.replace("-","_")]+'</button>').join("");
 document.querySelectorAll("[data-type]").forEach(b=>b.onclick=()=>{selType=b.dataset.type;render();});
 const g=d.guides.find(x=>x.type===selType)||d.guides[0];
 document.getElementById("interval").textContent=g.interval_months;
 document.getElementById("checks").innerHTML=g.checks.map(c=>"<li>"+t[c]+"</li>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1076-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/guide",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"bridge_type": "cable-stayed", "signs": ["rust_stains", "cracked_asphalt"], "crossing": "vehicle", "weather": "wind"},null,2);
apply();
</script></body></html>`
