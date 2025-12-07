package main
import(
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")

	// 以下に実装してください
http.HandleFunc("/info",infohandler)
http.ListenAndServe(":8080",nil)
}
func infohandler(w http.ResponseWriter,r*http.Request){
jst,_:=time.LoadLocation("Asia/Tokyo")
now := time.Now().In(jst).Format("15:04")
ua := r.UserAgent()
fmt.Fprintf(w, "今の時刻は %s で，利用しているブラウザは%sです", now, ua)
}
