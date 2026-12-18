package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Beans and Legumes Planner · ara1912</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#4ade8033,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#4ade80}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#4ade80;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#4ade80;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#4ade80;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#4ade80;border:1.5px solid #4ade80;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#4ade8014;border:1px solid #4ade8055;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:#4ade80;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:1fr;gap:18px}.hero{text-align:center}.form{grid-template-columns:repeat(auto-fit,minmax(170px,1fr))!important}
</style></head><body>
<header><div><h1><span class="num">ara1912</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="320" height="200" role="img" aria-label="hero"><path d="M18 96 a52 44 0 0 0 104 0 z" fill="#1b2637" stroke="#4ade80" stroke-width="4"/><ellipse cx="38" cy="88" rx="8" ry="6" fill="#4ade80" opacity="0.85" transform="rotate(-30 38 88)"/><ellipse cx="51" cy="79" rx="8" ry="6" fill="#4ade80" opacity="0.85" transform="rotate(-18 51 79)"/><ellipse cx="64" cy="88" rx="8" ry="6" fill="#4ade80" opacity="0.85" transform="rotate(-6 64 88)"/><ellipse cx="77" cy="79" rx="8" ry="6" fill="#4ade80" opacity="0.85" transform="rotate(6 77 79)"/><ellipse cx="90" cy="88" rx="8" ry="6" fill="#4ade80" opacity="0.85" transform="rotate(18 90 88)"/><ellipse cx="103" cy="79" rx="8" ry="6" fill="#4ade80" opacity="0.85" transform="rotate(30 103 79)"/><rect x="44" y="146" width="52" height="8" rx="4" fill="#4ade80" opacity="0.6"/><path d="M108 96 a52 44 0 0 0 104 0 z" fill="#1b2637" stroke="#f59e0b" stroke-width="4"/><ellipse cx="128" cy="88" rx="8" ry="6" fill="#f59e0b" opacity="0.85" transform="rotate(-30 128 88)"/><ellipse cx="141" cy="79" rx="8" ry="6" fill="#f59e0b" opacity="0.85" transform="rotate(-18 141 79)"/><ellipse cx="154" cy="88" rx="8" ry="6" fill="#f59e0b" opacity="0.85" transform="rotate(-6 154 88)"/><ellipse cx="167" cy="79" rx="8" ry="6" fill="#f59e0b" opacity="0.85" transform="rotate(6 167 79)"/><ellipse cx="180" cy="88" rx="8" ry="6" fill="#f59e0b" opacity="0.85" transform="rotate(18 180 88)"/><ellipse cx="193" cy="79" rx="8" ry="6" fill="#f59e0b" opacity="0.85" transform="rotate(30 193 79)"/><rect x="134" y="146" width="52" height="8" rx="4" fill="#f59e0b" opacity="0.6"/><path d="M198 96 a52 44 0 0 0 104 0 z" fill="#1b2637" stroke="#e7e5e4" stroke-width="4"/><ellipse cx="218" cy="88" rx="8" ry="6" fill="#e7e5e4" opacity="0.85" transform="rotate(-30 218 88)"/><ellipse cx="231" cy="79" rx="8" ry="6" fill="#e7e5e4" opacity="0.85" transform="rotate(-18 231 79)"/><ellipse cx="244" cy="88" rx="8" ry="6" fill="#e7e5e4" opacity="0.85" transform="rotate(-6 244 88)"/><ellipse cx="257" cy="79" rx="8" ry="6" fill="#e7e5e4" opacity="0.85" transform="rotate(6 257 79)"/><ellipse cx="270" cy="88" rx="8" ry="6" fill="#e7e5e4" opacity="0.85" transform="rotate(18 270 88)"/><ellipse cx="283" cy="79" rx="8" ry="6" fill="#e7e5e4" opacity="0.85" transform="rotate(30 283 79)"/><rect x="224" y="146" width="52" height="8" rx="4" fill="#e7e5e4" opacity="0.6"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Beans and Legumes Planner", "subtitle": "Soaking, pressure cooking and seasoning planner", "hero": "Bowls of every bean in the pantry", "run": "Plan the pot", "demo": "Load demo", "result": "Pot plan", "note": "Never overfill a pressure cooker; follow its manual.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_legume": "Legume", "f_dry_g": "Dry weight (g)", "f_soak_hours": "Soak (hours)", "f_altitude_m": "Altitude (m)", "opt_black_beans": "Black beans", "opt_carioca": "Carioca beans", "opt_chickpeas": "Chickpeas", "opt_lentils": "Lentils", "opt_soybeans": "Soybeans", "opt_split_peas": "Split peas", "r_soak_water_ml": "Soak water (ml)", "r_cook_water_ml": "Cooking water (ml)", "r_pressure_min": "Pressure (min)", "r_salt_g": "Salt (g)", "r_cooked_g": "Cooked weight (g)", "r_servings": "Servings", "r_warnings": "Warnings", "w_short_soak": "Short soak: expect longer, uneven cooking.", "w_no_soak_needed": "This legume needs no soak.", "w_discard_soak": "Discard the soak water and rinse before cooking.", "w_altitude": "Altitude adds pressure time; check tenderness before serving."}, "pt": {"title": "Beans and Legumes Planner", "subtitle": "Planejador de molho, pressão e tempero de leguminosas", "hero": "Tigelas de cada feijão da despensa", "run": "Planejar a panela", "demo": "Carregar demo", "result": "Plano da panela", "note": "Nunca encha demais a panela de pressão; siga o manual.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_legume": "Leguminosa", "f_dry_g": "Peso seco (g)", "f_soak_hours": "Molho (horas)", "f_altitude_m": "Altitude (m)", "opt_black_beans": "Feijão preto", "opt_carioca": "Feijão carioca", "opt_chickpeas": "Grão-de-bico", "opt_lentils": "Lentilha", "opt_soybeans": "Soja", "opt_split_peas": "Ervilha partida", "r_soak_water_ml": "Água do molho (ml)", "r_cook_water_ml": "Água de cozimento (ml)", "r_pressure_min": "Pressão (min)", "r_salt_g": "Sal (g)", "r_cooked_g": "Peso cozido (g)", "r_servings": "Porções", "r_warnings": "Alertas", "w_short_soak": "Molho curto: cozimento mais longo e desigual.", "w_no_soak_needed": "Esta leguminosa não precisa de molho.", "w_discard_soak": "Descarte a água do molho e enxágue antes de cozinhar.", "w_altitude": "A altitude aumenta o tempo de pressão; confira a maciez."}, "es": {"title": "Beans and Legumes Planner", "subtitle": "Planificador de remojo, presión y sazón de legumbres", "hero": "Cuencos de cada frijol de la despensa", "run": "Planificar la olla", "demo": "Cargar demo", "result": "Plan de la olla", "note": "Nunca llenes de más la olla a presión; sigue su manual.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_legume": "Legumbre", "f_dry_g": "Peso seco (g)", "f_soak_hours": "Remojo (horas)", "f_altitude_m": "Altitud (m)", "opt_black_beans": "Frijol negro", "opt_carioca": "Frijol carioca", "opt_chickpeas": "Garbanzos", "opt_lentils": "Lentejas", "opt_soybeans": "Soja", "opt_split_peas": "Guisantes partidos", "r_soak_water_ml": "Agua de remojo (ml)", "r_cook_water_ml": "Agua de cocción (ml)", "r_pressure_min": "Presión (min)", "r_salt_g": "Sal (g)", "r_cooked_g": "Peso cocido (g)", "r_servings": "Porciones", "r_warnings": "Avisos", "w_short_soak": "Remojo corto: cocción más larga y desigual.", "w_no_soak_needed": "Esta legumbre no necesita remojo.", "w_discard_soak": "Descarta el agua de remojo y enjuaga antes de cocer.", "w_altitude": "La altitud añade tiempo a presión; comprueba la ternura."}};
var FIELDS=[{"id": "legume", "type": "select", "options": ["black_beans", "carioca", "chickpeas", "lentils", "soybeans", "split_peas"], "default": "black_beans"}, {"id": "dry_g", "type": "number", "options": null, "default": 500}, {"id": "soak_hours", "type": "number", "options": null, "default": 12}, {"id": "altitude_m", "type": "number", "options": null, "default": 0}];
var lang=localStorage.getItem("ara1912-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/beans",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1912-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
