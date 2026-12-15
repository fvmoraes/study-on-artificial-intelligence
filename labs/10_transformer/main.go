package main
import ("fmt";"math";"math/rand")
// EN: Minimal causal decoder: vocabulary=4, context=2, d=2, one head.
// EN: 44 parameters: embeddings 8, positions 4, Q/K/V/O 16, FFN 8, output 8; no biases or layer normalization.
// PT: Decoder causal mínimo: vocabulário=4, contexto=2, d=2, uma cabeça.
// PT: 44 parâmetros: embeddings 8, posições 4, Q/K/V/O 16, FFN 8, saída 8; sem biases ou LayerNorm.
// EN: Total parameter count of the deliberately tiny decoder.
// PT: Total de parâmetros do decoder deliberadamente pequeno.
const N=44
// EN: Embedding and attention-head width.
// PT: Largura do embedding e da cabeça de atenção.
const D=2
// EN: Compute dot product of two two-dimensional vectors.
// PT: Calcula produto escalar de dois vetores bidimensionais.
func dot(a,b [D]float64)float64{return a[0]*b[0]+a[1]*b[1]}
// EN: Multiply a row vector by a flattened row-major 2x2 matrix.
// PT: Multiplica vetor linha por matriz 2x2 linearizada em ordem de linhas.
func mul(a [D]float64,p []float64)[D]float64{return [D]float64{a[0]*p[0]+a[1]*p[2],a[0]*p[1]+a[1]*p[3]}}
// EN: Subtract maximum logit before exponentiation to avoid overflow.
// PT: Subtrai logit máximo antes da exponenciação para evitar overflow.
func softmax(x []float64)[]float64{m:=x[0];for _,v:=range x{if v>m{m=v}};r:=make([]float64,len(x));s:=0.;for i,v:=range x{r[i]=math.Exp(v-m);s+=r[i]};for i:=range r{r[i]/=s};return r}
// EN: Run a forward pass for a two-token context and predict the next token.
// PT: Executa passagem direta para contexto de dois tokens e prevê o próximo.
func predict(p []float64,ids [2]int)[]float64{
 // EN: Allocate token representations and query/key/value vectors.
 // PT: Aloca representações dos tokens e vetores query/key/value.
 var x,q,k,v [2][D]float64
 // EN: Add token and position embeddings, then apply Q, K and V projections.
 // PT: Soma embeddings de token e posição e aplica projeções Q, K e V.
 for i,id:=range ids{for j:=0;j<D;j++{x[i][j]=p[id*D+j]+p[8+i*D+j]};q[i]=mul(x[i],p[12:16]);k[i]=mul(x[i],p[16:20]);v[i]=mul(x[i],p[20:24])}
 // EN: The final token can attend to both; the earlier output is unused.
 // PT: O último token atende aos dois; a saída anterior não é usada.
 // EN: Compute scaled attention weights for the last query.
 // PT: Calcula pesos de atenção escalada para a última query.
 a:=softmax([]float64{dot(q[1],k[0])/math.Sqrt(2),dot(q[1],k[1])/math.Sqrt(2)})
 // EN: Mix value vectors using normalized attention weights.
 // PT: Combina vetores value usando pesos normalizados de atenção.
 var h [D]float64
 for j:=0;j<D;j++{h[j]=a[0]*v[0][j]+a[1]*v[1][j]}
 // EN: Apply output projection and add the first residual connection.
 // PT: Aplica projeção de saída e soma primeira conexão residual.
 h=mul(h,p[24:28]);for j:=range h{h[j]+=x[1][j]}
 // EN: Apply two-layer feed-forward network with ReLU and second residual.
 // PT: Aplica rede feed-forward de duas camadas com ReLU e segunda residual.
 f:=mul(h,p[28:32]);for j:=range f{f[j]=math.Max(0,f[j])};f=mul(f,p[32:36]);for j:=range h{h[j]+=f[j]}
 // EN: Project hidden representation to the four vocabulary logits.
 // PT: Projeta representação oculta para os quatro logits do vocabulário.
 logits:=make([]float64,4);for j:=range logits{logits[j]=h[0]*p[36+j]+h[1]*p[40+j]}
 // EN: Normalize logits to the next-token probability distribution.
 // PT: Normaliza logits em distribuição de probabilidades do próximo token.
 return softmax(logits)
}
// EN: Define toy context-target triples; not a natural-language corpus.
// PT: Define triplas artificiais contexto-alvo; não é corpus de linguagem natural.
var samples=[][3]int{{0,1,2},{1,2,3},{2,3,0},{3,0,1},{0,2,1},{2,1,0},{1,0,3},{3,1,2}}
// EN: Average negative log-probability of targets; clamp before log.
// PT: Calcula média da log-probabilidade negativa dos alvos; limita valor antes do log.
func loss(p []float64)float64{s:=0.;for _,d:=range samples{r:=predict(p,[2]int{d[0],d[1]});s-=math.Log(math.Max(r[d[2]],1e-15))};return s/float64(len(samples))}
func main(){
 // EN: Initialize all 44 parameters reproducibly.
 // PT: Inicializa os 44 parâmetros de forma reproduzível.
 r:=rand.New(rand.NewSource(7));p:=make([]float64,N);for i:=range p{p[i]=r.NormFloat64()*.25}
 fmt.Println("initial loss",loss(p))
 // EN: Optimize the toy objective with numerical gradients.
 // PT: Otimiza o objetivo artificial com gradientes numéricos.
 for ep:=0;ep<3000;ep++{
  // EN: Allocate one gradient value per model parameter.
  // PT: Aloca um valor de gradiente por parâmetro do modelo.
  g:=make([]float64,N)
  // EN: Perturb each parameter in both directions, restore it and estimate central derivative.
  // PT: Perturba cada parâmetro nas duas direções, restaura-o e estima derivada central.
  for i:=range p{o:=p[i];p[i]=o+1e-4;a:=loss(p);p[i]=o-1e-4;b:=loss(p);p[i]=o;g[i]=(a-b)/2e-4}
  // EN: Apply all gradient updates after computing them from unchanged weights.
  // PT: Aplica atualizações após calcular todos os gradientes com pesos inalterados.
  for i:=range p{p[i]-=.03*g[i]}
  if ep%750==0{fmt.Println(ep,loss(p))}
 }
 fmt.Println("final loss",loss(p))
 // EN: Display predictions on training triples; this does not measure generalization.
 // PT: Exibe previsões nas triplas de treino; isso não mede generalização.
 for _,d:=range samples{fmt.Printf("%v => %.3f (target %d)\n",d[:2],predict(p,[2]int{d[0],d[1]}),d[2])}
 // EN: Greedy generation slides the two-token window at every step.
 // PT: Geração greedy desloca a janela de dois tokens a cada passo.
 // EN: Initialize the greedy generation window with two token IDs.
 // PT: Inicializa a janela de geração greedy com dois IDs de token.
 ids:=[2]int{0,1};fmt.Print("generation:",ids)
 // EN: Choose highest-probability token and slide the context window.
 // PT: Escolhe token de maior probabilidade e desloca janela de contexto.
 for step:=0;step<8;step++{probs:=predict(p,ids);next:=0;for i:=1;i<len(probs);i++{if probs[i]>probs[next]{next=i}};fmt.Print(" ",next);ids=[2]int{ids[1],next}}
 fmt.Println()
}
