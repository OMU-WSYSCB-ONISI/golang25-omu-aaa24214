package main

import ("fmt"
"net/http"
"time"
"math/rand")

func main() {
    http.HandleFunc("/webfortune", fortunehandler)
    if err := http.ListenAndServe(":8080", nil); err != nil {
        fmt.Printf("Failed to start server: %v\n", err)
    }
	// 以下に実装してください

}
func fortunehandler(w http.ResponseWriter, r *http.Request){
seed := time.Now().UnixNano()
d := rand.New(rand.NewSource(seed))
omikuji := []string{"大吉","中吉","吉","凶"}
fmt.Println("Week 03 課題")
fmt.Fprintln(w, "今の運勢は",omikuji[d.Intn(len(omikuji))],"です")
}
