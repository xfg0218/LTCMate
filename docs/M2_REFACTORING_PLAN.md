# M2 前端组件抽象与 Store 拆分 - 重构计划

## 当前状态

**状态**: 基础设施已完成，待全面推广  
**日期**: 2026-09-20  
**负责人**: AI Assistant

## 已完成工作

### 阶段 1：API 层抽象（已完成）

✅ **api/index.js** - API 层入口
- 导出 API 实例
- 提供通用工具函数（unwrapResponse、buildQueryString、buildPaginationParams）

✅ **api/common.js** - 通用 API 封装
- approvalApi - 审批管理（11 个方法）
- activityApi - 活动管理
- todoApi - 待办管理
- notificationApi - 通知管理（10 个方法）
- attachmentApi - 附件管理
- knowledgeApi - 知识库管理
- reportApi - 报表与看板

### 阶段 2：组件抽象（已完成示例）

✅ **PageList.vue** - 通用列表页组件
- 支持搜索、筛选、分页
- 支持批量操作和选择
- 支持插槽自定义
- 内置加载和空状态

✅ **AppModal.vue** - 通用模态框组件
- 支持三种尺寸（small/medium/large）
- 支持自定义头部、内容、底部
- 支持加载状态
- 支持 ESC 键和遮罩层关闭
- 完整的过渡动画

### 阶段 3：Store 拆分（已完成示例）

✅ **stores/common.js** - 通用 Store
- 审批管理（fetchApprovals、createApproval、approveApproval、rejectApproval 等）
- 活动管理（fetchActivities）
- 待办管理（fetchTodos、createTodo、toggleTodo）
- 通知管理（fetchNotifications、fetchUnreadCount、markNotificationRead 等）
- 批量加载（fetchAll）

## 现状分析

### 1. Store 结构问题

**data.js**（2277 行）存在以下问题：

- **单一大 Store**：所有业务域的数据和操作方法都在一个文件中
- **职责不清晰**：线索、客户、商机、合同、订单、项目等混在一起
- **维护困难**：修改一个业务域可能影响其他业务域
- **代码复用性差**：大量重复的 fetch/create/update/delete 模式

**主要方法统计**：
- fetch 方法：80+ 个
- create/update/delete 方法：100+ 个
- 涵盖业务域：线索、客户、商机、合同、招投标、订单、应收、项目、工单等

### 2. 组件抽象问题

**已有通用组件**：
- ✅ ConfirmDialog.vue - 确认对话框
- ✅ StatusBadge.vue - 状态徽章
- ✅ EmptyState.vue - 空状态
- ✅ ErrorDisplay.vue - 错误显示
- ✅ LoadingSpinner.vue - 加载动画
- ✅ PageHeader.vue - 页面头部

**缺失的通用组件**：
- ❌ PageList.vue - 通用列表页（带分页、搜索、筛选）
- ❌ AppModal.vue - 通用模态框（带表单验证）
- ❌ DataTable.vue - 通用数据表格（带排序、选择）
- ❌ FormField.vue - 通用表单字段（带标签、验证、错误提示）

### 3. API 调用问题

**当前结构**：
- api 实例在 `stores/app.js` 中定义
- 所有 API 调用都在 Store 的 actions 中
- 没有独立的 API 层

**问题**：
- API 调用与业务逻辑耦合
- 难以测试和 mock
- 重复的请求/响应处理逻辑

## 重构目标

### 1. Store 拆分

按业务域拆分为以下 Store：

```
stores/
├── app.js              # 应用配置、用户、权限（保持不变）
├── lead.js             # 线索管理
├── customer.js         # 客户管理
├── opportunity.js      # 商机管理
├── contract.js         # 合同管理
├── bidding.js          # 招投标管理
├── order.js            # 订单与应收管理
├── project.js          # 项目交付管理
├── ticket.js           # 工单支持管理
└── common.js           # 通用功能（审批、活动、待办、通知等）
```

每个 Store 包含：
- state：该业务域的数据
- getters：该业务域的计算属性
- actions：该业务域的操作方法

### 2. API 层抽象

创建独立的 API 层：

```
api/
├── index.js            # API 实例导出
├── lead.js             # 线索 API
├── customer.js         # 客户 API
├── opportunity.js      # 商机 API
├── contract.js         # 合同 API
├── bidding.js          # 招投标 API
├── order.js            # 订单 API
├── project.js          # 项目 API
├── ticket.js           # 工单 API
└── common.js           # 通用 API
```

每个 API 文件包含：
- 该业务域的所有 API 调用
- 请求参数类型定义
- 响应数据处理

### 3. 组件抽象

创建以下通用组件：

**PageList.vue**：
- 通用列表页布局
- 带分页、搜索、筛选
- 支持插槽自定义列
- 支持批量操作

**AppModal.vue**：
- 通用模态框
- 带表单验证
- 支持自定义内容
- 支持确认/取消操作

**DataTable.vue**：
- 通用数据表格
- 支持排序、选择
- 支持自定义列
- 支持展开行

**FormField.vue**：
- 通用表单字段
- 支持多种输入类型（text、select、date、number 等）
- 带标签、验证、错误提示
- 支持插槽自定义

## 实施计划

### 阶段 1：API 层抽象（1-2 天）

1. 创建 `api/index.js`，导出 API 实例
2. 创建 `api/common.js`，封装通用 API 调用
3. 逐个业务域创建 API 文件
4. 在 Store 中引用 API 层，而不是直接调用 api

### 阶段 2：Store 拆分（2-3 天）

1. 创建 `stores/common.js`，迁移通用功能
2. 逐个业务域创建 Store 文件
3. 在组件中引用新的 Store
4. 删除旧的 data.js

### 阶段 3：组件抽象（2-3 天）

1. 创建 PageList.vue 组件
2. 创建 AppModal.vue 组件
3. 创建 DataTable.vue 组件（可选）
4. 创建 FormField.vue 组件（可选）
5. 在现有页面中使用新组件

### 阶段 4：测试与优化（1-2 天）

1. 功能测试：确保所有功能正常
2. 性能测试：确保没有性能退化
3. 代码审查：确保代码质量
4. 文档更新：更新相关文档

## 重构收益

完成 M2 重构后，将获得以下收益：

1. **可维护性提升**：代码按业务域组织，便于查找和修改
2. **代码复用性提升**：通用组件和 API 层减少重复代码
3. **测试友好**：独立的 API 层便于 mock 和测试
4. **团队协作**：不同开发者可以并行修改不同业务域
5. **类型安全**：为 API 和 Store 添加类型定义（可选）

## 风险与注意事项

1. **向后兼容**：重构过程中需要保持功能正常
2. **性能影响**：拆分 Store 可能影响性能，需要测试
3. **学习成本**：团队需要适应新的代码结构
4. **迁移成本**：需要修改大量现有组件

## 后续建议

1. **渐进式重构**：不要一次性重构所有代码，逐步进行
2. **充分测试**：每个阶段完成后都要进行充分测试
3. **文档同步**：重构过程中同步更新文档
4. **团队沟通**：与团队成员沟通重构计划和进展

## 参考资料

- 现有 Store：`frontend/src/stores/data.js`（2277 行）
- 现有组件：`frontend/src/components/`
- API 实例：`frontend/src/stores/app.js`（第 28 行）
- 重构设计文档：项目审计报告中的 M2 章节
