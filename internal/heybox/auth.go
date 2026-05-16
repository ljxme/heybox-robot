package heybox

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"heybox-robot/internal/logger"

	"github.com/skip2/go-qrcode"
	"go.uber.org/zap"
)

// Login performs the full QR code login flow.
// It generates a QR code, displays it in the terminal, saves it as PNG,
// polls for scan completion, then persists the cookie.
func (c *Client) Login(cookiePath string) error {
	logger.L.Info("[HEYBOX] starting QR code login...")

	// Step 1: Get QR code URL
	qrResp, err := c.getQRCode()
	if err != nil {
		return fmt.Errorf("get QR code: %w", err)
	}
	logger.L.Info("[HEYBOX] QR code obtained", zap.Int("expire_sec", qrResp.Result.Expire))

	// Step 2: Display QR code
	qr, err := qrcode.New(qrResp.Result.QRUrl, qrcode.Low)
	if err != nil {
		return fmt.Errorf("generate QR: %w", err)
	}

	// Save as PNG
	if pngErr := qr.WriteFile(256, "qrcode.png"); pngErr != nil {
		logger.L.Warn("[HEYBOX] failed to save QR PNG", zap.Error(pngErr))
	} else {
		logger.L.Info("[HEYBOX] QR code saved to qrcode.png")
	}

	// Print ASCII QR to terminal
	ascii := qr.ToSmallString(true)
	fmt.Println(ascii)
	fmt.Println("请使用小黑盒 App 扫描上方二维码登录")

	// Step 3: Poll for scan result
	queryStr := strings.TrimPrefix(qrResp.Result.QRUrl, "https://api.xiaoheihe.cn/account/qr_login/?")
	return c.pollQRState(queryStr, cookiePath)
}

func (c *Client) getQRCode() (*QRCodeResponse, error) {
	resp, err := c.Do("GET", "/account/get_qrcode_url/", nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read qr response: %w", err)
	}

	var result QRCodeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse qr response: %w (body: %s)", err, string(body))
	}
	return &result, nil
}

func (c *Client) pollQRState(queryStr, cookiePath string) error {
	for {
		path := "/account/qr_state/"
		if idx := strings.Index(queryStr, "?"); idx >= 0 {
			queryStr = queryStr[idx+1:]
		}

		resp, err := c.Do("GET", path, nil, c.parseQuery(queryStr))
		if err != nil {
			return err
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("read state: %w", err)
		}

		var state QRStateResponse
		if err := json.Unmarshal(body, &state); err != nil {
			return fmt.Errorf("parse state: %w (body: %s)", err, string(body))
		}

		fmt.Printf("\r状态: %s | %s", state.Result.Err, state.Result.ErrMsg)

		if state.Result.Err == "ok" {
			fmt.Println()
			// Extract cookies from response
			cookies := resp.Cookies()
			var cookieStr strings.Builder
			for i, ck := range cookies {
				if i > 0 {
					cookieStr.WriteString(";")
				}
				cookieStr.WriteString(ck.Name)
				cookieStr.WriteString("=")
				cookieStr.WriteString(ck.Value)
				if ck.Name == "user_heybox_id" {
					c.authMu.Lock()
					c.auth = &AuthData{HeyboxID: ck.Value}
					c.authMu.Unlock()
				}
			}
			cookieStr.WriteString(GetFuckingToken())

			c.authMu.Lock()
			if c.auth == nil {
				c.auth = &AuthData{}
			}
			c.auth.Cookie = cookieStr.String()
			c.auth.Time = int(time.Now().Unix())
			authCopy := *c.auth
			c.authMu.Unlock()

			// Persist to file
			if err := c.saveCookie(cookiePath, &authCopy); err != nil {
				return fmt.Errorf("save cookie: %w", err)
			}

			fmt.Printf("欢迎您 -> %s | Cookie 已保存\n", state.Result.NickName)
			return nil
		}

		time.Sleep(1 * time.Second)
	}
}

func (c *Client) parseQuery(raw string) map[string]string {
	result := make(map[string]string)
	for _, pair := range strings.Split(raw, "&") {
		if kv := strings.SplitN(pair, "=", 2); len(kv) == 2 {
			if k, err := url.QueryUnescape(kv[0]); err == nil {
				if v, err := url.QueryUnescape(kv[1]); err == nil {
					result[k] = v
				}
			}
		}
	}
	return result
}

// LoadCookie reads authentication from a JSON file.
func (c *Client) LoadCookie(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read cookie file: %w", err)
	}

	var cf CookieFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return fmt.Errorf("parse cookie file: %w", err)
	}

	c.authMu.Lock()
	c.auth = &AuthData{
		Cookie:   cf.Cookie,
		HeyboxID: cf.HeyBoxID,
		Time:     cf.Time,
	}
	c.authMu.Unlock()

	logger.L.Info("[HEYBOX] cookie loaded",
		zap.String("heybox_id", cf.HeyBoxID),
		zap.Int("login_time", cf.Time),
	)
	return nil
}

func (c *Client) saveCookie(path string, auth *AuthData) error {
	cf := CookieFile{
		Cookie:   auth.Cookie,
		HeyBoxID: auth.HeyboxID,
		Time:     auth.Time,
	}
	data, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
