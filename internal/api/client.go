package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HttpClient struct {
	BaseURL string
	Client  *http.Client
}

// NewHttpClient 创建新的 HttpClient
func NewHttpClient(baseURL string) *HttpClient {
	return &HttpClient{
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

var DefaultClient = NewHttpClient(BaseURL)

// PostWithoutToken 发送 POST 请求, 不需要Token，path 例子 "/api/login"。
func (c *HttpClient) PostWithoutToken(path string, payload interface{}, out interface{}) error {
	return c.doRequest("POST", path, "", payload, out)
}

// Post 发送 POST 请求
func (c *HttpClient) Post(path string, token string, payload interface{}, out interface{}) error {
	return c.doRequest("POST", path, token, payload, out)
}

// Get 发送 GET 请求
func (c *HttpClient) Get(path string, token string, out interface{}) error {
	return c.doRequest("GET", path, token, nil, out)
}

// Do 提供更底层的请求能力
func (c *HttpClient) Do(method, path string, token string, payload interface{}, out interface{}) error {
	return c.doRequest(method, path, token, payload, out)
}

// doRequest 内部实现：构建请求 -> 执行 -> 读取 body -> HTTP code 检查 -> parse GenericResponse -> decode data
func (c *HttpClient) doRequest(method, path string, token string, payload interface{}, out interface{}) error {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewBuffer(b)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, body)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 读取 body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// HTTP 状态码检查（非 2xx 直接返回错误并带上 body 帮助排查）
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// 解析后端统一响应体并判断业务码
	gr, err := ParseResponseBody(bodyBytes)
	if err != nil {
		// ParseResponseBody 在业务错误时会返回 gr + error（error 包含 message）
		// 这里直接返回错误；若需要也可以将 gr 返回给上层供调试。
		return err
	}

	// 如果调用者需要结果并传入了 out，则解码 Data 至 out
	if out != nil {
		if err := gr.DecodeData(out); err != nil {
			return err
		}
	}

	return nil
}
