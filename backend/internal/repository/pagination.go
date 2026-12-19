package repository

import (
 "encoding/json"
 "strings"

 "gorm.io/gorm"
 "gorm.io/gorm/clause"
 "ltcmate/internal/model"
)

// ListQuery 的分页与筛选只用于列表；Unpaged 只能由兼容旧客户端的 handler 设置。
type ListQuery struct {
 Page int `form:"page"`
 PageSize int `form:"pageSize"`
 Sort string `form:"sort"`
 Order string `form:"order"`
 Keyword string `form:"keyword"`
 Status string `form:"status"`
 Type string `form:"type"`
 Tier string `form:"tier"`
 Stage string `form:"stage"`
 Pool bool `form:"pool"`
 CustomerID string `form:"customerId"`
 ContractID string `form:"contractId"`
 TicketType string `form:"ticketType"`
 Priority string `form:"priority"`
 SlaBreached string `form:"slaBreached"` // "true"/"false" 过滤 SLA 违约工单；空=不过滤
 Unpaged bool `json:"-" form:"-"`
}

type ListResult struct {
 Data interface{} `json:"data"`
 Total int64 `json:"total"`
 Page int `json:"page"`
 PageSize int `json:"pageSize"`
 TotalPages int `json:"totalPages"`
}

func (q *ListQuery) Normalize() {
 if q.Page<=0 { q.Page=1 }
 if q.PageSize<=0 { q.PageSize=20 }
 if q.PageSize>100 { q.PageSize=100 }
 // 限制乘法范围，避免极大页码产生负 OFFSET 而意外返回第一页。
 maxPage:=int(^uint(0)>>1)/q.PageSize
 if q.Page>maxPage { q.Page=maxPage }
 q.Order=strings.ToLower(strings.TrimSpace(q.Order))
 if q.Order!="asc" && q.Order!="desc" { q.Order="desc" }
 q.Sort=strings.TrimSpace(q.Sort)
 switch q.Sort {
 case "id","created_at","updated_at","name","company_name","code","order_number","ticket_number","title","amount","total_amount","final_amount","score","status","stage","priority":
 default: q.Sort="created_at"
 }
 q.Keyword=strings.TrimSpace(q.Keyword)
}

func (q *ListQuery) Offset() int { q.Normalize(); return (q.Page-1)*q.PageSize }

// 排序列还需通过实体级白名单；不把客户端输入作为 SQL 表达式传给 GORM。
func listPage[T any](base *gorm.DB, q ListQuery, sorts ...string) (*ListResult,error) {
 q.Normalize()
 field:="created_at"
 for _,column:=range append([]string{"id","created_at","updated_at"},sorts...) {
  if q.Sort==column { field=column; break }
 }
 var total int64
 if !q.Unpaged {
  if err:=base.Session(&gorm.Session{}).Count(&total).Error; err!=nil { return nil,err }
 }
 query:=base.Session(&gorm.Session{}).Order(clause.OrderByColumn{Column:clause.Column{Name:field},Desc:q.Order=="desc"})
 if field!="id" { query=query.Order(clause.OrderByColumn{Column:clause.Column{Name:"id"},Desc:q.Order=="desc"}) }
 if !q.Unpaged { query=query.Offset(q.Offset()).Limit(q.PageSize) }
 rows:=make([]T,0)
 if err:=query.Find(&rows).Error; err!=nil { return nil,err }
 if q.Unpaged { total=int64(len(rows)) }
 return &ListResult{Data:rows,Total:total,Page:q.Page,PageSize:q.PageSize,TotalPages:int((total+int64(q.PageSize)-1)/int64(q.PageSize))},nil
}

// columns 来自各实体的静态定义。转义 LIKE 元字符保持与原 includes 搜索一致。
func listKeyword(db *gorm.DB, keyword string, columns ...string) *gorm.DB {
 keyword=strings.TrimSpace(keyword)
 if keyword=="" { return db }
 pattern:="%"+strings.NewReplacer(`\`,`\\`,"%",`\%`,"_",`\_`).Replace(keyword)+"%"
 conditions:=make([]string,0,len(columns)); args:=make([]interface{},0,len(columns))
 for _,column:=range columns { conditions=append(conditions,column+" ILIKE ?"); args=append(args,pattern) }
 return db.Where("("+strings.Join(conditions," OR ")+")",args...)
}

func listEqual(db *gorm.DB, column,value string) *gorm.DB {
 if value=="" { return db }
 return db.Where(clause.Eq{Column:clause.Column{Name:column},Value:value})
}

// listSlaBreached 按 SLA 违约标记过滤工单（"true"/"false"；其余值不过滤）
func listSlaBreached(db *gorm.DB, value string) *gorm.DB {
 switch value {
 case "true": return db.Where("sla_breached = ?", true)
 case "false": return db.Where("sla_breached = ?", false)
 default: return db
 }
}

func listOwnerScope(db *gorm.DB,s Scope) *gorm.DB {
 if s.Mode!=model.DataScopeAll && s.Mode!=model.DataScopeAllRead && s.UserID=="" && len(s.UserIDs)==0 { return db.Where("1 = 0") }
 return applyOwnerScope(db,"owner_id",s)
}

func (r *Repository) GetCustomersPaginated(s Scope,q ListQuery) (*ListResult,error) {
 db:=listOwnerScope(r.db.Model(&model.Customer{}).Where("COALESCE(status, '') <> ?","merged"),s)
 db=listKeyword(db,q.Keyword,"name","industry","owner","source")
 db=listEqual(db,"type",q.Type); db=listEqual(db,"tier",q.Tier); db=listEqual(db,"status",q.Status)
 result,err:=listPage[model.Customer](db,q,"name","status")
 if err==nil { rows:=result.Data.([]model.Customer); if len(rows)>0 { r.loadCustomerJSONBatch(rows) } }
 return result,err
}

func (r *Repository) GetLeadsPaginated(s Scope,q ListQuery) (*ListResult,error) {
 db:=listOwnerScope(r.db.Model(&model.Lead{}),s)
 db=listKeyword(db,q.Keyword,"company_name","contact_name","phone")
 db=listEqual(db,"status",q.Status)
 // 公海过滤不能扩大既有行权限；未分配线索仅对具备相应范围的用户可见。
 if q.Pool { db=db.Where("status = ? AND COALESCE(owner_id, '') = ''","new") }
 result,err:=listPage[model.Lead](db,q,"company_name","score","status")
 if err==nil { rows:=result.Data.([]model.Lead); for i:=range rows {r.loadLeadJSON(&rows[i])} }
 return result,err
}

func (r *Repository) GetOpportunitiesPaginated(s Scope,q ListQuery) (*ListResult,error) {
 db:=listOwnerScope(r.db.Model(&model.Opportunity{}),s)
 db=listKeyword(db,q.Keyword,"name","customer_name","opp_number")
 db=listEqual(db,"stage",q.Stage); db=listEqual(db,"customer_id",q.CustomerID)
 return listPage[model.Opportunity](db,q,"name","stage","amount")
}

func (r *Repository) GetContractsPaginated(s Scope,q ListQuery) (*ListResult,error) {
 db:=listOwnerScope(r.db.Model(&model.Contract{}),s)
 db=listKeyword(db,q.Keyword,"name","code")
 db=listEqual(db,"status",q.Status); db=listEqual(db,"customer_id",q.CustomerID)
 result,err:=listPage[model.Contract](db,q,"name","code","status","amount")
 if err==nil {rows:=result.Data.([]model.Contract); for i:=range rows {r.loadContractJSON(&rows[i])} }
 return result,err
}

func (r *Repository) GetOrdersPaginated(s Scope,q ListQuery) (*ListResult,error) {
 db:=listOwnerScope(r.db.Model(&model.Order{}),s)
 db=listKeyword(db,q.Keyword,"order_number")
 db=listEqual(db,"status",q.Status); db=listEqual(db,"contract_id",q.ContractID); db=listEqual(db,"customer_id",q.CustomerID)
 return listPage[model.Order](db,q,"order_number","status","total_amount","final_amount")
}

func (r *Repository) GetSupportTicketsPaginated(s Scope,q ListQuery) (*ListResult,error) {
 db:=r.db.Model(&model.SupportTicket{})
 switch s.Mode {
 case model.DataScopeAll,model.DataScopeAllRead:
 default:
  ids:=[]string{s.UserID}
  if s.Mode==model.DataScopeDept && len(s.UserIDs)>0 {ids=s.UserIDs}
  nonempty:=make([]string,0,len(ids)); for _,id:=range ids {if id!="" {nonempty=append(nonempty,id)}}
  if len(nonempty)==0 {db=db.Where("1 = 0")} else {db=db.Where("(assignee_id IN ? OR reporter_id IN ?)",nonempty,nonempty)}
 }
 db=listKeyword(db,q.Keyword,"title","ticket_number")
 db=listEqual(db,"status",q.Status); db=listEqual(db,"customer_id",q.CustomerID); db=listEqual(db,"ticket_type",q.TicketType); db=listEqual(db,"priority",q.Priority)
 db=listSlaBreached(db,q.SlaBreached)
 result,err:=listPage[model.SupportTicket](db,q,"title","ticket_number","status","priority")
 if err==nil {rows:=result.Data.([]model.SupportTicket); for i:=range rows { _=json.Unmarshal([]byte(rows[i].TagsJSON),&rows[i].Tags); if rows[i].Tags==nil { rows[i].Tags=[]string{} } } }
 return result,err
}

func (r *Repository) GetProjectsPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := applyOwnerScope(r.db.Model(&model.Project{}), "project_manager", s)
 db = listKeyword(db, q.Keyword, "name", "project_number")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "customer_id", q.CustomerID)
 return listPage[model.Project](db, q, "name", "status", "budget_amount")
}

func (r *Repository) GetPaymentRecordsPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := applyOwnerScope(r.db.Model(&model.PaymentRecord{}), "customer_id", s)
 db = listKeyword(db, q.Keyword, "reference_no", "payment_method")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "contract_id", q.ContractID); db = listEqual(db, "customer_id", q.CustomerID)
 return listPage[model.PaymentRecord](db, q, "amount", "status", "payment_date")
}

func (r *Repository) GetPoolLeadsPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := listOwnerScope(r.db.Model(&model.Lead{}), s)
 db = db.Where("(owner_id = '' OR owner_id IS NULL) AND status IN ?", []string{"new", "assigned"})
 db = listKeyword(db, q.Keyword, "company_name", "contact_name", "phone")
 return listPage[model.Lead](db, q, "company_name", "score", "status")
}

func (r *Repository) GetRenewalOpportunitiesPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := applyOwnerScope(r.db.Model(&model.RenewalOpportunity{}), "owner_id", s)
 db = listKeyword(db, q.Keyword, "title", "renewal_number")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "customer_id", q.CustomerID)
 result, err := listPage[model.RenewalOpportunity](db, q, "title", "status", "proposed_amount", "expiry_date")
 if err == nil {
  rows := result.Data.([]model.RenewalOpportunity)
  for i := range rows { json.Unmarshal([]byte(rows[i].RiskFactorsJSON), &rows[i].RiskFactors) }
 }
 return result, err
}

func (r *Repository) GetUpsellOpportunitiesPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := applyOwnerScope(r.db.Model(&model.UpsellOpportunity{}), "owner_id", s)
 db = listKeyword(db, q.Keyword, "title")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "customer_id", q.CustomerID)
 return listPage[model.UpsellOpportunity](db, q, "title", "status", "estimated_amount")
}

func (r *Repository) GetCrossSellOpportunitiesPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := applyOwnerScope(r.db.Model(&model.CrossSellOpportunity{}), "owner_id", s)
 db = listKeyword(db, q.Keyword, "title", "product_line")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "customer_id", q.CustomerID)
 return listPage[model.CrossSellOpportunity](db, q, "title", "status", "estimated_amount")
}

func (r *Repository) GetAllOrdersPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := listOwnerScope(r.db.Model(&model.Order{}), s)
 db = listKeyword(db, q.Keyword, "order_number")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "contract_id", q.ContractID); db = listEqual(db, "customer_id", q.CustomerID)
 return listPage[model.Order](db, q, "order_number", "status", "total_amount", "final_amount")
}

func (r *Repository) GetAllSupportTicketsPaginated(s Scope, q ListQuery) (*ListResult, error) {
 db := r.db.Model(&model.SupportTicket{})
 switch s.Mode {
 case model.DataScopeAll, model.DataScopeAllRead:
 default:
  ids := []string{s.UserID}
  if s.Mode == model.DataScopeDept && len(s.UserIDs) > 0 { ids = s.UserIDs }
  nonempty := make([]string, 0, len(ids))
  for _, id := range ids { if id != "" { nonempty = append(nonempty, id) } }
  if len(nonempty) == 0 { db = db.Where("1 = 0") } else { db = db.Where("(assignee_id IN ? OR reporter_id IN ?)", nonempty, nonempty) }
 }
 db = listKeyword(db, q.Keyword, "title", "ticket_number")
 db = listEqual(db, "status", q.Status); db = listEqual(db, "customer_id", q.CustomerID); db = listEqual(db, "ticket_type", q.TicketType); db = listEqual(db, "priority", q.Priority)
 db = listSlaBreached(db, q.SlaBreached)
 result, err := listPage[model.SupportTicket](db, q, "title", "ticket_number", "status", "priority")
 if err == nil {
  rows := result.Data.([]model.SupportTicket)
  for i := range rows { _ = json.Unmarshal([]byte(rows[i].TagsJSON), &rows[i].Tags); if rows[i].Tags == nil { rows[i].Tags = []string{} } }
 }
 return result, err
}
