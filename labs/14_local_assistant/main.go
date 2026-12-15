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

// EN: Model dimensions: embedding width 8, FFN hidden width 12, up to 16 token positions.
// PT: Dimensões do modelo: embedding 8, camada oculta FFN 12, até 16 posições de token.
const d, h, maxLen = 8, 12, 16
// EN: Output indices are a fixed action vocabulary shared by training and execution.
// PT: Índices de saída formam vocabulário fixo de ações compartilhado entre treino e execução.
var actions = []string{"ON", "OFF", "STATUS", "UNKNOWN"}
// EN: A training example stores text and the expected action index.
// PT: Um exemplo de treino armazena texto e índice da ação esperada.
type sample struct { text string; y int }
// EN: Seed examples cover light-on, light-off, status and unsupported requests.
// PT: Exemplos iniciais cobrem ligar, desligar, consultar e pedidos não suportados.
var train = []sample{
 {"acenda a luz",0},{"ligue a lampada",0},{"pode acender a luz",0},{"quero a luz ligada",0},{"ative a iluminacao",0},{"deixe a lampada acesa",0},{"ligue o led",0},{"preciso de luz acesa",0},
 {"apague a luz",1},{"desligue a lampada",1},{"pode apagar a luz",1},{"quero a luz desligada",1},{"desative a iluminacao",1},{"deixe a lampada apagada",1},{"desligue o led",1},{"preciso de luz apagada",1},
 {"a luz esta ligada",2},{"qual o estado da lampada",2},{"verifique a iluminacao",2},{"consulte o estado do led",2},{"a lampada esta acesa",2},{"mostre o estado da luz",2},{"o led esta ligado",2},{"a luz esta apagada",2},
 {"qual a capital do brasil",3},{"toque musica",3},{"abra a porta",3},{"acenda o forno",3},{"nao ligue a luz",3},{"ligue e desligue a luz",3},{"bom dia",3},{"qual a temperatura",3},{"apague o forno",3},{"ligue a televisao",3},
}
// EN: Small development evaluation set, excluded from template expansion by exact normalized text.
// PT: Pequeno conjunto de avaliação de desenvolvimento, excluído da expansão por texto normalizado exato.
var test = []sample{{"por favor acenda a lampada",0},{"quero o led aceso",0},{"por favor desligue a luz",1},{"quero o led apagado",1},{"qual o estado da iluminacao",2},{"a lampada esta desligada",2},{"abra a janela",3},{"nao apague a lampada",3},{"acenda e apague o led",3},{"ligue o forno",3}}

// EN: Compositional training data; exact normalized evaluation strings are excluded from expansion.
// PT: Dados de treino composicionais; textos de avaliação normalizados exatos são excluídos da expansão.
func init() {
 // EN: Build a set of normalized evaluation strings to avoid exact duplicates.
 // PT: Cria conjunto de textos de avaliação normalizados para evitar duplicatas exatas.
 held := map[string]bool{}; for _, s := range test { held[strings.Join(words(s.text), " ")] = true }
 // EN: Append generated examples only when their normalized text is not held out.
 // PT: Adiciona exemplos gerados somente quando o texto normalizado não está reservado.
 addSample := func(t string, y int) { if !held[strings.Join(words(t), " ")] { train = append(train, sample{t,y}) } }
 // EN: Expand supported targets with Portuguese prefixes, verbs and state descriptions.
 // PT: Expande alvos suportados com prefixos, verbos e descrições de estado em português.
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

// EN: Normalize case and listed Portuguese accents, then split into letter/digit tokens.
// PT: Normaliza caixa e acentos portugueses listados e divide em tokens de letras/dígitos.
func words(s string) []string {
 s=strings.ToLower(s); s=strings.NewReplacer("á","a","à","a","â","a","ã","a","é","e","ê","e","í","i","ó","o","ô","o","õ","o","ú","u","ç","c").Replace(s)
 return strings.FieldsFunc(s,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)})
}

// EN: One causal decoder block, evaluated only at the final separator position.
// EN: Each matrix is row-major; parameters and gradients have identical layouts.
// PT: Um bloco decoder causal, avaliado somente na posição do separador final.
// PT: Cada matriz é organizada por linhas; parâmetros e gradientes têm layouts idênticos.
type Model struct { Vocab map[string]int; E,P,Q,K,V,O,F,G,W []float64 }
// EN: Build vocabulary from training only and initialize all trainable tensors.
// PT: Cria vocabulário somente do treino e inicializa todos os tensores treináveis.
func newModel() *Model {
 // EN: Collect unique tokens from the expanded training corpus.
 // PT: Coleta tokens únicos do corpus de treino expandido.
 set:=map[string]bool{}; for _,s:=range train {for _,w:=range words(s.text){set[w]=true}}
 // EN: Sort vocabulary for stable IDs across runs.
 // PT: Ordena vocabulário para IDs estáveis entre execuções.
 keys:=[]string{}; for w:=range set {keys=append(keys,w)};sort.Strings(keys)
 // EN: Reserve zero for unknown words and one for the final separator.
 // PT: Reserva zero para palavras desconhecidas e um para separador final.
 vocab:=map[string]int{"<unk>":0,"<sep>":1};for _,w:=range keys {vocab[w]=len(vocab)}
 // EN: Allocate token/position embeddings, attention matrices, FFN and output projection.
 // PT: Aloca embeddings de token/posição, matrizes de atenção, FFN e projeção de saída.
 m:=&Model{Vocab:vocab,E:make([]float64,len(vocab)*d),P:make([]float64,maxLen*d),Q:make([]float64,d*d),K:make([]float64,d*d),V:make([]float64,d*d),O:make([]float64,d*d),F:make([]float64,d*h),G:make([]float64,h*d),W:make([]float64,d*4)}
 // EN: Initialize parameters with reproducible small Gaussian values to break symmetry.
 // PT: Inicializa parâmetros com pequenos valores gaussianos reproduzíveis para quebrar simetria.
 rng:=rand.New(rand.NewSource(42)); for _,p:=range m.params(){for i:=range p{p[i]=rng.NormFloat64()*.16}}
 return m
}
// EN: Return tensor slices in a fixed order shared by training, validation and tests.
// PT: Retorna slices de tensores em ordem fixa compartilhada por treino, validação e testes.
func(m *Model)params()[][]float64{return [][]float64{m.E,m.P,m.Q,m.K,m.V,m.O,m.F,m.G,m.W}}
// EN: Convert normalized words to IDs, truncate to leave room, append final separator.
// PT: Converte palavras normalizadas em IDs, trunca para deixar espaço e acrescenta separador final.
func(m *Model)ids(s string) []int { ws:=words(s); if len(ws)>=maxLen {ws=ws[:maxLen-1]}; ids:=[]int{};for _,w:=range ws{ids=append(ids,m.Vocab[w])};return append(ids,1) }
// EN: Allocate a zero-filled vector of the requested width.
// PT: Aloca vetor preenchido com zeros da largura solicitada.
func vec(n int)[]float64{return make([]float64,n)}
// EN: Sum pairwise products of vectors with matching dimensions.
// PT: Soma produtos elemento a elemento de vetores com dimensões correspondentes.
func dot(x,y []float64)float64{s:=0.;for i,v:=range x{s+=v*y[i]};return s}
// EN: Multiply a row vector by a flattened row-major matrix with n output columns.
// PT: Multiplica vetor linha por matriz linearizada em ordem de linhas com n colunas de saída.
func mv(x,w []float64,n int)[]float64{y:=vec(n);for i,v:=range x{for j:=range y{y[j]+=v*w[i*n+j]}};return y}
// EN: Accumulate the second vector into the first in place.
// PT: Acumula o segundo vetor no primeiro, no próprio buffer.
func add(x,y []float64){for i,v:=range y{x[i]+=v}}
// EN: Compute stable softmax by subtracting maximum score before exponentiation.
// PT: Calcula softmax estável subtraindo escore máximo antes da exponenciação.
func soft(x []float64)[]float64{m:=x[0];for _,v:=range x{m=math.Max(m,v)};p:=vec(len(x));s:=0.;for i,v:=range x{p[i]=math.Exp(v-m);s+=p[i]};for i:=range p{p[i]/=s};return p}

// EN: Vector-Jacobian product of y=xW. Accumulates dW and returns dx.
// PT: Produto vetor-Jacobiano de y=xW. Acumula dW e retorna dx.
func back(x,w,dy,dw []float64)[]float64{dx:=vec(len(x));n:=len(dy);for i,v:=range x{for j,g:=range dy{dw[i*n+j]+=v*g;dx[i]+=w[i*n+j]*g}};return dx}

// EN: Returns probabilities and, when y>=0, performs one analytic SGD step.
// PT: Retorna probabilidades e, quando y>=0, executa um passo analítico de SGD.
func(m *Model)step(ids []int,y int,lr float64)[]float64{
 // EN: Allocate representations, keys and values for each position in the context.
 // PT: Aloca representações, keys e values para cada posição no contexto.
 n:=len(ids);x,k,v:=make([][]float64,n),make([][]float64,n),make([][]float64,n)
 // EN: Combine token and position embeddings and project keys and values.
 // PT: Combina embeddings de token e posição e projeta keys e values.
 for i,id:=range ids{x[i]=vec(d);copy(x[i],m.E[id*d:(id+1)*d]);add(x[i],m.P[i*d:(i+1)*d]);k[i]=mv(x[i],m.K,d);v[i]=mv(x[i],m.V,d)}
 // EN: Query only the final separator; it may attend to every input position.
 // PT: Consulta somente o separador final; ele pode atender a todas as posições de entrada.
 last:=x[n-1];q:=mv(last,m.Q,d);
 // EN: Scale dot products by inverse square root of head width.
 // PT: Escala produtos escalares pelo inverso da raiz da largura da cabeça.
 scale:=1/math.Sqrt(d);scores:=vec(n);for i:=range scores{scores[i]=dot(q,k[i])*scale};
 // EN: Normalize attention scores across all context positions.
 // PT: Normaliza escores de atenção em todas as posições do contexto.
 a:=soft(scores)
 // EN: Compute context as weighted sum of value vectors.
 // PT: Calcula contexto como soma ponderada dos vetores value.
 c:=vec(d);for i,vi:=range v{for j,z:=range vi{c[j]+=a[i]*z}}
 // EN: Apply attention output projection, residual, ReLU FFN, second residual and class softmax.
 // PT: Aplica projeção de saída da atenção, residual, FFN ReLU, segunda residual e softmax de classes.
 r:=mv(c,m.O,d);
 // EN: First identity residual adds the last input representation.
 // PT: Primeira residual de identidade soma a última representação de entrada.
 add(r,last);
 // EN: Expand to FFN hidden width, then apply ReLU.
 // PT: Expande para largura oculta FFN e aplica ReLU.
 f:=mv(r,m.F,h);for i:=range f{f[i]=math.Max(0,f[i])};
 // EN: Project back to embedding width and add the FFN residual.
 // PT: Projeta de volta para largura do embedding e soma residual FFN.
 z:=mv(f,m.G,d);add(z,r);
 // EN: Project to four action logits and normalize to probabilities.
 // PT: Projeta para quatro logits de ação e normaliza em probabilidades.
 p:=soft(mv(z,m.W,4));
 // EN: Inference mode returns before allocating or applying gradients.
 // PT: Modo inferência retorna antes de alocar ou aplicar gradientes.
 if y<0{return p}
 // EN: Allocate gradients with matching tensor shapes; cross-entropy derivative is p-y.
 // PT: Aloca gradientes com shapes correspondentes; derivada da entropia cruzada é p-y.
 g:=make([][]float64,9);for i,w:=range m.params(){g[i]=vec(len(w))};
 // EN: Copy probabilities so the returned prediction is not mutated by the loss derivative.
 // PT: Copia probabilidades para que a previsão retornada não seja alterada pela derivada da perda.
 dl:=append([]float64(nil),p...);dl[y]--
 // EN: Backpropagate output projection, FFN, residuals and attention value path.
 // PT: Retropropaga projeção de saída, FFN, residuais e caminho value da atenção.
 dz:=back(z,m.W,dl,g[8]);
 // EN: Differentiate the second FFN projection; zero the gradient through inactive ReLUs.
 // PT: Deriva a segunda projeção FFN; zera o gradiente das ReLUs inativas.
 df:=back(f,m.G,dz,g[7]);for i:=range df{if f[i]<=0{df[i]=0}};
 // EN: Propagate the first FFN projection and add the residual gradient.
 // PT: Propaga a primeira projeção FFN e soma gradiente residual.
 dr:=back(r,m.F,df,g[6]);add(dr,dz);
 // EN: Propagate through the attention output projection.
 // PT: Propaga pela projeção de saída da atenção.
 dc:=back(c,m.O,dr,g[5]);
 // EN: Collect gradients flowing into every position from the value path.
 // PT: Coleta gradientes que chegam a cada posição pelo caminho value.
 dx:=make([][]float64,n);da:=vec(n);for i:=range dx{dx[i]=vec(d);da[i]=dot(dc,v[i]);dv:=vec(d);for j:=range dv{dv[j]=a[i]*dc[j]};add(dx[i],back(x[i],m.V,dv,g[4]))};
 // EN: The first residual sends a direct gradient to the final input.
 // PT: A primeira residual envia gradiente direto à última entrada.
 add(dx[n-1],dr)
 // EN: Backpropagate attention scores through softmax, keys, query and embeddings.
 // PT: Retropropaga escores de atenção por softmax, keys, query e embeddings.
 dq:=vec(d);
 // EN: Softmax Jacobian uses attention-weighted mean of upstream gradients.
 // PT: Jacobiano da softmax usa média dos gradientes ponderada pela atenção.
 mean:=dot(a,da);
 // EN: Compute scaled score derivatives; accumulate key and query gradients.
 // PT: Calcula derivadas dos escores escalados; acumula gradientes de key e query.
 for i:=range a{ds:=a[i]*(da[i]-mean)*scale;dk:=vec(d);for j:=range dk{dk[j]=ds*q[j];dq[j]+=ds*k[i][j]};add(dx[i],back(x[i],m.K,dk,g[3]))};
 // EN: Propagate the final query gradient into the final token representation.
 // PT: Propaga gradiente da query final para a representação do último token.
 add(dx[n-1],back(last,m.Q,dq,g[2]));
 // EN: Accumulate token and position embedding gradients; repeated tokens share a row.
 // PT: Acumula gradientes de embeddings de token e posição; tokens repetidos compartilham linha.
 for i,id:=range ids{add(g[0][id*d:(id+1)*d],dx[i]);add(g[1][i*d:(i+1)*d],dx[i])}
 // EN: Apply componentwise clipping and SGD only after all gradients are computed.
 // PT: Aplica clipping por componente e SGD somente depois de calcular todos os gradientes.
 for i,w:=range m.params(){for j:=range w{w[j]-=lr*math.Max(-5,math.Min(5,g[i][j]))}};return p
}
// EN: Select the index of the largest probability; ties keep the first index.
// PT: Seleciona índice da maior probabilidade; empates mantêm o primeiro índice.
func argmax(p []float64)int{j:=0;for i:=range p{if p[i]>p[j]{j=i}};return j}
// EN: Train for 250 epochs, shuffle examples reproducibly and report average cross-entropy.
// PT: Treina por 250 épocas, embaralha exemplos de forma reproduzível e informa entropia cruzada média.
func(m *Model)fit(){rng:=rand.New(rand.NewSource(43));for ep:=0;ep<250;ep++{loss:=0.;for _,i:=range rng.Perm(len(train)){s:=train[i];p:=m.step(m.ids(s.text),s.y,.025);loss-=math.Log(math.Max(p[s.y],1e-15))};if ep%50==0||ep==249{fmt.Printf("epoch=%d loss=%.5f\n",ep,loss/float64(len(train)))}}}

// EN: Guardrails are separate from learned intent. Explicit blocked words, opposing verbs, missing light targets and excessive unknown vocabulary cause rejection.
// PT: Validações são separadas da intenção aprendida. Termos bloqueados, verbos opostos, ausência de alvo de luz e excesso de vocabulário desconhecido provocam rejeição.
func(m *Model)decide(s string)(int,float64){
 // EN: Reject empty or excessively long requests before model inference.
 // PT: Rejeita pedidos vazios ou longos demais antes da inferência.
 ws:=words(s);if len(ws)==0||len(ws)>=maxLen{return 3,0};target,on,off,unknown:=false,false,false,0
 // EN: Scan explicit blocked terms, supported light targets and opposing action verbs.
 // PT: Verifica termos explicitamente bloqueados, alvos de luz suportados e verbos de ações opostas.
 for _,w:=range ws{switch w{case "nao","nunca","nem","sem","forno","porta","janela","televisao","motor":return 3,0;case "luz","lampada","led","iluminacao":target=true;case "ligue","acenda","ative","acender":on=true;case "desligue","apague","desative","apagar":off=true};if m.Vocab[w]==0{unknown++}}
 // EN: Reject unsupported or conflicting requests; require confidence and verb consistency.
 // PT: Rejeita pedidos não suportados ou conflitantes; exige confiança e consistência dos verbos.
 if !target||(on&&off)||float64(unknown)/float64(len(ws))>.5{return 3,0};p:=m.step(m.ids(s),-1,0);j:=argmax(p);if p[j]<.75||(on&&j==1)||(off&&j==0){return 3,p[j]};return j,p[j]
}
// EN: Report raw model accuracy separately from the guarded confusion matrix.
// PT: Informa acurácia bruta do modelo separadamente da matriz de confusão com validação.
func(m *Model)evaluate(){var matrix [4][4]int;raw:=0;for _,s:=range test{p:=m.step(m.ids(s.text),-1,0);if argmax(p)==s.y{raw++};j,c:=m.decide(s.text);matrix[s.y][j]++;fmt.Printf("want=%-7s got=%-7s p=%.3f %s\n",actions[s.y],actions[j],c,s.text)};fmt.Printf("raw model accuracy: %d/%d; guarded confusion rows=true, cols=predicted: %v\n",raw,len(test),matrix)}
// EN: Serialize vocabulary and weights to a local JSON checkpoint with restricted file mode on creation.
// PT: Serializa vocabulário e pesos em checkpoint JSON local com modo de arquivo restrito na criação.
func save(m *Model,path string)error{b,e:=json.Marshal(m);if e!=nil{return e};return os.WriteFile(path,b,0600)}
// EN: Reload a checkpoint and validate token IDs, tensor lengths and finite numeric values.
// PT: Recarrega checkpoint e valida IDs de tokens, tamanhos de tensores e valores numéricos finitos.
func load(path string)(*Model,error){b,e:=os.ReadFile(path);if e!=nil{return nil,e};var m Model;if e=json.Unmarshal(b,&m);e!=nil{return nil,e};sizes:=[]int{len(m.Vocab)*d,maxLen*d,d*d,d*d,d*d,d*d,d*h,h*d,d*4};if m.Vocab["<unk>"]!=0||m.Vocab["<sep>"]!=1{return nil,errors.New("invalid vocabulary")};for _,id:=range m.Vocab{if id<0||id>=len(m.Vocab){return nil,errors.New("invalid token id")}};for i,p:=range m.params(){if len(p)!=sizes[i]{return nil,errors.New("invalid checkpoint shape")};for _,v:=range p{if math.IsNaN(v)||math.IsInf(v,0){return nil,errors.New("invalid checkpoint value")}}};return &m,nil}

// EN: Abstract physical and simulated devices behind the same command contract.
// PT: Abstrai dispositivos físicos e simulados pelo mesmo contrato de comando.
type device interface{command(string)(string,error)}
// EN: Store simulated logical LED state without any physical hardware.
// PT: Armazena estado lógico simulado do LED sem hardware físico.
type sim struct{on bool}
// EN: Implement allowlisted commands and return the current simulated state.
// PT: Implementa comandos permitidos e retorna o estado simulado atual.
func(s *sim)command(a string)(string,error){switch a{case "ON":s.on=true;case "OFF":s.on=false;case "STATUS":default:return "",errors.New("invalid command")};if s.on{return "STATE ON",nil};return "STATE OFF",nil}
// EN: Wrap an open Linux serial file descriptor as a device.
// PT: Encapsula descritor de arquivo serial Linux aberto como dispositivo.
type serial struct{f *os.File}
// EN: Send a validated line and wait for a bounded, matching state response.
// PT: Envia linha validada e aguarda resposta de estado compatível e com tempo limitado.
func(s *serial)command(a string)(string,error){if a!="ON"&&a!="OFF"&&a!="STATUS"{return "",errors.New("invalid command")};if _,e:=fmt.Fprintln(s.f,a);e!=nil{return "",e};
 // EN: Set response deadline; serial read timeout is configured in main.
 // PT: Define prazo da resposta; timeout de leitura serial é configurado em main.
 end:=time.Now().Add(4*time.Second);line:=[]byte{};b:=make([]byte,1);for time.Now().Before(end){n,e:=s.f.Read(b);if e!=nil&&e!=io.EOF{return "",e};if n==0{continue};if b[0]=='\n'{r:=strings.TrimSpace(string(line));line=line[:0];if r=="STATE ON"||r=="STATE OFF"{if a!="STATUS"&&r!="STATE "+a{return "",errors.New("unexpected state")};return r,nil}}else if len(line)<128{line=append(line,b[0])}else{line=line[:0]}};return "",errors.New("device timeout")}
// EN: Parse CLI modes: train new weights, evaluate a checkpoint or interact with a device.
// PT: Interpreta modos CLI: treinar novos pesos, avaliar checkpoint ou interagir com dispositivo.
func main(){mode:=flag.String("mode","train","train, eval or chat");path:=flag.String("model","assistant.json","checkpoint path");port:=flag.String("port","","optional Ubuntu serial device; default simulator");flag.Parse();
 // EN: Training creates a fresh model, evaluates it and writes the checkpoint.
 // PT: Treino cria modelo novo, avalia e grava checkpoint.
 if *mode=="train"{m:=newModel();m.fit();m.evaluate();if e:=save(m,*path);e!=nil{panic(e)};return};
 // EN: Evaluation and chat load existing weights rather than training again.
 // PT: Avaliação e chat carregam pesos existentes em vez de treinar novamente.
 m,e:=load(*path);if e!=nil{panic(e)};if *mode=="eval"{m.evaluate();return};if *mode!="chat"{panic("unknown mode")};
 // EN: Use simulator by default; switch to USB serial only when requested.
 // PT: Usa simulador por padrão; muda para serial USB somente quando solicitado.
 var dev device=&sim{};if *port!=""{if !strings.HasPrefix(*port,"/dev/ttyUSB")&&!strings.HasPrefix(*port,"/dev/ttyACM"){panic("use actual USB serial port")};
 // EN: Configure 115200 baud, 8N1, raw mode and bounded serial reads on Ubuntu.
 // PT: Configura 115200 baud, 8N1, modo raw e leituras seriais limitadas no Ubuntu.
 if e:=exec.Command("stty","-F",*port,"115200","cs8","-cstopb","-parenb","-ixon","-ixoff","-crtscts","raw","-echo","min","0","time","2").Run();e!=nil{panic(e)};
 // EN: Open the selected serial device, then allow time for board reset.
 // PT: Abre dispositivo serial selecionado e aguarda reinicialização da placa.
 f,e:=os.OpenFile(*port,os.O_RDWR,0);if e!=nil{panic(e)};defer f.Close();time.Sleep(2*time.Second);dev=&serial{f}}
 // EN: Read Portuguese requests, reject UNKNOWN without sending, and report device responses.
 // PT: Lê pedidos em português, rejeita UNKNOWN sem enviar comando e informa respostas do dispositivo.
 fmt.Println("Local LED assistant. Type Portuguese commands; Ctrl-D exits.");
 // EN: Read one request per line from standard input.
 // PT: Lê um pedido por linha da entrada padrão.
 scan:=bufio.NewScanner(os.Stdin);for scan.Scan(){j,p:=m.decide(scan.Text());if j==3{fmt.Printf("UNKNOWN (%.2f): no action\n",p);continue};
 // EN: Only approved action indices reach the device abstraction.
 // PT: Somente índices de ações aprovados chegam à abstração de dispositivo.
 state,e:=dev.command(actions[j]);if e!=nil{fmt.Println("Device error:",e);continue};fmt.Printf("%s (%.2f) -> %s\n",actions[j],p,state)};if e:=scan.Err();e!=nil{panic(e)}
}
