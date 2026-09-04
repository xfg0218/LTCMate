package repository

import (
	"encoding/json"
	"fmt"
	"time"

	"ltcmate/internal/model"
)

// ═══════════════════════════════════════════
// 阶段五仓储补强：调研问卷（#125）/ 电子签署记录（#129）
// ═══════════════════════════════════════════

// ── 调研问卷（#125） ──

func (r *Repository) CreateSurvey(s *model.Survey) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("sur-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format("2006-01-02")
	}
	s.QuestionsJSON = marshalToString(s.Questions)
	s.ChannelsJSON = marshalToString(s.Channels)
	return r.db.Create(s).Error
}

func (r *Repository) GetSurveys(oppID string) []model.Survey {
	var list []model.Survey
	q := r.db.Order("created_at DESC")
	if oppID != "" {
		q = q.Where("opportunity_id = ?", oppID)
	}
	q.Find(&list)
	for i := range list {
		unpackSurvey(&list[i])
	}
	return list
}

func (r *Repository) GetSurvey(id string) *model.Survey {
	var s model.Survey
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	unpackSurvey(&s)
	return &s
}

func unpackSurvey(s *model.Survey) {
	json.Unmarshal([]byte(s.QuestionsJSON), &s.Questions)
	json.Unmarshal([]byte(s.ChannelsJSON), &s.Channels)
	if s.Questions == nil {
		s.Questions = []model.SurveyQuestion{}
	}
	if s.Channels == nil {
		s.Channels = []string{}
	}
}

func (r *Repository) UpdateSurvey(id string, updates map[string]interface{}) bool {
	for _, key := range []string{"questions", "channels"} {
		if raw, ok := updates[key]; ok {
			updates[key] = marshalToString(raw)
		}
	}
	updates["updated_at"] = time.Now().Format("2006-01-02")
	return r.db.Model(&model.Survey{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

func (r *Repository) DeleteSurvey(id string) bool {
	r.db.Where("survey_id = ?", id).Delete(&model.SurveyResponse{})
	return r.db.Where("id = ?", id).Delete(&model.Survey{}).RowsAffected > 0
}

func (r *Repository) CreateSurveyResponse(resp *model.SurveyResponse) error {
	if resp.ID == "" {
		resp.ID = fmt.Sprintf("sur-resp-%d", time.Now().UnixNano())
	}
	if resp.SubmittedAt == "" {
		resp.SubmittedAt = time.Now().Format("2006-01-02 15:04")
	}
	resp.AnswersJSON = marshalToString(resp.Answers)
	return r.db.Create(resp).Error
}

func (r *Repository) GetSurveyResponses(surveyID string) []model.SurveyResponse {
	var list []model.SurveyResponse
	r.db.Where("survey_id = ?", surveyID).Order("submitted_at DESC").Find(&list)
	for i := range list {
		json.Unmarshal([]byte(list[i].AnswersJSON), &list[i].Answers)
		if list[i].Answers == nil {
			list[i].Answers = map[string]string{}
		}
	}
	return list
}

// ── 电子签署记录（#129） ──

func (r *Repository) CreateSignRecord(s *model.SignRecord) error {
	if s.ID == "" {
		s.ID = fmt.Sprintf("sign-%d", time.Now().UnixNano())
	}
	if s.CreatedAt == "" {
		s.CreatedAt = time.Now().Format("2006-01-02 15:04")
	}
	return r.db.Create(s).Error
}

func (r *Repository) GetSignRecords(resourceType, resourceID string) []model.SignRecord {
	var list []model.SignRecord
	q := r.db.Order("created_at DESC")
	if resourceType != "" {
		q = q.Where("resource_type = ?", resourceType)
	}
	if resourceID != "" {
		q = q.Where("resource_id = ?", resourceID)
	}
	q.Find(&list)
	return list
}

func (r *Repository) GetSignRecord(id string) *model.SignRecord {
	var s model.SignRecord
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil
	}
	return &s
}

func (r *Repository) UpdateSignRecord(id string, updates map[string]interface{}) bool {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04")
	return r.db.Model(&model.SignRecord{}).Where("id = ?", id).Updates(updates).RowsAffected > 0
}

// ── 单条查询补位（环境部署 / 录音转写用） ──

func (r *Repository) GetDemo(id string) *model.Demo {
	var d model.Demo
	if err := r.db.Where("id = ?", id).First(&d).Error; err != nil {
		return nil
	}
	json.Unmarshal([]byte(d.ParticipantsJSON), &d.Participants)
	json.Unmarshal([]byte(d.FeedbacksJSON), &d.Feedbacks)
	return &d
}

func (r *Repository) GetPresalesResearchRecord(id string) *model.PresalesResearchRecord {
	var rec model.PresalesResearchRecord
	if err := r.db.Where("id = ?", id).First(&rec).Error; err != nil {
		return nil
	}
	return &rec
}
