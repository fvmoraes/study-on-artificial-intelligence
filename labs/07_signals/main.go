package main
import ("fmt";"math";"math/rand")
// EN: Synthetic data demonstrates classification, not real sensor validation.
// PT: Dados sintéticos demonstram classificação, não validação de sensores reais.
// EN: Summarize a signal by DC mean, RMS and mean absolute consecutive difference.
// PT: Resume um sinal por média DC, RMS e diferença absoluta média consecutiva.
func features(x []float64)[]float64{
 // EN: Accumulate sample sum, energy and local variation.
 // PT: Acumula soma das amostras, energia e variação local.
 m,e,d:=0.,0.,0.
 for i,v:=range x{m+=v;e+=v*v;if i>0{d+=math.Abs(v-x[i-1])}}
 // EN: Normalize by sample count; differences have one fewer observation.
 // PT: Normaliza pelo número de amostras; diferenças têm uma observação a menos.
 n:=float64(len(x));return []float64{m/n,math.Sqrt(e/n),d/(n-1)}
}
// EN: Map linear score to binary-class probability.
// PT: Mapeia escore linear em probabilidade de classe binária.
func sigmoid(x float64)float64{return 1/(1+math.Exp(-x))}
// EN: Generate a 32-sample noisy sinusoid with class-dependent frequency.
// PT: Gera senoide ruidosa de 32 amostras com frequência dependente da classe.
func sample(r *rand.Rand,y int)[]float64{
 x:=make([]float64,32)
 for i:=range x{f:=1.;if y==1{f=6};x[i]=math.Sin(2*math.Pi*f*float64(i)/32)+.15*r.NormFloat64()}
 return x
}
func main(){
 // EN: Initialize reproducible synthetic data and logistic weights.
 // PT: Inicializa dados sintéticos reproduzíveis e pesos logísticos.
 r:=rand.New(rand.NewSource(42));var w [3]float64;b:=0.
 // EN: Train on generated features using the logistic BCE gradient.
 // PT: Treina em características geradas usando gradiente BCE logístico.
 for ep:=0;ep<1000;ep++{y:=ep%2;x:=features(sample(r,y));z:=b;for i:=range w{z+=w[i]*x[i]};d:=sigmoid(z)-float64(y);for i:=range w{w[i]-=.2*d*x[i]};b-=.2*d}
 // EN: Count actual versus predicted labels.
 // PT: Conta rótulos reais versus previstos.
 var cm [2][2]int
 // EN: Evaluate new samples from the continuing random stream without updating weights.
 // PT: Avalia novas amostras da sequência aleatória contínua sem atualizar pesos.
 for k:=0;k<200;k++{y:=k%2;x:=features(sample(r,y));z:=b;for i:=range w{z+=w[i]*x[i]};p:=0;if sigmoid(z)>=.5{p=1};cm[y][p]++}
 fmt.Println("weights",w,"bias",b,"matrix [actual][predicted]",cm)
 // EN: Valid cross-correlation with a horizontal difference filter.
 // PT: Correlação cruzada válida com filtro de diferença horizontal.
 // EN: Use a tiny image with a vertical intensity edge.
 // PT: Usa imagem pequena com borda vertical de intensidade.
 img:=[3][3]float64{{0,1,1},{0,1,1},{0,1,1}}
 // EN: Horizontal difference filter shared over positions.
 // PT: Filtro de diferença horizontal compartilhado entre posições.
 kernel:=[2][2]float64{{-1,1},{-1,1}}
 // EN: Valid 2x2 output: no padding and unit stride.
 // PT: Saída válida 2x2: sem padding e stride unitário.
 var out [2][2]float64
 // EN: Slide the kernel, sum elementwise products and store each output pixel.
 // PT: Desliza o kernel, soma produtos elemento a elemento e grava cada pixel de saída.
 for y:=0;y<2;y++{for x:=0;x<2;x++{for i:=0;i<2;i++{for j:=0;j<2;j++{out[y][x]+=img[y+i][x+j]*kernel[i][j]}}}}
 fmt.Println("edge map",out)
}
