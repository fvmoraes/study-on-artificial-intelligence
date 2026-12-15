package main
import "fmt"
func main(){
 // EN: Create a deterministic dataset following y=2x+1.
 // PT: Cria um conjunto determinístico seguindo y=2x+1.
 x:=[]float64{0,1,2,3}
 y:=[]float64{1,3,5,7}
 // EN: Initialize slope and intercept to zero.
 // PT: Inicializa inclinação e intercepto em zero.
 w,b:=0.,0.
 // EN: Perform 500 full-batch gradient descent iterations.
 // PT: Executa 500 iterações de descida de gradiente em lote completo.
 for ep:=0;ep<500;ep++{
  // EN: Reset sums for weight gradient, bias gradient and squared loss.
  // PT: Zera as somas do gradiente de peso, bias e perda quadrática.
  dw,db,loss:=0.,0.,0.
  // EN: Accumulate residual squared and analytic gradients over all examples.
  // PT: Acumula o resíduo quadrático e os gradientes analíticos de todos os exemplos.
  for i,v:=range x{e:=w*v+b-y[i];loss+=e*e;dw+=2*e*v;db+=2*e}
  // EN: Log mean squared error before the parameter update.
  // PT: Registra erro quadrático médio antes da atualização dos parâmetros.
  if ep%100==0{fmt.Printf("ep=%d MSE=%.6f w=%.4f b=%.4f\n",ep,loss/4,w,b)}
  // EN: Average gradients over four samples and apply learning rate 0.05.
  // PT: Calcula a média dos gradientes de quatro amostras e aplica taxa 0,05.
  w-=.05*dw/4;b-=.05*db/4
 }
 // EN: Evaluate a point outside the training inputs; expected result is 9.
 // PT: Avalia um ponto fora das entradas de treino; resultado esperado é 9.
 fmt.Printf("x=4 => %.4f (expected 9)\n",w*4+b)
}
