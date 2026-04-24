package gitlab

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client 는 사용자별 PAT으로 동작하는 GitLab REST API 클라이언트.
// 요청마다 PAT을 컨텍스트/헤더로 주입하므로 서버는 토큰을 보관하지 않는다.
type Client struct {
	baseURL string
	http    *http.Client
}

// Options 는 Client 생성 시 선택적으로 지정할 수 있는 설정이다.
type Options struct {
	// CACertFile 은 사내 CA 인증서 PEM 파일 경로. 시스템 trust store 에 추가로 합쳐진다.
	// 빈 문자열이면 시스템 기본만 사용.
	CACertFile string
	// InsecureSkipVerify 는 TLS 검증을 끈다. 개발/테스트 전용.
	// 프로덕션에서는 사용하지 말 것.
	InsecureSkipVerify bool
	// Timeout 은 개별 요청의 timeout. 0 이면 30s.
	Timeout time.Duration
}

// New 는 기본 옵션으로 클라이언트를 만든다.
func New(baseURL string) *Client {
	cl, _ := NewWithOptions(baseURL, Options{})
	return cl
}

// NewWithOptions 는 옵션을 받아 클라이언트를 만든다.
// CACertFile 이 지정되었지만 읽을 수 없거나 유효하지 않은 PEM 이면 에러를 반환한다.
func NewWithOptions(baseURL string, opts Options) (*Client, error) {
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	tlsConfig, err := buildTLSConfig(opts)
	if err != nil {
		return nil, err
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = tlsConfig

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
	}, nil
}

// buildTLSConfig 는 옵션으로부터 *tls.Config 를 만든다.
// 시스템 CA pool 을 기준으로 추가 CA 를 합친다.
func buildTLSConfig(opts Options) (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: opts.InsecureSkipVerify, //nolint:gosec // dev 전용 옵션, 문서화됨
	}

	if opts.CACertFile == "" {
		return cfg, nil
	}

	pemBytes, err := os.ReadFile(opts.CACertFile)
	if err != nil {
		return nil, fmt.Errorf("read CA cert %q: %w", opts.CACertFile, err)
	}

	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pemBytes) {
		return nil, fmt.Errorf("no valid certificates found in %q", opts.CACertFile)
	}
	cfg.RootCAs = pool
	return cfg, nil
}

// Error 는 GitLab API 가 돌려준 오류를 MCP 도구가 해석하기 좋은 형태로 담는다.
type Error struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("gitlab: %d %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("gitlab: %d", e.StatusCode)
}

func (e *Error) IsUnauthorized() bool { return e.StatusCode == http.StatusUnauthorized }
func (e *Error) IsForbidden() bool    { return e.StatusCode == http.StatusForbidden }
func (e *Error) IsNotFound() bool     { return e.StatusCode == http.StatusNotFound }

// Do 는 인증된 GitLab API 요청을 수행하고 JSON 응답을 out 에 디코드한다.
// out 이 nil 이면 응답 본문은 버린다.
func (c *Client) Do(ctx context.Context, token, method, path string, query url.Values, body, out any) error {
	if token == "" {
		return errors.New("gitlab: missing token")
	}

	reqURL := c.baseURL + "/api/v4" + path
	if len(query) > 0 {
		reqURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("gitlab: encode body: %w", err)
		}
		bodyReader = bytes.NewReader(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return fmt.Errorf("gitlab: new request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("gitlab: do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return &Error{
			StatusCode: resp.StatusCode,
			Message:    extractMessage(raw),
			Body:       string(raw),
		}
	}

	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("gitlab: decode: %w", err)
	}
	return nil
}

// extractMessage 는 GitLab 에러 본문에서 "message" 또는 "error" 를 꺼낸다.
func extractMessage(raw []byte) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return strings.TrimSpace(string(raw))
	}
	for _, key := range []string{"message", "error", "error_description"} {
		if v, ok := m[key]; ok {
			switch t := v.(type) {
			case string:
				return t
			case map[string]any:
				b, _ := json.Marshal(t)
				return string(b)
			}
		}
	}
	return strings.TrimSpace(string(raw))
}

// EncodeProjectID 는 프로젝트 식별자(ID 숫자 또는 "namespace/project")를 URL 경로에 안전하게 넣는다.
func EncodeProjectID(id string) string {
	return url.PathEscape(id)
}
