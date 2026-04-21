# Go 1.24 整体升级计划

## 背景

当前项目的 `go.mod` 仍然声明为 `go 1.13`，依赖也明显停留在较早时期，包括：

1. `github.com/gin-gonic/gin v1.3.0`
2. `github.com/jinzhu/gorm v1.9.11`
3. `github.com/dgrijalva/jwt-go v3.2.0+incompatible`
4. `github.com/garyburd/redigo v1.6.0`
5. 一组较旧的 `replace` 规则，锁定了早年的 `golang.org/x/*` 与 Google 生态依赖

现在运行时已经到 Go 1.24，这意味着项目至少要完成一次“工程级升级”，而不是只改 `go.mod` 里的 Go 版本号。否则会面临：

1. 旧依赖与新工具链兼容性差
2. 安全风险高
3. 数据库层升级困难
4. 后续要接入新的 SQLite 运维任务系统时，技术债会继续扩大

## 升级目标

本次整体升级的目标建议定义为：

1. 项目在 Go 1.24 下稳定编译、测试、运行
2. 清理过时或高风险依赖
3. 为新增 SQLite 运维子系统预留更干净的架构边界
4. 把数据库访问层、配置层、认证层的升级风险前置消化
5. 增加一个显式开关，可以单独关闭 MySQL 的全部功能

## 当前依赖现状

基于当前仓库代码，升级影响最大的点如下。

### 1. Web 框架依赖较旧

项目使用的是非常早期的 Gin：

1. `gin-gonic/gin v1.3.0`
2. `gin-contrib/cors` 也是很早的版本

风险：

1. 与 Go 1.24 的组合未必经过充分验证
2. 中间件、绑定、验证器等依赖链较老

### 2. ORM 仍是 GORM v1

项目使用：

1. `github.com/jinzhu/gorm`
2. `github.com/jinzhu/gorm/dialects/mysql`

这套 API 已经是老版本生态，后续如果要同时支持 MySQL 和 SQLite，更合理的方向是迁移到 GORM v2 体系。

### 3. JWT 库已不推荐继续使用

项目使用：

1. `github.com/dgrijalva/jwt-go`

这个库历史上存在维护和安全层面的风险，升级时应优先替换。

### 4. `replace` 规则年代过早

当前 `go.mod` 里有一大批 `replace`，把很多模块钉死到旧镜像或旧提交。这会带来两个问题：

1. 真实依赖树被人为固化
2. `go mod tidy` 和升级排错会变得困难

### 5. 部分业务代码使用旧库的边角 API

目前看到的代码里，数据库层大量直接依赖：

1. 全局 `db *gorm.DB`
2. `db.NewRecord`
3. `Related`
4. `gorm.Model`

这些在后续迁移到 GORM v2 时都需要重新整理。

## 总体升级策略

建议不要一次性把所有库直接升到最新后再修编译错误，而是采用“先稳住工具链，再替换关键依赖，再做结构升级”的方式。

推荐顺序：

1. 先让项目在 Go 1.24 下以“旧逻辑 + 尽量少改代码”的方式恢复可编译
2. 再分模块替换高风险依赖
3. 最后把 SQLite 运维子系统建立在升级后的基础设施上

同时，关于旧功能和新功能的承载方式，建议在升级初期明确二选一：

1. 单进程方案：通过 `ENABLE_MYSQL` 等开关，在同一个可执行文件里决定启用哪些模块
2. 双可执行文件方案：把旧功能和新功能分别编译成两个独立二进制

这两条路线都可行，但工程影响完全不同，必须提前定下来。

## 部署形态选择

针对“关闭旧功能”这个诉求，当前有两种可落地方案。

### 方案 A：单可执行文件 + 功能开关

特点：

1. 仍然只有一个主程序
2. 通过配置决定是否启用 MySQL 旧模块和 SQLite 新模块
3. 共用一套进程模型、配置加载和 HTTP 服务入口

优点：

1. 改造成本较低
2. 保留当前仓库结构更容易
3. 适合升级早期快速过渡

缺点：

1. 新旧模块仍在同一进程内
2. 依赖边界容易继续互相污染
3. 后续彻底退役旧模块时还要再做一次拆分

### 方案 B：拆成两个可执行文件

特点：

1. 旧功能单独打成一个可执行文件
2. 新功能单独打成一个可执行文件
3. 两者可以共仓库维护，但运行时完全隔离

建议命名示例：

1. `cmd/legacy-server/main.go`
2. `cmd/ops-server/main.go`

编译产物示例：

1. `legacy-server`
2. `ops-server`

优点：

1. 新旧模块在运行时彻底解耦
2. 新功能不需要背负旧模块的启动约束
3. 部署、扩缩容、灰度、停用都更清晰
4. 更符合后续逐步淘汰旧系统的目标

缺点：

1. 初期改造量比单开关方案更大
2. 需要整理共享代码边界
3. 需要明确两个程序各自的配置文件或配置前缀

### 推荐结论

如果目标只是“短期内能关掉 MySQL 旧功能”，方案 A 足够快。

如果目标是“旧系统逐步退役，新系统长期演进”，更推荐方案 B，也就是拆成两个可执行文件。因为这能从进程边界上避免旧模块继续影响新模块，而不是仅靠配置约束。

当前这个项目的方向更接近第二种场景，所以从长期视角看，更推荐双可执行文件方案。

### 双可执行文件方案的结构建议

建议逐步调整为：

```text
cmd/
  legacy-server/
    main.go
  ops-server/
    main.go
src/
  legacy/
    controller/
    model/
    service/
  ops/
    controller/
    model/
    service/
  shared/
    setting/
    common/
```

如果不想一次性大改目录，也可以先采用较温和的版本：

```text
cmd/
  legacy-server/main.go
  ops-server/main.go
src/
  controller/
  model/
  common/
  setting/
  ops/
```

第一阶段先只拆入口，不急着一次性重构所有包路径。

### 配置建议

如果拆成两个可执行文件，建议不要继续完全共用同一套配置语义。

建议方式：

1. 旧程序使用 `legacy` 相关配置段
2. 新程序使用 `ops_sqlite` 相关配置段
3. 共用项只保留在 `server`、`app`、`log` 这类公共 section

例如：

```ini
[server]
HTTP_PORT=:17699

[legacy]
ENABLE=true
MYSQL_DSN=...

[ops_sqlite]
ENABLE=true
PATH=./data/ops.db
LOG_ROOT=./data/task-logs
```

### 路由与启动建议

拆成两个可执行文件后，启动职责应彻底分离：

1. `legacy-server` 只注册旧 MySQL 相关路由
2. `ops-server` 只注册新的模板、任务、执行流水相关路由
3. 各自只初始化自己需要的数据源

这样可以避免：

1. 旧接口误暴露到新服务
2. 新服务被迫依赖 MySQL 初始化
3. 配置存在但功能不一致的半失效状态

### 与 `ENABLE_MYSQL` 开关的关系

即使采用双可执行文件方案，`ENABLE_MYSQL` 开关仍然有价值，但角色会变化。

建议理解为：

1. 在单可执行文件方案里，它是主控制开关
2. 在双可执行文件方案里，它更像是 `legacy-server` 内部的保护开关或兼容开关

如果最终确定采用双可执行文件方案，可以把升级计划调整为：

1. 不再以“在同一程序里关掉 MySQL”为主路径
2. 改为“把旧 MySQL 能力收敛到 `legacy-server`”
3. 新功能全部进入 `ops-server`

### 对升级计划的影响

如果选择双可执行文件方案，那么升级步骤也要相应调整：

1. 先把当前单入口 `main.go` 拆成两个入口
2. 把旧路由与新路由分离
3. 把 MySQL 初始化限制在 `legacy-server`
4. 把 SQLite 初始化限制在 `ops-server`
5. 再分别推进依赖升级和功能开发

这条路线虽然前期多做一点拆分，但后面的每一步都会更清楚。

## 分阶段实施方案

### 第一阶段：工具链与依赖基线整理

目标：

1. 把 `go.mod` 的 Go 版本升级到 `1.24`
2. 识别和移除不必要的 `replace`
3. 跑通 `go mod tidy`
4. 记录编译失败点和测试失败点

建议操作：

1. 更新 `go.mod` 中的 `go 1.13` 为 `go 1.24`
2. 保留现有模块名不变，先不做包路径重构
3. 逐步清理明显不再需要的 `replace`
4. 在每一步都执行：
   - `go mod tidy`
   - `go test ./...`

本阶段输出：

1. 一份真实的升级问题清单
2. 一个可以在 Go 1.24 下被工具链正常解析的依赖图

### 第二阶段：安全和兼容性优先的依赖替换

目标：

1. 替换高风险、已过时或明显阻碍升级的核心依赖
2. 尽量在不大改业务逻辑的前提下恢复运行

优先级建议如下。

#### 2.1 JWT 库替换

建议从：

1. `github.com/dgrijalva/jwt-go`

迁移到：

1. `github.com/golang-jwt/jwt`

原因：

1. 迁移成本相对可控
2. 安全性和维护状态更合理
3. 与现有代码语义相近

影响面：

1. `src/common/scrypt.go`
2. `src/middleware/auth.go`
3. 与 token 生成和校验相关的 controller / model

#### 2.2 Gin 与 CORS 中间件升级

建议升级 Gin 和对应中间件，但这一阶段不要求重构所有 handler。

目标是：

1. 保持现有路由结构基本不变
2. 修掉因旧版本带来的编译或运行时兼容问题

影响面：

1. `main.go`
2. `src/api/backend/router.go`
3. `src/controller/*`
4. `src/common/respond.go`
5. `src/middleware/auth.go`

#### 2.3 配置库统一

当前项目直接使用 `github.com/go-ini/ini`，而依赖树里又出现了 `gopkg.in/ini.v1`。建议统一为一个入口，避免未来版本歧义。

目标：

1. 保留现有配置文件格式
2. 配置读取 API 不大改
3. 移除重复依赖来源

### 第三阶段：数据库访问层升级

这是整个升级中最关键的一段。

当前项目数据库访问层的问题：

1. MySQL 连接写死在 `src/model/init.go`
2. 使用全局 `db *gorm.DB`
3. model 层与具体 ORM API 耦合过深
4. 后续还要新增 SQLite 数据源

因此建议把数据库升级拆成两步。

#### 3.0 先增加 MySQL 功能总开关

在做数据库层迁移前，建议先补一个“关闭 MySQL 全部功能”的显式开关。这不是简单地数据库连接失败就跳过，而是要做到运行期开关明确、行为一致。

建议新增配置，例如：

```ini
[features]
ENABLE_MYSQL=true
ENABLE_OPS_SQLITE=true
```

或者放在数据库配置中：

```ini
[database]
ENABLE=true
TYPE=mysql
NAME=xxx
USER=xxx
PASSWORD=xxx
HOST=127.0.0.1:3306
```

更推荐第一种单独的 feature 开关写法，因为语义更清晰，后续支持多数据源时也更容易扩展。

设计目标：

1. 当 `ENABLE_MYSQL=false` 时，不初始化 MySQL 连接
2. 当 `ENABLE_MYSQL=false` 时，不注册依赖 MySQL 的旧业务接口
3. 当 `ENABLE_MYSQL=false` 时，不启动依赖 MySQL 的后台逻辑
4. 当 `ENABLE_MYSQL=false` 时，不因为 MySQL 未配置而导致整个服务启动失败
5. 当 `ENABLE_MYSQL=false` 时，SQLite 运维子系统仍可独立启动

覆盖范围：

1. MySQL 初始化
2. 基于 MySQL 的 model/service
3. 旧业务路由注册
4. 启动时的依赖检查
5. 相关测试入口

启动行为建议：

1. 先加载配置
2. 读取 `ENABLE_MYSQL`
3. 如果为 `true`，初始化 MySQL 并注册旧业务路由
4. 如果为 `false`，跳过 MySQL 初始化，并跳过旧业务路由注册
5. 再按各自开关初始化 SQLite 运维子系统

建议支持以下三种运行模式：

1. `ENABLE_MYSQL=true`，`ENABLE_OPS_SQLITE=false`，仅运行旧系统
2. `ENABLE_MYSQL=true`，`ENABLE_OPS_SQLITE=true`，旧系统和新运维子系统同时运行
3. `ENABLE_MYSQL=false`，`ENABLE_OPS_SQLITE=true`，仅运行新的 SQLite 运维子系统

第三种模式很重要，因为这会成为后续逐步退役旧 MySQL 功能的基础。

路由隔离建议：

1. 把旧 MySQL 业务路由抽到 `RegisterLegacyMySQLRoutes(r *gin.Engine)`
2. 把新运维子系统路由抽到 `RegisterOpsRoutes(r *gin.Engine)`
3. 启动时按开关决定是否注册

这样可以避免“接口还在，但调用后内部才报数据库不可用”的半失效状态。

初始化方式建议：

1. `InitConfig()`
2. `InitMySQLIfEnabled()`
3. `InitOpsSQLiteIfEnabled()`

这样做比继续依赖 `init()` 更合理，因为开关控制和多数据源初始化都需要显式时序。

API 行为建议：

1. 最好直接不注册依赖 MySQL 的旧接口
2. 如果因为兼容原因暂时不能完全不注册，至少统一返回明确错误
3. 错误文案建议固定，例如 `feature disabled: mysql legacy module is off`

这个开关不仅是功能需求，也是一种升级手段：

1. 可以先让新 SQLite 运维子系统单独跑起来
2. 可以在没有 MySQL 环境的机器上做新功能联调
3. 可以减少升级期间对旧系统的耦合影响
4. 可以为后续逐步淘汰老模块提供切换点

#### 3.1 先收敛数据访问边界

目标：

1. 先不急着全量迁移 ORM
2. 先把 `db` 的使用范围收敛起来
3. 让 MySQL 是否启用成为一个显式运行时决策

建议动作：

1. 为 MySQL 建立显式初始化函数，而不是依赖隐式 `init()`
2. 增加获取 DB 的统一入口
3. 减少 controller 直接感知 ORM 细节
4. 对新功能禁止继续沿用全局 `db`
5. 将旧业务路由注册从 `main.go` 中拆出来，受 `ENABLE_MYSQL` 控制

这一步的意义是先把结构整理出来，降低后面 ORM 迁移的爆炸半径。

#### 3.2 再迁移到 GORM v2

建议最终迁移到：

1. `gorm.io/gorm`
2. `gorm.io/driver/mysql`
3. `gorm.io/driver/sqlite`

原因：

1. 便于同时支持 MySQL 和 SQLite
2. 后续新增运维任务系统时能复用统一抽象
3. 社区维护状态更合理

代码改造重点：

1. `db.NewRecord` 需要替代
2. `Related` 需要改写为 `Preload` 或显式查询
3. `gorm.Model` 结构体标签与行为重新确认
4. `Delete`、`Updates`、关联查询、事务用法逐项检查

受影响文件大致包括：

1. [src/model/init.go](D:\Project\app-deploy-kit\src\model\init.go)
2. [src/model/auth.go](D:\Project\app-deploy-kit\src\model\auth.go)
3. [src/model/file.go](D:\Project\app-deploy-kit\src\model\file.go)
4. [src/model/music.go](D:\Project\app-deploy-kit\src\model\music.go)
5. [src/model/relationship.go](D:\Project\app-deploy-kit\src\model\relationship.go)
6. [src/model/tag.go](D:\Project\app-deploy-kit\src\model\tag.go)
7. [src/model/tagfile.go](D:\Project\app-deploy-kit\src\model\tagfile.go)
8. [src/model/user.go](D:\Project\app-deploy-kit\src\model\user.go)
9. [src/utils/safe_delete.go](D:\Project\app-deploy-kit\src\utils\safe_delete.go)
10. [src/data/data.go](D:\Project\app-deploy-kit\src\data\data.go)

### 第四阶段：为 SQLite 运维子系统落地做准备

这一步是和上一份规划文档直接衔接的。

目标：

1. 在升级后的工程基础上新增 SQLite 数据源
2. 避免新功能继续建立在旧 GORM v1 + 全局 `db` 的方式上
3. 支持在 `ENABLE_MYSQL=false` 的情况下独立运行

建议：

1. 先完成数据库初始化入口重构
2. 再接入 SQLite
3. 把 `template` / `task` / `executions` 三张表优先建在新结构上

如果不先做这一层升级，后续会出现：

1. MySQL 和 SQLite 混用同一个全局变量
2. 新功能不得不继续跟旧 ORM 设计耦合
3. 之后再迁移成本更高

### 第五阶段：测试与运行验证

目标：

1. 确认所有已有测试在 Go 1.24 下通过
2. 补足升级后最容易回归的测试点

重点验证：

1. token 生成与校验
2. 文件列表和文件上传接口
3. tag 相关增删改查
4. 用户与认证逻辑
5. 数据库初始化和配置加载

建议增加：

1. SQLite 初始化测试
2. 配置文件加载测试
3. 任务执行流水的最小闭环测试

## 建议的升级顺序

为了降低风险，推荐实际执行顺序如下：

1. 升 `go.mod` 到 `go 1.24`
2. 清理 `replace`，让依赖树先回到正常状态
3. 升 JWT 库
4. 升 Gin / CORS
5. 整理配置库
6. 拆分 `legacy-server` 和 `ops-server` 两个入口
7. 将旧业务路由和新业务路由分离
8. 收敛数据库初始化入口
9. 在旧入口保留 `ENABLE_MYSQL` 保护开关
10. 迁移 GORM v1 -> GORM v2
11. 接入 SQLite 运维任务子系统
12. 补测试并跑全量验证

## 关键风险

### 1. GORM v1 -> v2 不是机械替换

这是最大风险点。很多 API 名字相似，但行为差异不小，尤其是：

1. 关联查询
2. 更新行为
3. 零值字段更新
4. 删除行为
5. 自动时间字段

所以这一段必须单独拆开做，不能夹在别的升级里顺手处理。

### 2. 老代码里广泛使用隐式初始化

当前配置和数据库连接依赖 `init()` 完成。工具链升级后，这类隐式初始化虽然不一定立刻坏掉，但会让测试和多数据源支持都很难维护。

建议逐步改为：

1. 显式 `InitConfig()`
2. 显式 `InitMySQLIfEnabled()`
3. 显式 `InitOpsSQLiteIfEnabled()`

### 3. 历史依赖版本跨度太大

升级跨度从 `go 1.13` 到 `go 1.24`，中间跨了很多版本，不能指望一次 `go get -u` 自动收敛。

更现实的方式是：

1. 先解决编译
2. 再解决测试
3. 最后再做结构优化

### 4. 新功能不应继续建立在旧技术债上

如果 SQLite 运维系统直接写在当前全局 `db` 结构上，后面会被迫同时处理：

1. 多数据源问题
2. GORM v1 兼容问题
3. Go 1.24 升级问题

这会让风险成倍放大。

## 本次升级建议的落地方式

建议把“整体升级”和“运维子系统”拆成两个相邻但不混在一起的任务：

1. 先做 Go 1.24 工程升级
2. 再做 SQLite 运维子系统接入

如果必须并行推进，建议至少遵守这个边界：

1. 旧业务修兼容
2. 新业务按新结构实现

不要在旧 GORM v1 全局模型上继续扩展新表。

## 推荐的第一批改动范围

第一批最值得做的改动建议是：

1. 更新 `go.mod` 到 Go 1.24
2. 清理过时 `replace`
3. 替换 `jwt-go`
4. 升级 Gin 与基础中间件
5. 拆出 `legacy-server` 和 `ops-server` 两个可执行文件入口
6. 把数据库初始化从隐式 `init()` 改成显式入口
7. 在旧入口中保留 `ENABLE_MYSQL` 保护开关

完成这几项后，再开始数据库层和 SQLite 功能，会更稳。

## 结论

当前项目要适配 Go 1.24，不能只理解成“工具链升级”，本质上是一次工程基线升级。核心矛盾不在 Go 语法本身，而在于老版本 Gin、GORM v1、JWT 库、全局数据库连接和大量历史 `replace` 规则。最稳妥的路径是先完成依赖和初始化方式的升级，再把新的 SQLite 运维任务系统建立在升级后的基础设施上。
