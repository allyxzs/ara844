package main

// A interface é uma MARQUISE DE CINEMA com cortina de veludo: letreiro
// cercado de lâmpadas que piscam alternadas, cortinas vermelhas com
// dobras que se abrem para a prévia, tela escura onde o logo faz seu
// reveal, bilheteria com o formulário do pedido e o programa da sessão
// com os beats. Sem CDN, sem fonte externa, sem imagem externa.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 844 — Vinhetas &amp; Aberturas · marquise</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; background:#120B18; color:#F5EBD7;
         font-family: Georgia, "Times New Roman", serif; }
  .fachada { max-width:1120px; margin:0 auto; padding:16px 14px 34px; }
  /* letreiro da marquise */
  .marquise { background:#241436; border:3px solid #E8B84B; border-radius:14px;
              padding:10px 14px 14px; position:relative;
              box-shadow:0 0 44px rgba(232,184,75,.35), inset 0 0 30px rgba(0,0,0,.55); }
  .lampadas { display:flex; justify-content:space-between; padding:2px 4px; }
  .lampadas i { width:13px; height:13px; border-radius:50%; background:#FFE9A8;
                box-shadow:0 0 12px 3px rgba(255,214,110,.85); animation:pisca 1s steps(2,start) infinite; }
  .lampadas i:nth-child(even) { animation-delay:.5s; }
  @keyframes pisca { 50% { background:#8A6A2A; box-shadow:none; } }
  .letreiro { text-align:center; padding:4px 0 2px; }
  .letreiro h1 { margin:0; font-size:40px; letter-spacing:.14em; color:#FFE9A8;
                 text-shadow:0 0 18px rgba(255,190,70,.8), 0 2px 0 #7E1420; }
  .letreiro h1 b { color:#FFD66E; }
  .letreiro p { margin:2px 0 0; font-style:italic; color:#E8CFA0; font-size:16px; }
  .letreiro small { font-family:ui-monospace, Menlo, monospace; font-size:11px; color:#B8A888; }
  /* palco com cortinas */
  .palco { margin-top:18px; background:#0A0610; border:6px solid #3A2410; border-radius:8px;
           position:relative; overflow:hidden; min-height:330px;
           box-shadow:inset 0 0 70px rgba(0,0,0,.9); }
  .cortina { position:absolute; top:0; bottom:0; width:52%; z-index:3;
             background:repeating-linear-gradient(90deg,#8E1622 0 26px,#6E0F1A 26px 44px,#A51E2C 44px 58px);
             transition:transform 1.6s ease-in-out; }
  .cortina::after { content:""; position:absolute; left:0; right:0; bottom:0; height:16px;
                    background:repeating-linear-gradient(90deg,#E8B84B 0 8px,#B8892E 8px 16px); }
  .cortina.esq { left:0; border-right:4px solid #5E0E18; }
  .cortina.dir { right:0; border-left:4px solid #5E0E18; }
  .palco.aberto .cortina.esq { transform:translateX(-88%); }
  .palco.aberto .cortina.dir { transform:translateX(88%); }
  .bandô { position:absolute; top:0; left:0; right:0; height:44px; z-index:4;
           background:repeating-linear-gradient(90deg,#8E1622 0 30px,#6E0F1A 30px 52px,#A51E2C 52px 66px);
           border-bottom:5px solid #E8B84B; }
  .tela { position:relative; z-index:1; text-align:center; padding:78px 90px 30px; min-height:330px; }
  #beatAtual { font-family:ui-monospace, monospace; font-size:12px; letter-spacing:.3em;
               color:#E8B84B; text-transform:uppercase; }
  #visualAtual { font-size:21px; font-style:italic; color:#EDE0C4; max-width:640px;
                 margin:14px auto; line-height:1.45; min-height:92px; }
  #logoTela { font-size:52px; letter-spacing:.18em; color:#FFE9A8; opacity:0;
              transform:scale(.86); transition:opacity .7s, transform .7s;
              text-shadow:0 0 26px rgba(255,190,70,.9); }
  #logoTela.acesso { opacity:1; transform:scale(1); }
  #sloganTela { font-style:italic; color:#E8CFA0; opacity:0; transition:opacity .7s; }
  #sloganTela.acesso { opacity:1; }
  .progresso { height:8px; background:#2A1B3E; border-radius:4px; margin:18px 90px 0; overflow:hidden; }
  #barra { height:100%; width:0; background:#E8B84B; }
  #relogio { font-family:ui-monospace, monospace; font-size:12px; color:#B8A888; margin-top:6px; }
  /* bilheteria + programa */
  .saguão { display:grid; grid-template-columns:340px 1fr; gap:16px; margin-top:18px; }
  .bilheteria { background:#1E1229; border:2px solid #4A3A5E; border-radius:10px; padding:16px 18px;
                box-shadow:inset 0 0 0 4px #17101F, inset 0 0 0 5px #4A3A5E; }
  .bilheteria h2, .programa h2 { font-size:14px; letter-spacing:.24em; text-transform:uppercase;
                                 color:#E8B84B; margin:0 0 12px; font-weight:normal; text-align:center; }
  .bilheteria label { display:block; font-size:13.5px; color:#D8C8A8; margin:10px 0 3px; }
  .bilheteria input, .bilheteria select { width:100%; background:#120B18; color:#F5EBD7;
    border:1px solid #4A3A5E; border-radius:5px; padding:7px 9px; font-family:inherit; font-size:14.5px; }
  .bilheteria input[type=range] { accent-color:#E8B84B; padding:0; }
  .botoes { display:flex; gap:8px; margin-top:16px; }
  .botoes button { flex:1; cursor:pointer; font-family:inherit; font-size:15px; border-radius:6px;
                   padding:10px 6px; border:2px solid #E8B84B; }
  #gerar { background:#B01E2E; color:#FFF3D6; }
  #gerar:hover { background:#C9283A; }
  #tocar { background:transparent; color:#FFE9A8; }
  #tocar:hover { background:#2A1B3E; }
  #aviso { min-height:20px; color:#FFD66E; font-style:italic; font-size:14px; margin-top:10px; }
  .programa { background:#F5EBD7; color:#2A1B12; border-radius:4px; padding:18px 22px;
              box-shadow:0 8px 26px rgba(0,0,0,.5); }
  .programa h2 { color:#7E1420; border-bottom:2px double #7E1420; padding-bottom:8px; }
  .beat { display:grid; grid-template-columns:44px 128px 1fr; gap:10px; padding:8px 6px;
          border-bottom:1px dotted #B8A888; border-radius:4px; }
  .beat.tocando { background:#F3DFB2; outline:1px solid #E8B84B; }
  .beat .num { font-size:24px; color:#B01E2E; text-align:center; }
  .beat .quando { font-family:ui-monospace, monospace; font-size:11.5px; color:#6B543A; }
  .beat .nome { font-weight:bold; }
  .beat .visual { font-size:14px; color:#4A3826; }
  .resumo { display:grid; grid-template-columns:repeat(4,1fr); gap:10px; margin-top:14px; text-align:center; }
  .resumo div { border:1px solid #D8C8A8; border-radius:6px; padding:8px 4px; }
  .resumo b { display:block; font-size:20px; color:#7E1420; }
  .resumo span { font-size:11.5px; letter-spacing:.08em; text-transform:uppercase; color:#6B543A; }
  #trilha, #alertas { font-size:14px; margin-top:12px; line-height:1.55; }
  #alertas { color:#8E4A12; }
  .storyboard { margin-top:18px; }
  .storyboard h2 { font-size:14px; letter-spacing:.24em; text-transform:uppercase; color:#E8B84B;
                   text-align:center; font-weight:normal; }
  #quadros svg { width:100%; height:auto; border:2px solid #4A3A5E; border-radius:8px; }
  footer { margin-top:20px; text-align:center; font-size:13px; color:#8A7A9E; font-style:italic; }
  @media (max-width:860px){ .saguão{grid-template-columns:1fr;} .tela{padding:70px 30px 24px;}
    .progresso{margin:18px 30px 0;} .letreiro h1{font-size:28px;} #logoTela{font-size:34px;} }
</style>
</head>
<body>
<div class="fachada">
  <header class="marquise">
    <div class="lampadas" aria-hidden="true"></div>
    <div class="letreiro">
      <h1>ARA <b>844</b></h1>
      <p>Vinhetas &amp; Aberturas — hoje: a sua marca em cartaz</p>
      <small>marquise local · 127.0.0.1:8440 · nada sai desta máquina</small>
    </div>
    <div class="lampadas" aria-hidden="true"></div>
  </header>

  <section class="palco" id="palco">
    <div class="bandô" aria-hidden="true"></div>
    <div class="cortina esq" aria-hidden="true"></div>
    <div class="cortina dir" aria-hidden="true"></div>
    <div class="tela">
      <div id="beatAtual">cortina fechada</div>
      <div id="visualAtual">Preencha a bilheteria, gere o roteiro e aperte «abrir a cortina» para ver a prévia beat a beat.</div>
      <div id="logoTela">LUAR FILMES</div>
      <div id="sloganTela">histórias que acendem a noite</div>
      <div class="progresso"><div id="barra"></div></div>
      <div id="relogio">0.0s / 12s</div>
    </div>
  </section>

  <div class="saguão">
    <section class="bilheteria">
      <h2>🎟 Bilheteria do pedido</h2>
      <label>Marca <input id="marca" value="Luar Filmes" maxlength="60"></label>
      <label>Slogan <input id="slogan" value="histórias que acendem a noite" maxlength="90"></label>
      <label>Gênero
        <select id="genero">
          <option value="cinema" selected>cinema</option><option value="serie">série</option>
          <option value="podcast">podcast</option><option value="canal">canal</option>
          <option value="evento">evento</option><option value="produto">produto</option>
        </select></label>
      <label>Tom
        <select id="tom">
          <option value="epico" selected>épico</option><option value="elegante">elegante</option>
          <option value="divertido">divertido</option><option value="tenso">tenso</option>
          <option value="acolhedor">acolhedor</option><option value="minimalista">minimalista</option>
        </select></label>
      <label>Duração-alvo: <output id="durSaida">12s</output>
        <input id="duracao" type="range" min="2" max="45" step="1" value="12"></label>
      <label>Formato
        <select id="formato">
          <option>16:9</option><option selected>21:9</option><option>9:16</option>
          <option>1:1</option><option>4:5</option>
        </select></label>
      <label>Elementos visuais (separados por vírgula)
        <input id="elementos" value="lua cheia, feixe do projetor, cortina de veludo"></label>
      <label>Paleta (#RRGGBB, separadas por vírgula)
        <input id="paleta" value="#14102E, #E8B84B, #B01E2E, #F5EBD7"></label>
      <div class="botoes">
        <button id="gerar">Gerar roteiro</button>
        <button id="tocar">▶ Abrir a cortina</button>
      </div>
      <div id="aviso"></div>
    </section>

    <section class="programa">
      <h2>Programa da sessão</h2>
      <div id="beats"></div>
      <div class="resumo">
        <div><b id="rNota">–</b><span>nota de direção</span></div>
        <div><b id="rReveal">–</b><span>logo reveal</span></div>
        <div><b id="rHold">–</b><span>hold do logo</span></div>
        <div><b id="rBpm">–</b><span>bpm da trilha</span></div>
      </div>
      <div id="trilha"></div>
      <div id="alertas"></div>
    </section>
  </div>

  <section class="storyboard">
    <h2>Storyboard da abertura</h2>
    <div id="quadros"></div>
  </section>

  <footer>ARA 844 · família 8xx Criação &amp; Mídia · roteiro, storyboard e trilha gerados na sua máquina, sem nuvem.</footer>
</div>
<script>
"use strict";
document.querySelectorAll(".lampadas").forEach(function(fila){
  for (var i=0;i<22;i++){ fila.appendChild(document.createElement("i")); }
});
var roteiroAtual = null, tocando = null;
function $(id){ return document.getElementById(id); }
function pedido(){
  return {
    marca: $("marca").value, slogan: $("slogan").value,
    genero: $("genero").value, tom: $("tom").value,
    duracaoAlvoSeg: Number($("duracao").value), formato: $("formato").value,
    elementos: $("elementos").value.split(",").map(function(s){return s.trim();}).filter(Boolean),
    paleta: $("paleta").value.split(",").map(function(s){return s.trim();}).filter(Boolean)
  };
}
$("duracao").addEventListener("input", function(){ $("durSaida").textContent = this.value + "s"; });
function mostrar(dados){
  roteiroAtual = dados.roteiro;
  var r = roteiroAtual;
  $("logoTela").textContent = r.marca.toUpperCase();
  $("sloganTela").textContent = r.slogan || "";
  $("logoTela").classList.remove("acesso");
  $("sloganTela").classList.remove("acesso");
  $("beats").innerHTML = r.beats.map(function(b){
    return '<div class="beat" id="beat-'+b.numero+'"><div class="num">'+b.numero+'</div>'+
      '<div><div class="nome">'+b.nome+'</div><div class="quando">'+b.inicioTimecode+"–"+b.fimTimecode+
      "<br>"+b.duracaoSeg+"s</div></div>"+
      '<div class="visual">'+b.visual+'<br><em>câmera: '+b.camera+" · áudio: "+b.audio+"</em></div></div>";
  }).join("");
  $("rNota").textContent = r.notaQualidade + "/100";
  $("rReveal").textContent = r.logoReveal.inicioSeg + "s";
  $("rHold").textContent = r.logoReveal.holdSeg + "s";
  $("rBpm").textContent = r.trilha.bpm;
  $("trilha").innerHTML = "<b>Trilha sugerida:</b> " + r.trilha.estilo + " · " + r.trilha.bpm +
    " BPM · " + r.trilha.tonalidade + " · " + r.trilha.instrumentos.join(", ") +
    " · loudness " + r.trilha.loudnessLufsSugerido + " LUFS. <b>Cortes:</b> " +
    r.cortes.map(function(c){ return c.nome; }).join(" · ") + ".";
  $("alertas").innerHTML = r.alertas.length
    ? "<b>Notas da direção:</b><br>" + r.alertas.map(function(a){ return "• " + a; }).join("<br>")
    : "<b>Notas da direção:</b> nenhuma — abertura redonda.";
  $("quadros").innerHTML = dados.storyboardSvg;
  $("relogio").textContent = "0.0s / " + r.duracaoSeg + "s";
  $("barra").style.width = "0";
}
function gerar(){
  $("aviso").textContent = "";
  return fetch("/api/roteiro", { method:"POST", headers:{"Content-Type":"application/json"},
      body: JSON.stringify(pedido()) })
    .then(function(resp){ return resp.json().then(function(d){ return {ok:resp.ok, d:d}; }); })
    .then(function(x){
      if (!x.ok) { $("aviso").textContent = "A bilheteria recusou: " + (x.d.erro || "pedido inválido"); return false; }
      mostrar(x.d); return true;
    })
    .catch(function(){ $("aviso").textContent = "Sem resposta do servidor local."; return false; });
}
$("gerar").addEventListener("click", gerar);
$("tocar").addEventListener("click", function(){
  gerar().then(function(ok){
    if (!ok || !roteiroAtual) return;
    if (tocando) cancelAnimationFrame(tocando);
    $("palco").classList.add("aberto");
    var r = roteiroAtual, inicio = performance.now();
    function passo(agora){
      var t = (agora - inicio) / 1000;
      if (t >= r.duracaoSeg) t = r.duracaoSeg;
      var atual = r.beats[r.beats.length-1];
      r.beats.forEach(function(b){
        var el = $("beat-"+b.numero);
        var dentro = t >= b.inicioSeg && t < b.fimSeg;
        if (el) el.classList.toggle("tocando", dentro);
        if (dentro) atual = b;
      });
      $("beatAtual").textContent = "beat " + atual.numero + " · " + atual.nome;
      $("visualAtual").textContent = atual.visual;
      $("logoTela").classList.toggle("acesso", t >= r.logoReveal.inicioSeg);
      $("sloganTela").classList.toggle("acesso", atual.nome === "Assinatura");
      $("barra").style.width = (100*t/r.duracaoSeg) + "%";
      $("relogio").textContent = t.toFixed(1) + "s / " + r.duracaoSeg + "s";
      if (t < r.duracaoSeg) tocando = requestAnimationFrame(passo);
    }
    tocando = requestAnimationFrame(passo);
  });
});
fetch("/api/demo").then(function(r){ return r.json(); }).then(mostrar)
  .catch(function(){ $("aviso").textContent = "Não consegui carregar a demo local."; });
</script>
</body>
</html>
`
