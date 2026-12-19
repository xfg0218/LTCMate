package handler

import (
 "net/http"

 "github.com/gin-gonic/gin"
 "ltcmate/internal/model"
 "ltcmate/internal/repository"
 "ltcmate/pkg/response"
)

// serveList 保持未声明分页的看板/详情客户端返回全量数组，不改路由注册。
func (h *Handler) serveList(c *gin.Context, fetch func(repository.Scope,repository.ListQuery)(*repository.ListResult,error), parent string) {
 var query repository.ListQuery
 if err:=c.ShouldBindQuery(&query); err!=nil {
  response.Fail(c,http.StatusBadRequest,"列表查询参数错误")
  return
 }
 values:=c.Request.URL.Query()
 query.Unpaged=!values.Has("page") && !values.Has("pageSize")
 // 父资源路由优先于 query，不能用 query 越过父资源约束。
 if id:=c.Param("id"); id!="" {
  switch parent {case "contract":query.ContractID=id;case "customer":query.CustomerID=id}
 }
 result,err:=fetch(h.dataScope(c),query)
 if err!=nil {
  response.Fail(c,http.StatusInternalServerError,"加载列表失败")
  return
 }
 switch rows:=result.Data.(type) {
 case []model.Customer: h.maskCustomers(c,rows)
 case []model.Contract: h.maskContracts(c,rows)
 }
 if query.Unpaged { response.OK(c,result.Data); return }
 response.OK(c,result)
}
