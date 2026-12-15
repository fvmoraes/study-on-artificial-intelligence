package main
import ("fmt"; "math"; "math/rand"; "os")
func sigmoid(x float64)float64{return 1/(1+math.Exp(-x))}
func main(){
 // XOR: two inputs, two hidden neurons, one output.
 data:=[4][3]float64{{0,0,0},{0,1,1},{1,0,1},{1,1,0}}
 r:=rand.New(rand.NewSource(42))
 var w [2][2]float64
 var b,v [2]float64
 c:=0.
 for j:=0;j<2;j++{for i:=0;i<2;i++{w[j][i]=r.Float64()*2-1};b[j],v[j]=r.Float64()*2-1,r.Float64()*2-1}
 lr:=.5
 for ep:=0;ep<20000;ep++{
  loss:=0.
  for _,d:=range data{
   x0,x1,y:=d[0],d[1],d[2]
   var h,dh [2]float64
   for j:=0;j<2;j++{h[j]=sigmoid(w[j][0]*x0+w[j][1]*x1+b[j])}
   p:=sigmoid(v[0]*h[0]+v[1]*h[1]+c)
   loss+=-y*math.Log(p)-(1-y)*math.Log1p(-p)
   delta:=p-y // sigmoid + cross-entropy
   for j:=0;j<2;j++{dh[j]=delta*v[j]*h[j]*(1-h[j])}
   for j:=0;j<2;j++{v[j]-=lr*delta*h[j];w[j][0]-=lr*dh[j]*x0;w[j][1]-=lr*dh[j]*x1;b[j]-=lr*dh[j]}
   c-=lr*delta
  }
  if ep%5000==0||ep==19999{fmt.Printf("epoch %d: loss %.6f\n",ep,loss/4)}
 }
 for _,d:=range data{
  h0:=sigmoid(w[0][0]*d[0]+w[0][1]*d[1]+b[0])
  h1:=sigmoid(w[1][0]*d[0]+w[1][1]*d[1]+b[1])
  p:=sigmoid(v[0]*h0+v[1]*h1+c)
  fmt.Printf("%.0f %.0f -> %.6f (target %.0f)\n",d[0],d[1],p,d[2])
  if (p>=.5)!=(d[2]==1){panic("XOR assertion failed")}
 }
 header:=fmt.Sprintf("#pragma once\nstatic const float W[2][2] = {{%.8ff, %.8ff}, {%.8ff, %.8ff}};\nstatic const float B[2] = {%.8ff, %.8ff};\nstatic const float V[2] = {%.8ff, %.8ff};\nstatic const float C = %.8ff;\n",w[0][0],w[0][1],w[1][0],w[1][1],b[0],b[1],v[0],v[1],c)
 if err:=os.WriteFile("../../firmware/12_inference/weights.h",[]byte(header),0644);err!=nil{panic(err)}
 fmt.Println("Weights exported to firmware/12_inference/weights.h")
}
