import { computed } from 'vue'
import { useCommonStore } from '@/stores/common'
import { useAppStore } from '@/stores/app'

/**
 * P2：审批操作逻辑统一（原移动端/桌面端双写且行为分化——
 * 移动端支持多级审批步骤，桌面端缺失且直接调顶层接口）。
 *
 * 用法：
 *   const { canAct, act } = useApprovalActions()
 *   canAct(approval, steps)          // steps 为审批步骤数组（可为空/未加载）
 *   await act(approval, steps, 'approve' | 'reject', comment)
 */
export function useApprovalActions() {
  const commonStore = useCommonStore()
  const appStore = useAppStore()
  const myId = computed(() => appStore.user?.id)

  // 是否可操作：本人是当前待办步骤审批人，或单级审批的指定审批人（管理员可兜底）
  function canAct(approval, steps) {
    if (Array.isArray(steps) && steps.length) {
      return steps.some(s => s.status === 'pending' && (s.approverId === myId.value || appStore.isAdmin))
    }
    return approval.approverId === myId.value || appStore.isAdmin
  }

  // 执行 approve/reject：多级优先走步骤动作，无步骤回退单级接口。
  // 错误向上抛出，由调用方统一提示。
  function act(approval, steps, action, comment) {
    const myStep = (steps || []).find(
      s => s.status === 'pending' && (s.approverId === myId.value || appStore.isAdmin)
    )
    if (myStep) {
      return commonStore.actApprovalStep(approval.id, myStep.id, action, comment)
    }
    return action === 'approve'
      ? commonStore.approveApproval(approval.id, { comment })
      : commonStore.rejectApproval(approval.id, { comment })
  }

  return { canAct, act, myId, isAdmin: computed(() => appStore.isAdmin) }
}
