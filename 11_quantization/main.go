package main
import ("fmt";"math")
func main(){
 w:=[]float64{.8,-.4,.6,.9,1.5,-.5};m:=0.
 for _,v:=range w{m=math.Max(m,math.Abs(v))};s:=m/127
 for _,v:=range w{q:=int8(math.Round(v/s));r:=float64(q)*s;fmt.Printf("w=% .4f q=%4d reconstructed=% .4f error=%+.5f\n",v,q,r,r-v)}
 fmt.Println("scale",s)
}
