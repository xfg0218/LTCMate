// Package msggw 消息网关抽象层（增量6 生态基座）。
// 仿 internal/ai 的 Provider 模式：接口 + 工厂 + 可插拔实现 + 配置驱动。
// 当前内置 log 模拟网关（写送达记录即视为送达），外部真实服务商
// （aliyun_sms/smtp/wecom 等）后置接入时实现 Sender 接口并在工厂注册即可。
package msggw

import (
	"fmt"
	"time"
)

// Message 网关发送请求
type Message struct {
	Channel string // sms/email/wechat
	To      string // 手机号/邮箱/openid
	Subject string // 主题（邮件用）
	Content string
}

// Result 网关发送结果
type Result struct {
	Provider  string
	SentAt    time.Time
	Delivered bool
	Error     error
}

// Sender 消息服务商接口（可插拔）
type Sender interface {
	Name() string
	Send(msg Message) (*Result, error)
}

// NewSender 按 provider 名称构造发送器；未知 provider 回退 log 模拟网关
func NewSender(provider string) Sender {
	switch provider {
	case "log", "":
		return &LogSender{}
	default:
		// 外部服务商（aliyun_sms/smtp/wecom）后置接入点：
		// 在此注册真实实现前，统一降级为模拟网关保证链路可用
		return &LogSender{}
	}
}

// LogSender 模拟网关：不产生真实外部投递，记录即视为送达（默认 provider）
type LogSender struct{}

func (s *LogSender) Name() string { return "log" }

func (s *LogSender) Send(msg Message) (*Result, error) {
	if msg.To == "" {
		return nil, fmt.Errorf("msggw: 接收地址为空")
	}
	if msg.Content == "" {
		return nil, fmt.Errorf("msggw: 消息内容为空")
	}
	return &Result{Provider: "log", SentAt: time.Now(), Delivered: true}, nil
}
