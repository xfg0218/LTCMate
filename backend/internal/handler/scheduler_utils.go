package handler

import (
	"log"
	"sync"
	"time"
)

// schedulerManager 管理所有调度器的生命周期
type schedulerManager struct {
	mu       sync.Mutex
	tickers  []*time.Ticker
	stopCh   chan struct{}
	stopped  bool
}

var globalSchedulerManager = &schedulerManager{
	stopCh: make(chan struct{}),
}

// registerTicker 注册 ticker 以便优雅退出时统一停止
func (m *schedulerManager) registerTicker(t *time.Ticker) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.stopped {
		m.tickers = append(m.tickers, t)
	}
}

// StopAll 停止所有调度器（优雅退出时调用）
func (m *schedulerManager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped {
		return
	}
	m.stopped = true
	close(m.stopCh)
	for _, t := range m.tickers {
		t.Stop()
	}
	log.Printf("[Scheduler] Stopped %d tickers", len(m.tickers))
}

// StopCh 返回停止信号通道
func (m *schedulerManager) StopCh() <-chan struct{} {
	return m.stopCh
}

// StopAllSchedulers 停止所有调度器（main.go 优雅退出时调用）
func StopAllSchedulers() {
	globalSchedulerManager.StopAll()
}

// safeRun 包装调度任务，捕获 panic 避免击穿进程
func safeRun(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Scheduler] %s panic recovered: %v", name, r)
		}
	}()
	fn()
}

// runSchedulerWithRecovery 启动带 panic 恢复的调度器
func runSchedulerWithRecovery(name string, initialDelay time.Duration, interval time.Duration, job func()) {
	go func() {
		// 初始延迟
		select {
		case <-time.After(initialDelay):
		case <-globalSchedulerManager.StopCh():
			return
		}
		// 首次执行
		safeRun(name, job)
		// 创建 ticker 并注册
		ticker := time.NewTicker(interval)
		globalSchedulerManager.registerTicker(ticker)
		// 循环执行
		for {
			select {
			case <-ticker.C:
				safeRun(name, job)
			case <-globalSchedulerManager.StopCh():
				return
			}
		}
	}()
}
