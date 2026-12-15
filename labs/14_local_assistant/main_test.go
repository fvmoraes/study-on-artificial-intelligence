package main

import (
 "math"
 "path/filepath"
 "testing"
)

// EN: Compare analytic backpropagation with finite differences in all nine parameter tensors.
// PT: Compara retropropagação analítica com diferenças finitas nos nove tensores de parâmetros.
func TestGradient(t *testing.T) {
 m:=newModel(); ids:=m.ids("acenda a luz"); y:=0; eps:=1e-5; lr:=1e-6
 // EN: Compare one parameter in each tensor against a central finite difference.
 // PT: Compara um parâmetro de cada tensor com diferença finita central.
 // EN: Store perturbed parameter indices, original values and numerical derivatives.
 // PT: Armazena índices perturbados, valores originais e derivadas numéricas.
 numerical:=make([]float64,len(m.params())); before:=make([]float64,len(numerical)); index:=make([]int,len(numerical))
 // EN: Perturb each selected weight in both directions and restore its value.
 // PT: Perturba cada peso selecionado nas duas direções e restaura o valor.
 for i,p:=range m.params(){j:=len(p)/2;if i==0{j=ids[0]*d};index[i]=j;before[i]=p[j];p[j]+=eps;a:=-math.Log(m.step(ids,-1,0)[y]);p[j]-=2*eps;b:=-math.Log(m.step(ids,-1,0)[y]);p[j]=before[i];numerical[i]=(a-b)/(2*eps)}
 // EN: Infer analytic gradients from a tiny SGD update and compare against numerical values.
 // PT: Infere gradientes analíticos por uma atualização SGD minúscula e compara com valores numéricos.
 m.step(ids,y,lr);for i,p:=range m.params(){actual:=(before[i]-p[index[i]])/lr;if math.Abs(actual-numerical[i])>1e-5{t.Errorf("tensor %d: analytic=%g numerical=%g",i,actual,numerical[i])}}
}
// EN: Train, save and reload; verify identical probabilities and expected guarded actions.
// PT: Treina, salva e recarrega; verifica probabilidades idênticas e ações esperadas com validação.
func TestCheckpointAndGuard(t *testing.T){m:=newModel();m.fit();path:=filepath.Join(t.TempDir(),"model.json");if err:=save(m,path);err!=nil{t.Fatal(err)};n,err:=load(path);if err!=nil{t.Fatal(err)};for _,s:=range test{a:=m.step(m.ids(s.text),-1,0);b:=n.step(n.ids(s.text),-1,0);for i:=range a{if a[i]!=b[i]{t.Fatal("checkpoint prediction changed")}};j,_:=n.decide(s.text);if j!=s.y{t.Errorf("%q: want %s got %s",s.text,actions[s.y],actions[j])}}}
// EN: Check state transitions, read-only STATUS and rejection of invalid commands.
// PT: Verifica transições de estado, STATUS somente leitura e rejeição de comandos inválidos.
func TestSimulator(t *testing.T){s:=&sim{};for _,c:=range []struct{cmd,state string}{{"STATUS","STATE OFF"},{"ON","STATE ON"},{"STATUS","STATE ON"},{"OFF","STATE OFF"}}{got,err:=s.command(c.cmd);if err!=nil||got!=c.state{t.Fatalf("%s: %s %v",c.cmd,got,err)}};if _,err:=s.command("INVALID");err==nil{t.Fatal("invalid command accepted")}}
