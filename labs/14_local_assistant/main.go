package main

import (
 "bufio"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "math"
 "math/rand"
 "os"
 "os/exec"
 "sort"
 "strings"
 "time"
 "unicode"
)

const d, h, maxLen = 8, 12, 16
var actions = []string{"ON", "OFF", "STATUS", "UNKNOWN"}
type sample struct { text string; y int }
var train = []sample{
 {"acenda a luz",0},{"ligue a lampada",0},{"pode acender a luz",0},{"quero a luz ligada",0},{"ative a iluminacao",0},{"deixe a lampada acesa",0},{"ligue o led",0},{"preciso de luz acesa",0},
 {"apague a luz",1},{"desligue a lampada",1},{"pode apagar a luz",1},{"quero a luz desligada",1},{"desative a iluminacao",1},{"deixe a lampada apagada",1},{"desligue o led",1},{"preciso de luz apagada",1},
 {"a luz esta ligada",2},{"qual o estado da lampada",2},{"verifique a iluminacao",2},{"consulte o estado do led",2},{"a lampada esta acesa",2},{"mostre o estado da luz",2},{"o led esta ligado",2},{"a luz esta apagada",2},
 {"qual a capital do brasil",3},{"toque musica",3},{"abra a porta",3},{"acenda o forno",3},{"nao ligue a luz",3},{"ligue e desligue a luz",3},{"bom dia",3},{"qual a temperatura",3},{"apague o forno",3},{"ligue a televisao",3},
}
var test = []sample{{"por favor acenda a lampada",0},{"quero o led aceso",0},{"por favor desligue a luz",1},{"quero o led apagado",1},{"qual o estado da iluminacao",2},{"a lampada esta desligada",2},{"abra a janela",3},{"nao apague a lampada",3},{"acenda e apague o led",3},{"ligue o forno",3}}

// Compositional training data; evaluation strings are kept out of training.
func init() {
 held := map[string]bool{}; for _, s := range test { held[strings.Join(words(s.text), " ")] = true }
 addSample := func(t string, y int) { if !held[strings.Join(words(t), " ")] { train = append(train, sample{t,y}) } }
 for _, target := range []string{"a luz", "a lampada", "o led", "a iluminacao"} {
  for _, pre := range []string{"", "por favor ", "agora ", "voce pode "} {
   for _, verb := range []string{"acenda", "ligue", "ative"} { addSample(pre+verb+" "+target,0) }
   for _, verb := range []string{"apague", "desligue", "desative"} { addSample(pre+verb+" "+target,1) }
  }
  for _, t := range []string{"qual o estado de ", "verifique ", "consulte ", "mostre o estado de "} { addSample(t+target,2) }
  for _, v := range []string{"aceso", "acesa", "ligado", "ligada"} { addSample("quero "+target+" "+v,0); addSample(target+" esta "+v,2) }
  for _, v := range []string{"apagado", "apagada", "desligado", "desligada"} { addSample("quero "+target+" "+v,1); addSample(target+" esta "+v,2) }
 }
}

func words(s string) []string {
 s=strings.ToLower(s); s=strings.NewReplacer("á","a","à","a","â","a","ã","a","é","e","ê","e","í","i","ó","o","ô","o","õ","o","ú","u","ç","c").Replace(s)
 return strings.FieldsFunc(s,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)})
}

// One causal decoder block, evaluated only at the final separator position.
// Each matrix is row-major; parameters and gradients have identical layouts.
type Model struct { Vocab map[string]int; E,P,Q,K,V,O,F,G,W []float64 }
func newModel() *Model {
 set:=map[string]bool{}; for _,s:=range train {for _,w:=range words(s.text){set[w]=true}}
 keys:=[]string{}; for w:=range set {keys=append(keys,w)};sort.Strings(keys)
 vocab:=map[string]int{"<unk>":0,"<sep>":1};for _,w:=range keys {vocab[w]=len(vocab)}
 m:=&Model{Vocab:vocab,E:make([]float64,len(vocab)*d),P:make([]float64,maxLen*d),Q:make([]float64,d*d),K:make([]float64,d*d),V:make([]float64,d*d),O:make([]float64,d*d),F:make([]float64,d*h),G:make([]float64,h*d),W:make([]float64,d*4)}
 rng:=rand.New(rand.NewSource(42)); for _,p:=range m.params(){for i:=range p{p[i]=rng.NormFloat64()*.16}}
 return m
}
func(m *Model)params()[][]float64{return [][]float64{m.E,m.P,m.Q,m.K,m.V,m.O,m.F,m.G,m.W}}
func(m *Model)ids(s string) []int { ws:=words(s); if len(ws)>=maxLen {ws=ws[:maxLen-1]}; ids:=[]int{};for _,w:=range ws{ids=append(ids,m.Vocab[w])};return append(ids,1) }
func vec(n int)[]float64{return make([]float64,n)}
func dot(x,y []float64)float64{s:=0.;for i,v:=range x{s+=v*y[i]};return s}
func mv(x,w []float64,n int)[]float64{y:=vec(n);for i,v:=range x{for j:=range y{y[j]+=v*w[i*n+j]}};return y}
func add(x,y []float64){for i,v:=range y{x[i]+=v}}
func soft(x []float64)[]float64{m:=x[0];for _,v:=range x{m=math.Max(m,v)};p:=vec(len(x));s:=0.;for i,v:=range x{p[i]=math.Exp(v-m);s+=p[i]};for i:=range p{p[i]/=s};return p}

// Vector-Jacobian product of y=xW. Accumulates dW and returns dx.
func back(x,w,dy,dw []float64)[]float64{dx:=vec(len(x));n:=len(dy);for i,v:=range x{for j,g:=range dy{dw[i*n+j]+=v*g;dx[i]+=w[i*n+j]*g}};return dx}

// Returns probabilities and, when y>=0, performs one analytic SGD step.
func(m *Model)step(ids []int,y int,lr float64)[]float64{
 n:=len(ids);x,k,v:=make([][]float64,n),make([][]float64,n),make([][]float64,n)
 for i,id:=range ids{x[i]=vec(d);copy(x[i],m.E[id*d:(id+1)*d]);add(x[i],m.P[i*d:(i+1)*d]);k[i]=mv(x[i],m.K,d);v[i]=mv(x[i],m.V,d)}
 last:=x[n-1];q:=mv(last,m.Q,d);scale:=1/math.Sqrt(d);scores:=vec(n);for i:=range scores{scores[i]=dot(q,k[i])*scale};a:=soft(scores)
 c:=vec(d);for i,vi:=range v{for j,z:=range vi{c[j]+=a[i]*z}}
 r:=mv(c,m.O,d);add(r,last);f:=mv(r,m.F,h);for i:=range f{f[i]=math.Max(0,f[i])};z:=mv(f,m.G,d);add(z,r);p:=soft(mv(z,m.W,4));if y<0{return p}
 g:=make([][]float64,9);for i,w:=range m.params(){g[i]=vec(len(w))};dl:=append([]float64(nil),p...);dl[y]--
 dz:=back(z,m.W,dl,g[8]);df:=back(f,m.G,dz,g[7]);for i:=range df{if f[i]<=0{df[i]=0}};dr:=back(r,m.F,df,g[6]);add(dr,dz);dc:=back(c,m.O,dr,g[5]);dx:=make([][]float64,n);da:=vec(n);for i:=range dx{dx[i]=vec(d);da[i]=dot(dc,v[i]);dv:=vec(d);for j:=range dv{dv[j]=a[i]*dc[j]};add(dx[i],back(x[i],m.V,dv,g[4]))};add(dx[n-1],dr)
 dq:=vec(d);mean:=dot(a,da);for i:=range a{ds:=a[i]*(da[i]-mean)*scale;dk:=vec(d);for j:=range dk{dk[j]=ds*q[j];dq[j]+=ds*k[i][j]};add(dx[i],back(x[i],m.K,dk,g[3]))};add(dx[n-1],back(last,m.Q,dq,g[2]));for i,id:=range ids{add(g[0][id*d:(id+1)*d],dx[i]);add(g[1][i*d:(i+1)*d],dx[i])}
 for i,w:=range m.params(){for j:=range w{w[j]-=lr*math.Max(-5,math.Min(5,g[i][j]))}};return p
}
func argmax(p []float64)int{j:=0;for i:=range p{if p[i]>p[j]{j=i}};return j}
func(m *Model)fit(){rng:=rand.New(rand.NewSource(43));for ep:=0;ep<250;ep++{loss:=0.;for _,i:=range rng.Perm(len(train)){s:=train[i];p:=m.step(m.ids(s.text),s.y,.025);loss-=math.Log(math.Max(p[s.y],1e-15))};if ep%50==0||ep==249{fmt.Printf("epoch=%d loss=%.5f\n",ep,loss/float64(len(train)))}}}

// Guardrails are separate from learned intent. Unknown vocabulary, explicit negation,
// multiple opposing verbs and non-light targets fail closed for this LED-only lab.
func(m *Model)decide(s string)(int,float64){
 ws:=words(s);if len(ws)==0||len(ws)>=maxLen{return 3,0};target,on,off,unknown:=false,false,false,0
 for _,w:=range ws{switch w{case "nao","nunca","nem","sem","forno","porta","janela","televisao","motor":return 3,0;case "luz","lampada","led","iluminacao":target=true;case "ligue","acenda","ative","acender":on=true;case "desligue","apague","desative","apagar":off=true};if m.Vocab[w]==0{unknown++}}
 if !target||(on&&off)||float64(unknown)/float64(len(ws))>.5{return 3,0};p:=m.step(m.ids(s),-1,0);j:=argmax(p);if p[j]<.75||(on&&j==1)||(off&&j==0){return 3,p[j]};return j,p[j]
}
func(m *Model)evaluate(){var matrix [4][4]int;raw:=0;for _,s:=range test{p:=m.step(m.ids(s.text),-1,0);if argmax(p)==s.y{raw++};j,c:=m.decide(s.text);matrix[s.y][j]++;fmt.Printf("want=%-7s got=%-7s p=%.3f %s\n",actions[s.y],actions[j],c,s.text)};fmt.Printf("raw model accuracy: %d/%d; guarded confusion rows=true, cols=predicted: %v\n",raw,len(test),matrix)}
func save(m *Model,path string)error{b,e:=json.Marshal(m);if e!=nil{return e};return os.WriteFile(path,b,0600)}
func load(path string)(*Model,error){b,e:=os.ReadFile(path);if e!=nil{return nil,e};var m Model;if e=json.Unmarshal(b,&m);e!=nil{return nil,e};sizes:=[]int{len(m.Vocab)*d,maxLen*d,d*d,d*d,d*d,d*d,d*h,h*d,d*4};if m.Vocab["<unk>"]!=0||m.Vocab["<sep>"]!=1{return nil,errors.New("invalid vocabulary")};for _,id:=range m.Vocab{if id<0||id>=len(m.Vocab){return nil,errors.New("invalid token id")}};for i,p:=range m.params(){if len(p)!=sizes[i]{return nil,errors.New("invalid checkpoint shape")};for _,v:=range p{if math.IsNaN(v)||math.IsInf(v,0){return nil,errors.New("invalid checkpoint value")}}};return &m,nil}

type device interface{command(string)(string,error)}
type sim struct{on bool}
func(s *sim)command(a string)(string,error){switch a{case "ON":s.on=true;case "OFF":s.on=false;case "STATUS":default:return "",errors.New("invalid command")};if s.on{return "STATE ON",nil};return "STATE OFF",nil}
type serial struct{f *os.File}
func(s *serial)command(a string)(string,error){if a!="ON"&&a!="OFF"&&a!="STATUS"{return "",errors.New("invalid command")};if _,e:=fmt.Fprintln(s.f,a);e!=nil{return "",e};end:=time.Now().Add(4*time.Second);line:=[]byte{};b:=make([]byte,1);for time.Now().Before(end){n,e:=s.f.Read(b);if e!=nil&&e!=io.EOF{return "",e};if n==0{continue};if b[0]=='\n'{r:=strings.TrimSpace(string(line));line=line[:0];if r=="STATE ON"||r=="STATE OFF"{if a!="STATUS"&&r!="STATE "+a{return "",errors.New("unexpected state")};return r,nil}}else if len(line)<128{line=append(line,b[0])}else{line=line[:0]}};return "",errors.New("device timeout")}
func main(){mode:=flag.String("mode","train","train, eval or chat");path:=flag.String("model","assistant.json","checkpoint path");port:=flag.String("port","","optional Ubuntu serial device; default simulator");flag.Parse();if *mode=="train"{m:=newModel();m.fit();m.evaluate();if e:=save(m,*path);e!=nil{panic(e)};return};m,e:=load(*path);if e!=nil{panic(e)};if *mode=="eval"{m.evaluate();return};if *mode!="chat"{panic("unknown mode")};var dev device=&sim{};if *port!=""{if !strings.HasPrefix(*port,"/dev/ttyUSB")&&!strings.HasPrefix(*port,"/dev/ttyACM"){panic("use actual USB serial port")};if e:=exec.Command("stty","-F",*port,"115200","cs8","-cstopb","-parenb","-ixon","-ixoff","-crtscts","raw","-echo","min","0","time","2").Run();e!=nil{panic(e)};f,e:=os.OpenFile(*port,os.O_RDWR,0);if e!=nil{panic(e)};defer f.Close();time.Sleep(2*time.Second);dev=&serial{f}}
 fmt.Println("Local LED assistant. Type Portuguese commands; Ctrl-D exits.");scan:=bufio.NewScanner(os.Stdin);for scan.Scan(){j,p:=m.decide(scan.Text());if j==3{fmt.Printf("UNKNOWN (%.2f): no action\n",p);continue};state,e:=dev.command(actions[j]);if e!=nil{fmt.Println("Device error:",e);continue};fmt.Printf("%s (%.2f) -> %s\n",actions[j],p,state)};if e:=scan.Err();e!=nil{panic(e)}
}
