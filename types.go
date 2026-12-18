package byytapi

import "github.com/Hacinsl/byytAPI/internal/api"

// 这里把对外暴露的数据类型统一成 byytapi.Xxx，调用方无需关心内部包路径
type (
	// LessonSearchResp 是选课搜索接口的返回结果
	LessonSearchResp = api.LessonSearchResp
	// LessonSearchPage 是分页信息
	LessonSearchPage = api.LessonSearchPage
	// LessonSearchItem 是单个教学班
	LessonSearchItem = api.LessonSearchItem
	// ScheduleText 是上课时间、地点的多种拼装文本
	ScheduleText = api.ScheduleText
	// TextGroup 是中文 / 原文 / 英文三种文本
	TextGroup = api.TextGroup
	// NameOnly 是只带中文名的通用对象
	NameOnly = api.NameOnly
	// RequiredPeriodInfo 是学时与周数要求
	RequiredPeriodInfo = api.RequiredPeriodInfo
	// CourseInfo 是课程基本信息
	CourseInfo = api.CourseInfo
	// TeacherAssignment 是教师分工
	TeacherAssignment = api.TeacherAssignment
	// FlexFloat 兼容接口把数值返回成字符串的情况
	FlexFloat = api.FlexFloat
	// FlexBool 兼容接口把布尔值返回成 0/1 或字符串的情况
	FlexBool = api.FlexBool
	// SearchLessonDynamicList 是选课查询页的下拉选项，键为显示文本、值为接口使用的 ID
	SearchLessonDynamicList = api.SearchLessonDynamicList
)
