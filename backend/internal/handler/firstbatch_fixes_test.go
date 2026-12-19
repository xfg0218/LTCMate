package handler

// 第一批"假数据止血"修复测试（handler 层）：
// #10 通用项目更新接口禁止手工直写 progress_pct（进度由任务完成自动汇总）

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"ltcmate/internal/model"
	"ltcmate/internal/repository"
	"ltcmate/internal/testdb"
)

func TestUpdateProjectRejectsManualProgressWrite(t *testing.T) {
	db := testdb.Open(t, &model.Project{}, &model.ProjectTask{})
	h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
	if err := db.Create(&model.Project{ID: "proj-mp", Name: "手改进度项目", CustomerID: "c1"}).Error; err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/projects/proj-mp", strings.NewReader(`{"name":"改名成功","progress_pct":90,"progressPct":90}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "proj-mp"}}
	h.UpdateProject(c)
	if w.Code != 200 {
		t.Fatalf("UpdateProject.status = %d, want 200, body=%s", w.Code, w.Body.String())
	}
	p, ok := h.repo.GetProject("proj-mp")
	if !ok {
		t.Fatal("项目不存在")
	}
	if p.Name != "改名成功" {
		t.Errorf("name = %q, want 改名成功（普通字段仍应可更新）", p.Name)
	}
	if p.ProgressPct != 0 {
		t.Errorf("progressPct = %d, want 0（手工直写应被忽略，进度由任务汇总）", p.ProgressPct)
	}
}