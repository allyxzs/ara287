package main

const Pagina = `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>ARA 287 · Segurança Digital em Grupo</title>
<style>*{box-sizing:border-box}body{margin:0;font-family:ui-monospace,Menlo,Consolas,monospace;color:#cffafe;background:radial-gradient(900px 480px at 10% -10%,#083344,#010409 60%)}
main{max-width:1120px;margin:auto;padding:28px}.pill{display:inline-block;padding:6px 14px;border:1px solid #155e75;border-radius:999px;color:#67e8f9}
h1{font-size:46px;margin:14px 0 4px;color:#ecfeff}.sub{color:#7dd3fc;max-width:760px;line-height:1.55;font-family:system-ui,sans-serif}
.grade{display:grid;grid-template-columns:1.35fr 1fr;gap:16px;margin-top:20px}@media(max-width:760px){.grade{grid-template-columns:1fr}}
.cartao{background:rgba(8,47,73,.35);border:1px solid rgba(34,211,238,.28);border-radius:22px;padding:20px;backdrop-filter:blur(10px)}
.numero{font-size:76px;font-weight:800;color:#22d3ee;line-height:1}.rot{color:#67e8f9}
.terminal{background:#010409;border:1px solid #164e63;border-radius:16px;padding:16px;white-space:pre-wrap;line-height:1.6;color:#a5f3fc}
.ok{color:#4ade80}.falta{color:#fbbf24}.alto{color:#f87171}
.barra{height:14px;background:#082f49;border-radius:999px;overflow:hidden}.barra i{display:block;height:100%;background:linear-gradient(90deg,#0891b2,#22d3ee)}
li{margin:8px 0}textarea{width:100%;min-height:120px;background:#010409;color:#cffafe;border:1px solid #164e63;border-radius:16px;padding:12px}
button{background:#22d3ee;color:#082f49;border:0;border-radius:999px;padding:11px 20px;font-weight:700;cursor:pointer}
pre{white-space:pre-wrap;color:#a5f3fc}</style></head><body><main>
<span class="pill">$ local e privado · 127.0.0.1:2870</span>
<h1>Segurança Digital<br>em Grupo</h1><p class="sub">Checklist anti-golpe da família ou da equipe e simulação local de mensagens suspeitas. Segredos sempre mascarados; nada sai da máquina.</p>
<div class="grade"><section class="cartao"><div class="numero" id="pontos">—</div><p class="rot" id="nivel"></p>
<div class="terminal" id="terminal">carregando…</div></section>
<aside><section class="cartao"><h2>Checklist do grupo</h2><div id="checks"></div></section>
<section class="cartao" style="margin-top:16px"><h2>Mensagens (simulação)</h2><ul id="msgs"></ul></section></aside></div>
<section class="cartao" style="margin-top:16px"><h2>Auditar o seu grupo (JSON)</h2><textarea id="entrada"></textarea>
<p><button onclick="enviar()">Auditar localmente</button></p><pre id="saida"></pre></section></main>
<script>
async function carregar(){const r=await (await fetch('/api/demo')).json();
 pontos.textContent=r.pontuacao_grupo+'/100';nivel.textContent=r.nivel+' · '+r.grupo;
 terminal.textContent=r.membros.map(m=>'$ '+m.nome+'  '+m.pontos+'/100'+(m.faltando.length?'\n  falta: '+m.faltando.join(', '):'  ✓ completo')).join('\n')
  +'\n\n$ plano\n'+r.plano_de_acao.map(p=>'  - '+p).join('\n');
 checks.innerHTML=Object.entries(r.resumo_checklist_pct).map(([k,v])=>'<p>'+k+' — '+v+'%</p><div class="barra"><i style="width:'+v+'%"></i></div>').join('');
 msgs.innerHTML=r.mensagens_analisadas.map(m=>'<li class="'+(m.risco>=60?'alto':'')+'"><b>risco '+m.risco+'</b> · '+m.de+'<br>'+m.veredito+'</li>').join('');}
async function enviar(){const resp=await fetch('/api/auditar',{method:'POST',headers:{'Content-Type':'application/json'},body:entrada.value});
 saida.textContent=JSON.stringify(await resp.json(),null,2);}
carregar();</script></body></html>`
