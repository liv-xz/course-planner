package service

import "strings"

// 标准词放在前面做 no-op 保护，避免“专业课”把“专业课程”改成“专业课程程”。
var rewritePairs = []string{
	"专业课程", "专业课程",
	"先修课程", "先修课程",
	"通识教育课程", "通识教育课程",
	"毕业设计", "毕业设计",

	"选修课最多选几门", "每学期最多选择多少门课程",
	"最多能选几门课", "每学期最多选择多少门课程",
	"最多能选几门", "每学期最多选择多少门课程",
	"最多选几门", "每学期最多选择多少门课程",
	"挂科了", "重修 未通过",
	"挂科", "重修 未通过",
	"通识课", "通识教育课程",
	"专业课", "专业课程",
	"毕设", "毕业设计",
	"学分不够", "学分缺口",
	"先修课", "先修课程",
}

var queryRewriter = strings.NewReplacer(rewritePairs...)

// RewriteQuery 对用户问题做确定性改写，提升关键词和向量召回。
func RewriteQuery(query string) string {
	q := strings.Join(strings.Fields(query), " ")
	if q == "" {
		return ""
	}
	return strings.TrimSpace(queryRewriter.Replace(q))
}
