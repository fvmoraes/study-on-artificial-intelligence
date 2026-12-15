package main
import ("fmt"; "math"; "math/rand")
// EN: Logistic activation mapping a score into (0,1).
// PT: Ativação logística que mapeia um escore para (0,1).
func sigmoid(z float64)float64{return 1/(1+math.Exp(-z))}
func main(){
 // EN: Use independent reproducible random streams for training and evaluation.
 // PT: Usa sequências aleatórias independentes e reproduzíveis para treino e avaliação.
 train:=rand.New(rand.NewSource(42));test:=rand.New(rand.NewSource(99))
 // EN: Initialize the linear model parameters.
 // PT: Inicializa os parâmetros do modelo linear.
 w,b:=0.,0.
 // EN: Generate alternating labels with Gaussian means 0 and 3; SGD uses the BCE gradient p-y.
 // PT: Gera classes alternadas com médias gaussianas 0 e 3; SGD usa gradiente BCE p-y.
 for i:=0;i<3000;i++{y:=float64(i%2);x:=train.NormFloat64()+3*y;p:=sigmoid(w*x+b);w-=.05*(p-y)*x;b-=.05*(p-y)}
 // EN: Confusion matrix uses actual class as row and prediction as column.
 // PT: A matriz de confusão usa classe real na linha e previsão na coluna.
 var cm [2][2]int
 // EN: Evaluate independently with fixed 0.5 threshold and count outcomes.
 // PT: Avalia independentemente com limiar fixo 0,5 e conta resultados.
 for i:=0;i<200;i++{y:=i%2;x:=test.NormFloat64()+3*float64(y);pred:=0;if sigmoid(w*x+b)>=.5{pred=1};cm[y][pred]++}
 // EN: Extract true/false positive and negative counts.
 // PT: Extrai contagens de positivos e negativos verdadeiros e falsos.
 tp,fp,fn,tn:=float64(cm[1][1]),float64(cm[0][1]),float64(cm[1][0]),float64(cm[0][0])
 // EN: Report accuracy, precision, recall and F1 for the synthetic task.
 // PT: Informa acurácia, precisão, recall e F1 da tarefa sintética.
 fmt.Printf("w=%.4f b=%.4f matrix=%v accuracy=%.3f precision=%.3f recall=%.3f F1=%.3f\n",w,b,cm,(tp+tn)/200,tp/(tp+fp),tp/(tp+fn),2*tp/(2*tp+fp+fn))
}
