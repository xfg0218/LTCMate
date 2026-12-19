package handler

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/testdb"
)

// 5 分钟周更新四问表（价值评估缺口 #3）：GET 本周草稿/已有报告，PUT 幂等 upsert 四问答案。

func weeklyUpdateFixture(t *testing.T) (*Handler, *gorm.DB) {
	t.Helper()
	db := testdb.Open(t, &model.User{}, &model.UserRole{}, &model.Role{},
		&model.Project{}, &model.ProjectTask{}, &model.ProjectMilestone{},
		&model.ProjectRisk{}, &model.ProjectIssue{}, &model.ProjectDeliverable{},
		&model.ProjectChange{}, &model.WeeklyReport{})
	gin.SetMode(gin.TestMode)
	user := &model.User{ID: "pm-weekly", Username: "pm-weekly", Name: "项目经理", Status: 1}
	if err := db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Project{ID: "proj-weekly", Name: "周更新项目"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ProjectTask{ID: "task-weekly", ProjectID: "proj-weekly", Title: "完成验收文档", Status: "completed", CompletedAt: time.Now().Format(time.RFC3339)}).Error; err != nil {
		t.Fatal(err)
	}
	InvalidatePermCache(user.ID)
	t.Cleanup(func() { InvalidatePermCache(user.ID) })
	return &Handler{repo: (&repository.Repository{}).WithTx(db)}, db
}

func currentWeeklyPeriod() string {
	year, week := time.Now().ISOWeek()
	return fmt.Sprintf("%d-W%02d", year, week)
}

func weeklyUpdateRequest(t *testing.T, h *Handler, userID, method, body string, fn func(*gin.Context)) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, "/projects/proj-weekly/weekly-update", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "proj-weekly"}}
	u := h.repo.GetUserByID(userID)
	if u == nil {
		t.Fatal("GetUserByID(pm-weekly) = nil, want user")
	}
	c.Set("user", u)
	fn(c)
	return w
}

func TestGetWeeklyUpdateReturnsDraftWithoutPersisting(t *testing.T) {
	h, db := weeklyUpdateFixture(t)
	w := weeklyUpdateRequest(t, h, "pm-weekly", "GET", "", h.GetWeeklyUpdate)
	if w.Code != 200 {
		t.Fatalf("GetWeeklyUpdate(empty).status = %d, want 200", w.Code)
	}
	var resp struct {
		Code int `json:"code"`
		Data struct {
			IsDraft bool                 `json:"isDraft"`
			Report  model.WeeklyReport   `json:"report"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("GetWeeklyUpdate body decode = %v, want valid json: %s", err, w.Body.String())
	}
	if !resp.Data.IsDraft {
		t.Errorf("GetWeeklyUpdate(empty).isDraft = false, want true")
	}
	if got := resp.Data.Report.ReportPeriod; got != currentWeeklyPeriod() {
		t.Errorf("GetWeeklyReport(empty).reportPeriod = %q, want %q", got, currentWeeklyPeriod())
	}
	var count int64
	db.Model(&model.WeeklyReport{}).Count(&count)
	if count != 0 {
		t.Errorf("GetWeeklyUpdate(empty) persisted %d reports, want 0 (只读草稿)", count)
	}
}

func TestSaveWeeklyUpdateUpsertsIdempotently(t *testing.T) {
	h, db := weeklyUpdateFixture(t)
	body := `{"planForNextWeek":"下周完成联调","riskOverview":"接口文档缺失","coordinationNeeded":"需要架构师参加评审"}`
	w := weeklyUpdateRequest(t, h, "pm-weekly", "PUT", body, h.SaveWeeklyUpdate)
	if w.Code != 200 {
		t.Fatalf("SaveWeeklyUpdate(create).status = %d, want 200, body=%s", w.Code, w.Body.String())
	}
	var first model.WeeklyReport
	var count int64
	db.Model(&model.WeeklyReport{}).Count(&count)
	if count != 1 {
		t.Fatalf("SaveWeeklyUpdate(create).rows = %d, want 1", count)
	}
	if err := db.First(&first).Error; err != nil {
		t.Fatal(err)
	}
	if first.ReportPeriod != currentWeeklyPeriod() || first.ProjectID != "proj-weekly" {
		t.Errorf("SaveWeeklyUpdate(create).key = (%q,%q), want (%q,proj-weekly)", first.ProjectID, first.ReportPeriod, currentWeeklyPeriod())
	}
	if first.PlanForNextWeek != "下周完成联调" || first.RiskOverview != "接口文档缺失" || first.CoordinationNeeded != "需要架构师参加评审" {
		t.Errorf("SaveWeeklyUpdate(create).answers = (%q,%q,%q), want 四问答案落库", first.PlanForNextWeek, first.RiskOverview, first.CoordinationNeeded)
	}
	if first.TasksCompleted != 1 {
		t.Errorf("SaveWeeklyUpdate(create).tasksCompleted = %d, want 1 (自动汇总本周完成)", first.TasksCompleted)
	}

	// 第二次保存：更新同一条记录，不新增
	w2 := weeklyUpdateRequest(t, h, "pm-weekly", "PUT", `{"planForNextWeek":"下周完成联调与压测"}`, h.SaveWeeklyUpdate)
	if w2.Code != 200 {
		t.Fatalf("SaveWeeklyUpdate(update).status = %d, want 200", w2.Code)
	}
	db.Model(&model.WeeklyReport{}).Count(&count)
	if count != 1 {
		t.Errorf("SaveWeeklyUpdate(update).rows = %d, want 1 (按 project+period 幂等)", count)
	}
	got, ok := h.repo.GetWeeklyReportByPeriod("proj-weekly", currentWeeklyPeriod())
	if !ok {
		t.Fatal("GetWeeklyReportByPeriod(after update) = false, want found")
	}
	if got.ID != first.ID {
		t.Errorf("SaveWeeklyUpdate(update).id = %q, want %q (same row)", got.ID, first.ID)
	}
	if got.PlanForNextWeek != "下周完成联调与压测" {
		t.Errorf("SaveWeeklyUpdate(update).planForNextWeek = %q, want 下周完成联调与压测", got.PlanForNextWeek)
	}
	if got.RiskOverview != "接口文档缺失" {
		t.Errorf("SaveWeeklyUpdate(partial).riskOverview = %q, want 保留原值（nil 字段不覆盖）", got.RiskOverview)
	}
}

func TestSaveWeeklyUpdateSubmitFlipsStatus(t *testing.T) {
	h, _ := weeklyUpdateFixture(t)
	body := `{"planForNextWeek":"下周联调","riskOverview":"无新增风险","coordinationNeeded":"无","submit":true}`
	w := weeklyUpdateRequest(t, h, "pm-weekly", "PUT", body, h.SaveWeeklyUpdate)
	if w.Code != 200 {
		t.Fatalf("SaveWeeklyUpdate(submit).status = %d, want 200, body=%s", w.Code, w.Body.String())
	}
	got, ok := h.repo.GetWeeklyReportByPeriod("proj-weekly", currentWeeklyPeriod())
	if !ok {
		t.Fatal("GetWeeklyReportByPeriod(after submit) = false, want found")
	}
	if got.Status != "submitted" {
		t.Errorf("SaveWeeklyUpdate(submit).status = %q, want submitted", got.Status)
	}
	if got.SubmittedBy != "pm-weekly" || got.SubmittedAt == "" {
		t.Errorf("SaveWeeklyUpdate(submit).submittedBy/At = (%q,%q), want pm-weekly + 时间戳", got.SubmittedBy, got.SubmittedAt)
	}

	// 已提交后再 GET：返回持久化报告而非草稿
	w2 := weeklyUpdateRequest(t, h, "pm-weekly", "GET", "", h.GetWeeklyUpdate)
	var resp struct {
		Data struct {
			IsDraft bool `json:"isDraft"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("GetWeeklyUpdate(existing) decode = %v", err)
	}
	if resp.Data.IsDraft {
		t.Errorf("GetWeeklyUpdate(existing).isDraft = true, want false")
	}
}
