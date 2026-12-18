package api

import (
	"encoding/json"
	"fmt"
	"net/url"

	httputils "github.com/Hacinsl/httpUtils"
)

const (
	ssoLoginURL = "https://sso.ecnu.edu.cn/login?service=https://byyt.ecnu.edu.cn/sso/login"
	byytLogin   = byytBase + "/sso/login"
)

type envelopResponse struct {
	Ok  bool            `json:"ok"`
	Msg json.RawMessage `json:"msg"`
}

type ticketSuccessResponse struct {
	Ticket string `json:"ticket"`
}

type ticketFailResponse string

// refreshSession 向 ssoServer 换取 byyt 的 session，并写回 Client
func (c *Client) refreshSession() error {
	resp, err := httputils.Get[envelopResponse](c.base.String()+"/ticket", &url.Values{
		"uuid":    {c.uuid.String()},
		"service": {byytLogin},
	}, nil, nil)
	if err != nil {
		return fmt.Errorf("Failed to get ticket for uuid %s: %w", c.uuid, err)
	}

	if !resp.Ok {
		var fail ticketFailResponse
		if err := json.Unmarshal(resp.Msg, &fail); err != nil {
			return fmt.Errorf("Failed to unmarshal ticket response for uuid %s: %w", c.uuid, err)
		}
		return fmt.Errorf("Failed to get ticket for uuid %s: %s", c.uuid, fail)
	}

	var success ticketSuccessResponse
	if err := json.Unmarshal(resp.Msg, &success); err != nil {
		return fmt.Errorf("Failed to unmarshal ticket response for uuid %s: %w", c.uuid, err)
	}
	ticket := success.Ticket

	s, err := getCookie(c, byytLogin, &url.Values{"ticket": {ticket}}, "SESSION", ssoLoginURL)
	if err != nil {
		return fmt.Errorf("Failed to get session with ticket %s: %w", ticket, err)
	}
	c.setSession(*s)

	// 这一步不会产生额外信息，但是激活 SESSION 的必要操作
	if _, err := getText(c, byytLogin, nil, ssoLoginURL); err != nil {
		return fmt.Errorf("Failed to activate session with ticket %s: %w", ticket, err)
	}

	return nil
}
