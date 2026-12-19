# 后端按业务域拆包重构指南

## 当前问题

- handler.go 12597 行，包含所有业务逻辑
- repository.go 9863 行，数据访问层过于庞大
- RegisterRoutes 单函数 1290 行注册 1029 条路由
- 44 个 handler 文件以 stage3~7/phase9~12 命名而非业务域

## 目标结构

```
backend/internal/handler/
├── customer_handler.go      # 客户域（GetCustomers, CreateCustomer, UpdateCustomer, ...）
├── lead_handler.go          # 线索域（GetLeads, CreateLead, ClaimLead, ...）
├── opportunity_handler.go   # 商机域（GetOpportunities, CreateOpportunity, ...）
├── contract_handler.go      # 合同域（GetContracts, CreateContract, ...）
├── order_handler.go         # 订单域（GetOrders, CreateOrder, ...）
├── approval_handler.go      # 审批域（StartApproval, ActOnApproval, ...）
├── ticket_handler.go        # 工单域（GetTickets, CreateTicket, ...）
├── marketing_handler.go     # 营销域（EDM, 活动, 线索培育, ...）
├── report_handler.go        # 报表域（Dashboard, 统计, ...）
└── router.go                # 路由注册（按域拆分 RegisterXxxRoutes）
```

## 重构步骤

### Phase 1：提取路由注册（低风险）

1. 创建 `router.go`，定义路由注册接口：
```go
func RegisterCustomerRoutes(api *gin.RouterGroup, h *Handler) {
    api.GET("/customers", h.GetCustomers)
    api.POST("/customers", h.CreateCustomer)
    // ...
}

func RegisterLeadRoutes(api *gin.RouterGroup, h *Handler) {
    // ...
}
```

2. 在 main.go 中调用：
```go
RegisterCustomerRoutes(api, handler)
RegisterLeadRoutes(api, handler)
// ...
```

### Phase 2：按域拆分 Handler（中风险）

1. 创建 `customer_handler.go`：
```go
package handler

// GetCustomers 客户列表
func (h *Handler) GetCustomers(c *gin.Context) {
    // 从 handler.go 移动过来
}

// CreateCustomer 创建客户
func (h *Handler) CreateCustomer(c *gin.Context) {
    // 从 handler.go 移动过来
}
```

2. 从 handler.go 中删除已移动的函数
3. 确保编译通过
4. 运行测试验证

### Phase 3：提取 Repository 方法（低风险）

1. 创建 `customer_repository.go`：
```go
package repository

func (r *Repository) GetCustomers(s Scope) []model.Customer {
    // 从 repository.go 移动过来
}
```

2. 从 repository.go 中删除已移动的方法
3. 确保编译通过

## 重构原则

1. **增量冻结**：新代码先落位新结构，禁止旧文件继续膨胀
2. **小步快跑**：每次只移动一个域的代码，确保测试通过
3. **保持兼容**：不改变 API 签名，只改文件组织
4. **测试覆盖**：每次移动后运行全量测试

## 优先级

1. **高优先级**（业务核心）：
   - customer_handler.go
   - opportunity_handler.go
   - contract_handler.go
   - order_handler.go

2. **中优先级**（支撑功能）：
   - lead_handler.go
   - approval_handler.go
   - ticket_handler.go

3. **低优先级**（辅助功能）：
   - marketing_handler.go
   - report_handler.go

## 注意事项

1. **不要一次性重构**：分多个 PR，每个 PR 一个域
2. **保持 git 历史**：使用 `git mv` 而非删除+重建
3. **代码审查**：每次重构都需要团队审查
4. **回滚计划**：保留回滚能力，每次重构后观察一周

## 示范：提取 Customer Handler

以下是一个示范，展示如何从 handler.go 提取 customer 相关代码：

### 1. 创建 customer_handler.go

```go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "ltcmate/internal/response"
)

// GetCustomers 客户列表
func (h *Handler) GetCustomers(c *gin.Context) {
    scope := getScope(c)
    customers := h.repo.GetCustomers(scope)
    if customers == nil {
        customers = []model.Customer{}
    }
    response.OK(c, customers)
}

// CreateCustomer 创建客户
func (h *Handler) CreateCustomer(c *gin.Context) {
    var cust model.Customer
    if err := c.ShouldBindJSON(&cust); err != nil {
        response.Fail(c, http.StatusBadRequest, "参数错误")
        return
    }
    // ... 业务逻辑
}

// UpdateCustomer 更新客户
func (h *Handler) UpdateCustomer(c *gin.Context) {
    // ...
}

// DeleteCustomer 删除客户
func (h *Handler) DeleteCustomer(c *gin.Context) {
    // ...
}
```

### 2. 在 router.go 中注册

```go
func RegisterCustomerRoutes(api *gin.RouterGroup, h *Handler) {
    api.GET("/customers", h.GetCustomers)
    api.POST("/customers", h.CreateCustomer)
    api.PUT("/customers/:id", h.UpdateCustomer)
    api.DELETE("/customers/:id", h.DeleteCustomer)
}
```

### 3. 从 handler.go 中删除对应函数

### 4. 运行测试验证

```bash
cd backend && go test ./... -v
```

## 预期收益

1. **可维护性提升**：每个文件 < 2000 行，易于理解和修改
2. **团队协作改善**：不同开发者可以专注不同域，减少冲突
3. **代码审查效率**：小文件更容易审查
4. **测试覆盖提升**：清晰的边界更容易编写单元测试
5. **新人上手加速**：按业务域组织，符合心智模型
