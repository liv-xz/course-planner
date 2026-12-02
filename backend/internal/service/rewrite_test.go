package service

import "testing"

func TestRewriteQuery(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"选修课最多选几门", "每学期最多选择多少门课程"},
		{"大二下最多能选几门课", "大二下每学期最多选择多少门课程"},
		{"最多选几门", "每学期最多选择多少门课程"},
		{"挂科了成绩怎么覆盖", "重修 未通过成绩怎么覆盖"},
		{"通识课要求多少学分", "通识教育课程要求多少学分"},
		{"专业课要求多少学分", "专业课程要求多少学分"},
		{"毕设多少学分", "毕业设计多少学分"},
		{"学分不够怎么办", "学分缺口怎么办"},
		{"先修课是什么", "先修课程是什么"},

		// 标准词不能被二次替换
		{"专业课程要求多少学分", "专业课程要求多少学分"},
		{"先修课程是什么", "先修课程是什么"},
		{"通识教育课程要求多少学分", "通识教育课程要求多少学分"},
		{"毕业设计多少学分", "毕业设计多少学分"},

		{"  通识课   多少学分  ", "通识教育课程 多少学分"},
		{"", ""},
	}
	for _, c := range cases {
		if got := RewriteQuery(c.in); got != c.want {
			t.Errorf("RewriteQuery(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRewriteQueryIdempotent(t *testing.T) {
	for _, q := range []string{
		"选修课最多选几门",
		"挂科了成绩怎么覆盖",
		"专业课要求多少学分",
		"先修课程是什么",
	} {
		once := RewriteQuery(q)
		if twice := RewriteQuery(once); twice != once {
			t.Errorf("%q: once=%q twice=%q", q, once, twice)
		}
	}
}
