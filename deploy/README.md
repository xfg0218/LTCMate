# 部署与运维方案（二进制直接部署）

> 采用 Go 二进制 + 前端静态资源的直接部署方式，不依赖 Docker。单进程同时提供 API 与前端托管
> （`frontend/dist`），水平扩容只需多实例 + 负载均衡。

## 1. 构建发布包

```bash
# 本机平台
bash scripts/package.sh

# 交叉编译 Linux 生产包
GOOS=linux GOARCH=amd64 bash scripts/package.sh
```

产物 `dist-release/ltcmate-<时间戳>-<os>-<arch>.tar.gz`，包内：

```
ltcmate/
├── ltcmate-server                 # 静态编译二进制（CGO_ENABLED=0）
├── frontend/dist/             # 前端静态资源（后端自动探测托管）
├── sql/                      # 建表+种子脚本（INIT_SQL=1 时启动加载）
├── ltcmate.env.example   # 环境配置样例
├── ltcmate.service       # systemd 服务单元
└── VERSION
```

## 2. 部署步骤（Linux 生产机）

```bash
# 1) 上传并解包到 /opt
scp ltcmate-*.tar.gz prod-host:/tmp/
ssh prod-host
sudo mkdir -p /opt/ltcmate && sudo tar xzf /tmp/ltcmate-*.tar.gz -C /opt/ltcmate --strip-components=1

# 2) 配置环境变量（必须修改数据库凭证）
cd /opt/ltcmate
sudo cp ltcmate.env.example ltcmate.env
sudo vi ltcmate.env            # DB_HOST / DB_PASSWORD 等

# 3) 创建运行用户并安装 systemd 服务
sudo useradd -r -s /usr/sbin/nologin ltcmate 2>/dev/null || true
sudo chown -R ltcmate:ltcmate /opt/ltcmate
sudo cp ltcmate.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now ltcmate

# 4) 验证
systemctl status ltcmate
curl http://localhost:8080/health    # {"service":"ltcmate","status":"ok"}
```

首次启动自动执行建表迁移（AutoMigrate）与种子数据；远程数据库时启动约需 1 分钟，
systemd 已放宽 `TimeoutStartSec=180`。

### 升级（滚动覆盖）

```bash
sudo tar xzf ltcmate-新版.tar.gz -C /opt/ltcmate --strip-components=1 \
  --exclude='ltcmate.env'          # 保留现有配置
sudo systemctl restart ltcmate
curl -sf http://localhost:8080/health && echo OK
```

回滚：保留上一版本发布包，重新解包 + restart 即可（数据库迁移为增量式，向后兼容）。

### 本机开发/演示

无需打包，直接 `bash ltcmate.sh start|stop|restart|status|logs`（backend 二进制 + vite 开发服务）。

## 3. 环境规划（§5.1）

| 环境 | 用途 | 建议配置 | 数据 |
|------|------|---------|------|
| DEV | 开发自测 | 2C4G × 1（ltcmate.sh 直跑） | 演示种子 |
| SIT | 集成测试 | 4C8G × 1 + 独立 PG | 测试数据（Playwright E2E 覆盖） |
| UAT | 用户验收 | 4C8G × 1 | 脱敏生产数据 |
| STAGING | 预发布 | 同生产 | 生产镜像 |
| PROD | 生产 | 8C16G × 2+（多实例 + Nginx 负载均衡） | 真实数据 |

生产要点：
- 应用无状态（JWT 会话），直接多实例水平扩展
- Nginx 反代 `/` → 任一实例 :8080（二进制自带前端托管，无需单独静态服务）
- 数据库建议独立部署（PG 16+），开启连接池监控

## 4. CI/CD 流水线（§5.2）

```
代码提交 → 代码扫描 → go build/vet + npm build → E2E 测试 →
scripts/package.sh 出包 → 部署 SIT → 部署 UAT → 验收 → STAGING 冒烟 →
PROD 解包 + systemctl restart → /health 健康检查 → 通知
```

各阶段命令：

| 阶段 | 命令 |
|------|------|
| 后端构建+静态检查 | `cd backend && go build ./... && go vet ./...` |
| 前端构建 | `cd frontend && npm run build` |
| E2E（Playwright，自建实例） | `cd frontend && npm test` |
| 性能 | 待接入（暂无专用脚本） |
| 出包 | `bash scripts/package.sh` |

## 5. 监控告警（§5.3）

应用侧已具备：
- `/health` 存活探针（建议 Nginx/负载均衡或 uptime 巡检消费）
- systemd 进程守护（崩溃自动拉起，`Restart=always`）
- journald 日志：`journalctl -u ltcmate -f`（GIN 访问日志 + GORM 慢查询 ≥200ms）

接入 Prometheus 时的阈值基线：

| 监控项 | 告警阈值 |
|--------|---------|
| 服务可用性 | <99.9% |
| API P99 响应 | >1s |
| 错误率 | >1% |
| CPU / 内存 | >80% |
| 数据库连接池占用 | >80% |

## 6. 备份与容灾（§5.4）

| 项 | 策略 |
|----|------|
| 数据库备份 | `pg_dump` 每日全量 + WAL 归档增量 |
| 异地备份 | 每日同步异地对象存储 |
| RPO / RTO | <1 小时 / <4 小时 |
| 恢复演练 | 每季度 1 次（备份恢复至临时实例并跑 Playwright E2E 冒烟） |

备份示例：

```bash
pg_dump -h <db-host> -U ltcmate ltcmate | gzip > backup_$(date +%F).sql.gz
```

## 7. 测试层次对照（§4.1 落地现状）

| 层次 | 现状 |
|------|------|
| 接口+E2E | Playwright E2E（`frontend/e2e`：auth / navigation / ltc-flow，`cd frontend && npm test`，概览见 `frontend/e2e/overview.md`） |
| 性能 | 待接入（暂无专用脚本） |
| 安全 | 待接入 OWASP ZAP（上线前） |
| UAT | 每增量末由业务方按"可用标准"验收 |
