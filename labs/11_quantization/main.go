package main
import ("fmt";"math")
func main(){
 // EN: Choose example floating-point weights and initialize maximum magnitude.
 // PT: Escolhe pesos de exemplo em ponto flutuante e inicializa magnitude máxima.
 w:=[]float64{.8,-.4,.6,.9,1.5,-.5};m:=0.
 // EN: Find absolute maximum and derive symmetric int8 scale max/127.
 // PT: Encontra máximo absoluto e deriva escala int8 simétrica max/127.
 for _,v:=range w{m=math.Max(m,math.Abs(v))};s:=m/127
 // EN: Round to int8, dequantize, and show signed reconstruction error; no integer inference here.
 // PT: Arredonda para int8, desquantiza e mostra erro de reconstrução com sinal; não há inferência inteira aqui.
 for _,v:=range w{q:=int8(math.Round(v/s));r:=float64(q)*s;fmt.Printf("w=% .4f q=%4d reconstructed=% .4f error=%+.5f\n",v,q,r,r-v)}
 fmt.Println("scale",s)
}
