// Synthetic gesture, anomaly and image labs. Standard Go only.
package main
import ("fmt";"math";"math/rand")
type Model struct{W []float64;B float64}
func(m Model)predict(x []float64)float64{z:=m.B;for i,w:=range m.W{z+=w*x[i]};return 1/(1+math.Exp(-z))}
func(m *Model)train(x []float64,y int){d:=m.predict(x)-float64(y);for i:=range m.W{m.W[i]-=.15*d*x[i]};m.B-=.15*d}
func rms(x []float64)float64{e:=0.;for _,v:=range x{e+=v*v};return math.Sqrt(e/float64(len(x)))}
// Horizontal versus vertical gesture, simulating gravity-free acceleration.
func gesture(r *rand.Rand,y int)[]float64{
 var a [3][32]float64
 for t:=0;t<32;t++{for axis:=0;axis<3;axis++{a[axis][t]=.15*r.NormFloat64()};a[y][t]+=math.Sin(2*math.Pi*float64(t)/32)}
 return []float64{rms(a[0][:]),rms(a[1][:]),rms(a[2][:])}
}
// Vertical versus horizontal lines in 8x8 images, with random position.
func image(r *rand.Rand,y int)[]float64{
 var a [8][8]float64;line:=1+r.Intn(6)
 for i:=0;i<8;i++{for j:=0;j<8;j++{a[i][j]=.1*r.NormFloat64();if(y==0&&j==line)||(y==1&&i==line){a[i][j]+=1}}}
 dx,dy:=0.,0.
 for i:=0;i<8;i++{for j:=0;j<8;j++{if j>0{dx+=math.Abs(a[i][j]-a[i][j-1])};if i>0{dy+=math.Abs(a[i][j]-a[i-1][j])}}}
 return []float64{dx/56,dy/56}
}
func classify(name string,n int,generator func(*rand.Rand,int)[]float64){
 train:=rand.New(rand.NewSource(42));test:=rand.New(rand.NewSource(99));m:=Model{W:make([]float64,n)}
 for i:=0;i<4000;i++{y:=i%2;m.train(generator(train,y),y)}
 var cm [2][2]int
 for i:=0;i<200;i++{y:=i%2;p:=0;if m.predict(generator(test,y))>=.5{p=1};cm[y][p]++}
 fmt.Println(name,"weights",m.W,"bias",m.B,"matrix",cm)
}
func stats(a []float64)(float64,float64){m,s:=0.,0.;for _,v:=range a{m+=v};m/=float64(len(a));for _,v:=range a{s+=(v-m)*(v-m)};return m,math.Sqrt(s/float64(len(a)))}
func anomaly(){
 train:=rand.New(rand.NewSource(42));test:=rand.New(rand.NewSource(99));normal:=make([]float64,500)
 for i:=range normal{normal[i]=5+train.NormFloat64()}
 m,s:=stats(normal);var cm [2][2]int
 for i:=0;i<200;i++{y:=i%2;v:=5+test.NormFloat64()+5*float64(y);p:=0;if math.Abs((v-m)/s)>=3{p=1};cm[y][p]++}
 fmt.Printf("anomaly: mean %.3f stddev %.3f matrix %v\n",m,s,cm)
}
func main(){classify("gestures",3,gesture);classify("images",2,image);anomaly()}
