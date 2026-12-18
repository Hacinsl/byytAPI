package api

import (
	"net/url"
	"sync"

	"github.com/google/uuid"
)

// Client 代表一位学生在教务系统的登录态
type Client struct {
	mu sync.RWMutex

	uuid uuid.UUID
	base url.URL

	session      string
	studentAssoc string
	dynamic      *SearchLessonDynamicList
}

// New 创建 Client 并立即完成一次登录：换取 SESSION、解析 studentAssoc、抓取下拉选项
func New(u uuid.UUID, base url.URL) (*Client, error) {
	c := &Client{uuid: u, base: base}
	if err := c.Refresh(); err != nil {
		return nil, err
	}
	return c, nil
}

// Refresh 重新登录并刷新全部缓存状态
func (c *Client) Refresh() error {
	if err := c.refreshSession(); err != nil {
		return err
	}
	if err := c.refreshStudentAssoc(); err != nil {
		return err
	}
	return c.RefreshDynamicList()
}

// Session 返回当前会话 Cookie 的值，未登录时为空串
func (c *Client) Session() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session
}

// StudentAssoc 返回学生关联 ID，未登录时为空串
func (c *Client) StudentAssoc() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.studentAssoc
}

// DynamicList 返回已缓存的下拉选项，尚未抓取时返回 nil
func (c *Client) DynamicList() *SearchLessonDynamicList {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dynamic
}

func (c *Client) setSession(s string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.session = s
}

func (c *Client) setStudentAssoc(a string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.studentAssoc = a
}

func (c *Client) setDynamicList(l *SearchLessonDynamicList) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dynamic = l
}
