package api

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexFloat 兼容接口把数值字段偶尔返回成字符串（如 "0"、"2.0"）或空值的情况
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		return nil
	}
	s = strings.Trim(s, `"`)
	if s == "" {
		return nil
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		*f = FlexFloat(v)
	}
	return nil
}

// FlexBool 兼容接口把布尔字段返回成 0/1、"true"/"false" 或空值的情况
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(raw []byte) error {
	switch strings.Trim(strings.TrimSpace(string(raw)), `"`) {
	case "true", "1":
		*b = true
	case "false", "0":
		*b = false
	}
	return nil
}

// LessonSearchResp 对应选课搜索接口的 JSON 返回，顶层结构与教务系统的分页格式一致
type LessonSearchResp struct {
	Data []LessonSearchItem `json:"data"`
	Page LessonSearchPage   `json:"_page_"` // 页面相关
}

// LessonSearchPage 分页信息
type LessonSearchPage struct {
	CurrentPage int `json:"currentPage"` // 当前页码，从 1 开始
	RowsInPage  int `json:"rowsInPage"`  // 本页实际返回条数
	RowsPerPage int `json:"rowsPerPage"` // 每页条数
	TotalRows   int `json:"totalRows"`   // 总条数
	TotalPages  int `json:"totalPages"`  // 总页数
}

// LessonSearchItem 单个教学班
type LessonSearchItem struct {
	ScheduleText ScheduleText `json:"scheduleText"` // 上课时间/地点/教师的多种拼装文本
	TeachLang    NameOnly     `json:"teachLang"`    // 授课语言，如“中文”
	CourseType   NameOnly     `json:"courseType"`   // 课程类别，如“学科基础课程”
	Code         string       `json:"code"`         // 教学班代码，如 "CS1102.01"

	// HasTeachingStructuredDocument 是否有结构化教学文档
	HasTeachingStructuredDocument bool `json:"hasTeachingStructuredDocument"`

	OpenDepartment NameOnly `json:"openDepartment"` // 开课院系
	NameZh         string   `json:"nameZh"`         // 教学班名称（面向年级/专业说明）
	LimitCount     int      `json:"limitCount"`     // 容量上限
	StdCount       int      `json:"stdCount"`       // 已选人数

	// MinorCourse 是否为辅修课程，实测恒为 null、内容未知，故保留原始 JSON
	MinorCourse json.RawMessage `json:"minorCourse"`
	// Remark 备注，实测恒为 null
	Remark *string `json:"remark"`

	ExamMode            NameOnly `json:"examMode"`            // 考核方式，如“考试”
	HasTeachingSyllabus bool     `json:"hasTeachingSyllabus"` // 是否有教学大纲
	CourseProperty      NameOnly `json:"courseProperty"`      // 课程属性

	// Compulsorys 修读性质，取值形如 "COMPULSORY"、"ELECTIVE"，可能同时出现
	Compulsorys []string `json:"compulsorys"`

	RequiredPeriodInfo RequiredPeriodInfo `json:"requiredPeriodInfo"` // 学时/周数要求
	Course             CourseInfo         `json:"course"`             // 课程基本信息

	ID int `json:"id"` // 教学班 ID

	// TeachingSyllabusFileInfo 教学大纲文件，实测恒为 null、内容未知，故保留原始 JSON
	TeachingSyllabusFileInfo json.RawMessage `json:"teachingSyllabusFileInfo"`

	TeacherAssignmentList []TeacherAssignment `json:"teacherAssignmentList"` // 授课教师及角色
}

// ScheduleText 课程表文本的多种拼装形式，每个子对象都同时给出中英文
type ScheduleText struct {
	// DateTimePlacePersonText 周次 + 星期 + 节次 + 校区 + 教室 + 教师
	DateTimePlacePersonText TextGroup `json:"dateTimePlacePersonText"`
	// DateTimeText 周次 + 星期 + 节次
	DateTimeText TextGroup `json:"dateTimeText"`
	// RoomSeatText 教室及座位数
	RoomSeatText TextGroup `json:"roomSeatText"`
	// DateTimePlaceText 周次 + 星期 + 节次 + 校区 + 教室
	DateTimePlaceText TextGroup `json:"dateTimePlaceText"`
}

// TextGroup 中文 / 原文 / 英文三种文本
type TextGroup struct {
	TextZh string `json:"textZh"`
	Text   string `json:"text"`
	TextEn string `json:"textEn"`
}

// NameOnly 只带中文名的通用对象（授课语言、课程类别、开课院系、考核方式等）
type NameOnly struct {
	NameZh string `json:"nameZh"`
}

// RequiredPeriodInfo 学时与周数要求。实测只有 weeks、total 有值，
// 其余字段可能为 null 或数字，故统一用指针以区分“缺失”与 0。
type RequiredPeriodInfo struct {
	Weeks int `json:"weeks"` // 周数
	Total int `json:"total"` // 总学时

	Theory            *FlexFloat `json:"theory"`            // 理论学时
	Practice          *FlexFloat `json:"practice"`          // 实践学时
	Experiment        *FlexFloat `json:"experiment"`        // 实验学时
	Design            *FlexFloat `json:"design"`            // 设计学时
	Extra             *FlexFloat `json:"extra"`             // 课外学时
	Machine           *FlexFloat `json:"machine"`           // 上机学时
	Test              *FlexFloat `json:"test"`              // 测验学时
	DispersedPractice *FlexFloat `json:"dispersedPractice"` // 分散实践
	FocusPractice     *FlexFloat `json:"focusPractice"`     // 集中实践
	PeriodsPerWeek    *FlexFloat `json:"periodsPerWeek"`    // 每周学时

	TheoryUnit        *FlexFloat `json:"theoryUnit"`        // 理论单位
	PracticeUnit      *FlexFloat `json:"practiceUnit"`      // 实践单位
	ExperimentUnit    *FlexFloat `json:"experimentUnit"`    // 实验单位
	DesignUnit        *FlexFloat `json:"designUnit"`        // 设计单位
	ExtraUnit         *FlexFloat `json:"extraUnit"`         // 课外单位
	MachineUnit       *FlexFloat `json:"machineUnit"`       // 上机单位
	TestUnit          *FlexFloat `json:"testUnit"`          // 测验单位
	FocusPracticeUnit *FlexFloat `json:"focusPracticeUnit"` // 集中实践单位

	RequireTheory     *FlexBool `json:"requireTheory"`     // 是否要求理论
	RequirePractice   *FlexBool `json:"requirePractice"`   // 是否要求实践
	RequireExperiment *FlexBool `json:"requireExperiment"` // 是否要求实验
	RequireDesign     *FlexBool `json:"requireDesign"`     // 是否要求设计
	RequireExtra      *FlexBool `json:"requireExtra"`      // 是否要求课外
	RequireMachine    *FlexBool `json:"requireMachine"`    // 是否要求上机
	RequireTest       *FlexBool `json:"requireTest"`       // 是否要求测验
}

// CourseInfo 课程基本信息（同一门课的多个教学班共享）
type CourseInfo struct {
	Code              string `json:"code"`              // 课程代码，如 "CS1102"
	Credits           int    `json:"credits"`           // 学分
	NameZh            string `json:"nameZh"`            // 课程名称
	ID                int    `json:"id"`                // 课程 ID
	HasCourseSyllabus bool   `json:"hasCourseSyllabus"` // 是否有课程大纲
}

// TeacherAssignment 教师分工
type TeacherAssignment struct {
	// Role 教师角色，实测为 "MAJOR"（主讲）等枚举值
	Role   string   `json:"role"`
	Person NameOnly `json:"person"` // 教师信息
}

// LessonSearchQuery 是一次选课查询的全部条件，零值表示“不带该条件”。
//
// 四个 Assoc 字段既可以填下拉框里的显示文本，也可以直接填接口使用的 ID，
// 由 resolveIDs 在发请求前统一转换。
type LessonSearchQuery struct {
	CourseCodeOrNameLike string // 课程代码或名称，模糊匹配
	CreditGte            string // 学分下限
	CreditLte            string // 学分上限
	LessonCodeOrName     string // 教学班代码或名称，模糊匹配
	Page                 string // 页码，从 1 开始，对应 queryPage__ 的前一段
	PageSize             string // 每页条数，对应 queryPage__ 的后一段

	Semesters        []string // 学期
	CourseEducations []string // 学历层次
	OpenDepartments  []string // 开课部门
	CourseTypes      []string // 课程类别
}

// LessonSearch 按给定条件搜索教学班，q 为 nil 时使用默认条件（第 1 页、每页 100 条）。
//
// 接口的分页参数 queryPage__ 形如 “页码,每页条数”，不是页区间，
// 一次请求只会返回一页，翻页需要改页码重新请求。
func (c *Client) LessonSearch(q *LessonSearchQuery) (*LessonSearchResp, error) {
	sa := c.StudentAssoc()
	if sa == "" {
		return nil, fmt.Errorf("Failed to search lesson: client is not logged in, call Refresh first")
	}
	if q == nil {
		q = &LessonSearchQuery{}
	}

	page, pageSize := q.Page, q.PageSize
	if page == "" {
		page = "1"
	}
	if pageSize == "" {
		pageSize = "100"
	}

	dyn := c.DynamicList()
	if dyn == nil {
		if len(q.Semesters)+len(q.CourseEducations)+len(q.OpenDepartments)+len(q.CourseTypes) > 0 {
			return nil, fmt.Errorf("Failed to search lesson: dynamic options are not loaded, call RefreshDynamicList first")
		}
		dyn = &SearchLessonDynamicList{}
	}

	r, err := get[LessonSearchResp](
		c,
		byytBase+"/student/for-std/lesson-search/search/"+sa,
		&map[string]stringOrSlice{
			"courseCodeOrNameLike":  q.CourseCodeOrNameLike,
			"creditsGte":            q.CreditGte,
			"creditsLte":            q.CreditLte,
			"lessonCodeOrName":      q.LessonCodeOrName,
			"semesterAssocs":        resolveIDs(dyn.semesterAssoc, q.Semesters),
			"courseEducationAssocs": resolveIDs(dyn.courseEducationAssoc, q.CourseEducations),
			"openDepartmentAssocs":  resolveIDs(dyn.openDepartmentAssoc, q.OpenDepartments),
			"courseTypeAssocs":      resolveIDs(dyn.courseTypeAssoc, q.CourseTypes),
			"queryPage__":           page + "," + pageSize,
		},
		lessonSearchPage+"/index/"+sa,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed to search lesson for course %s: %w", q.CourseCodeOrNameLike, err)
	}
	return r, nil
}
