package main

import (
 "math"
 "path/filepath"
 "testing"
)

func TestGradient(t *testing.T) {
 m:=newModel(); ids:=m.ids("acenda a luz"); y:=0; eps:=1e-5; lr:=1e-6
 // Compare one parameter in each tensor against a central finite difference.
 numerical:=make([]float64,len(m.params())); before:=make([]float64,len(numerical)); index:=make([]int,len(numerical))
 for i,p:=range m.params(){j:=len(p)/2;if i==0{j=ids[0]*d};index[i]=j;before[i]=p[j];p[j]+=eps;a:=-math.Log(m.step(ids,-1,0)[y]);p[j]-=2*eps;b:=-math.Log(m.step(ids,-1,0)[y]);p[j]=before[i];numerical[i]=(a-b)/(2*eps)}
 m.step(ids,y,lr);for i,p:=range m.params(){actual:=(before[i]-p[index[i]])/lr;if math.Abs(actual-numerical[i])>1e-5{t.Errorf("tensor %d: analytic=%g numerical=%g",i,actual,numerical[i])}}
}
func TestCheckpointAndGuard(t *testing.T){m:=newModel();m.fit();path:=filepath.Join(t.TempDir(),"model.json");if err:=save(m,path);err!=nil{t.Fatal(err)};n,err:=load(path);if err!=nil{t.Fatal(err)};for _,s:=range test{a:=m.step(m.ids(s.text),-1,0);b:=n.step(n.ids(s.text),-1,0);for i:=range a{if a[i]!=b[i]{t.Fatal("checkpoint prediction changed")}};j,_:=n.decide(s.text);if j!=s.y{t.Errorf("%q: want %s got %s",s.text,actions[s.y],actions[j])}}}
func TestSimulator(t *testing.T){s:=&sim{};for _,c:=range []struct{cmd,state string}{{"STATUS","STATE OFF"},{"ON","STATE ON"},{"STATUS","STATE ON"},{"OFF","STATE OFF"}}{got,err:=s.command(c.cmd);if err!=nil||got!=c.state{t.Fatalf("%s: %s %v",c.cmd,got,err)}};if _,err:=s.command("INVALID");err==nil{t.Fatal("invalid command accepted")}}
