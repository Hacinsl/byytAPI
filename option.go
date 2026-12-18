package byytapi

import (
	"strconv"

	"github.com/Hacinsl/byytAPI/internal/api"
)

// Option 是 LessonSearch 的可选查询条件，用 With 系列函数组合
type Option func(*api.LessonSearchQuery)

// WithCourseCodeOrName 按课程代码或名称模糊匹配，接收形如“CS1102”“高等数学”的课程代码或课程名称
func WithCourseCodeOrName(keyword string) Option {
	return func(q *api.LessonSearchQuery) { q.CourseCodeOrNameLike = keyword }
}

// WithLessonCodeOrName 按教学班代码或名称模糊匹配，接收形如“CS1102.01”的教学班代码
func WithLessonCodeOrName(keyword string) Option {
	return func(q *api.LessonSearchQuery) { q.LessonCodeOrName = keyword }
}

// WithCreditRange 按学分区间筛选，接收区间的下限与上限，任一侧传 0 表示该侧不限
func WithCreditRange(min, max float64) Option {
	return func(q *api.LessonSearchQuery) {
		if min >= 0 {
			q.CreditGte = strconv.FormatFloat(min, 'f', -1, 64)
		}
		if max > 0 {
			q.CreditLte = strconv.FormatFloat(max, 'f', -1, 64)
		}
	}
}

// WithPage 按页码与每页条数分页，接收页码与条数，传 0 表示沿用默认值，即第 1 页、每页 100 条
func WithPage(page, pageSize int) Option {
	return func(q *api.LessonSearchQuery) {
		if page > 0 {
			q.Page = strconv.Itoa(page)
		}
		if pageSize > 0 {
			q.PageSize = strconv.Itoa(pageSize)
		}
	}
}

// WithSemester 按学期筛选，接收形如“2025秋”的学期名称或接口 ID
func WithSemester(names ...string) Option {
	return func(q *api.LessonSearchQuery) { q.Semesters = append(q.Semesters, names...) }
}

// WithCourseEducation 按学历层次筛选，接收形如“本科”的学历层次名称或接口 ID
func WithCourseEducation(names ...string) Option {
	return func(q *api.LessonSearchQuery) { q.CourseEducations = append(q.CourseEducations, names...) }
}

// WithOpenDepartment 按开课部门筛选，接收形如“软件工程学院”的开课部门名称或接口 ID
func WithOpenDepartment(names ...string) Option {
	return func(q *api.LessonSearchQuery) { q.OpenDepartments = append(q.OpenDepartments, names...) }
}

// WithCourseType 按课程类别筛选，接收形如“专业教育课程”的课程类别名称或接口 ID
func WithCourseType(names ...string) Option {
	return func(q *api.LessonSearchQuery) { q.CourseTypes = append(q.CourseTypes, names...) }
}
