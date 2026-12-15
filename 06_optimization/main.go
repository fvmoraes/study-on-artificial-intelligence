package main
import ("fmt";"math")
func main(){
 // Compare optimizers on an ill-conditioned quadratic.
 for _,method:=range []string{"sgd","momentum","adam"}{
  x,y:=3.,3.
  var mx,my,vx,vy float64
  for t:=1;t<=1000;t++{
   gx,gy:=2*x,200*y
   switch method{
   case "sgd":x-=.005*gx;y-=.005*gy
   case "momentum":mx=.9*mx+gx;my=.9*my+gy;x-=.005*mx;y-=.005*my
   case "adam":
    mx=.9*mx+.1*gx;my=.9*my+.1*gy;vx=.999*vx+.001*gx*gx;vy=.999*vy+.001*gy*gy
    bc1:=1-math.Pow(.9,float64(t));bc2:=1-math.Pow(.999,float64(t))
    x-=.01*(mx/bc1)/(math.Sqrt(vx/bc2)+1e-8);y-=.01*(my/bc1)/(math.Sqrt(vy/bc2)+1e-8)
   }
   if t==1||t==100||t==1000{fmt.Printf("%s step=%d loss=%.8f\n",method,t,x*x+100*y*y)}
  }
 }
}
