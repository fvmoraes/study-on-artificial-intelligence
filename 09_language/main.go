package main
import ("fmt";"sort";"strings")
func main(){
 text:="func main ( ) { } func add ( ) { } func main ( ) { }"
 tokens:=strings.Fields(text);vocab:=map[string]int{};var rev []string
 for _,t:=range tokens{if _,ok:=vocab[t];!ok{vocab[t]=len(rev);rev=append(rev,t)}}
 counts:=make([][]int,len(rev));for i:=range counts{counts[i]=make([]int,len(rev))}
 for i:=0;i<len(tokens)-1;i++{counts[vocab[tokens[i]]][vocab[tokens[i+1]]]++}
 id:=vocab[")"];total:=len(rev);for _,n:=range counts[id]{total+=n}
 type result struct{token string;p float64}
 var out []result
 for j,n:=range counts[id]{out=append(out,result{rev[j],float64(n+1)/float64(total)})}
 sort.SliceStable(out,func(i,j int)bool{return out[i].p>out[j].p})
 fmt.Println("vocab",rev)
 for _,r:=range out{fmt.Printf("P(%q | %q)=%.3f\n",r.token,")",r.p)}
}
