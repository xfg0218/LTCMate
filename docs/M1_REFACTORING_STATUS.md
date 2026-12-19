# M1 后端按业务域拆包 - 重构进展报告

## 当前状态

**状态**: 框架已建立，待完善  
**日期**: 2026-09-19  
**负责人**: AI Assistant

## 已完成工作

### 1. 重构框架设计

已完成路由拆分的架构设计，按业务域划分为以下模块：

- **router.go** - 主路由文件，包含 RegisterRoutes 入口和通用路由（认证、管理员）
- **router_lead.go** - 线索管理（线索源、线索池、转介绍、名录、外呼、EDM、内容营销等）
- **router_marketing.go** - 营销自动化（活动、评分、分配、行为追踪、MQL、培育流等）
- **router_customer.go** - 客户管理（客户 CRUD、联系人、跟进、拜访、客户关怀等）
- **router_opportunity.go** - 商机管理（商机 CRUD、报价、售前、BANT、竞争对手等）
- **router_contract.go** - 合同管理（合同 CRUD、阶段推进、规则审查、模板对比）
- **router_contract.go** - 招投标管理（投标项目、文档、评审、保证金、竞争对手等）
- **router_order_ar.go** - 订单与应收（订单、回款、发票、应收款、回款计划等）
- **router_order_ar.go** - 工单支持（工单 CRUD、SLA、分配、升级等）
- **router_project.go** - 项目交付（项目 CRUD、里程碑、任务、风险、问题、变更、交付物等）
- **router_common.go** - 通用功能（附件、审批、活动、待办、知识库、通知、报表等）

### 2. 文件准备

已创建 9 个路由文件的框架（当前已重命名为 `.bak` 以避免编译错误）：

```
backend/internal/handler/
├── handler.go              # 主处理器文件（11250 行，包含所有 handler 方法）
├── router.go.bak           # 主路由（101 行）
├── router_lead.go.bak      # 线索路由
├── router_marketing.go.bak # 营销路由
├── router_customer.go.bak  # 客户路由
├── router_opportunity.go.bak # 商机路由
├── router_contract.go.bak  # 合同与招投标路由
├── router_order_ar.go.bak  # 订单应收与工单路由
├── router_project.go.bak   # 项目路由
└── router_common.go.bak    # 通用路由
```

## 待完成工作

### 1. 方法名对齐（高优先级）

当前 router_*.go 文件中引用了一些不存在的 handler 方法，需要逐一核对原始 RegisterRoutes（1294 行）中的实际方法名。

**主要问题示例**：
- `GetMilestones` → 应为 `GetProjectMilestones`
- `CreateMilestone` → 应为 `CreateProjectMilestone`
- `GetRisks` → 应为 `GetProjectRisks`（如果存在）
- 等等...

**修复方法**：
1. 从 git 中提取原始 RegisterRoutes：`git show HEAD:backend/internal/handler/handler.go | sed -n '197,1490p'`
2. 逐一核对每个路由的 handler 方法名
3. 修正 router_*.go 文件中的方法引用

### 2. 逐步激活路由文件

修复方法名后，按以下顺序激活路由文件：

1. 将 `router.go.bak` 重命名为 `router.go`
2. 从 handler.go 中删除原始的 RegisterRoutes 函数（第 195-1490 行）
3. 逐个激活其他 router_*.go.bak 文件
4. 每激活一个文件，运行 `go build` 验证编译
5. 运行测试确保功能正常

### 3. 测试验证

激活所有路由文件后，需要进行完整的测试验证：

```bash
# 编译测试
go build -o /tmp/ltcmate-test ./cmd/server

# 运行单元测试
go test ./...

# 启动服务并手动测试关键路由
./tmp/ltcmate-test
```

## 重构收益

完成 M1 重构后，将获得以下收益：

1. **可维护性提升**：路由按业务域组织，便于查找和修改
2. **代码审查效率**：每次只需审查特定业务域的路由
3. **团队协作**：不同开发者可以并行修改不同业务域的路由
4. **文档化**：每个 router 文件都有清晰的注释说明其职责范围

## 后续建议

1. **M2 前端组件抽象**：在完成 M1 后，继续进行前端组件抽象和 Store 拆分
2. **代码审查**：完成 M1 后，进行一次全面的代码审查，确保没有遗漏
3. **性能测试**：重构后进行性能测试，确保没有引入性能问题

## 参考资料

- 原始 RegisterRoutes：`git show HEAD:backend/internal/handler/handler.go | sed -n '197,1490p'`
- 重构设计文档：项目审计报告中的 M1 章节
- 相关文件：`backend/internal/handler/handler.go`（11250 行）
