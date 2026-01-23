package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"time"
)

const saveFile = "public/memo.json"
const csrfFile = "public/csrf.txt"

// メモ1件分
type Memo struct {
	Text string `json:"text"`
	Time string `json:"time"`
}

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

// CSRFトークン生成
func makeToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		fmt.Printf("Error generating token: %v\n", err)
		return ""
	}
	return hex.EncodeToString(b)
}

// メモ読み込み
func loadMemos() []Memo {
	data, err := os.ReadFile(saveFile)
	if err != nil {
		return []Memo{}
	}
	var memos []Memo
	if err := json.Unmarshal(data, &memos); err != nil {
		fmt.Printf("Error unmarshaling memos: %v\n", err)
		return []Memo{}
	}
	return memos
}

// メモ保存
func saveMemos(memos []Memo) {
	data, err := json.MarshalIndent(memos, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling memos: %v\n", err)
		return
	}
	if err := os.WriteFile(saveFile, data, 0644); err != nil {
		fmt.Printf("Error writing file: %v\n", err)
	}
}

func memo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	memos := loadMemos()

	// CSRFトークン生成
	token := makeToken()
	if err := os.WriteFile(csrfFile, []byte(token), 0644); err != nil {
		http.Error(w, "Error creating CSRF token", http.StatusInternalServerError)
		return
	}

	s := "<html><head><meta charset='utf-8'><title>メモ</title>" +
		"<style>" +
		"textarea { width:99%; height:120px; }" +
		".memo { border:1px solid #ccc; margin:5px; padding:5px; }" +
		"</style></head><body>"

	// 投稿フォーム
	s += "<form method='post' action='/mwrite'>" +
		"<input type='hidden' name='csrf' value='" + token + "' />" +
		"<textarea name='text'></textarea>" +
		"<input type='submit' value='保存' />" +
		"</form><hr>"

	// メモ表示（新しい順）
	for i := len(memos) - 1; i >= 0; i-- {
		s += "<div class='memo'>" +
			"<small>" + memos[i].Time + "</small><br>" +
			html.EscapeString(memos[i].Text) +
			"</div>"
	}

	s += "</body></html>"
	if _, err := w.Write([]byte(s)); err != nil {
		fmt.Printf("Error writing response: %v\n", err)
	}
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	// POSTのみ許可
	if r.Method != http.MethodPost {
		http.Error(w, "POSTで送信してください", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	// CSRFチェック
	formToken := r.FormValue("csrf")
	fileToken, err := os.ReadFile(csrfFile)
	if err != nil || formToken != string(fileToken) {
		http.Error(w, "CSRFエラー", http.StatusForbidden)
		return
	}

	if len(r.Form["text"]) == 0 {
		if _, err := w.Write([]byte("フォームから投稿してください。")); err != nil {
			fmt.Printf("Error writing response: %v\n", err)
		}
		return
	}

	text := r.Form["text"][0]

	// メモ追加（配列操作）
	memos := loadMemos()
	memos = append(memos, Memo{
		Text: text,
		Time: time.Now().Format("2006-01-02 15:04:05"),
	})

	// JSON保存
	saveMemos(memos)

	fmt.Println("save:", text)

	// トークン削除（再利用防止）
	os.Remove(csrfFile)

	http.Redirect(w, r, "/memo", http.StatusSeeOther)
}
