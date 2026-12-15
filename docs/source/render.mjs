import fs from 'node:fs';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
function render(source,lang) {
 const pt=lang==="pt", L=pt?0:1, C=pt?2:3;
 const W=595.28,H=841.89,M=47,R=W-M, bodyW=R-M;
 const navy=[.065,.13,.22], teal=[.035,.42,.31], ink=[.12,.18,.24], muted=[.34,.42,.48], pale=[.93,.97,.945], lineColor=[.82,.88,.89], white=[1,1,1];
 const regular=[278,278,355,556,556,889,667,191,333,333,389,584,278,333,278,278,556,556,556,556,556,556,556,556,556,556,278,278,584,584,584,556,1015,667,667,722,722,667,611,778,722,278,500,667,556,833,722,778,667,778,722,667,611,722,667,944,667,667,611,278,278,278,469,556,333,556,556,500,556,556,278,556,556,222,222,500,222,833,556,556,556,556,333,500,278,556,500,722,500,500,500,334,260,334,584];
 const bold=[278,333,474,556,556,889,722,238,333,333,389,584,278,333,278,278,556,556,556,556,556,556,556,556,556,556,333,333,584,584,584,611,975,722,722,722,722,667,611,778,722,278,556,722,611,833,722,778,667,778,722,667,611,722,667,944,667,667,611,333,278,333,584,556,333,556,611,556,611,556,333,611,611,278,278,556,278,889,611,611,611,611,389,556,333,611,556,778,556,556,500,389,280,389,584];
 const norm=s=>String(s).replace(/[\u2013\u2014\u2212]/g,"-").replace(/[\u2018\u2019]/g,"'").replace(/[\u201c\u201d]/g,'"').replace(/\u2026/g,"...").replace(/\u00a0/g," ").replace(/\u2192/g,"->").replace(/\u2248/g,"~").replace(/\u2264/g,"<=").replace(/\u2265/g,">=").replace(/\u03c0/g,"pi");
 const encode=s=>{let out="";for(const ch of norm(s)){const n=ch.charCodeAt(0);if(n<32||n>255)throw Error("unsupported glyph "+ch);out+=n>126?"\\"+n.toString(8).padStart(3,"0"):"\\()".includes(ch)?"\\"+ch:ch;}return "("+out+")";};
 const width=(s,sz,font="F1")=>[...norm(s)].reduce((a,c)=>{if(font==="F3")return a+600;let b=c.normalize("NFD").replace(/[\u0300-\u036f]/g,"")[0];let i=b.charCodeAt(0)-32;return a+((font==="F2"?bold:regular)[i]??850);},0)*sz/1000;
 function wrap(s,sz,max,font="F1"){const out=[];for(const para of norm(s).split("\n")){let cur="";for(let word of para.split(/\s+/)){if(!word)continue;while(width(word,sz,font)>max){if(cur){out.push(cur);cur="";}let n=word.length-1;while(n>1&&width(word.slice(0,n),sz,font)>max)n--;out.push(word.slice(0,n));word=word.slice(n);}if(!cur)cur=word;else if(width(cur+" "+word,sz,font)<=max)cur+=" "+word;else{out.push(cur);cur=word;}}out.push(cur);}return out;}
 let pages=[],page=null,y=0,starts=[],stat={maxRight:0,minY:999,overflow:0},labels=[];
 const num=n=>Number(n.toFixed(2));
 function add(s){page.push(s);}
 function rect(x,y,w,h,c){if(x<0||y<0||x+w>W+.01||y+h>H+.01)throw Error("rectangle overflow");add(`${c.join(" ")} rg ${num(x)} ${num(y)} ${num(w)} ${num(h)} re f`);}
 function line(x1,y1,x2,y2,c=lineColor,w=.7){add(`${c.join(" ")} RG ${w} w ${num(x1)} ${num(y1)} m ${num(x2)} ${num(y2)} l S`);}
 function text(s,x,y,sz=11,font="F1",color=ink){s=norm(s);const right=x+width(s,sz,font);if(x<0||right>W-8||y<12||y+sz>H)throw Error("text overflow "+s.slice(0,80));stat.maxRight=Math.max(stat.maxRight,right);stat.minY=Math.min(stat.minY,y);add(`BT /${font} ${sz} Tf ${color.join(" ")} rg 1 0 0 1 ${num(x)} ${num(y)} Tm ${encode(s)} Tj ET`);}
 function newPage(label){page=[];pages.push(page);labels.push(label);}
 function footer(n){line(M,43,R,43);text("AI TO SILICON  /  "+(pt?"EDIÇÃO 2026":"2026 EDITION"),M,28,8,"F2",muted);text(String(n).padStart(2,"0"),R-15,28,8,"F2",muted);}
 function header(tag,title,sub=""){newPage(title);rect(0,H-9,W,9,teal);text(tag.toUpperCase(),M,H-44,9,"F2",teal);let ty=H-78;for(const s of wrap(title,25,bodyW,"F2")){text(s,M,ty,25,"F2",navy);ty-=29;}if(sub){for(const s of wrap(sub,13,bodyW,"F1")){text(s,M,ty-1,13,"F1",muted);ty-=17;}}line(M,ty-2,R,ty-2);y=ty-23;footer(pages.length);}
 function body(s,{size=11.2,leading=15.8,x=M,w=bodyW,col=ink}={}){const ls=wrap(s,size,w);for(const l of ls){text(l,x,y,size,"F1",col);y-=leading;}y-=8;}
 function section(heading,s){
  const isCode=heading==="!code",isDiagram=heading==="!diagram";
  if(isCode){const sz=9.2,max=bodyW-24;let rows=[];for(const l of norm(s).split("\n")){let p=l;while(width(p,sz,"F3")>max){const cap=Math.floor(max/(sz*.6));let idx=p.lastIndexOf(" ",cap);if(idx<Math.floor(cap/2))idx=cap;rows.push(p.slice(0,idx));p="  "+p.slice(idx).trimStart();}rows.push(p);}let h=rows.length*13+16;if(y-h<57)return false;rect(M,y-h+6,bodyW,h,pale);rect(M,y-h+6,3,h,teal);let z=y-7;for(const r of rows){text(r,M+12,z,sz,"F3",navy);z-=13;}y-=h+22;return true;}
  if(isDiagram){let arr=s.split("|").map(x=>x.trim());const gap=12,bw=(bodyW-gap*(arr.length-1))/arr.length,bh=52;if(y-bh<57)return false;for(let i=0;i<arr.length;i++){const x=M+i*(bw+gap);rect(x,y-bh+5,bw,bh,pale);rect(x,y-bh+5,bw,3,teal);let ls=wrap(arr[i],10.3,bw-13,"F2"),z=y-17+(ls.length-1)*6;for(let l of ls){text(l,x+(bw-width(l,10.3,"F2"))/2,z,10.3,"F2",navy);z-=13;}if(i<arr.length-1){const xx=x+bw,yy=y-22;line(xx+2,yy,xx+gap-3,yy,teal,1);line(xx+gap-6,yy+3,xx+gap-3,yy,teal,1);line(xx+gap-6,yy-3,xx+gap-3,yy,teal,1);}}y-=bh+25;return true;}
  const callout=/^(Revisão|Review|Cumulative|Exercício|Exercise|Exemplo|Example|Worked|Numerical|Complete first|Cálculo completo)/i.test(heading);
  const sz=11.3, leading=16.4, pad=callout?11:0, xx=M+pad, ww=bodyW-pad*2;
  const hs=wrap(heading,12.4,ww,"F2"),paras=String(s).split("\n").map(p=>wrap(p,sz,ww));
  const lines=paras.reduce((a,p)=>a+p.length,0),pgap=6;
  const top=y+15,bottom=top-(hs.length*16+6+lines*leading+(paras.length-1)*pgap+25);
  if(bottom<58)return false;
  if(callout){rect(M,bottom,bodyW,top-bottom,pale);rect(M,bottom,3,top-bottom,teal);y-=3;}
  for(const l of hs){text(l,xx,y,12.4,"F2",teal);y-=16;}
  y-=6;
  for(let i=0;i<paras.length;i++){for(const l of paras[i]){text(l,xx,y,sz,"F1",ink);y-=leading;}if(i<paras.length-1)y-=pgap;}
  y=bottom-18;return true;
 }
 // Cover: original vector diagram, no personal imagery.
 newPage("Cover");
 rect(0,0,W,H,navy);rect(0,H-13,W,13,teal);rect(M,H-106,82,3,[.28,.81,.53]);
 text(pt?"COLEÇÃO DE ENGENHARIA":"ENGINEERING SERIES",M,H-81,11,"F2",[.65,.92,.74]);
 let t=H-157;for(const l of (pt?["Inteligência","Artificial","Avançado"]:["Artificial","Intelligence","Advanced"])){const z=l.length>16?28:48;text(l,M,t,z,"F2",white);t-=z+12;}
 for(const l of wrap(pt?"Matemática aplicada, redes neurais, Transformers e inferência embarcada com Go e ESP32.":"Applied mathematics, neural networks, Transformers and embedded inference with Go and ESP32.",17,bodyW)){text(l,M,t-4,17,"F1",[.77,.86,.90]);t-=24;}
 // Simple circuit network motif.
 const nodes=[[M+20,280],[M+20,220],[M+20,160],[M+140,250],[M+140,190],[M+260,220],[M+385,220]];
 for(const a of [0,1,2])for(const b of [3,4])line(...nodes[a],...nodes[b],[.18,.49,.36],1.2);
 for(const a of [3,4])line(...nodes[a],...nodes[5],[.18,.49,.36],1.2);
 line(...nodes[5],...nodes[6],[.28,.81,.53],2);
 for(let i=0;i<nodes.length;i++){const [x,z]=nodes[i];rect(x-8,z-8,16,16,i===6?[.28,.81,.53]:[.10,.57,.36]);}
 text("GO",M+242,194,11,"F2",white);text("ESP32",M+358,194,11,"F2",white);
 line(M,110,R,110,[.27,.43,.49]);
 text(pt?"FUNDAMENTOS AO NÍVEL AVANÇADO":"FOUNDATIONS TO ADVANCED",M,82,10,"F2",[.65,.92,.74]);
 text(pt?"18 capítulos  /  14 laboratórios  /  edição em português":"18 chapters  /  14 labs  /  English edition",M,58,11,"F1",white);
 // Table of contents placeholder after chapters are paginated.
 newPage("Contents");const tocIndex=pages.length-1;
 header(pt?"orientação":"orientation",pt?"Como estudar este livro":"How to study this book",pt?"Uma trilha prática e verificável":"A practical, verifiable learning path");
 section(pt?"Pré-requisitos":"Prerequisites",pt?"Programação intermediária, terminal Linux e conhecimento básico de funções e arrays. A parte de ESP32 começa sem pressupor experiência eletrônica. Use um computador com Go 1.22+, Arduino IDE 2 e um cabo USB de dados. Todos os exemplos iniciais usam biblioteca padrão de Go. A instalação inicial pode exigir internet; treino e inferência dos laboratórios funcionam offline. Não há necessidade de GPU.":"Intermediate programming, Linux terminal and basic familiarity with functions and arrays. ESP32 material assumes no electronics experience. Use a computer with Go 1.22+, Arduino IDE 2 and a USB data cable. Initial examples use the Go standard library. Initial installation may require internet; lab training and inference work offline. No GPU required.");
 section(pt?"Método de estudo":"Study method",pt?"Para cada capítulo, comece pela explicação intuitiva, analogia e exercício guiado. Depois derive as fórmulas no papel, reproduza o exemplo numérico, execute o laboratório indicado e altere uma variável por vez. Registre hipótese, seed, dados, parâmetros, métricas e falhas. Resolva as revisões antes de ler a resposta. Use as referências numeradas para aprofundar definições, arquitetura e limitações. Reserve cerca de 8 a 12 semanas conforme sua disponibilidade; isso é uma sugestão, não uma duração validada.":"For each chapter, begin with the intuitive explanation, analogy and guided exercise. Then derive formulas on paper, reproduce the numerical example, run the indicated lab and change one variable at a time. Record hypothesis, seed, data, parameters, metrics and failures. Solve reviews before reading the answer. Use numbered references to deepen definitions, architecture and limitations. Allow roughly 8 to 12 weeks depending on availability; this is a suggestion, not a validated duration.");
 section(pt?"Entregável final":"Final deliverable",pt?"Dois projetos se complementam: uma rede XOR treinada em Go e executada no ESP32 (Lab 12), e um pequeno decoder de linguagem treinado em Go que aciona o LED do ESP32 pela USB (Lab 14). A linguagem roda no computador. Voz humana, gestos e visão real são extensões descritas; os laboratórios de sinais usam dados sintéticos. As limitações são parte do estudo, não resultados ocultados.":"Two projects complement one another: an XOR network trained in Go and executed on ESP32 (Lab 12), and a small language decoder trained in Go that controls ESP32's LED over USB (Lab 14). Language runs on the computer. Human speech, real gestures and vision are described extensions; signal labs use synthetic data. Limitations are part of the study, not hidden results.");
 section(pt?"Reprodutibilidade":"Reproducibility",pt?"O código acompanha o repositório do curso, com README em inglês e licença Apache-2.0. Não use a saída da rede como autorização para operações perigosas. No primeiro teste, mantenha somente o LED integrado, sem eletricidade de rede. Os firmwares exigem validação física pelo estudante.":"Code accompanies the course repository, with English README and Apache-2.0 license. Do not treat network output as authorization for hazardous operations. For the first test, use only the onboard LED, without mains electricity. Firmware requires physical validation by the learner.");
 for(let i=0;i<source.chapters.length;i++){
  let ch=source.chapters[i],number=String(i+1).padStart(2,"0");starts.push(pages.length+1);
  for(let p=0;p<ch[2].length;p++){
   let unit=ch[2][p],tag=(pt?"CAPÍTULO ":"CHAPTER ")+number+"  /  "+String(p+1).padStart(2,"0");
   header(tag,ch[L],unit[L]);
   for(let block of unit[2]){if(!section(block[L],block[C])){header(tag+"  /  "+(pt?"CONT.":"CONT."),ch[L],unit[L]);if(!section(block[L],block[C]))throw Error("block too tall: "+block[L]);}}
  }
 }
 header(pt?"apêndice a":"appendix a",pt?"Mapa dos laboratórios":"Lab map",pt?"Caminhos relativos à raiz do repositório":"Paths relative to repository root");
 const labs=[["01","firmware/01_blink","1"],["02","labs/02_math","2"],["03","labs/03_regression","3"],["04","labs/04_classification","4"],["05","labs/05_xor","5"],["06","labs/06_optimization","6"],["07","labs/07_signals","7"],["08","labs/08_tinyml","8-10"],["09","labs/09_language","12"],["10","labs/10_transformer","13"],["11","labs/11_quantization","16"],["12","firmware/12_inference","17"],["13","labs/13_audio","11"],["14","labs/14_local_assistant + firmware/14_local_assistant","18"]];
 rect(M,y-15,bodyW,26,navy);text("LAB",M+8,y-5,9,"F2",white);text(pt?"DIRETÓRIO":"DIRECTORY",M+52,y-5,9,"F2",white);text(pt?"CAP.":"CH.",R-42,y-5,9,"F2",white);y-=35;
 for(let i=0;i<labs.length;i++){const [n,path,ch]=labs[i];if(i%2===0)rect(M,y-7,bodyW,26,pale);text(n,M+8,y+2,10,"F2",teal);text(path,M+52,y+2,9.5,"F3",ink);text(ch,R-42,y+2,9.8,"F2",muted);y-=27;}
 y-=10;section(pt?"Execução local":"Local execution",pt?"Use bash scripts/run-all.sh para os laboratórios Go anteriores; o Lab 14 tem comandos próprios. O script é local, não uma pipeline CI. Consulte cada README antes de gravar firmware.":"Use bash scripts/run-all.sh for the earlier Go labs; Lab 14 has its own commands. The script is local, not a CI pipeline. Consult each README before uploading firmware.");
 header(pt?"apêndice b":"appendix b",pt?"Referências para aprofundamento":"References for further study",pt?"Documentação técnica e trabalhos fundamentais":"Technical documentation and foundational works");
 for(let ref of source.references){const desc=ref[0]+". "+ref[1], urls=ref.slice(2);const lines=wrap(desc,10.8,bodyW,"F2");let urlLines=urls.flatMap(u=>wrap(u,9.4,bodyW-8));let h=lines.length*14+urlLines.length*12+13;if(y-h<57)header(pt?"apêndice b / cont.":"appendix b / cont.",pt?"Referências para aprofundamento":"References for further study");for(let l of lines){text(l,M,y,10.8,"F2",navy);y-=14;}for(let l of urlLines){text(l,M+5,y,9.4,"F1",teal);y-=12;}y-=9;}
 // Fill contents with exact chapter start pages.
 page=pages[tocIndex];rect(0,H-9,W,9,teal);text(pt?"NAVEGAÇÃO":"NAVIGATION",M,H-44,9,"F2",teal);text(pt?"Sumário":"Contents",M,H-83,31,"F2",navy);line(M,H-104,R,H-104);let cy=H-132;
 for(let i=0;i<source.chapters.length;i++){if(i%2===0)rect(M,cy-8,bodyW,27,pale);text(String(i+1).padStart(2,"0"),M+9,cy,11,"F2",teal);let tl=wrap(source.chapters[i][L],11.5,bodyW-88);let tz=cy+(tl.length-1)*6;for(const l of tl){text(l,M+45,tz,11.5,"F1",ink);tz-=12;}let pg=String(starts[i]);text(pg,R-10-width(pg,12,"F2"),cy,12,"F2",navy);cy-=30;}
 text(pt?"Apêndices: mapa dos laboratórios e referências.":"Appendices: lab map and references.",M,cy-8,10.5,"F1",muted);footer(2);
 // ASCII PDF; standard fonts with WinAnsi, text remains selectable.
 function pack(streams){
  const obj=[null,"","", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>","<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>","<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>"];
  const kids=[];
  for(let cmds of streams){let st=cmds.join("\n")+"\n",sid=obj.length;obj.push("<< /Length "+st.length+" >>\nstream\n"+st+"endstream");let pid=obj.length;kids.push(pid+" 0 R");obj.push(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${W} ${H}] /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >> >> /Contents ${sid} 0 R >>`);}
  obj[1]="<< /Type /Catalog /Pages 2 0 R /PageLayout /SinglePage /Lang ("+(pt?"pt-BR":"en-US")+") >>";obj[2]="<< /Type /Pages /Count "+kids.length+" /Kids ["+kids.join(" ")+"] >>";
  const info=obj.length;obj.push("<< /Title "+encode(pt?"Inteligência Artificial: do modelo ao silício":"Artificial Intelligence: from model to silicon")+" /Subject (Go, ESP32, machine learning and Transformers) /Creator (AI to Silicon course) >>");
  let pdf="%PDF-1.4\n";const offsets=[0];for(let i=1;i<obj.length;i++){offsets.push(pdf.length);pdf+=i+" 0 obj\n"+obj[i]+"\nendobj\n";}
  const xref=pdf.length;pdf+="xref\n0 "+obj.length+"\n0000000000 65535 f \n";for(let i=1;i<obj.length;i++)pdf+=String(offsets[i]).padStart(10,"0")+" 00000 n \n";pdf+="trailer\n<< /Size "+obj.length+" /Root 1 0 R /Info "+info+" 0 R >>\nstartxref\n"+xref+"\n%%EOF\n";
  if(/[^\x00-\x7f]/.test(pdf))throw Error("PDF not ASCII");return pdf;
 }
 return {pdf:pack(pages),count:pages.length,starts,stat,labels,preview:pack([pages[0],pages[1],pages[3],pages.find((p,i)=>labels[i].includes(pt?"Transformers":"Transformers"))])};
}
const here=path.dirname(fileURLToPath(import.meta.url));
const source=JSON.parse(fs.readFileSync(path.join(here,'course.json'),'utf8'));
for(const [lang,dir] of [['pt','pt-BR'],['en','en-US']]){const r=render(source,lang);const out=path.join(here,'..',dir);fs.mkdirSync(out,{recursive:true});fs.writeFileSync(path.join(out,'AI-Advanced.pdf'),r.pdf,'ascii');console.log(lang,r.count,r.stat);}
