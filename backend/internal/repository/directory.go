package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 名录管理（#9 行业协会/政府资源、#14 行业报告名录）
// ═══════════════════════════════════════════

func (r *Repository) CreateDirectory(d *model.ResourceDirectory) error {
	if d.ID == "" {
		d.ID = fmt.Sprintf("dir-%d", time.Now().UnixNano())
	}
	now := time.Now().Format("2006-01-02 15:04")
	if d.CreatedAt == "" {
		d.CreatedAt = now
	}
	d.UpdatedAt = now
	return r.db.Create(d).Error
}

func (r *Repository) GetDirectories(category string) []model.ResourceDirectory {
	var out []model.ResourceDirectory
	q := r.db.Model(&model.ResourceDirectory{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) GetDirectory(id string) *model.ResourceDirectory {
	var d model.ResourceDirectory
	if err := r.db.Where("id = ?", id).First(&d).Error; err != nil {
		return nil
	}
	return &d
}

func (r *Repository) GetDirectoryEntry(id string) *model.DirectoryEntry {
	var e model.DirectoryEntry
	if err := r.db.Where("id = ?", id).First(&e).Error; err != nil {
		return nil
	}
	return &e
}

// CountDirectoryEntries 名录条目总数与已转线索数
func (r *Repository) CountDirectoryEntries(dirID string, total, converted *int64) {
	r.db.Model(&model.DirectoryEntry{}).Where("directory_id = ?", dirID).Count(total)
	r.db.Model(&model.DirectoryEntry{}).Where("directory_id = ? AND converted_lead_id <> ''", dirID).Count(converted)
}

func (r *Repository) UpdateDirectory(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.ResourceDirectory{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteDirectory(id string) bool {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("directory_id = ?", id).Delete(&model.DirectoryEntry{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.ResourceDirectory{}, "id = ?", id).Error
	}) == nil
}

func (r *Repository) CreateDirectoryEntry(e *model.DirectoryEntry) error {
	if e.ID == "" {
		e.ID = fmt.Sprintf("dire-%d", time.Now().UnixNano())
	}
	now := time.Now().Format("2006-01-02 15:04")
	if e.CreatedAt == "" {
		e.CreatedAt = now
	}
	e.UpdatedAt = now
	return r.db.Create(e).Error
}

func (r *Repository) GetDirectoryEntries(directoryID string) []model.DirectoryEntry {
	var out []model.DirectoryEntry
	q := r.db.Model(&model.DirectoryEntry{})
	if directoryID != "" {
		q = q.Where("directory_id = ?", directoryID)
	}
	q.Order("created_at DESC").Find(&out)
	return out
}

func (r *Repository) UpdateDirectoryEntry(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.DirectoryEntry{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteDirectoryEntry(id string) bool {
	return r.db.Delete(&model.DirectoryEntry{}, "id = ?", id).RowsAffected > 0
}
