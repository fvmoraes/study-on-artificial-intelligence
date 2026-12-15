package main
import ("fmt"; "math"; "math/rand"; "os")
// EN: Apply logistic activation to hidden and output neurons.
// PT: Aplica ativação logística aos neurônios ocultos e de saída.
func sigmoid(x float64)float64{return 1/(1+math.Exp(-x))}
func main(){
 // EN: XOR: two inputs, two hidden neurons, one output.
 // PT: XOR: duas entradas, dois neurônios ocultos, uma saída.
 data:=[4][3]float64{{0,0,0},{0,1,1},{1,0,1},{1,1,0}}
 // EN: Fix the seed so initial parameters and training are reproducible.
 // PT: Fixa a semente para tornar parâmetros iniciais e treino reproduzíveis.
 r:=rand.New(rand.NewSource(42))
 // EN: Hidden weights are indexed by hidden neuron and input.
 // PT: Pesos ocultos são indexados por neurônio oculto e entrada.
 var w [2][2]float64
 // EN: Hidden biases and output weights each contain two values.
 // PT: Biases ocultos e pesos de saída contêm dois valores cada.
 var b,v [2]float64
 // EN: Initialize the output bias.
 // PT: Inicializa o bias da saída.
 c:=0.
 // EN: Randomize weights and hidden biases to break symmetry.
 // PT: Aleatoriza pesos e biases ocultos para quebrar simetria.
 for j:=0;j<2;j++{for i:=0;i<2;i++{w[j][i]=r.Float64()*2-1};b[j],v[j]=r.Float64()*2-1,r.Float64()*2-1}
 // EN: Set SGD learning rate.
 // PT: Define a taxa de aprendizado do SGD.
 lr:=.5
 // EN: Train repeatedly on all four XOR combinations.
 // PT: Treina repetidamente nas quatro combinações XOR.
 for ep:=0;ep<20000;ep++{
  // EN: Accumulate binary cross-entropy within this epoch.
  // PT: Acumula entropia cruzada binária nesta época.
  loss:=0.
  for _,d:=range data{
   // EN: Unpack two inputs and the desired output.
   // PT: Extrai duas entradas e a saída desejada.
   x0,x1,y:=d[0],d[1],d[2]
   // EN: Allocate hidden activations and hidden error derivatives.
   // PT: Aloca ativações ocultas e derivadas de erro ocultas.
   var h,dh [2]float64
   // EN: Forward pass through both hidden neurons.
   // PT: Executa passagem direta pelos dois neurônios ocultos.
   for j:=0;j<2;j++{h[j]=sigmoid(w[j][0]*x0+w[j][1]*x1+b[j])}
   // EN: Compute the final predicted probability.
   // PT: Calcula a probabilidade final prevista.
   p:=sigmoid(v[0]*h[0]+v[1]*h[1]+c)
   // EN: Compute BCE; Log1p improves numerical behavior near zero.
   // PT: Calcula BCE; Log1p melhora o comportamento numérico próximo de zero.
   loss+=-y*math.Log(p)-(1-y)*math.Log1p(-p)
   delta:=p-y // EN: sigmoid + cross-entropy derivative. / PT: derivada da sigmoide com entropia cruzada.
   // EN: Backpropagate through hidden activations using the original output weights.
   // PT: Retropropaga pelas ativações ocultas usando os pesos originais de saída.
   for j:=0;j<2;j++{dh[j]=delta*v[j]*h[j]*(1-h[j])}
   // EN: Update weights and biases only after all hidden gradients are available.
   // PT: Atualiza pesos e biases somente depois de calcular todos os gradientes ocultos.
   for j:=0;j<2;j++{v[j]-=lr*delta*h[j];w[j][0]-=lr*dh[j]*x0;w[j][1]-=lr*dh[j]*x1;b[j]-=lr*dh[j]}
   // EN: Update the output bias with the same output derivative.
   // PT: Atualiza o bias de saída com a mesma derivada de saída.
   c-=lr*delta
  }
  // EN: Log the mean loss at selected epochs.
  // PT: Registra a perda média em épocas selecionadas.
  if ep%5000==0||ep==19999{fmt.Printf("epoch %d: loss %.6f\n",ep,loss/4)}
 }
 // EN: Recompute predictions with final weights and verify the full XOR truth table.
 // PT: Recalcula previsões com pesos finais e verifica toda a tabela verdade XOR.
 for _,d:=range data{
  h0:=sigmoid(w[0][0]*d[0]+w[0][1]*d[1]+b[0])
  h1:=sigmoid(w[1][0]*d[0]+w[1][1]*d[1]+b[1])
  p:=sigmoid(v[0]*h0+v[1]*h1+c)
  fmt.Printf("%.0f %.0f -> %.6f (target %.0f)\n",d[0],d[1],p,d[2])
  if (p>=.5)!=(d[2]==1){panic("XOR assertion failed")}
 }
 // EN: Generate a C++ header using the same parameter order as the Go forward pass.
 // PT: Gera um cabeçalho C++ usando a mesma ordem de parâmetros da passagem direta em Go.
 header:=fmt.Sprintf("// EN: Generated XOR parameters; regenerate with Lab 05.\n// PT: Parâmetros XOR gerados; regenere pelo Lab 05.\n#pragma once\n// EN: Hidden weights. / PT: Pesos ocultos.\nstatic const float W[2][2] = {{%.8ff, %.8ff}, {%.8ff, %.8ff}};\n// EN: Hidden biases. / PT: Biases ocultos.\nstatic const float B[2] = {%.8ff, %.8ff};\n// EN: Output weights. / PT: Pesos de saída.\nstatic const float V[2] = {%.8ff, %.8ff};\n// EN: Output bias. / PT: Bias de saída.\nstatic const float C = %.8ff;\n",w[0][0],w[0][1],w[1][0],w[1][1],b[0],b[1],v[0],v[1],c)
 // EN: Write weights beside the firmware sketch; run from the lab directory.
 // PT: Grava pesos ao lado do sketch do firmware; execute a partir da pasta do lab.
 if err:=os.WriteFile("../../firmware/12_inference/weights.h",[]byte(header),0644);err!=nil{panic(err)}
 fmt.Println("Weights exported to firmware/12_inference/weights.h")
}
