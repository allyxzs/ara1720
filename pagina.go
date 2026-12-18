package main

// paginaHTML is the trilingual page (EN default, PT/ES), dark premium UI.
func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1720 · Recovery Score Notebook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 15% -10%,#4ade8033,transparent),radial-gradient(800px 480px at 95% 0%,#1e293b,transparent),#070b12;color:#e5edf7}
.wrap{max-width:1180px;margin:0 auto;padding:26px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(28px,4.5vw,46px);margin:4px 0}h1 .num{color:#4ade80}
.sub{color:#a8b8cc;max-width:720px;line-height:1.5}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#cbd5e1;padding:7px 14px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.active{background:#4ade80;color:#0b1017}
.layout{margin-top:20px}.layout{display:grid;grid-template-columns:minmax(260px,380px) 1fr;gap:20px}.hero{text-align:center}
.card{background:linear-gradient(160deg,rgba(255,255,255,.09),rgba(255,255,255,.03));border:1px solid rgba(255,255,255,.13);border-radius:24px;padding:22px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.35);margin-bottom:20px}
.hero-svg{width:min(320px,80vw);height:auto}.hero-svg.wide{width:min(640px,92vw)}
.stats{display:flex;flex-wrap:wrap;gap:10px;justify-content:center;margin-top:14px}
.stat{background:rgba(0,0,0,.28);border:1px solid #4ade8066;border-radius:16px;padding:10px 16px;min-width:104px}
.stat b{display:block;font-size:22px;color:#4ade80}.stat span{color:#a8b8cc;font-size:12px}
form{display:grid;gap:14px}.field{display:grid;gap:7px;font-weight:650;color:#dbe7f5}
select,input[type=number]{background:#0d1522;color:#e5edf7;border:1px solid rgba(255,255,255,.2);border-radius:13px;padding:11px 13px;font-size:16px;width:100%}
input[type=range]{flex:1;accent-color:#4ade80}.range-row{display:flex;gap:12px;align-items:center}
output{font-size:20px;font-weight:800;color:#4ade80;min-width:44px;text-align:right}
.checks{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:10px}
.check{display:flex;gap:10px;align-items:center;background:rgba(0,0,0,.25);border:1px solid rgba(255,255,255,.13);border-radius:14px;padding:11px 13px;cursor:pointer}
.check input{width:19px;height:19px;accent-color:#4ade80}
.actions{display:flex;flex-wrap:wrap;gap:10px}
button.primary,button#demo-btn{border-radius:999px;padding:12px 22px;font-weight:800;cursor:pointer;font-size:15px}
button.primary{background:#4ade80;color:#0b1017;border:0}
button#demo-btn{background:transparent;color:#e5edf7;border:1px solid rgba(255,255,255,.3)}
.result{display:grid;gap:10px}
.rrow{background:rgba(0,0,0,.28);border:1px solid rgba(255,255,255,.1);border-radius:16px;padding:12px 15px}
.rrow b{color:#4ade80;display:block;font-size:13px;text-transform:uppercase;letter-spacing:.06em;margin-bottom:4px}
.rrow .big{font-size:30px;font-weight:850}
.rrow ul{margin:4px 0;padding-left:19px;line-height:1.55}
.muted{color:#a8b8cc;line-height:1.55}
.warn{border-color:#4ade8088}
footer{color:#7d90a8;font-size:13px;text-align:center;margin-top:8px}
@media(max-width:820px){.layout,.grid2{grid-template-columns:1fr}}
</style></head>
<body><div class="wrap">
<header><div><div class="muted">ARA 1720 · 17xx Sport</div>
<h1><span class="num">1720</span> Recovery Score Notebook</h1>
<p class="sub" data-i18n="subtitle">A recovery battery gauge: sleep, soreness, stress and resting heart rate charged into one honest readiness number.</p></div>
<nav class="langs" aria-label="Language">
<button type="button" data-lang="en" class="active">EN</button>
<button type="button" data-lang="pt">PT</button>
<button type="button" data-lang="es">ES</button></nav></header>
<main class="layout"><section class="card hero"><svg viewBox="0 0 320 320" class="hero-svg" role="img" aria-label="recovery battery"><rect x="42" y="76" width="220" height="158" rx="26" fill="rgba(255,255,255,.05)" stroke="#4ade80" stroke-width="6"/><rect x="268" y="128" width="22" height="54" rx="8" fill="#4ade80"/><rect x="58" y="96" width="32" height="118" rx="9" fill="#4ade80" opacity="0.25"/><rect x="100" y="96" width="32" height="118" rx="9" fill="#4ade80" opacity="0.38"/><rect x="142" y="96" width="32" height="118" rx="9" fill="#4ade80" opacity="0.51"/><rect x="184" y="96" width="32" height="118" rx="9" fill="#4ade80" opacity="0.64"/><rect x="226" y="96" width="32" height="118" rx="9" fill="#4ade80" opacity="0.77"/><path d="M168 118 L138 168 H162 L146 204 L192 150 H166 Z" fill="#ecfdf5"/></svg>
<h2 data-i18n="heroTitle">Recovery battery gauge</h2>
<p class="muted" data-i18n="heroText">Charge the battery with sleep; soreness and stress drain it. Read it before you load it.</p>
<div class="stats"><div class="stat"><b>0–100</b><span>recovery</span></div><div class="stat"><b>6 inputs</b><span>sleep → load</span></div><div class="stat"><b>EN/PT/ES</b><span>trilingual</span></div></div></section><div><section class="card"><h2 data-i18n="formTitle">Plan it</h2>
<form id="form"><label class="field"><span data-i18n="f_sleepHours">Sleep (h)</span><input type="number" id="sleepHours" value="7.5" min="0" max="14" step="0.5"></label>
<label class="field"><span data-i18n="f_sleepQuality">Sleep quality (1–10)</span><span class="range-row"><input type="range" id="sleepQuality" value="7" min="1" max="10" step="1"><output id="sleepQuality-out">7</output></span></label>
<label class="field"><span data-i18n="f_soreness">Soreness (1–10)</span><span class="range-row"><input type="range" id="soreness" value="4" min="1" max="10" step="1"><output id="soreness-out">4</output></span></label>
<label class="field"><span data-i18n="f_stress">Stress (1–10)</span><span class="range-row"><input type="range" id="stress" value="5" min="1" max="10" step="1"><output id="stress-out">5</output></span></label>
<label class="field"><span data-i18n="f_restingHrDelta">Resting HR vs baseline (bpm)</span><input type="number" id="restingHrDelta" value="2" min="-15" max="30" step="1"></label>
<label class="field"><span data-i18n="f_yesterdayLoad">Yesterday's load (0–10)</span><span class="range-row"><input type="range" id="yesterdayLoad" value="6" min="0" max="10" step="1"><output id="yesterdayLoad-out">6</output></span></label>
<div class="actions"><button type="submit" class="primary" data-i18n="run">Calculate</button>
<button type="button" id="demo-btn" data-i18n="demo">Load demo</button></div></form></section><section class="card"><h2 data-i18n="result">Result</h2>
<div id="result" class="result"><p class="muted" data-i18n="waiting">Your plan will appear here.</p></div></section></div></main>
<section class="card warn"><h2 data-i18n="disclaimerTitle">Honest limits</h2>
<p class="muted" data-i18n="disclaimer">A personal notebook score, not a medical device or diagnosis. Resting heart rate and perceived scores vary for many reasons; persistent fatigue, pain, illness symptoms or unusual heart-rate changes deserve a qualified health professional.</p></section>
<footer data-i18n="footer">ARA 1720</footer></div>
<script>
var I18N = {"en":{"subtitle":"A recovery battery gauge: sleep, soreness, stress and resting heart rate charged into one honest readiness number.","heroTitle":"Recovery battery gauge","heroText":"Charge the battery with sleep; soreness and stress drain it. Read it before you load it.","formTitle":"Plan it","run":"Calculate","demo":"Load demo","result":"Result","waiting":"Your plan will appear here.","disclaimerTitle":"Honest limits","disclaimer":"A personal notebook score, not a medical device or diagnosis. Resting heart rate and perceived scores vary for many reasons; persistent fatigue, pain, illness symptoms or unusual heart-rate changes deserve a qualified health professional.","footer":"ARA 1720 · local only on 127.0.0.1:17200 · no account, no telemetry","f_sleepHours":"Sleep (h)","f_sleepQuality":"Sleep quality (1–10)","f_soreness":"Soreness (1–10)","f_stress":"Stress (1–10)","f_restingHrDelta":"Resting HR vs baseline (bpm)","f_yesterdayLoad":"Yesterday's load (0–10)","r_score":"Recovery score","r_band":"Band","r_components":"Components","r_suggestedIntensity":"Suggested intensity","r_note":"Note","r_trend":"7-day demo trend"},"pt":{"subtitle":"Um medidor de bateria de recuperação: sono, dor muscular, estresse e frequência cardíaca de repouso carregados num número honesto de prontidão.","heroTitle":"Medidor de bateria de recuperação","heroText":"Carregue a bateria com sono; dor muscular e estresse a drenam. Leia antes de carregar o treino.","formTitle":"Planeje","run":"Calcular","demo":"Carregar demo","result":"Resultado","waiting":"Seu plano aparece aqui.","disclaimerTitle":"Limites honestos","disclaimer":"Uma pontuação pessoal de caderno, não um aparelho médico ou diagnóstico. Frequência de repouso e percepções variam por muitos motivos; fadiga persistente, dor, sintomas de doença ou mudanças incomuns de FC merecem um profissional de saúde qualificado.","footer":"ARA 1720 · só local em 127.0.0.1:17200 · sem conta, sem telemetria","f_sleepHours":"Sono (h)","f_sleepQuality":"Qualidade do sono (1–10)","f_soreness":"Dor muscular (1–10)","f_stress":"Estresse (1–10)","f_restingHrDelta":"FC de repouso vs base (bpm)","f_yesterdayLoad":"Carga de ontem (0–10)","r_score":"Pontuação de recuperação","r_band":"Faixa","r_components":"Componentes","r_suggestedIntensity":"Intensidade sugerida","r_note":"Nota","r_trend":"Tendência demo de 7 dias"},"es":{"subtitle":"Un medidor de batería de recuperación: sueño, agujetas, estrés y frecuencia cardíaca en reposo cargados en un número honesto de preparación.","heroTitle":"Medidor de batería de recuperación","heroText":"Carga la batería con sueño; las agujetas y el estrés la drenan. Léela antes de cargarla.","formTitle":"Planifícalo","run":"Calcular","demo":"Cargar demo","result":"Resultado","waiting":"Tu plan aparecerá aquí.","disclaimerTitle":"Límites honestos","disclaimer":"Una puntuación personal de cuaderno, no un dispositivo médico ni un diagnóstico. La frecuencia en reposo y las percepciones varían por muchos motivos; la fatiga persistente, el dolor, síntomas de enfermedad o cambios inusuales de FC merecen un profesional de salud cualificado.","footer":"ARA 1720 · solo local en 127.0.0.1:17200 · sin cuenta, sin telemetría","f_sleepHours":"Sueño (h)","f_sleepQuality":"Calidad del sueño (1–10)","f_soreness":"Agujetas (1–10)","f_stress":"Estrés (1–10)","f_restingHrDelta":"FC en reposo vs base (lpm)","f_yesterdayLoad":"Carga de ayer (0–10)","r_score":"Puntuación de recuperación","r_band":"Franja","r_components":"Componentes","r_suggestedIntensity":"Intensidad sugerida","r_note":"Nota","r_trend":"Tendencia demo de 7 días"}};
var lang = localStorage.getItem("ara1720-lang") || "en";
if (!I18N[lang]) lang = "en";
function t(k) { return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function applyLang(l) {
  lang = l; localStorage.setItem("ara1720-lang", l);
  document.documentElement.lang = l === "pt" ? "pt-BR" : l;
  document.querySelectorAll("[data-i18n]").forEach(function(el) { el.textContent = t(el.getAttribute("data-i18n")); });
  document.querySelectorAll("[data-lang]").forEach(function(b) { b.classList.toggle("active", b.getAttribute("data-lang") === l); });
}
document.querySelectorAll("[data-lang]").forEach(function(b) {
  b.addEventListener("click", function() { applyLang(b.getAttribute("data-lang")); });
});
document.querySelectorAll("input[type=range]").forEach(function(r) {
  r.addEventListener("input", function() { var o = document.getElementById(r.id + "-out"); if (o) o.textContent = r.value; });
});
function esc(s) { return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
function fmtVal(v) {
  if (Array.isArray(v)) {
    if (!v.length) return "—";
    if (typeof v[0] === "object") return "<ul>" + v.map(function(it) {
      return "<li>" + Object.keys(it).map(function(k) { return esc(it[k]); }).join(" · ") + "</li>";
    }).join("") + "</ul>";
    return esc(v.join(", "));
  }
  if (v && typeof v === "object") return "<ul>" + Object.keys(v).map(function(k) {
    return "<li>" + esc(k) + ": " + esc(v[k]) + "</li>"; }).join("") + "</ul>";
  return esc(v);
}
function render(obj) {
  var html = "";
  Object.keys(obj).forEach(function(k) {
    if (k === "agent") return;
    var big = (k === "score" || k === "totalMinutes") ? ' class="big"' : "";
    html += '<div class="rrow"><b>' + esc(t("r_" + k)) + "</b><div" + big + ">" + fmtVal(obj[k]) + "</div></div>";
  });
  document.getElementById("result").innerHTML = html;
}
function payload() {
  var data = {};
  document.querySelectorAll("#form select").forEach(function(el) { data[el.id] = el.value; });
  document.querySelectorAll("#form input[type=number], #form input[type=range]").forEach(function(el) { data[el.id] = parseFloat(el.value); });
  document.querySelectorAll("#form input[type=checkbox]").forEach(function(el) {
    var g = el.getAttribute("data-group");
    if (g) { if (!data[g]) data[g] = []; if (el.checked) data[g].push(el.getAttribute("data-value")); }
    else data[el.id] = el.checked;
  });
  return data;
}
document.getElementById("form").addEventListener("submit", function(ev) {
  ev.preventDefault();
  fetch("/api/score", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(payload()) })
    .then(function(r) { return r.json(); }).then(render)
    .catch(function(e) { document.getElementById("result").textContent = String(e); });
});
document.getElementById("demo-btn").addEventListener("click", function() {
  fetch("/api/demo").then(function(r) { return r.json(); }).then(render);
});
applyLang(lang);
</script></body></html>
`
}
