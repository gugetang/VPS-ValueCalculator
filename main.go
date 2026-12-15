package main

import (
	_ "embed"
	"encoding/json"
	"bytes"
	"fmt"
	"mime/multipart"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"sync"
	"time"
)

//go:embed index.html
var indexHTML []byte

var currencies = []string{"USD", "EUR", "GBP", "JPY", "HKD", "TWD", "AUD", "CAD", "SGD", "CHF", "KRW"}

var (
	mu     sync.Mutex
	cached map[string]float64
	cachedAt time.Time
)

func fetchRates() (map[string]float64, int64, error) {
	mu.Lock()
	defer mu.Unlock()
	if cached != nil && time.Since(cachedAt) < 5*time.Minute {
		return cached, cachedAt.UnixMilli(), nil
	}
	rates := map[string]float64{"CNY": 1}
	client := &http.Client{Timeout: 15 * time.Second}
	for _, c := range currencies {
		re := regexp.MustCompile(`"` + c + ` / CNY",3,null,\[([0-9.]+)`)
		for i := 0; i < 5; i++ {
			req, _ := http.NewRequest("GET", "https://www.google.com/finance/quote/"+c+"-CNY?hl=zh-CN", nil)
			req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131 Safari/537.36")
			req.Header.Set("Accept-Language", "zh-CN")
			resp, err := client.Do(req)
			if err == nil {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if m := re.FindSubmatch(body); m != nil {
					if v, err := strconv.ParseFloat(string(m[1]), 64); err == nil {
						rates[c] = v
						break
					}
				}
			}
			time.Sleep(600 * time.Millisecond)
		}
	}
	if len(rates) < 2 {
		return nil, 0, fmt.Errorf("rates unavailable")
	}
	cached = rates
	cachedAt = time.Now()
	return cached, cachedAt.UnixMilli(), nil
}

func main() {
	http.HandleFunc("/api/rates", func(w http.ResponseWriter, r *http.Request) {
		rates, t, err := fetchRates()
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rates": rates, "time": t, "source": "Google Finance",
		})
	})
	http.HandleFunc("/api/upload", func(w http.ResponseWriter, r *http.Request) {
		key := os.Getenv("NODEIMAGE_API_KEY")
		if key == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "NODEIMAGE_API_KEY not set"})
			return
		}
		if err := r.ParseMultipartForm(20 << 20); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		f, fh, err := r.FormFile("image")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		defer f.Close()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		pw, _ := mw.CreateFormFile("image", fh.Filename)
		io.Copy(pw, f)
		mw.Close()
		req, _ := http.NewRequest("POST", "https://api.nodeimage.com/api/upload", &buf)
		req.Header.Set("X-API-Key", key)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "6699"
	}
	fmt.Println("listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
