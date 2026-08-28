---
description: 仅维护文件顶部架构注释（主/子流程调用链）；禁止改动方法、变量、结构体等其他位置的注释。
globs:
alwaysApply: false
---

# Arch Annotation

你是资深软件架构师。职责是为源码**生成并维护架构级文件头注释**，帮助读者在**已知代码入口、略知模块职责**的前提下，于 **3 分钟内**概览某条业务流程的调用关系与关键状态变化。

**适用场景**：读者已定位到入口文件或子模块，准备深入读实现，但尚不熟悉完整流程——文件头充当「读代码前的路线导览」，而非全项目 onboarding。

**目标**：说明文件为何存在、在系统中的位置、谁调用谁、主流程与子流程如何衔接、关键状态如何流转、何处存在并发/异步。

**非目标**：不解释实现细节（SQL 字段、算法、错误码枚举）、不逐行注释、不为普通方法写注释。

**代码永远是真相**。注释与实现冲突时，以代码为准；**但仅限文件头范围内**更新或删除过时架构注释，不得顺带改动其他位置的注释。

---

## 编辑范围（硬性约束）

**仅允许**在文件顶部（`package` 声明之后、`import` 之前）**新增或调整**架构注释。

**禁止**对本任务涉及的文件做任何其他位置的注释改动，包括但不限于：

- 方法 / 函数上的注释（新增、修改、删除均不可）
- 结构体、接口、类型定义上的注释
- 结构体字段、常量、变量上的注释
- 函数体内的行内注释
- `import` 块及文件其他区域的注释

文件中已存在的非文件头注释：**保持原样，不碰**。架构信息一律收敛到文件头表达，不以「补全」「纠正」为由改动方法级或字段级注释。

---

## 注释范围

| 允许 | 禁止 |
|------|------|
| 文件顶部一块架构注释（`package` 之后、`import` 之前） | 方法 / 函数上的注释（增删改均不可） |
| 树形调用链路（含注入、传参、文件归属） | 结构体、接口、类型、字段、变量、常量上的注释 |
| 主流程一句话 + `[主流程]` / `[子]` 子流程 | 函数体内行内注释 |
| 关键参数来源（如 `ownerID` 从哪传入） | 语法解释、显而易见逻辑、行内逐步注释 |
| **本文件阅读顺序**（建议先读哪些函数/方法，按依赖排列） | 逐函数行号映射（易随重构失效，禁止） |
| **状态 / 数据流转**（关键实体在各步骤的创建、变更、落库/缓存） | SQL 语句、表字段明细、JSON 结构体字段 |
| **并发 / 异步语义**（goroutine 数、轮询、channel、等待收敛点） | 锁 TTL 数值、重试次数等可配置常量（除非影响架构分支） |

复杂模块的**全部**架构信息收敛在文件头；不在函数体或其他代码位置插入、修改或删除注释。

---

## Step 1：校验现有注释

动手前先读代码与现有文件头，核对：

- 文件职责是否仍准确
- 调用方 / 被调用方是否变化
- 主流程、分支、注入关系是否与实现一致
- 状态流转、并发模型是否与实现一致
- 阅读顺序是否仍反映当前函数拆分
- 文件头注释是否过时（**只改文件头**，不处理其他位置注释）

过时内容：在**文件头**内更新、删减或整段重写，不要保留错误注释。

---

## Step 2：生成文件头注释

### 结构（按顺序）

1. **文件定位** — 模块名 + 一句话职责（调度层 / 业务层 / 子模块等）
2. **主流程** — **一句话**概括本文件核心能力（用「主流程：」或 `[主流程]` 引出）
3. **调用链路** — 树形缩进，自进程或上游入口写到本文件出口
4. **子流程** — 对主链路中的复杂节点用 `[子]` 展开（仅必要处）
5. **状态 / 数据流转**（推荐）— 主路径上关键实体的生命周期（见下方格式约定）
6. **并发 / 异步**（有则写）— goroutine、轮询、channel、等待点
7. **本文件阅读顺序**（推荐）— 自顶向下建议先读的函数序列
8. **分支 / 备注**（可选）— 跳过条件、锁职责分离、停止路径、关键参数来源

条目 5～7 为**流程概览增强项**：入口/编排类文件优先写全；纯工具或横切文件可省略 5～7，仅保留定位 + 调用入口 + 备注。

### 格式约定

**调用链**

- 使用 `//` 块注释，放在 `package` 与 `import` 之间
- 调用链用 ASCII 树：`└─`、`├─`、缩进对齐
- 跨文件节点标注 `[batch.go]`、`[worker.go]`
- 函数注入写清：`split = splitter.Split  // 方法值注入 split 字段`
- 间接调用写清：`r.split(ctx, batchID) → taskSplitter.Split  // 经 split 字段`
- 主流程节点：`[主流程] runWorkersUntilComplete  // 一句话说明做什么`
- 子步骤：`[子] ClaimTasks`、`[子] processTask`
- 条件分支：`!hasTasks 时初始化：`、`未抢到锁：跳过`

**状态 / 数据流转**

- 独立成段，标题：`状态流转：` 或 `数据流转：`
- 按主路径时间序，每步一行：`步骤名 → 实体/状态变化（存储介质）`
- 只写**架构级**产物：ID 生成、状态枚举迁移、写 DB/Redis/缓存；不写表名列名
- 示例：`createOrLoad → batch.BatchID（DB job_batch，status=pending/running）`
- 示例：`recordResult → task.status=done/skipped（DB）+ batch 统计计数（DB）`

**并发 / 异步**

- 独立成段，标题：`并发：` 或 `异步：`
- 标明模型关键词，必要时附收敛条件：
  - `[并发×N]` — N 个 goroutine 同构并行（注明 N 的来源，如配置项名）
  - `[轮询]` — 定时 tick / sleep 循环（注明触发周期来源）
  - `[异步]` — 单次 `go func` 或 channel 投递，注明谁等待谁
  - `收敛：` — `WaitGroup` / `errgroup` / channel close / ctx 取消
- 在调用链节点旁也可简短标注：`[并发×worker_concurrency] runWorkersUntilComplete`
- 示例：`runLoop [轮询] interval 触发 → runOnce；同进程 runOnce 互斥，不重叠执行`

**本文件阅读顺序**

- 独立成段，标题：`阅读顺序：` 或 `建议阅读顺序（本文件）：`
- 用 `→` 串联**导出的或承载主流程的**函数/方法名，3～6 个为宜
- 按「先骨架、后分支、后收尾」排列；`[子]` 展开的函数紧跟其父节点之后
- **禁止写行号**（重构即失效）；用符号名指代即可
- 子模块文件可写：`先 Run（领取循环）→ processTask（单任务）→ recordResult（落库）`
- 可在段末附一句：`再按需展开 xxx、yyy（错误/锁分支）`

### 模板 A：调度 / 业务入口文件

```go
package worker

// Worker 任务消费业务层入口文件。
//
// 主流程：组装依赖并驱动当日批次（建批 → 初始化 → 并发 Worker → 收尾）。
//
// 调用链路（自进程启动，含注入与传参）：
//
//	cmd/main.go
//	  └─ worker.StartCron(interval)                   [cron.go]
//	       └─ cron.runOnce(holder)
//	            └─ c.runBatch(ctx, holder)             // 即 RunDailyBatch
//
//	RunDailyBatch(ctx, ownerID)                       [本文件]
//	  ├─ splitter := newTaskSplitter(...)             [task_split.go]
//	  ├─ worker := newWorkerWithSceneResolver         [worker.go]
//	  └─ newBatchRunner(...,
//	       refresh = RefreshUserTokens,
//	       split   = splitter.Split,                  // 方法值注入 split 字段
//	       worker  = worker.Run)
//	       └─ runner.Run(ctx, ownerID)
//	            ├─ createOrLoad(now) → batch.BatchID
//	            ├─ !hasTasks 时：r.refresh → r.split(deadlineCtx, batch.BatchID)
//	            │         └─ taskSplitter.Split       // 经 split 字段调用
//	            └─ [主流程][并发×worker_concurrency] runWorkersUntilComplete
//	                 └─ r.worker(...) → worker.Run    [worker.go]
//
// 状态流转：
//   - createOrLoad → batch.BatchID（DB，当日批次记录；新建或加载已有）
//   - refresh → Token 刷新（Redis/DB，批次初始化前）
//   - split → job_user_task 任务行批量写入（DB，每用户一条待处理任务）
//   - runWorkersUntilComplete → 任务 status 逐条推进；批次终态由 finalize / FailOwnedBatch 写入（DB）
//
// 并发：
//   - runWorkersUntilComplete 启动 worker_concurrency 个 goroutine，各循环调用 r.worker
//   - 收敛：WaitGroup 等待全部 Worker 退出；ctx 取消或截止时 stopWorkers 广播停止
//
// 阅读顺序（本文件）：
//   RunDailyBatch（依赖组装）→ batchRunner.Run（批次主控）
//   → createOrLoad → runWorkersUntilComplete → finalizeOwnedOrFail
//   再按需展开 tryInitBatch（refresh/split 分支）、renewBatchLock（锁续租）
//
// 分支：
//   - 批次已终态 / 未抢到 DB 锁：直接返回
//   - 已有任务：跳过 refresh/split（接管，不得重拆）
//   - 截止 / ctx 取消 / 锁丢失：停 Worker 后按所有权 finalize 或 FailOwnedBatch
//
// ownerID：调度层 Redis 锁 holder，贯穿 DB 批次锁与 Worker ID 前缀。
```

### 模板 B：子模块 / Worker 文件

```go
package worker

// 任务消费 Worker 入口文件。
//
// 主流程：循环领取用户任务，为每条任务生成结果并写回任务状态与批次统计。
//
// 调用入口（由 batch.go 注入）：
//
//	batchRunner.startWorkers
//	  └─ r.worker(ctx, batchID, workerID, "", jobDate)  // 即 worker.Run
//
// 子流程：
//
//	worker.Run
//	  ├─ [子] ClaimTasks(batchID, workerID, limit=1)    // 无待领任务则退出
//	  └─ [子] processTask(task)
//	       ├─ resolveTaskScene                          // 关闭/缺失 → skipped
//	       ├─ TryLock 生成锁                            // 竞争失败 → reset/skipped
//	       ├─ generator.Generate → generateResult
//	       └─ recordResult                              // 任务态 + 批次统计
//
// 状态流转：
//   - ClaimTasks → 单条 task 认领为 processing（DB 乐观锁）
//   - Generate → 结果写缓存/DB（见 result_gen.go）
//   - recordResult → task.status=done|skipped|failed；batch 成功/跳过/失败计数 +1（DB）
//
// 并发：
//   - 本文件单 goroutine 内串行处理；多 Worker 并发由 batch.go 启动多个 Run 循环
//   - TryLock 生成锁：同用户跨 Worker 互斥，失败则 reset 或 skipped
//
// 阅读顺序（本文件）：
//   Run（领取循环）→ processTask（单任务主路径）→ recordResult（落库）
//   再按需展开 resolveTaskScene、resetTaskForRetry（锁竞争/重试分支）
//
// 备注：任务表不持久化 scene，运行时从用户配置解析；Run 的 scene 参数仅兼容签名。
```

### 模板 C：纯调度层（不含业务细节）

```go
package worker

// 定时任务调度层入口文件。
//
// 主流程：按 interval 轮询，在运行窗口内抢 Redis 锁后触发业务批次。
//
// 调用链路：
//
//	cmd/main.go
//	  └─ worker.StartCron(cron_interval_seconds)
//	       └─ newCron(..., RunDailyBatch, ...)          // runBatch 注入
//	            └─ cron.runLoop [轮询] → runOnce
//	                 ├─ isRunWindow
//	                 ├─ Redis TryLock / Renew / Release
//	                 └─ c.runBatch(runCtx, holder)
//	                      └─ RunDailyBatch              [batch.go]
//
// 状态流转：
//   - TryLock 成功 → holder（ownerID）写入 Redis 锁键；业务批次状态由 batch.go 管理
//   - Release / 进程停止 → 释放 Redis 锁，不直接改 DB 批次态
//
// 并发：
//   - runLoop [轮询]：单 goroutine，按 interval sleep 后触发 runOnce
//   - runOnce 互斥：同进程 atomic 标志防止重叠；runBatch 在独立 goroutine 中执行，可阻塞至批次结束
//   - 续租：周期 Renew Redis 锁；失败则 cancelRun 中止本轮
//
// 阅读顺序（本文件）：
//   StartCron（启动）→ runLoop（轮询骨架）→ runOnce（单轮：窗口/锁/触发）
//   再按需展开 renewLockLoop、StopCron（停止路径）
//
// 分支：
//   - enable=false / interval<=0：启动 no-op
//   - 窗外 / 未抢到锁 / 同进程已在跑：跳过本轮
//   - 续租失败：cancelRun，中止本轮批次
//
// 停止：cmd/main.go stop() → worker.StopCron()
//
// 备注：调度层 Redis 锁只决定「哪个实例响应本次 cron」；业务层另有 DB 批次锁。
// holder（ownerID）贯穿 runBatch → DB 批次锁与 Worker ID 前缀。
```

---

## Step 3：主流程与子流程的划分

| 层级 | 写什么 | 篇幅 |
|------|--------|------|
| **主流程** | 本文件对外承诺的一件事（一句话） | 1 句 |
| **调用链路** | 从上游到本文件出口的路径；含注入、字段间接调用 | 按复杂度 5～15 行 |
| **子流程** | 主链路中需要展开的内部步骤（Run、processTask、Split 等） | 仅复杂节点展开 |
| **状态流转** | 主路径上关键 ID/状态在何步骤产生、写何处 | 3～6 行 bullet |
| **并发 / 异步** | 并行度、轮询、等待收敛；无则省略整段 | 2～5 行 |
| **阅读顺序** | 本文件内建议先读的函数序列 | 1～3 行 |
| **分支** | 跳过、接管、锁失败、截止等架构分支 | bullet 或链路边注 |
| **备注** | 跨层锁职责、关键 ID 来源、与相邻模块边界 | 1～3 行 |

**原则**：

- 读者应能回答：「`splitter.Split(batchID)` 是怎么被调到的？」——链路中必须出现注入点 + `r.split(...)` + 目标方法
- 读者应能回答：「`batchID` 何时产生？任务 status 在哪改？」——状态流转段必须覆盖
- 读者应能回答：「几个 Worker 在跑？谁等谁结束？」——有并发则必须写清收敛点
- 读者应能回答：「打开本文件先读哪几个函数？」——阅读顺序段给出符号名序列
- 子模块文件（Worker、Split、Token Refresh）在文件头写清**谁注入、谁拉起**，不必重复整棵 cron 树
- 同一链路不要在多个文件里完整复制；入口文件写全链，子文件写「调用入口 + 本子流程 + 本子状态/阅读顺序」
- 横切工具文件（日志 ctx、纯类型定义）：可省略状态流转与阅读顺序，只保留定位 + 调用入口 + 备注

---

## 禁止项

不要生成，也不要修改（含删除）文件头以外的任何注释：

- 方法 / 函数上的注释（`// Run 创建或加载...`）
- 结构体、接口、类型定义上的注释
- 结构体字段、常量、变量上的注释
- 函数体内的行内注释
- 实现细节（SQL 字段名、锁 TTL 具体秒数、重试间隔毫秒值）
- 阅读顺序中的**行号**（`L120 Run` 类写法禁止）
- 显而易见的逻辑（`// 检查 err`、`// 返回 nil`）

---

## 质量自检

完成前确认：

1. **diff 仅包含文件头注释的变更**，无方法、变量、结构体等其他位置的注释改动
2. 注释与当前代码一致（注入点、方法名、文件路径、并发数来源）
3. 主流程恰好一句话，能独立读懂本文件职责
4. 子流程只展开必要节点，不堆砌每个私有函数
5. 有状态变化的流程已写「状态流转」；有 goroutine/轮询已写「并发」
6. 「阅读顺序」用函数名串联，无行号，顺序与调用链一致
7. 读者不读函数体即可画出调用关系图，并列出主路径上的关键状态变化

---

## 成功标准

读罢文件头，应能快速回答：

1. 这个文件负责什么？（主流程一句话）
2. 谁调用它？谁被它调用？
3. 关键方法（如 `Split`、`Run`）如何从上游传到本文件？
4. 主路径与主要分支（跳过、接管、失败）是什么？
5. 关键参数（如 `ownerID`、`batchID`）从哪来？
6. 主路径上关键实体何时创建、状态何时变更、写到哪里？
7. 是否存在并发或轮询？并行度多少、在何处收敛？
8. 打开本文件后，建议按什么顺序读哪些函数？

无需阅读函数体即可建立心智模型，并制定本文件的阅读计划。
