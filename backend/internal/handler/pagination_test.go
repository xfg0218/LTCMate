package handler

import (
 "encoding/json"
 "fmt"
 "net/http/httptest"
 "net/url"
 "testing"

 "github.com/gin-gonic/gin"
 "gorm.io/gorm"
 "ltcmate/internal/model"
 "ltcmate/internal/repository"
 "ltcmate/internal/testdb"
)

func paginationFixture(t *testing.T) (*Handler, *gorm.DB) {
 t.Helper()
 db := testdb.Open(t, &model.Customer{}, &model.Lead{}, &model.Opportunity{}, &model.Contract{}, &model.Order{}, &model.SupportTicket{}, &model.CustomerContact{}, &model.CustomerFollowUpRecord{}, &model.User{}, &model.Role{}, &model.UserRole{}, &model.FieldPolicy{})
 h := &Handler{repo: (&repository.Repository{}).WithTx(db)}
 for _, item := range []any{
  &model.User{ID:"paged-user", Username:"paged-user", Status:1},
  &model.Role{ID:"paged-role", Name:"paged-role"},
  &model.UserRole{UserID:"paged-user", RoleID:"paged-role"},
  &model.FieldPolicy{ID:"phone", Module:"customer", FieldName:"phone", RoleID:"paged-role", Policy:model.FieldPolicyMasked, MaskRule:"phone"},
  &model.FieldPolicy{ID:"terms", Module:"contract", FieldName:"penalty_terms", RoleID:"paged-role", Policy:model.FieldPolicyHidden},
 } { if err:=db.Create(item).Error; err!=nil { t.Fatalf("paginationFixture create = %v",err) } }
 t.Cleanup(func(){ InvalidatePermCache("paged-user") })
 for i:=1; i<=30; i++ {
  id:=fmt.Sprintf("row-%03d",i)
  owner:="paged-user"
  if i==29 { owner="colleague" }; if i==30 { owner="outsider" }
  name:="ordinary"; if i==1 { name="needle%_literal" }
  rows:=map[string]map[string]any{
   "customers": {"name":name,"owner_id":owner,"type":"enterprise","tier":"key","phone":"13812345678","status":"active"},
   "leads": {"company_name":name,"contact_name":"contact","phone":"123","owner_id":owner,"status":"following"},
   "opportunities": {"name":name,"owner_id":owner,"stage":"discovery"},
   "contracts": {"name":name,"code":id,"owner_id":owner,"status":"signed","terms":"private terms","amount":10},
   "orders": {"order_number":name+id,"owner_id":owner,"contract_id":"contract-a","customer_id":"customer-a","status":"draft","total_amount":10,"final_amount":10},
   "support_tickets": {"title":name,"ticket_number":id,"assignee_id":owner,"reporter_id":"unrelated","customer_id":"customer-a","status":"open","ticket_type":"complaint"},
  }
  if i==1 { rows["support_tickets"]["assignee_id"]="unrelated"; rows["support_tickets"]["reporter_id"]="paged-user" }
  for table, row:=range rows { row["id"]=id; row["created_at"]="2026-09-01T00:00:00Z"; if err:=db.Table(table).Create(row).Error; err!=nil { t.Fatalf("seed %s: %v",table,err) } }
 }
 if err:=db.Create(&model.Customer{ID:"merged",Name:"needle%_literal",OwnerID:"paged-user",Status:"merged"}).Error; err!=nil { t.Fatal(err) }
 return h,db
}

func paginationRequest(t *testing.T, fn gin.HandlerFunc, query, parent string, scope repository.Scope) (int, json.RawMessage) {
 t.Helper()
 permCacheSet("paged-user",func(e *permCacheEntry){e.scope=scope; e.hasScope=true})
 w:=httptest.NewRecorder(); c,_:=gin.CreateTestContext(w)
 c.Request=httptest.NewRequest("GET","/list"+query,nil)
 c.Set("user",&model.User{ID:"paged-user"})
 if parent!="" { c.Params=gin.Params{{Key:"id",Value:parent}} }
 fn(c)
 var body struct{Data json.RawMessage `json:"data"`}
 if err:=json.Unmarshal(w.Body.Bytes(),&body);err!=nil {t.Fatalf("decode %s: %v",w.Body.String(),err)}
 return w.Code,body.Data
}

func paginationResult(t *testing.T, fn gin.HandlerFunc, query, parent string, scope repository.Scope) struct{ Data []map[string]any; Total int; Page int; PageSize int; TotalPages int } {
 t.Helper()
 code,raw:=paginationRequest(t,fn,query,parent,scope)
 var result struct{ Data []map[string]any; Total int; Page int; PageSize int; TotalPages int }
 if code!=200 {t.Fatalf("GET %s = HTTP %d, want 200",query,code)}
 if err:=json.Unmarshal(raw,&result);err!=nil {t.Fatalf("GET %s data = %s, want paginated object: %v",query,raw,err)}
 return result
}

func TestH3SixListsPagination(t *testing.T) {
 h,_:=paginationFixture(t)
 for _,tc:=range []struct{name string; fn gin.HandlerFunc; filter string}{
  {"customers",h.GetCustomers,"&type=enterprise&tier=key"},
  {"leads",h.GetLeads,"&status=following"},
  {"opportunities",h.GetOpportunities,"&stage=discovery"},
  {"contracts",h.GetContracts,"&status=signed"},
  {"orders",h.GetOrders,"&status=draft&contractId=contract-a"},
  {"tickets",h.GetSupportTickets,"&status=open&ticketType=complaint&customerId=customer-a"},
 } {
  t.Run(tc.name,func(t *testing.T){
   scope:=repository.SelfScope("paged-user")
   t.Run("page_and_total",func(t *testing.T){
    got:=paginationResult(t,tc.fn,"?page=2&pageSize=10"+tc.filter,"",scope)
    if len(got.Data)!=10 || got.Total!=28 || got.Page!=2 || got.PageSize!=10 || got.TotalPages!=3 { t.Errorf("pagination(%s) = %+v, want 10 rows,total28,page2,size10,pages3",tc.name,got) }
    if len(got.Data)>0 && got.Data[0]["id"]!="row-018" {t.Errorf("stable ordering first = %v, want row-018",got.Data[0]["id"])}
   })
   t.Run("search_beyond_first_page",func(t *testing.T){
    got:=paginationResult(t,tc.fn,"?page=1&keyword="+url.QueryEscape("needle%_literal")+tc.filter,"",scope)
    if got.Total!=1 || len(got.Data)!=1 || got.Data[0]["id"]!="row-001" {t.Errorf("search beyond page one = %+v, want row-001 only",got)}
    if len(got.Data)==1 && tc.name=="customers" && got.Data[0]["phone"]!="138****5678" {t.Errorf("customer phone = %v, want masked",got.Data[0]["phone"])}
    if len(got.Data)==1 && tc.name=="contracts" && got.Data[0]["terms"]!=nil && got.Data[0]["terms"]!="" {t.Errorf("contract terms = %v, want hidden",got.Data[0]["terms"])}
   })
   t.Run("scope",func(t *testing.T){
    for _,s:=range []struct{scope repository.Scope; count int}{
     {scope,28},{repository.Scope{Mode:model.DataScopeDept,UserID:"paged-user",UserIDs:[]string{"paged-user","colleague"}},29},
     {repository.Scope{Mode:model.DataScopeDept,UserID:"paged-user"},28},
     {repository.Scope{Mode:model.DataScopeDomain,UserID:"paged-user"},28},
     {repository.AllScope(),30},{repository.Scope{Mode:model.DataScopeAllRead},30},{repository.SelfScope(""),0},
    } {got:=paginationResult(t,tc.fn,"?pageSize=100","",s.scope);if got.Total!=s.count || len(got.Data)!=s.count {t.Errorf("scope(%+v) = total%d rows%d, want %d",s.scope,got.Total,len(got.Data),s.count)}}
   })
   t.Run("legacy_array",func(t *testing.T){
    code,raw:=paginationRequest(t,tc.fn,"","",scope); var rows []map[string]any
    if err:=json.Unmarshal(raw,&rows);err!=nil || code!=200 || len(rows)!=28 {t.Errorf("legacy(%s) = code%d rows%d err%v, want array of28",tc.name,code,len(rows),err)}
   })
   t.Run("empty_and_bounds",func(t *testing.T){
    got:=paginationResult(t,tc.fn,"?page=999&pageSize=10","",scope)
    if got.Data==nil || len(got.Data)!=0 || got.Total!=28 {t.Errorf("out of range = %+v, want empty array,total28",got)}
    got=paginationResult(t,tc.fn,"?page=-1&pageSize=0","",scope)
    if got.Page!=1 || got.PageSize!=20 || len(got.Data)!=20 {t.Errorf("defaults = %+v, want page1,size20",got)}
    got=paginationResult(t,tc.fn,"?pageSize=101","",scope)
    if got.PageSize!=100 {t.Errorf("limit = %d, want100",got.PageSize)}
    got=paginationResult(t,tc.fn,"?page=1&keyword=no-such-record","",scope)
    if got.Data==nil || got.Total!=0 || got.TotalPages!=0 {t.Errorf("no match = %+v, want [],0,0",got)}
    for _,query:=range []string{"?page=invalid","?pageSize=invalid","?page=99999999999999999999999999"} {code,_:=paginationRequest(t,tc.fn,query,"",scope);if code!=400 {t.Errorf("GET %s = %d, want400",query,code)}}
   })
  })
 }
 t.Run("parent_restriction",func(t *testing.T){
  for _,fn:=range []gin.HandlerFunc{h.GetOrders,h.GetSupportTickets} {
   got:=paginationResult(t,fn,"?page=1&contractId=contract-a&customerId=customer-a","different-parent",repository.AllScope())
   if got.Total!=0 {t.Errorf("parent restriction = %d, want0",got.Total)}
   _,raw:=paginationRequest(t,fn,"","different-parent",repository.SelfScope("paged-user"));var rows []any;_ = json.Unmarshal(raw,&rows)
   if len(rows)!=0 {t.Errorf("legacy parent restriction = %d, want0",len(rows))}
  }
 })
}
