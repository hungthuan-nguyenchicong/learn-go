mkdir go-webview-test
cd go-webview-test
go mod init go-webview-test
go get github.com/webview/webview_go
go env -w CGO_ENABLED=1
go run .