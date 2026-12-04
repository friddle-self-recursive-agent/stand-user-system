package ldap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// httpChannel http 通道：LDAP REST 网关（部署侧 k8s 默认，ldap-sync-proxy @ third:389）。
// 网关契约：POST {LDAP_HTTP_URL}/ops/{op}，请求体 JSON=Params；响应 JSON：
//
//	{"ok": true, "result": {...}}          —— 成功
//	{"ok": false, "error": "..."}          —— 失败（含 LDAP bind 失败）
//
// token 经 Authorization: Bearer 注入（secret 引用，零明文）。
type httpChannel struct {
	cfg   Config
	hc    *http.Client
	posts func(ctx context.Context, url string, body []byte, hdr map[string]string) ([]byte, int, error) // 可注入（测试）
}

func newHTTPChannel(cfg Config) *httpChannel {
	return &httpChannel{cfg: cfg, hc: &http.Client{Timeout: cfg.Timeout}, posts: postJSON}
}

func postJSON(ctx context.Context, url string, body []byte, hdr map[string]string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return b, resp.StatusCode, err
}

func (h *httpChannel) invoke(ctx context.Context, op string, p Params) ([]byte, error) {
	if h.cfg.HTTPURL == "" {
		return nil, fmt.Errorf("http 通道需要 LDAP_HTTP_URL（LDAP REST 网关基址）")
	}
	body, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	hdr := map[string]string{}
	if h.cfg.HTTPToken != "" {
		hdr["Authorization"] = "Bearer " + h.cfg.HTTPToken
	}
	ctx, cancel := context.WithTimeout(ctx, h.cfg.Timeout)
	defer cancel()
	url := h.cfg.HTTPURL + "/ops/" + op
	out, code, err := h.posts(ctx, url, body, hdr)
	if err != nil {
		return nil, fmt.Errorf("网关请求失败 (%s): %w", url, err)
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("网关返回 %d: %s", code, string(out))
	}
	var env struct {
		OK     bool            `json:"ok"`
		Error  string          `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(out, &env); err != nil {
		// 网关直接透传结果时兼容。
		return out, nil
	}
	if !env.OK {
		return nil, fmt.Errorf("网关 op=%s 失败: %s", op, env.Error)
	}
	return env.Result, nil
}
