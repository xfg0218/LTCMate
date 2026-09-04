import { defineStore } from 'pinia'
import { api } from './app'

export const useDataStore = defineStore('data', {
  state: () => ({
    leads: [],
    customers: [],
    opportunities: [],
    contracts: [],
    todos: [],
    activities: [],
    approvals: [],
    visits: [],
    opportunityStages: [],
    leadSources: [],
    leadStages: [],
    // ── New LTC entities ──
    quotations: [],
    // ── Phase 7-12 entities ──
    bidProjects: [],
    projects: [],
    orders: [],
    supportTickets: [],
    renewalOpportunities: [],
    loaded: false
  }),
  getters: {
    getCustomerById: (state) => (id) => state.customers.find((c) => c.id === id),
    getContractById: (state) => (id) => state.contracts.find((c) => c.id === id),
    opportunitiesByStage: (state) => (stage) => state.opportunities.filter((o) => o.stage === stage),
    totalPipeline: (state) => state.opportunities.filter((o) => !['closed_won', 'closed_lost'].includes(o.stage)).reduce((s, o) => s + o.amount, 0),
    weightedPipeline: (state) => state.opportunities.filter((o) => !['closed_won', 'closed_lost'].includes(o.stage)).reduce((s, o) => s + o.amount * (o.probability || 0) / 100, 0),
    pendingApprovals: (state) => state.approvals.filter((a) => a.status === 'pending'),
    oppsByCustomer: (state) => (customerId) => state.opportunities.filter((o) => o.customerId === customerId),
    getStageByKey: (state) => (key) => state.opportunityStages.find((s) => s.key === key),
    leadsByStatus: (state) => (status) => state.leads.filter((l) => l.status === status),
    poolLeads: (state) => state.leads.filter((l) => l.status === 'new' && (!l.ownerId || l.ownerId === '')),
    leadSourceLabel: (state) => (primary, secondary) => {
      const cat = state.leadSources.find(s => s.key === primary)
      if (!cat) return primary
      const opt = cat.children.find(c => c.key === secondary)
      return opt ? `${cat.label} / ${opt.label}` : cat.label
    },
    leadStageLabel: (state) => (key) => {
      const stage = state.leadStages.find(s => s.key === key)
      return stage ? stage.label : key
    }
  },
  actions: {
    async fetchAll() {
      // Use individual try-catch for resilience: one endpoint failure
      // should not block other data from loading
      const fetch = async (key, url) => {
        try {
          const res = await api.get(url)
          this[key] = this._unwrap(res)
        } catch (e) {
          console.warn(`[data] Failed to fetch ${url}:`, e.message || e)
          // Keep existing data if available, fallback to empty array
        }
      }

      await Promise.all([
        fetch('leads', '/leads'),
        fetch('customers', '/customers'),
        fetch('opportunities', '/opportunities'),
        fetch('contracts', '/contracts'),
        fetch('todos', '/todos'),
        fetch('activities', '/activities'),
        fetch('approvals', '/approvals'),
        fetch('opportunityStages', '/opportunity-stages'),
        fetch('leadSources', '/lead-sources'),
        fetch('leadStages', '/lead-stages'),
      ])
      this.loaded = true
    },
    async fetchCustomers() {
      const res = await api.get('/customers')
      this.customers = this._unwrap(res)
    },
    async fetchOpportunities() {
      const res = await api.get('/opportunities')
      this.opportunities = this._unwrap(res)
    },
    async fetchContracts() {
      const res = await api.get('/contracts')
      this.contracts = this._unwrap(res)
    },
    async fetchTodos() {
      const res = await api.get('/todos')
      this.todos = this._unwrap(res)
    },
    async fetchActivities() {
      const res = await api.get('/activities')
      this.activities = this._unwrap(res)
    },
    async fetchApprovals(status = '') {
      const params = status ? `?status=${status}` : ''
      const res = await api.get(`/approvals${params}`)
      this.approvals = this._unwrap(res)
    },

    async fetchLeadSources() {
      const res = await api.get('/lead-sources')
      this.leadSources = this._unwrap(res)
    },
    async fetchLeadStages() {
      const res = await api.get('/lead-stages')
      this.leadStages = this._unwrap(res)
    },
    async fetchOppStages() {
      const res = await api.get('/opportunity-stages')
      this.opportunityStages = this._unwrap(res)
    },

    // ── MVP v2 闭环：工商补全 / 合同规则审查 ──
    async completeCustomerRegistration(id) {
      const res = await api.post(`/customers/${id}/complete-registration`)
      return this._unwrap(res)
    },
    async ruleReviewContract(id) {
      const res = await api.post(`/contracts/${id}/rule-review`)
      return this._unwrap(res)
    },
    async fetchContractRuleReview(id) {
      const res = await api.get(`/contracts/${id}/rule-review`)
      return this._unwrap(res)
    },

    // ── Lead CRUD ──
    async fetchLeads() {
      const res = await api.get('/leads')
      this.leads = this._unwrap(res)
    },
    async createLead(payload) {
      const res = await api.post('/leads', payload)
      await this.fetchLeads()
      await this.fetchActivities()
      return this._unwrap(res)
    },
    async updateLead(id, payload) {
      await api.put(`/leads/${id}`, payload)
      await this.fetchLeads()
    },
    async deleteLead(id) {
      await api.delete(`/leads/${id}`)
      await this.fetchLeads()
    },

    // ── Lead duplicate check ──
    async checkLeadDuplicate(phone, company) {
      const params = new URLSearchParams()
      if (phone) params.set('phone', phone)
      if (company) params.set('company', company)
      const res = await api.get(`/leads/check/duplicate?${params.toString()}`)
      return this._unwrap(res)
    },

    // ── Lead assignment & pool ──
    async fetchPoolLeads() {
      const res = await api.get('/lead-pool')
      return this._unwrap(res)
    },
    async assignLead(id, ownerId, ownerName) {
      await api.post(`/leads/${id}/assign`, { ownerId, ownerName })
      await this.fetchLeads()
      await this.fetchActivities()
    },
    async claimLead(id) {
      await api.post(`/leads/${id}/claim`)
      await this.fetchLeads()
      await this.fetchActivities()
    },
    async reclaimLead(id) {
      await api.post(`/leads/${id}/reclaim`)
      await this.fetchLeads()
      await this.fetchActivities()
    },

    // ── Lead scoring ──
    async scoreLead(id, score) {
      await api.post(`/leads/${id}/score`, { score })
      await this.fetchLeads()
    },

    // ── Lead verify / clean / autocomplete ──
    async verifyLead(id, method = 'phone') {
      const res = await api.post(`/leads/${id}/verify`, { method })
      await this.fetchLeads()
      return this._unwrap(res)
    },
    async cleanLead(id, cleaningStatus, cleaningNotes = '') {
      const res = await api.post(`/leads/${id}/clean`, { cleaningStatus, cleaningNotes })
      await this.fetchLeads()
      return this._unwrap(res)
    },
    async autoCompleteLead(id) {
      const res = await api.post(`/leads/${id}/autocomplete`)
      await this.fetchLeads()
      return this._unwrap(res)
    },

    // ── Lead follow-ups ──
    async createLeadFollowUp(leadId, payload) {
      await api.post(`/leads/${leadId}/followups`, payload)
      await this.fetchLeads()
    },
    async updateLeadFollowUp(leadId, fuId, payload) {
      await api.put(`/leads/${leadId}/followups/${fuId}`, payload)
      await this.fetchLeads()
    },
    async deleteLeadFollowUp(leadId, fuId) {
      await api.delete(`/leads/${leadId}/followups/${fuId}`)
      await this.fetchLeads()
    },

    // ── Lead conversion ──
    async convertLead(id, customerData) {
      const res = await api.post(`/leads/${id}/convert`, customerData)
      await this.fetchLeads()
      await this.fetchCustomers()
      await this.fetchActivities()
      return this._unwrap(res)
    },

    async createApproval(payload) {
      const res = await api.post('/approvals', payload)
      await this.fetchApprovals()
      return this._unwrap(res)
    },

    async approveApproval(id, comment = '') {
      await api.post(`/approvals/${id}/approve`, { comment })
      await this.fetchApprovals()
      await this.fetchActivities()
      await this.fetchOpportunities()
    },
    async rejectApproval(id, comment = '') {
      await api.post(`/approvals/${id}/reject`, { comment })
      await this.fetchApprovals()
      await this.fetchActivities()
    },

    // ── Approval Workflow Engine (多级审批/条件分支/委托) ──
    async fetchApprovalSteps(approvalId) {
      const res = await api.get(`/approvals/${approvalId}/steps`)
      return this._unwrap(res)
    },
    async actApprovalStep(approvalId, stepId, action, comment = '') {
      await api.post(`/approvals/${approvalId}/steps/${stepId}/act`, { action, comment })
      await this.fetchApprovals()
    },
    async delegateApproval(approvalId, delegateToId, delegateToName = '', comment = '') {
      await api.post(`/approvals/${approvalId}/delegate`, { delegateToId, delegateToName, comment })
      await this.fetchApprovals()
    },
    async fetchApprovalFlows(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/approval-flows${q ? `?${q}` : ''}`)
      return this._unwrap(res)
    },
    async createApprovalFlow(payload) {
      const res = await api.post('/approval-flows', payload)
      return this._unwrap(res)
    },
    async updateApprovalFlow(id, payload) {
      await api.put(`/approval-flows/${id}`, payload)
    },
    async deleteApprovalFlow(id) {
      await api.delete(`/approval-flows/${id}`)
    },
    async fetchApprovalDelegates(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/approval-delegates${q ? `?${q}` : ''}`)
      return this._unwrap(res)
    },
    async createApprovalDelegate(payload) {
      const res = await api.post('/approval-delegates', payload)
      return this._unwrap(res)
    },
    async updateApprovalDelegate(id, payload) {
      await api.put(`/approval-delegates/${id}`, payload)
    },
    async deleteApprovalDelegate(id) {
      await api.delete(`/approval-delegates/${id}`)
    },
    async fetchUsers() {
      const res = await api.get('/users')
      return this._unwrap(res)
    },

    async createCustomer(payload) {
      const res = await api.post('/customers', payload)
      await this.fetchCustomers()
      return this._unwrap(res)
    },
    async updateCustomer(id, payload) {
      await api.put(`/customers/${id}`, payload)
      await this.fetchCustomers()
    },
    async deleteCustomer(id) {
      await api.delete(`/customers/${id}`)
      await this.fetchCustomers()
    },
    async checkCustomerDuplicate(name) {
      const res = await api.get(`/customers/check/duplicate?name=${encodeURIComponent(name)}`)
      return this._unwrap(res)
    },
    async mergeCustomers(sourceId, targetId) {
      const res = await api.post('/customers/merge', { sourceId, targetId })
      await this.fetchCustomers()
      return this._unwrap(res)
    },
    async getCustomerPortrait(id) {
      const res = await api.get(`/customers/${id}/portrait`)
      return this._unwrap(res)
    },
    async recalcCustomerHealth(id) {
      const res = await api.post(`/customers/${id}/recalc-health`)
      return this._unwrap(res)
    },
    async fetchVisits(customerId) {
      const res = await api.get(`/customers/${customerId}/visits`)
      this.visits = this._unwrap(res) || []
      return this.visits
    },
    async createVisit(customerId, payload) {
      const res = await api.post(`/customers/${customerId}/visits`, payload)
      return this._unwrap(res)
    },
    async updateVisit(customerId, visitId, payload) {
      const res = await api.put(`/customers/${customerId}/visits/${visitId}`, payload)
      return this._unwrap(res)
    },
    async deleteVisit(customerId, visitId) {
      await api.delete(`/customers/${customerId}/visits/${visitId}`)
    },

    async createOpportunity(payload) {
      const res = await api.post('/opportunities', payload)
      await this.fetchOpportunities()
      return this._unwrap(res)
    },
    async updateOpportunity(id, payload) {
      const res = await api.put(`/opportunities/${id}`, payload)
      await this.fetchOpportunities()
      return this._unwrap(res)
    },
    async moveOpportunityStage(id, stage, comment) {
      // Use the dedicated stage-change endpoint
      const opp = this.opportunities.find(o => o.id === id)
      const oldStage = opp ? opp.stage : null
      if (opp && stage !== 'closed_won' && stage !== 'closed_lost') opp.stage = stage
      try {
        const body = { stage }
        if (comment) body.comment = comment
        const res = await api.post(`/opportunities/${id}/stage`, body)
        await this.fetchOpportunities()
        await this.fetchActivities()
        return this._unwrap(res)
      } catch (e) {
        // Rollback on failure
        if (opp) opp.stage = oldStage
        throw e
      }
    },
    async deleteOpportunity(id) {
      await api.delete(`/opportunities/${id}`)
      await this.fetchOpportunities()
    },

    async createContract(payload) {
      const res = await api.post('/contracts', payload)
      await this.fetchContracts()
      return this._unwrap(res)
    },
    async updateContract(id, payload) {
      await api.put(`/contracts/${id}`, payload)
      await this.fetchContracts()
    },
    async deleteContract(id) {
      await api.delete(`/contracts/${id}`)
      await this.fetchContracts()
    },
    async advanceContract(id) {
      await api.post(`/contracts/${id}/advance`)
      await this.fetchContracts()
    },
    // ── 阶段八补强：谈判/用印/签署审批/子资源写方法 ──
    async submitContractSign(id) {
      const res = await api.post(`/contracts/${id}/submit-sign`)
      await this.fetchContracts()
      return this._unwrap(res)
    },
    async fetchContractNegotiations(contractId) {
      const res = await api.get(`/contracts/${contractId}/negotiations`)
      return this._unwrap(res)
    },
    async createContractNegotiation(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/negotiations`, payload)
      return this._unwrap(res)
    },
    async updateContractNegotiation(nid, payload) {
      await api.put(`/contract-negotiations/${nid}`, payload)
    },
    async deleteContractNegotiation(nid) {
      await api.delete(`/contract-negotiations/${nid}`)
    },
    async fetchContractSeals(contractId) {
      const res = await api.get(`/contracts/${contractId}/seals`)
      return this._unwrap(res)
    },
    async createContractSeal(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/seals`, payload)
      return this._unwrap(res)
    },
    async updateContractSeal(sid, payload) {
      await api.put(`/contract-seals/${sid}`, payload)
    },
    async deleteContractSeal(sid) {
      await api.delete(`/contract-seals/${sid}`)
    },
    async fetchContractClauses() {
      const res = await api.get('/contract-clauses')
      return this._unwrap(res)
    },
    async fetchContractTemplates() {
      const res = await api.get('/contract-templates')
      return this._unwrap(res)
    },
    async createContractTemplate(payload) {
      const res = await api.post('/contract-templates', payload)
      return this._unwrap(res)
    },
    async updateContractTemplate(id, payload) {
      const res = await api.put(`/contract-templates/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteContractTemplate(id) {
      const res = await api.delete(`/contract-templates/${id}`)
      return this._unwrap(res)
    },
    async compareContractWithTemplate(contractId, templateId) {
      const res = await api.post(`/contracts/${contractId}/compare-template`, { templateId })
      return this._unwrap(res)
    },
    async fetchContractReviews(contractId) {
      const res = await api.get(`/contracts/${contractId}/reviews`)
      return this._unwrap(res)
    },
    async createContractReview(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/reviews`, payload)
      return this._unwrap(res)
    },
    async fetchContractChanges(contractId) {
      const res = await api.get(`/contracts/${contractId}/changes`)
      return this._unwrap(res)
    },
    async createContractChange(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/changes`, payload)
      return this._unwrap(res)
    },
    async updateContractChange(contractId, chId, payload) {
      await api.put(`/contracts/${contractId}/changes/${chId}`, payload)
    },
    // Sprint9：合同变更审批流（#61）
    async fetchContractAmendments(contractId) {
      const res = await api.get(`/contracts/${contractId}/amendments`)
      return this._unwrap(res)
    },
    async createContractAmendment(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/amendments`, payload)
      return this._unwrap(res)
    },
    async approveContractAmendment(contractId, amendmentId, payload) {
      const res = await api.post(`/contracts/${contractId}/amendments/${amendmentId}/approve`, payload)
      return this._unwrap(res)
    },
    async fetchContractObligations(contractId) {
      const res = await api.get(`/contracts/${contractId}/obligations`)
      return this._unwrap(res)
    },
    async createContractObligation(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/obligations`, payload)
      return this._unwrap(res)
    },
    async updateContractObligation(contractId, oid, payload) {
      await api.put(`/contracts/${contractId}/obligations/${oid}`, payload)
    },
    async deleteContractObligation(contractId, oid) {
      await api.delete(`/contracts/${contractId}/obligations/${oid}`)
    },
    async fetchContractPaymentPlans(contractId) {
      const res = await api.get(`/contracts/${contractId}/payment-plans`)
      return this._unwrap(res)
    },
    async createContractPaymentPlan(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/payment-plans`, payload)
      return this._unwrap(res)
    },
    async updateContractPaymentPlan(contractId, pid, payload) {
      await api.put(`/contracts/${contractId}/payment-plans/${pid}`, payload)
    },
    async deleteContractPaymentPlan(contractId, pid) {
      await api.delete(`/contracts/${contractId}/payment-plans/${pid}`)
    },

    // ── BANT Assessment ──
    async fetchBANT(oppId) {
      const res = await api.get(`/opportunities/${oppId}/bant`)
      return this._unwrap(res)
    },
    async createBANT(oppId, payload) {
      const res = await api.post(`/opportunities/${oppId}/bant`, payload)
      await this.fetchOpportunities()
      return this._unwrap(res)
    },

    // ── Opportunity Scoring ──
    async fetchScores(oppId) {
      const res = await api.get(`/opportunities/${oppId}/scores`)
      return this._unwrap(res)
    },
    async createScore(oppId, payload) {
      const res = await api.post(`/opportunities/${oppId}/scores`, payload)
      await this.fetchOpportunities()
      return this._unwrap(res)
    },

    // ── Competitors ──
    async fetchCompetitors(oppId) {
      const res = await api.get(`/opportunities/${oppId}/competitors`)
      return this._unwrap(res)
    },
    async createCompetitor(oppId, payload) {
      await api.post(`/opportunities/${oppId}/competitors`, payload)
    },
    async updateCompetitor(oppId, cid, payload) {
      await api.put(`/opportunities/${oppId}/competitors/${cid}`, payload)
    },
    async deleteCompetitor(oppId, cid) {
      await api.delete(`/opportunities/${oppId}/competitors/${cid}`)
    },

    // ── Collaboration Team ──
    async fetchCollaborators(oppId) {
      const res = await api.get(`/opportunities/${oppId}/collaborators`)
      return this._unwrap(res)
    },
    async addCollaborator(oppId, payload) {
      await api.post(`/opportunities/${oppId}/collaborators`, payload)
      await this.fetchOpportunities()
    },
    async removeCollaborator(oppId, cid) {
      await api.delete(`/opportunities/${oppId}/collaborators/${cid}`)
    },

    // ── Stage History ──
    async fetchStageHistory(oppId) {
      const res = await api.get(`/opportunities/${oppId}/stage-history`)
      return this._unwrap(res)
    },

    // ── Close Records ──
    async fetchCloseRecords(oppId) {
      const res = await api.get(`/opportunities/${oppId}/close-records`)
      return this._unwrap(res)
    },
    async createCloseRecord(oppId, payload) {
      const res = await api.post(`/opportunities/${oppId}/close-records`, payload)
      await this.fetchOpportunities()
      return this._unwrap(res)
    },

    // ── Opportunity Follow-ups ──
    async fetchOppFollowUps(oppId) {
      const res = await api.get(`/opportunities/${oppId}/followups`)
      return this._unwrap(res)
    },
    async createOppFollowUp(oppId, payload) {
      await api.post(`/opportunities/${oppId}/followups`, payload)
      await this.fetchOpportunities()
    },
    async updateOppFollowUp(oppId, fuId, payload) {
      await api.put(`/opportunities/${oppId}/followups/${fuId}`, payload)
    },
    async deleteOppFollowUp(oppId, fuId) {
      await api.delete(`/opportunities/${oppId}/followups/${fuId}`)
    },

    // ── Resource Requests ──
    async fetchResources(oppId) {
      const res = await api.get(`/opportunities/${oppId}/resources`)
      return this._unwrap(res)
    },
    async createResource(oppId, payload) {
      await api.post(`/opportunities/${oppId}/resources`, payload)
    },
    async updateResource(oppId, rid, payload) {
      await api.put(`/opportunities/${oppId}/resources/${rid}`, payload)
    },
    async deleteResource(oppId, rid) {
      await api.delete(`/opportunities/${oppId}/resources/${rid}`)
    },

    // ── Requirements ──
    async fetchRequirements(oppId) {
      const res = await api.get(`/opportunities/${oppId}/requirements`)
      return this._unwrap(res)
    },
    async createRequirement(oppId, payload) {
      await api.post(`/opportunities/${oppId}/requirements`, payload)
    },
    async updateRequirement(oppId, rid, payload) {
      await api.put(`/opportunities/${oppId}/requirements/${rid}`, payload)
    },
    async deleteRequirement(oppId, rid) {
      await api.delete(`/opportunities/${oppId}/requirements/${rid}`)
    },

    // ── Presales Tasks ──
    async fetchPresalesTasks(oppId) {
      const res = await api.get(`/opportunities/${oppId}/presales-tasks`)
      return this._unwrap(res)
    },
    async createPresalesTask(oppId, payload) {
      await api.post(`/opportunities/${oppId}/presales-tasks`, payload)
    },
    async updatePresalesTask(oppId, tid, payload) {
      await api.put(`/opportunities/${oppId}/presales-tasks/${tid}`, payload)
    },
    async deletePresalesTask(oppId, tid) {
      await api.delete(`/opportunities/${oppId}/presales-tasks/${tid}`)
    },

    // ── Presales Work Hours ──
    async fetchWorkHours(oppId) {
      const res = await api.get(`/opportunities/${oppId}/work-hours`)
      return this._unwrap(res)
    },
    async createWorkHour(oppId, payload) {
      await api.post(`/opportunities/${oppId}/work-hours`, payload)
    },
    async updateWorkHour(oppId, wid, payload) {
      await api.put(`/opportunities/${oppId}/work-hours/${wid}`, payload)
    },
    async deleteWorkHour(oppId, wid) {
      await api.delete(`/opportunities/${oppId}/work-hours/${wid}`)
    },

    // ── Quotations ──
    async fetchQuotations(params = {}) {
      const query = new URLSearchParams()
      if (params.oppId) query.set('oppId', params.oppId)
      const res = await api.get(`/quotations?${query.toString()}`)
      this.quotations = this._unwrap(res)
      return this.quotations
    },
    async createQuotation(payload) {
      const res = await api.post('/quotations', payload)
      await this.fetchQuotations()
      return this._unwrap(res)
    },
    async updateQuotation(id, payload) {
      await api.put(`/quotations/${id}`, payload)
      await this.fetchQuotations()
    },
    async deleteQuotation(id) {
      await api.delete(`/quotations/${id}`)
      await this.fetchQuotations()
    },
    async fetchQuotationItems(qtnId) {
      const res = await api.get(`/quotations/${qtnId}/items`)
      return this._unwrap(res)
    },
    async createQuotationItem(qtnId, payload) {
      await api.post(`/quotations/${qtnId}/items`, payload)
    },
    async updateQuotationItem(qtnId, itemId, payload) {
      await api.put(`/quotations/${qtnId}/items/${itemId}`, payload)
    },
    async deleteQuotationItem(qtnId, itemId) {
      await api.delete(`/quotations/${qtnId}/items/${itemId}`)
    },
    async batchCreateQuotationItems(qtnId, items) {
      await api.post(`/quotations/${qtnId}/items/batch`, { items })
    },
    async fetchQuotationVersions(qtnId) {
      const res = await api.get(`/quotations/${qtnId}/versions`)
      return this._unwrap(res)
    },
    async updateQuotationStatus(qtnId, status) {
      const res = await api.post(`/quotations/${qtnId}/status`, { status })
      await this.fetchQuotations()
      return this._unwrap(res)
    },
    // ── 阶段6补强（2026-08-10）──
    async fetchQuotationReadEvents(qtnId) {
      const res = await api.get(`/quotations/${qtnId}/read-events`)
      return this._unwrap(res)
    },
    async generateQuotationPPT(qtnId) {
      const res = await api.post(`/quotations/${qtnId}/ppt-outline`)
      return this._unwrap(res)
    },
    async fetchQuotationROICalc(qtnId) {
      const res = await api.get(`/quotations/${qtnId}/roi-calc`)
      return this._unwrap(res)
    },
    async saveQuotationROICalc(qtnId, payload) {
      const res = await api.post(`/quotations/${qtnId}/roi-calc`, payload)
      return this._unwrap(res)
    },
    async fetchCompetitorQuoteInsights() {
      const res = await api.get('/insights/competitor-quotes')
      return this._unwrap(res)
    },

    // ── 阶段五/六：售前调研/方案/演示/POC/技术交流 ──
    async fetchResearchTasks(opportunityId = '') {
      const res = await api.get(`/presales-research-tasks${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createResearchTask(payload) {
      const res = await api.post('/presales-research-tasks', payload)
      return this._unwrap(res)
    },
    async updateResearchTask(id, payload) {
      const res = await api.put(`/presales-research-tasks/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteResearchTask(id) {
      await api.delete(`/presales-research-tasks/${id}`)
    },
    async fetchResearchRecords(opportunityId = '') {
      const res = await api.get(`/presales-research-records${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createResearchRecord(payload) {
      const res = await api.post('/presales-research-records', payload)
      return this._unwrap(res)
    },
    async updateResearchRecord(id, payload) {
      const res = await api.put(`/presales-research-records/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteResearchRecord(id) {
      await api.delete(`/presales-research-records/${id}`)
    },
    async fetchSolutions(opportunityId = '') {
      const res = await api.get(`/solutions${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createSolution(payload) {
      const res = await api.post('/solutions', payload)
      return this._unwrap(res)
    },
    async updateSolution(id, payload) {
      const res = await api.put(`/solutions/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteSolution(id) {
      await api.delete(`/solutions/${id}`)
    },
    async reviewSolution(id, payload) {
      const res = await api.post(`/solutions/${id}/review`, payload)
      return this._unwrap(res)
    },
    async updateSolutionStatus(id, status) {
      const res = await api.post(`/solutions/${id}/status`, { status })
      return this._unwrap(res)
    },
    async fetchDemos(opportunityId = '') {
      const res = await api.get(`/demos${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createDemo(payload) {
      const res = await api.post('/demos', payload)
      return this._unwrap(res)
    },
    async updateDemo(id, payload) {
      const res = await api.put(`/demos/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteDemo(id) {
      await api.delete(`/demos/${id}`)
    },
    async fetchPocProjects(opportunityId = '') {
      const res = await api.get(`/poc-projects${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createPocProject(payload) {
      const res = await api.post('/poc-projects', payload)
      return this._unwrap(res)
    },
    async updatePocProject(id, payload) {
      const res = await api.put(`/poc-projects/${id}`, payload)
      return this._unwrap(res)
    },
    async deletePocProject(id) {
      await api.delete(`/poc-projects/${id}`)
    },
    async confirmPocProject(id, payload) {
      const res = await api.post(`/poc-projects/${id}/confirm`, payload)
      return this._unwrap(res)
    },
    async fetchPocIssues(pocId) {
      const res = await api.get(`/poc-projects/${pocId}/issues`)
      return this._unwrap(res)
    },
    async createPocIssue(pocId, payload) {
      const res = await api.post(`/poc-projects/${pocId}/issues`, payload)
      return this._unwrap(res)
    },
    async updatePocIssue(pocId, issueId, payload) {
      const res = await api.put(`/poc-projects/${pocId}/issues/${issueId}`, payload)
      return this._unwrap(res)
    },
    async deletePocIssue(pocId, issueId) {
      await api.delete(`/poc-projects/${pocId}/issues/${issueId}`)
    },
    async fetchTechExchanges(opportunityId = '') {
      const res = await api.get(`/tech-exchanges${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createTechExchange(payload) {
      const res = await api.post('/tech-exchanges', payload)
      return this._unwrap(res)
    },
    async updateTechExchange(id, payload) {
      const res = await api.put(`/tech-exchanges/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteTechExchange(id) {
      await api.delete(`/tech-exchanges/${id}`)
    },
    async fetchTechQuestions(opportunityId = '') {
      const res = await api.get(`/tech-questions${opportunityId ? `?opportunityId=${opportunityId}` : ''}`)
      return this._unwrap(res)
    },
    async createTechQuestion(payload) {
      const res = await api.post('/tech-questions', payload)
      return this._unwrap(res)
    },
    async updateTechQuestion(id, payload) {
      const res = await api.put(`/tech-questions/${id}`, payload)
      return this._unwrap(res)
    },
    async deleteTechQuestion(id) {
      await api.delete(`/tech-questions/${id}`)
    },
    async confirmRequirementsBaseline(oppId) {
      const res = await api.post(`/opportunities/${oppId}/requirements/baseline`)
      return this._unwrap(res)
    },
    async fetchPresalesCost(params = {}) {
      const query = new URLSearchParams()
      if (params.opportunityId) query.set('opportunityId', params.opportunityId)
      if (params.hourlyRate) query.set('hourlyRate', params.hourlyRate)
      const res = await api.get(`/insights/presales-cost?${query.toString()}`)
      return this._unwrap(res)
    },

    // ── Cost Estimations ──
    async fetchCostEstimations(oppId) {
      const res = await api.get(`/opportunities/${oppId}/costs`)
      return this._unwrap(res)
    },
    async createCostEstimation(oppId, payload) {
      const res = await api.post(`/opportunities/${oppId}/costs`, payload)
      return this._unwrap(res)
    },
    async updateCostEstimation(oppId, cid, payload) {
      const res = await api.put(`/opportunities/${oppId}/costs/${cid}`, payload)
      return this._unwrap(res)
    },
    async deleteCostEstimation(oppId, cid) {
      await api.delete(`/opportunities/${oppId}/costs/${cid}`)
    },

    // ── Negotiation Records ──
    async fetchNegotiations(oppId) {
      const res = await api.get(`/opportunities/${oppId}/negotiations`)
      return this._unwrap(res)
    },
    async createNegotiation(oppId, payload) {
      await api.post(`/opportunities/${oppId}/negotiations`, payload)
    },
    async updateNegotiation(oppId, nid, payload) {
      await api.put(`/opportunities/${oppId}/negotiations/${nid}`, payload)
    },
    async deleteNegotiation(oppId, nid) {
      await api.delete(`/opportunities/${oppId}/negotiations/${nid}`)
    },

    // ── Opportunity Predictions ──
    async fetchPredictions(oppId) {
      const res = await api.get(`/opportunities/${oppId}/predictions`)
      return this._unwrap(res)
    },
    async createPrediction(oppId, payload) {
      const res = await api.post(`/opportunities/${oppId}/predictions`, payload)
      return this._unwrap(res)
    },

    async createTodo(payload) {
      await api.post('/todos', payload)
      await this.fetchTodos()
    },
    async toggleTodo(id) {
      await api.post(`/todos/${id}/toggle`)
      await this.fetchTodos()
    },

    async createContact(customerId, payload) {
      await api.post(`/customers/${customerId}/contacts`, payload)
      await this.fetchCustomers()
    },
    async updateContact(customerId, contactId, payload) {
      await api.put(`/customers/${customerId}/contacts/${contactId}`, payload)
      await this.fetchCustomers()
    },
    async deleteContact(customerId, contactId) {
      await api.delete(`/customers/${customerId}/contacts/${contactId}`)
      await this.fetchCustomers()
    },

    async createFollowUp(customerId, payload) {
      await api.post(`/customers/${customerId}/followups`, payload)
      await this.fetchCustomers()
    },
    async updateFollowUp(customerId, fuId, payload) {
      await api.put(`/customers/${customerId}/followups/${fuId}`, payload)
      await this.fetchCustomers()
    },
    async deleteFollowUp(customerId, fuId) {
      await api.delete(`/customers/${customerId}/followups/${fuId}`)
      await this.fetchCustomers()
    },

    async fetchAuditLogs(params = {}) {
      const query = new URLSearchParams()
      if (params.limit) query.set('limit', params.limit)
      if (params.offset) query.set('offset', params.offset)
      if (params.userId) query.set('userId', params.userId)
      if (params.action) query.set('action', params.action)
      if (params.method) query.set('method', params.method)
      if (params.path) query.set('path', params.path)
      if (params.resource) query.set('resource', params.resource)
      if (params.status) query.set('status', params.status)
      if (params.startTime) query.set('startTime', params.startTime)
      if (params.endTime) query.set('endTime', params.endTime)
      const res = await api.get(`/admin/audit-logs?${query.toString()}`)
      return this._unwrap(res)
    },

    // ── Bid Project Actions ──
    async fetchBidProjects() {
      const res = await api.get('/bid-projects')
      this.bidProjects = this._unwrap(res)
    },
    async createBidProject(payload) {
      const res = await api.post('/bid-projects', payload)
      await this.fetchBidProjects()
      return this._unwrap(res)
    },
    async updateBidProject(id, payload) {
      await api.put(`/bid-projects/${id}`, payload)
      await this.fetchBidProjects()
    },
    async deleteBidProject(id) {
      await api.delete(`/bid-projects/${id}`)
      await this.fetchBidProjects()
    },
    async fetchBidDocuments(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/documents`)
      return this._unwrap(res)
    },
    async createBidDocument(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/documents`, payload)
      return this._unwrap(res)
    },
    async deleteBidDocument(bidId, docId) {
      await api.delete(`/bid-projects/${bidId}/documents/${docId}`)
    },
    async fetchBidCompetitors(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/competitors`)
      return this._unwrap(res)
    },
    async createBidCompetitor(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/competitors`, payload)
      return this._unwrap(res)
    },
    async fetchBidReviews(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/reviews`)
      return this._unwrap(res)
    },
    async createBidReview(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/reviews`, payload)
      return this._unwrap(res)
    },
    async fetchBidGuarantees(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/guarantees`)
      return this._unwrap(res)
    },
    async createBidGuarantee(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/guarantees`, payload)
      return this._unwrap(res)
    },
    async updateBidGuarantee(bidId, gid, payload) {
      await api.put(`/bid-projects/${bidId}/guarantees/${gid}`, payload)
    },
    async fetchBidOpeningRecords(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/opening-records`)
      return this._unwrap(res)
    },
    async createBidOpeningRecord(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/opening-records`, payload)
      return this._unwrap(res)
    },
    // ── 阶段七补强：分工/答疑/应标矩阵/状态机/决策审批 ──
    async fetchBidTasks(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/tasks`)
      return this._unwrap(res)
    },
    async createBidTask(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/tasks`, payload)
      return this._unwrap(res)
    },
    async updateBidTask(tid, payload) {
      await api.put(`/bid-tasks/${tid}`, payload)
    },
    async deleteBidTask(tid) {
      await api.delete(`/bid-tasks/${tid}`)
    },
    async fetchBidQuestions(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/questions`)
      return this._unwrap(res)
    },
    async createBidQuestion(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/questions`, payload)
      return this._unwrap(res)
    },
    async updateBidQuestion(qid, payload) {
      await api.put(`/bid-questions/${qid}`, payload)
    },
    async deleteBidQuestion(qid) {
      await api.delete(`/bid-questions/${qid}`)
    },
    async fetchBidResponseItems(bidId) {
      const res = await api.get(`/bid-projects/${bidId}/response-items`)
      return this._unwrap(res)
    },
    async createBidResponseItem(bidId, payload) {
      const res = await api.post(`/bid-projects/${bidId}/response-items`, payload)
      return this._unwrap(res)
    },
    async updateBidResponseItem(rid, payload) {
      await api.put(`/bid-response-items/${rid}`, payload)
    },
    async deleteBidResponseItem(rid) {
      await api.delete(`/bid-response-items/${rid}`)
    },
    async advanceBid(id, payload) {
      await api.post(`/bid-projects/${id}/advance`, payload || {})
    },
    async submitBidDecision(id) {
      const res = await api.post(`/bid-projects/${id}/submit-decision`)
      return this._unwrap(res)
    },
    async fetchBidStats() {
      const res = await api.get('/insights/bid-stats')
      return this._unwrap(res)
    },

    // ── Qualifications (资质证件) ──
    async fetchQualifications() {
      const res = await api.get('/qualifications')
      return this._unwrap(res)
    },
    async createQualification(payload) {
      const res = await api.post('/qualifications', payload)
      return this._unwrap(res)
    },
    async updateQualification(id, payload) {
      await api.put(`/qualifications/${id}`, payload)
    },
    async deleteQualification(id) {
      await api.delete(`/qualifications/${id}`)
    },

    // ── Project Actions ──
    async fetchProjects() {
      const res = await api.get('/projects')
      this.projects = this._unwrap(res)
    },
    async createProject(payload) {
      const res = await api.post('/projects', payload)
      await this.fetchProjects()
      return this._unwrap(res)
    },
    async updateProject(id, payload) {
      await api.put(`/projects/${id}`, payload)
      await this.fetchProjects()
    },
    async deleteProject(id) {
      await api.delete(`/projects/${id}`)
      await this.fetchProjects()
    },
    async fetchProjectMembers(projectId) {
      const res = await api.get(`/projects/${projectId}/members`)
      return this._unwrap(res)
    },
    async fetchProjectTasks(projectId) {
      const res = await api.get(`/projects/${projectId}/tasks`)
      return this._unwrap(res)
    },
    async createProjectTask(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/tasks`, payload)
      return this._unwrap(res)
    },
    async updateProjectTask(projectId, taskId, payload) {
      await api.put(`/projects/${projectId}/tasks/${taskId}`, payload)
    },
    async fetchProjectMilestones(projectId) {
      const res = await api.get(`/projects/${projectId}/milestones`)
      return this._unwrap(res)
    },
    async fetchProjectRisks(projectId) {
      const res = await api.get(`/projects/${projectId}/risks`)
      return this._unwrap(res)
    },
    async createProjectRisk(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/risks`, payload)
      return this._unwrap(res)
    },
    async fetchProjectIssues(projectId) {
      const res = await api.get(`/projects/${projectId}/issues`)
      return this._unwrap(res)
    },
    async fetchProjectDeliverables(projectId) {
      const res = await api.get(`/projects/${projectId}/deliverables`)
      return this._unwrap(res)
    },
    async fetchProjectDocuments(projectId) {
      const res = await api.get(`/projects/${projectId}/documents`)
      return this._unwrap(res)
    },

    // ── Order Actions ──
    async fetchOrders(contractId) {
      const url = contractId ? `/contracts/${contractId}/orders` : '/contracts/all/orders'
      const res = await api.get(url)
      this.orders = this._unwrap(res)
    },
    async createOrder(contractId, payload) {
      const res = await api.post(`/contracts/${contractId}/orders`, payload)
      return this._unwrap(res)
    },
    async updateOrder(id, payload) {
      await api.put(`/orders/${id}`, payload)
    },
    async fetchOrderItems(orderId) {
      const res = await api.get(`/orders/${orderId}/items`)
      return this._unwrap(res)
    },

    // ── Invoice & Payment Actions ──
    async fetchInvoices(customerId) {
      const url = customerId ? `/invoices?customerId=${customerId}` : '/invoices'
      const res = await api.get(url)
      return this._unwrap(res)
    },
    async createInvoice(payload) {
      const res = await api.post('/invoices', payload)
      return this._unwrap(res)
    },
    async fetchPaymentRecords(contractId) {
      const res = await api.get(`/contracts/${contractId}/payments`)
      return this._unwrap(res)
    },
    async fetchAccountsReceivable(customerId) {
      const url = customerId ? `/accounts-receivable?customerId=${customerId}` : '/accounts-receivable'
      const res = await api.get(url)
      return this._unwrap(res)
    },

    // ── Support Ticket Actions ──
    async fetchSupportTickets(customerId) {
      const url = customerId ? `/customers/${customerId}/support-tickets` : '/customers/all/support-tickets'
      const res = await api.get(url)
      this.supportTickets = this._unwrap(res)
    },
    async createSupportTicket(customerId, payload) {
      const res = await api.post(`/customers/${customerId}/support-tickets`, payload)
      return this._unwrap(res)
    },
    async updateSupportTicket(id, payload) {
      await api.put(`/support-tickets/${id}`, payload)
    },

    // ── Renewal & Expansion Actions ──
    async fetchRenewalOpportunities() {
      const res = await api.get('/renewal-opportunities')
      this.renewalOpportunities = this._unwrap(res)
    },
    async createRenewalOpportunity(payload) {
      const res = await api.post('/renewal-opportunities', payload)
      await this.fetchRenewalOpportunities()
      return this._unwrap(res)
    },
    async updateRenewalOpportunity(id, payload) {
      await api.put(`/renewal-opportunities/${id}`, payload)
      await this.fetchRenewalOpportunities()
    },
    async deleteRenewalOpportunity(id) {
      await api.delete(`/renewal-opportunities/${id}`)
      await this.fetchRenewalOpportunities()
    },

    // ── Support Tickets (additional) ──
    async deleteSupportTicket(id) {
      await api.delete(`/support-tickets/${id}`)
    },

    // ── Upsell Opportunities ──
    async fetchUpsellOpportunities(customerId) {
      const url = customerId ? `/customers/${customerId}/upsell-opportunities` : '/upsell-opportunities'
      const res = await api.get(url)
      return this._unwrap(res)
    },
    async createUpsellOpportunity(payload) {
      const res = await api.post('/upsell-opportunities', payload)
      return this._unwrap(res)
    },
    async updateUpsellOpportunity(id, payload) {
      await api.put(`/upsell-opportunities/${id}`, payload)
    },
    async deleteUpsellOpportunity(id) {
      await api.delete(`/upsell-opportunities/${id}`)
    },

    // ── Cross-Sell Opportunities ──
    async fetchCrossSellOpportunities(customerId) {
      const url = customerId ? `/customers/${customerId}/cross-sell-opportunities` : '/cross-sell-opportunities'
      const res = await api.get(url)
      return this._unwrap(res)
    },
    async createCrossSellOpportunity(payload) {
      const res = await api.post('/cross-sell-opportunities', payload)
      return this._unwrap(res)
    },
    async updateCrossSellOpportunity(id, payload) {
      await api.put(`/cross-sell-opportunities/${id}`, payload)
    },
    async deleteCrossSellOpportunity(id) {
      await api.delete(`/cross-sell-opportunities/${id}`)
    },

    // ── Wallet Share Analyses ──
    async fetchWalletShareAnalyses(customerId) {
      const url = customerId ? `/customers/${customerId}/wallet-share-analyses` : '/wallet-share-analyses'
      const res = await api.get(url)
      return this._unwrap(res)
    },
    async createWalletShareAnalysis(payload) {
      const res = await api.post('/wallet-share-analyses', payload)
      return this._unwrap(res)
    },
    async updateWalletShareAnalysis(id, payload) {
      await api.put(`/wallet-share-analyses/${id}`, payload)
    },

    // ── Customer Expansion Records ──
    async fetchCustomerExpansionRecords(customerId) {
      const url = customerId ? `/customers/${customerId}/expansion-records` : '/customer-expansion-records'
      const res = await api.get(url)
      return this._unwrap(res)
    },
    async createCustomerExpansionRecord(payload) {
      const res = await api.post('/customer-expansion-records', payload)
      return this._unwrap(res)
    },
    async updateCustomerExpansionRecord(id, payload) {
      await api.put(`/customer-expansion-records/${id}`, payload)
    },
    async deleteCustomerExpansionRecord(id) {
      await api.delete(`/customer-expansion-records/${id}`)
    },

    // ── Knowledge Base ──
    async fetchKBArticles(category) {
      const url = category ? `/knowledge-base?category=${category}` : '/knowledge-base'
      const res = await api.get(url)
      return this._unwrap(res)
    },

    // ── SLA Configs ──
    async fetchSLAConfigs() {
      const res = await api.get('/sla-configs')
      return this._unwrap(res)
    },
    async createSlaConfig(payload) {
      const res = await api.post('/sla-configs', payload)
      return this._unwrap(res)
    },
    async updateSlaConfig(id, payload) {
      await api.put(`/sla-configs/${id}`, payload)
    },
    async deleteSlaConfig(id) {
      await api.delete(`/sla-configs/${id}`)
    },
    async fetchTickets(params) {
      const url = params ? `/support-tickets?${new URLSearchParams(params)}` : '/support-tickets'
      const res = await api.get(url)
      return this._unwrap(res)
    },

    // ── Message Channels (Notification) ──
    async fetchMessageChannels() {
      const res = await api.get('/message-channels')
      return this._unwrap(res)
    },
    async createMessageChannel(payload) {
      const res = await api.post('/message-channels', payload)
      return this._unwrap(res)
    },
    async updateMessageChannel(id, payload) {
      await api.put(`/message-channels/${id}`, payload)
    },
    async deleteMessageChannel(id) {
      await api.delete(`/message-channels/${id}`)
    },
    async testMessageChannel(id) {
      const res = await api.post(`/message-channels/${id}/test`)
      return this._unwrap(res)
    },

    // ═══════════════════════════════════════════════
    // Batch A-F: 贯穿性管理实践 — 22个模块的 CRUD actions
    // ═══════════════════════════════════════════════

    // ── Weekly Reports (PRAC-01) ──
    async fetchWeeklyReports(projectId) {
      const res = await api.get(`/projects/${projectId}/weekly-reports`)
      return this._unwrap(res)
    },
    async autoGenerateWeeklyReport(projectId) {
      const res = await api.get(`/projects/${projectId}/weekly-reports/auto`)
      return this._unwrap(res)
    },
    async createWeeklyReport(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/weekly-reports`, payload)
      return this._unwrap(res)
    },
    async updateWeeklyReport(reportId, payload) {
      await api.put(`/weekly-reports/${reportId}`, payload)
    },
    async deleteWeeklyReport(reportId) {
      await api.delete(`/weekly-reports/${reportId}`)
    },
    async submitWeeklyReport(reportId) {
      await api.post(`/weekly-reports/${reportId}/submit`)
    },

    // ── Monthly Reports (PRAC-02) ──
    async fetchMonthlyReports(projectId) {
      const res = await api.get(`/projects/${projectId}/monthly-reports`)
      return this._unwrap(res)
    },
    async autoGenerateMonthlyReport(projectId) {
      const res = await api.get(`/projects/${projectId}/monthly-reports/auto`)
      return this._unwrap(res)
    },
    async createMonthlyReport(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/monthly-reports`, payload)
      return this._unwrap(res)
    },
    async updateMonthlyReport(reportId, payload) {
      await api.put(`/monthly-reports/${reportId}`, payload)
    },
    async deleteMonthlyReport(reportId) {
      await api.delete(`/monthly-reports/${reportId}`)
    },
    async submitMonthlyReport(reportId) {
      await api.post(`/monthly-reports/${reportId}/submit`)
    },

    // ── Meetings (PRAC-04) ──
    async fetchMeetings(projectId) {
      const res = await api.get(`/projects/${projectId}/meetings`)
      return this._unwrap(res)
    },
    async createMeeting(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/meetings`, payload)
      return this._unwrap(res)
    },
    async updateMeeting(meetingId, payload) {
      await api.put(`/meetings/${meetingId}`, payload)
    },
    async deleteMeeting(meetingId) {
      await api.delete(`/meetings/${meetingId}`)
    },

    // ── Action Items (PRAC-04) ──
    async fetchActionItems(projectId) {
      const res = await api.get(`/projects/${projectId}/action-items`)
      return this._unwrap(res)
    },
    async fetchMeetingActionItems(meetingId) {
      const res = await api.get(`/meetings/${meetingId}/action-items`)
      return this._unwrap(res)
    },
    async createActionItem(meetingId, payload) {
      const res = await api.post(`/meetings/${meetingId}/action-items`, payload)
      return this._unwrap(res)
    },
    async updateActionItem(itemId, payload) {
      await api.put(`/action-items/${itemId}`, payload)
    },
    async deleteActionItem(itemId) {
      await api.delete(`/action-items/${itemId}`)
    },
    async fetchActionItemStats(projectId) {
      const res = await api.get(`/projects/${projectId}/action-items/stats`)
      return this._unwrap(res)
    },

    // ── Communication Plans (PRAC-11) ──
    async fetchCommunicationPlans(projectId) {
      const res = await api.get(`/projects/${projectId}/communication-plans`)
      return this._unwrap(res)
    },
    async createCommunicationPlan(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/communication-plans`, payload)
      return this._unwrap(res)
    },
    async updateCommunicationPlan(planId, payload) {
      await api.put(`/communication-plans/${planId}`, payload)
    },
    async deleteCommunicationPlan(planId) {
      await api.delete(`/communication-plans/${planId}`)
    },

    // ── Communication Records (PRAC-11) ──
    async fetchCommunicationRecords(projectId) {
      const res = await api.get(`/projects/${projectId}/communication-records`)
      return this._unwrap(res)
    },
    async createCommunicationRecord(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/communication-records`, payload)
      return this._unwrap(res)
    },
    async updateCommunicationRecord(recordId, payload) {
      await api.put(`/communication-records/${recordId}`, payload)
    },
    async deleteCommunicationRecord(recordId) {
      await api.delete(`/communication-records/${recordId}`)
    },

    // ── Cost Budgets (PRAC-09) ──
    async fetchCostBudgets(projectId) {
      const res = await api.get(`/projects/${projectId}/cost-budgets`)
      return this._unwrap(res)
    },
    async createCostBudget(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/cost-budgets`, payload)
      return this._unwrap(res)
    },
    async updateCostBudget(budgetId, payload) {
      await api.put(`/cost-budgets/${budgetId}`, payload)
    },
    async deleteCostBudget(budgetId) {
      await api.delete(`/cost-budgets/${budgetId}`)
    },

    // ── Cost Entries (PRAC-09) ──
    async fetchCostEntries(projectId) {
      const res = await api.get(`/projects/${projectId}/cost-entries`)
      return this._unwrap(res)
    },
    async createCostEntry(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/cost-entries`, payload)
      return this._unwrap(res)
    },
    async updateCostEntry(entryId, payload) {
      await api.put(`/cost-entries/${entryId}`, payload)
    },
    async deleteCostEntry(entryId) {
      await api.delete(`/cost-entries/${entryId}`)
    },
    async fetchEVM(projectId) {
      const res = await api.get(`/projects/${projectId}/evm`)
      return this._unwrap(res)
    },

    // ── Quality Checklists (PRAC-08) ──
    async fetchQualityChecklists(projectId) {
      const res = await api.get(`/projects/${projectId}/quality-checklists`)
      return this._unwrap(res)
    },
    async createQualityChecklist(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/quality-checklists`, payload)
      return this._unwrap(res)
    },
    async updateQualityChecklist(checklistId, payload) {
      await api.put(`/quality-checklists/${checklistId}`, payload)
    },
    async deleteQualityChecklist(checklistId) {
      await api.delete(`/quality-checklists/${checklistId}`)
    },

    // ── Stage Gate Checks (PRAC-08) ──
    async fetchStageGateChecks(projectId) {
      const res = await api.get(`/projects/${projectId}/stage-gate-checks`)
      return this._unwrap(res)
    },
    async createStageGateCheck(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/stage-gate-checks`, payload)
      return this._unwrap(res)
    },
    async updateStageGateCheck(checkId, payload) {
      await api.put(`/stage-gate-checks/${checkId}`, payload)
    },
    async deleteStageGateCheck(checkId) {
      await api.delete(`/stage-gate-checks/${checkId}`)
    },
    async approveStageGateQA(checkId) {
      await api.put(`/stage-gate-checks/${checkId}/qa-approve`)
    },
    async approveStageGatePM(checkId) {
      await api.put(`/stage-gate-checks/${checkId}/pm-approve`)
    },

    // ── Quality Metrics (PRAC-08) ──
    async fetchQualityMetrics(projectId) {
      const res = await api.get(`/projects/${projectId}/quality-metrics`)
      return this._unwrap(res)
    },
    async createQualityMetric(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/quality-metrics`, payload)
      return this._unwrap(res)
    },
    async updateQualityMetric(metricId, payload) {
      await api.put(`/quality-metrics/${metricId}`, payload)
    },
    async deleteQualityMetric(metricId) {
      await api.delete(`/quality-metrics/${metricId}`)
    },

    // ── Change Impact Analysis (PRAC-07) ──
    async fetchChangeImpactAnalysis(changeId) {
      const res = await api.get(`/changes/${changeId}/impact-analysis`)
      return this._unwrap(res)
    },
    async createChangeImpactAnalysis(changeId, payload) {
      const res = await api.post(`/changes/${changeId}/impact-analysis`, payload)
      return this._unwrap(res)
    },
    async updateChangeImpactAnalysis(analysisId, payload) {
      await api.put(`/impact-analyses/${analysisId}`, payload)
    },
    async deleteChangeImpactAnalysis(analysisId) {
      await api.delete(`/impact-analyses/${analysisId}`)
    },

    // ── CCB Approval Records (PRAC-07) ──
    async fetchCCBRecords(changeId) {
      const res = await api.get(`/changes/${changeId}/ccb-records`)
      return this._unwrap(res)
    },
    async createCCBRecord(changeId, payload) {
      const res = await api.post(`/changes/${changeId}/ccb-records`, payload)
      return this._unwrap(res)
    },
    async updateCCBRecord(recordId, payload) {
      await api.put(`/ccb-records/${recordId}`, payload)
    },
    async deleteCCBRecord(recordId) {
      await api.delete(`/ccb-records/${recordId}`)
    },

    // ── Change Implementation Tasks (PRAC-07) ──
    async fetchChangeImplTasks(changeId) {
      const res = await api.get(`/changes/${changeId}/implementation-tasks`)
      return this._unwrap(res)
    },
    async createChangeImplTask(changeId, payload) {
      const res = await api.post(`/changes/${changeId}/implementation-tasks`, payload)
      return this._unwrap(res)
    },
    async updateChangeImplTask(taskId, payload) {
      await api.put(`/implementation-tasks/${taskId}`, payload)
    },
    async deleteChangeImplTask(taskId) {
      await api.delete(`/implementation-tasks/${taskId}`)
    },

    // ── Resource Allocations (PRAC-12) ──
    async fetchResourceAllocations(projectId) {
      const res = await api.get(`/projects/${projectId}/resource-allocations`)
      return this._unwrap(res)
    },
    async createResourceAllocation(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/resource-allocations`, payload)
      return this._unwrap(res)
    },
    async updateResourceAllocation(allocId, payload) {
      await api.put(`/resource-allocations/${allocId}`, payload)
    },
    async deleteResourceAllocation(allocId) {
      await api.delete(`/resource-allocations/${allocId}`)
    },
    async fetchResourceUtilization(userId) {
      const res = await api.get(`/users/${userId}/resource-utilization`)
      return this._unwrap(res)
    },

    // ── Resource Calendars (PRAC-12) ──
    async fetchResourceCalendar(userId) {
      const res = await api.get(`/users/${userId}/resource-calendar`)
      return this._unwrap(res)
    },
    async createResourceCalendar(userId, payload) {
      const res = await api.post(`/users/${userId}/resource-calendar`, payload)
      return this._unwrap(res)
    },
    async updateResourceCalendar(calId, payload) {
      await api.put(`/resource-calendar/${calId}`, payload)
    },
    async deleteResourceCalendar(calId) {
      await api.delete(`/resource-calendar/${calId}`)
    },

    // ── Skill Matrices (PRAC-12) ──
    async fetchSkillMatrix(userId) {
      const res = await api.get(`/users/${userId}/skills`)
      return this._unwrap(res)
    },
    async fetchSkillsByCategory(category) {
      const res = await api.get(`/skills/category/${category}`)
      return this._unwrap(res)
    },
    async createSkill(userId, payload) {
      const res = await api.post(`/users/${userId}/skills`, payload)
      return this._unwrap(res)
    },
    async updateSkill(skillId, payload) {
      await api.put(`/skills/${skillId}`, payload)
    },
    async deleteSkill(skillId) {
      await api.delete(`/skills/${skillId}`)
    },

    // ── Document Templates (PRAC-10) ──
    async fetchDocumentTemplates() {
      const res = await api.get('/document-templates')
      return this._unwrap(res)
    },
    async createDocumentTemplate(payload) {
      const res = await api.post('/document-templates', payload)
      return this._unwrap(res)
    },
    async updateDocumentTemplate(templateId, payload) {
      await api.put(`/document-templates/${templateId}`, payload)
    },
    async deleteDocumentTemplate(templateId) {
      await api.delete(`/document-templates/${templateId}`)
    },

    // ── Case Studies (PRAC-03) ──
    async fetchCaseStudies() {
      const res = await api.get('/case-studies')
      return this._unwrap(res)
    },
    async createCaseStudy(payload) {
      const res = await api.post('/case-studies', payload)
      return this._unwrap(res)
    },
    async updateCaseStudy(caseId, payload) {
      await api.put(`/case-studies/${caseId}`, payload)
    },
    async deleteCaseStudy(caseId) {
      await api.delete(`/case-studies/${caseId}`)
    },

    // ── Lessons Learned (PRAC-03) ──
    async fetchLessonsLearned(projectId) {
      const res = await api.get(`/projects/${projectId}/lessons-learned`)
      return this._unwrap(res)
    },
    async createLessonsLearned(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/lessons-learned`, payload)
      return this._unwrap(res)
    },
    async updateLessonsLearned(lessonId, payload) {
      await api.put(`/lessons-learned/${lessonId}`, payload)
    },
    async deleteLessonsLearned(lessonId) {
      await api.delete(`/lessons-learned/${lessonId}`)
    },

    // ── Performance Reviews ──
    async fetchPerformanceReviews(projectId) {
      const res = await api.get(`/projects/${projectId}/performance-reviews`)
      return this._unwrap(res)
    },
    async createPerformanceReview(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/performance-reviews`, payload)
      return this._unwrap(res)
    },
    async updatePerformanceReview(reviewId, payload) {
      await api.put(`/performance-reviews/${reviewId}`, payload)
    },
    async deletePerformanceReview(reviewId) {
      await api.delete(`/performance-reviews/${reviewId}`)
    },

    // ── Product Catalog ──
    async fetchProducts(params = {}) {
      const res = await api.get('/products', { params })
      return this._unwrap(res)
    },
    async fetchProduct(productId) {
      const res = await api.get(`/products/${productId}`)
      return this._unwrap(res)
    },
    async createProduct(payload) {
      const res = await api.post('/products', payload)
      return this._unwrap(res)
    },
    async updateProduct(productId, payload) {
      await api.put(`/products/${productId}`, payload)
    },
    async deleteProduct(productId) {
      await api.delete(`/products/${productId}`)
    },

    // ── P1: AI 能力集成基础层 ──
    async fetchAIProviders() { const res = await api.get('/ai-providers'); return this._unwrap(res) },
    async createAIProvider(payload) { const res = await api.post('/ai-providers', payload); return this._unwrap(res) },
    async updateAIProvider(id, payload) { await api.put(`/ai-providers/${id}`, payload) },
    async deleteAIProvider(id) { await api.delete(`/ai-providers/${id}`) },
    async fetchAITasks(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/ai-tasks?${q}`); return this._unwrap(res)
    },
    async createAITask(payload) { const res = await api.post('/ai-tasks', payload); return this._unwrap(res) },

    // ── Sprint12 AI 能力 API ──
    async aiKnowledgeQA(question) { const res = await api.post('/ai/knowledge-qa', { question }); return this._unwrap(res) },
    async aiClassifyTicket(ticketId) { const res = await api.post(`/support-tickets/${ticketId}/classify`); return this._unwrap(res) },
    async aiAutoSchedule(projectId) { const res = await api.post(`/projects/${projectId}/ai-schedule`); return this._unwrap(res) },
    async aiCollectionScript(dunningId) { const res = await api.post(`/dunning-records/${dunningId}/ai-script`); return this._unwrap(res) },
    async aiPredictBadDebt(arId) { const res = await api.post(`/ar/${arId}/ai-bad-debt`); return this._unwrap(res) },
    async aiPredictChurn(customerId) { const res = await api.post(`/customers/${customerId}/ai-churn`); return this._unwrap(res) },
    async aiPredictCLV(customerId) { const res = await api.post(`/customers/${customerId}/ai-clv`); return this._unwrap(res) },
    async aiGenerateCase(customerId) { const res = await api.post('/cases/ai-generate', { customerId }); return this._unwrap(res) },
    async aiCheckOrder(orderId) { const res = await api.post(`/orders/${orderId}/ai-check`); return this._unwrap(res) },
    async aiImpactAnalysis(contractId) { const res = await api.post(`/contracts/${contractId}/impact-analysis`); return this._unwrap(res) },
    async validateTaxNumber(customerId, taxNumber, companyName) { const res = await api.post(`/customers/${customerId}/validate-tax-number`, { taxNumber, companyName }); return this._unwrap(res) },

    // ── P2: 项目管理核心增强 ──
    async fetchProjectWBS(projectId) { const res = await api.get(`/projects/${projectId}/wbs`); return this._unwrap(res) },
    async createWBSNode(projectId, payload) { const res = await api.post(`/projects/${projectId}/wbs`, payload); return this._unwrap(res) },
    async updateWBSNode(wbsId, payload) { await api.put(`/wbs/${wbsId}`, payload) },
    async deleteWBSNode(wbsId) { await api.delete(`/wbs/${wbsId}`) },
    async fetchTaskDependencies(projectId) { const res = await api.get(`/projects/${projectId}/task-dependencies`); return this._unwrap(res) },
    async createTaskDependency(projectId, payload) { const res = await api.post(`/projects/${projectId}/task-dependencies`, payload); return this._unwrap(res) },
    async deleteTaskDependency(depId) { await api.delete(`/task-dependencies/${depId}`) },
    async fetchProjectInitiation(projectId) { const res = await api.get(`/projects/${projectId}/initiation`); return this._unwrap(res) },
    async createProjectInitiation(projectId, payload) { const res = await api.post(`/projects/${projectId}/initiation`, payload); return this._unwrap(res) },
    async updateProjectInitiation(projectId, payload) { await api.put(`/projects/${projectId}/initiation`, payload) },
    async submitProjectInitiation(projectId) { await api.post(`/projects/${projectId}/initiation/submit`) },
    async approveProjectInitiation(projectId, comment) { await api.post(`/projects/${projectId}/initiation/approve`, { comment }) },

    // ── P3: 通知与消息系统 ──
    async fetchNotifications(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/notifications?${q}`); return this._unwrap(res)
    },
    async fetchUnreadCount() { const res = await api.get('/notifications/unread-count'); return this._unwrap(res) },
    async markNotificationRead(notifId) { await api.put(`/notifications/${notifId}/read`) },
    async markAllNotificationsRead() { await api.put('/notifications/read-all') },
    async deleteNotification(notifId) { await api.delete(`/notifications/${notifId}`) },
    async fetchNotificationTemplates(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/notification-templates?${q}`); return this._unwrap(res)
    },
    async createNotificationTemplate(payload) { const res = await api.post('/notification-templates', payload); return this._unwrap(res) },
    async updateNotificationTemplate(id, payload) { await api.put(`/notification-templates/${id}`, payload) },
    async deleteNotificationTemplate(id) { await api.delete(`/notification-templates/${id}`) },
    async fetchNotificationRules(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/notification-rules?${q}`); return this._unwrap(res)
    },
    async createNotificationRule(payload) { const res = await api.post('/notification-rules', payload); return this._unwrap(res) },
    async updateNotificationRule(id, payload) { await api.put(`/notification-rules/${id}`, payload) },
    async deleteNotificationRule(id) { await api.delete(`/notification-rules/${id}`) },

    // ── P4: 销售目标与绩效 ──
    async fetchSalesTargets(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/sales-targets?${q}`); return this._unwrap(res)
    },
    async createSalesTarget(payload) { const res = await api.post('/sales-targets', payload); return this._unwrap(res) },
    async updateSalesTarget(id, payload) { await api.put(`/sales-targets/${id}`, payload) },
    async deleteSalesTarget(id) { await api.delete(`/sales-targets/${id}`) },
    async fetchSalesPerformances(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/sales-performances?${q}`); return this._unwrap(res)
    },
    async createSalesPerformance(payload) { const res = await api.post('/sales-performances', payload); return this._unwrap(res) },
    async updateSalesPerformance(id, payload) { await api.put(`/sales-performances/${id}`, payload) },
    async deleteSalesPerformance(id) { await api.delete(`/sales-performances/${id}`) },
    async fetchSalesRanking(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/sales-ranking?${q}`); return this._unwrap(res)
    },

    // ── 阶段三补强：客户团队(#58)/CLV(#80)/分群(#82)/流失预警(#84) ──
    async fetchCustomerTeam(customerId) {
      const res = await api.get(`/customers/${customerId}/team`); return this._unwrap(res)
    },
    async addCustomerTeamMember(customerId, payload) {
      const res = await api.post(`/customers/${customerId}/team`, payload); return this._unwrap(res)
    },
    async removeCustomerTeamMember(customerId, memberId) {
      await api.delete(`/customers/${customerId}/team/${memberId}`)
    },
    async getCustomerValue(customerId) {
      const res = await api.get(`/customers/${customerId}/value`); return this._unwrap(res)
    },
    async fetchCustomerValueRanking(limit = 20) {
      const res = await api.get(`/customer-value-ranking?limit=${limit}`); return this._unwrap(res)
    },
    async fetchCustomerChurnAlerts() {
      const res = await api.get('/customer-churn-alerts'); return this._unwrap(res)
    },
    async refreshCustomerChurn(customerId) {
      const res = await api.post(`/customers/${customerId}/refresh-churn`); return this._unwrap(res)
    },
    async fetchCustomerSegments() {
      const res = await api.get('/customer-segments'); return this._unwrap(res)
    },
    async createCustomerSegment(payload) {
      const res = await api.post('/customer-segments', payload); return this._unwrap(res)
    },
    async updateCustomerSegment(id, payload) {
      const res = await api.put(`/customer-segments/${id}`, payload); return this._unwrap(res)
    },
    async deleteCustomerSegment(id) { await api.delete(`/customer-segments/${id}`) },
    async fetchSegmentMembers(id) {
      const res = await api.get(`/customer-segments/${id}/members`); return this._unwrap(res)
    },

    // ── 阶段四补强：查重(#94)/价值(#103)/任务(#111)/伙伴(#119)/作战地图(#121)/资源(#117/#118) ──
    async checkOpportunityDuplicate(customerId, name) {
      const q = new URLSearchParams({ customerId, name }).toString()
      const res = await api.get(`/opportunities/check/duplicate?${q}`); return this._unwrap(res)
    },
    async createOpportunityWithCheck(payload) {
      // 后端查重命中返回 409 + duplicates；force=true 时跳过查重
      try {
        const res = await api.post('/opportunities', payload)
        await this.fetchOpportunities()
        return { ok: true, data: this._unwrap(res) }
      } catch (e) {
        const body = e?.response?.data
        if (e?.response?.status === 409 && body?.duplicates) {
          return { ok: false, duplicates: body.duplicates }
        }
        throw e
      }
    },
    async saveOpportunityValueAssessment(id, payload) {
      const res = await api.post(`/opportunities/${id}/value-assessment`, payload)
      await this.fetchOpportunities()
      return this._unwrap(res)
    },
    async fetchBattleMap(oppId) {
      const res = await api.get(`/opportunities/${oppId}/battle-map`); return this._unwrap(res)
    },
    async updateBattleMap(oppId, payload) {
      await api.put(`/opportunities/${oppId}/battle-map`, payload)
    },
    async assignOppResource(oppId, resourceId, payload) {
      await api.post(`/opportunities/${oppId}/resources/${resourceId}/assign`, payload)
    },
    async releaseOppResource(oppId, resourceId, payload) {
      await api.post(`/opportunities/${oppId}/resources/${resourceId}/release`, payload || {})
    },
    async fetchActionTasks(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/action-tasks?${q}`); return this._unwrap(res)
    },
    async createActionTask(payload) {
      const res = await api.post('/action-tasks', payload); return this._unwrap(res)
    },
    async updateActionTask(id, payload) { await api.put(`/action-tasks/${id}`, payload) },
    async completeActionTask(id, result) { await api.post(`/action-tasks/${id}/complete`, { result }) },
    async deleteActionTask(id) { await api.delete(`/action-tasks/${id}`) },
    async fetchPartners(status = '') {
      const q = status ? `?status=${status}` : ''
      const res = await api.get(`/partners${q}`); return this._unwrap(res)
    },
    async fetchPartnerDetail(id) {
      const res = await api.get(`/partners/${id}`); return this._unwrap(res)
    },
    async createPartner(payload) {
      const res = await api.post('/partners', payload); return this._unwrap(res)
    },
    async updatePartner(id, payload) { await api.put(`/partners/${id}`, payload) },
    async deletePartner(id) { await api.delete(`/partners/${id}`) },
    async fetchPartnerCommissions(id) {
      const res = await api.get(`/partners/${id}/commissions`); return this._unwrap(res)
    },
    async markCommissionPaid(id) { await api.post(`/partner-commissions/${id}/pay`) },

    // ── 阶段9 剩余事项 API ──
    async calculateBadDebtProvision(period) {
      const res = await api.post('/bad-debt-provisions/calculate', { period })
      return this._unwrap(res)
    },
    async fetchBadDebtProvisions(period) {
      const url = period ? `/bad-debt-provisions?period=${period}` : '/bad-debt-provisions'
      const res = await api.get(url)
      return this._unwrap(res)
    },
    async approveBadDebtProvision(id) {
      await api.post(`/bad-debt-provisions/${id}/approve`)
    },
    async updateOrderShipping(orderId, payload) {
      await api.put(`/orders/${orderId}/shipping`, payload)
    },
    async confirmDelivery(orderId) {
      await api.post(`/orders/${orderId}/confirm-delivery`)
    },
    async fetchShippingItems(orderId) {
      const res = await api.get(`/orders/${orderId}/shipping-items`)
      return this._unwrap(res)
    },
    async closeOrder(orderId, reason) {
      await api.post(`/orders/${orderId}/close`, { reason })
    },
    async updatePaymentEvidence(paymentId, evidenceUrls) {
      await api.put(`/payments/${paymentId}/evidence`, { evidenceUrls })
    },
    async fetchPaymentForecast() {
      const res = await api.get('/ar/payment-forecast')
      return this._unwrap(res)
    },

    // ── 阶段10 剩余：需求管理/测试增强/部署深化/结项/工时/采购 ──
    async fetchProjectRequirements(projectId) {
      const res = await api.get(`/projects/${projectId}/project-requirements`)
      return this._unwrap(res)
    },
    async createProjectRequirement(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/project-requirements`, payload)
      return this._unwrap(res)
    },
    async updateProjectRequirement(id, payload) {
      await api.put(`/project-requirements/${id}`, payload)
    },
    async deleteProjectRequirement(id) {
      await api.delete(`/project-requirements/${id}`)
    },
    async reviewProjectRequirement(id, payload) {
      const res = await api.post(`/project-requirements/${id}/review`, payload)
      return this._unwrap(res)
    },
    async baselineProjectRequirements(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/project-requirements/baseline`, payload)
      return this._unwrap(res)
    },
    async fetchProjectRequirementBaselines(projectId) {
      const res = await api.get(`/projects/${projectId}/project-requirement-baselines`)
      return this._unwrap(res)
    },
    async fetchTraceMatrix(projectId) {
      const res = await api.get(`/projects/${projectId}/trace-matrix`)
      return this._unwrap(res)
    },
    async createProjectTraceLink(payload) {
      const res = await api.post('/project-trace-links', payload)
      return this._unwrap(res)
    },
    async deleteProjectTraceLink(id) {
      await api.delete(`/project-trace-links/${id}`)
    },
    async fetchTestPlans(projectId) {
      const res = await api.get(`/projects/${projectId}/test-plans`)
      return this._unwrap(res)
    },
    async createTestPlan(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/test-plans`, payload)
      return this._unwrap(res)
    },
    async updateTestPlan(id, payload) {
      await api.put(`/test-plans/${id}`, payload)
    },
    async deleteTestPlan(id) {
      await api.delete(`/test-plans/${id}`)
    },
    async fetchTestEnvironments(projectId) {
      const res = await api.get(`/projects/${projectId}/test-environments`)
      return this._unwrap(res)
    },
    async createTestEnvironment(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/test-environments`, payload)
      return this._unwrap(res)
    },
    async updateTestEnvironment(id, payload) {
      await api.put(`/test-environments/${id}`, payload)
    },
    async deleteTestEnvironment(id) {
      await api.delete(`/test-environments/${id}`)
    },
    async fetchTestReports(projectId) {
      const res = await api.get(`/projects/${projectId}/test-reports`)
      return this._unwrap(res)
    },
    async generateTestReport(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/test-reports/generate`, payload)
      return this._unwrap(res)
    },
    async fetchDeployChecklists(projectId) {
      const res = await api.get(`/projects/${projectId}/deploy-checklists`)
      return this._unwrap(res)
    },
    async createDeployChecklist(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/deploy-checklists`, payload)
      return this._unwrap(res)
    },
    async updateDeployChecklist(id, payload) {
      await api.put(`/deploy-checklists/${id}`, payload)
    },
    async deleteDeployChecklist(id) {
      await api.delete(`/deploy-checklists/${id}`)
    },
    async fetchRollbackPlans(projectId) {
      const res = await api.get(`/projects/${projectId}/rollback-plans`)
      return this._unwrap(res)
    },
    async createRollbackPlan(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/rollback-plans`, payload)
      return this._unwrap(res)
    },
    async updateRollbackPlan(id, payload) {
      await api.put(`/rollback-plans/${id}`, payload)
    },
    async fetchProjectClosures(projectId) {
      const res = await api.get(`/projects/${projectId}/closures`)
      return this._unwrap(res)
    },
    async createProjectClosure(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/closures`, payload)
      return this._unwrap(res)
    },
    async updateProjectClosure(id, payload) {
      await api.put(`/closures/${id}`, payload)
    },
    async approveProjectClosure(id) {
      const res = await api.post(`/closures/${id}/approve`)
      return this._unwrap(res)
    },
    async fetchTimeEntries(projectId) {
      const res = await api.get(`/projects/${projectId}/time-entries`)
      return this._unwrap(res)
    },
    async createTimeEntry(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/time-entries`, payload)
      return this._unwrap(res)
    },
    async updateTimeEntry(id, payload) {
      await api.put(`/time-entries/${id}`, payload)
    },
    async deleteTimeEntry(id) {
      await api.delete(`/time-entries/${id}`)
    },
    async approveTimeEntry(id, status) {
      await api.post(`/time-entries/${id}/approve`, { status })
    },
    async fetchTimeSummary(projectId) {
      const res = await api.get(`/projects/${projectId}/time-summary`)
      return this._unwrap(res)
    },
    async fetchProcurements(projectId) {
      const res = await api.get(`/projects/${projectId}/procurements`)
      return this._unwrap(res)
    },
    async createProcurement(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/procurements`, payload)
      return this._unwrap(res)
    },
    async updateProcurement(id, payload) {
      await api.put(`/procurements/${id}`, payload)
    },
    async deleteProcurement(id) {
      await api.delete(`/procurements/${id}`)
    },

    // ── 阶段11：运维交接 ──
    async fetchOpsHandovers(projectId) {
      const res = await api.get(`/projects/${projectId}/ops-handovers`)
      return this._unwrap(res)
    },
    async createOpsHandover(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/ops-handovers`, payload)
      return this._unwrap(res)
    },
    async updateOpsHandover(id, payload) {
      await api.put(`/ops-handovers/${id}`, payload)
    },
    async acceptOpsHandover(id) {
      await api.post(`/ops-handovers/${id}/accept`)
    },
    async fetchOpsHandoverItems(handoverId) {
      const res = await api.get(`/ops-handovers/${handoverId}/items`)
      return this._unwrap(res)
    },
    async updateOpsHandoverItem(itemId, payload) {
      await api.put(`/ops-handover-items/${itemId}`, payload)
    },
    async fetchEmergencyPlans(customerId) {
      const res = await api.get(`/customers/${customerId}/emergency-plans`)
      return this._unwrap(res)
    },
    async createEmergencyPlan(customerId, payload) {
      const res = await api.post(`/customers/${customerId}/emergency-plans`, payload)
      return this._unwrap(res)
    },
    async updateEmergencyPlan(id, payload) {
      await api.put(`/emergency-plans/${id}`, payload)
    },
    async deleteEmergencyPlan(id) {
      await api.delete(`/emergency-plans/${id}`)
    },

    // ── 阶段11：日常运维 ──
    async fetchOperationLogs(projectId) {
      const res = await api.get(`/projects/${projectId}/operation-logs`)
      return this._unwrap(res)
    },
    async createOperationLog(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/operation-logs`, payload)
      return this._unwrap(res)
    },
    async updateOperationLog(id, payload) {
      await api.put(`/operation-logs/${id}`, payload)
    },
    async deleteOperationLog(id) {
      await api.delete(`/operation-logs/${id}`)
    },

    // ── 阶段11：售后变更 ──
    async fetchChangeRequests(customerId) {
      const res = await api.get(`/customers/${customerId}/change-requests`)
      return this._unwrap(res)
    },
    async createChangeRequest(payload) {
      const res = await api.post(`/change-requests`, payload)
      return this._unwrap(res)
    },
    async updateChangeRequest(id, payload) {
      await api.put(`/change-requests/${id}`, payload)
    },

    // ── 阶段11：事故复盘 ──
    async fetchIncidentReports(projectId) {
      const res = await api.get(`/projects/${projectId}/incident-reports`)
      return this._unwrap(res)
    },
    async createIncidentReport(payload) {
      const res = await api.post(`/incident-reports`, payload)
      return this._unwrap(res)
    },
    async updateIncidentReport(id, payload) {
      await api.put(`/incident-reports/${id}`, payload)
    },
    async deleteIncidentReport(id) {
      await api.delete(`/incident-reports/${id}`)
    },

    // ── 阶段11：满意度调查 ──
    async fetchCustomerSurveys(customerId) {
      const res = await api.get(`/customers/${customerId}/surveys`)
      return this._unwrap(res)
    },
    async createCustomerSurvey(customerId, payload) {
      const res = await api.post(`/customers/${customerId}/surveys`, payload)
      return this._unwrap(res)
    },

    // ── 阶段10 增量6：项目空间/交付物移交/关键路径 ──
    async fetchProjectSpace(projectId) {
      const res = await api.get(`/projects/${projectId}/project-space`)
      return this._unwrap(res)
    },
    async fetchDeliverableTransfers(projectId) {
      const res = await api.get(`/projects/${projectId}/deliverable-transfers`)
      return this._unwrap(res)
    },
    async createDeliverableTransfer(projectId, payload) {
      const res = await api.post(`/projects/${projectId}/deliverable-transfers`, payload)
      return this._unwrap(res)
    },
    async updateDeliverableTransfer(id, payload) {
      await api.put(`/deliverable-transfers/${id}`, payload)
    },
    async submitDeliverableTransfer(id) {
      await api.post(`/deliverable-transfers/${id}/submit`)
    },
    async acceptDeliverableTransfer(id) {
      await api.post(`/deliverable-transfers/${id}/accept`)
    },
    async rejectDeliverableTransfer(id, remark) {
      await api.post(`/deliverable-transfers/${id}/reject`, { remark })
    },
    async fetchDeliverableTransferItems(transferId) {
      const res = await api.get(`/deliverable-transfers/${transferId}/items`)
      return this._unwrap(res)
    },
    async updateDeliverableTransferItem(id, payload) {
      await api.put(`/deliverable-transfer-items/${id}`, payload)
    },
    async computeCriticalPath(projectId) {
      const res = await api.post(`/projects/${projectId}/compute-critical-path`)
      return this._unwrap(res)
    },

    // ── Sprint10: AR 趋势/客户维度/过滤/催收效果/续约统计 ──
    async fetchArAgingTrend() {
      const res = await api.get('/ar/aging-trend')
      return this._unwrap(res)
    },
    async fetchArAgingByCustomer() {
      const res = await api.get('/ar/aging-by-customer')
      return this._unwrap(res)
    },
    async fetchInvoicesFiltered(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/invoices/filtered${q ? `?${q}` : ''}`)
      return this._unwrap(res)
    },
    async fetchArFiltered(params = {}) {
      const q = new URLSearchParams(params).toString()
      const res = await api.get(`/ar/filtered${q ? `?${q}` : ''}`)
      return this._unwrap(res)
    },
    async fetchCollectionEffectiveness() {
      const res = await api.get('/ar/collection-effectiveness')
      return this._unwrap(res)
    },
    async fetchRenewalStatsTrend() {
      const res = await api.get('/renewal-opportunities/stats-trend')
      return this._unwrap(res)
    },
    async fetchRenewalStatsByTier() {
      const res = await api.get('/renewal-opportunities/stats-by-tier')
      return this._unwrap(res)
    },

    _unwrap(res) {
      const body = res.data
      // Standard envelope: { code, message, data }
      if (body && typeof body === 'object' && !Array.isArray(body) && 'code' in body) {
        if (body.data !== undefined && body.data !== null) return body.data
        return []
      }
      // Bare array or value
      if (body === null || body === undefined) return []
      return body
    }
  }
})
