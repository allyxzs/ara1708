package main

// Trilingual page for ARA 1708 (EN default, PT, ES) — bike frame angles.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1708 — Bike Fit Notebook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 10% -10%,#155e75,transparent),radial-gradient(800px 500px at 110% 110%,#082f3a,transparent),#03141b;color:#ecfeff}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px);flex-wrap:wrap}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#cffafe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#38bdf8);color:#082f3a}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#a5f3fc;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:28px;padding:24px;margin-top:18px;backdrop-filter:blur(14px)}
.hero{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:20px;align-items:center}
.bike{width:100%;height:auto;display:block}
.big{font-size:76px;font-weight:800;line-height:1}.big small{font-size:22px;color:#67e8f9}
.spec{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:12px;margin-top:16px}
.spec div{background:rgba(255,255,255,.07);border-radius:18px;padding:14px}.spec span{color:#67e8f9;font-size:12px;font-weight:800;letter-spacing:.07em;text-transform:uppercase}.spec b{display:block;font-size:24px;margin-top:4px}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:14px 18px;border-radius:18px;background:rgba(255,255,255,.06);margin-top:10px;cursor:pointer;border:1px solid transparent}
.row.sel{border-color:#22d3ee}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#04141a;color:#ecfeff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:13px 26px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#38bdf8);color:#082f3a;cursor:pointer;margin-top:12px}
.note{color:#a5f3fc;font-size:14px;line-height:1.55;margin-top:16px}
ul{line-height:1.8}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1708</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><div class="hero">
<svg class="bike" viewBox="0 0 520 340" aria-hidden="true">
<circle cx="110" cy="250" r="78" fill="none" stroke="#e0f7ff" stroke-width="7"/>
<circle cx="420" cy="250" r="78" fill="none" stroke="#e0f7ff" stroke-width="7"/>
<path d="M110 250 L225 110 L375 128 L420 250 L262 250 Z" fill="none" stroke="#22d3ee" stroke-width="9" stroke-linejoin="round"/>
<path d="M225 110 L262 250" stroke="rgba(255,255,255,.75)" stroke-width="7"/>
<path d="M195 96 L258 96 M360 104 L420 104" stroke="#fff" stroke-width="9" stroke-linecap="round"/>
<path d="M262 250 m-58 0 a58 58 0 0 1 44 -38" fill="none" stroke="#facc15" stroke-width="6"/>
<text id="kneeangle" x="215" y="228" fill="#facc15" font-size="30" font-weight="700">32°</text>
</svg>
<div><div class="big"><span id="score">–</span><small> / 100</small></div>
<p class="note" id="setupname"></p>
<h3 data-i18n="recommendations"></h3><ul id="recs"></ul></div>
</div>
<div class="spec" id="spec"></div>
</section>
<section class="card"><h2 data-i18n="setups"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
en:{title:"Bike Fit Notebook",subtitle:"Frame angles, saddle height against the LeMond estimate and a comfort log per setup — private and offline.",setups:"Logged setups, best first",try:"Score your setups",tryhint:"Paste JSON like the example ({\"measurements\":[...]}) with mm measurements and comfort 1–10.",analyze:"Score setups",limits:"Honest limits: rule-of-thumb checks (LeMond formula, common 25–35° knee window). It does not replace a professional bike fit or medical guidance; change one thing at a time and stop if you feel pain.",recommendations:"Adjustments",saddle:"Saddle height",target:"LeMond target",delta:"Delta",reach:"Reach",stack:"Stack",knee:"Knee angle",comfort:"Comfort",raise_saddle:"Raise the saddle in 3–5 mm steps",lower_saddle:"Lower the saddle in 3–5 mm steps",knee_too_bent:"Knee too bent — check saddle height and setback",knee_too_straight:"Knee too straight — check saddle height",knee_ok:"Knee angle inside the common window",shorten_reach:"Comfort is low — try a shorter reach / higher stack",keep_setup:"Keep this setup and log comfort after long rides",log_comfort:"Log comfort after each ride before changing more",ok:"Setups scored.",err:"Invalid JSON or measurements out of range."},
pt:{title:"Caderno de Bike Fit",subtitle:"Ângulos do quadro, altura do selim contra a estimativa LeMond e registro de conforto por configuração — privado e offline.",setups:"Configurações registradas, melhor primeiro",try:"Pontue suas configurações",tryhint:"Cole JSON como o exemplo ({\"measurements\":[...]}) com medidas em mm e conforto 1–10.",analyze:"Pontuar configurações",limits:"Limites honestos: conferências de regra prática (fórmula de LeMond, janela comum do joelho de 25–35°). Não substitui bike fit profissional nem orientação médica; mude uma coisa de cada vez e pare se sentir dor.",recommendations:"Ajustes",saddle:"Altura do selim",target:"Alvo LeMond",delta:"Diferença",reach:"Alcance",stack:"Stack",knee:"Ângulo do joelho",comfort:"Conforto",raise_saddle:"Suba o selim em passos de 3–5 mm",lower_saddle:"Baixe o selim em passos de 3–5 mm",knee_too_bent:"Joelho dobrado demais — confira altura e recuo do selim",knee_too_straight:"Joelho esticado demais — confira a altura do selim",knee_ok:"Ângulo do joelho dentro da janela comum",shorten_reach:"Conforto baixo — tente alcance menor / stack maior",keep_setup:"Mantenha esta configuração e registre o conforto em pedais longos",log_comfort:"Registre o conforto após cada pedal antes de mudar mais",ok:"Configurações pontuadas.",err:"JSON inválido ou medidas fora da faixa."},
es:{title:"Cuaderno de Bike Fit",subtitle:"Ángulos del cuadro, altura del sillín contra la estimación LeMond y registro de comodidad por configuración — privado y sin conexión.",setups:"Configuraciones registradas, mejor primero",try:"Puntúa tus configuraciones",tryhint:"Pega JSON como el ejemplo ({\"measurements\":[...]}) con medidas en mm y comodidad 1–10.",analyze:"Puntuar configuraciones",limits:"Límites honestos: controles de regla práctica (fórmula de LeMond, ventana común de rodilla de 25–35°). No sustituye un bike fit profesional ni la orientación médica; cambia una cosa cada vez y detente si sientes dolor.",recommendations:"Ajustes",saddle:"Altura del sillín",target:"Objetivo LeMond",delta:"Diferencia",reach:"Alcance",stack:"Stack",knee:"Ángulo de rodilla",comfort:"Comodidad",raise_saddle:"Sube el sillín en pasos de 3–5 mm",lower_saddle:"Baja el sillín en pasos de 3–5 mm",knee_too_bent:"Rodilla demasiado doblada — revisa altura y retroceso del sillín",knee_too_straight:"Rodilla demasiado estirada — revisa la altura del sillín",knee_ok:"Ángulo de rodilla dentro de la ventana común",shorten_reach:"Comodidad baja — prueba alcance menor / stack mayor",keep_setup:"Mantén esta configuración y registra la comodidad en salidas largas",log_comfort:"Registra la comodidad tras cada salida antes de cambiar más",ok:"Configuraciones puntuadas.",err:"JSON no válido o medidas fuera de rango."}};
let lang=localStorage.getItem("ara1708-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang],r=data.reports[sel];
 document.getElementById("score").textContent=r.score.toFixed(0);
 document.getElementById("setupname").textContent=r.name;
 document.getElementById("kneeangle").textContent=r.knee_angle_deg.toFixed(0)+"°";
 document.getElementById("recs").innerHTML=r.recommendations.map(x=>"<li>"+t[x]+"</li>").join("");
 const spec=[[t.saddle,r.saddle_height_mm+" mm"],[t.target,r.target_saddle_mm+" mm"],[t.delta,(r.saddle_delta_mm>0?"+":"")+r.saddle_delta_mm+" mm"],[t.reach,r.reach_mm+" mm"],[t.stack,r.stack_mm+" mm"],[t.knee,r.knee_angle_deg+"°"],[t.comfort,r.comfort+" / 10"]];
 document.getElementById("spec").innerHTML=spec.map(s=>"<div><span>"+s[0]+"</span><b>"+s[1]+"</b></div>").join("");
 document.getElementById("rows").innerHTML=data.reports.map((x,i)=>'<div class="row'+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+x.name+'</strong><span>'+x.score.toFixed(0)+" / 100 · "+t.knee+" "+x.knee_angle_deg+"° · "+t.comfort+" "+x.comfort+"</span></div>").join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1708-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({measurements:[{name:"Road A",inseam_mm:840,saddle_height_mm:742,saddle_setback_mm:62,reach_mm:385,stack_mm:565,crank_mm:172.5,knee_angle_deg:32,comfort:9}]},null,2);
apply();
</script></body></html>
`
