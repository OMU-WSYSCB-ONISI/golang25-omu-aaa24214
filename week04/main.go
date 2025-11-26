package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/info", infohandler)

if err := http.ListenAndServe(":8080", nil); err != nil {
        fmt.Printf("Server failed: %v\n", err)
    }
}

	// 以下に実装してください

func infohandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	now := time.Now().In(jst).Format("2006年01月02日 15:04:05")
ua :=r.UserAgent()
fmt.Println("Week 04 課題")
fmt.Fprintf(w,
        "今の時刻は %s で、利用しているブラウザは %s ですね。\n",
        now, ua)
}

