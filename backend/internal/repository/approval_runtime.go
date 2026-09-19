package repository

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"ltcmate/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrApprovalConflict = errors.New("approval is no longer pending")

// WithApprovalLock 串行化同一审批的人工操作、委托与调度。步骤、终态、业务回写
// 和站内通知共享事务；PostgreSQL 的任意 SQL 失败也会使提交失败。
func (r *Repository) WithApprovalLock(id string, fn func(*Repository, *model.Approval) error) error {
	return r.Transaction(func(tx *Repository) error {
		var ap model.Approval
		if err := tx.db.Clauses(clause.Locking{Strength: "UPDATE"}).First(&ap, "id = ?", id).Error; err != nil {
			return err
		}
		if ap.Status != "pending" {
			return ErrApprovalConflict
		}
		return fn(tx, &ap)
	})
}

// ActivateApprovalSteps 仅对真正进入 pending 的步骤设置激活时间。
// 顺序签换人仍是同一节点，不重置节点 SLA；委托也不延长 SLA。
func (r *Repository) ActivateApprovalSteps(ap *model.Approval, nodeKey string, ids []string, now time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	result := r.db.Model(&model.ApprovalStep{}).Where("approval_id = ? AND id IN ? AND status = 'waiting'", ap.ID, ids).
		Updates(map[string]interface{}{"status": "pending", "activated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != int64(len(ids)) {
		return ErrApprovalConflict
	}
	if ap.ActiveSince == nil || ap.ActiveNodeKey != nodeKey {
		ap.ActiveNodeKey, ap.ActiveSince = nodeKey, &now
		ap.TimeoutStage, ap.TimeoutNotified = "", false
		if !r.UpdateApproval(ap.ID, map[string]interface{}{"active_node_key": nodeKey, "active_since": now, "timeout_stage": "", "timeout_notified": false}) {
			return ErrApprovalConflict
		}
	}
	return r.RefreshApprovalAssignees(ap.ID)
}

// RefreshApprovalAssignees 不再把任签/会签的第一人伪装为唯一待办人。
func (r *Repository) RefreshApprovalAssignees(id string) error {
	var steps []model.ApprovalStep
	if err := r.db.Where("approval_id = ? AND status = 'pending'", id).Order("sort ASC, id ASC").Find(&steps).Error; err != nil {
		return err
	}
	ids, names := []string{}, []string{}
	seen := map[string]bool{}
	for _, s := range steps {
		if s.ApproverID == "" || seen[s.ApproverID] {
			continue
		}
		seen[s.ApproverID] = true
		ids, names = append(ids, s.ApproverID), append(names, s.ApproverName)
	}
	approverID := ""
	if len(ids) == 1 {
		approverID = ids[0]
	}
	name := strings.Join(names, "、")
	if runes := []rune(name); len(runes) > 128 {
		name = string(runes[:110]) + fmt.Sprintf("等%d人", len(names))
	}
	return r.db.Model(&model.Approval{}).Where("id = ? AND status = 'pending'", id).
		Updates(map[string]interface{}{"approver_id": approverID, "approver_name": name}).Error
}

func (r *Repository) SkipOpenApprovalSteps(id string) error {
	return r.db.Model(&model.ApprovalStep{}).Where("approval_id = ? AND status IN ?", id, []string{"pending", "waiting"}).
		Updates(map[string]interface{}{"status": "skipped", "acted_at": time.Now().Format(time.RFC3339)}).Error
}

// InsertDelegatedApprovalStep 在原位置之后插入并移动后继排序，保留原步骤审计。
// 调用方必须持有审批行锁。
func (r *Repository) InsertDelegatedApprovalStep(target model.ApprovalStep, to model.User, comment string) error {
	if !r.ClaimApprovalStep(target.ID, map[string]interface{}{
		"status": "delegated", "action": "delegate", "comment": comment,
		"delegated_to": to.ID, "delegated_to_name": to.Name, "acted_at": time.Now().Format(time.RFC3339),
	}) {
		return ErrApprovalConflict
	}
	if err := r.db.Model(&model.ApprovalStep{}).Where("approval_id = ? AND sort > ?", target.ApprovalID, target.Sort).
		Update("sort", gorm.Expr("sort + 1")).Error; err != nil {
		return err
	}
	step := model.ApprovalStep{ApprovalID: target.ApprovalID, NodeKey: target.NodeKey, NodeName: target.NodeName,
		ApproverID: to.ID, ApproverName: to.Name, Status: "pending", Sort: target.Sort + 1, ActivatedAt: target.ActivatedAt}
	if err := r.CreateApprovalStep(step); err != nil {
		return err
	}
	return r.RefreshApprovalAssignees(target.ApprovalID)
}

// ApprovalResourceRecord 仅允许审批资源表；返回原始持久化字段作为条件变量来源。
func (r *Repository) ApprovalResourceRecord(resourceType, id string) (map[string]interface{}, error) {
	tables := map[string]string{"contract": "contracts", "quotation": "quotations", "bid_project": "bid_projects", "order": "orders", "invoice": "invoices", "opportunity": "opportunities", "project": "projects"}
	table, ok := tables[resourceType]
	if !ok {
		return nil, fmt.Errorf("unsupported approval resource %q", resourceType)
	}
	var record map[string]interface{}
	result := r.db.Table(table).Where("id = ?", id).Take(&record)
	return record, result.Error
}
