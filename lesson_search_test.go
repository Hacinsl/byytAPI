package byytapi_test

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	byytapi "github.com/Hacinsl/byytAPI"
	"github.com/google/uuid"
)

// 这些测试会真实访问教务系统，属于集成测试：
//
//	go test -v -run TestLessonSearch .
//
// 想换学生或换 SSO 地址，用环境变量覆盖即可：
//
//	$env:BYYT_UUID="..."; $env:BYYT_SSO_BASE="https://..."; go test -v -run TestLessonSearch .
//
// 只想跑纯单元测试时用 go test -short .，集成测试会被跳过。
const (
	defaultUUID     = ""
	defaultSSOBase  = "https://ecnusso.hacinsl.top"
	debugEnvKey     = "BYYT_DEBUG"
	uuidEnvKey      = "BYYT_UUID"
	ssoBaseEnvKey   = "BYYT_SSO_BASE"
	semesterKeyword = "2025"
)

func newTestClient(t *testing.T) *byytapi.Client {
	t.Helper()

	if testing.Short() {
		t.Skip("集成测试：go test -short 下跳过")
	}

	if os.Getenv(debugEnvKey) != "" {
		byytapi.EnableDebug()
	}

	uuidStr := os.Getenv(uuidEnvKey)
	if uuidStr == "" {
		uuidStr = defaultUUID
	}
	u, err := uuid.Parse(uuidStr)
	if err != nil {
		t.Fatalf("解析 uuid %q 失败: %v", uuidStr, err)
	}

	base := os.Getenv(ssoBaseEnvKey)
	if base == "" {
		base = defaultSSOBase
	}

	c, err := byytapi.NewFromURL(u, base)
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	t.Logf("登录成功: studentAssoc=%s", c.StudentAssoc())
	return c
}

// TestLessonSearch 走一遍完整链路：登录 -> 取下拉选项 -> 按条件搜索
func TestLessonSearch(t *testing.T) {
	c := newTestClient(t)

	opts, err := c.DynamicOptions()
	if err != nil {
		t.Fatalf("获取下拉选项失败: %v", err)
	}

	dumpOptions(t, "学期", opts.Semesters())
	dumpOptions(t, "课程类别", opts.CourseTypes())
	dumpOptions(t, "开课部门", opts.OpenDepartments())
	dumpOptions(t, "学历层次", opts.CourseEducations())

	resp, err := c.LessonSearch(
		byytapi.WithCourseCodeOrName("计算机系统"),
		byytapi.WithCreditRange(0, 4),
		byytapi.WithCourseEducation("本科"),
		byytapi.WithCourseType("专业教育课程"),
		byytapi.WithLessonCodeOrName("软件工程"),
		byytapi.WithOpenDepartment("软件工程学院"),
		byytapi.WithSemester("2027春"),
		byytapi.WithPage(1, 10),
	)
	if err != nil {
		t.Fatalf("搜索失败: %v", err)
	}

	t.Logf("共 %d 个教学班，总 %d 页；当前第 %d 页，每页 %d 条，本页 %d 条",
		resp.Page.TotalRows, resp.Page.TotalPages,
		resp.Page.CurrentPage, resp.Page.RowsPerPage, len(resp.Data))
	dumpItems(t, resp.Data)

	if resp.Page.TotalRows == 0 {
		t.Log("提示：结果为空，可能是学期已过期或关键字不匹配")
	}
}

// dumpItems 把教学班的所有字段逐条打印，第一行是字段名，复合字段用 JSON 单行输出
func dumpItems(t *testing.T, items []byytapi.LessonSearchItem) {
	t.Helper()

	typ := reflect.TypeFor[byytapi.LessonSearchItem]()
	header := make([]string, typ.NumField())
	for i := range header {
		header[i] = typ.Field(i).Name
	}
	t.Log("  " + strings.Join(header, "\t"))

	for _, item := range items {
		v := reflect.ValueOf(item)
		row := make([]string, v.NumField())
		for i := range row {
			row[i] = formatField(v.Field(i))
		}
		t.Log("  " + strings.Join(row, "\t"))
	}
}

func formatField(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Struct, reflect.Slice, reflect.Map, reflect.Pointer:
		b, err := json.Marshal(v.Interface())
		if err != nil {
			return fmt.Sprintf("%v", v.Interface())
		}
		return string(b)
	default:
		return fmt.Sprintf("%v", v.Interface())
	}
}

// dumpOptions 把一张“显示文本 -> ID”的选项表按名称排序后逐条打印
func dumpOptions(t *testing.T, label string, options map[string]string) {
	t.Helper()

	t.Logf("%s选项 %d 个:", label, len(options))
	keys := make([]string, 0, len(options))
	for name := range options {
		keys = append(keys, name)
	}
	slices.Sort(keys)
	for _, name := range keys {
		t.Logf("  %s -> %s", name, options[name])
	}
}

// TestDynamicOptions 单独验证下拉选项的抓取与映射
func TestDynamicOptions(t *testing.T) {
	c := newTestClient(t)

	opts, err := c.DynamicOptions()
	if err != nil {
		t.Fatalf("获取下拉选项失败: %v", err)
	}

	found := false
	for name := range opts.Semesters() {
		if strings.Contains(name, semesterKeyword) {
			found = true
			t.Logf("命中目标学期: %s", name)
		}
	}
	if !found {
		t.Logf("没有找到包含 %q 的学期", semesterKeyword)
	}

	// 返回的是副本，改它不应影响 Client 内部状态
	before := len(opts.Semesters())
	m := opts.Semesters()
	for k := range m {
		delete(m, k)
	}
	if after := len(opts.Semesters()); after != before {
		t.Errorf("Semesters() 应返回副本，改动前 %d 个，改动后 %d 个", before, after)
	} else if before > 0 {
		t.Logf("已确认 Semesters() 返回副本，外部清空后内部仍有 %d 个", after)
	}
}
