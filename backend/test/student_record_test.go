package test

import (
	"context"
	"errors"
	"testing"

	"sjqu-course-planner/internal/dto"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
	"sjqu-course-planner/internal/service"
)

func floatPtr(v float64) *float64 { return &v }
func stringPtr(v string) *string  { return &v }

func newStudentServiceForTest() *service.StudentService {
	return service.NewStudentService(
		repository.NewStudentProfileRepo(testDB),
		repository.NewTrainingPlanRepo(testDB),
		repository.NewCategoryRepo(testDB),
		repository.NewCourseRepo(testDB),
		repository.NewCourseCategoryRepo(testDB),
		repository.NewPrerequisiteRepo(testDB),
		repository.NewCourseOfferingRepo(testDB),
		repository.NewStudentRecordRepo(testDB),
		repository.NewSemesterRepo(testDB),
	)
}

func TestStudentRecordCreateUpdateDeleteAndOwnership(t *testing.T) {
	ctx := context.Background()
	svc := newStudentServiceForTest()

	var studentRole model.Role
	if err := testDB.Where("name = ?", "student").First(&studentRole).Error; err != nil {
		t.Fatalf("查询学生角色失败: %v", err)
	}

	nameA := "学生A"
	nameB := "学生B"
	userA := &model.User{Username: "stu_record_a", PasswordHash: "x", RoleID: studentRole.ID, Name: &nameA, Status: 1}
	userB := &model.User{Username: "stu_record_b", PasswordHash: "x", RoleID: studentRole.ID, Name: &nameB, Status: 1}
	if err := testDB.Create(userA).Error; err != nil {
		t.Fatalf("创建学生A失败: %v", err)
	}
	if err := testDB.Create(userB).Error; err != nil {
		t.Fatalf("创建学生B失败: %v", err)
	}

	major := &model.Major{Code: "TST", Name: "测试专业"}
	if err := testDB.Create(major).Error; err != nil {
		t.Fatalf("创建专业失败: %v", err)
	}
	profileA := &model.StudentProfile{UserID: userA.ID, MajorID: major.ID, StudentNo: "T2023001", Grade: "2023"}
	profileB := &model.StudentProfile{UserID: userB.ID, MajorID: major.ID, StudentNo: "T2023002", Grade: "2023"}
	if err := testDB.Create(profileA).Error; err != nil {
		t.Fatalf("创建学生A档案失败: %v", err)
	}
	if err := testDB.Create(profileB).Error; err != nil {
		t.Fatalf("创建学生B档案失败: %v", err)
	}

	course := &model.Course{Code: "T201", Name: "测试课程", Credits: 3, Nature: 1}
	if err := testDB.Create(course).Error; err != nil {
		t.Fatalf("创建课程失败: %v", err)
	}
	semester := &model.Semester{Code: "2024-2025-1", AcademicYear: "2024-2025", TermNo: 1, SequenceNo: 3, DisplayName: "2024-2025学年第一学期"}
	if err := testDB.Create(semester).Error; err != nil {
		t.Fatalf("创建学期失败: %v", err)
	}

	t.Cleanup(func() {
		testDB.Exec("DELETE FROM student_record WHERE student_id IN (?,?)", userA.ID, userB.ID)
		testDB.Exec("DELETE FROM student_profile WHERE user_id IN (?,?)", userA.ID, userB.ID)
		testDB.Exec("DELETE FROM user WHERE id IN (?,?)", userA.ID, userB.ID)
		testDB.Exec("DELETE FROM course WHERE id = ?", course.ID)
		testDB.Exec("DELETE FROM semester WHERE id = ?", semester.ID)
		testDB.Exec("DELETE FROM major WHERE id = ?", major.ID)
	})

	item, err := svc.CreateMyRecord(ctx, userA.ID, dto.RecordCreateRequest{
		CourseID: course.ID,
		Score:    floatPtr(85),
		Semester: stringPtr(semester.Code),
		Status:   1,
		Credits:  floatPtr(3),
	})
	if err != nil {
		t.Fatalf("学生新增记录失败: %v", err)
	}
	if item.ID == 0 || item.CourseCode != course.Code {
		t.Fatalf("新增记录返回不符: %+v", item)
	}

	list, err := svc.MyRecords(ctx, userA.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("查询本人记录失败: %v, %+v", err, list)
	}

	updated, err := svc.UpdateMyRecord(ctx, userA.ID, item.ID, dto.RecordUpdateRequest{
		CourseID: course.ID,
		Score:    floatPtr(90),
		Semester: stringPtr(semester.Code),
		Status:   1,
		Credits:  floatPtr(3),
	})
	if err != nil {
		t.Fatalf("学生修改本人记录失败: %v", err)
	}
	if updated.Score == nil || *updated.Score != 90 {
		t.Fatalf("修改后的成绩不符: %+v", updated)
	}

	_, err = svc.UpdateMyRecord(ctx, userB.ID, item.ID, dto.RecordUpdateRequest{
		CourseID: course.ID,
		Score:    floatPtr(60),
		Semester: stringPtr(semester.Code),
		Status:   1,
		Credits:  floatPtr(3),
	})
	if !errors.Is(err, service.ErrRecordForbidden) {
		t.Fatalf("修改他人记录应返回禁止错误，实际: %v", err)
	}

	err = svc.DeleteMyRecord(ctx, userB.ID, item.ID)
	if !errors.Is(err, service.ErrRecordForbidden) {
		t.Fatalf("删除他人记录应返回禁止错误，实际: %v", err)
	}

	if err := svc.DeleteMyRecord(ctx, userA.ID, item.ID); err != nil {
		t.Fatalf("学生删除本人记录失败: %v", err)
	}
	list, err = svc.MyRecords(ctx, userA.ID)
	if err != nil || len(list) != 0 {
		t.Fatalf("删除后记录应为空: %v, %+v", err, list)
	}
}

func TestStudentRecordValidation(t *testing.T) {
	ctx := context.Background()
	svc := newStudentServiceForTest()

	var studentRole model.Role
	if err := testDB.Where("name = ?", "student").First(&studentRole).Error; err != nil {
		t.Fatalf("查询学生角色失败: %v", err)
	}
	name := "校验学生"
	user := &model.User{Username: "stu_record_validation", PasswordHash: "x", RoleID: studentRole.ID, Name: &name, Status: 1}
	if err := testDB.Create(user).Error; err != nil {
		t.Fatalf("创建学生失败: %v", err)
	}
	major := &model.Major{Code: "TSV", Name: "校验专业"}
	if err := testDB.Create(major).Error; err != nil {
		t.Fatalf("创建专业失败: %v", err)
	}
	if err := testDB.Create(&model.StudentProfile{UserID: user.ID, MajorID: major.ID, StudentNo: "T2023003", Grade: "2023"}).Error; err != nil {
		t.Fatalf("创建学生档案失败: %v", err)
	}
	t.Cleanup(func() {
		testDB.Exec("DELETE FROM student_record WHERE student_id = ?", user.ID)
		testDB.Exec("DELETE FROM student_profile WHERE user_id = ?", user.ID)
		testDB.Exec("DELETE FROM user WHERE id = ?", user.ID)
		testDB.Exec("DELETE FROM major WHERE id = ?", major.ID)
	})

	_, err := svc.CreateMyRecord(ctx, user.ID, dto.RecordCreateRequest{
		CourseID: 999999,
		Status:   1,
	})
	if !errors.Is(err, service.ErrCourseNotFound) {
		t.Fatalf("不存在的课程应返回课程不存在，实际: %v", err)
	}

	course := &model.Course{Code: "T202", Name: "校验课程", Credits: 2, Nature: 1}
	if err := testDB.Create(course).Error; err != nil {
		t.Fatalf("创建课程失败: %v", err)
	}
	t.Cleanup(func() { testDB.Exec("DELETE FROM course WHERE id = ?", course.ID) })

	_, err = svc.CreateMyRecord(ctx, user.ID, dto.RecordCreateRequest{
		CourseID: course.ID,
		Score:    floatPtr(101),
		Status:   1,
	})
	if !errors.Is(err, service.ErrInvalidRecord) {
		t.Fatalf("非法成绩应返回参数错误，实际: %v", err)
	}

	_, err = svc.CreateMyRecord(ctx, user.ID, dto.RecordCreateRequest{
		CourseID: course.ID,
		Semester: stringPtr("2099-2100-1"),
		Status:   1,
	})
	if !errors.Is(err, service.ErrSemesterNotFound) {
		t.Fatalf("不存在的学期应返回学期不存在，实际: %v", err)
	}
}
