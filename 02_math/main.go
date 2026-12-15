package main
import ("fmt"; "math")
func dot(a,b []float64) float64 {
 if len(a)!=len(b){panic("shape mismatch")}
 s:=0.
 for i:=range a{s+=a[i]*b[i]}
 return s
}
func main(){
 x,w:=[]float64{1,.5,-1},[]float64{.8,-.2,.3}
 z:=dot(x,w)+.1
 p:=1/(1+math.Exp(-z))
 fmt.Printf("z=%.6f p=%.6f\n",z,p)
 f:=func(w float64)float64{return (2*w-3)*(2*w-3)}
 h:=1e-5
 numeric:=(f(1+h)-f(1-h))/(2*h)
 analytic:=4*(2*1.-3)
 fmt.Printf("gradient analytic=%.6f numerical=%.6f\n",analytic,numeric)
 if math.Abs(numeric-analytic)>1e-6{panic("gradient check failed")}
}
