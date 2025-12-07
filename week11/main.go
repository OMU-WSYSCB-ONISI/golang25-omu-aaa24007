package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"encoding/json"
	"time"
	"strconv"
)
const logFile = "public/logs.json"

type Log struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Body  string `json:"body"`
	CTime int64  `json:"ctime"`
}

func main() {
	// Week 11: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 11 課題")

	// 以下に実装してください
fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/bbs", showHandler)
	http.HandleFunc("/write", writeHandler)
	http.HandleFunc("/delete", deleteHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}
// 書き込みログを画面に表示する --- (*6)
func showHandler(w http.ResponseWriter, r *http.Request) {
jst, _ := time.LoadLocation("Asia/Tokyo")
    fmt.Println((time.Now().In(jst)).Format("2006年01月02日 15:04:05"))
	// ログを読み出してHTMLを生成 --- (*7)
	htmlLog := ""
	logs := loadLogs() // データを読み出す
	for _, i := range logs {
		htmlLog += fmt.Sprintf(
`<p>(%d) <span>%s</span>: %s --- %s
		<form action="/delete" method="post" style="display:inline;">
			<input type="hidden" name="id" value="%d">
			<input type="submit" value="削除">
		</form>
	</p>`,
			i.ID,
			html.EscapeString(i.Name),
			html.EscapeString(i.Body),
			time.Unix(i.CTime, 0).Format("2006/1/2 15:04"),i.ID,
		)
	}
	// HTML全体を出力 --- (*8)
htmlBody := fmt.Sprintf(`
<html>
<head>
<style>
p { border: 1px solid silver; padding: 1em;}
span { background-color: #eef; }
</style>
</head>
<body>
<h1>BBS</h1>

<div id="clock">--:--:--</div>
<script>
	function updateClock() {
		let now = new Date();
		document.getElementById("clock").innerText =
			now.toLocaleString();
	}
	setInterval(updateClock, 1000);
	updateClock();
</script>

%s
%s
</body>
</html>
`, getForm(), htmlLog)
w.Write([]byte(htmlBody))
}

// フォームから送信された内容を書き込み --- (*9)
func writeHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm() // フォームを解析 --- (*10)
	var log Log
	log.Name = r.Form["name"][0]
	log.Body = r.Form["body"][0]
	if log.Name == "" {
		log.Name = "名無し"
	}
	logs := loadLogs() // 既存のデータを読み出し --- (*11)
	log.ID = len(logs) + 1
	log.CTime = time.Now().Unix()
	logs = append(logs, log)         // 追記 --- (*12)
	saveLogs(logs)                   // 保存
	http.Redirect(w, r, "/bbs", 302) // リダイレクト --- (*13)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/bbs", 302)
		return
	}

	logs := loadLogs()
	newLogs := []Log{}

	// IDが一致しないものだけ残す
	for _, v := range logs {
		if v.ID != id {
			newLogs = append(newLogs, v)
		}
	}

	saveLogs(newLogs)
	http.Redirect(w, r, "/bbs", 302)
}

// 書き込みフォームを返す --- (*14)
func getForm() string {
	return "<div><form action='/write' method='get'>" +
	"名前: <input type='text' name='name'><br>" +
	"本文: <input type='text' name='body' style='width:30em;'><br>" +
	"<input type='submit' value='書込'>" +
	"</form></div><hr>"
}

// ファイルからログファイルの読み込み --- (*15)
func loadLogs() []Log {
	// ファイルを開く
	text, err := os.ReadFile(logFile)
	if err != nil {
		return make([]Log, 0)
	}
	// JSONをパース --- (*16)
	var logs []Log
	json.Unmarshal([]byte(text), &logs)
	return logs
}

// ログファイルの書き込み --- (*17)
func saveLogs(logs []Log) {
	// JSONにエンコード
	bytes, _ := json.Marshal(logs)
	// ファイルへ書き込む
	os.WriteFile(logFile, bytes, 0644)
}
