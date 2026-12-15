package main

import (
	_ "embed"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"bytes"
	"fmt"
	"mime/multipart"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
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

// 上传接口公开可达（用的是部署者的图床密钥），做基础防刷：单 IP 每小时最多 60 次
var (
	uploadMu   sync.Mutex
	uploadHits = map[string][]time.Time{}
)

func allowUpload(ip string) bool {
	uploadMu.Lock()
	defer uploadMu.Unlock()
	cutoff := time.Now().Add(-time.Hour)
	hits := uploadHits[ip][:0]
	for _, t := range uploadHits[ip] {
		if t.After(cutoff) {
			hits = append(hits, t)
		}
	}
	if len(hits) >= 60 {
		uploadHits[ip] = hits
		return false
	}
	uploadHits[ip] = append(hits, time.Now())
	return true
}

func imageExt(b []byte) string {
	switch {
	case len(b) > 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return ".png"
	case len(b) > 3 && b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff:
		return ".jpg"
	case len(b) > 6 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a"):
		return ".gif"
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return ".webp"
	}
	return ""
}

func fetchRates() (map[string]float64, int64, error) {
	mu.Lock()
	defer mu.Unlock()
	if cached == nil {
		if r, t := loadRatesFromDisk(); r != nil {
			cached, cachedAt = r, t
		}
	}
	if cached != nil && time.Since(cachedAt) < 5*time.Minute {
		return cached, cachedAt.UnixMilli(), nil
	}
	// Start from the last-known rates so a currency that fails to fetch
	// (Google intermittently serves a bot-check page instead of the quote)
	// keeps its previous value instead of disappearing.
	rates := map[string]float64{"CNY": 1}
	for k, v := range cached {
		rates[k] = v
	}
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
	saveRatesToDisk(cached, cachedAt)
	return cached, cachedAt.UnixMilli(), nil
}

func ratesFile() string { d := os.Getenv("DATA_DIR"); if d == "" { d = "/data" }; return d + "/rates.json" }

func loadRatesFromDisk() (map[string]float64, time.Time) {
	b, err := os.ReadFile(ratesFile())
	if err != nil {
		return nil, time.Time{}
	}
	var saved struct {
		Rates map[string]float64 `json:"rates"`
		Time  int64               `json:"time"`
	}
	if json.Unmarshal(b, &saved) != nil || len(saved.Rates) < 2 {
		return nil, time.Time{}
	}
	return saved.Rates, time.UnixMilli(saved.Time)
}

func saveRatesToDisk(rates map[string]float64, t time.Time) {
	b, err := json.Marshal(map[string]interface{}{"rates": rates, "time": t.UnixMilli()})
	if err != nil {
		return
	}
	os.MkdirAll(strings.TrimSuffix(ratesFile(), "/rates.json"), 0700)
	os.WriteFile(ratesFile(), b, 0600)
}


func adminFile() string { d:=os.Getenv("DATA_DIR"); if d=="" {d="/data"}; return d+"/admin.json" }
func loadAdmin() (string,string) { b,err:=os.ReadFile(adminFile()); if err!=nil {return "",""}
 var a struct{Email,Hash string}; json.Unmarshal(b,&a); return a.Email,a.Hash }
func hashPass(email,pass string) string { h:=sha256.Sum256([]byte(email+":"+pass)); return hex.EncodeToString(h[:]) }


type siteSettings struct { Name string `json:"name"`; Color int `json:"color"`; ApiURL string `json:"apiUrl"`; ApiKey string `json:"apiKey,omitempty"` }
func settingsFile() string { d:=os.Getenv("DATA_DIR"); if d=="" {d="/data"}; return d+"/settings.json" }
func loadSettings() siteSettings { var st siteSettings; b,err:=os.ReadFile(settingsFile()); if err==nil { json.Unmarshal(b,&st) }; return st }
func validToken(r *http.Request) bool { email,hash:=loadAdmin(); if email!="" { return r.Header.Get("X-Token")==hash }
 u,p:=os.Getenv("LOGIN_USER"),os.Getenv("LOGIN_PASS"); if u=="" {u="admin"}; if p=="" {p="admin"}; return r.Header.Get("X-Token")==hashPass(u,p) }

func main() {

	http.HandleFunc("/api/auth-status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"loginRequired": true, "setupRequired": false})
	})
	http.HandleFunc("/api/setup", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if email,_ := loadAdmin(); email != "" { w.WriteHeader(403); json.NewEncoder(w).Encode(map[string]string{"error":"管理员已设置"}); return }
		var body struct{ Email, Pass string }
		json.NewDecoder(r.Body).Decode(&body)
		if !strings.Contains(body.Email,"@") || len(body.Pass) < 6 { w.WriteHeader(400); json.NewEncoder(w).Encode(map[string]string{"error":"邮箱格式或密码长度不足6位"}); return }
		os.MkdirAll(strings.TrimSuffix(adminFile(),"/admin.json"), 0700)
		b,_ := json.Marshal(map[string]string{"Email":body.Email,"Hash":hashPass(body.Email,body.Pass)})
		if err:=os.WriteFile(adminFile(),b,0600); err!=nil { w.WriteHeader(500); json.NewEncoder(w).Encode(map[string]string{"error":err.Error()}); return }
		json.NewEncoder(w).Encode(map[string]string{"token": hashPass(body.Email,body.Pass)})
	})
	http.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body struct{ User, Pass string }
		json.NewDecoder(r.Body).Decode(&body)
		u, p := os.Getenv("LOGIN_USER"), os.Getenv("LOGIN_PASS"); if u=="" {u="admin"}; if p=="" {p="admin"}
		if email,hash := loadAdmin(); email != "" {
			if body.User != email || hashPass(body.User,body.Pass) != hash {
				w.WriteHeader(401); json.NewEncoder(w).Encode(map[string]string{"error":"邮箱或密码错误"}); return }
			json.NewEncoder(w).Encode(map[string]string{"token": hash}); return }
		if u == "" || body.User != u || body.Pass != p {
			w.WriteHeader(401)
			json.NewEncoder(w).Encode(map[string]string{"error": "用户名或密码错误"})
			return
		}
		h := sha256.Sum256([]byte(u + ":" + p))
		json.NewEncoder(w).Encode(map[string]string{"token": hex.EncodeToString(h[:])})
	})

	http.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet { st:=loadSettings(); st.ApiKey=""; json.NewEncoder(w).Encode(st); return }
		if !validToken(r) { w.WriteHeader(401); json.NewEncoder(w).Encode(map[string]string{"error":"未登录"}); return }
		var st siteSettings; json.NewDecoder(r.Body).Decode(&st)
		old:=loadSettings(); if st.ApiKey=="" { st.ApiKey=old.ApiKey }
		os.MkdirAll(strings.TrimSuffix(settingsFile(),"/settings.json"),0700)
		b,_:=json.Marshal(st); os.WriteFile(settingsFile(),b,0600)
		st.ApiKey=""; json.NewEncoder(w).Encode(st)
	})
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
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "POST only"})
			return
		}
		key := loadSettings().ApiKey; if key=="" { key = os.Getenv("IMAGE_API_KEY") }
		if key == "" {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "IMAGE_API_KEY not set"})
			return
		}
		ip := r.RemoteAddr
		if host, _, err := net.SplitHostPort(ip); err == nil {
			ip = host
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			// 取最后一项：反代追加的真实来源，前面的可伪造
			parts := strings.Split(xff, ",")
			ip = strings.TrimSpace(parts[len(parts)-1])
		}
		if !allowUpload(ip) {
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{"error": "too many uploads, try later"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			json.NewEncoder(w).Encode(map[string]string{"error": "image too large (max 10MB)"})
			return
		}
		f, _, err := r.FormFile("image")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, (10<<20)+1))
		if err != nil || len(data) > 10<<20 {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			json.NewEncoder(w).Encode(map[string]string{"error": "image too large (max 10MB)"})
			return
		}
		ext := imageExt(data)
		if ext == "" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			json.NewEncoder(w).Encode(map[string]string{"error": "only png/jpg/gif/webp images"})
			return
		}
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		pw, _ := mw.CreateFormFile("image", "image"+ext)
		pw.Write(data)
		mw.Close()
		apiURL := loadSettings().ApiURL; if apiURL=="" { apiURL = os.Getenv("IMAGE_API_URL") }; if apiURL=="" { apiURL = "https://api.nodeimage.com/api/upload" }
		req, _ := http.NewRequest("POST", apiURL, &buf)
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
		html := indexHTML
		// Inject the saved accent color index so the page paints with the
		// right theme color immediately (no green flash before JS loads).
		if st := loadSettings(); st.Color >= 0 && st.Color < 7 {
			html = bytes.Replace(indexHTML, []byte(`<html lang="zh-CN">`), []byte(fmt.Sprintf(`<html lang="zh-CN" data-accent="%d">`, st.Color)), 1)
		}
		w.Write(html)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "6699"
	}
	fmt.Println("listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
