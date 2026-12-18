package byytapi

import "github.com/Hacinsl/byytAPI/internal/api"

// LessonSearch 搜索教学班，不带任何选项时返回默认条件下的第 1 页、每页 100 条。
func (c *Client) LessonSearch(opts ...Option) (*LessonSearchResp, error) {
	q := &api.LessonSearchQuery{}
	for _, opt := range opts {
		if opt != nil {
			opt(q)
		}
	}
	return c.c.LessonSearch(q)
}
