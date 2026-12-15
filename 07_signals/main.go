package main
import ("fmt";"math";"math/rand")
// Synthetic data: demonstrates classification, not real sensor validation.
func features(x []float64)[]float64{
 m,e,d:=0.,0.,0.
 for i,v:=range x{m+=v;e+=v*v;if i>0{d+=math.Abs(v-x[i-1])}}
 n:=float64(len(x));return []float64{m/n,math.Sqrt(e/n),d/(n-1)}
}
func sigmoid(x float64)float64{return 1/(1+math.Exp(-x))}
func sample(r *rand.Rand,y int)[]float64{
 x:=make([]float64,32)
 for i:=range x{f:=1.;if y==1{f=6};x[i]=math.Sin(2*math.Pi*f*float64(i)/32)+.15*r.NormFloat64()}
 return x
}
func main(){
 r:=rand.New(rand.NewSource(42));var w [3]float64;b:=0.
 for ep:=0;ep<1000;ep++{y:=ep%2;x:=features(sample(r,y));z:=b;for i:=range w{z+=w[i]*x[i]};d:=sigmoid(z)-float64(y);for i:=range w{w[i]-=.2*d*x[i]};b-=.2*d}
 var cm [2][2]int
 for k:=0;k<200;k++{y:=k%2;x:=features(sample(r,y));z:=b;for i:=range w{z+=w[i]*x[i]};p:=0;if sigmoid(z)>=.5{p=1};cm[y][p]++}
 fmt.Println("weights",w,"bias",b,"matrix [actual][predicted]",cm)
 // Valid cross-correlation with a horizontal difference filter.
 img:=[3][3]float64{{0,1,1},{0,1,1},{0,1,1}}
 kernel:=[2][2]float64{{-1,1},{-1,1}}
 var out [2][2]float64
 for y:=0;y<2;y++{for x:=0;x<2;x++{for i:=0;i<2;i++{for j:=0;j<2;j++{out[y][x]+=img[y+i][x+j]*kernel[i][j]}}}}
 fmt.Println("edge map",out)
}
