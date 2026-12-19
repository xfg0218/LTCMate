import { createRouter, createWebHistory } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import i18n from '@/i18n'

const MainLayout = () => import('@/layouts/MainLayout.vue')

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/LoginView.vue'),
    meta: { public: true }
  },
  {
    path: '/force-password',
    name: 'ForcePassword',
    component: () => import('@/views/auth/ForcePasswordView.vue'),
    meta: { forceChange: true }
  },
  {
    path: '/',
    component: MainLayout,
    redirect: '/workbench',
    children: [
      {
        path: 'workbench',
        name: 'Workbench',
        component: () => import('@/views/workbench/WorkbenchView.vue'),
        meta: { title: 'nav.workbench', perm: 'workbench:view' }
      },
      {
        path: 'my-work',
        name: 'MyWork',
        component: () => import('@/views/workbench/MyWorkView.vue'),
        meta: { title: 'nav.myWork', perm: 'workbench:view' }
      },
      {
        path: 'leads',
        name: 'LeadList',
        component: () => import('@/views/leads/LeadListView.vue'),
        meta: { title: 'nav.leads', perm: 'lead:view' }
      },
      {
        path: 'leads/:id',
        name: 'LeadDetail',
        component: () => import('@/views/leads/LeadDetailView.vue'),
        meta: { title: 'lead.title', perm: 'lead:view', hidden: true }
      },
      {
        path: 'campaigns',
        name: 'CampaignList',
        component: () => import('@/views/marketing/CampaignListView.vue'),
        meta: { title: 'nav.campaigns', perm: 'lead:view' }
      },
      {
        path: 'nurture',
        name: 'Nurture',
        component: () => import('@/views/marketing/NurtureView.vue'),
        meta: { title: 'nav.nurture', perm: 'lead:view' }
      },
      {
        path: 'directories',
        name: 'DirectoryList',
        component: () => import('@/views/directory/DirectoryListView.vue'),
        meta: { title: 'directory.title', perm: 'lead:view' }
      },
      {
        path: 'outbound',
        name: 'Outbound',
        component: () => import('@/views/marketing/OutboundView.vue'),
        meta: { title: 'outbound.title', perm: 'lead:view' }
      },
      {
        path: 'edm',
        name: 'Edm',
        component: () => import('@/views/marketing/EdmView.vue'),
        meta: { title: 'edm.title', perm: 'lead:view' }
      },
      {
        path: 'content-marketing',
        name: 'ContentMarketing',
        component: () => import('@/views/marketing/ContentMarketingView.vue'),
        meta: { title: 'contentMarketing.title', perm: 'lead:view' }
      },
      {
        path: 'competitors',
        name: 'CompetitorCustomers',
        component: () => import('@/views/marketing/CompetitorView.vue'),
        meta: { title: 'competitor.title', perm: 'lead:view' }
      },
      {
        path: 'channel-ledger',
        name: 'ChannelLedger',
        component: () => import('@/views/marketing/ChannelLedgerView.vue'),
        meta: { title: 'channelLedger.title', perm: 'lead:view' }
      },
      {
        path: 'bid-monitor',
        name: 'BidMonitor',
        component: () => import('@/views/marketing/BidMonitorView.vue'),
        meta: { title: 'bidMonitor.title', perm: 'lead:view' }
      },
      {
        path: 'message-center',
        name: 'MessageCenter',
        component: () => import('@/views/message-center/MessageCenterView.vue'),
        meta: { title: 'messageCenter.title', perm: 'lead:view' }
      },
      {
        path: 'customers',
        name: 'CustomerList',
        component: () => import('@/views/customers/CustomerListView.vue'),
        meta: { title: 'nav.customers', perm: 'customer:view' }
      },
      {
        path: 'customers/:id',
        name: 'CustomerDetail',
        component: () => import('@/views/customers/CustomerDetailView.vue'),
        meta: { title: 'customer.title', perm: 'customer:view', hidden: true }
      },
      {
        path: 'customers/:id/portrait',
        name: 'CustomerPortrait',
        component: () => import('@/views/customers/CustomerPortraitView.vue'),
        meta: { title: 'customer.portrait', perm: 'customer:view', hidden: true }
      },
      {
        path: 'automation-rules',
        name: 'AutomationRules',
        component: () => import('@/views/customers/AutomationRulesView.vue'),
        meta: { title: 'automation.title', perm: 'customer:view' }
      },
      {
        path: 'customer-ops',
        name: 'CustomerOps',
        component: () => import('@/views/customers/CustomerOpsView.vue'),
        meta: { title: 'customerOps.title', perm: 'customer:view', hidden: true }
      },
      {
        path: 'opportunities',
        name: 'OpportunityBoard',
        component: () => import('@/views/opportunities/OpportunityBoardView.vue'),
        meta: { title: 'nav.opportunities', perm: 'opportunity:view' }
      },
      {
        path: 'opportunities/:id',
        name: 'OpportunityDetail',
        component: () => import('@/views/opportunities/OpportunityDetailView.vue'),
        meta: { title: 'opportunity.title', perm: 'opportunity:view', hidden: true }
      },
      {
        path: 'opportunity-reviews',
        name: 'OpportunityReview',
        component: () => import('@/views/opportunities/OpportunityReviewView.vue'),
        meta: { title: 'oppReview.title', perm: 'opportunity:view' }
      },
      {
        path: 'quotations',
        name: 'QuotationList',
        component: () => import('@/views/quotations/QuotationListView.vue'),
        meta: { title: 'quotation.title', perm: 'opportunity:view' }
      },
      {
        path: 'quotations/:id',
        name: 'QuotationDetail',
        component: () => import('@/views/quotations/QuotationDetailView.vue'),
        meta: { title: 'quotation.title', perm: 'opportunity:view', hidden: true }
      },
      {
        path: 'presales',
        name: 'Presales',
        component: () => import('@/views/presales/PresalesView.vue'),
        meta: { title: 'presales.title', perm: 'opportunity:view' }
      },
      {
        path: 'approvals',
        name: 'ApprovalList',
        component: () => import('@/views/approvals/ApprovalListView.vue'),
        meta: { title: 'approval.title', perm: 'workbench:view' }
      },
      {
        path: 'contracts',
        name: 'ContractList',
        component: () => import('@/views/contracts/ContractListView.vue'),
        meta: { title: 'nav.contracts', perm: 'contract:view' }
      },
      {
        path: 'contracts/:id',
        name: 'ContractDetail',
        component: () => import('@/views/contracts/ContractDetailView.vue'),
        meta: { title: 'contract.title', perm: 'contract:view', hidden: true }
      },
      {
        path: 'contract-templates',
        name: 'ContractTemplateList',
        component: () => import('@/views/contracts/ContractTemplateListView.vue'),
        meta: { title: 'contractTemplate.title', perm: 'contract:view' }
      },
      {
        path: 'bids',
        name: 'BidList',
        component: () => import('@/views/bids/BidListView.vue'),
        meta: { title: 'nav.bids', perm: 'bidding:view' }
      },
      {
        path: 'bids/:id',
        name: 'BidDetail',
        component: () => import('@/views/bids/BidDetailView.vue'),
        meta: { title: 'bid.title', perm: 'bidding:view', hidden: true }
      },
      {
        path: 'qualifications',
        name: 'QualificationList',
        component: () => import('@/views/bids/QualificationListView.vue'),
        meta: { title: 'qualification.title', perm: 'bidding:view' }
      },
      {
        path: 'performance-records',
        name: 'PerformanceRecordList',
        component: () => import('@/views/bids/PerformanceListView.vue'),
        meta: { title: 'performance.title', perm: 'bidding:view' }
      },
      {
        path: 'personnel-profiles',
        name: 'PersonnelProfileList',
        component: () => import('@/views/bids/PersonnelListView.vue'),
        meta: { title: 'personnel.title', perm: 'bidding:view' }
      },
      {
        path: 'projects',
        name: 'ProjectList',
        component: () => import('@/views/projects/ProjectListView.vue'),
        meta: { title: 'nav.projects', perm: 'project:view' }
      },
      {
        path: 'projects/portfolio',
        name: 'PortfolioDashboard',
        component: () => import('@/views/projects/PortfolioDashboardView.vue'),
        meta: { title: 'portfolio.title', perm: 'project:view' }
      },
      {
        path: 'projects/kanban',
        name: 'PortfolioKanban',
        component: () => import('@/views/projects/PortfolioKanbanView.vue'),
        meta: { title: 'nav.portfolioKanban', perm: 'project:view' }
      },
      {
        path: 'projects/:id',
        name: 'ProjectDetail',
        component: () => import('@/views/projects/ProjectDetailView.vue'),
        meta: { title: 'project.title', perm: 'project:view', hidden: true }
      },
      {
        path: 'projects/:id/cockpit',
        name: 'ProjectCockpit',
        component: () => import('@/views/projects/ProjectCockpitView.vue'),
        meta: { title: 'nav.projectCockpit', perm: 'project:view', hidden: true }
      },
      {
        path: 'orders',
        name: 'OrderList',
        component: () => import('@/views/orders/OrderListView.vue'),
        meta: { title: 'nav.orders', perm: 'contract:view' }
      },
      {
        path: 'orders/board',
        name: 'OrderBoard',
        component: () => import('@/views/orders/OrderBoardView.vue'),
        meta: { title: 'orderBoard.title', perm: 'contract:view' }
      },
      {
        path: 'orders/:id',
        name: 'OrderDetail',
        component: () => import('@/views/orders/OrderDetailView.vue'),
        meta: { title: 'order.title', perm: 'contract:view', hidden: true }
      },
      {
        path: 'ar-analysis',
        name: 'ArAnalysis',
        component: () => import('@/views/orders/ArAnalysisView.vue'),
        meta: { title: 'arAnalysis.title', perm: 'contract:view' }
      },
      {
        path: 'tickets',
        name: 'TicketList',
        component: () => import('@/views/tickets/TicketListView.vue'),
        meta: { title: 'nav.tickets', perm: 'customer:view' }
      },
      {
        path: 'sla-config',
        name: 'SLAConfig',
        component: () => import('@/views/support/SLAConfigView.vue'),
        meta: { title: 'sla.title', perm: 'customer:view' }
      },
      {
        path: 'sla-dashboard',
        name: 'SLADashboard',
        component: () => import('@/views/support/SLADashboardView.vue'),
        meta: { title: 'sla.dashboardTitle', perm: 'customer:view' }
      },
      {
        path: 'service-reports',
        name: 'ServiceReports',
        component: () => import('@/views/service-reports/ServiceReportView.vue'),
        meta: { title: 'serviceReport.title', perm: 'customer:view' }
      },
      {
        path: 'renewals',
        name: 'RenewalList',
        component: () => import('@/views/renewals/RenewalListView.vue'),
        meta: { title: 'nav.renewals', perm: 'customer:view' }
      },
      {
        path: 'renewals/pipeline',
        name: 'RenewalPipeline',
        component: () => import('@/views/renewals/RenewalPipelineView.vue'),
        meta: { title: 'renewalPipeline.title', perm: 'customer:view' }
      },
      {
        path: 'health-score-config',
        name: 'HealthScoreConfig',
        component: () => import('@/views/admin/HealthScoreConfigView.vue'),
        meta: { title: 'healthScore.title', perm: 'admin', admin: true }
      },
      {
        path: 'lifecycle',
        name: 'Lifecycle',
        component: () => import('@/views/lifecycle/LifecycleView.vue'),
        meta: { title: 'lifecycle.title', perm: 'customer:view' }
      },
      {
        path: 'insights',
        name: 'Insights',
        component: () => import('@/views/insights/InsightView.vue'),
        meta: { title: 'nav.insights', perm: 'insights:view' }
      },
      {
        path: 'insights/opportunity-analytics',
        name: 'OpportunityAnalytics',
        component: () => import('@/views/insights/OpportunityAnalyticsView.vue'),
        meta: { title: 'oppAnalytics.title', perm: 'insights:view' }
      },
      {
        path: 'insights/plus',
        name: 'InsightPlus',
        component: () => import('@/views/insights/InsightPlusView.vue'),
        meta: { title: 'insightPlus.title', perm: 'insights:view' }
      },
      {
        path: 'customer-cares',
        name: 'CustomerCare',
        component: () => import('@/views/customers/CustomerCareView.vue'),
        meta: { title: 'customerCare.title', perm: 'customer:view' }
      },
      {
        path: 'sales-targets',
        name: 'SalesTarget',
        component: () => import('@/views/sales/SalesTargetView.vue'),
        meta: { title: 'salesTarget.title', perm: 'project:view' }
      },
      {
        path: 'partners',
        name: 'PartnerList',
        component: () => import('@/views/partners/PartnerListView.vue'),
        meta: { title: 'partner.title', perm: 'opportunity:view' }
      },
      {
        path: 'notifications',
        name: 'NotificationList',
        component: () => import('@/views/notifications/NotificationListView.vue'),
        meta: { title: 'notification.title', perm: 'workbench:view' }
      },
      {
        path: 'work-reports',
        name: 'WorkReports',
        component: () => import('@/views/reports/WorkReportsView.vue'),
        meta: { title: 'workReport.title', perm: 'workbench:view' }
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/ProfileSettingsView.vue'),
        meta: { title: 'profile.title', perm: 'workbench:view' }
      },
      {
        path: 'profile/notifications',
        name: 'NotificationPreference',
        component: () => import('@/views/profile/NotificationPreferenceView.vue'),
        meta: { title: 'notifPref.title', perm: 'workbench:view', hidden: true }
      },
      {
        path: 'admin/import',
        name: 'DataImport',
        component: () => import('@/views/admin/DataImportView.vue'),
        meta: { title: 'importWizard.title', perm: 'workbench:view', admin: true }
      },
      {
        path: 'admin/users',
        name: 'AdminUsers',
        component: () => import('@/views/admin/AdminUserView.vue'),
        meta: { title: 'admin.userManagement', perm: 'admin:user', admin: true }
      },
      {
        path: 'admin/roles',
        name: 'AdminRoles',
        component: () => import('@/views/admin/AdminRoleView.vue'),
        meta: { title: 'admin.roleManagement', perm: 'admin:role', admin: true }
      },
      {
        path: 'admin/audit',
        name: 'AdminAudit',
        component: () => import('@/views/admin/AdminAuditView.vue'),
        meta: { title: 'admin.auditLog', perm: 'admin:audit', admin: true }
      },
      {
        path: 'admin/config',
        name: 'AdminConfig',
        component: () => import('@/views/admin/SystemConfigView.vue'),
        meta: { title: 'config.title', perm: 'admin:audit', admin: true }
      },
      {
        path: 'admin/approval-flows',
        name: 'AdminApprovalFlows',
        component: () => import('@/views/admin/ApprovalFlowAdminView.vue'),
        meta: { title: 'approvalFlow.title', perm: 'admin:role', admin: true }
      },
      {
        path: 'templates',
        name: 'DocumentTemplateList',
        component: () => import('@/views/templates/DocumentTemplateListView.vue'),
        meta: { title: 'documentTemplate.title', perm: 'project:view' }
      },
      {
        path: 'project-templates',
        name: 'ProjectTemplateList',
        component: () => import('@/views/templates/ProjectTemplateListView.vue'),
        meta: { title: 'project.template.mgmtTitle', perm: 'project:view' }
      },
      {
        path: 'case-studies',
        name: 'CaseStudyList',
        component: () => import('@/views/templates/CaseStudyListView.vue'),
        meta: { title: 'caseStudy.title', perm: 'project:view' }
      },
      {
        path: 'products',
        name: 'ProductList',
        component: () => import('@/views/products/ProductListView.vue'),
        meta: { title: 'product.title', perm: 'project:view' }
      },
      {
        path: 'sales',
        name: 'SalesDashboard',
        component: () => import('@/views/sales/SalesDashboardView.vue'),
        meta: { title: 'sales.title', perm: 'project:view' }
      },
      {
        path: 'admin/ai',
        name: 'AdminAIProviders',
        component: () => import('@/views/admin/AIProviderView.vue'),
        meta: { title: 'ai.providers', perm: 'admin:view', admin: true }
      },
      {
        path: 'admin/message-channels',
        name: 'AdminMessageChannels',
        component: () => import('@/views/admin/MessageChannelView.vue'),
        meta: { title: 'messageChannel.title', perm: 'admin:view', admin: true }
      },
      {
        path: 'admin/ai-capabilities',
        name: 'AdminAICapabilities',
        component: () => import('@/views/admin/AICapabilityView.vue'),
        meta: { title: 'ai.capabilityTitle', perm: 'admin:view', admin: true }
      },
    ]
  },
  // ── 移动端 Lite（企微/钉钉 H5，MVP v2 验收场景 4） ──
  {
    path: '/m',
    name: 'MobileHome',
    component: () => import('@/views/mobile/MobileHomeView.vue'),
    meta: { title: 'mobile.title', perm: 'workbench:view', mobile: true }
  },
  {
    path: '/m/approvals',
    name: 'MobileApprovals',
    component: () => import('@/views/mobile/MobileApprovalView.vue'),
    meta: { title: 'mobile.title', perm: 'workbench:view', mobile: true }
  },
  {
    path: '/m/opportunities',
    name: 'MobileOpportunities',
    component: () => import('@/views/mobile/MobileOpportunityView.vue'),
    meta: { title: 'mobile.title', perm: 'opportunity:view', mobile: true }
  },
  {
    path: '/m/customers',
    name: 'MobileCustomers',
    component: () => import('@/views/mobile/MobileCustomerView.vue'),
    meta: { title: 'mobile.title', perm: 'customer:view', mobile: true }
  },
  {
    path: '/m/tickets',
    name: 'MobileTickets',
    component: () => import('@/views/mobile/MobileTicketListView.vue'),
    meta: { title: 'mobile.myTickets', perm: 'ticket:view', mobile: true, hidden: true }
  },
  {
    path: '/m/tasks',
    name: 'MobileTasks',
    component: () => import('@/views/mobile/MobileTaskListView.vue'),
    meta: { title: 'mobile.myTasks', perm: 'workbench:view', mobile: true, hidden: true }
  },
  {
    path: '/m/notifications',
    name: 'MobileNotifications',
    component: () => import('@/views/mobile/MobileNotificationListView.vue'),
    meta: { title: 'mobile.notifications', mobile: true, hidden: true }
  },
  {
    path: '/not-found',
    name: 'NotFound',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { title: 'notFound.title', hidden: true }
  },
  {
    // P2：未知路径展示 404 页（原静默重定向工作台，掩盖了路由缺失问题）
    path: '/:pathMatch(.*)*',
    redirect: '/not-found'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 按路由声明顺序选择可直接访问的页面，保持工作台优先，不放宽权限或管理员限制。
function getAccessibleFallback(appStore) {
  const route = routes.find(route => route.path === '/').children.find(route =>
    !route.meta?.hidden && !route.path.includes(':') && !route.redirect &&
    route.meta?.perm && appStore.hasPerm(route.meta.perm) &&
    (!route.meta.admin || appStore.isAdmin)
  )
  return route ? `/${route.path}` : '/not-found'
}

router.beforeEach((to, from, next) => {
  const appStore = useAppStore()

  // Public routes
  if (to.meta.public) {
    if (appStore.isAuthenticated) {
      next('/workbench')
    } else {
      next()
    }
    return
  }

  // Auth check
  if (!appStore.isAuthenticated) {
    next('/login')
    return
  }

  // 首次登录强制改密（must_change_password，设计文档 §3.3）
  if (appStore.user?.mustChangePassword && !to.meta.forceChange) {
    next('/force-password')
    return
  }

  // Permission check
  // P2：无权限时明确提示（原静默跳工作台，用户无法区分"跳转"与"无权限"）
  const requiredPerm = to.meta.perm
  if (requiredPerm && !appStore.hasPerm(requiredPerm)) {
    const title = to.meta.title ? i18n.global.t(to.meta.title) : i18n.global.t('common.other')
    useToast().warning(i18n.global.t('routerGuard.noPermission', { title }))
    next(getAccessibleFallback(appStore))
    return
  }

  // Admin check
  if (to.meta.admin && !appStore.isAdmin) {
    useToast().warning(i18n.global.t('routerGuard.needAdmin'))
    next(getAccessibleFallback(appStore))
    return
  }

  next()
})

export default router
