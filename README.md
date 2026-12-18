# byytAPI

提供 ECNU 教务系统（byyt.ecnu.edu.cn）的全校开课查询接口。Go 模块，导入后包名为 `byytapi`。

```go
import "github.com/Hacinsl/byytAPI"
```

## 鉴权

依靠调用方传入在 [ssoServer](https://github.com/Hacinsl/ssoServer) 注册的 UUID 作为身份凭据，运行时会从 ssoServer 获取教务系统的 SESSION。

## 使用

### Client

使用前需要先初始化 Client。

```go
import (
	"github.com/google/uuid"
	"github.com/Hacinsl/byytAPI"
)

c, err := byytapi.NewFromURL(uuid.MustParse("你的 UUID"), "https://ecnusso.hacinsl.top")
if err != nil {
	return err
}
```

- `byytapi.New(u, base)`：`base` 为 `url.URL`；`NewFromURL` 用字符串传地址，效果相同。
- 创建时会同步完成登录、解析学生关联 ID、抓取下拉选项，失败直接返回错误。
- Client 不持有全局状态，可为不同学生同时创建多个实例。

其他方法：

| 方法 | 说明 |
| --- | --- |
| `Refresh()` | 重新登录并刷新全部缓存，登录态失效时调用 |
| `Session()` | 当前 SESSION 值 |
| `StudentAssoc()` | 当前学生的关联 ID |
| `DynamicOptions()` | 下拉选项：学期、学历层次、开课部门、课程类别 |
| `RefreshDynamicOptions()` | 强制重新抓取下拉选项 |

### LessonSearch

搜索教学班，条件通过 `With` 系列函数组合，不带条件时返回第 1 页、每页 100 条。

```go
resp, err := c.LessonSearch(
	byytapi.WithCourseCodeOrName("计算机系统"),
	byytapi.WithSemester("2025秋"),
	byytapi.WithCourseType("专业教育课程"),
	byytapi.WithOpenDepartment("软件工程学院"),
	byytapi.WithCourseEducation("本科"),
	byytapi.WithCreditRange(0, 4),
	byytapi.WithPage(1, 10),
)
for _, item := range resp.Data {
	fmt.Println(item.Code, item.Course.NameZh, item.StdCount, item.LimitCount)
}
```

| 条件 | 说明 |
| --- | --- |
| `WithCourseCodeOrName(kw)` | 课程代码或名称，模糊匹配 |
| `WithLessonCodeOrName(kw)` | 教学班代码或名称，模糊匹配 |
| `WithCreditRange(min, max)` | 学分区间，传 0 表示该侧不限 |
| `WithSemester(names...)` | 学期，如 `2025秋` |
| `WithCourseEducation(names...)` | 学历层次，如 `本科` |
| `WithOpenDepartment(names...)` | 开课部门，如 `软件工程学院` |
| `WithCourseType(names...)` | 课程类别，如 `专业教育课程` |
| `WithPage(page, pageSize)` | 页码与每页条数，传 0 沿用默认值 |

说明：

- 学期、学历层次、开课部门、课程类别既可传显示名称，也可传接口 ID，发请求前统一转换，可选值从 `DynamicOptions()` 获取。
- 名称写错不会报错，只会查不到结果。
- 返回 `LessonSearchResp`：`Data` 为教学班列表，`Page` 为分页信息（当前页、每页条数、总数、总页数）。

## 测试

集成测试会真实访问教务系统：

```sh
go test -v -run TestLessonSearch .
```

可用环境变量覆盖配置：`BYYT_UUID`、`BYYT_SSO_BASE`、`BYYT_DEBUG`。`go test -short` 跳过集成测试。