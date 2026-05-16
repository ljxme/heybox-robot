package heybox

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"heybox-robot/internal/config"
	"heybox-robot/internal/logger"

	"go.uber.org/zap"
)

// Client is the xiaoheihe API client with automatic request signing.
type Client struct {
	httpClient *http.Client
	cfg        *config.HeyboxConfig
	auth       *AuthData
	authMu     sync.RWMutex
}

// NewClient creates a new API client.
func NewClient(cfg *config.HeyboxConfig) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		cfg: cfg,
	}
}

// SetAuth updates the stored authentication data.
func (c *Client) SetAuth(auth *AuthData) {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	c.auth = auth
}

// GetAuth returns a copy of the current auth data.
func (c *Client) GetAuth() *AuthData {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	if c.auth == nil {
		return nil
	}
	cp := *c.auth
	return &cp
}

// IsAuthenticated returns true if auth data is present.
func (c *Client) IsAuthenticated() bool {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	return c.auth != nil && c.auth.Cookie != ""
}

// Do sends a signed request to the xiaoheihe API.
func (c *Client) Do(method, path string, body io.Reader, queryParams map[string]string) (*http.Response, error) {
	c.authMu.RLock()
	auth := c.auth
	c.authMu.RUnlock()

	base := c.cfg.BaseURL
	hkey, nonce, timestamp := c.generateKeys(path)

	q := url.Values{}
	for k, v := range queryParams {
		q.Set(k, v)
	}
	// Required params
	q.Set("os_type", "web")
	q.Set("app", "web")
	q.Set("client_type", "web")
	q.Set("version", c.cfg.Version)
	q.Set("web_version", c.cfg.WebVersion)
	q.Set("x_client_type", "web")
	q.Set("x_app", "heybox_website")
	q.Set("x_os_type", "Windows")
	q.Set("device_info", "Chrome")
	q.Set("device_id", c.cfg.DeviceID)
	q.Set("hkey", hkey)
	q.Set("_time", strconv.Itoa(timestamp))
	q.Set("nonce", nonce)
	q.Set("_notip", "true")

	if auth != nil && auth.HeyboxID != "" {
		q.Set("heybox_id", auth.HeyboxID)
	}

	fullURL := base + path + "?" + q.Encode()

	req, err := http.NewRequest(method, fullURL, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Host", "api.xiaoheihe.cn")
	req.Header.Set("Referer", "https://www.xiaoheihe.cn/")
	if auth != nil && auth.Cookie != "" {
		req.Header.Set("Cookie", auth.Cookie)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	return resp, nil
}

// =============================================================================
// Signature algorithm — ported from xhhRobot's getkey.go
// =============================================================================

const keyStr = "AB45STUVWZEFGJ6CH01D237IXYPQRKLMN89"

func (c *Client) generateKeys(reqPath string) (hkey, nonce string, timestamp int) {
	now := time.Now().Unix()
	nonce = c.generateNonce(now)
	timestamp = int(now)

	str1 := av(strconv.Itoa(timestamp), keyStr, -2)
	str2 := sv(reqPath, keyStr)
	str3 := sv(nonce, keyStr)

	strArr := []string{str1, str2, str3}
	sort.Slice(strArr, func(i, j int) bool {
		return len(strArr[i]) < len(strArr[j])
	})

	combined := interleave(strArr)
	hash := md5.Sum([]byte(combined)[:20])
	hashHex := hex.EncodeToString(hash[:])
	lastSix := hashHex[len(hashHex)-6:]

	var lastSixArr [6]int
	for i, ch := range lastSix {
		lastSixArr[i] = int(ch)
	}
	mixed := mix(lastSixArr[:])

	var count int
	for _, v := range mixed {
		count += v
	}
	a := fmt.Sprintf("%02d", count%100)
	s := av(hashHex[:5], keyStr, -4)
	hkey = s + a
	return
}

func (c *Client) generateNonce(seed int64) string {
	randInt, err := rand.Int(rand.Reader, big.NewInt(time.Now().UnixMilli()))
	if err != nil {
		randInt = big.NewInt(time.Now().UnixNano())
	}
	raw := strconv.FormatInt(seed, 10) + randInt.String()
	h := md5.Sum([]byte(raw))
	return strings.ToUpper(hex.EncodeToString(h[:]))
}

// --- Confusion functions (ported from xhhRobot) ---

func vm(n int) int {
	if n&128 != 0 {
		return int(255 & ((uint16(n) << 1) ^ 27))
	}
	return n << 1
}

func qm(n int) int  { return vm(n) ^ n }
func _m(n int) int  { return qm(vm(n)) }
func ym(n int) int  { return _m(qm(vm(n))) }
func gm(n int) int  { return ym(n) ^ _m(n) ^ qm(n) }

func mix(e []int) [6]int {
	var t [6]int
	t[0] = gm(e[0]) ^ ym(e[1]) ^ _m(e[2]) ^ qm(e[3])
	t[1] = qm(e[0]) ^ gm(e[1]) ^ ym(e[2]) ^ _m(e[3])
	t[2] = _m(e[0]) ^ qm(e[1]) ^ gm(e[2]) ^ ym(e[3])
	t[3] = ym(e[0]) ^ _m(e[1]) ^ qm(e[2]) ^ gm(e[3])
	t[4] = e[4]
	t[5] = e[5]
	return t
}

func av(str, key string, n int) string {
	var buf strings.Builder
	idx := key[:len(key)+n]
	for _, ch := range str {
		p := idx[int(ch)%len(idx)]
		buf.WriteByte(p)
	}
	return buf.String()
}

func sv(str, key string) string {
	var buf strings.Builder
	for _, ch := range str {
		p := key[int(ch)%len(key)]
		buf.WriteByte(p)
	}
	return buf.String()
}

func interleave(arr []string) string {
	var buf strings.Builder
	maxLen := len(arr[2])
	for i := 0; i < maxLen; i++ {
		if len(arr[0]) > i {
			buf.WriteByte(arr[0][i])
		}
		if len(arr[1]) > i {
			buf.WriteByte(arr[1][i])
		}
		if len(arr[2]) > i {
			buf.WriteByte(arr[2][i])
		}
	}
	return buf.String()
}

// GetFuckingToken generates the x_xhh_tokenid cookie value.
// Ported from xhhRobot — the MD5 strings are part of the reversing effort.
func GetFuckingToken() string {
	now := strconv.FormatInt(time.Now().Unix(), 10)
	h := md5.Sum([]byte(now))
	raw := h[:]
	h = md5.Sum([]byte("唉？！云朵！"))
	raw = append(raw, h[:]...)
	h = md5.Sum([]byte("哒哒哒哒哒，好想玩原神"))
	raw = append(raw, h[:]...)
	h = md5.Sum([]byte("云！原！神！"))
	raw = append(raw, h[:]...)
	raw = append(raw, 0)

	b64 := url.QueryEscape(hex.EncodeToString(raw))
	// The original used base64.StdEncoding, but the actual value is hex-encoded in the cookie
	return ";x_xhh_tokenid=" + b64
}

// LogAuth logs the current auth state (non-sensitive fields).
func (c *Client) LogAuth() {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	if c.auth != nil {
		logger.L.Info("[HEYBOX] auth state",
			zap.String("heybox_id", c.auth.HeyboxID),
			zap.Int("login_time", c.auth.Time),
			zap.Bool("has_cookie", c.auth.Cookie != ""),
		)
	} else {
		logger.L.Warn("[HEYBOX] not authenticated")
	}
}
