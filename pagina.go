package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1256</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,sans-serif;background:#04141c;color:#f4f7fb}
.wrap{max-width:1080px;margin:auto;padding:22px}.top{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}.badge{background:linear-gradient(135deg,#22d3ee,#38bdf8);color:#06121a;font-weight:800;border-radius:999px;padding:8px 14px}
h1{margin:0;font-size:clamp(28px,5vw,48px)} .slogan{color:#c7d2e0;max-width:720px;line-height:1.5}
.langs{display:flex;gap:8px;flex-wrap:wrap}.langs button,.act{border:1px solid rgba(255,255,255,.25);background:rgba(255,255,255,.08);color:#fff;border-radius:999px;padding:9px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#22d3ee;color:#06121a}.act.primary{background:linear-gradient(135deg,#22d3ee,#38bdf8);color:#06121a;border:0}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:24px;padding:20px;backdrop-filter:blur(12px);margin-top:18px;box-shadow:0 18px 50px rgba(0,0,0,.35)}
.heroSvg{width:100%;height:auto;display:block}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:14px}
.metric{background:rgba(0,0,0,.25);border-radius:18px;padding:16px}.metric b{display:block;font-size:clamp(26px,4vw,40px);color:#22d3ee;overflow-wrap:anywhere}
.metric span{color:#c7d2e0}textarea{width:100%;min-height:170px;background:#0a0f1a;color:#e8f6ff;border:1px solid rgba(255,255,255,.2);border-radius:16px;padding:14px;font-family:ui-monospace,monospace}
.row{display:flex;gap:10px;flex-wrap:wrap;margin-top:12px}.item{display:flex;justify-content:space-between;gap:14px;flex-wrap:wrap;padding:11px 4px;border-bottom:1px solid rgba(255,255,255,.1)}
.small{color:#aebdd0;line-height:1.5}.pill{display:inline-block;border:1px solid #22d3ee;color:#22d3ee;border-radius:999px;padding:4px 11px}
@media(max-width:640px){.wrap{padding:14px}.card{padding:15px}}
</style></head><body><div class="wrap">
<header class="top"><div class="brand"><span class="badge">ARA 1256</span><div><h1 data-i18n="title"></h1><div class="small" data-i18n="subtitle"></div></div></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<p class="slogan" data-i18n="slogan"></p>
<section class="card"><svg viewBox="0 0 900 180" class="heroSvg" aria-hidden="true"><rect x="40" y="65" width="820" height="34" rx="17" fill="none" stroke="#22d3ee" stroke-width="5"/><circle cx="250" cy="82" r="13" fill="#22d3ee"/><circle cx="560" cy="82" r="13" fill="#f87171"/><path d="M560 100 q14 28 0 42 q-14-14 0-42" fill="#38bdf8"/><path d="M250 100 q10 20 0 32 q-10-12 0-32" fill="#38bdf8" opacity=".7"/></svg><div class="row"><span class="pill" data-i18n="hero"></span><span class="small" data-i18n="stages"></span></div></section>
<section class="card"><h2 data-i18n="results"></h2><div class="grid" id="metrics"></div><h3 data-i18n="items"></h3><div id="items"></div><p class="small" data-i18n="note"></p></section>
<section class="card"><label for="inp" data-i18n="input_label"></label><textarea id="inp">{
 "monthly_revenue": 120000,
 "monthly_costs": 96000,
 "receivables_days": 52,
 "payables_days": 28,
 "inventory_days": 35,
 "late_rate": 0.18,
 "top_client_share": 0.42,
 "fixed_cost_share": 0.61
}</textarea>
<div class="row"><button class="act primary" id="run" data-i18n="run_btn"></button><button class="act" id="demo" data-i18n="demo_btn"></button></div>
<p class="small" id="msg"></p></section>
<footer class="small" data-i18n="footer"></footer></div>
<script>
var I18N={"en": {"subtitle": "Local and private · 127.0.0.1 only", "demo_btn": "Load demo", "run_btn": "Run analysis", "input_label": "Input JSON", "results": "Indicators", "items": "Details", "note": "Fictional fixed demo data (2026-12-17). Not financial advice.", "footer": "No cloud, no telemetry, no CDN. Your data stays on this machine.", "error": "Invalid input — check the JSON.", "lang_label": "Language", "score": "Health score", "gap_days": "Cash gap (days)", "tied_cash": "Cash tied up", "margin_pct": "Margin %", "hero": "Leak diagnosis", "stages": "Receivables · inventory · payables · concentration", "leak_receivables": "Slow receivables", "leak_late": "Late payments", "leak_concentration": "Client concentration", "leak_fixed": "Heavy fixed costs", "leak_gap": "Working-capital gap", "title": "Cash Flow Consultant", "slogan": "Find where the cash leaks — bottlenecks diagnosed and ranked, locally."}, "pt": {"subtitle": "Local e privado · só 127.0.0.1", "demo_btn": "Carregar demo", "run_btn": "Executar análise", "input_label": "JSON de entrada", "results": "Indicadores", "items": "Detalhes", "note": "Dados fictícios fixos da demo (2026-12-17). Não é recomendação financeira.", "footer": "Sem nuvem, sem telemetria, sem CDN. Seus dados ficam nesta máquina.", "error": "Entrada inválida — confira o JSON.", "lang_label": "Idioma", "score": "Pontuação de saúde", "gap_days": "Intervalo de caixa (dias)", "tied_cash": "Caixa preso", "margin_pct": "Margem %", "hero": "Diagnóstico de vazamentos", "stages": "Recebíveis · estoque · pagáveis · concentração", "leak_receivables": "Recebíveis lentos", "leak_late": "Pagamentos atrasados", "leak_concentration": "Concentração de clientes", "leak_fixed": "Custos fixos pesados", "leak_gap": "Intervalo de capital de giro", "title": "Consultor de Fluxo de Caixa", "slogan": "Encontre onde o caixa vaza — gargalos diagnosticados e ordenados, localmente."}, "es": {"subtitle": "Local y privado · solo 127.0.0.1", "demo_btn": "Cargar demo", "run_btn": "Ejecutar análisis", "input_label": "JSON de entrada", "results": "Indicadores", "items": "Detalles", "note": "Datos ficticios fijos de la demo (2026-12-17). No es asesoramiento financiero.", "footer": "Sin nube, sin telemetría, sin CDN. Tus datos quedan en esta máquina.", "error": "Entrada no válida — revisa el JSON.", "lang_label": "Idioma", "score": "Puntuación de salud", "gap_days": "Brecha de caja (días)", "tied_cash": "Caja retenida", "margin_pct": "Margen %", "hero": "Diagnóstico de fugas", "stages": "Cuentas por cobrar · inventario · pagos · concentración", "leak_receivables": "Cobros lentos", "leak_late": "Pagos atrasados", "leak_concentration": "Concentración de clientes", "leak_fixed": "Costos fijos pesados", "leak_gap": "Brecha de capital de trabajo", "title": "Consultor de Flujo de Caja", "slogan": "Encuentra dónde se fuga la caja — cuellos de botella diagnosticados y ordenados, localmente."}};var lang=localStorage.getItem("ara1256-lang")||"en";if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.title="ARA 1256 — "+t("title");
document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.getAttribute("data-i18n"))});
document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.getAttribute("data-lang")===lang)});}
document.querySelectorAll("[data-lang]").forEach(function(b){b.addEventListener("click",function(){lang=b.getAttribute("data-lang");localStorage.setItem("ara1256-lang",lang);apply();loadDemo();})});
function fmt(v){return typeof v==="number"?v.toLocaleString(lang==="en"?"en-US":lang==="pt"?"pt-BR":"es-ES",{maximumFractionDigits:2}):v}
function render(d){var m=document.getElementById("metrics");m.innerHTML="";(d.metrics||[]).forEach(function(x){var div=document.createElement("div");div.className="metric";var b=document.createElement("b");b.textContent=fmt(x.v);var s=document.createElement("span");s.textContent=t(x.k);div.appendChild(b);div.appendChild(s);m.appendChild(div);});
var it=document.getElementById("items");it.innerHTML="";(d.items||[]).forEach(function(x){var div=document.createElement("div");div.className="item";var a=document.createElement("span");a.textContent=(x.t||t(x.k))+(x.d?" · "+x.d:"");var b=document.createElement("b");b.textContent=fmt(x.v);div.appendChild(a);div.appendChild(b);it.appendChild(div);});}
function loadDemo(){fetch("/api/demo").then(function(r){return r.json()}).then(render).catch(function(){document.getElementById("msg").textContent=t("error")});}
document.getElementById("demo").addEventListener("click",loadDemo);
document.getElementById("run").addEventListener("click",function(){var body;try{body=JSON.parse(document.getElementById("inp").value)}catch(e){document.getElementById("msg").textContent=t("error");return}
fetch("/api/diagnose",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)}).then(function(r){if(!r.ok)throw new Error("bad");return r.json()}).then(function(d){document.getElementById("msg").textContent="";render(d)}).catch(function(){document.getElementById("msg").textContent=t("error")});});
apply();loadDemo();
</script></body></html>
`
