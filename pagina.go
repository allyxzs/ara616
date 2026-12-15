package main

// paginaHTML é o objeto: um arquivo de gavetas de aço com fitas de conversa
// etiquetadas penduradas ao lado. Sem CDN, sem fonte externa, só localhost.
const paginaHTML = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 616 — Arquivador de Chats</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;
background:repeating-linear-gradient(0deg,#4a3b2a 0 46px,#453626 46px 92px);color:#3a2e22}
.sala{max-width:1180px;margin:0 auto;padding:22px 18px 40px}
.placa{display:inline-block;background:#e7dcc3;border:2px solid #8a7554;border-radius:4px;
padding:8px 18px;box-shadow:0 3px 0 #2c2115;transform:rotate(-.6deg)}
.placa h1{margin:0;font-size:26px;letter-spacing:.5px}
.placa p{margin:2px 0 0;font-family:monospace;font-size:12.5px;color:#6b5a44}
.moveis{display:flex;gap:22px;margin-top:20px;align-items:flex-start;flex-wrap:wrap}
/* o arquivo de aço */
.arquivo{flex:0 0 300px;background:linear-gradient(90deg,#5d6a66,#7d8b86 12%,#66756f 88%,#4e5a55);
border:3px solid #39423e;border-radius:8px;padding:14px 14px 18px;box-shadow:8px 10px 0 rgba(0,0,0,.35)}
.arquivo .topo{font-family:monospace;color:#e8e2cf;font-size:12px;text-align:center;
letter-spacing:2px;margin-bottom:10px}
.gaveta{width:100%;text-align:left;cursor:pointer;margin-bottom:10px;border:2px solid #39423e;
border-radius:5px;padding:10px 12px 12px;background:linear-gradient(180deg,#8b9a94,#71827b);
box-shadow:inset 0 2px 0 rgba(255,255,255,.35),0 3px 0 #39423e;transition:transform .18s,box-shadow .18s;
font-family:inherit}
.gaveta:hover{transform:translateX(4px)}
.gaveta.aberta{transform:translateX(16px);background:linear-gradient(180deg,#a7b8b1,#87998f);
box-shadow:inset 0 2px 0 rgba(255,255,255,.4),-6px 5px 0 rgba(0,0,0,.3)}
.etiqueta{display:block;background:#f6efdc;border:1px solid #8a7554;border-radius:2px;
padding:3px 10px;font-family:monospace;font-size:14px;text-align:center;box-shadow:0 1px 0 #8a7554}
.puxador{display:block;width:86px;height:12px;margin:9px auto 0;border:3px solid #2f3834;
border-top:none;border-radius:0 0 12px 12px}
.gaveta .qtd{float:right;font-family:monospace;font-size:12px;color:#22302a}
/* o varal de fitas */
.varal{flex:1;min-width:320px;background:#f3ead8;border:2px solid #8a7554;border-radius:6px;
padding:16px 18px 20px;box-shadow:8px 10px 0 rgba(0,0,0,.3)}
.rotuladora{display:flex;gap:8px;flex-wrap:wrap;align-items:center;background:#b5533c;
border:2px solid #7c3524;border-radius:10px;padding:10px 12px;box-shadow:0 4px 0 #7c3524}
.rotuladora label{color:#fbe9dd;font-family:monospace;font-size:12px;letter-spacing:1px}
.rotuladora input{flex:1;min-width:160px;font-family:monospace;font-size:15px;padding:8px 10px;
border:none;border-radius:3px;background:#fffdf4;color:#3a2e22}
.rotuladora button{font-family:monospace;font-size:14px;padding:8px 16px;border:2px solid #7c3524;
border-radius:6px;background:#f6efdc;cursor:pointer;box-shadow:0 3px 0 #7c3524}
.rotuladora button:active{transform:translateY(2px);box-shadow:0 1px 0 #7c3524}
.contagem{font-family:monospace;font-size:13px;color:#6b5a44;margin:12px 2px 4px}
.fitas{display:flex;flex-direction:column;gap:0;margin-top:8px;max-height:520px;overflow:auto;padding:4px 2px}
.fita{position:relative;background:linear-gradient(180deg,#fffdf4,#f8f1de);border:1px solid #cbbd97;
border-left:8px solid #2e6f6a;padding:8px 12px 9px 14px;margin-bottom:7px;border-radius:2px;
box-shadow:0 2px 3px rgba(58,46,34,.18)}
.fita:nth-child(odd){transform:rotate(-.35deg)}.fita:nth-child(even){transform:rotate(.3deg)}
.fita .cab{font-family:monospace;font-size:11.5px;color:#6b5a44}
.fita .cab b{color:#b5533c;font-size:13px}
.fita p{margin:3px 0 0;font-size:15.5px;line-height:1.35;white-space:pre-wrap}
.fita .selo{position:absolute;right:10px;top:8px;font-family:monospace;font-size:10.5px;
border:1.5px solid #b5533c;color:#b5533c;border-radius:3px;padding:1px 6px;transform:rotate(4deg)}
.fita.sistema{border-left-color:#8a7554;background:#efe6cf;font-style:italic}
.fita.midia{border-left-color:#c99a2e}
.cola{margin-top:16px;background:#e7dcc3;border:2px dashed #8a7554;border-radius:6px;padding:12px 14px}
.cola h2{margin:0 0 6px;font-size:17px}
.cola p{margin:0 0 8px;font-size:13.5px;color:#6b5a44}
.cola textarea{width:100%;min-height:84px;font-family:monospace;font-size:12.5px;padding:8px;
border:1px solid #8a7554;border-radius:4px;background:#fffdf4}
.cola button{margin-top:8px;font-family:monospace;padding:7px 14px;border:2px solid #5d6a66;
border-radius:6px;background:#f6efdc;cursor:pointer}
.rodape{font-family:monospace;font-size:12px;color:#d8c9a8;margin-top:18px}
</style></head><body><div class="sala">
<div class="placa"><h1>ARA 616 · Arquivador de Chats</h1>
<p>conversas salvas e pesquisáveis — gavetas locais, nada sai da máquina</p></div>
<div class="moveis">
  <section class="arquivo" aria-label="Arquivo de gavetas por autor">
    <div class="topo">ARQUIVO · 616 · POR AUTOR</div>
    <div id="gavetas"></div>
  </section>
  <section class="varal" aria-label="Fitas de conversa">
    <form class="rotuladora" id="busca">
      <label for="consulta">ETIQUETA</label>
      <input id="consulta" placeholder="buscar sem acento: ata orcamento" autocomplete="off">
      <button type="submit">Puxar fitas</button>
    </form>
    <p class="contagem" id="contagem">abrindo as gavetas…</p>
    <div class="fitas" id="fitas"></div>
    <div class="cola">
      <h2>Arquivar outra conversa</h2>
      <p>Cole aqui uma exportação de chat (“[dd/mm/aaaa hh:mm] Autor: msg” ou
      “dd/mm/aaaa hh:mm - Autor: msg”). Fica só nesta máquina; segredos saem mascarados.</p>
      <textarea id="colada" placeholder="[15/12/2026 09:00] Ana: bom dia!"></textarea>
      <button id="arquivar" type="button">Arquivar nas gavetas</button>
    </div>
  </section>
</div>
<p class="rodape" id="rodape">demo: conversa fictícia local · 127.0.0.1:6160 · sem nuvem, sem CDN</p>
</div>
<script>
let autorAberto="", textoColado="";
const $=id=>document.getElementById(id);
function esc(s){return s.replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]))}
function desenharFitas(msgs,rotulo){
  $("contagem").textContent=rotulo+" — "+msgs.length+" fita(s) pendurada(s)";
  $("fitas").innerHTML=msgs.map(m=>
    '<article class="fita'+(m.sistema?" sistema":"")+(m.midia?" midia":"")+'">'+
    (m.midia?'<span class="selo">MÍDIA</span>':m.sistema?'<span class="selo">SISTEMA</span>':"")+
    '<div class="cab"><b>'+esc(m.autor)+'</b> · '+esc(m.quando)+' · #'+esc(m.hash)+'</div>'+
    "<p>"+esc(m.texto)+"</p></article>").join("")||"<p>Nenhuma fita nessa gaveta.</p>";
}
function desenharGavetas(stats,total){
  const nomes=Object.keys(stats.autores).sort((a,b)=>stats.autores[b]-stats.autores[a]||a.localeCompare(b));
  let html='<button class="gaveta'+(autorAberto===""?" aberta":"")+'" data-autor="">'+
    '<span class="etiqueta">TODAS AS FITAS <span class="qtd">'+total+'</span></span><span class="puxador"></span></button>';
  html+=nomes.map(n=>'<button class="gaveta'+(autorAberto===n?" aberta":"")+'" data-autor="'+esc(n)+'">'+
    '<span class="etiqueta">'+esc(n)+' <span class="qtd">'+stats.autores[n]+'</span></span><span class="puxador"></span></button>').join("");
  $("gavetas").innerHTML=html;
  document.querySelectorAll(".gaveta").forEach(g=>g.onclick=()=>{autorAberto=g.dataset.autor;buscar()});
}
async function buscar(){
  const r=await fetch("/api/buscar",{method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({texto:textoColado,consulta:$("consulta").value,autor:autorAberto})});
  const d=await r.json();
  desenharFitas(d.mensagens, autorAberto?("gaveta de "+autorAberto):"todas as gavetas");
  document.querySelectorAll(".gaveta").forEach(g=>g.classList.toggle("aberta",g.dataset.autor===autorAberto));
}
$("busca").onsubmit=e=>{e.preventDefault();buscar()};
$("arquivar").onclick=async()=>{
  textoColado=$("colada").value.trim(); autorAberto=""; $("consulta").value="";
  const r=await fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({texto:textoColado})});
  const d=await r.json();
  desenharGavetas(d.estatisticas,d.estatisticas.total);
  desenharFitas(d.mensagens,"conversa colada (só local)");
  $("rodape").textContent="conversa colada arquivada localmente · "+d.estatisticas.total+" mensagens · "+
    d.estatisticas.duplicadas+" duplicada(s) · segredos mascarados";
};
fetch("/api/demo").then(r=>r.json()).then(d=>{
  desenharGavetas(d.estatisticas,d.estatisticas.total);
  desenharFitas(d.mensagens,"demo fictícia");
  $("rodape").textContent=d.rotulo+" · "+d.estatisticas.total+" mensagens · "+
    d.estatisticas.unicas+" únicas · "+d.estatisticas.midia+" mídia · "+d.estatisticas.links+" link(s)";
});
</script></body></html>
`
