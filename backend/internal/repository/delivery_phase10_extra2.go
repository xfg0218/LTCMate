package repository

import (
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ── ProjectSpace ──

func (r *Repository) CreateProjectSpace(ps *model.ProjectSpace) {
	if ps.ID == "" {
		ps.ID = fmt.Sprintf("pspace-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if ps.CreatedAt == "" {
		ps.CreatedAt = now
	}
	if ps.UpdatedAt == "" {
		ps.UpdatedAt = now
	}
	if ps.ProvisionedAt == "" {
		ps.ProvisionedAt = now
	}
	r.db.Create(&ps)
}

func (r *Repository) GetProjectSpaceByProjectID(projectID string) (*model.ProjectSpace, bool) {
	var ps model.ProjectSpace
	if r.db.Where("project_id = ?", projectID).First(&ps).Error != nil {
		return nil, false
	}
	return &ps, true
}

// ── DeliverableTransfer ──

func (r *Repository) GetDeliverableTransfers(projectID string) []model.DeliverableTransfer {
	var items []model.DeliverableTransfer
	r.db.Where("project_id = ?", projectID).Order("created_at DESC").Find(&items)
	return items
}

func (r *Repository) GetDeliverableTransfer(id string) (*model.DeliverableTransfer, bool) {
	var t model.DeliverableTransfer
	if r.db.First(&t, "id = ?", id).Error != nil {
		return nil, false
	}
	return &t, true
}

func (r *Repository) CreateDeliverableTransfer(t *model.DeliverableTransfer) {
	if t.ID == "" {
		t.ID = fmt.Sprintf("dtr-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if t.CreatedAt == "" {
		t.CreatedAt = now
	}
	if t.UpdatedAt == "" {
		t.UpdatedAt = now
	}
	if t.Status == "" {
		t.Status = "draft"
	}
	r.db.Create(&t)
}

func (r *Repository) UpdateDeliverableTransfer(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.DeliverableTransfer{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── DeliverableTransferItem ──

func (r *Repository) GetDeliverableTransferItems(transferID string) []model.DeliverableTransferItem {
	var items []model.DeliverableTransferItem
	r.db.Where("transfer_id = ?", transferID).Order("created_at ASC").Find(&items)
	return items
}

func (r *Repository) CreateDeliverableTransferItem(item *model.DeliverableTransferItem) {
	if item.ID == "" {
		item.ID = fmt.Sprintf("dtri-%d", time.Now().UnixNano())
	}
	now := time.Now().Format(time.RFC3339)
	if item.CreatedAt == "" {
		item.CreatedAt = now
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = now
	}
	if item.CheckStatus == "" {
		item.CheckStatus = "unchecked"
	}
	r.db.Create(&item)
}

func (r *Repository) UpdateDeliverableTransferItem(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format(time.RFC3339)
	return r.db.Model(&model.DeliverableTransferItem{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 关键路径计算（CPM） ──

func (r *Repository) ComputeCriticalPath(projectID string) ([]map[string]interface{}, error) {
	var tasks []model.ProjectTask
	r.db.Where("project_id = ? AND start_date != '' AND due_date != ''", projectID).Find(&tasks)
	if len(tasks) == 0 {
		return nil, nil
	}

	var deps []model.TaskDependency
	r.db.Where("project_id = ?", projectID).Find(&deps)

	taskMap := make(map[string]*model.ProjectTask)
	for i := range tasks {
		tasks[i].StartDate = tasks[i].StartDate[:10]
		tasks[i].DueDate = tasks[i].DueDate[:10]
		taskMap[tasks[i].ID] = &tasks[i]
	}

	// 构建邻接表
	successors := make(map[string][]string)
	predecessors := make(map[string][]string)
	depMap := make(map[string]*model.TaskDependency)
	for i := range deps {
		d := &deps[i]
		depMap[d.PredecessorID+"->"+d.SuccessorID] = d
		if _, ok := taskMap[d.PredecessorID]; ok {
			if _, ok := taskMap[d.SuccessorID]; ok {
				successors[d.PredecessorID] = append(successors[d.PredecessorID], d.SuccessorID)
				predecessors[d.SuccessorID] = append(predecessors[d.SuccessorID], d.PredecessorID)
			}
		}
	}

	// 计算任务工期（天）
	duration := make(map[string]float64)
	for _, t := range tasks {
		start := parseDate(t.StartDate)
		end := parseDate(t.DueDate)
		d := end.Sub(start).Hours() / 24
		if d < 1 {
			d = 1
		}
		duration[t.ID] = d
	}

	// 拓扑排序（Kahn 算法）
	inDegree := make(map[string]int)
	for _, t := range tasks {
		inDegree[t.ID] = len(predecessors[t.ID])
	}
	queue := []string{}
	for _, t := range tasks {
		if inDegree[t.ID] == 0 {
			queue = append(queue, t.ID)
		}
	}
	topoOrder := []string{}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		topoOrder = append(topoOrder, node)
		for _, s := range successors[node] {
			inDegree[s]--
			if inDegree[s] == 0 {
				queue = append(queue, s)
			}
		}
	}

	// 正向遍历：ES/EF
	es := make(map[string]float64)
	ef := make(map[string]float64)
	for _, id := range topoOrder {
		dur := duration[id]
		maxPredEF := 0.0
		for _, p := range predecessors[id] {
			if ef[p] > maxPredEF {
				maxPredEF = ef[p]
			}
		}
		es[id] = maxPredEF
		ef[id] = maxPredEF + dur
	}

	// 项目总工期
	projectDuration := 0.0
	for _, t := range tasks {
		if ef[t.ID] > projectDuration {
			projectDuration = ef[t.ID]
		}
	}

	// 逆向遍历：LS/LF
	ls := make(map[string]float64)
	lf := make(map[string]float64)
	for i := len(topoOrder) - 1; i >= 0; i-- {
		id := topoOrder[i]
		dur := duration[id]
		minSuccLS := projectDuration
		for _, s := range successors[id] {
			if ls[s] < minSuccLS {
				minSuccLS = ls[s]
			}
		}
		lf[id] = minSuccLS
		ls[id] = minSuccLS - dur
	}

	// 计算 slack 并标记关键路径
	slack := make(map[string]float64)
	criticalIDs := make(map[string]bool)
	for _, t := range tasks {
		slack[t.ID] = ls[t.ID] - es[t.ID]
		if slack[t.ID] < 0.5 {
			criticalIDs[t.ID] = true
		}
	}

	// 更新 TaskDependency.IsCritical
	for _, d := range deps {
		isCritical := criticalIDs[d.PredecessorID] && criticalIDs[d.SuccessorID]
		if dk, ok := depMap[d.PredecessorID+"->"+d.SuccessorID]; ok {
			dk.IsCritical = isCritical
			r.db.Model(&model.TaskDependency{}).Where("id = ?", dk.ID).Update("is_critical", isCritical)
		}
	}

	// 构建返回结果
	result := make([]map[string]interface{}, 0, len(tasks))
	for _, t := range tasks {
		result = append(result, map[string]interface{}{
			"id":         t.ID,
			"title":      t.Title,
			"startDate":  t.StartDate,
			"dueDate":    t.DueDate,
			"status":     t.Status,
			"duration":   duration[t.ID],
			"es":         es[t.ID],
			"ef":         ef[t.ID],
			"ls":         ls[t.ID],
			"lf":         lf[t.ID],
			"slack":      slack[t.ID],
			"isCritical": criticalIDs[t.ID],
		})
	}
	return result, nil
}

func parseDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

