package main
import ("fmt"; "math"; "math/rand")
func sigmoid(z float64)float64{return 1/(1+math.Exp(-z))}
func main(){
 train:=rand.New(rand.NewSource(42));test:=rand.New(rand.NewSource(99))
 w,b:=0.,0.
 for i:=0;i<3000;i++{y:=float64(i%2);x:=train.NormFloat64()+3*y;p:=sigmoid(w*x+b);w-=.05*(p-y)*x;b-=.05*(p-y)}
 var cm [2][2]int
 for i:=0;i<200;i++{y:=i%2;x:=test.NormFloat64()+3*float64(y);pred:=0;if sigmoid(w*x+b)>=.5{pred=1};cm[y][pred]++}
 tp,fp,fn,tn:=float64(cm[1][1]),float64(cm[0][1]),float64(cm[1][0]),float64(cm[0][0])
 fmt.Printf("w=%.4f b=%.4f matrix=%v accuracy=%.3f precision=%.3f recall=%.3f F1=%.3f\n",w,b,cm,(tp+tn)/200,tp/(tp+fp),tp/(tp+fn),2*tp/(2*tp+fp+fn))
}
