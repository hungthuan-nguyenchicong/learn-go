package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	webview "github.com/webview/webview_go"
)

//go:embed all:ui/dist
var embeddedDist embed.FS

func startStaticServer() (string, error) {
	subFS, err := fs.Sub(embeddedDist, "ui/dist")
	if err != nil {
		return "", err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	go func() {
		_ = http.Serve(ln, mux)
	}()

	return fmt.Sprintf("http://%s/", ln.Addr().String()), nil
}

func main() {
	isDev := os.Getenv("APP_DEV") == "1"
	viteURL := os.Getenv("VITE_URL")
	if viteURL == "" {
		viteURL = "http://localhost:5173"
	}

	w := webview.New(true)
	defer w.Destroy()

	w.SetTitle("Go + Vite Bridge Test")
	w.SetSize(760, 520, webview.HintNone)

	// Test 1: Hàm đồng bộ/nhanh gọi từ JS qua window.helloBridge(name)
	err := w.Bind("helloBridge", func(name string) string {
		clean := strings.TrimSpace(name)
		if clean == "" {
			clean = "khách"
		}
		return fmt.Sprintf("[Go Bridge] Xin chào %s lúc %s", clean, time.Now().Format("15:04:05"))
	})
	if err != nil {
		log.Fatal("Lỗi bind helloBridge:", err)
	}

	// Test 2: Hàm có delay + trả lỗi khi input rỗng (để test try/catch ở JS)
	err = w.Bind("runTaskTest", func(payload string) (string, error) {
		clean := strings.TrimSpace(payload)
		if clean == "" {
			return "", errors.New("payload không được để trống")
		}
		time.Sleep(800 * time.Millisecond)
		return fmt.Sprintf("[Go Task OK] Đã xử lý: %q", clean), nil
	})
	if err != nil {
		log.Fatal("Lỗi bind runTaskTest:", err)
	}

	var targetURL string
	if isDev {
		targetURL = viteURL
		log.Println("[DEV] Đang mở Vite:", targetURL)
	} else {
		// Lưu ý: trước khi chạy nhánh này ở chế độ non-dev, cần build ui/dist trước
		// để //go:embed all:ui/dist có sẵn dữ liệu.
		u, err := startStaticServer()
		if err != nil {
			log.Fatal("Lỗi mở static server:", err)
		}
		targetURL = u
		log.Println("[EMBED] Đang phục vụ từ ui/dist:", targetURL)
	}

	w.Navigate(targetURL)
	w.Run()
}