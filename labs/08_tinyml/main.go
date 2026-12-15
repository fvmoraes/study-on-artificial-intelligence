// EN: Synthetic gesture, anomaly and image labs. Standard Go only.
// PT: Labs sintéticos de gesto, anomalia e imagem. Somente biblioteca padrão Go.
package main
import ("fmt";"math";"math/rand")
// EN: A reusable binary logistic model with feature weights and bias.
// PT: Modelo logístico binário reutilizável com pesos de características e bias.
type Model struct{W []float64;B float64}
// EN: Calculate affine score and sigmoid probability without changing weights.
// PT: Calcula escore afim e probabilidade sigmoide sem alterar pesos.
func(m Model)predict(x []float64)float64{z:=m.B;for i,w:=range m.W{z+=w*x[i]};return 1/(1+math.Exp(-z))}
// EN: Use one labeled example to update weights and bias by SGD.
// PT: Usa um exemplo rotulado para atualizar pesos e bias por SGD.
func(m *Model)train(x []float64,y int){d:=m.predict(x)-float64(y);for i:=range m.W{m.W[i]-=.15*d*x[i]};m.B-=.15*d}
// EN: Compute root mean square as a measure of signal magnitude.
// PT: Calcula raiz quadrática média como medida de magnitude do sinal.
func rms(x []float64)float64{e:=0.;for _,v:=range x{e+=v*v};return math.Sqrt(e/float64(len(x)))}
// EN: Horizontal versus vertical gesture, simulating gravity-free acceleration.
// PT: Gesto horizontal versus vertical, simulando aceleração sem gravidade.
func gesture(r *rand.Rand,y int)[]float64{
 // EN: Allocate three axes and 32 samples per synthetic gesture.
 // PT: Aloca três eixos e 32 amostras por gesto sintético.
 var a [3][32]float64
 // EN: Inject Gaussian noise on every axis and a sine on the selected class axis.
 // PT: Injeta ruído gaussiano em todos os eixos e senoide no eixo da classe.
 for t:=0;t<32;t++{for axis:=0;axis<3;axis++{a[axis][t]=.15*r.NormFloat64()};a[y][t]+=math.Sin(2*math.Pi*float64(t)/32)}
 // EN: Return one RMS feature per axis.
 // PT: Retorna uma característica RMS por eixo.
 return []float64{rms(a[0][:]),rms(a[1][:]),rms(a[2][:])}
}
// EN: Vertical versus horizontal lines in 8x8 images, with random position.
// PT: Linhas verticais versus horizontais em imagens 8x8, com posição aleatória.
func image(r *rand.Rand,y int)[]float64{
 // EN: Allocate an 8x8 image and choose an interior line position.
 // PT: Aloca imagem 8x8 e escolhe posição interna da linha.
 var a [8][8]float64;line:=1+r.Intn(6)
 // EN: Add noise and draw a bright vertical or horizontal line.
 // PT: Adiciona ruído e desenha linha clara vertical ou horizontal.
 for i:=0;i<8;i++{for j:=0;j<8;j++{a[i][j]=.1*r.NormFloat64();if(y==0&&j==line)||(y==1&&i==line){a[i][j]+=1}}}
 // EN: Accumulate absolute differences along horizontal and vertical directions.
 // PT: Acumula diferenças absolutas nas direções horizontal e vertical.
 dx,dy:=0.,0.
 for i:=0;i<8;i++{for j:=0;j<8;j++{if j>0{dx+=math.Abs(a[i][j]-a[i][j-1])};if i>0{dy+=math.Abs(a[i][j]-a[i-1][j])}}}
 // EN: Normalize each direction by its 56 adjacent pixel pairs.
 // PT: Normaliza cada direção por seus 56 pares de pixels adjacentes.
 return []float64{dx/56,dy/56}
}
// EN: Train and evaluate a feature generator with independent random seeds.
// PT: Treina e avalia um gerador de características com sementes independentes.
func classify(name string,n int,generator func(*rand.Rand,int)[]float64){
 train:=rand.New(rand.NewSource(42));test:=rand.New(rand.NewSource(99));m:=Model{W:make([]float64,n)}
 // EN: Fit model using alternating synthetic labels.
 // PT: Ajusta o modelo usando rótulos sintéticos alternados.
 for i:=0;i<4000;i++{y:=i%2;m.train(generator(train,y),y)}
 var cm [2][2]int
 // EN: Compute the confusion matrix without updating the model.
 // PT: Calcula a matriz de confusão sem atualizar o modelo.
 for i:=0;i<200;i++{y:=i%2;p:=0;if m.predict(generator(test,y))>=.5{p=1};cm[y][p]++}
 fmt.Println(name,"weights",m.W,"bias",m.B,"matrix",cm)
}
// EN: Estimate mean and population standard deviation from normal samples.
// PT: Estima média e desvio padrão populacional de amostras normais.
func stats(a []float64)(float64,float64){m,s:=0.,0.;for _,v:=range a{m+=v};m/=float64(len(a));for _,v:=range a{s+=(v-m)*(v-m)};return m,math.Sqrt(s/float64(len(a)))}
// EN: Fit a normal baseline and flag large standardized deviations.
// PT: Ajusta uma referência normal e sinaliza grandes desvios padronizados.
func anomaly(){
 train:=rand.New(rand.NewSource(42));test:=rand.New(rand.NewSource(99));normal:=make([]float64,500)
 // EN: Generate baseline samples centered on five.
 // PT: Gera amostras de referência centradas em cinco.
 for i:=range normal{normal[i]=5+train.NormFloat64()}
 // EN: Estimate baseline statistics before seeing test samples.
 // PT: Estima estatísticas de referência antes de observar amostras de teste.
 m,s:=stats(normal);var cm [2][2]int
 // EN: Generate normal and shifted test examples; threshold absolute z-score at three.
 // PT: Gera exemplos normais e deslocados; aplica limiar três ao z-score absoluto.
 for i:=0;i<200;i++{y:=i%2;v:=5+test.NormFloat64()+5*float64(y);p:=0;if math.Abs((v-m)/s)>=3{p=1};cm[y][p]++}
 fmt.Printf("anomaly: mean %.3f stddev %.3f matrix %v\n",m,s,cm)
}
// EN: Run the gesture, image and anomaly experiments independently.
// PT: Executa os experimentos de gesto, imagem e anomalia independentemente.
func main(){classify("gestures",3,gesture);classify("images",2,image);anomaly()}
