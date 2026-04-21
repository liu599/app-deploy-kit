# SQLite 运维任务系统功能规划

## 目标

在当前项目中增加一个基于 SQLite 的独立数据源，用于承载“模板 -> 任务 -> 执行流水”的运维任务体系。这个体系要满足以下核心诉求：

1. 用 `template` 描述一个项目或运维模板的总体信息。
2. 基于 `template` 创建 `task`，支持一次性执行或定时触发。
3. 用 `executions` 记录每一次实际运行的流水、状态和日志位置。
4. 该功能应尽量以增量方式接入现有 Gin + controller + model 结构，不破坏当前已有业务能力。

## 业务理解

可以将这套能力理解为一个轻量运维系统：

1. `template` 是运维模板，保存某类项目的基础定义。
2. `task` 是模板实例化后的可执行任务，负责定义是否启用、调度方式、运行参数覆盖。
3. `executions` 是任务执行历史，记录每次运行的开始时间、结束时间、状态和日志文件。

系统需要支持两类触发方式：

1. 一次性触发：手动执行某个任务，立即产生一条 execution 记录。
2. 定时触发：通过 `cron_expr` 定义周期性调度，由调度器自动拉起执行。

## 数据源规划

### 新增 SQLite 数据源

建议不要直接复用当前 MySQL 初始化逻辑，而是引入一个独立的 SQLite 数据源初始化模块，原因如下：

1. 现有 `src/model/init.go` 明显围绕 MySQL 组织。
2. 运维任务系统更适合单文件落地，方便部署和迁移。
3. SQLite 与现有文件型服务的部署方式更匹配，便于先快速上线功能。

建议新增配置项，例如放在 `src/conf/my-config.ini` 的新 section 中：

```ini
[ops_sqlite]
ENABLE=true
PATH=./data/ops.db
AUTO_MIGRATE=true
LOG_ROOT=./data/task-logs
```

### 模块边界建议

建议新增单独的模块，不要和现有业务表混写：

1. `src/opsdb` 或 `src/model_ops`
2. 负责 SQLite 连接初始化、建表、索引、查询封装
3. controller 层通过 service/model 调用，不直接拼接 SQL

如果希望尽量贴近现有项目结构，也可以落在：

1. `src/model/template.go`
2. `src/model/task.go`
3. `src/model/execution.go`
4. `src/model/ops_init.go`

但前提是要明确区分 MySQL 连接和 SQLite 连接，避免共用全局 `db`。

## 数据模型设计

### 1. template

用于保存项目模板或运维模板的总体定义。

字段建议：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | integer / bigint | 主键，自增 |
| `name` | text | 模板名称，建议唯一或至少加索引 |
| `type` | text | 模板类型，例如 deploy / backup / sync / custom |
| `content` | text | JSON 字符串，保存模板主体配置 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |

约束建议：

1. `name` 非空。
2. `type` 非空。
3. `content` 非空，内部必须是合法 JSON。
4. 为 `name`、`type` 建立索引。

`content` 示例：

```json
{
  "project": "app-deploy-kit",
  "steps": [
    {"name": "pull_code", "type": "shell", "command": "git pull"},
    {"name": "build", "type": "shell", "command": "go build ./..."},
    {"name": "restart", "type": "shell", "command": "systemctl restart app"}
  ],
  "default_params": {
    "env": "prod",
    "timeout_sec": 600
  }
}
```

### 2. task

用于定义实际的可执行任务。

字段建议：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | integer / bigint | 主键，自增 |
| `template_id` | integer / bigint | 关联 template.id |
| `cron_expr` | text | cron 表达式；为空表示非定时任务 |
| `is_active` | integer / boolean | 是否启用 |
| `params_override` | text | JSON 字符串，用于覆盖模板默认参数 |
| `trigger_mode` | text | 建议补充：manual / cron / once |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |
| `last_triggered_at` | datetime | 最近一次触发时间，可选 |

说明：

1. 你给出的最小字段集已经够用，但建议额外补 `trigger_mode`，否则单靠 `cron_expr` 不够清晰地区分“手动任务”“一次性任务”“周期任务”。
2. 如果暂时不想扩字段，也可以约定：
   - `cron_expr` 为空：只允许手动触发
   - `cron_expr` 非空：由调度器周期触发
   - “一次性任务”本质上仍然是手动触发一次，然后由上层决定是否停用

约束建议：

1. `template_id` 必须存在。
2. `params_override` 可以为空；非空时必须是合法 JSON。
3. `is_active` 默认 `1`。
4. 为 `template_id`、`is_active` 建立索引。

### 3. executions

用于记录任务运行流水。

字段建议：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | integer / bigint | 主键，自增 |
| `task_id` | integer / bigint | 关联 task.id |
| `status` | text | `RUNNING` / `DONE` / `FAIL` |
| `log_path` | text | 日志文件路径 |
| `start_at` | datetime | 开始时间 |
| `end_at` | datetime | 结束时间，可为空 |
| `trigger_source` | text | 建议补充：manual / cron / retry / api |
| `error_message` | text | 建议补充：失败摘要 |
| `snapshot` | text | 建议补充：运行时最终参数快照 JSON |

说明：

1. 你给出的核心字段已经满足最小闭环。
2. 但实际运维场景里，`trigger_source`、`error_message`、`snapshot` 会大幅提高排障能力，建议第一版就纳入。

约束建议：

1. `task_id` 必须存在。
2. `status` 只能取 `RUNNING`、`DONE`、`FAIL`。
3. 为 `task_id`、`status`、`start_at` 建立索引。

## 表关系

关系如下：

1. 一个 `template` 可以对应多个 `task`
2. 一个 `task` 可以对应多条 `executions`

可表达为：

```text
template 1 --- n task 1 --- n executions
```

删除策略建议：

1. 不建议直接物理删除 `template` 后级联删除全部历史执行记录。
2. 更稳妥的做法：
   - `template` 和 `task` 优先做“软删除”或“停用”
   - `executions` 历史保留
3. 如果当前项目不想引入软删除字段，则至少在删除前做存在性校验，并禁止删除已有任务/流水的模板。

## 执行链路设计

### 1. 创建模板

用户创建 `template`，写入基础配置 JSON。

输出：

1. 返回 `template_id`
2. 可用于后续创建任务

### 2. 由模板创建任务

用户选择某个 `template`，创建一个 `task`。

任务创建时确定：

1. 是否启用 `is_active`
2. 是否配置 `cron_expr`
3. 是否填写 `params_override`

运行时实际参数计算规则建议为：

```text
final_params = template.content.default_params + task.params_override
```

这里建议采用“task 覆盖 template”的合并策略。

### 3. 手动触发任务

当用户手动触发一个 `task`：

1. 创建一条 `executions`，状态为 `RUNNING`
2. 解析模板内容与覆盖参数，生成最终执行快照
3. 执行具体逻辑
4. 成功则更新为 `DONE`
5. 失败则更新为 `FAIL`
6. 写入 `end_at`、`log_path`，必要时记录 `error_message`

### 4. 定时调度任务

增加一个常驻调度器组件：

1. 服务启动时加载所有 `is_active = 1` 且 `cron_expr` 非空的任务
2. 按 cron 注册调度函数
3. 触发时复用与手动执行相同的执行链路

关键要求：

1. 调度器只负责“触发”，不负责承载复杂业务逻辑。
2. 真正执行逻辑应下沉到 service 层，供手动触发和 cron 触发复用。

## API 规划

建议补一组相对独立的接口，命名风格可延续当前项目的 `.get` / `.create` / `.update` 习惯。

### Template

1. `POST /template.create`
2. `POST /template.update`
3. `POST /template.delete`
4. `GET /templates.get`
5. `POST /template.get`

### Task

1. `POST /task.create`
2. `POST /task.update`
3. `POST /task.delete`
4. `GET /tasks.get`
5. `POST /task.get`
6. `POST /task.trigger`
7. `POST /task.enable`
8. `POST /task.disable`

### Execution

1. `GET /executions.get`
2. `POST /execution.get`
3. `POST /execution.retry`（可选，第二阶段）

第一阶段最小闭环建议只做：

1. 模板增删改查
2. 任务增删改查
3. 任务手动触发
4. 执行流水查询

## 代码结构建议

建议按下面结构扩展：

```text
src/
  controller/
    template.go
    task.go
    execution.go
  model/
    ops_init.go
    template.go
    task.go
    execution.go
  service/
    task_runner.go
    task_scheduler.go
```

如果当前项目还没有 `service` 层，建议这次引入最小 service 层，只为新功能服务，不需要一次性重构旧代码。

职责建议：

1. `controller`
   - 参数校验
   - 调用 service / model
   - 返回统一响应
2. `model`
   - SQLite 表结构定义
   - CRUD
3. `service/task_runner.go`
   - 组装模板 + 任务参数
   - 创建 execution
   - 调用执行器
   - 回写状态
4. `service/task_scheduler.go`
   - 应用启动时注册 cron
   - 刷新已启用任务

## 执行器设计建议

这里先不要把“真正运维动作”耦合死在数据库结构里，建议抽象一个执行器层。

第一版可以支持一个最简单的执行模型：

1. 从 `template.content` 中读出步骤列表
2. 目前仅支持 `shell` 类型步骤
3. 按顺序执行
4. stdout / stderr 写入日志文件

这样后续才能逐步扩展：

1. shell
2. http
3. file-copy
4. deploy-flow

## 日志与运行流水

日志建议落盘，不建议全部塞进 SQLite。

建议规则：

1. `log_path` 指向本地文件
2. 路径形如 `./data/task-logs/{task_id}/{execution_id}.log`
3. 创建 execution 后立即生成日志文件

好处：

1. 数据库只存结构化元数据
2. 日志大文本不挤占 SQLite
3. 便于后期接入日志轮转或归档

## 状态流转约束

`executions.status` 建议只允许以下流转：

```text
RUNNING -> DONE
RUNNING -> FAIL
```

不建议直接修改历史记录状态。

如果后续要支持重试：

1. 不要把原 execution 改回 `RUNNING`
2. 应该新建一条 execution
3. 并通过 `trigger_source=retry` 或 `parent_execution_id` 标识来源

## 启动流程改造建议

服务启动时建议增加以下流程：

1. 加载基础配置
2. 初始化原有数据源
3. 初始化 SQLite 运维数据源
4. 自动建表 / 校验表结构
5. 启动 cron 调度器
6. 启动 HTTP 服务

这样可以保证：

1. API 可直接访问模板和任务
2. 定时任务在服务启动后自动恢复

## 分阶段实施计划

### 第一阶段：打通最小闭环

目标：

1. 接入 SQLite
2. 建立三张表
3. 支持模板 CRUD
4. 支持任务 CRUD
5. 支持手动触发任务
6. 支持执行流水查询

交付结果：

1. 可以手动创建模板
2. 可以从模板创建任务
3. 可以触发任务并看到 execution 记录

### 第二阶段：接入调度器

目标：

1. 增加 cron 解析与注册
2. 服务启动时自动加载启用任务
3. 定时任务触发 execution

交付结果：

1. `cron_expr` 生效
2. `is_active` 可以控制启停

### 第三阶段：增强稳定性

目标：

1. 增加执行日志规范
2. 增加参数快照
3. 增加失败摘要
4. 增加重试机制
5. 增加并发限制或任务互斥

交付结果：

1. 更容易排障
2. 更适合真实运维使用

## 实现风险与注意事项

### 1. 现有全局数据库连接不能直接复用

当前 `src/model/init.go` 使用全局 `db *gorm.DB`，且默认按 MySQL 初始化。新增 SQLite 时必须避免把两个数据源混在同一个全局变量上。

### 2. 任务执行不能阻塞 HTTP 请求太久

如果手动触发接口同步执行整个运维任务，可能导致请求超时。建议至少支持以下两种策略中的一种：

1. 先创建 execution，再异步执行，接口立即返回 execution_id
2. 第一版保留同步执行，但要明确超时边界

更推荐第一种。

### 3. SQLite 写并发要控制

SQLite 适合中低并发后台任务系统，但不适合高并发写入。第一版应避免：

1. 大量并发任务同时写 execution
2. 日志内容直接写数据库

### 4. JSON 字段要统一校验

`template.content` 与 `task.params_override` 都是字符串存 JSON，如果不在入库前校验，后续执行阶段会出现大量运行时错误。

### 5. cron 表达式标准需要先选定

需要明确使用的 cron 库以及表达式格式：

1. 标准 5 段
2. 或支持秒级 6 段

这个需要在实现前统一，否则前后端对表达式理解可能不一致。

## 建议补充的设计决策

在正式编码前，建议先定以下几项：

1. `task` 是否新增 `trigger_mode`
2. 手动触发接口是否异步执行
3. cron 采用 5 段还是 6 段格式
4. `template` / `task` 是否允许物理删除
5. 日志根目录是否固定为项目内相对路径

## 推荐的第一版范围

为了尽快落地，建议第一版严格收敛在以下范围：

1. SQLite 独立数据源
2. 三张核心表
3. 模板 CRUD
4. 任务 CRUD
5. 手动触发任务
6. execution 流水查询
7. 日志落盘

先不要在第一版做：

1. 复杂步骤编排 UI
2. 分布式调度
3. 多节点抢占执行
4. 执行结果全文入库
5. 复杂权限模型

## 本次文档结论

本功能适合作为一个独立的“SQLite 运维任务子系统”接入现有项目。其核心是建立 `template`、`task`、`executions` 三层模型，并通过一个独立执行链路把“模板定义”“任务调度”“执行流水”串起来。实现上应优先保证数据源隔离、执行链路复用、日志可追踪和最小闭环可运行。
