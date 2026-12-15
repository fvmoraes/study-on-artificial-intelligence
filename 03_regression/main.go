package main
import "fmt"
func main(){
 x:=[]float64{0,1,2,3}
 y:=[]float64{1,3,5,7}
 w,b:=0.,0.
 for ep:=0;ep<500;ep++{
  dw,db,loss:=0.,0.,0.
  for i,v:=range x{e:=w*v+b-y[i];loss+=e*e;dw+=2*e*v;db+=2*e}
  if ep%100==0{fmt.Printf("ep=%d MSE=%.6f w=%.4f b=%.4f\n",ep,loss/4,w,b)}
  w-=.05*dw/4;b-=.05*db/4
 }
 fmt.Printf("x=4 => %.4f (expected 9)\n",w*4+b)
}
