package main

import (
	_ "embed"
	"encoding/base64"
	"os"
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed viewer.html
var page string

type startup struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

func main() {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "DOCX Դիտիչ",
			Width:  1100,
			Height: 800,
			Center: true,
		},
	})
	if w == nil {
		os.Exit(1)
	}
	defer w.Destroy()

	// File passed on the command line (double-click / "Open with")
	w.Bind("getStartupFile", func() startup {
		if len(os.Args) < 2 {
			return startup{}
		}
		b, err := os.ReadFile(os.Args[1])
		if err != nil {
			return startup{}
		}
		return startup{Name: filepath.Base(os.Args[1]), Data: base64.StdEncoding.EncodeToString(b)}
	})
	w.SetHtml(page)
	w.Run()
}
