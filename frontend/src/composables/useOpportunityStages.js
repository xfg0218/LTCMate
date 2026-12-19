/**
 * Shared opportunity stage definitions and helpers.
 * Single source of truth — avoids hardcoding stages across views/components.
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'

export function useOpportunityStages() {
  const dataStore = useDataStore()
  const { t } = useI18n()

  // All stages (active + terminal)
  const stages = computed(() => {
    if (dataStore.opportunityStages.length > 0) return dataStore.opportunityStages
    // Fallback defaults if not yet loaded
    return [
      { key: 'discovery', label: t('opportunity.stage_discovery'), probability: 20, color: '#8b5cf6', sort: 1, isTerminal: false, stdCode: 'S1', stdLabel: t('opportunity.stageDescriptions.discovery') },
      { key: 'qualification', label: t('opportunity.stage_qualification'), probability: 40, color: '#3b82f6', sort: 2, isTerminal: false, stdCode: 'S2', stdLabel: t('opportunity.stageDescriptions.qualification') },
      { key: 'proposal', label: t('opportunity.stage_proposal'), probability: 60, color: '#06b6d4', sort: 3, isTerminal: false, stdCode: 'S3-S4', stdLabel: t('opportunity.stageDescriptions.proposal') },
      { key: 'negotiation', label: t('opportunity.stage_negotiation'), probability: 80, color: '#f59e0b', sort: 4, isTerminal: false, stdCode: 'S5-S6', stdLabel: t('opportunity.stageDescriptions.negotiation') },
      { key: 'closed_won', label: t('opportunity.stage_closed_won'), probability: 100, color: '#10b981', sort: 5, isTerminal: true, stdCode: 'S7', stdLabel: t('opportunity.stageDescriptions.closed_won') },
      { key: 'closed_lost', label: t('opportunity.stage_closed_lost'), probability: 0, color: '#ef4444', sort: 6, isTerminal: true, stdCode: '-', stdLabel: t('opportunity.stageDescriptions.closed_lost') },
    ]
  })

  // Only active (non-terminal) stages for kanban
  const activeStages = computed(() =>
    stages.value.filter((s) => !s.isTerminal)
  )

  // Terminal stages (won/lost)
  const terminalStages = computed(() =>
    stages.value.filter((s) => s.isTerminal)
  )

  // For kanban display: active + terminal stages
  const kanbanStages = computed(() => stages.value)

  function getStage(key) {
    return stages.value.find((s) => s.key === key)
  }

  function getStageLabel(key) {
    return getStage(key)?.label || key
  }

  function getStageColor(key) {
    return getStage(key)?.color || '#6b7280'
  }

  function isTerminalStage(key) {
    const s = getStage(key)
    return s ? s.isTerminal : false
  }

  function isSameStage(key1, key2) {
    return key1 === key2
  }

  /**
   * Check if a stage transition is valid.
   * - Cannot move from a terminal stage (reopen not allowed via drag)
   * - No self-drop
   * - Any forward/backward movement among active stages is allowed
   */
  function canTransition(fromStage, toStage) {
    if (fromStage === toStage) return false
    if (isTerminalStage(fromStage)) return false
    return true
  }

  return {
    stages,
    activeStages,
    terminalStages,
    kanbanStages,
    getStage,
    getStageLabel,
    getStageColor,
    isTerminalStage,
    isSameStage,
    canTransition,
  }
}
