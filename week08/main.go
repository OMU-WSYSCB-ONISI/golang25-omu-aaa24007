package main

import(
"fmt"
"net/http"
"strconv"
"strings")

func main() {
	// Week 08: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 08 課題")

	// 以下に実装してください
http.Handle("/",http.FileServer(http.Dir("../public")))
http.HandleFunc("/ave", avehandler)
http.ListenAndServe(":8080", nil)
}
func avehandler(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }

    dataStr := r.FormValue("dd")
    if dataStr == "" {
        fmt.Fprintln(w, "データがありません")
        return
    }

    nums := strings.Split(dataStr, ",")
    var sum float64
	dist := make([]int, 11)

count:=0
for _, s:= range nums{
	v, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || v < 0 || v > 100 {
			fmt.Fprintf(w, "0〜100の整数をカンマ区切りで入力してください: %s\n", s)
			return
		}
        sum += float64(v)
		count++
if v==100{
dist[10]++
}else{
dist[v/10]++
}
}
ave:=sum/float64(count)

fmt.Fprintf(w,"平均：%.2f　",ave)

for i := 0; i < 10; i++ {
        fmt.Fprintf(w, "%d〜%d点：%d人　", i*10, i*10+9, dist[i])
    }
	fmt.Fprintf(w, "100点：%d人", dist[10])
}
