# Pet Diary Mini

基于 Go + Gin + GORM + Bootstrap 的电子宠物日记网站（前后端不分离）。

![界面截图](web/static/home.png)

## 快速开始

1. 安装 Go 1.22+
2. 安装依赖

```bash
go mod tidy
```

3. （可选）初始化 MySQL 数据库

```bash
mysql -u root -p < docs/init.sql
```

4. 使用 `.env` 自动加载配置并启动服务

先复制环境文件模板：

```bash
cp .env.example .env
```

Windows PowerShell 可用：

```powershell
Copy-Item .env.example .env
```

然后编辑 `.env`（至少配置 `DATABASE_DSN`），启动：

```bash
go run ./cmd/server
```

应用启动时会自动加载项目根目录 `.env`。默认使用 MySQL（`DB_DRIVER=mysql`）；测试场景可设置 `DB_DRIVER=sqlite` 使用 SQLite。

默认访问：`http://localhost:8080`

## 环境变量

- `APP_PORT`：服务端口（默认 `8080`）
- `DB_DRIVER`：数据库驱动（默认 `mysql`，测试建议 `sqlite`）
- `DATABASE_DSN`：MySQL DSN（`DB_DRIVER=mysql` 时必填）
- `STATIC_DIR`：静态目录（默认 `web/static`）
- `UPLOAD_DIR`：上传目录（默认 `web/static/uploads`）
- `APP_ENV`：环境（development/production）
- `ALLOW_UPLOADS`：是否允许上传（默认 `true`）
- `MAX_IMAGE_BYTES`：单文件大小上限（默认 5MB）

## 目录结构

- `cmd/server`：启动入口
- `internal/config`：配置
- `internal/handler`：控制层
- `internal/service`：业务层
- `internal/repository`：数据层
- `internal/model`：实体模型
- `internal/infrastructure`：基础设施（数据库）
- `web/templates`：页面模板
- `tests`：测试
- `reports`：评审与测试报告

## 测试

```bash
go test ./... -count=1
go test ./tests -run TestIntegration_CreatePetAndDiaryFlow -v -count=1
go test ./tests -run TestE2E_PetDiaryCommentFlow -v -count=1
go test ./tests -run TestPerformance_HomePageConcurrent -v -count=1
go test ./tests -run TestSecurity_XSSEscapedInDiaryDetail -v -count=1
go test ./tests -run TestReliability_InvalidInputs -v -count=1
go test ./tests -run TestMaintainability_ArchitectureBoundary -v -count=1
```
