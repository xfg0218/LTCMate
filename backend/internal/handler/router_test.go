package handler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// 两份基线均从拆分前 handler.go 中可编译的 RegisterRoutes 捕获，绝不读取 .bak。
// runtime 快照覆盖方法、完整路径、末端 handler；source 快照额外固定注册顺序、
// Group/Use 及所有权限参数。仅忽略注释、空白和机械提取的辅助函数调用边界。
func TestRegisterRoutesRuntimeBaseline(t *testing.T) {
	r := routeTestEngine(t)
	got := routeRuntimeSnapshot(r)
	assertRouteSnapshot(t, "routes_runtime.golden", got)
	t.Logf("RegisterRoutes: %d HTTP method/path/handler entries", len(r.Routes()))
}

func TestRegisterRoutesSourceBaseline(t *testing.T) {
	funcs := routeSourceFunctions(t)
	got := routeSourceSnapshot(t, funcs)
	assertRouteSnapshot(t, "routes_source.golden", got)
	t.Logf("RegisterRoutes: %d ordered source lines (including groups and middleware)", strings.Count(got, "\n"))
}

func TestRegisterRoutesSplit(t *testing.T) {
	funcs := routeSourceFunctions(t)
	if got := funcs["RegisterRoutes"].file; got != "router.go" {
		t.Errorf("RegisterRoutes source file = %q, want router.go", got)
	}
	if got := len(funcs); got < 2 {
		t.Errorf("RegisterRoutes source functions = %d, want domain registration helpers", got)
	}
}

func TestRegisterRoutesAnonymousProtectedRoutes(t *testing.T) {
	r := routeTestEngine(t)
	public := map[string]bool{
		"POST /api/auth/login":                true,
		"POST /api/auth/refresh":              true,
		"POST /api/quotations/:id/read-track": true,
		"POST /api/surveys/:sid/responses":    true,
	}
	checked := 0
	for _, route := range r.Routes() {
		if public[route.Method+" "+route.Path] {
			continue
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(route.Method, route.Path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("RegisterRoutes(%s %s, anonymous) = %d, want 401", route.Method, route.Path, w.Code)
		}
		checked++
	}
	t.Logf("RegisterRoutes: %d protected routes reject anonymous requests without a database", checked)
}

func routeTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	mode := gin.Mode()
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() { gin.SetMode(mode) })
	r := gin.New()
	// 注册及匿名鉴权不访问数据库，也无需初始化电子签或其它业务服务。
	(&Handler{}).RegisterRoutes(r)
	return r
}

func routeRuntimeSnapshot(r *gin.Engine) string {
	var lines []string
	for _, route := range r.Routes() {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s", route.Method, route.Path, route.Handler))
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n"
}

func routeTestDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("routeTestDir: runtime.Caller failed")
	}
	return filepath.Dir(file)
}

func assertRouteSnapshot(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join(routeTestDir(t), "testdata", name)
	// UPDATE_GOLDEN=1 时重写基线（新增/调整路由后用于同步快照）
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("RegisterRoutes baseline %s: update: %v", path, err)
		}
		t.Logf("RegisterRoutes baseline %s updated", name)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("RegisterRoutes baseline %s: %v", path, err)
	}
	want := string(data)
	if got == want {
		return
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(gotLines) && i < len(wantLines); i++ {
		if gotLines[i] != wantLines[i] {
			t.Errorf("RegisterRoutes baseline %s line %d:\n got: %s\nwant: %s\nline count got %d, want %d", name, i+1, gotLines[i], wantLines[i], len(gotLines)-1, len(wantLines)-1)
			return
		}
	}
	t.Errorf("RegisterRoutes baseline %s line count = %d, want %d", name, len(gotLines)-1, len(wantLines)-1)
}

type routeSourceFunction struct {
	file string
	decl *ast.FuncDecl
}

func routeSourceFunctions(t *testing.T) map[string]routeSourceFunction {
	t.Helper()
	dir := routeTestDir(t)
	files, err := filepath.Glob(filepath.Join(dir, "router*.go"))
	if err != nil {
		t.Fatalf("routeSourceFunctions: %v", err)
	}
	files = append(files, filepath.Join(dir, "handler.go"))
	funcs := make(map[string]routeSourceFunction)
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatalf("routeSourceFunctions(%s): %v", path, err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || (fn.Name.Name != "RegisterRoutes" && !isRouteHelper(fn.Name.Name)) {
				continue
			}
			if _, exists := funcs[fn.Name.Name]; exists {
				t.Fatalf("routeSourceFunctions(%s): duplicate %s", path, fn.Name.Name)
			}
			funcs[fn.Name.Name] = routeSourceFunction{filepath.Base(path), fn}
		}
	}
	if _, ok := funcs["RegisterRoutes"]; !ok {
		t.Fatal("routeSourceFunctions: missing RegisterRoutes")
	}
	return funcs
}

func isRouteHelper(name string) bool {
	return strings.HasPrefix(name, "register") && strings.HasSuffix(name, "Routes")
}

func routeNodeText(t *testing.T, node ast.Node) string {
	t.Helper()
	var out bytes.Buffer
	if err := printer.Fprint(&out, token.NewFileSet(), node); err != nil {
		t.Fatalf("routeNodeText(%T): %v", node, err)
	}
	return out.String()
}

func routeSourceSnapshot(t *testing.T, funcs map[string]routeSourceFunction) string {
	t.Helper()
	var out strings.Builder
	active := map[string]bool{}
	var statements func([]ast.Stmt)
	var expand func(string, *ast.CallExpr)
	expand = func(name string, call *ast.CallExpr) {
		fn, ok := funcs[name]
		if !ok || active[name] {
			t.Fatalf("routeSourceSnapshot(%s): missing or recursive helper", name)
		}
		decl := fn.decl
		if decl.Recv == nil || len(decl.Recv.List) != 1 || decl.Type.Results != nil {
			t.Fatalf("routeSourceSnapshot(%s): want receiver h *Handler and no return values", name)
		}
		recv := decl.Recv.List[0]
		if len(recv.Names) != 1 || recv.Names[0].Name != "h" || routeNodeText(t, recv.Type) != "*Handler" {
			t.Fatalf("routeSourceSnapshot(%s): want receiver h *Handler", name)
		}
		if call != nil {
			// 仅允许原变量原样传入；不把换组、参数替换或额外控制流误当成机械拆分。
			if call.Ellipsis.IsValid() || len(call.Args) != len(decl.Type.Params.List) {
				t.Fatalf("routeSourceSnapshot(%s): helper argument count mismatch", name)
			}
			for i, param := range decl.Type.Params.List {
				if len(param.Names) != 1 || routeNodeText(t, param.Type) != "*gin.RouterGroup" || routeNodeText(t, call.Args[i]) != param.Names[0].Name {
					t.Fatalf("routeSourceSnapshot(%s): helper argument %d must preserve the original router group", name, i)
				}
			}
		}
		active[name] = true
		statements(decl.Body.List)
		delete(active, name)
	}
	statements = func(stmts []ast.Stmt) {
		for _, stmt := range stmts {
			if block, ok := stmt.(*ast.BlockStmt); ok {
				out.WriteString("{\n")
				statements(block.List)
				out.WriteString("}\n")
				continue
			}
			if expr, ok := stmt.(*ast.ExprStmt); ok {
				if call, ok := expr.X.(*ast.CallExpr); ok {
					if selector, ok := call.Fun.(*ast.SelectorExpr); ok && routeNodeText(t, selector.X) == "h" && isRouteHelper(selector.Sel.Name) {
						expand(selector.Sel.Name, call)
						continue
					}
				}
			}
			out.WriteString(routeNodeText(t, stmt))
			out.WriteByte('\n')
		}
	}
	expand("RegisterRoutes", nil)
	return out.String()
}

// 在内存中变异，不触碰生产文件；证明源快照不会忽略鉴权链、权限或顺序变化。
func TestRegisterRoutesSourceSnapshotDetectsDrift(t *testing.T) {
	original := routeSourceSnapshot(t, routeSourceFunctions(t))
	cases := []struct {
		name, old, replacement string
	}{
		{"auth_removed", "auth.Use(h.AuthMiddleware())\n", ""},
		{"audit_removed", "auth.Use(h.AuditMiddleware())\n", ""},
		{"auth_audit_reordered", "auth.Use(h.AuthMiddleware())\nauth.Use(h.AuditMiddleware())", "auth.Use(h.AuditMiddleware())\nauth.Use(h.AuthMiddleware())"},
		{"admin_group_removed", "admin.Use(h.AdminMiddleware())\n", ""},
		{"admin_endpoint_removed", "auth.GET(\"/ai-providers\", h.AdminMiddleware(), h.GetAIProviders)", "auth.GET(\"/ai-providers\", h.GetAIProviders)"},
		{"permission_changed", "h.PermMiddleware(\"lead:view\")", "h.PermMiddleware(\"lead:edit\")"},
		{"permission_removed", "h.PermMiddleware(\"lead:view\"), ", ""},
		{"prefix_changed", "r.Group(\"/api\")", "r.Group(\"/other\")"},
		{"handler_changed", "h.Login)", "h.RefreshToken)"},
		{"registration_reordered", "api.POST(\"/auth/login\", h.Login)\napi.POST(\"/auth/refresh\", h.RefreshToken)", "api.POST(\"/auth/refresh\", h.RefreshToken)\napi.POST(\"/auth/login\", h.Login)"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(original, tt.old) {
				t.Fatalf("routeSourceSnapshot(%s): missing mutation target %q", tt.name, tt.old)
			}
			mutated := strings.Replace(original, tt.old, tt.replacement, 1)
			file, err := parser.ParseFile(token.NewFileSet(), "mutation.go", "package handler\nfunc (h *Handler) RegisterRoutes(r *gin.Engine) {\n"+mutated+"\n}", 0)
			if err != nil {
				t.Fatalf("routeSourceSnapshot(%s): parse mutation: %v", tt.name, err)
			}
			funcs := map[string]routeSourceFunction{"RegisterRoutes": {"mutation.go", file.Decls[0].(*ast.FuncDecl)}}
			if got := routeSourceSnapshot(t, funcs); got == original {
				t.Errorf("routeSourceSnapshot(%s) = original snapshot, want drift detected", tt.name)
			}
		})
	}
}
