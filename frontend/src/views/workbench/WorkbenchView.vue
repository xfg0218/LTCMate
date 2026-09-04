<template>
  <component :is="roleComponent" />
</template>

<script setup>
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import ExecutiveDashboard from './ExecutiveDashboard.vue'
import SalesWorkbench from './SalesWorkbench.vue'
import PresalesWorkbench from './PresalesWorkbench.vue'
import PMWorkbench from './PMWorkbench.vue'
import FinanceWorkbench from './FinanceWorkbench.vue'
import MarketingWorkbench from './MarketingWorkbench.vue'
import BiddingWorkbench from './BiddingWorkbench.vue'
import LegalWorkbench from './LegalWorkbench.vue'
import OpsWorkbench from './OpsWorkbench.vue'
import CSMWorkbench from './CSMWorkbench.vue'
import MemberWorkbench from './MemberWorkbench.vue'
import CustomerPortalWorkbench from './CustomerPortalWorkbench.vue'

const appStore = useAppStore()

const roleComponent = computed(() => {
  // 管理员/CEO/高管(总监)共用经营驾驶舱:KPI + 漏斗 + 趋势 + 待审批 + 风险雷达 + 签约/排行
  if (appStore.isAdmin) return ExecutiveDashboard
  const roleId = appStore.user?.roleId || ''
  switch (roleId) {
    case 'role-ceo':       return ExecutiveDashboard
    case 'role-director':  return ExecutiveDashboard
    case 'role-sales':     return SalesWorkbench
    case 'role-pm':        return PMWorkbench
    case 'role-presales':  return PresalesWorkbench
    case 'role-finance':   return FinanceWorkbench
    case 'role-marketing': return MarketingWorkbench
    case 'role-bidding':   return BiddingWorkbench
    case 'role-legal':     return LegalWorkbench
    case 'role-ops':       return OpsWorkbench
    case 'role-csm':       return CSMWorkbench
    case 'role-member':    return MemberWorkbench
    case 'role-customer':  return CustomerPortalWorkbench
    default:               return SalesWorkbench
  }
})
</script>
