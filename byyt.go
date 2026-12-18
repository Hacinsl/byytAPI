// Package byytapi 是华东师范大学教务系统（byyt.ecnu.edu.cn）的 Go 客户端。
package byytapi

import (
	"net/url"

	"github.com/Hacinsl/byytAPI/internal/api"
	httputils "github.com/Hacinsl/httpUtils"
	"github.com/google/uuid"
)

// Client 是一个已登录的教务系统客户端
type Client struct {
	c *api.Client
}

// New 创建客户端并立即完成登录（换取 SESSION、解析学生关联 ID、抓取选课下拉选项）。其中 base 是 SSO 服务的地址，uuid 是 SSO 侧的登录凭据
func New(u uuid.UUID, base url.URL) (*Client, error) {
	c, err := api.New(u, base)
	if err != nil {
		return nil, err
	}
	return &Client{c: c}, nil
}

// NewFromURL 与 New 相同，只是 SSO 地址用字符串传入，省去调用方解析 URL 的步骤
func NewFromURL(u uuid.UUID, base string) (*Client, error) {
	parsed, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	return New(u, *parsed)
}

// EnableDebug 启用底层 HTTP 客户端的调试输出
func EnableDebug() {
	httputils.EnableDebugOutput = true
}

// Refresh 重新登录并刷新全部缓存状态，登录态失效时调用
func (c *Client) Refresh() error {
	return c.c.Refresh()
}

// Session 返回当前会话 Cookie 的值，未登录时为空串
func (c *Client) Session() string {
	return c.c.Session()
}

// StudentAssoc 返回教务系统里当前学生的关联 ID
func (c *Client) StudentAssoc() string {
	return c.c.StudentAssoc()
}

// DynamicOptions 返回选课查询页的下拉选项（学期、学历层次、开课部门、课程类别）。缓存为空时会先抓取一次
func (c *Client) DynamicOptions() (*SearchLessonDynamicList, error) {
	if l := c.c.DynamicList(); l != nil {
		return l, nil
	}
	if err := c.c.RefreshDynamicList(); err != nil {
		return nil, err
	}
	return c.c.DynamicList(), nil
}

// RefreshDynamicOptions 强制重新抓取下拉选项，选项内容随学期变化时调用
func (c *Client) RefreshDynamicOptions() error {
	return c.c.RefreshDynamicList()
}
