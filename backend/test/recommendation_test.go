package test

import (
	"context"
	"testing"

	"sjqu-course-planner/internal/dto"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
	"sjqu-course-planner/internal/service"
)

func TestRecommendationPreferenceOnlyChangesOrder(t *testing.T) {
	ctx := context.Background()
	student := createUserWithRole(t, "rec_student", "123456", "student")

	major := &model.Major{Code: "REC", Name: "推荐测试专业"}
	if err := testDB.Create(major).Error; err != nil {
		t.Fatalf("创建专业失败: %v", err)
	}
	plan := &model.TrainingPlan{MajorID: major.ID, Grade: "2023", Name: "推荐测试方案"}
	if err := testDB.Create(plan).Error; err != nil {
		t.Fatalf("创建培养方案失败: %v", err)
	}
	category := &model.Category{PlanID: plan.ID, Name: "专业选修", RequiredCredits: 10}
	if err := testDB.Create(category).Error; err != nil {
		t.Fatalf("创建类别失败: %v", err)
	}
	courseA := &model.Course{Code: "REC101", Name: "数据结构", Credits: 3, Nature: 1}
	courseB := &model.Course{Code: "REC102", Name: "人工智能导论", Credits: 4, Nature: 2}
	if err := testDB.Create(courseA).Error; err != nil {
		t.Fatalf("创建课程失败: %v", err)
	}
	if err := testDB.Create(courseB).Error; err != nil {
		t.Fatalf("创建课程失败: %v", err)
	}
	ccA := &model.CourseCategory{CourseID: courseA.ID, CategoryID: category.ID}
	ccB := &model.CourseCategory{CourseID: courseB.ID, CategoryID: category.ID}
	if err := testDB.Create(ccA).Error; err != nil {
		t.Fatalf("创建课程类别关系失败: %v", err)
	}
	if err := testDB.Create(ccB).Error; err != nil {
		t.Fatalf("创建课程类别关系失败: %v", err)
	}
	offering := &model.CourseOffering{CourseID: courseA.ID, Semester: "2024-2025-1"}
	if err := testDB.Create(offering).Error; err != nil {
		t.Fatalf("创建开课信息失败: %v", err)
	}
	if err := testDB.Create(&model.CourseOffering{CourseID: courseB.ID, Semester: "2024-2025-1"}).Error; err != nil {
		t.Fatalf("创建开课信息失败: %v", err)
	}
	if err := testDB.Create(&model.StudentProfile{UserID: student.ID, MajorID: major.ID, StudentNo: "REC2023001", Grade: "2023"}).Error; err != nil {
		t.Fatalf("创建学生档案失败: %v", err)
	}
	t.Cleanup(func() {
		testDB.Exec("DELETE FROM course_offering WHERE course_id IN (?,?)", courseA.ID, courseB.ID)
		testDB.Exec("DELETE FROM course_category WHERE course_id IN (?,?)", courseA.ID, courseB.ID)
		testDB.Exec("DELETE FROM student_profile WHERE user_id = ?", student.ID)
		testDB.Exec("DELETE FROM course WHERE id IN (?,?)", courseA.ID, courseB.ID)
		testDB.Exec("DELETE FROM category WHERE id = ?", category.ID)
		testDB.Exec("DELETE FROM training_plan WHERE id = ?", plan.ID)
		testDB.Exec("DELETE FROM major WHERE id = ?", major.ID)
	})

	svc := service.NewStudentService(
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

	list, err := svc.MyRecommendations(ctx, student.ID, "", dto.RecommendationPreference{
		Interests:    []string{"数据"},
		PreferNature: 2,
		PreferEasy:   true,
	})
	if err != nil {
		t.Fatalf("推荐失败: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("偏好不应改变候选集，期望 2 门，实际 %d", len(list))
	}
	if list[0].CourseCode != "REC101" {
		t.Fatalf("兴趣+轻负担偏好应把 REC101 排前，实际 %s", list[0].CourseCode)
	}

	list, err = svc.MyRecommendations(ctx, student.ID, "", dto.RecommendationPreference{PreferNature: 2})
	if err != nil {
		t.Fatalf("推荐失败: %v", err)
	}
	if list[0].CourseCode != "REC102" {
		t.Fatalf("选修偏好应把 REC102 排前，实际 %s", list[0].CourseCode)
	}
	if list[0].PreferenceReason == "" {
		t.Fatal("命中偏好时应返回偏好理由")
	}
}
