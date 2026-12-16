package main

// UI: teal escuro, vidro fosco, neon lima. Herói = frasco de
// laboratório com a hipótese dentro; montar experimento e registrar
// observações ao lado.
const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 136 — Ciência para Curiosos</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;
background:radial-gradient(820px 480px at 88% -10%,#14532d66 0,transparent 55%),
radial-gradient(700px 460px at -8% 108%,#0f3d3a 0,transparent 55%),#081c1a;color:#ecfdf5;min-height:100vh}
header{max-width:1160px;margin:0 auto;padding:28px 22px 4px;display:flex;flex-wrap:wrap;gap:12px;align-items:end;justify-content:space-between}
h1{margin:0;font-size:34px;letter-spacing:-.5px}h1 .n{color:#a3e635}
.sub{color:#9fc6ba;margin:6px 0 0;max-width:580px;line-height:1.5}
.pilulas{display:flex;gap:8px;flex-wrap:wrap}
.pilula{border:1px solid #ffffff2a;background:#ffffff10;border-radius:999px;padding:7px 14px;font-size:13px;color:#d1fae5}
.pilula b{color:#a3e635}
main{max-width:1160px;margin:0 auto;padding:16px 22px 40px}
.topo{display:grid;grid-template-columns:320px 1fr;gap:16px}
@media(max-width:840px){.topo{grid-template-columns:1fr}}
.vidro{background:linear-gradient(160deg,#ffffff14,#ffffff05);border:1px solid #ffffff22;
border-radius:24px;padding:22px;backdrop-filter:blur(12px);box-shadow:0 18px 40px #0009}
.vidro h2{margin:0 0 12px;font-size:14px;text-transform:uppercase;letter-spacing:2px;color:#9fc6ba}
.vidro h2 .tag{color:#a3e635}
.frasco{text-align:center}
#hipotese-frasco{font-size:19px;line-height:1.5;font-weight:600;margin:10px 4px 0}
.bolha{animation:sobe 3.4s ease-in infinite}
@keyframes sobe{0%{transform:translateY(0);opacity:0}25%{opacity:.95}100%{transform:translateY(-86px);opacity:0}}
.catalogo{display:flex;gap:10px;flex-wrap:wrap}
.exp{border:1px solid #ffffff26;background:#ffffff0d;border-radius:16px;padding:12px 16px;
color:#ecfdf5;cursor:pointer;text-align:left;font:inherit}
.exp:hover{background:#ffffff18}.exp.ativo{border-color:#a3e635;box-shadow:0 0 18px #a3e63544}
.exp b{display:block;font-size:16px}.exp span{color:#9fc6ba;font-size:13px}
label{font-size:12px;text-transform:uppercase;letter-spacing:1.4px;color:#9fc6ba;display:block;margin:12px 0 5px}
input,textarea{width:100%;background:#06151299;border:1px solid #ffffff22;border-radius:12px;
color:#ecfdf5;padding:10px 12px;font:15px inherit}
input:focus,textarea:focus{outline:2px solid #a3e63588}
.dupla{display:grid;grid-template-columns:1fr 1fr;gap:12px}
@media(max-width:640px){.dupla{grid-template-columns:1fr}}
button.acao{background:linear-gradient(135deg,#a3e635,#4ade80);border:0;border-radius:999px;
color:#12240a;font:700 15px inherit;padding:11px 22px;cursor:pointer;box-shadow:0 6px 20px #a3e63544}
button.sec{background:#ffffff12;color:#ecfdf5;border:1px solid #ffffff2a;border-radius:999px;
padding:10px 18px;font:600 14px inherit;cursor:pointer}
table{width:100%;border-collapse:collapse;margin-top:8px}
th,td{padding:8px 10px;border-bottom:1px solid #ffffff18;text-align:left;font-size:15px}
th{color:#9fc6ba;font-size:12px;text-transform:uppercase;letter-spacing:1.4px}
.grade{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;margin-top:16px}
.num{font-size:38px;font-weight:800;line-height:1;color:#d9f99d}
.rotulo{color:#9fc6ba;font-size:12px;text-transform:uppercase;letter-spacing:1.4px;margin-top:6px}
#veredito{font-size:18px;line-height:1.6}
.aviso{color:#fde68a}.passos li{margin-bottom:6px;line-height:1.5}
footer{max-width:1160px;margin:0 auto;padding:0 22px 34px;color:#6f9a8e;font-size:13px}
</style></head><body>
<header>
<div><h1><span class="n">136</span> Ciência para Curiosos</h1>
<p class="sub">Método científico e experimentos caseiros <b>seguros</b>: monte o
desenho, registre observações e deixe os dados falarem.</p></div>
<nav class="pilulas"><span class="pilula"><b>local</b> 127.0.0.1:1360</span>
<span class="pilula">só experimentos seguros</span><span class="pilula">sem nuvem</span></nav>
</header>
<main>
<section class="topo">
<div class="vidro frasco"><h2>A hipótese <span class="tag">no frasco</span></h2>
<svg width="190" height="230" viewBox="0 0 190 230" aria-hidden="true">
<defs><linearGradient id="liq" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#a3e635"/><stop offset="1" stop-color="#16a34a"/></linearGradient></defs>
<path d="M78 14h34v52l44 96a30 30 0 0 1-27 44H61a30 30 0 0 1-27-44l44-96z"
fill="#ffffff10" stroke="#9fc6ba" stroke-width="3"/>
<path d="M52 150l26-58h34l26 58a24 24 0 0 1-22 36H74a24 24 0 0 1-22-36z" fill="url(#liq)" opacity=".85"/>
<circle class="bolha" cx="82" cy="188" r="7" fill="#ecfccb"/>
<circle class="bolha" cx="104" cy="196" r="5" fill="#ecfccb" style="animation-delay:1.1s"/>
<circle class="bolha" cx="94" cy="182" r="4" fill="#ecfccb" style="animation-delay:2s"/>
<rect x="70" y="6" width="50" height="14" rx="7" fill="#2f5d55"/>
</svg>
<p id="hipotese-frasco">Se… então…</p>
<p style="color:#9fc6ba;font-size:14px" id="seguranca"></p>
</div>
<div class="vidro"><h2>Catálogo seguro <span class="tag">escolha um</span></h2>
<div class="catalogo" id="catalogo"></div>
<div id="detalhe" style="margin-top:16px;line-height:1.55"></div>
</div>
</section>

<section class="vidro" style="margin-top:16px"><h2>Montar o experimento</h2>
<label for="titulo">Título</label><input id="titulo">
<label for="pergunta">Pergunta de pesquisa</label><input id="pergunta">
<label for="hipotese">Hipótese (se…, então…)</label><input id="hipotese">
<div class="dupla">
<div><label for="independente">Variável independente (o que muda)</label><input id="independente"></div>
<div><label for="dependente">Variável dependente (o que mede)</label><input id="dependente"></div>
</div>
<label for="controles">Controles — um por linha (o que fica igual)</label>
<textarea id="controles" rows="3"></textarea>
<label><input type="checkbox" id="esperado" checked style="width:auto"> A hipótese prevê que o valor medido vai <b>subir</b></label>
</section>

<section class="vidro" style="margin-top:16px"><h2>Registrar observações</h2>
<div class="dupla">
<div><label for="dia">Dia</label><input id="dia" type="number" min="1" value="1"></div>
<div><label for="valor">Valor medido</label><input id="valor" type="number" step="any" placeholder="ex.: 2.4"></div>
</div>
<label for="nota">Nota (opcional)</label><input id="nota" placeholder="ex.: primeiras folhas">
<p style="display:flex;gap:10px;flex-wrap:wrap;margin-top:16px">
<button class="sec" id="adicionar">Adicionar observação</button>
<button class="acao" id="analisar">Analisar dados</button>
<button class="sec" id="limpar">Limpar observações</button></p>
<table><thead><tr><th>Dia</th><th>Valor</th><th>Nota</th></tr></thead>
<tbody id="tabela"></tbody></table>
</section>

<section class="grade" id="numeros"></section>
<section class="vidro" style="margin-top:16px"><h2>Veredito <span class="tag">dos dados</span></h2>
<p id="veredito">Registre observações e clique em Analisar dados.</p>
<div id="avisos"></div>
<h2 style="margin-top:18px">Próximos passos</h2>
<ol class="passos" id="passos"></ol>
</section>
</main>
<footer>ARA 136 · método científico local · só experimentos caseiros seguros (água quente e circuitos sempre com um adulto) · 127.0.0.1:1360</footer>
<script>
var esc=function(s){return String(s).replace(/[&<>"]/g,function(c){
return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]})};
var observacoes=[],catalogo=[];
function campo(id){return document.getElementById(id)}
function desenharTabela(){
  campo("tabela").innerHTML=observacoes.slice().sort(function(a,b){return a.dia-b.dia})
    .map(function(o){return "<tr><td>"+o.dia+"</td><td>"+o.valor+"</td><td>"+esc(o.nota||"")+"</td></tr>"}).join("")
    ||'<tr><td colspan="3" style="color:#9fc6ba">Nenhuma observação ainda.</td></tr>';
}
function escolher(e){
  document.querySelectorAll(".exp").forEach(function(b){
    b.classList.toggle("ativo",b.dataset.id===e.id)});
  campo("titulo").value=e.nome;
  campo("pergunta").value=e.pergunta;
  campo("hipotese").value=e.hipotese_sugerida;
  campo("hipotese-frasco").textContent=e.hipotese_sugerida;
  campo("independente").value=e.variavel_independente;
  campo("dependente").value=e.variavel_dependente;
  campo("controles").value=e.controles.join("\n");
  campo("seguranca").textContent="Segurança: "+e.seguranca;
  campo("detalhe").innerHTML="<p><b>Materiais:</b> "+esc(e.materiais.join(" · "))+
    "</p><ol class='passos'>"+e.passos.map(function(p){
      return "<li>"+esc(p)+"</li>"}).join("")+"</ol>";
}
campo("hipotese").addEventListener("input",function(){
  campo("hipotese-frasco").textContent=campo("hipotese").value||"Se… então…"});
campo("adicionar").onclick=function(){
  var dia=Number(campo("dia").value),valor=Number(campo("valor").value);
  if(!dia||campo("valor").value==="")return;
  observacoes.push({dia:dia,valor:valor,nota:campo("nota").value});
  campo("dia").value=dia+1;campo("valor").value="";campo("nota").value="";
  desenharTabela()};
campo("limpar").onclick=function(){observacoes=[];desenharTabela()};
campo("analisar").onclick=function(){
  var projeto={titulo:campo("titulo").value,pergunta:campo("pergunta").value,
    hipotese:campo("hipotese").value,
    variavel_independente:campo("independente").value,
    variavel_dependente:campo("dependente").value,
    controles:campo("controles").value.split("\n").filter(function(s){return s.trim()}),
    observacoes:observacoes,esperado_sobe:campo("esperado").checked};
  fetch("/api/analisar",{method:"POST",headers:{"content-type":"application/json"},
    body:JSON.stringify(projeto)}).then(function(r){return r.json()}).then(function(d){
    if(d.erro){campo("veredito").textContent=d.erro;return}
    campo("veredito").textContent=d.veredito;
    campo("numeros").innerHTML=
      '<div class="vidro"><div class="num">'+d.qualidade_desenho+'/100</div><div class="rotulo">qualidade do desenho</div></div>'+
      '<div class="vidro"><div class="num">'+d.total_observacoes+'</div><div class="rotulo">observações</div></div>'+
      '<div class="vidro"><div class="num">'+d.media+'</div><div class="rotulo">média</div></div>'+
      '<div class="vidro"><div class="num">'+(d.tendencia_por_dia>0?"+":"")+d.tendencia_por_dia+'</div><div class="rotulo">tendência por dia</div></div>'+
      '<div class="vidro"><div class="num">'+(d.variacao_percentual>0?"+":"")+d.variacao_percentual+'%</div><div class="rotulo">variação total</div></div>';
    campo("avisos").innerHTML=(d.avisos||[]).map(function(a){
      return '<p class="aviso">⚠ '+esc(a)+"</p>"}).join("");
    campo("passos").innerHTML=d.proximos_passos.map(function(p){
      return "<li>"+esc(p)+"</li>"}).join("")})};
fetch("/api/demo").then(function(r){return r.json()}).then(function(d){
  catalogo=d.catalogo;
  campo("catalogo").innerHTML=catalogo.map(function(e){
    return '<button class="exp" data-id="'+e.id+'"><b>'+esc(e.nome)+"</b><span>"+
      esc(e.area)+" · "+e.dias+" dia(s)</span></button>"}).join("");
  document.querySelectorAll(".exp").forEach(function(b){
    b.onclick=function(){escolher(catalogo.filter(function(e){
      return e.id===b.dataset.id})[0])}});
  escolher(catalogo[0]);
  observacoes=d.projeto.observacoes;desenharTabela();
  campo("titulo").value=d.projeto.titulo;
  campo("analisar").click()});
</script></body></html>
`
