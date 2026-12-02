package service

import (
	"context"
	"errors"
	"sort"
	"strings"

	"gorm.io/gorm"

	"sjqu-course-planner/internal/dto"
	"sjqu-course-planner/internal/model"
	"sjqu-course-planner/internal/repository"
)

var ErrStudentProfileNotFound = errors.New("学生档案不存在")

// StudentService 学生端业务
type StudentService struct {
	profileRepo  *repository.StudentProfileRepo
	planRepo     *repository.TrainingPlanRepo
	categoryRepo *repository.CategoryRepo
	courseRepo   *repository.CourseRepo
	ccRepo       *repository.CourseCategoryRepo
	prereqRepo   *repository.PrerequisiteRepo
	offeringRepo *repository.CourseOfferingRepo
	recordRepo   *repository.StudentRecordRepo
	semesterRepo *repository.SemesterRepo
}

func NewStudentService(profileRepo *repository.StudentProfileRepo, planRepo *repository.TrainingPlanRepo,
	categoryRepo *repository.CategoryRepo, courseRepo *repository.CourseRepo,
	ccRepo *repository.CourseCategoryRepo, prereqRepo *repository.PrerequisiteRepo,
	offeringRepo *repository.CourseOfferingRepo, recordRepo *repository.StudentRecordRepo,
	semesterRepo *repository.SemesterRepo) *StudentService {
	return &StudentService{
		profileRepo: profileRepo, planRepo: planRepo, categoryRepo: categoryRepo,
		courseRepo: courseRepo, ccRepo: ccRepo, prereqRepo: prereqRepo,
		offeringRepo: offeringRepo, recordRepo: recordRepo, semesterRepo: semesterRepo,
	}
}

// MyRecords 我的修读记录
func (s *StudentService) MyRecords(ctx context.Context, userID int64) ([]dto.RecordItem, error) {
	records, err := s.recordRepo.ListByStudent(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.RecordItem, 0, len(records))
	for _, r := range records {
		item := dto.RecordItem{
			ID: r.ID, CourseID: r.CourseID, Score: r.Score, Semester: r.Semester, Status: r.Status,
		}
		credits := 0.0
		c, err := s.courseRepo.GetByIDIncludingDeleted(ctx, r.CourseID)
		if err != nil {
			return nil, err
		}
		item.CourseCode = c.Code
		item.CourseName = c.Name
		credits = c.Credits
		if r.Credits != nil {
			credits = *r.Credits
		}
		item.Credits = credits
		out = append(out, item)
	}
	return out, nil
}

// RAGFilter 当前学生的知识检索范围。
func (s *StudentService) RAGFilter(ctx context.Context, userID int64) (RAGFilter, error) {
	profile, err := s.profileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return RAGFilter{}, ErrStudentProfileNotFound
	}
	return RAGFilter{MajorID: profile.MajorID, Grade: profile.Grade, Status: "approved"}, nil
}

// MyAudit 我的学分审核（实时计算，不落库）
func (s *StudentService) MyAudit(ctx context.Context, userID int64) (*dto.AuditResponse, error) {
	profile, err := s.profileRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, ErrStudentProfileNotFound
	}
	plan, err := s.planRepo.GetByMajorGrade(ctx, profile.MajorID, profile.Grade)
	if err != nil {
		return nil, ErrPlanNotFound
	}
	categories, err := s.categoryRepo.ListByPlan(ctx, plan.ID)
	if err != nil {
		return nil, err
	}
	records, err := s.recordRepo.ListByStudent(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 同一门课只保留一条有效记录：通过记录中取最高分，同分取最新
	effective := map[int64]model.StudentRecord{}
	for _, r := range records {
		if r.Status != 1 {
			continue
		}
		old, ok := effective[r.CourseID]
		if !ok || recordBetter(r, old) {
			effective[r.CourseID] = r
		}
	}

	direct := map[int64]float64{}
	for _, r := range effective {
		credits := 0.0
		if r.Credits != nil {
			credits = *r.Credits
		}
		c, err := s.courseRepo.GetByIDIncludingDeleted(ctx, r.CourseID)
		if err != nil {
			return nil, err
		}
		if r.Credits == nil {
			credits = c.Credits
		}
		ccs, err := s.ccRepo.ListByCourse(ctx, r.CourseID)
		if err != nil {
			return nil, err
		}
		for _, cc := range ccs {
			direct[cc.CategoryID] += credits
		}
	}

	return &dto.AuditResponse{
		PlanID:     plan.ID,
		PlanName:   plan.Name,
		Grade:      profile.Grade,
		Categories: buildAuditTree(categories, direct),
	}, nil
}

func recordBetter(a, b model.StudentRecord) bool {
	if a.Score == nil && b.Score == nil {
		return a.ID > b.ID
	}
	if a.Score == nil {
		return false
	}
	if b.Score == nil {
		return true
	}
	if *a.Score != *b.Score {
		return *a.Score > *b.Score
	}
	return a.ID > b.ID
}

func buildAuditTree(categories []model.Category, direct map[int64]float64) []*dto.AuditCategory {
	nodes := make(map[int64]*dto.AuditCategory, len(categories))
	for _, c := range categories {
		nodes[c.ID] = &dto.AuditCategory{
			ID: c.ID, Name: c.Name, RequiredCredits: c.RequiredCredits,
			Children: []*dto.AuditCategory{},
		}
	}
	roots := make([]*dto.AuditCategory, 0)
	for _, c := range categories {
		n := nodes[c.ID]
		if c.ParentID != nil {
			if p, ok := nodes[*c.ParentID]; ok {
				p.Children = append(p.Children, n)
				continue
			}
		}
		roots = append(roots, n)
	}

	var calc func(n *dto.AuditCategory) float64
	calc = func(n *dto.AuditCategory) float64 {
		total := direct[n.ID]
		for _, ch := range n.Children {
			total += calc(ch)
		}
		n.CompletedCredits = total
		gap := n.RequiredCredits - total
		if gap < 0 {
			gap = 0
		}
		n.GapCredits = gap
		return total
	}
	for _, r := range roots {
		calc(r)
	}
	return roots
}

// MyRecommendations 选课推荐（可选 semester 过滤开课；偏好只影响排序）
func (s *StudentService) MyRecommendations(ctx context.Context, userID int64, semester string, pref dto.RecommendationPreference) ([]dto.RecommendationItem, error) {
	if semester != "" {
		if _, err := s.semesterRepo.GetByCode(ctx, semester); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrSemesterNotFound
			}
			return nil, err
		}
	}
	audit, err := s.MyAudit(ctx, userID)
	if err != nil {
		return nil, err
	}

	records, err := s.recordRepo.ListByStudent(ctx, userID)
	if err != nil {
		return nil, err
	}
	passedSet := map[int64]bool{}
	takenSet := map[int64]bool{}
	for _, r := range records {
		switch r.Status {
		case 1:
			passedSet[r.CourseID] = true
		case 0:
			takenSet[r.CourseID] = true
		}
	}

	leaves := make([]*dto.AuditCategory, 0)
	collectGapLeaves(audit.Categories, &leaves)

	out := make([]dto.RecommendationItem, 0)
	seen := map[int64]bool{}
	for _, cat := range leaves {
		courses, err := s.courseRepo.ListByCategory(ctx, cat.ID)
		if err != nil {
			return nil, err
		}
		for _, c := range courses {
			if seen[c.ID] || passedSet[c.ID] || takenSet[c.ID] {
				continue
			}
			ok, err := s.prereqMet(ctx, c.ID, passedSet)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			offerings, err := s.offeringRepo.ListByCourse(ctx, c.ID)
			if err != nil {
				return nil, err
			}
			if len(offerings) == 0 {
				continue
			}
			semesterSet := map[string]bool{}
			offered := false
			for _, o := range offerings {
				if !semesterSet[o.Semester] {
					semesterSet[o.Semester] = true
				}
				if semester != "" && o.Semester == semester {
					offered = true
				}
			}
			if semester != "" && !offered {
				continue
			}
			semesters := make([]string, 0, len(semesterSet))
			for code := range semesterSet {
				semesters = append(semesters, code)
			}
			sort.Strings(semesters)
			seen[c.ID] = true
			item := dto.RecommendationItem{
				CourseID: c.ID, CourseCode: c.Code, CourseName: c.Name, Credits: c.Credits,
				Nature: c.Nature, CategoryID: cat.ID, CategoryName: cat.Name, Semesters: semesters,
				Reason: "补足「" + cat.Name + "」的学分缺口",
			}
			applyPreference(&item, pref)
			out = append(out, item)
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].PreferenceScore != out[j].PreferenceScore {
			return out[i].PreferenceScore > out[j].PreferenceScore
		}
		if out[i].Credits != out[j].Credits {
			return out[i].Credits > out[j].Credits
		}
		return out[i].CourseCode < out[j].CourseCode
	})
	return out, nil
}

// applyPreference 计算偏好分。偏好只影响排序，不影响候选集。
func applyPreference(item *dto.RecommendationItem, pref dto.RecommendationPreference) {
	reasons := make([]string, 0, 4)
	for _, interest := range pref.Interests {
		t := strings.ToLower(strings.TrimSpace(interest))
		if t == "" {
			continue
		}
		name := strings.ToLower(item.CourseName)
		code := strings.ToLower(item.CourseCode)
		category := strings.ToLower(item.CategoryName)
		if strings.Contains(name, t) || strings.Contains(code, t) || strings.Contains(category, t) {
			item.PreferenceScore += 5
			reasons = append(reasons, "命中兴趣："+interest)
			break
		}
	}
	if pref.PreferNature == 1 || pref.PreferNature == 2 {
		if item.Nature == pref.PreferNature {
			item.PreferenceScore += 3
			if pref.PreferNature == 1 {
				reasons = append(reasons, "符合必修偏好")
			} else {
				reasons = append(reasons, "符合选修偏好")
			}
		}
	}
	if pref.PreferEasy {
		item.PreferenceScore += 4 - item.Credits
		reasons = append(reasons, "学分负担较轻")
	}
	if pref.PreferSemester != "" {
		for _, s := range item.Semesters {
			if s == pref.PreferSemester {
				item.PreferenceScore += 2
				reasons = append(reasons, "偏好学期开课")
				break
			}
		}
	}
	if len(reasons) > 0 {
		item.PreferenceReason = strings.Join(reasons, "；")
	}
}

func collectGapLeaves(nodes []*dto.AuditCategory, out *[]*dto.AuditCategory) {
	for _, n := range nodes {
		if len(n.Children) > 0 {
			collectGapLeaves(n.Children, out)
			continue
		}
		if n.GapCredits > 0 {
			*out = append(*out, n)
		}
	}
}

// prereqMet 该课程的所有先修是否都已通过
func (s *StudentService) prereqMet(ctx context.Context, courseID int64, passedSet map[int64]bool) (bool, error) {
	prereqs, err := s.prereqRepo.ListByCourse(ctx, courseID)
	if err != nil {
		return false, err
	}
	for _, p := range prereqs {
		if !passedSet[p.PrereqCourseID] {
			return false, nil
		}
	}
	return true, nil
}

// validateMyRecord 校验学生自己录入的修读记录
func (s *StudentService) validateMyRecord(ctx context.Context, courseID int64, score *float64, semester *string, status int8, credits *float64) (*model.Course, error) {
	c, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCourseNotFound
		}
		return nil, err
	}
	if status != 0 && status != 1 && status != 2 {
		return nil, ErrInvalidRecord
	}
	if score != nil && (*score < 0 || *score > 100) {
		return nil, ErrInvalidRecord
	}
	if credits != nil && *credits <= 0 {
		return nil, ErrInvalidRecord
	}
	if semester != nil && strings.TrimSpace(*semester) != "" {
		if _, err := s.semesterRepo.GetByCode(ctx, *semester); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrSemesterNotFound
			}
			return nil, err
		}
	}
	return c, nil
}

func (s *StudentService) recordItem(ctx context.Context, r *model.StudentRecord) (*dto.RecordItem, error) {
	c, err := s.courseRepo.GetByIDIncludingDeleted(ctx, r.CourseID)
	if err != nil {
		return nil, err
	}
	credits := c.Credits
	if r.Credits != nil {
		credits = *r.Credits
	}
	return &dto.RecordItem{
		ID: r.ID, CourseID: r.CourseID, CourseCode: c.Code, CourseName: c.Name,
		Credits: credits, Score: r.Score, Semester: r.Semester, Status: r.Status,
	}, nil
}

// CreateMyRecord 学生新增自己的修读记录
func (s *StudentService) CreateMyRecord(ctx context.Context, userID int64, req dto.RecordCreateRequest) (*dto.RecordItem, error) {
	if _, err := s.profileRepo.GetByUserID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}
	if _, err := s.validateMyRecord(ctx, req.CourseID, req.Score, req.Semester, req.Status, req.Credits); err != nil {
		return nil, err
	}
	r := &model.StudentRecord{
		StudentID: userID, CourseID: req.CourseID, Score: req.Score,
		Semester: req.Semester, Status: req.Status, Credits: req.Credits,
	}
	if err := s.recordRepo.Create(ctx, r); err != nil {
		return nil, err
	}
	return s.recordItem(ctx, r)
}

// UpdateMyRecord 学生修改自己的修读记录
func (s *StudentService) UpdateMyRecord(ctx context.Context, userID, recordID int64, req dto.RecordUpdateRequest) (*dto.RecordItem, error) {
	r, err := s.recordRepo.GetByID(ctx, recordID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	if r.StudentID != userID {
		return nil, ErrRecordForbidden
	}
	if _, err := s.validateMyRecord(ctx, req.CourseID, req.Score, req.Semester, req.Status, req.Credits); err != nil {
		return nil, err
	}
	r.CourseID = req.CourseID
	r.Score = req.Score
	r.Semester = req.Semester
	r.Status = req.Status
	r.Credits = req.Credits
	if err := s.recordRepo.Update(ctx, r); err != nil {
		return nil, err
	}
	return s.recordItem(ctx, r)
}

// DeleteMyRecord 学生删除自己的修读记录
func (s *StudentService) DeleteMyRecord(ctx context.Context, userID, recordID int64) error {
	r, err := s.recordRepo.GetByID(ctx, recordID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRecordNotFound
		}
		return err
	}
	if r.StudentID != userID {
		return ErrRecordForbidden
	}
	return s.recordRepo.Delete(ctx, recordID)
}
