package api

import (
	"fmt"
	"io"
	"net/url"
	"path"

	httputils "github.com/Hacinsl/httpUtils"
)

// 本文件中给出的函数一般情况下只为 byyt 相关的接口提供，其他网络请求直接调用 httputils

// get 承担通用 GET 请求，支持字符串与切片混合的参数列表，结果反序列化到给定类型
// 首次失败时按 session 过期处理，重新登录后再试一次
func get[T any](c *Client, u string, params *map[string]stringOrSlice, referer string) (*T, error) {
	nu, err := buildURL(u, params)
	if err != nil {
		return nil, err
	}

	v, err := httputils.Get[T](nu, nil, nil, c.buildHeaders(referer))
	if err != nil {
		// 考虑到 session 可能失效，重新登录后重试
		if rerr := c.refreshSession(); rerr != nil {
			return nil, fmt.Errorf("Failed to GET %s: %w", nu, err)
		}
		nu, err = buildURL(u, params)
		if err != nil {
			return nil, err
		}

		v, err = httputils.Get[T](nu, nil, nil, c.buildHeaders(referer))
		if err != nil {
			return nil, fmt.Errorf("Failed to GET %s: %w", nu, err)
		}
	}

	return v, nil
}

// getText 获取页面的文本
func getText(c *Client, u string, form *url.Values, referer string) (string, error) {
	resp, err := httputils.GetResp(u, form, nil, c.buildHeaders(referer))
	if err != nil {
		return "", fmt.Errorf("Failed to GET %s: %w", u, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("Failed to read response of %s: %w", u, err)
	}

	return string(body), nil
}

// getCookie 获取响应里指定名字的 cookie 值
func getCookie(c *Client, u string, form *url.Values, key string, referer string) (*string, error) {
	cookies, err := httputils.GetCookie(u, form, nil, c.buildHeaders(referer))
	if err != nil {
		return nil, fmt.Errorf("Failed to GET %s: %w", u, err)
	}

	for i := range cookies {
		if cookies[i].Name == key {
			return &cookies[i].Value, nil
		}
	}
	return nil, fmt.Errorf("Failed to find target cookie %q in response of %s.", key, u)
}

// getLocation 获取重定向响应的指定部分
func getLocation(c *Client, u string, form *url.Values, t LocationType, key string, referer string) (*string, error) {
	nu, err := httputils.GetLocation(u, form, nil, c.buildHeaders(referer))
	if err != nil {
		return nil, fmt.Errorf("Failed to GET %s: %w", u, err)
	}

	switch t {
	case LocationPath:
		p := path.Base(nu.Path)
		return &p, nil
	case LocationParam:
		p := nu.Query().Get(key)
		return &p, nil
	default:
		return nil, fmt.Errorf("Unknown location type.")
	}
}
