package main
import ("fmt";"math";"math/rand")
// Minimal causal decoder: vocabulary=4, context=2, d=2, one head.
// 44 parameters: embeddings 8, positions 4, Q/K/V/O 16, FFN 8,
// output projection 8 = 44 (no biases or layer normalization).
const N=44
const D=2
func dot(a,b [D]float64)float64{return a[0]*b[0]+a[1]*b[1]}
func mul(a [D]float64,p []float64)[D]float64{return [D]float64{a[0]*p[0]+a[1]*p[2],a[0]*p[1]+a[1]*p[3]}}
func softmax(x []float64)[]float64{m:=x[0];for _,v:=range x{if v>m{m=v}};r:=make([]float64,len(x));s:=0.;for i,v:=range x{r[i]=math.Exp(v-m);s+=r[i]};for i:=range r{r[i]/=s};return r}
func predict(p []float64,ids [2]int)[]float64{
 var x,q,k,v [2][D]float64
 for i,id:=range ids{for j:=0;j<D;j++{x[i][j]=p[id*D+j]+p[8+i*D+j]};q[i]=mul(x[i],p[12:16]);k[i]=mul(x[i],p[16:20]);v[i]=mul(x[i],p[20:24])}
 // The final token can attend to both; the earlier output is unused.
 a:=softmax([]float64{dot(q[1],k[0])/math.Sqrt(2),dot(q[1],k[1])/math.Sqrt(2)})
 var h [D]float64
 for j:=0;j<D;j++{h[j]=a[0]*v[0][j]+a[1]*v[1][j]}
 h=mul(h,p[24:28]);for j:=range h{h[j]+=x[1][j]}
 f:=mul(h,p[28:32]);for j:=range f{f[j]=math.Max(0,f[j])};f=mul(f,p[32:36]);for j:=range h{h[j]+=f[j]}
 logits:=make([]float64,4);for j:=range logits{logits[j]=h[0]*p[36+j]+h[1]*p[40+j]}
 return softmax(logits)
}
var samples=[][3]int{{0,1,2},{1,2,3},{2,3,0},{3,0,1},{0,2,1},{2,1,0},{1,0,3},{3,1,2}}
func loss(p []float64)float64{s:=0.;for _,d:=range samples{r:=predict(p,[2]int{d[0],d[1]});s-=math.Log(math.Max(r[d[2]],1e-15))};return s/float64(len(samples))}
func main(){
 r:=rand.New(rand.NewSource(7));p:=make([]float64,N);for i:=range p{p[i]=r.NormFloat64()*.25}
 fmt.Println("initial loss",loss(p))
 for ep:=0;ep<3000;ep++{
  g:=make([]float64,N)
  for i:=range p{o:=p[i];p[i]=o+1e-4;a:=loss(p);p[i]=o-1e-4;b:=loss(p);p[i]=o;g[i]=(a-b)/2e-4}
  for i:=range p{p[i]-=.03*g[i]}
  if ep%750==0{fmt.Println(ep,loss(p))}
 }
 fmt.Println("final loss",loss(p))
 for _,d:=range samples{fmt.Printf("%v => %.3f (target %d)\n",d[:2],predict(p,[2]int{d[0],d[1]}),d[2])}
 // Greedy generation: slide the two-token window at every step.
 ids:=[2]int{0,1};fmt.Print("generation:",ids)
 for step:=0;step<8;step++{probs:=predict(p,ids);next:=0;for i:=1;i<len(probs);i++{if probs[i]>probs[next]{next=i}};fmt.Print(" ",next);ids=[2]int{ids[1],next}}
 fmt.Println()
}
