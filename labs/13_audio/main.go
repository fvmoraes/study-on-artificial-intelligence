package main
import ("fmt";"math";"math/rand")
const n=256
func power(x []float64,k int)float64{
 re,im:=0.,0.
 for i,v:=range x{win:=.5-.5*math.Cos(2*math.Pi*float64(i)/float64(len(x)-1));a:=2*math.Pi*float64(k*i)/float64(len(x));re+=v*win*math.Cos(a);im-=v*win*math.Sin(a)}
 return re*re+im*im
}
func features(r *rand.Rand,y int)float64{
 x:=make([]float64,n);k:=8+24*y
 for i:=range x{x[i]=math.Sin(2*math.Pi*float64(k*i)/n)+.2*r.NormFloat64()}
 return math.Log((power(x,32)+1)/(power(x,8)+1))
}
func main(){
 tr:=rand.New(rand.NewSource(42));te:=rand.New(rand.NewSource(99));w,b:=0.,0.
 for i:=0;i<1000;i++{y:=i%2;x:=features(tr,y);p:=1/(1+math.Exp(-(w*x+b)));w-=.02*(p-float64(y))*x;b-=.02*(p-float64(y))}
 var cm [2][2]int
 for i:=0;i<200;i++{y:=i%2;p:=0;if w*features(te,y)+b>=0{p=1};cm[y][p]++}
 fmt.Println("Synthetic tone classifier, not speech recognition:",cm)
}
