import fs from 'node:fs';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
function render(source,lang) {
 const pt=lang==="pt", L=pt?0:1, C=pt?2:3;
 const W=595.28,H=841.89,M=47,R=W-M, bodyW=R-M;
 const navy=[.065,.13,.22], teal=[.02,.44,.46], ink=[.12,.18,.24], muted=[.34,.42,.48], pale=[.93,.96,.96], lineColor=[.82,.88,.89], white=[1,1,1];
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
 function footer(n){line(M,43,R,43);text("FOR DUMMIES  /  "+(pt?"EDIÇÃO 2026":"2026 EDITION"),M,28,8,"F2",muted);text(String(n).padStart(2,"0"),R-15,28,8,"F2",muted);}
 function header(tag,title,sub=""){newPage(title);rect(0,H-9,W,9,teal);text(tag.toUpperCase(),M,H-44,9,"F2",teal);let ty=H-78;for(const s of wrap(title,25,bodyW,"F2")){text(s,M,ty,25,"F2",navy);ty-=29;}if(sub){for(const s of wrap(sub,13,bodyW,"F1")){text(s,M,ty-1,13,"F1",muted);ty-=17;}}line(M,ty-2,R,ty-2);y=ty-23;footer(pages.length);}
 function body(s,{size=11.2,leading=15.8,x=M,w=bodyW,col=ink}={}){const ls=wrap(s,size,w);for(const l of ls){text(l,x,y,size,"F1",col);y-=leading;}y-=8;}

 function isoScene(scene,s){
  const items=s.split("|").map(t=>t.trim()), h=173;
  if(y-h<57)return false;
  const top=y+2,bottom=top-h;
  rect(M,bottom,bodyW,h,pale);
  rect(M,bottom,3,h,teal);
  text(pt?"ILUSTRAÇÃO CONCEITUAL  /  VISTA ISOMÉTRICA":"CONCEPT ILLUSTRATION  /  ISOMETRIC VIEW",M+12,top-15,8.4,"F2",teal);
  const cols={teal:[.09,.56,.57],blue:[.23,.46,.71],gold:[.93,.65,.22],red:[.79,.32,.30],green:[.35,.65,.44],navy:[.10,.19,.29],light:[.75,.86,.87],gray:[.53,.62,.67],paper:[.96,.96,.90]};
  const shade=(c,k)=>c.map(v=>Math.max(0,Math.min(1,v*k)));
  function poly(pts,c,stroke=null){add(c.join(" ")+" rg "+(stroke?stroke.join(" ")+" RG .55 w ":"")+pts.map((p,i)=>num(p[0])+" "+num(p[1])+(i?" l":" m")).join(" ")+" h "+(stroke?"B":"f"));}
  function circle(x,y,r,c){const k=.55228475*r;add(c.join(" ")+" rg "+num(x+r)+" "+num(y)+" m "+[x+r,y+k,x+k,y+r,x,y+r,x-k,y+r,x-r,y+k,x-r,y,x-r,y-k,x-k,y-r,x,y-r,x+k,y-r,x+r,y-k,x+r,y].map(num).reduce((a,v,i)=>a+v+(i%6===5?" c ":" "),"")+"f");}
  function cube(x,y,w,d,z,c){
   const a=[x,y],b=[x+w,y+w*.48],cc=[x+w-d,y+w*.48+d*.48],e=[x-d,y+d*.48];
   const lift=p=>[p[0],p[1]+z];const A=lift(a),B=lift(b),C=lift(cc),E=lift(e);
   poly([a,b,B,A],shade(c,.70));poly([a,e,E,A],shade(c,.85));poly([A,B,C,E],shade(c,1.14),shade(c,.62));
  }
  function wave(x,z,amp=13,count=2,c=cols.teal){let last=null;for(let j=0;j<=36;j++){const p=[x-31+j*62/36,z+amp*Math.sin(j*count*2*Math.PI/36)];if(last)line(...last,...p,c,1.7);last=p;}}
  function chip(x,z,c=cols.teal){cube(x,z,36,32,6,c);cube(x+3,z+13,17,16,7,cols.navy);for(let j=0;j<5;j++){line(x-26+j*6,z+12+j*2.9,x-29+j*6,z+8+j*2.9,cols.gold,1.8);line(x+7+j*6,z+3+j*2.9,x+9+j*6,z-1+j*2.9,cols.gold,1.8);}}
  function stack(x,z,n,c=cols.blue){for(let i=0;i<n;i++)cube(x,z+i*7,28,28,4,i%2?shade(c,1.22):c);}
  function pixels(x,z,n=4,mode=0){for(let i=0;i<n;i++)for(let j=0;j<n;j++){let active=mode===0?j===1:mode===1?i===1:(i+j)%3===0;cube(x+(j-i)*12,z+(j+i)*5.76,11,11,active?4:1,active?cols.teal:cols.light);}}
  function bars(x,z,vals){for(let i=0;i<vals.length;i++)cube(x-22+i*13,z+i*2,10,9,vals[i],i===vals.length-1?cols.gold:cols.blue);}
  function graph(x,z,anomaly=false){const pts=anomaly?[-3,2,-4,3,-1,23]:[-8,-3,1,5,13,17];line(x-30,z-5,x-30,z+41,cols.gray,1);line(x-30,z-5,x+30,z-5,cols.gray,1);let last=null;for(let i=0;i<pts.length;i++){const p=[x-24+i*9.5,z+12+pts[i]];if(last)line(...last,...p,cols.teal,1.6);circle(...p,2.7,i===pts.length-1?cols.red:cols.blue);last=p;}}
  function net(x,z){const a=[[x-25,z+12],[x-25,z+36],[x,z+5],[x,z+25],[x,z+45],[x+26,z+25]];for(let i=0;i<2;i++)for(let j=2;j<5;j++)line(...a[i],...a[j],cols.gray,1);for(let j=2;j<5;j++)line(...a[j],...a[5],cols.gray,1);for(let i=0;i<a.length;i++)cube(a[i][0],a[i][1],7,7,6,i===5?cols.gold:cols.teal);}
  function laptop(x,z){cube(x,z,34,30,4,cols.gray);poly([[x-30,z+15],[x+4,z+31],[x+4,z+61],[x-30,z+45]],cols.navy);poly([[x-26,z+19],[x,z+32],[x,z+55],[x-26,z+43]],cols.blue);for(let j=0;j<4;j++)line(x-13+j*5,z+12+j*2.4,x-3+j*5,z+7+j*2.4,cols.navy,.8);}
  function led(x,z){cube(x,z,19,19,5,cols.gray);line(x-4,z+12,x-4,z+32,cols.navy,2);line(x+4,z+16,x+4,z+32,cols.navy,2);circle(x,z+34,12,cols.gold);circle(x-3,z+38,4,[1,.87,.49]);for(let j=0;j<7;j++){let a=j*Math.PI/3;line(x+16*Math.cos(a),z+34+16*Math.sin(a),x+21*Math.cos(a),z+34+21*Math.sin(a),cols.gold,1);}}
  function pageIcon(x,z){cube(x,z,28,24,3,cols.paper);for(let j=0;j<3;j++)line(x-8+j*5,z+13+j*2.4,x+10+j*5,z+21.6+j*2.4,cols.gray,1.6);}
  function mic(x,z){cube(x,z,18,18,3,cols.gray);line(x,z+12,x,z+24,cols.navy,3);rect(x-8,z+21,16,22,cols.navy);circle(x,z+43,8,cols.blue);for(let j=0;j<3;j++)line(x-5,z+27+j*4,x+5,z+27+j*4,cols.light,1);}
  function arrow(x,z,c=cols.teal){line(x-22,z+22,x+20,z+22,c,2);poly([[x+20,z+22],[x+12,z+27],[x+12,z+17]],c);}
  function check(x,z,ok=true){cube(x,z,26,26,5,ok?cols.green:cols.red);line(x-7,z+19,x-1,z+13,[1,1,1],2.5);line(x-1,z+13,x+12,z+26,[1,1,1],2.5);}
  function motion(x,z){cube(x,z,24,20,8,cols.blue);line(x,z+25,x+25,z+25,cols.teal,2);poly([[x+25,z+25],[x+17,z+30],[x+17,z+20]],cols.teal);line(x-10,z+20,x-10,z+53,cols.gold,2);poly([[x-10,z+53],[x-15,z+45],[x-5,z+45]],cols.gold);}
  function token(x,z){for(let j=0;j<3;j++)cube(x-20+j*18,z+j*4,15,14,10,[cols.teal,cols.blue,cols.gold][j]);}
  function house(x,z){cube(x,z,35,29,25,cols.paper);poly([[x-29,z+14+25],[x+6,z+31+25],[x-8,z+37+42]],cols.red);poly([[x+6,z+31+25],[x+35,z+17+25],[x+21,z+23+42],[x-8,z+37+42]],shade(cols.red,.82));poly([[x+4,z+2],[x+13,z+6],[x+13,z+22],[x+4,z+18]],cols.navy);}
  function icon(kind,x,z){
   if(kind==="laptop")return laptop(x,z);
   if(kind==="chip")return chip(x,z);
   if(kind==="led")return led(x,z);
   if(kind==="arrow")return arrow(x,z);
   if(kind==="number")return cube(x,z,18,18,16,cols.gold);
   if(kind==="vector")return token(x,z);
   if(kind==="matrix")return pixels(x-3,z,3,2);
   if(kind==="tensor"){for(let k=0;k<3;k++)pixels(x-3,z+k*10,3,2);return;}
   if(kind==="data")return stack(x,z,4);
   if(kind==="graph")return graph(x,z);
   if(kind==="anomaly")return graph(x,z,true);
   if(kind==="bars")return bars(x,z,[11,20,15,31]);
   if(kind==="smallbars")return bars(x,z,[6,9,7,12]);
   if(kind==="net")return net(x,z);
   if(kind==="wave")return wave(x,z+27,12,2);
   if(kind==="samples"){wave(x,z+27,10,2,cols.gray);for(let j=0;j<9;j++){let a=j*2*Math.PI/4;circle(x-28+j*7,z+27+10*Math.sin(a),2.5,cols.teal);}return;}
   if(kind==="filter"){pixels(x,z,3,2);cube(x+2,z+18,17,17,2,cols.gold);return;}
   if(kind==="motion")return motion(x,z);
   if(kind==="pixels")return pixels(x,z,4,0);
   if(kind==="mic")return mic(x,z);
   if(kind==="spectrum"){for(let j=0;j<5;j++)for(let k=0;k<4;k++)cube(x-12+(j-k)*8,z+(j+k)*4,7,7,2,((j+k*2)%4===0)?cols.gold:((j+k)%3===0)?cols.blue:cols.teal);return;}
   if(kind==="text")return pageIcon(x,z);
   if(kind==="token")return token(x,z);
   if(kind==="embed"){for(let j=0;j<3;j++)for(let k=0;k<3;k++)cube(x+(j-k)*11,z+(j+k)*5,9,9,5+(j+k)*3,[cols.blue,cols.teal,cols.gold][j]);return;}
   if(kind==="qkv"){for(let j=0;j<3;j++)cube(x-20+j*19,z+j*4,14,14,14,[cols.blue,cols.teal,cols.gold][j]);return;}
   if(kind==="check")return check(x,z);
   if(kind==="error"){bars(x,z,[30,18,10,5]);return;}
   if(kind==="optim"){for(let j=0;j<5;j++)cube(x-30+j*12,z+j*2,10,10,40-j*8,cols.blue);circle(x+19,z+17,5,cols.gold);return;}
   if(kind==="house")return house(x,z);
   if(kind==="alert"){cube(x,z,24,24,9,cols.red);rect(x-2,z+16,4,15,[1,1,1]);circle(x,z+12,2,[1,1,1]);return;}
   return cube(x,z,24,24,12,cols.blue);
  }
  const scenes=[
   ["laptop","arrow","chip","led"],["number","vector","matrix","tensor"],["data","graph","bars"],["text","bars","check"],["token","net","led"],["net","error","optim"],["wave","samples","filter"],["motion","chip","check"],["pixels","filter","check"],["graph","anomaly","alert"],["wave","mic","spectrum","check"],["text","token","embed"],["token","qkv","net","embed"],["data","net","stack","chip"],["text","chip","text"],["bars","smallbars","chip"],["laptop","stack","chip","led"],["text","net","check","house"]
  ];
  const kinds=scenes[scene-1];if(!kinds||kinds.length!==items.length)throw Error("Scene labels mismatch "+scene);
  const slot=bodyW/items.length;
  for(let i=0;i<items.length;i++){
    const x=M+slot*(i+.5),z=bottom+48;
    poly([[x-44,z-8],[x+2,z-28],[x+45,z-8],[x-1,z+12]],[.87,.92,.92]);
    icon(kinds[i]==="stack"?"data":kinds[i],x,z);
    if(i<items.length-1){const xx=x+slot/2;line(xx-10,z+30,xx+10,z+30,cols.gray,1.2);poly([[xx+10,z+30],[xx+5,z+33],[xx+5,z+27]],cols.gray);}
    const lines=wrap(items[i],10.2,slot-9,"F2");let yy=bottom+27;for(const l of lines){text(l,x-width(l,10.2,"F2")/2,yy,10.2,"F2",navy);yy-=12;}
  }
  y=bottom-17;return true;
 }

 let sceneIndex=0;
 function section(heading,s){
  if(heading==="!iso")return isoScene(sceneIndex,s);
  const isCode=heading==="!code",isDiagram=heading==="!diagram";
  if(isCode){const sz=9.2,max=bodyW-24;let rows=[];for(const l of norm(s).split("\n")){let p=l;while(width(p,sz,"F3")>max){const cap=Math.floor(max/(sz*.6));let idx=p.lastIndexOf(" ",cap);if(idx<Math.floor(cap/2))idx=cap;rows.push(p.slice(0,idx));p="  "+p.slice(idx).trimStart();}rows.push(p);}let h=rows.length*13+16;if(y-h<57)return false;rect(M,y-h+6,bodyW,h,pale);rect(M,y-h+6,3,h,teal);let z=y-7;for(const r of rows){text(r,M+12,z,sz,"F3",navy);z-=13;}y-=h+9;return true;}
  if(isDiagram){let arr=s.split("|").map(x=>x.trim());const gap=12,bw=(bodyW-gap*(arr.length-1))/arr.length,bh=52;if(y-bh<57)return false;for(let i=0;i<arr.length;i++){const x=M+i*(bw+gap);rect(x,y-bh+5,bw,bh,pale);rect(x,y-bh+5,bw,3,teal);let ls=wrap(arr[i],10.3,bw-13,"F2"),z=y-17+(ls.length-1)*6;for(let l of ls){text(l,x+(bw-width(l,10.3,"F2"))/2,z,10.3,"F2",navy);z-=13;}if(i<arr.length-1){const xx=x+bw,yy=y-22;line(xx+2,yy,xx+gap-3,yy,teal,1);line(xx+gap-6,yy+3,xx+gap-3,yy,teal,1);line(xx+gap-6,yy-3,xx+gap-3,yy,teal,1);}}y-=bh+14;return true;}
  const callout=/^(Revisão|Review|Cumulative|Exercício|Exercise|Exemplo|Example|Worked|Numerical|Complete first|Cálculo completo|Respostas|Answers)/i.test(heading);
  const sz=11.05, leading=15.4, pad=callout?11:0, xx=M+pad, ww=bodyW-pad*2;
  const hs=wrap(heading,12.1,ww,"F2"),ls=wrap(s,sz,ww),h=hs.length*15+ls.length*leading+14+(callout?11:0);
  if(y-h<56)return false;
  if(callout){rect(M,y-h+5,bodyW,h+5,pale);rect(M,y-h+5,3,h+5,teal);y-=4;}
  for(const l of hs){text(l,xx,y,12.1,"F2",teal);y-=15;}
  y-=2;
  for(const l of ls){text(l,xx,y,sz,"F1",ink);y-=leading;}
  y-=callout?16:11;return true;
 }
 // Cover: original vector diagram, no personal imagery.
 newPage("Cover");
 rect(0,0,W,H,navy);rect(0,H-13,W,13,teal);rect(M,H-106,82,3,[.25,.82,.78]);
 text("AI TO SILICON  /  BEGINNER SERIES",M,H-81,11,"F2",[.61,.88,.86]);
 let t=H-157;for(const l of (["Artificial","Intelligence","For Dummies"])){const z=l.length>16?28:48;text(l,M,t,z,"F2",white);t-=z+12;}
 for(const l of wrap(pt?"Um guia teórico e ilustrado para entender inteligência artificial, do primeiro conceito ao assistente residencial.":"An illustrated theoretical guide to artificial intelligence, from first concepts to a home assistant.",17,bodyW)){text(l,M,t-4,17,"F1",[.77,.86,.90]);t-=24;}
 // Simple circuit network motif.
 const nodes=[[M+20,280],[M+20,220],[M+20,160],[M+140,250],[M+140,190],[M+260,220],[M+385,220]];
 for(const a of [0,1,2])for(const b of [3,4])line(...nodes[a],...nodes[b],[.17,.45,.50],1.2);
 for(const a of [3,4])line(...nodes[a],...nodes[5],[.17,.45,.50],1.2);
 line(...nodes[5],...nodes[6],[.25,.82,.78],2);
 for(let i=0;i<nodes.length;i++){const [x,z]=nodes[i];rect(x-8,z-8,16,16,i===6?[.25,.82,.78]:[.12,.58,.61]);}
 text("GO",M+242,194,11,"F2",white);text("ESP32",M+358,194,11,"F2",white);
 line(M,110,R,110,[.27,.43,.49]);
 text(pt?"NÍVEL INICIANTE  /  SEM PRÉ-REQUISITOS":"BEGINNER LEVEL  /  NO PREREQUISITES",M,82,10,"F2",[.61,.88,.86]);
 text(pt?"18 capítulos  /  teoria e ilustrações  /  português":"18 chapters  /  theory and illustrations  /  English",M,58,11,"F1",white);
 // Table of contents placeholder after chapters are paginated.
 newPage("Contents");const tocIndex=pages.length-1;
 header(pt?"orientação":"orientation",pt?"Como estudar este livro":"How to study this book",pt?"Uma trilha prática e verificável":"A practical, verifiable learning path");

 section(pt?"Para quem é este livro":"Who this book is for",pt?"Para quem nunca estudou inteligência artificial, redes neurais ou microcontroladores. Não é necessário programar, instalar software ou resolver equações. Os capítulos seguem os mesmos 18 temas da edição Advanced, mas explicam os conceitos em linguagem cotidiana. Leia na ordem proposta; termos técnicos aparecem com uma explicação de sua finalidade.":"For readers who have never studied AI, neural networks or microcontrollers. You do not need to program, install software or solve equations. Chapters follow the same 18 topics as the Advanced edition, explaining concepts in everyday language. Read in order; technical terms come with an explanation of their purpose.");
 section(pt?"Como utilizar cada capítulo":"How to use each chapter",pt?"Leia a ideia principal e a analogia. Observe a ilustração isométrica e acompanhe a sequência de informações. Depois leia o exemplo cotidiano e responda às perguntas de fixação sem consultar as respostas. Compare sua explicação com as respostas e faça a atividade final. As figuras são esquemas conceituais, não diagramas de ligação elétrica nem representações exatas de hardware.":"Read the main idea and analogy. Examine the isometric illustration and follow the information flow. Then read the everyday example and answer the knowledge check without looking at the answers. Compare your explanation with the answers and do the final activity. Figures are conceptual sketches, not wiring diagrams or exact hardware representations.");
 section(pt?"O resultado do estudo":"The study outcome",pt?"Ao terminar, você deverá ser capaz de explicar o caminho dos dados ao modelo, distinguir treino e inferência, entender o papel de tokens e atenção e descrever como uma IA especializada pode controlar um LED de forma limitada. A prática, as fórmulas e os laboratórios estão nos dois PDFs Artificial-Advanced.":"By the end, you should be able to explain the path from data to model, distinguish training from inference, understand the role of tokens and attention, and describe how specialized AI can control an LED in a limited way. Practice, formulas and labs are in the two Artificial-Advanced PDFs.");
 section(pt?"Sobre a coleção":"About the series",pt?"Este é um guia independente de iniciação do projeto AI to Silicon, sem vínculo com outras séries editoriais. O código e a edição avançada estão no repositório do curso, sob licença Apache-2.0. Não há necessidade de adquirir equipamento para ler esta edição.":"This is an independent introductory guide from the AI to Silicon project, not affiliated with other publishing series. Code and advanced material are in the course repository under Apache-2.0. No equipment purchase is required to read this edition.");
 for(let i=0;i<source.chapters.length;i++){
  sceneIndex=i+1;let ch=source.chapters[i],number=String(i+1).padStart(2,"0");starts.push(pages.length+1);
  for(let p=0;p<ch[2].length;p++){
   let unit=ch[2][p],tag=(pt?"CAPÍTULO ":"CHAPTER ")+number+"  /  "+String(p+1).padStart(2,"0");
   header(tag,ch[L],unit[L]);
   for(let block of unit[2]){if(!section(block[L],block[C])){header(tag+"  /  "+(pt?"CONT.":"CONT."),ch[L],unit[L]);if(!section(block[L],block[C]))throw Error("block too tall: "+block[L]);}}
  }
 }

 header(pt?"síntese":"synthesis",pt?"A IA em uma única história":"AI in one story",pt?"Revisão integradora":"Integrated review");
 section(pt?"Dos dados à decisão":"From data to decision",pt?"Sensores e texto geram informações. A representação numérica organiza essas informações. Um modelo transforma entradas em previsões. Treinamento usa exemplos e uma medida de perda para aprender pesos; inferência usa esses pesos sem repetir o treinamento. Avaliação separada mede erros e limitações. Redes profundas aprendem várias transformações; Transformers usam atenção para relacionar tokens. Quantização e TinyML ajudam a adaptar modelos a equipamentos menores.":"Sensors and text generate information. Numeric representation organizes that information. A model transforms inputs into predictions. Training uses examples and a loss measure to learn weights; inference uses those weights without repeating training. Separate evaluation measures errors and limitations. Deep networks learn multiple transformations; Transformers use attention to relate tokens. Quantization and TinyML help adapt models to smaller equipment.");
 section("!diagram",pt?"Dados | Treino | Inferência | Validação":"Data | Training | Inference | Validation");
 section(pt?"Explique com suas próprias palavras":"Explain in your own words",pt?"1. Por que um modelo precisa de dados representativos? 2. Qual a diferença entre um token e um embedding? 3. Por que atenção não é busca literal? 4. Por que um comando físico precisa de validação? 5. Em quais partes do projeto o ESP32 executa IA e em quais ele é apenas um atuador?":"1. Why does a model need representative data? 2. What is the difference between a token and an embedding? 3. Why is attention not literal search? 4. Why does a physical command require validation? 5. In which parts of the project does ESP32 run AI and in which is it just an actuator?");
 section(pt?"Gabarito resumido":"Short answer key",pt?"1. Para aprender padrões úteis em situações novas. 2. Token é uma unidade identificada; embedding é uma representação numérica aprendida. 3. Atenção combina vetores de acordo com relevância aprendida. 4. Previsões podem errar; software restringe ações. 5. No XOR, a rede executa no ESP32; no assistente, o modelo textual executa no PC e o ESP32 controla o LED.":"1. To learn useful patterns in new situations. 2. A token is an identified unit; an embedding is a learned numeric representation. 3. Attention combines vectors according to learned relevance. 4. Predictions can be wrong; software constrains actions. 5. In XOR, the network runs on ESP32; in the assistant, the text model runs on the PC and ESP32 controls the LED.");
 header(pt?"referências":"references",pt?"Referências para aprofundamento":"References for further study",pt?"Documentação técnica e trabalhos fundamentais":"Technical documentation and foundational works");
 for(let ref of source.references){const desc=ref[0]+". "+ref[1], urls=ref.slice(2);const lines=wrap(desc,10.8,bodyW,"F2");let urlLines=urls.flatMap(u=>wrap(u,9.4,bodyW-8));let h=lines.length*14+urlLines.length*12+13;if(y-h<57)header(pt?"referências / cont.":"references / cont.",pt?"Referências para aprofundamento":"References for further study");for(let l of lines){text(l,M,y,10.8,"F2",navy);y-=14;}for(let l of urlLines){text(l,M+5,y,9.4,"F1",teal);y-=12;}y-=9;}
 // Fill contents with exact chapter start pages.
 page=pages[tocIndex];rect(0,H-9,W,9,teal);text(pt?"NAVEGAÇÃO":"NAVIGATION",M,H-44,9,"F2",teal);text(pt?"Sumário":"Contents",M,H-83,31,"F2",navy);line(M,H-104,R,H-104);let cy=H-132;
 for(let i=0;i<source.chapters.length;i++){if(i%2===0)rect(M,cy-8,bodyW,27,pale);text(String(i+1).padStart(2,"0"),M+9,cy,11,"F2",teal);text(source.chapters[i][L],M+45,cy,12,"F1",ink);let pg=String(starts[i]);text(pg,R-10-width(pg,12,"F2"),cy,12,"F2",navy);cy-=30;}
 text(pt?"Ao final: revisão integradora e referências.":"At the end: integrated review and references.",M,cy-8,10.5,"F1",muted);footer(2);
 // ASCII PDF; standard fonts with WinAnsi, text remains selectable.
 function pack(streams){
  const obj=[null,"","", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>","<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>","<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>"];
  const kids=[];
  for(let cmds of streams){let st=cmds.join("\n")+"\n",sid=obj.length;obj.push("<< /Length "+st.length+" >>\nstream\n"+st+"endstream");let pid=obj.length;kids.push(pid+" 0 R");obj.push(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${W} ${H}] /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >> >> /Contents ${sid} 0 R >>`);}
  obj[1]="<< /Type /Catalog /Pages 2 0 R /PageLayout /SinglePage /Lang ("+(pt?"pt-BR":"en-US")+") >>";obj[2]="<< /Type /Pages /Count "+kids.length+" /Kids ["+kids.join(" ")+"] >>";
  const info=obj.length;obj.push("<< /Title "+encode("Artificial-Intelligence-For-Dummies")+" /Subject (Go, ESP32, machine learning and Transformers) /Creator (AI to Silicon course) >>");
  let pdf="%PDF-1.4\n";const offsets=[0];for(let i=1;i<obj.length;i++){offsets.push(pdf.length);pdf+=i+" 0 obj\n"+obj[i]+"\nendobj\n";}
  const xref=pdf.length;pdf+="xref\n0 "+obj.length+"\n0000000000 65535 f \n";for(let i=1;i<obj.length;i++)pdf+=String(offsets[i]).padStart(10,"0")+" 00000 n \n";pdf+="trailer\n<< /Size "+obj.length+" /Root 1 0 R /Info "+info+" 0 R >>\nstartxref\n"+xref+"\n%%EOF\n";
  if(/[^\x00-\x7f]/.test(pdf))throw Error("PDF not ASCII");return pdf;
 }
 return {pdf:pack(pages),count:pages.length,starts,stat,labels,preview:pack([pages[0],pages[1],pages[3],pages.find((p,i)=>labels[i].includes(pt?"Transformers":"Transformers"))])};
}
const here=path.dirname(fileURLToPath(import.meta.url));
const source=JSON.parse(fs.readFileSync(path.join(here,'course-beginner.json'),'utf8'));
for(const [lang,dir] of [['pt','pt-BR'],['en','en-US']]){const r=render(source,lang);const out=path.join(here,'..',dir);fs.mkdirSync(out,{recursive:true});fs.writeFileSync(path.join(out,'Artificial-Intelligence-For-Dummies.pdf'),r.pdf,'ascii');console.log(lang,r.count,r.stat);}
