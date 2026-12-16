package main

// paginaHTML é a planta de eletrólise: eletrolisador com células e
// bolhas, tubulações com válvulas de volante, tanques esféricos sobre
// pernas de aço e a casa da célula a combustível no fim da linha.
// Objeto único, sem CDN, sem rede externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 980 — Hidrogênio Verde · planta de eletrólise</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; background:#dfe8dd; color:#17352b; }
  header { background:#17352b; color:#f4f1e6; padding:14px 22px; border-bottom:6px solid #e8a812; display:flex; justify-content:space-between; align-items:baseline; flex-wrap:wrap; gap:8px; }
  header h1 { margin:0; font-size:26px; letter-spacing:.5px; }
  header h1 span { color:#7fc8b5; }
  .slogan { font-style:italic; color:#cfe0d2; }
  .placa-aviso { background:#f2c14e; border-bottom:3px dashed #17352b; padding:7px 22px; font-size:14px; }
  /* ---------- o pátio da planta ---------- */
  .patio { position:relative; height:360px; background:#bcd6e8; overflow:hidden; border-bottom:8px solid #8a8f7a; }
  .sol { position:absolute; left:36px; top:22px; width:58px; height:58px; border-radius:50%; background:#f2c14e; border:3px solid #e8a812; }
  .sol::after { content:""; position:absolute; inset:-16px; border-radius:50%; border:3px dashed #e8a812; }
  .chao { position:absolute; left:0; right:0; bottom:0; height:64px; background:#9aa08a; border-top:4px solid #7c8268; }
  .chao::before { content:""; position:absolute; left:0; right:0; top:14px; height:6px; background:repeating-linear-gradient(90deg,#f2c14e 0 34px,transparent 34px 58px); }
  .rotulo { position:absolute; font-size:12px; font-weight:bold; background:#f4f1e6; border:2px solid #17352b; padding:2px 7px; border-radius:3px; white-space:nowrap; }
  /* eletrolisador: caixa de aço com células verticais e bolhas */
  .eletrolisador { position:absolute; left:120px; bottom:64px; width:190px; height:190px; background:#2a6f62; border:4px solid #17352b; border-radius:8px 8px 0 0; }
  .eletrolisador::before { content:"ELETROLISADOR"; position:absolute; top:8px; left:0; right:0; text-align:center; color:#f4f1e6; font-size:13px; letter-spacing:2px; font-weight:bold; }
  .celulas { position:absolute; left:16px; right:16px; top:38px; bottom:16px; background:#cfe9e2; border:3px solid #17352b; display:flex; gap:5px; padding:6px; }
  .celula { flex:1; background:#7fc8b5; border:2px solid #1f8a70; position:relative; overflow:hidden; }
  .bolha { position:absolute; bottom:4px; width:9px; height:9px; border-radius:50%; background:#ffffff; opacity:.85; animation:sobe 2.6s infinite ease-in; }
  @keyframes sobe { from { transform:translateY(0); } to { transform:translateY(-118px); opacity:.15; } }
  .cabo { position:absolute; left:52px; bottom:230px; width:80px; height:8px; background:#17352b; transform:rotate(24deg); transform-origin:right center; }
  /* tubulações com flanges e válvulas de volante */
  .tubo { position:absolute; height:16px; background:#c8cfc9; border-top:3px solid #5a6b60; border-bottom:3px solid #5a6b60; }
  .tubo::before, .tubo::after { content:""; position:absolute; top:-7px; width:9px; height:24px; background:#8a8f7a; border:2px solid #5a6b60; }
  .tubo::before { left:10px; } .tubo::after { right:10px; }
  .fluxo { position:absolute; top:4px; height:5px; background:repeating-linear-gradient(90deg,#1f8a70 0 12px,transparent 12px 22px); animation:corre 1s linear infinite; }
  @keyframes corre { from { background-position:0 0; } to { background-position:22px 0; } }
  .valvula { position:absolute; width:34px; height:34px; border-radius:50%; border:5px solid #b3543f; background:transparent; }
  .valvula::before, .valvula::after { content:""; position:absolute; background:#b3543f; }
  .valvula::before { left:50%; top:-3px; width:5px; height:32px; margin-left:-2px; }
  .valvula::after { top:50%; left:-3px; height:5px; width:32px; margin-top:-2px; }
  .haste { position:absolute; width:7px; background:#5a6b60; }
  /* tanques esféricos sobre pernas */
  .tanque { position:absolute; bottom:64px; width:168px; }
  .esfera { position:relative; width:168px; height:168px; border-radius:50%; background:#eef2ec; border:4px solid #17352b; overflow:hidden; }
  .esfera::before { content:"H₂"; position:absolute; top:34px; left:0; right:0; text-align:center; font-size:30px; font-weight:bold; color:#1f8a70; z-index:2; }
  .nivel { position:absolute; left:0; right:0; bottom:0; background:#57b8a2; transition:height .6s ease; }
  .nivel::before { content:""; position:absolute; top:-5px; left:0; right:0; height:8px; background:#1f8a70; border-radius:50%; }
  .pernas { display:flex; justify-content:space-between; padding:0 22px; }
  .perna { width:10px; height:52px; background:#5a6b60; transform:skewX(-7deg); }
  .perna:last-child { transform:skewX(7deg); }
  /* casa da célula a combustível */
  .casa { position:absolute; right:44px; bottom:64px; width:168px; height:132px; background:#f4f1e6; border:4px solid #17352b; }
  .telhado { position:absolute; left:-14px; right:-14px; top:-38px; height:38px; background:#b3543f; clip-path:polygon(50% 0,100% 100%,0 100%); }
  .casa .rotulo { top:10px; left:50%; transform:translateX(-50%); }
  .lampada { position:absolute; left:50%; top:52px; transform:translateX(-50%); width:34px; height:34px; border-radius:50%; background:#f2c14e; border:3px solid #e8a812; box-shadow:0 0 26px 8px rgba(242,193,78,.75); }
  .janela { position:absolute; bottom:14px; width:30px; height:38px; background:#bcd6e8; border:3px solid #17352b; }
  /* ---------- painel de controle ---------- */
  main { display:grid; grid-template-columns:400px 1fr; gap:0; }
  @media (max-width:900px){ main{grid-template-columns:1fr;} .patio{height:320px;} }
  .painel { background:#24463a; color:#f4f1e6; padding:18px 20px 22px; border-right:6px solid #17352b; position:relative; }
  .painel::before { content:"● ● ● ● ● ● ● ● ● ●"; position:absolute; top:4px; left:14px; color:#7fc8b5; font-size:10px; letter-spacing:14px; }
  .painel h2 { margin:14px 0 4px; font-size:19px; letter-spacing:1px; }
  .painel p { margin:0 0 12px; font-size:13px; color:#cfe0d2; font-style:italic; }
  label { display:flex; justify-content:space-between; align-items:center; gap:10px; font-size:14px; margin:9px 0; }
  input { width:118px; padding:6px 8px; font-family:"Courier New",monospace; font-size:15px; background:#f4f1e6; border:3px solid #17352b; border-radius:4px; text-align:right; }
  button { width:100%; margin-top:14px; padding:13px; font-family:Georgia,serif; font-size:17px; font-weight:bold; letter-spacing:1px; background:#e8a812; color:#17352b; border:3px solid #17352b; border-radius:6px; cursor:pointer; box-shadow:0 4px 0 #17352b; }
  button:active { transform:translateY(3px); box-shadow:0 1px 0 #17352b; }
  .demo-btn { background:#7fc8b5; }
  #erro { color:#ffb4a2; font-size:14px; min-height:20px; margin-top:8px; }
  /* ---------- leitura: manômetros e placa ---------- */
  .leitura { padding:20px 24px; background:#f4f1e6; }
  .leitura h2 { margin:0 0 14px; font-size:20px; }
  .manometros { display:flex; gap:22px; flex-wrap:wrap; margin-bottom:18px; }
  .manometro { text-align:center; width:132px; }
  .mostrador { width:118px; height:118px; margin:0 auto; border-radius:50%; background:#ffffff; border:6px solid #17352b; display:flex; flex-direction:column; justify-content:center; position:relative; }
  .mostrador::before { content:""; position:absolute; inset:7px; border-radius:50%; border:2px dashed #9db8a8; }
  .mostrador b { font-family:"Courier New",monospace; font-size:21px; }
  .mostrador small { font-size:11px; color:#5a6b60; }
  .manometro span { display:block; margin-top:7px; font-size:13px; font-weight:bold; }
  table { width:100%; border-collapse:collapse; font-size:15px; background:#ffffff; border:3px solid #17352b; }
  th, td { padding:8px 12px; border-bottom:1px solid #cfe0d2; text-align:left; }
  th { background:#17352b; color:#f4f1e6; }
  td.num { font-family:"Courier New",monospace; text-align:right; font-weight:bold; }
  .rodape { padding:12px 22px; font-size:13px; color:#5a6b60; font-style:italic; }
</style>
</head>
<body>
<header>
  <h1>ARA 980 · <span>Hidrogênio Verde</span></h1>
  <div class="slogan">da eletricidade renovável ao uso final, perda por perda</div>
</header>
<div class="placa-aviso">⚠ <b>Simulação rotulada:</b> custos e fatores fictícios de brinquedo — não é estudo de viabilidade nem dimensiona planta real.</div>

<section class="patio" aria-label="Planta de eletrólise com tanques esféricos e tubulações">
  <div class="sol"></div>
  <div class="cabo"></div>
  <div class="rotulo" style="left:18px;top:96px">energia renovável</div>
  <div class="eletrolisador">
    <div class="celulas" id="celulas"></div>
  </div>
  <div class="tubo" style="left:310px;bottom:196px;width:150px"><div class="fluxo" style="left:0;right:0"></div></div>
  <div class="haste" style="left:378px;bottom:212px;height:22px"></div>
  <div class="valvula" style="left:362px;bottom:232px"></div>
  <div class="rotulo" style="left:330px;bottom:276px">compressor</div>
  <div class="tanque" style="left:460px">
    <div class="esfera"><div class="nivel" id="nivel1" style="height:55%"></div></div>
    <div class="pernas"><div class="perna"></div><div class="perna"></div></div>
  </div>
  <div class="tanque" style="left:650px;width:128px">
    <div class="esfera" style="width:128px;height:128px;margin-top:40px"><div class="nivel" id="nivel2" style="height:42%"></div></div>
    <div class="pernas"><div class="perna"></div><div class="perna"></div></div>
  </div>
  <div class="rotulo" style="left:478px;bottom:292px">armazenamento</div>
  <div class="tubo" style="left:778px;bottom:150px;width:130px"><div class="fluxo" style="left:0;right:0"></div></div>
  <div class="haste" style="left:836px;bottom:166px;height:20px"></div>
  <div class="valvula" style="left:820px;bottom:184px"></div>
  <div class="rotulo" style="left:782px;bottom:228px">transporte</div>
  <div class="casa">
    <div class="telhado"></div>
    <div class="rotulo">célula a combustível</div>
    <div class="lampada"></div>
    <div class="janela" style="left:16px"></div>
    <div class="janela" style="right:16px"></div>
  </div>
  <div class="chao"></div>
</section>

<main>
  <section class="painel">
    <h2>PAINEL DE CONTROLE</h2>
    <p>gire as válvulas: ajuste os números e simule a cadeia inteira</p>
    <label>Energia renovável (kWh) <input id="energia" type="number" value="10000" step="any"></label>
    <label>Eficiência da eletrólise (0–1) <input id="efElet" type="number" value="0.70" step="0.01"></label>
    <label>Perda de compressão (%) <input id="perdaComp" type="number" value="8" step="any"></label>
    <label>Perda de armazenamento (%) <input id="perdaArm" type="number" value="3" step="any"></label>
    <label>Distância do transporte (km) <input id="distancia" type="number" value="120" step="any"></label>
    <label>Perda transporte (%/100 km) <input id="perdaTransp" type="number" value="1.5" step="any"></label>
    <label>Eficiência da célula (0–1) <input id="efCelula" type="number" value="0.55" step="0.01"></label>
    <label>Preço fictício da energia (/kWh) <input id="preco" type="number" value="0.30" step="any"></label>
    <label>Custo fixo fictício <input id="custoFixo" type="number" value="500" step="any"></label>
    <label>CO₂ fóssil fictício (kg/kg H₂) <input id="fatorCO2" type="number" value="10" step="any"></label>
    <button id="simular">ABRIR A VÁLVULA · SIMULAR</button>
    <button id="demo" class="demo-btn">voltar à planta da demo</button>
    <div id="erro"></div>
  </section>

  <section class="leitura">
    <h2 id="titulo">Placa de leitura da planta</h2>
    <div class="manometros">
      <div class="manometro"><div class="mostrador"><b id="mProduzido">—</b><small>kg de H₂</small></div><span>produzido</span></div>
      <div class="manometro"><div class="mostrador"><b id="mEntregue">—</b><small>kg de H₂</small></div><span>entregue no uso</span></div>
      <div class="manometro"><div class="mostrador"><b id="mPonta">—</b><small>% da entrada</small></div><span>eficiência ponta a ponta</span></div>
      <div class="manometro"><div class="mostrador"><b id="mCusto">—</b><small>moeda fictícia/kg</small></div><span>custo fictício entregue</span></div>
    </div>
    <table>
      <thead><tr><th>Etapa da cadeia</th><th style="text-align:right">Energia (kWh equiv.)</th><th style="text-align:right">Perda no degrau</th></tr></thead>
      <tbody id="etapas"></tbody>
    </table>
    <p id="detalhes" style="font-size:15px;line-height:1.55"></p>
  </section>
</main>
<div class="rodape">ARA 980 roda só em 127.0.0.1:9800, sem rede externa e sem telemetria. Base única: LHV de 33,33 kWh/kg; água estequiométrica simplificada de 9,0 L/kg.</div>

<script>
var celulas = document.getElementById("celulas");
for (var i = 0; i < 6; i++) {
  var c = document.createElement("div"); c.className = "celula";
  for (var j = 0; j < 3; j++) {
    var b = document.createElement("div"); b.className = "bolha";
    b.style.left = (4 + j * 9) + "px";
    b.style.animationDelay = (i * 0.3 + j * 0.8) + "s";
    c.appendChild(b);
  }
  celulas.appendChild(c);
}
function fmt(v, casas) { return Number(v).toLocaleString("pt-BR", {minimumFractionDigits: casas, maximumFractionDigits: casas}); }
function mostrar(r) {
  document.getElementById("erro").textContent = "";
  document.getElementById("titulo").textContent = "Placa de leitura — " + r.nome;
  document.getElementById("mProduzido").textContent = fmt(r.h2_produzido_kg, 1);
  document.getElementById("mEntregue").textContent = fmt(r.h2_entregue_kg, 1);
  document.getElementById("mPonta").textContent = fmt(r.eficiencia_ponta_a_ponta * 100, 1);
  document.getElementById("mCusto").textContent = fmt(r.custo_ficticio_por_kg_entregue, 2);
  var pct = r.h2_produzido_kg > 0 ? r.h2_apos_armazenamento_kg / r.h2_produzido_kg * 100 : 0;
  document.getElementById("nivel1").style.height = Math.min(92, pct) + "%";
  document.getElementById("nivel2").style.height = Math.min(92, pct * 0.78) + "%";
  var tb = document.getElementById("etapas"); tb.innerHTML = "";
  r.etapas.forEach(function (e) {
    var tr = document.createElement("tr");
    tr.innerHTML = "<td>" + e.nome + "</td><td class='num'>" + fmt(e.energia_kwh, 1) +
      "</td><td class='num'>" + (e.perda_kwh > 0 ? "−" + fmt(e.perda_kwh, 1) : "—") + "</td>";
    tb.appendChild(tr);
  });
  document.getElementById("detalhes").textContent =
    "Consumo da eletrólise: " + fmt(r.kwh_por_kg_produzido, 2) + " kWh/kg · água: " +
    fmt(r.agua_consumida_litros, 0) + " L · perda de transporte: " + fmt(r.perda_transporte_pct, 2) +
    "% · eletricidade final: " + fmt(r.energia_eletrica_final_kwh, 0) + " kWh · custo fictício total: " +
    fmt(r.custo_total_ficticio, 2) + " (" + fmt(r.custo_ficticio_por_kwh_final, 2) + "/kWh final) · CO₂ evitado fictício: " +
    fmt(r.co2_evitado_ficticio_kg, 0) + " kg vs. rota fóssil fictícia rotulada.";
}
function num(id) { return parseFloat(document.getElementById(id).value); }
document.getElementById("simular").addEventListener("click", function () {
  var corpo = {
    nome: "planta do painel de controle",
    energia_renovavel_kwh: num("energia"), eficiencia_eletrolise: num("efElet"),
    perda_compressao_pct: num("perdaComp"), perda_armazenamento_pct: num("perdaArm"),
    distancia_km: num("distancia"), perda_transporte_pct_por_100km: num("perdaTransp"),
    eficiencia_celula_combustivel: num("efCelula"),
    preco_energia_ficticio_por_kwh: num("preco"), custo_fixo_ficticio: num("custoFixo"),
    fator_co2_fossil_ficticio_kg_por_kg_h2: num("fatorCO2")
  };
  fetch("/api/simular", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(corpo)})
    .then(function (resp) { return resp.json().then(function (j) { return {ok: resp.ok, j: j}; }); })
    .then(function (x) {
      if (!x.ok) { document.getElementById("erro").textContent = "⚠ " + (x.j.erro || "erro na simulação"); return; }
      mostrar(x.j);
    })
    .catch(function (e) { document.getElementById("erro").textContent = "⚠ " + e; });
});
function carregarDemo() {
  fetch("/api/demo").then(function (r) { return r.json(); }).then(mostrar);
}
document.getElementById("demo").addEventListener("click", carregarDemo);
carregarDemo();
</script>
</body>
</html>
`
