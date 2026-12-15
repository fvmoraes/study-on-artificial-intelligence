package main
import ("fmt";"math")
func main(){
 // EN: Compare optimizers on an ill-conditioned quadratic.
 // PT: Compara otimizadores em uma quadrática mal condicionada.
 // EN: Compare methods from the same starting coordinates.
 // PT: Compara métodos a partir das mesmas coordenadas iniciais.
 for _,method:=range []string{"sgd","momentum","adam"}{
  x,y:=3.,3.
  // EN: Initialize momentum and second-moment accumulators.
  // PT: Inicializa acumuladores de momentum e segundo momento.
  var mx,my,vx,vy float64
  // EN: Perform a fixed number of optimization steps.
  // PT: Executa quantidade fixa de passos de otimização.
  for t:=1;t<=1000;t++{
   // EN: Analytic gradient of J=x^2+100y^2; y has greater curvature.
   // PT: Gradiente analítico de J=x^2+100y^2; y tem maior curvatura.
   gx,gy:=2*x,200*y
   switch method{
   // EN: Plain gradient descent uses the current gradient only.
   // PT: Descida simples usa somente o gradiente atual.
   case "sgd":x-=.005*gx;y-=.005*gy
   // EN: Accumulate previous direction before updating coordinates.
   // PT: Acumula a direção anterior antes de atualizar coordenadas.
   case "momentum":mx=.9*mx+gx;my=.9*my+gy;x-=.005*mx;y-=.005*my
   // EN: Adam maintains exponential averages of gradients and squared gradients.
   // PT: Adam mantém médias exponenciais dos gradientes e de seus quadrados.
   case "adam":
    mx=.9*mx+.1*gx;my=.9*my+.1*gy;vx=.999*vx+.001*gx*gx;vy=.999*vy+.001*gy*gy
    // EN: Correct the initialization bias of the moment estimates.
    // PT: Corrige o viés de inicialização das estimativas dos momentos.
    bc1:=1-math.Pow(.9,float64(t));bc2:=1-math.Pow(.999,float64(t))
    // EN: Normalize each coordinate update by its corrected second moment.
    // PT: Normaliza a atualização de cada coordenada pelo segundo momento corrigido.
    x-=.01*(mx/bc1)/(math.Sqrt(vx/bc2)+1e-8);y-=.01*(my/bc1)/(math.Sqrt(vy/bc2)+1e-8)
   }
   // EN: Report objective values for a reproducible comparison.
   // PT: Informa valores da função objetivo para comparação reproduzível.
   if t==1||t==100||t==1000{fmt.Printf("%s step=%d loss=%.8f\n",method,t,x*x+100*y*y)}
  }
 }
}
