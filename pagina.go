package main

// Trilingual page (EN default, PT, ES) — snowy road tracks.
const Page = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Winter Driving Planner · ARA 1872</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(1100px 520px at 85% -10%,#e2e8f033,transparent),radial-gradient(800px 420px at -10% 110%,#38bdf82e,transparent),#0a1018;color:#f1f5f9;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
.eyebrow{color:#e2e8f0;font-weight:800;letter-spacing:.18em;font-size:12px}
h1{margin:4px 0;font-size:clamp(28px,4.6vw,46px);line-height:1.05}
.slogan{color:#cbd5e1;font-size:clamp(15px,2vw,19px);max-width:640px}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);padding:5px;border-radius:999px;backdrop-filter:blur(8px)}
.langs button{border:0;background:transparent;color:#cbd5e1;padding:8px 16px;border-radius:999px;font-weight:800;cursor:pointer}
.langs button.on{background:#e2e8f0;color:#111827}
.hero{margin:22px 0;background:rgba(255,255,255,.045);border:1px solid rgba(255,255,255,.12);border-radius:30px;padding:16px;backdrop-filter:blur(10px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
.hero svg{width:100%;height:auto;display:block}.hot{cursor:pointer;transition:opacity .2s}.hot:hover{opacity:.75}.hot.sel{filter:drop-shadow(0 0 10px #e2e8f0)}
.pill{display:inline-block;margin-top:10px;padding:6px 14px;border-radius:999px;border:1px solid #e2e8f088;color:#e2e8f0;font-weight:700;font-size:13px;min-height:30px}
.grid{display:grid;grid-template-columns:1.35fr 1fr;gap:18px}
@media(max-width:820px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.05);border:1px solid rgba(255,255,255,.12);border-radius:30px;padding:20px;backdrop-filter:blur(10px)}
.card h2{margin:0 0 14px;font-size:19px}
.stats{display:flex;flex-wrap:wrap;gap:10px;margin-bottom:14px}
.stat{flex:1 1 120px;background:rgba(0,0,0,.28);border-radius:16px;padding:12px}
.stat b{display:block;font-size:26px;color:#e2e8f0;overflow-wrap:anywhere}.stat span{color:#94a3b8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.item{display:grid;grid-template-columns:minmax(110px,1fr) 2fr 64px;gap:10px;align-items:center;padding:8px 0;border-top:1px solid rgba(255,255,255,.07)}
.bar{height:12px;background:rgba(255,255,255,.09);border-radius:999px;overflow:hidden}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#38bdf8,#e2e8f0);border-radius:999px}
.item b{text-align:right;font-size:18px}
.field{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:center;padding:10px 0;border-top:1px solid rgba(255,255,255,.07)}
.inwrap{display:flex;align-items:center;gap:8px}.inwrap em{color:#94a3b8;font-style:normal;min-width:34px}
input{width:118px;padding:10px 12px;border-radius:12px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#fff;font-size:16px}
button.cta{width:100%;margin-top:16px;padding:15px;border:0;border-radius:999px;background:linear-gradient(90deg,#e2e8f0,#38bdf8);color:#111827;font-size:16px;font-weight:900;cursor:pointer}
.big{font-size:64px;font-weight:900;color:#e2e8f0;line-height:1}
.band{display:inline-block;padding:5px 14px;border-radius:999px;background:#e2e8f026;border:1px solid #e2e8f088;font-weight:800}
ul{margin:8px 0;padding-left:20px;color:#e2e8f0}li{margin:6px 0}
.deriv{display:flex;flex-wrap:wrap;gap:10px}.deriv div{flex:1 1 160px;background:rgba(0,0,0,.28);border-radius:16px;padding:12px}
.deriv b{display:block;font-size:26px;color:#38bdf8}
footer{color:#94a3b8;margin-top:22px;font-size:14px;line-height:1.55}
</style></head><body><div class="wrap">
<header><div><div class="eyebrow">ARA 1872 · 127.0.0.1:18720</div><h1 data-i18n="title"></h1>
<div class="slogan" data-i18n="slogan"></div></div>
<nav class="langs" aria-label="language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><svg viewBox="0 0 680 230" role="img" aria-label="snowy road tracks"><circle cx="10" cy="12" r="2" fill="#f8fafc" opacity=".85"/><circle cx="77" cy="53" r="3" fill="#f8fafc" opacity=".85"/><circle cx="144" cy="94" r="4" fill="#f8fafc" opacity=".85"/><circle cx="211" cy="25" r="2" fill="#f8fafc" opacity=".85"/><circle cx="278" cy="66" r="3" fill="#f8fafc" opacity=".85"/><circle cx="345" cy="107" r="4" fill="#f8fafc" opacity=".85"/><circle cx="412" cy="38" r="2" fill="#f8fafc" opacity=".85"/><circle cx="479" cy="79" r="3" fill="#f8fafc" opacity=".85"/><circle cx="546" cy="120" r="4" fill="#f8fafc" opacity=".85"/><circle cx="613" cy="51" r="2" fill="#f8fafc" opacity=".85"/><circle cx="20" cy="92" r="3" fill="#f8fafc" opacity=".85"/><circle cx="87" cy="23" r="4" fill="#f8fafc" opacity=".85"/><circle cx="154" cy="64" r="2" fill="#f8fafc" opacity=".85"/><circle cx="221" cy="105" r="3" fill="#f8fafc" opacity=".85"/><circle cx="288" cy="36" r="4" fill="#f8fafc" opacity=".85"/><circle cx="355" cy="77" r="2" fill="#f8fafc" opacity=".85"/><circle cx="422" cy="118" r="3" fill="#f8fafc" opacity=".85"/><circle cx="489" cy="49" r="4" fill="#f8fafc" opacity=".85"/><circle cx="556" cy="90" r="2" fill="#f8fafc" opacity=".85"/><circle cx="623" cy="21" r="3" fill="#f8fafc" opacity=".85"/><circle cx="30" cy="62" r="4" fill="#f8fafc" opacity=".85"/><circle cx="97" cy="103" r="2" fill="#f8fafc" opacity=".85"/><circle cx="164" cy="34" r="3" fill="#f8fafc" opacity=".85"/><circle cx="231" cy="75" r="4" fill="#f8fafc" opacity=".85"/><circle cx="298" cy="116" r="2" fill="#f8fafc" opacity=".85"/><circle cx="365" cy="47" r="3" fill="#f8fafc" opacity=".85"/><path d="M0 230 L270 120 H410 L680 230 Z" fill="rgba(226,232,240,.14)"/><path d="M250 230 L322 122 M430 230 L358 122" stroke="#38bdf8" stroke-width="9" stroke-dasharray="4 14" fill="none"/><path d="M340 230 L340 124" stroke="#f8fafc" stroke-width="6" stroke-dasharray="26 20"/><g class="hot" data-label="Pine"><path d="M90 190 L122 96 L154 190 Z" fill="#134e4a"/><rect x="116" y="190" width="12" height="26" fill="#78350f"/></g><g class="hot" data-label="Pine"><path d="M526 190 L558 96 L590 190 Z" fill="#134e4a"/><rect x="552" y="190" width="12" height="26" fill="#78350f"/></g></svg><span class="pill" id="selPill">—</span></section>
<main class="grid">
<section class="card" id="demoCard"><h2 data-i18n="demo"></h2><div class="stats" id="stats"></div><div id="items"></div></section>
<section class="card"><h2 data-i18n="form"></h2><p data-i18n="desc" style="color:#cbd5e1"></p><label class="field"><span data-i18n="f_tempC"></span><span class="inwrap"><input type="number" id="in_tempC" value="-4" min="-40" max="25" step="any"><em>°C</em></span></label><label class="field"><span data-i18n="f_snowDepthCm"></span><span class="inwrap"><input type="number" id="in_snowDepthCm" value="6" min="0" max="80" step="any"><em>cm</em></span></label><label class="field"><span data-i18n="f_tireGripPct"></span><span class="inwrap"><input type="number" id="in_tireGripPct" value="80" min="0" max="100" step="any"><em>%</em></span></label><label class="field"><span data-i18n="f_fuelPct"></span><span class="inwrap"><input type="number" id="in_fuelPct" value="75" min="0" max="100" step="any"><em>%</em></span></label><label class="field"><span data-i18n="f_daylightHours"></span><span class="inwrap"><input type="number" id="in_daylightHours" value="7" min="0" max="24" step="any"><em>h</em></span></label>
<button class="cta" id="calc" data-i18n="calc"></button>
<h2 style="margin-top:22px" data-i18n="result"></h2><div id="out"></div></section>
</main>
<footer><p data-i18n="privacy"></p><p><b data-i18n="limits"></b>: <span data-i18n="limitsText"></span></p></footer>
</div><script>
var I18N={"en": {"demo": "Demo comparison", "form": "Your plan", "calc": "Calculate score", "result": "Result", "score": "Score", "excellent": "Excellent", "good": "Good", "watch": "Watch", "risky": "Risky", "recs": "Recommendations", "derived": "Key numbers", "best": "Best", "worst": "Weakest", "average": "Average", "items": "items", "selected": "Selected", "privacy": "Local and private: runs only on 127.0.0.1, no account, no telemetry, no external network.", "limits": "Honest limits", "loading": "Loading demo…", "error": "Please check the values and try again.", "none": "No weak points — keep the margins.", "band": "Band", "points": "pts", "title": "Winter Driving Planner", "slogan": "Snow depth, grip and daylight — plan the white road before it plans you.", "desc": "Assess a winter drive from temperature, snow depth, tire grip, fuel level and daylight hours; compare fictional routes and estimate stopping distance on snow plus a prudent speed ceiling.", "limitsText": "Weather and road closures change fast — follow official road-condition and weather services, carry chains where required, and never let a score override local warnings.", "f_tempC": "Air temperature", "r_tempC": "Avoid deep-cold starts below −12 °C", "f_snowDepthCm": "Snow on road", "r_snowDepthCm": "Wait for plows when snow passes 25 cm", "f_tireGripPct": "Tire grip (winter set)", "r_tireGripPct": "Fit proper winter tires for grip above 90%", "f_fuelPct": "Fuel level", "r_fuelPct": "Keep the tank above half in winter", "f_daylightHours": "Daylight available", "r_daylightHours": "Drive the snowy leg in daylight", "d1": "Stopping distance at 50 km/h on snow", "d2": "Prudent speed ceiling"}, "pt": {"demo": "Comparação da demo", "form": "Seu plano", "calc": "Calcular pontuação", "result": "Resultado", "score": "Pontuação", "excellent": "Excelente", "good": "Bom", "watch": "Atenção", "risky": "Arriscado", "recs": "Recomendações", "derived": "Números-chave", "best": "Melhor", "worst": "Mais fraco", "average": "Média", "items": "itens", "selected": "Selecionado", "privacy": "Local e privado: roda só em 127.0.0.1, sem conta, sem telemetria, sem rede externa.", "limits": "Limites honestos", "loading": "Carregando demo…", "error": "Confira os valores e tente de novo.", "none": "Sem pontos fracos — mantenha as margens.", "band": "Faixa", "points": "pts", "title": "Winter Driving Planner", "slogan": "Profundidade da neve, aderência e luz do dia — planeje a estrada branca antes que ela planeje você.", "desc": "Avalie uma viagem de inverno a partir de temperatura, profundidade da neve, aderência dos pneus, nível de combustível e horas de luz; compare rotas fictícias e estime distância de parada na neve e um teto de velocidade prudente.", "limitsText": "Clima e interdições mudam rápido — siga serviços oficiais de condições da via e meteorologia, leve correntes onde exigido e nunca deixe uma pontuação passar por cima de alertas locais.", "f_tempC": "Temperatura do ar", "r_tempC": "Evite partidas em frio intenso abaixo de −12 °C", "f_snowDepthCm": "Neve na pista", "r_snowDepthCm": "Espere as máquinas limpa-neve acima de 25 cm", "f_tireGripPct": "Aderência dos pneus", "r_tireGripPct": "Use pneus de inverno para aderência acima de 90%", "f_fuelPct": "Nível de combustível", "r_fuelPct": "Mantenha o tanque acima da metade no inverno", "f_daylightHours": "Luz do dia disponível", "r_daylightHours": "Faça o trecho com neve durante o dia", "d1": "Distância de parada a 50 km/h na neve", "d2": "Teto de velocidade prudente"}, "es": {"demo": "Comparación de la demo", "form": "Su plan", "calc": "Calcular puntuación", "result": "Resultado", "score": "Puntuación", "excellent": "Excelente", "good": "Bueno", "watch": "Atención", "risky": "Arriesgado", "recs": "Recomendaciones", "derived": "Cifras clave", "best": "Mejor", "worst": "Más débil", "average": "Promedio", "items": "ítems", "selected": "Seleccionado", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin cuenta, sin telemetría, sin red externa.", "limits": "Límites honestos", "loading": "Cargando demo…", "error": "Revise los valores e inténtelo de nuevo.", "none": "Sin puntos débiles — mantenga los márgenes.", "band": "Nivel", "points": "pts", "title": "Winter Driving Planner", "slogan": "Profundidad de nieve, agarre y luz diurna — planifique la carretera blanca antes de que ella lo planifique a usted.", "desc": "Evalúe un viaje de invierno según temperatura, profundidad de nieve, agarre de neumáticos, nivel de combustible y horas de luz; compare rutas ficticias y estime distancia de frenado en nieve y un techo de velocidad prudente.", "limitsText": "El clima y los cierres viales cambian rápido — siga servicios oficiales de estado vial y meteorología, lleve cadenas donde se exija y nunca deje que una puntuación pase por encima de alertas locales.", "f_tempC": "Temperatura del aire", "r_tempC": "Evite arranques en frío intenso bajo −12 °C", "f_snowDepthCm": "Nieve en la calzada", "r_snowDepthCm": "Espere las máquinas quitanieves sobre 25 cm", "f_tireGripPct": "Agarre de neumáticos", "r_tireGripPct": "Use neumáticos de invierno para agarre sobre 90%", "f_fuelPct": "Nivel de combustible", "r_fuelPct": "Mantenga el tanque sobre la mitad en invierno", "f_daylightHours": "Luz diurna disponible", "r_daylightHours": "Haga el tramo con nieve de día", "d1": "Distancia de frenado a 50 km/h en nieve", "d2": "Techo de velocidad prudente"}};var KEYS=["tempC", "snowDepthCm", "tireGripPct", "fuelPct", "daylightHours"];var UNITS=["m", "km/h"];var lang="en";
try{var saved=localStorage.getItem("ara1872-lang");if(saved&&I18N[saved])lang=saved;}catch(e){}
function t(k){return I18N[lang][k]||k;}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.getAttribute("data-i18n"));});
 document.querySelectorAll(".langs button").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-lang")===lang);});
 loadDemo();}
document.querySelectorAll(".langs button").forEach(function(b){b.addEventListener("click",function(){lang=b.getAttribute("data-lang");
 try{localStorage.setItem("ara1872-lang",lang);}catch(e){} apply();});});
document.querySelectorAll(".hot").forEach(function(el){el.addEventListener("click",function(){
 document.querySelectorAll(".hot").forEach(function(x){x.classList.remove("sel");});el.classList.add("sel");
 document.getElementById("selPill").textContent=t("selected")+": "+el.getAttribute("data-label");});});
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c];});}
function loadDemo(){fetch("/api/demo").then(function(r){return r.json();}).then(function(d){
 var s=d.summary;
 document.getElementById("stats").innerHTML=
  '<div class="stat"><b>'+s.average+'</b><span>'+t("average")+' / 100</span></div>'+
  '<div class="stat"><b>'+esc(s.best)+'</b><span>'+t("best")+'</span></div>'+
  '<div class="stat"><b>'+esc(s.worst)+'</b><span>'+t("worst")+'</span></div>';
 document.getElementById("items").innerHTML=d.items.map(function(it){
  return '<div class="item"><span>'+esc(it.name)+'</span><div class="bar"><i style="width:'+it.score+'%"></i></div><b>'+it.score+'</b></div>';}).join("");
}).catch(function(){document.getElementById("items").textContent=t("error");});}
document.getElementById("calc").addEventListener("click",function(){
 var body={};KEYS.forEach(function(k){body[k]=parseFloat(document.getElementById("in_"+k).value);});
 fetch("/api/assess",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)})
 .then(function(r){return r.json();}).then(function(d){
  if(d.error){document.getElementById("out").textContent=t("error")+" ("+d.error+")";return;}
  var recs=d.recommendations.length?d.recommendations.map(function(k){return "<li>"+esc(t("r_"+k))+"</li>";}).join(""):"<li>"+t("none")+"</li>";
  document.getElementById("out").innerHTML='<div class="big">'+d.score+'</div><span class="band">'+t(d.band)+'</span>'+
   '<h3>'+t("derived")+'</h3><div class="deriv"><div><b>'+d.derived[0]+" "+UNITS[0]+'</b><span>'+t("d1")+'</span></div>'+
   '<div><b>'+d.derived[1]+" "+UNITS[1]+'</b><span>'+t("d2")+'</span></div></div>'+
   '<h3>'+t("recs")+'</h3><ul>'+recs+'</ul>';
 }).catch(function(){document.getElementById("out").textContent=t("error");});});
apply();
</script></body></html>`
