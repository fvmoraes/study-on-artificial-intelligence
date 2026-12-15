package main
import ("fmt";"math";"math/rand")
// EN: Use a fixed 256-sample signal window.
// PT: Usa janela fixa de 256 amostras de sinal.
const n=256
// EN: Compute squared magnitude of one Hann-windowed DFT frequency bin.
// PT: Calcula magnitude quadrática de um bin da DFT com janela Hann.
func power(x []float64,k int)float64{
 // EN: Initialize real and imaginary Fourier accumulators.
 // PT: Inicializa acumuladores real e imaginário de Fourier.
 re,im:=0.,0.
 // EN: Apply Hann window and project each sample onto cosine and negative sine.
 // PT: Aplica janela Hann e projeta cada amostra em cosseno e seno negativo.
 for i,v:=range x{win:=.5-.5*math.Cos(2*math.Pi*float64(i)/float64(len(x)-1));a:=2*math.Pi*float64(k*i)/float64(len(x));re+=v*win*math.Cos(a);im-=v*win*math.Sin(a)}
 // EN: Return unnormalized spectral power for the selected bin.
 // PT: Retorna potência espectral não normalizada do bin selecionado.
 return re*re+im*im
}
// EN: Generate a synthetic tone and extract one log-power ratio feature.
// PT: Gera tom sintético e extrai característica de razão logarítmica de potências.
func features(r *rand.Rand,y int)float64{
 // EN: Choose bin 8 or 32 according to class.
 // PT: Escolhe bin 8 ou 32 conforme a classe.
 x:=make([]float64,n);k:=8+24*y
 // EN: Add Gaussian noise to the synthetic sinusoid.
 // PT: Adiciona ruído gaussiano à senoide sintética.
 for i:=range x{x[i]=math.Sin(2*math.Pi*float64(k*i)/n)+.2*r.NormFloat64()}
 // EN: Compare spectral energies with additive smoothing to avoid division by zero.
 // PT: Compara energias espectrais com suavização aditiva para evitar divisão por zero.
 return math.Log((power(x,32)+1)/(power(x,8)+1))
}
func main(){
 // EN: Use independent seeds and initialize logistic weights.
 // PT: Usa sementes independentes e inicializa pesos logísticos.
 tr:=rand.New(rand.NewSource(42));te:=rand.New(rand.NewSource(99));w,b:=0.,0.
 // EN: Train the binary classifier with SGD on tone features.
 // PT: Treina classificador binário com SGD em características de tons.
 for i:=0;i<1000;i++{y:=i%2;x:=features(tr,y);p:=1/(1+math.Exp(-(w*x+b)));w-=.02*(p-float64(y))*x;b-=.02*(p-float64(y))}
 // EN: Allocate actual-by-predicted confusion matrix.
 // PT: Aloca matriz de confusão real por previsto.
 var cm [2][2]int
 // EN: Evaluate unseen generated tones; nonnegative logit means class one.
 // PT: Avalia tons gerados inéditos; logit não negativo indica classe um.
 for i:=0;i<200;i++{y:=i%2;p:=0;if w*features(te,y)+b>=0{p=1};cm[y][p]++}
 fmt.Println("Synthetic tone classifier, not speech recognition:",cm)
}
