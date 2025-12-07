package main
import (
    "fmt"
    "net/http"
    "runtime"
  "strconv"
  "strings"
  "math"
)
func main() {
    fmt.Printf("Go version: %s\n", runtime.Version())
    http.Handle("/", http.FileServer(http.Dir("public")))
    http.HandleFunc("/hello", hellohandler)
        http.HandleFunc("/enq", enqhandler)
    http.HandleFunc("/fdump", fdump)
        http.HandleFunc("/cal00", cal00handler)
        http.HandleFunc("/cal01", calpmhandler)
        http.HandleFunc("/sum", sumhandler)
		http.HandleFunc("/bmi", bmiHandler)
		http.HandleFunc("/cal03", cal03Handler)
		http.HandleFunc("/ave", avehandler)
    fmt.Println("Launch server...")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        fmt.Printf("Failed to launch server: %v", err)
    }
}
func hellohandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "こんにちは from Codespace !")
}
func fdump(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }
    // フォームはマップとして利用でき以下で内容を確認できる．
    for k, v := range r.Form {
        fmt.Printf("%v : %v\n", k, v)
    }
}
func enqhandler(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }
    // r.FormValue("name")として，フォーム中name欄の値を得る
    fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}
func cal00handler(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }
    price, _ := strconv.Atoi(r.FormValue("price"))
    num, _ := strconv.Atoi(r.FormValue("num"))
    fmt.Fprint(w, "合計金額は ")
    fmt.Fprintln(w, price*num)
}
func calpmhandler(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }
    x, _ := strconv.Atoi(r.FormValue("x"))
    y, _ := strconv.Atoi(r.FormValue("y"))
    switch r.FormValue("cal0") {
    case "+":
        fmt.Fprintln(w, x+y)
    case "-":
        fmt.Fprintln(w, x-y)
    }
}
func sumhandler(w http.ResponseWriter, r *http.Request) {
    var sum, tt int
    if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }
    tokuten := strings.Split(r.FormValue("dd"), ",")
    fmt.Println(tokuten)
    for i := range tokuten {
        tt, _ = strconv.Atoi(tokuten[i])
        sum += tt
    }
    fmt.Fprintln(w, sum)
    fmt.Println(sum)
}
func bmiHandler(w http.ResponseWriter, r *http.Request) {
	lengthStr := r.URL.Query().Get("length")
	weightStr := r.URL.Query().Get("weight")

	if err := r.ParseForm(); err != nil {
        fmt.Println("errorだよ")
    }
	length, _ := strconv.ParseFloat(lengthStr, 64)
	weight, _ := strconv.ParseFloat(weightStr, 64)

	m := length / 100.0
	bmi := weight / (m * m)
	bmi = math.Round(bmi*100) / 100

fmt.Fprintln(w, bmi)
}
func cal03Handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case"*":
		fmt.Fprintln(w, x*y)
	case"/":
		if y == 0 {
			fmt.Fprintln(w, "0で割ることはできません")
			return
		}
		fmt.Fprintln(w, x/y)
	}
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
