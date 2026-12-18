package api

import (
	"fmt"
	"net/url"
)

const byytBase = "https://byyt.ecnu.edu.cn"

// stringOrSlice 是为 GET 参数设计的类型
type stringOrSlice interface{}

// LocationType 指定从一次重定向响应里抽取哪一部分
type LocationType int

const (
	// LocationParam 表示从重定向 URL 的查询参数里取值
	LocationParam LocationType = 1
	// LocationPath 表示取重定向 URL 路径的最后一段
	LocationPath LocationType = 2
)

// SearchLessonDynamicList 是选课查询页里不固定的下拉选项
type SearchLessonDynamicList struct {
	semesterAssoc        map[string]string // 学期信息
	courseEducationAssoc map[string]string // 学历层次信息
	openDepartmentAssoc  map[string]string // 开课部门信息
	courseTypeAssoc      map[string]string // 课程类型信息
}

// Semesters 返回学期选项
func (l *SearchLessonDynamicList) Semesters() map[string]string {
	if l == nil {
		return nil
	}
	return cloneMap(l.semesterAssoc)
}

// CourseEducations 返回学历层次选项
func (l *SearchLessonDynamicList) CourseEducations() map[string]string {
	if l == nil {
		return nil
	}
	return cloneMap(l.courseEducationAssoc)
}

// OpenDepartments 返回开课部门选项
func (l *SearchLessonDynamicList) OpenDepartments() map[string]string {
	if l == nil {
		return nil
	}
	return cloneMap(l.openDepartmentAssoc)
}

// CourseTypes 返回课程类别选项
func (l *SearchLessonDynamicList) CourseTypes() map[string]string {
	if l == nil {
		return nil
	}
	return cloneMap(l.courseTypeAssoc)
}

func cloneMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// resolveIDs 把调用者写的显示文本换成接口需要的 ID。选项表里查不到的值将会原样保留，这样调用者也可以直接传 ID
func resolveIDs(options map[string]string, values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if id, ok := options[v]; ok {
			out = append(out, id)
			continue
		}
		out = append(out, v)
	}
	return out
}

// commonHeaders 是除 Cookie 和 Referer 之外的公共请求头。
// Accept 必须是 */*：/ws/ 这类接口按 Accept 做内容协商，
// 带 text/html 时会返回 XML（<List><item>...</item></List>）而不是 JSON；
// 页面请求在 */* 下仍然返回 text/html，不受影响。
var commonHeaders = map[string]string{
	"User-Agent":                "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:159.0) Gecko/20100101 Firefox/159.0",
	"Accept":                    "*/*",
	"Accept-Language":           "zh-CN,zh;q=0.9,zh-TW;q=0.8,zh-HK;q=0.7,en-US;q=0.6,en;q=0.5",
	"Sec-GPC":                   "1",
	"Connection":                "keep-alive",
	"Upgrade-Insecure-Requests": "1",
	"Sec-Fetch-Dest":            "document",
	"Sec-Fetch-Mode":            "navigate",
	"Sec-Fetch-Site":            "same-site",
	"X-Requested-With":          "XMLHttpRequest",
	"Sec-Fetch-User":            "?1",
	"Priority":                  "u=0, i",
}

// buildHeaders 汇总一次请求要用的头：公共头 + 登录态 + 可选 Referer。
// Cookie 直接写进头，交给 httpUtils 发出去，语义与 AddCookie 等价；
// 返回副本而不是直接改 commonHeaders，避免 Referer 这类单次值污染后续请求。
func (c *Client) buildHeaders(referer string) *map[string]string {
	h := make(map[string]string, len(commonHeaders)+2)
	for k, v := range commonHeaders {
		h[k] = v
	}
	if s := c.Session(); s != "" {
		h["Cookie"] = "SESSION=" + s
	}
	if referer != "" {
		h["Referer"] = referer
	}
	return &h
}

// buildURL 把 params 合并进 base 的查询串：
// 保留 base 上已有的 query，自动转义并按 key 排序，参数为空时不会留下多余的 "?"。
func buildURL(base string, params *map[string]stringOrSlice) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	q := u.Query()
	if params != nil {
		for k, v := range *params {
			switch vt := v.(type) {
			case nil:
				continue
			case string:
				q.Set(k, vt)
			case []string:
				for _, ve := range vt {
					q.Add(k, ve)
				}
			case *[]string:
				if vt == nil {
					continue
				}
				for _, ve := range *vt {
					q.Add(k, ve)
				}
			default:
				return "", fmt.Errorf("Unexpected type %T for query param %q", v, k)
			}
		}
	}
	u.RawQuery = q.Encode()

	return u.String(), nil
}
