package api

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	// selectBlockRe 匹配页面里的一个 <select> 块，第 1 个分组是 id，第 2 个分组是内部的选项
	selectBlockRe = regexp.MustCompile(`(?s)<select[^>]*?\bid\s*=\s*["']([^"']+)["'][^>]*>(.*?)</select>`)
	// optionTagRe 匹配单个 <option>，第 1 个分组是 value（即 ID），第 2 个分组是显示文本
	optionTagRe = regexp.MustCompile(`(?s)<option[^>]*?\bvalue\s*=\s*["']([^"']*)["'][^>]*>\s*([^<]*?)\s*</option>`)
)

const lessonSearchPage = byytBase + "/student/for-std/lesson-search"

// dynamicOptionItem 是 /ws/ 选项接口返回的单条数据，如学历层次、开课部门
type dynamicOptionItem struct {
	ID     int    `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	NameZh string `json:"nameZh"`
}

// RefreshDynamicList 重新抓取选课查询页里那些“不固定”的下拉选项：
// 学期、学历层次、开课部门、课程类别，每项都是“文本 -> ID”的映射。
//
// 这些选项来源不同，需要分别获取：
//   - 学期、课程类别：服务端直接渲染在页面里，抓页面解析 <select> 的 <option>；
//   - 学历层次：/ws/major-select/data/educations
//   - 开课部门：/ws/select-department/departments/queryByIsOpenCourseAndBizTypeAndPermCode
//
// 依赖登录态和 studentAssoc，需要先完成登录。
func (c *Client) RefreshDynamicList() error {
	sa := c.StudentAssoc()
	if sa == "" {
		return fmt.Errorf("Failed to get lesson search dynamic options: client is not logged in, call Refresh first")
	}

	html, err := getText(c, lessonSearchPage+"/index/"+sa, nil, lessonSearchPage)
	if err != nil {
		return fmt.Errorf("Failed to get lesson search page: %w", err)
	}

	selects := parseSelectOptions(html)

	semesterAssoc, ok := selects["semesterAssocs"]
	if !ok {
		return fmt.Errorf("Semester select box (id=\"semesterAssocs\") not found in lesson search page")
	}

	courseTypeAssoc, ok := selects["courseTypeAssocs"]
	if !ok {
		return fmt.Errorf("Course type select box (id=\"courseTypeAssocs\") not found in lesson search page")
	}

	courseEducationAssoc, err := getDynamicOptionItems(c, "/ws/major-select/data/educations", educationLabel)
	if err != nil {
		return fmt.Errorf("Failed to get course education options: %w", err)
	}

	openDepartmentAssoc, err := getDynamicOptionItems(c, "/ws/select-department/departments/queryByIsOpenCourseAndBizTypeAndPermCode", departmentLabel)
	if err != nil {
		return fmt.Errorf("Failed to get open department options: %w", err)
	}

	c.setDynamicList(&SearchLessonDynamicList{
		semesterAssoc:        semesterAssoc,
		courseEducationAssoc: courseEducationAssoc,
		openDepartmentAssoc:  openDepartmentAssoc,
		courseTypeAssoc:      courseTypeAssoc,
	})

	return nil
}

// parseSelectOptions 解析页面里所有 <select>，返回 “select 的 id -> (文本 -> ID)”
func parseSelectOptions(html string) map[string]map[string]string {
	options := make(map[string]map[string]string)

	for _, block := range selectBlockRe.FindAllStringSubmatch(html, -1) {
		id, content := block[1], block[2]

		items := make(map[string]string)
		for _, option := range optionTagRe.FindAllStringSubmatch(content, -1) {
			value, text := option[1], option[2]
			// 跳过 “全部学期” “...” 这类只有占位文本、没有真实 ID 的选项
			if value == "" || text == "" {
				continue
			}
			items[text] = value
		}

		if len(items) > 0 {
			options[id] = items
		}
	}

	return options
}

// getDynamicOptionItems 调用返回选项数组的 /ws/ 接口，把每一项整理成“文本 -> ID”
func getDynamicOptionItems(c *Client, path string, label func(dynamicOptionItem) string) (map[string]string, error) {
	params := map[string]stringOrSlice{"bizTypeId": "2"}

	items, err := get[[]dynamicOptionItem](c, byytBase+"/student"+path, &params, lessonSearchPage)
	if err != nil {
		return nil, err
	}

	options := make(map[string]string, len(*items))
	for _, item := range *items {
		text := label(item)
		if text == "" {
			continue
		}
		options[text] = strconv.Itoa(item.ID)
	}

	if len(options) == 0 {
		return nil, fmt.Errorf("No option returned by %s", path)
	}

	return options, nil
}

// educationLabel 是学历层次下拉框的显示文本，接口里的 nameZh/name 可能带前后空格
func educationLabel(item dynamicOptionItem) string {
	if name := strings.TrimSpace(item.NameZh); name != "" {
		return name
	}
	return strings.TrimSpace(item.Name)
}

// departmentLabel 是开课部门下拉框的显示文本，接口返回形如 “015902：软件工程学院”，去掉编码前缀只保留名称
func departmentLabel(item dynamicOptionItem) string {
	name := strings.TrimSpace(item.NameZh)
	if name == "" {
		name = strings.TrimSpace(item.Name)
	}
	if _, after, ok := strings.Cut(name, "："); ok {
		return strings.TrimSpace(after)
	}
	return name
}
