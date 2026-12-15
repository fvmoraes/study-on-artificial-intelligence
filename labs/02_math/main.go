package main
import ("fmt"; "math")
// EN: Compute the dot product of equal-length vectors.
// PT: Calcula o produto escalar de vetores de mesmo comprimento.
func dot(a,b []float64) float64 {
 // EN: Reject incompatible shapes before multiplying.
 // PT: Rejeita dimensões incompatíveis antes de multiplicar.
 if len(a)!=len(b){panic("shape mismatch")}
 // EN: Initialize the accumulator and sum pairwise products.
 // PT: Inicializa o acumulador e soma produtos elemento a elemento.
 s:=0.
 for i:=range a{s+=a[i]*b[i]}
 return s
}
func main(){
 // EN: Define input features and weights for a single neuron.
 // PT: Define características de entrada e pesos de um neurônio.
 x,w:=[]float64{1,.5,-1},[]float64{.8,-.2,.3}
 // EN: Compute the affine score including the bias.
 // PT: Calcula o escore afim incluindo o bias.
 z:=dot(x,w)+.1
 // EN: Apply sigmoid to transform the score into a probability.
 // PT: Aplica a sigmoide para transformar o escore em probabilidade.
 p:=1/(1+math.Exp(-z))
 fmt.Printf("z=%.6f p=%.6f\n",z,p)
 // EN: Define a scalar quadratic with a known derivative.
 // PT: Define uma quadrática escalar com derivada conhecida.
 f:=func(w float64)float64{return (2*w-3)*(2*w-3)}
 // EN: Choose a small perturbation for a central finite difference.
 // PT: Escolhe uma pequena perturbação para a diferença finita central.
 h:=1e-5
 // EN: Approximate the derivative from evaluations on both sides of w=1.
 // PT: Aproxima a derivada por avaliações dos dois lados de w=1.
 numeric:=(f(1+h)-f(1-h))/(2*h)
 // EN: Evaluate the exact derivative at the same point.
 // PT: Avalia a derivada exata no mesmo ponto.
 analytic:=4*(2*1.-3)
 fmt.Printf("gradient analytic=%.6f numerical=%.6f\n",analytic,numeric)
 // EN: Fail if numerical and analytic gradients disagree beyond tolerance.
 // PT: Falha se os gradientes numérico e analítico divergirem além da tolerância.
 if math.Abs(numeric-analytic)>1e-6{panic("gradient check failed")}
}
