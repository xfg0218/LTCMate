package handler

import (
	"ltcmate/internal/model"
	"time"
)

// resolutionEscalationLevel：违约即 L2，此后每满24小时升一级，最高L3。
// SlaBreached 同时用于首响SLA，不能用它判断解决SLA是否已经首次升级。
func resolutionEscalationLevel(current int, overdue time.Duration) int {
	target := 1 + int(overdue/(24*time.Hour))
	return min(2, max(current, target))
}

func leadDecayTarget(cfg model.MAConfig, days int) (level, percent, threshold int) {
	l2Days, l2Pct := cfg.DecayL2Days, cfg.DecayL2Percent
	l3Days, l3Pct := cfg.DecayL3Days, cfg.DecayL3Percent
	if l2Days <= 0 || l2Pct <= 0 {
		l2Days, l2Pct = 60, 30
	}
	if l3Days <= 0 || l3Pct <= 0 {
		l3Days, l3Pct = 90, 40
	}
	switch {
	case days >= l3Days:
		return 3, min(100, l3Pct), l3Days
	case days >= l2Days:
		return 2, min(100, l2Pct), l2Days
	case cfg.DecayDays > 0 && days >= cfg.DecayDays:
		return 1, min(100, cfg.DecayPercent), cfg.DecayDays
	default:
		return 0, 0, 0
	}
}

// renewalDaysLeft 按本地日历日期计算，避免当天负零、90天边界截断和DST误差。
func renewalDaysLeft(endDate string, now time.Time) (int, error) {
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return 0, err
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return int(end.Sub(today) / (24 * time.Hour)), nil
}
