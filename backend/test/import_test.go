package test

import (
	"context"
	"strings"
	"testing"

	"sjqu-course-planner/internal/config"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
	"sjqu-course-planner/internal/service"
)

func TestImportRecordsValidation(t *testing.T) {
	ctx := context.Background()
	student := createUserWithRole(t, "imp_student", "123456", "student")
	major := &model.Major{Code: "IMP", Name: "导入测试专业"}
	if err := testDB.Create(major).Error; err != nil {
		t.Fatalf("创建专业失败: %v", err)
	}
	profile := &model.StudentProfile{UserID: student.ID, MajorID: major.ID, StudentNo: "IMP2023001", Grade: "2023"}
	if err := testDB.Create(profile).Error; err != nil {
		t.Fatalf("创建学生档案失败: %v", err)
	}
	course := &model.Course{Code: "IMP101", Name: "导入测试课程", Credits: 3, Nature: 1}
	if err := testDB.Create(course).Error; err != nil {
		t.Fatalf("创建课程失败: %v", err)
	}
	semester := &model.Semester{Code: "2024-2025-1", AcademicYear: "2024-2025", TermNo: 1, SequenceNo: 3, DisplayName: "2024-2025学年第一学期"}
	if err := testDB.Create(semester).Error; err != nil {
		t.Fatalf("创建学期失败: %v", err)
	}
	t.Cleanup(func() {
		testDB.Exec("DELETE FROM student_record WHERE student_id = ?", student.ID)
		testDB.Exec("DELETE FROM student_profile WHERE user_id = ?", student.ID)
		testDB.Exec("DELETE FROM course WHERE id = ?", course.ID)
		testDB.Exec("DELETE FROM semester WHERE id = ?", semester.ID)
		testDB.Exec("DELETE FROM major WHERE id = ?", major.ID)
	})

	svc := service.NewImportService(
		repository.NewStudentRecordRepo(testDB),
		repository.NewCourseRepo(testDB),
		repository.NewSemesterRepo(testDB),
		repository.NewStudentProfileRepo(testDB),
		config.Import{MaxRows: 100, AllowedSuffixes: []string{".csv"}},
	)

	valid := "course_code,course_name,semester,status,score,credits\nIMP101,导入测试课程,2024-2025-1,通过,88,3\n"
	res, err := svc.ImportRecords(ctx, student.ID, "records.csv", strings.NewReader(valid))
	if err != nil {
		t.Fatalf("合法 CSV 导入失败: %v", err)
	}
	if res.Success != 1 || res.Failed != 0 {
		t.Fatalf("合法 CSV 导入结果不符: %+v", res)
	}

	cases := []struct {
		name    string
		csv     string
		contain string
	}{
		{"课程不存在", "course_code,semester,status\nNOPE999,2024-2025-1,通过\n", "课程不存在"},
		{"非法学期", "course_code,semester,status\nIMP101,2099-2100-1,通过\n", "学期不存在"},
		{"非法成绩", "course_code,semester,status,score\nIMP101,2024-2025-1,通过,150\n", "成绩必须"},
		{"非法状态", "course_code,semester,status\nIMP101,2024-2025-1,未知状态\n", "状态只能"},
		{"重复行", "course_code,semester,status\nIMP101,2024-2025-1,通过\nIMP101,2024-2025-1,通过\n", "重复"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := svc.ImportRecords(ctx, student.ID, "records.csv", strings.NewReader(tc.csv))
			if err != nil {
				t.Fatalf("导入返回系统错误: %v", err)
			}
			if res.Failed == 0 || len(res.Errors) == 0 {
				t.Fatalf("应产生行错误: %+v", res)
			}
			found := false
			for _, e := range res.Errors {
				if strings.Contains(e.Reason, tc.contain) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("错误原因应包含 %q，实际 %+v", tc.contain, res.Errors)
			}
		})
	}

	if _, err := svc.ImportRecords(ctx, student.ID, "records.txt", strings.NewReader(valid)); err == nil {
		t.Fatal("不支持的扩展名应返回错误")
	}
}
