package integration

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func testWebFiles(t *testing.T, host string) {
	t.Helper()
	client := http.Client{Timeout: 15 * time.Second}
	for _, asset := range []struct {
		path    string
		minSize int64
		mime    string
	}{
		{"/", 512, "text/html"},
		{"/index.js", 4096, "javascript"},
		{"/index.wasm", 1048576, "application/wasm"},
		{"/index.pck", 1048576, ""},
		{"/godot-license.txt", 512, "text/plain"},
		{"/godot-notices.txt", 512, "text/plain"},
		{"/dejavu-license.txt", 512, "text/plain"},
	} {
		resp, err := client.Head(host + asset.path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || resp.ContentLength < asset.minSize ||
			!strings.Contains(resp.Header.Get("Content-Type"), asset.mime) ||
			!strings.Contains(resp.Header.Get("Cache-Control"), "no-cache") {
			t.Fatalf("invalid browser resource %s, %s, %d bytes, %s", asset.path, resp.Status, resp.ContentLength, resp.Header.Get("Content-Type"))
		}
	}
	resp, err := client.Get(host + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	page, err := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	if err != nil || !strings.Contains(string(page), "index.js") || !strings.Contains(string(page), "LeGenZ") {
		t.Fatal("Godot web entry point missing", err)
	}
}
