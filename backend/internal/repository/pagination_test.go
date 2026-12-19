package repository

import (
 "testing"
 "ltcmate/internal/model"
 "ltcmate/internal/testdb"
)

func TestH3PaginationOrderInjection(t *testing.T) {
 db:=testdb.Open(t,&model.Lead{})
 r:=(&Repository{}).WithTx(db)
 for _,id:=range []string{"a","c","b"} {if err:=db.Create(&model.Lead{ID:id,CompanyName:"same",ContactName:"same",Phone:"123",CreatedAt:"2026-09-01"}).Error;err!=nil {t.Fatal(err)}}
 for _,q:=range []ListQuery{
  {Page:1,PageSize:1,Sort:"created_at",Order:"desc; SELECT 1/0 --"},
  {Page:1,PageSize:1,Sort:"(SELECT 1/0)",Order:"desc"},
  {Page:1,PageSize:1,Sort:"company_name",Order:"desc"},
 } {
  result,err:=r.GetLeadsPaginated(AllScope(),q)
  if err!=nil {t.Errorf("GetLeadsPaginated(%+v) = %v, want safe ordering",q,err);continue}
  rows:=result.Data.([]model.Lead)
  if result.Total!=3 || len(rows)!=1 || rows[0].ID!="c" {t.Errorf("GetLeadsPaginated(%+v) = %+v, want total3,row c",q,result)}
 }
 q:=ListQuery{Page:int(^uint(0)>>1),PageSize:100}
 q.Normalize()
 if q.Offset()<0 {t.Errorf("Offset(maxint,100) = %d, want nonnegative",q.Offset())}
}
