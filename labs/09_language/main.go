package main
import ("fmt";"sort";"strings")
func main(){
 // EN: Create a tiny code-like corpus for demonstrating token transitions.
 // PT: Cria um pequeno corpus semelhante a código para demonstrar transições de tokens.
 text:="func main ( ) { } func add ( ) { } func main ( ) { }"
 // EN: Split on whitespace and prepare forward and reverse vocabulary maps.
 // PT: Divide por espaços e prepara mapas direto e reverso do vocabulário.
 tokens:=strings.Fields(text);vocab:=map[string]int{};var rev []string
 // EN: Assign an integer ID to each distinct token in encounter order.
 // PT: Atribui ID inteiro a cada token distinto em ordem de aparição.
 for _,t:=range tokens{if _,ok:=vocab[t];!ok{vocab[t]=len(rev);rev=append(rev,t)}}
 // EN: Allocate a square transition-count matrix, one row per preceding token.
 // PT: Aloca matriz quadrada de contagens de transição, uma linha por token anterior.
 counts:=make([][]int,len(rev));for i:=range counts{counts[i]=make([]int,len(rev))}
 // EN: Count every adjacent ordered pair in the corpus.
 // PT: Conta cada par adjacente ordenado do corpus.
 for i:=0;i<len(tokens)-1;i++{counts[vocab[tokens[i]]][vocab[tokens[i+1]]]++}
 // EN: Select the preceding token and add vocabulary size for Laplace smoothing.
 // PT: Seleciona token anterior e adiciona tamanho do vocabulário para suavização de Laplace.
 id:=vocab[")"];total:=len(rev);for _,n:=range counts[id]{total+=n}
 // EN: Store next-token candidates and conditional probabilities.
 // PT: Armazena candidatos ao próximo token e probabilidades condicionais.
 type result struct{token string;p float64}
 var out []result
 // EN: Add one to each count and divide by the smoothed row total.
 // PT: Adiciona um a cada contagem e divide pelo total suavizado da linha.
 for j,n:=range counts[id]{out=append(out,result{rev[j],float64(n+1)/float64(total)})}
 // EN: Sort predictions by descending probability for inspection.
 // PT: Ordena previsões por probabilidade decrescente para inspeção.
 sort.SliceStable(out,func(i,j int)bool{return out[i].p>out[j].p})
 fmt.Println("vocab",rev)
 for _,r:=range out{fmt.Printf("P(%q | %q)=%.3f\n",r.token,")",r.p)}
}
