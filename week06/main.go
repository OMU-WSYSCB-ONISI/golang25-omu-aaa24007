package main

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"net/http"
	"strconv"
)
func main() {
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 06 課題")

	// 以下に実装してください
fmt.Printf("Go version: %s\n", runtime.Version())
http.Handle("/", http.FileServer(http.Dir("../public")))
http.HandleFunc("/bmi", bmiHandler)
log.Fatal(http.ListenAndServe(":8080", nil))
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
