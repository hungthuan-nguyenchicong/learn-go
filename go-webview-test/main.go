package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	webview "github.com/webview/webview_go"
)

//go:embed ui/index.html
var embeddedUI embed.FS

func main() {
	htmlBytes, err := fs.ReadFile(embeddedUI, "ui/index.html")
	if err != nil {
		log.Fatal("Không đọc được ui/index.html:", err)
	}

	w := webview.New(true) // true mở DevTools để dễ debug
	defer w.Destroy()

	w.SetTitle("Go + WebView Test")
	w.SetSize(640, 420, webview.HintNone)

	// Bind hàm Go để JS gọi trực tiếp qua window.greetFromGo(name)
	err = w.Bind("greetFromGo", func(name string) string {
		clean := strings.TrimSpace(name)
		if clean == "" {
			clean = "bạn"
		}
		cwd, _ := os.Getwd()
		return fmt.Sprintf("Xin chào %s! Phản hồi từ Go.\nThư mục chạy: %s", clean, filepath.Clean(cwd))
	})
	if err != nil {
		log.Fatal("Lỗi bind hàm:", err)
	}

	// Nạp thẳng nội dung HTML qua data URI (không cần mở port HTTP)
	dataURI := "data:text/html;charset=utf-8," + url.PathEscape(string(htmlBytes))
	w.Navigate(dataURI)

	w.Run()
}