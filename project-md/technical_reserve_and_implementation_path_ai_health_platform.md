# AI基层居民健康管理与数据智能平台：完整技术储备与技术实现路径

## 1. 文档定位

本文档用于从技术负责人视角，系统规划“AI驱动的基层居民健康管理与数据智能平台”的完整技术储备、系统架构、核心技术能力、研发阶段、工程实现路径和长期演进路线。

平台当前定位不是单一 C 端健康 App，也不是单纯 AI 问答机器人，而是：

> 以 B 端社区基层组织、健康管理机构、体检中心、医院科室为服务入口，以 C 端居民协同参与为数据闭环，以 AI 自动解析、结构化、归档、随访、预警和健康记忆为核心能力，沉淀可信、连续、可计算、可建模的健康数据资产，逐步支撑健康管理垂类模型、专病管理模型、诊疗辅助模型和区域健康智能。

---

## 2. 总体技术目标

### 2.1 短期目标

建设一个可落地的 B+C 协同健康管理平台，实现：

1. 基层组织可以高效为居民建档、上传资料、查看健康摘要、管理重点人群、创建随访任务。
2. 居民 C 端可以查看健康档案、上传报告、确认 AI 归档、接收提醒、完成随访和健康记录。
3. AI 可以自动解析体检报告、检验单、病历、处方等资料，生成结构化数据、半结构化摘要、重点关注项和待确认归档卡。
4. 系统通过用户或工作人员确认，将 AI 候选结果转化为可信健康档案。
5. 已确认健康数据可以驱动趋势分析、风险预警、复查提醒、随访任务和健康报告。

### 2.2 中期目标

构建健康数据智能底座：

1. 形成居民长期健康时间轴。
2. 形成结构化健康事实库。
3. 形成半结构化健康摘要库。
4. 形成健康记忆与 RAG 上下文体系。
5. 形成风险规则、预警事件和随访干预闭环。
6. 支撑社区基层、健康管理机构、医院科室、体检中心等多场景协同。

### 2.3 长期目标

沉淀可持续进化的健康模型能力：

1. 健康管理垂类模型。
2. 高血压、糖尿病、高尿酸、肥胖、老年慢病等专病管理模型。
3. 检后异常追踪模型。
4. 区域健康趋势分析与公共卫生预警模型。
5. 面向医生和基层工作人员的诊疗辅助决策支持能力。

---

## 3. 总体技术架构

### 3.1 架构总览

```text
前端应用层
  ├── B端基层健康管理工作台 Web
  ├── C端居民小程序 / App
  └── 管理后台 / 运营后台

API接入层
  ├── API Gateway
  ├── Gin HTTP API
  ├── 鉴权认证
  ├── 限流熔断
  └── 审计埋点

业务服务层
  ├── 用户与居民服务
  ├── 组织与权限服务
  ├── 健康资料服务
  ├── 健康档案服务
  ├── 归档确认服务
  ├── 随访任务服务
  ├── 风险预警服务
  ├── 提醒通知服务
  ├── 健康报告服务
  └── AI编排服务 Health AI Orchestrator

流程编排层
  └── Temporal Workflow / Activity / Signal / Timer

AI能力层
  ├── 模型服务 LLM
  ├── 多模态视觉模型
  ├── OCR 服务
  ├── Embedding 服务
  ├── RAG 检索服务
  ├── 健康记忆服务
  └── Prompt / Schema / Eval 管理

数据层
  ├── PostgreSQL 健康事实库
  ├── pgvector 向量检索与健康记忆
  ├── Redis 缓存、短期会话、限流
  ├── OSS / MinIO 原始资料存储
  ├── Elasticsearch 可选全文检索
  └── 日志与监控系统
```

### 3.2 各层职责

| 层级 | 核心职责 | 关键技术 |
|---|---|---|
| 前端应用层 | B端工作台、C端居民协同、运营管理 | Vue/React/小程序/App |
| API接入层 | 鉴权、路由、限流、统一入口 | Gin、JWT、RBAC |
| 业务服务层 | 用户、居民、档案、随访、风险、提醒、归档 | Go、PostgreSQL、Redis |
| 流程编排层 | 长流程、异步、重试、等待确认、定时任务 | Temporal |
| AI能力层 | 模型调用、Prompt、结构化抽取、RAG、记忆 | 模型服务、Eino/自研编排 |
| 数据层 | 可信事实、原始资料、向量记忆、审计日志 | PostgreSQL、pgvector、OSS |

---

## 4. 核心技术原则

### 4.1 模型不直接写正式档案

AI 输出不能直接进入正式健康档案，必须先进入待确认归档区。

```text
AI解析结果
→ archive_drafts 待确认归档卡
→ 用户 / 工作人员确认或编辑
→ 正式 health_records / health_metric_records
```

价值：

1. 降低 AI 幻觉风险。
2. 提升数据可信度。
3. 满足健康数据审计和追溯要求。
4. 为后续模型训练提供高质量确认样本。

### 4.2 结构化事实优先于向量检索

以下场景必须优先查询结构化数据库：

1. 当前用药。
2. 过敏史。
3. 慢病史。
4. 血压、血糖、尿酸、血脂等指标趋势。
5. 风险预警规则。
6. 复查、随访、用药提醒。

RAG 主要用于：

1. 公共健康知识问答。
2. 医学知识解释。
3. 健康宣教内容。
4. 个人历史摘要辅助理解。
5. 健康记忆检索。

### 4.3 规则判断风险，AI 解释风险

第一阶段不要让模型直接决定风险等级。推荐：

```text
结构化数据 + 风险规则
→ 生成 risk_alert
→ AI 生成居民可读解释和行动建议
```

### 4.4 长流程交给 Temporal

以下流程应交给 Temporal：

1. 报告解析。
2. 等待用户确认归档。
3. 复查提醒。
4. 用药提醒。
5. 随访任务。
6. 周期健康报告。
7. 风险预警处理闭环。
8. 批量导入与批量解析。

### 4.5 AI调用必须可观测、可审计、可评估

每次模型调用必须记录：

1. trace_id。
2. task_type。
3. model_name。
4. prompt_template_id。
5. 输入快照。
6. 输出快照。
7. 结构化解析结果。
8. token 用量。
9. 延迟。
10. 成功失败状态。
11. 错误信息。
12. 用户反馈和确认结果。

---

## 5. 技术储备规划

## 5.1 基础工程技术储备

### 5.1.1 Go / Gin 服务体系

用途：

1. 统一 API 服务。
2. B端、C端、后台服务接口。
3. 权限认证。
4. 业务状态管理。
5. Temporal Workflow 启动入口。

需要储备：

1. Gin 项目分层规范。
2. 中间件体系。
3. 统一错误码。
4. 统一日志 Trace。
5. DTO / Entity / Repository / Service 分层。
6. OpenAPI 文档生成。

### 5.1.2 PostgreSQL 数据事实库

用途：

1. 保存正式健康事实。
2. 保存结构化指标。
3. 保存归档草稿。
4. 保存风险提醒。
5. 保存随访任务。
6. 保存 AI 调用日志。

需要储备：

1. JSONB 与结构化字段混合设计。
2. GIN 索引。
3. 复合索引。
4. 分区表预研。
5. 审计字段规范。
6. 多租户数据隔离设计。

### 5.1.3 pgvector 向量能力

用途：

1. 健康记忆检索。
2. 个人健康上下文 RAG。
3. 公共健康知识库 RAG。
4. 报告摘要相似检索。
5. 专病知识召回。

需要储备：

1. embedding 生成。
2. 向量入库。
3. HNSW / IVFFLAT 索引。
4. 混合检索：关键词 + 向量 + 结构化过滤。
5. top_k、score_threshold、rerank 策略。

### 5.1.4 Redis

用途：

1. 短期对话上下文缓存。
2. 登录态缓存。
3. 限流。
4. 任务幂等锁。
5. 用户最近健康摘要缓存。

需要储备：

1. Redis key 规范。
2. TTL 设计。
3. 分布式锁。
4. 热点数据缓存。
5. 限流桶。

### 5.1.5 OSS / MinIO 对象存储

用途：

1. 存储原始报告图片。
2. 存储 PDF。
3. 存储 OCR 中间结果。
4. 存储导出的健康报告。
5. 存储附件和批量导入文件。

需要储备：

1. 文件签名上传。
2. 私有访问。
3. 临时下载链接。
4. 文件哈希去重。
5. 文件生命周期管理。
6. 敏感资料访问审计。

---

## 5.2 Temporal 工作流技术储备

### 5.2.1 Temporal 在平台中的定位

Temporal 负责长期、可靠、可恢复的业务流程。

它不负责 AI 理解本身，而是负责：

1. 任务编排。
2. 失败重试。
3. 异步处理。
4. 用户确认等待。
5. 定时提醒。
6. 流程状态持久化。
7. Signal 驱动业务继续执行。

### 5.2.2 必备 Workflow

#### ReportAnalysisWorkflow

用于报告、检验单、处方、病历等资料解析。

```text
上传资料
→ 保存原始文件
→ OCR/视觉解析
→ 文档类型识别
→ 结构化提取
→ 摘要生成
→ 关注项生成
→ AI解读生成
→ 待确认归档生成
→ 通知用户/工作人员
→ 等待确认
→ 正式归档
→ 风险评估
→ 健康记忆更新
```

#### ArchiveConfirmWorkflow

用于管理待确认归档生命周期。

```text
生成归档草稿
→ 通知确认
→ 等待用户/工作人员操作
→ 确认 / 编辑确认 / 忽略 / 过期
→ 写入正式健康档案
→ 记录确认日志
```

#### RiskEvaluateWorkflow

用于风险评估和预警事件生成。

```text
正式健康数据变更
→ 查询规则
→ 计算风险
→ 生成预警
→ AI生成解释
→ 通知居民/工作人员
→ 生成随访或复查任务
```

#### FollowupWorkflow

用于社区和健康师随访。

```text
创建随访任务
→ 通知工作人员/居民
→ 填写随访内容
→ AI生成随访摘要
→ 识别风险
→ 生成下次任务或干预建议
→ 完成闭环
```

#### PeriodicHealthSummaryWorkflow

用于周报、月报、阶段性健康总结。

```text
定时触发
→ 查询周期内健康数据
→ 查询风险和随访记录
→ 生成周期健康报告
→ 更新健康记忆
→ 通知用户或工作人员
```

#### ReminderWorkflow

用于用药、复查、随访、记录提醒。

```text
创建提醒
→ 等待提醒时间
→ 检查用户偏好和免打扰
→ 发送通知
→ 等待反馈
→ 记录提醒结果
```

### 5.2.3 Temporal 技术要求

需要储备：

1. Workflow 与 Activity 设计规范。
2. Retry Policy。
3. Timeout Policy。
4. Signal 使用。
5. Query Workflow 状态。
6. Workflow 版本兼容。
7. 幂等 Activity。
8. 长流程补偿机制。
9. Worker 部署与监控。
10. 死信与失败重放策略。

---

## 5.3 AI 编排技术储备

### 5.3.1 Health AI Orchestrator 定位

Health AI Orchestrator 是模型服务与业务系统之间的 AI 编排层。

它不负责业务状态最终决策，而负责：

1. Prompt 管理。
2. 模型路由。
3. 输出 Schema 管理。
4. 工具调用。
5. RAG 检索。
6. 结构化抽取。
7. 结果校验。
8. AI 调用日志。
9. 模型评估数据采集。

### 5.3.2 Orchestrator 对外接口

建议第一阶段定义以下接口：

```go
type HealthAIOrchestrator interface {
    AnalyzeMedicalDocument(ctx context.Context, req AnalyzeMedicalDocumentRequest) (*AnalyzeMedicalDocumentResult, error)
    ExtractHealthSignals(ctx context.Context, req ExtractHealthSignalsRequest) (*ExtractHealthSignalsResult, error)
    GenerateArchiveDrafts(ctx context.Context, req GenerateArchiveDraftRequest) (*GenerateArchiveDraftResult, error)
    GenerateRiskExplanation(ctx context.Context, req GenerateRiskExplanationRequest) (*GenerateRiskExplanationResult, error)
    GenerateResidentHealthSummary(ctx context.Context, req GenerateResidentHealthSummaryRequest) (*GenerateResidentHealthSummaryResult, error)
    AnswerHealthQuestion(ctx context.Context, req AnswerHealthQuestionRequest) (*AnswerHealthQuestionResult, error)
    GenerateFollowupSummary(ctx context.Context, req GenerateFollowupSummaryRequest) (*GenerateFollowupSummaryResult, error)
    GeneratePeriodicHealthReport(ctx context.Context, req GeneratePeriodicHealthReportRequest) (*GeneratePeriodicHealthReportResult, error)
}
```

### 5.3.3 可控 Agent Flow

第一阶段不建议做开放式多 Agent，而是做可控 Flow。

核心流程：

```text
InputRouter
→ IntentClassifier
→ ContextPlanner
→ FlowSelector
→ ToolExecutor
→ ResultValidator
→ ResultComposer
```

#### IntentClassifier

识别输入意图：

```text
report_upload
health_record
general_qa
medication_consult
trend_query
archive_confirm
followup_response
reminder_request
emotion_support
```

#### ContextPlanner

判断本次任务需要哪些上下文：

```text
结构化健康事实
当前用药
过敏史
慢病史
近期报告
健康记忆
公共知识库
当前对话上下文
风险提醒
随访记录
```

#### FlowSelector

选择具体处理流：

```text
ReportAnalysisFlow
HealthRecordExtractFlow
MedicationRiskFlow
GeneralQAFlow
TrendSummaryFlow
FollowupFlow
ArchiveConfirmFlow
```

### 5.3.4 Eino 或自研编排层

当前如果团队以 Go 为主，优先方案：

```text
Go 自研轻量 AI Flow + Eino 可选增强
```

第一阶段可以不强依赖复杂框架，先封装：

1. Prompt Template。
2. Model Client。
3. Tool Registry。
4. JSON Schema Validator。
5. RAG Retriever。
6. AI Call Logger。
7. Flow Runner。

后续如果 AI 流程复杂化，再引入：

1. Eino。
2. LangGraph Python 服务。
3. 云厂商 Agent Workflow。

### 5.3.5 模型输出 Schema 化

所有核心 AI 任务必须使用稳定 JSON Schema。

必须 Schema 化的任务：

1. 报告解析。
2. 指标提取。
3. 处方识别。
4. 病历事件提取。
5. 健康信号提取。
6. 重点关注项生成。
7. 归档草稿生成。
8. 风险解释。
9. 随访摘要。
10. 健康报告。

---

## 5.4 健康数据标准化技术储备

### 5.4.1 指标字典

必须建立统一指标字典。

字段建议：

```text
metric_code
metric_name_cn
metric_name_en
alias_names
category
standard_unit
normal_range_male
normal_range_female
normal_range_child
unit_convert_rules
source_mapping_rules
risk_level_rules
enabled
```

首批指标：

1. 血压。
2. 血糖。
3. 糖化血红蛋白。
4. 体重。
5. BMI。
6. 尿酸。
7. 总胆固醇。
8. 甘油三酯。
9. HDL-C。
10. LDL-C。
11. ALT。
12. AST。
13. 肌酐。
14. eGFR。
15. 白细胞。
16. 血红蛋白。
17. 尿蛋白。
18. 尿糖。

### 5.4.2 单位标准化

必须处理不同报告单位差异。

示例：

```text
血糖：mg/dL ↔ mmol/L
胆固醇：mg/dL ↔ mmol/L
肌酐：mg/dL ↔ μmol/L
尿酸：mg/dL ↔ μmol/L
体重：斤 ↔ kg
```

### 5.4.3 医疗文档类型标准

首批类型：

```text
lab_report          检验报告
exam_report         检查报告
checkup_report      体检报告
medical_record      病历记录
prescription        处方
discharge_summary   出院小结
medication_photo    药品照片
self_record         用户自述记录
followup_record     随访记录
```

### 5.4.4 数据质量标记

所有 AI 提取数据建议包含：

```text
source_type
source_id
extract_method
confidence
confirm_status
confirmed_by
confirmed_at
quality_level
```

---

## 5.5 风险规则与预警技术储备

### 5.5.1 风险引擎定位

风险引擎负责基于结构化健康事实和规则生成风险提醒。

AI 不直接决定风险，只负责解释和生成易懂建议。

### 5.5.2 风险规则类型

1. 单指标异常。
2. 多指标组合异常。
3. 趋势变化异常。
4. 复查逾期。
5. 用药依从性异常。
6. 随访逾期。
7. 生活方式长期异常。
8. 重点人群风险。
9. 公共卫生异常聚集。

### 5.5.3 风险规则表示

第一阶段可用简单规则表：

```text
rule_code
rule_name
metric_code
operator
threshold_value
unit
age_min
age_max
gender
severity
suggestion_template
enabled
```

后续可升级为：

1. 表达式规则。
2. DSL 规则。
3. 规则树。
4. 机器学习风险模型。
5. 专病风险模型。

---

## 5.6 RAG 与健康记忆技术储备

### 5.6.1 RAG 分类

平台需要两类 RAG：

#### 公共健康知识 RAG

用于：

1. 指标解释。
2. 健康宣教。
3. 慢病知识。
4. 用药注意。
5. 体检建议。

#### 个人健康上下文 RAG

用于：

1. 历史报告摘要。
2. 长期健康画像。
3. 已确认重点关注项。
4. 近期随访记录。
5. 健康记忆。

### 5.6.2 健康记忆类型

```text
fact_memory          事实记忆：过敏、用药、慢病
state_memory         状态记忆：近期健康状态
risk_memory          风险记忆：长期关注项
preference_memory    偏好记忆：解释偏好、提醒偏好
summary_memory       摘要记忆：体检摘要、周期总结
behavior_memory      行为记忆：运动、饮食、睡眠习惯
family_memory        家庭记忆：家庭成员健康管理关系
```

### 5.6.3 健康记忆写入原则

自动写入：

1. 已确认过敏史。
2. 已确认当前用药。
3. 已确认慢病档案。
4. 已确认重要异常指标。
5. 已确认报告摘要。
6. 周期健康报告总结。

需要确认后写入：

1. 用户自述症状。
2. 情绪状态。
3. 睡眠长期问题。
4. 饮食习惯。
5. 家庭成员信息。

不写入：

1. 普通闲聊。
2. 低置信度提取结果。
3. 用户忽略的内容。
4. 模型推测出的诊断。
5. 一次性无长期价值问题。

---

## 5.7 数据治理与安全合规技术储备

### 5.7.1 权限体系

必须支持：

1. 居民授权机构查看。
2. 居民授权健康师查看。
3. 居民授权家庭成员查看。
4. 机构内角色权限。
5. 社区人员数据范围。
6. 管理员审计权限。
7. 数据导出权限。

### 5.7.2 数据隔离

需要支持：

1. 用户级隔离。
2. 家庭成员隔离。
3. 组织级隔离。
4. 多机构授权隔离。
5. 脱敏数据与原始数据隔离。

### 5.7.3 敏感数据处理

必须具备：

1. 加密存储。
2. 访问审计。
3. 数据脱敏。
4. 最小权限。
5. 授权可撤销。
6. 数据导出留痕。
7. AI调用输入脱敏策略。

### 5.7.4 AI安全边界

AI 输出必须遵守：

1. 不替代医生诊断。
2. 不直接开药。
3. 不给确定性诊断结论。
4. 对风险给出就医和复查建议。
5. 用药问题必须提示咨询医生或药师。
6. 高风险症状必须建议及时就医。

---

## 5.8 模型评估与反馈闭环技术储备

### 5.8.1 为什么需要评估闭环

平台后续要做垂类模型和专病模型，必须从第一天沉淀可评估数据。

### 5.8.2 评估指标

报告解析类：

1. OCR准确率。
2. 文档类型识别准确率。
3. 指标提取准确率。
4. 单位识别准确率。
5. 异常项识别准确率。
6. 归档确认率。
7. 用户编辑率。
8. 用户忽略率。

随访类：

1. 随访摘要采纳率。
2. 风险识别命中率。
3. 任务完成率。
4. 逾期率。
5. 干预后指标改善率。

问答类：

1. 用户满意度。
2. 引用知识命中率。
3. 个性化上下文命中率。
4. 安全边界违规率。

模型飞轮类：

1. 有效结构化样本数。
2. 已确认样本数。
3. 专病样本覆盖数。
4. 随访反馈样本数。
5. 干预结果样本数。

---

## 6. 核心系统模块规划

## 6.1 B端基层健康管理工作台

### 6.1.1 服务对象

1. 社区基层组织。
2. 家庭医生团队。
3. 健康管理机构。
4. 体检中心。
5. 医院专科科室。

### 6.1.2 核心模块

1. 工作台首页。
2. 居民管理。
3. 居民健康档案。
4. 报告上传与解析。
5. AI居民摘要。
6. 风险标签与重点人群。
7. 随访任务。
8. 复查提醒。
9. 健康宣教。
10. 服务统计。

### 6.1.3 工作台首页

核心卡片：

```text
今日待随访
待确认资料
高风险居民
复查逾期
新上传报告
异常指标列表
AI重点关注
居民消息
```

### 6.1.4 居民详情页

核心内容：

```text
居民基础信息
健康标签
AI健康摘要
重点关注项
最近报告
异常指标
健康时间轴
随访记录
复查提醒
授权状态
```

---

## 6.2 C端居民协同端

### 6.2.1 服务对象

1. 普通居民。
2. 慢病居民。
3. 老年人家庭成员。
4. 减重管理用户。
5. 体检用户。
6. 家庭健康代管者。

### 6.2.2 核心模块

1. 首页。
2. AI健康助手。
3. 上传报告。
4. 待确认归档。
5. 健康档案馆。
6. 健康趋势。
7. 风险提醒。
8. 健康报告。
9. 随访问卷。
10. 授权管理。
11. 家庭成员管理。

### 6.2.3 C端核心行为

```text
查看健康档案
上传健康资料
确认AI归档
补充健康记录
完成随访问卷
接收提醒
查看AI解读
授权机构查看
```

---

## 6.3 AI资料解析中心

### 6.3.1 支持资料类型

```text
体检报告
检验报告
检查报告
处方
药品照片
病历
出院小结
随访记录
语音记录
用户自述
```

### 6.3.2 解析结果

```text
原始资料
OCR文本
文档类型
结构化指标
诊断/事件/用药信息
异常项
重点关注项
半结构化摘要
AI解读报告
归档候选卡
```

---

## 6.4 归档确认中心

### 6.4.1 归档类型

```text
指标记录
用药记录
过敏记录
慢病记录
检查结论
重点关注项
复查提醒
随访任务
健康摘要
健康记忆
```

### 6.4.2 操作

```text
确认
编辑确认
忽略
批量确认
转人工复核
发送居民确认
```

---

## 6.5 风险预警中心

### 6.5.1 风险来源

1. 单指标异常。
2. 趋势异常。
3. 复查逾期。
4. 随访逾期。
5. 用药风险。
6. 生活方式异常。
7. 重点人群规则。

### 6.5.2 风险处理闭环

```text
风险触发
→ 生成风险事件
→ AI生成解释
→ 通知居民/工作人员
→ 生成随访或复查任务
→ 处理反馈
→ 风险关闭或持续跟踪
```

---

## 6.6 随访与干预中心

### 6.6.1 典型场景

1. 高血压随访。
2. 糖尿病随访。
3. 高尿酸随访。
4. 肥胖/减重管理。
5. 体检异常追踪。
6. 老年人健康管理。
7. 院后随访。

### 6.6.2 AI赋能

1. 随访问卷生成。
2. 随访记录摘要。
3. 风险识别。
4. 下次随访建议。
5. 健康宣教生成。
6. 服务报告生成。

---

## 7. 核心数据对象规划

## 7.1 居民对象

```text
resident
  id
  user_id
  name
  gender
  birthday
  phone
  id_card_hash
  org_id
  tags
  status
  created_at
  updated_at
```

## 7.2 健康资料对象

```text
health_source_material
  id
  resident_id
  uploader_id
  uploader_type
  material_type
  file_url
  file_hash
  source_channel
  parse_status
  archive_status
  created_at
```

## 7.3 解析结果对象

```text
material_parse_result
  id
  material_id
  ocr_text
  parsed_json
  document_type
  confidence
  model_name
  status
  error_message
  created_at
```

## 7.4 医疗文档对象

```text
medical_document
  id
  resident_id
  material_id
  document_type
  title
  hospital_name
  department
  document_date
  summary
  status
  created_at
```

## 7.5 健康指标对象

```text
health_metric_record
  id
  resident_id
  metric_code
  metric_name
  value_number
  value_text
  unit
  reference_range
  abnormal_flag
  record_time
  source_type
  source_id
  confirm_status
  confidence
  created_at
```

## 7.6 归档草稿对象

```text
archive_draft
  id
  resident_id
  source_type
  source_id
  archive_type
  title
  payload
  confidence
  status
  created_by_ai_task_id
  confirmed_by
  confirmed_at
  created_at
```

## 7.7 风险提醒对象

```text
risk_alert
  id
  resident_id
  rule_id
  alert_type
  severity
  title
  evidence
  explanation
  suggestion
  status
  triggered_at
  resolved_at
```

## 7.8 随访任务对象

```text
followup_task
  id
  resident_id
  org_id
  assignee_id
  followup_type
  title
  reason
  due_time
  status
  created_from
  created_at
```

## 7.9 健康记忆对象

```text
health_memory_item
  id
  resident_id
  memory_type
  title
  content
  source_type
  source_id
  confidence
  visibility
  embedding_id
  valid_from
  valid_to
  status
  created_at
```

## 7.10 AI调用日志对象

```text
ai_call_log
  id
  trace_id
  resident_id
  user_id
  task_type
  model_name
  prompt_template_id
  input_snapshot
  output_snapshot
  parsed_json
  latency_ms
  token_usage
  success
  error_message
  created_at
```

---

## 8. 核心业务流程实现路径

## 8.1 报告上传解析归档流程

### 流程目标

将用户上传的报告资料，转化为待确认归档数据，并最终进入正式健康档案。

### 流程步骤

```text
1. B端或C端上传报告
2. 文件存储到 OSS / MinIO
3. 创建 health_source_material
4. 启动 ReportAnalysisWorkflow
5. OCR / 视觉解析
6. 文档类型识别
7. 指标与事件提取
8. 生成半结构化摘要
9. 生成重点关注项
10. 生成AI解读报告
11. 生成 archive_drafts
12. 通知居民或工作人员确认
13. 用户确认 / 编辑 / 忽略
14. 确认后写入正式健康档案
15. 触发风险规则
16. 生成提醒或随访任务
17. 更新健康记忆
```

### 实现重点

1. 模型输出必须 Schema 化。
2. 数据入正式档案前必须确认。
3. 每个归档数据必须可追溯到原始资料。
4. 每次 AI 调用必须记录日志。
5. 解析失败需要可重试和人工处理。

---

## 8.2 对话式健康记录流程

### 场景示例

```text
今天体重72.5kg，跑步30分钟
早上血压145/95
最近睡眠不好
这几天情绪有点低落
```

### 流程

```text
用户输入
→ 意图识别
→ 健康信号提取
→ 生成结构化候选
→ 生成归档草稿
→ 用户确认
→ 正式记录
→ 趋势/提醒/记忆更新
→ AI回复
```

---

## 8.3 社区随访流程

```text
工作人员创建随访任务
→ 系统生成随访问卷
→ 通知居民或工作人员
→ 完成随访
→ AI生成随访摘要
→ 提取风险信号
→ 更新居民健康摘要
→ 生成下次任务或干预建议
```

---

## 8.4 健康问答流程

```text
用户提问
→ 意图识别
→ 判断是否需要个人上下文
→ 查询结构化健康事实
→ 检索健康记忆
→ 检索公共知识库
→ 生成回答
→ 安全边界检查
→ 返回用户
```

---

## 8.5 周期健康报告流程

```text
定时触发或用户主动触发
→ 查询周期健康数据
→ 查询风险事件
→ 查询随访记录
→ 查询健康记忆
→ 生成周期报告
→ 保存报告
→ 更新健康记忆
→ 通知居民/工作人员
```

---

## 9. 阶段化研发路线

## 阶段 0：技术底座准备期

周期：1-2 周

目标：搭建最小技术骨架。

任务：

1. Go / Gin 项目骨架。
2. PostgreSQL P0 表结构。
3. MinIO / OSS 文件上传。
4. Temporal Worker 工程。
5. Health AI Orchestrator 初版。
6. 模型服务 Client。
7. AI 调用日志表。
8. Prompt 模板管理。
9. 基础权限与用户体系。

交付：

```text
可以上传文件、启动 Temporal、调用模型、保存 AI 结果和日志。
```

---

## 阶段 1：报告解析与归档闭环

周期：2-4 周

目标：打通平台最核心 AI 数据闭环。

任务：

1. 报告上传。
2. ReportAnalysisWorkflow。
3. OCR / 视觉解析。
4. 文档类型识别。
5. 指标结构化提取。
6. 异常项识别。
7. 摘要生成。
8. AI解读报告。
9. 归档草稿生成。
10. 确认 / 编辑 / 忽略。
11. 正式健康指标入库。
12. 基础风险规则触发。

交付：

```text
上传检验/体检报告 → AI解析 → 生成归档卡 → 确认入档 → 触发风险提醒。
```

---

## 阶段 2：B端基层工作台

周期：3-5 周

目标：让社区和机构真正可用。

任务：

1. 组织和工作人员管理。
2. 居民列表。
3. 居民详情。
4. AI居民健康摘要。
5. 待确认资料列表。
6. 异常指标列表。
7. 高风险居民列表。
8. 复查提醒。
9. 随访任务。
10. 服务统计。

交付：

```text
基层工作人员可以看到今天要关注谁、为什么关注、下一步做什么。
```

---

## 阶段 3：C端居民协同

周期：3-5 周

目标：让居民参与数据确认和持续更新。

任务：

1. 居民登录与绑定机构。
2. 健康档案查看。
3. 报告上传。
4. 待确认归档。
5. 报告解读查看。
6. 指标趋势。
7. 提醒中心。
8. 随访问卷。
9. 授权管理。
10. AI健康助手初版。

交付：

```text
居民可以查看、确认、补充、反馈和授权自己的健康数据。
```

---

## 阶段 4：RAG、健康记忆与周期报告

周期：4-6 周

目标：形成个性化 AI 健康助手和长期健康总结能力。

任务：

1. 公共健康知识库。
2. Embedding 入库。
3. 个人健康记忆。
4. 健康画像快照。
5. 周/月健康报告。
6. 个性化问答。
7. 体检建议。
8. 用药风险上下文查询。
9. 模型效果评估初版。

交付：

```text
AI 能结合居民历史健康状态回答问题，并生成周期健康报告。
```

---

## 阶段 5：专病场景与模型飞轮

周期：持续迭代

目标：支撑垂类模型和专病管理能力。

任务：

1. 高血压管理模板。
2. 糖尿病管理模板。
3. 高尿酸管理模板。
4. 肥胖管理模板。
5. 老年慢病管理模板。
6. 专病随访规则。
7. 专病数据集沉淀。
8. 模型评估集建设。
9. 垂类模型微调或蒸馏预研。
10. 区域健康分析。

交付：

```text
形成可复用的专病管理模型和真实世界健康数据资产。
```

---

## 10. 工程实现优先级

## 10.1 P0 必须实现

1. 用户/居民基础体系。
2. 组织与工作人员体系。
3. 文件上传与资料管理。
4. Temporal 报告解析流程。
5. AI Orchestrator。
6. 模型调用日志。
7. 报告结构化解析。
8. 归档草稿。
9. 确认归档。
10. 健康指标事实表。
11. 基础风险规则。
12. B端居民详情。
13. C端确认归档。

## 10.2 P1 增强实现

1. B端工作台。
2. 高风险列表。
3. 随访任务。
4. 复查提醒。
5. 健康摘要。
6. C端健康档案馆。
7. 趋势分析。
8. AI健康助手。
9. 公共知识库 RAG。
10. 健康记忆初版。

## 10.3 P2 长期实现

1. 周期报告。
2. 专病管理模板。
3. 专病风险模型。
4. 模型评估平台。
5. 区域健康看板。
6. 脱敏统计分析。
7. 开放 API。
8. 产业数据服务。

---

## 11. 系统边界与责任划分

## 11.1 模型服务职责

负责：

1. 文本生成。
2. 图像/报告理解。
3. OCR 或 OCR 后文本理解。
4. 指标提取。
5. 摘要生成。
6. 问答生成。
7. Embedding 生成。

不负责：

1. 正式健康档案写入。
2. 权限判断。
3. 风险最终裁定。
4. 是否发通知。
5. 是否创建随访任务。

## 11.2 Temporal 职责

负责：

1. 长流程编排。
2. 异步任务。
3. 重试。
4. 等待用户确认。
5. 定时任务。
6. 流程状态。

不负责：

1. 业务数据最终解释。
2. 模型 Prompt 编排。
3. 权限控制。

## 11.3 业务服务职责

负责：

1. 用户和权限。
2. 健康档案状态。
3. 归档确认。
4. 风险规则。
5. 随访任务。
6. 通知提醒。
7. 审计日志。

## 11.4 AI Orchestrator 职责

负责：

1. 模型调用封装。
2. Prompt 模板。
3. 输出 Schema。
4. RAG 检索。
5. 健康记忆调用。
6. AI 日志。
7. 结果校验。

---

## 12. 关键技术风险与应对

| 风险 | 表现 | 应对策略 |
|---|---|---|
| AI提取错误 | 指标识别错、单位错 | Schema校验、指标字典、用户确认、置信度阈值 |
| AI幻觉 | 生成不存在的诊断或建议 | 限制Prompt、引用证据、规则兜底、安全边界 |
| 数据质量差 | 用户上传模糊图片 | 图片质量检测、重新上传提示、人工复核 |
| 流程复杂 | 上传、解析、确认、提醒链路长 | Temporal编排、状态机、幂等Activity |
| 隐私风险 | 健康数据敏感 | 授权、脱敏、加密、访问审计 |
| B端不好用 | 基层人员不愿用 | 工作台优先、少录入、自动摘要、任务驱动 |
| C端留存弱 | 居民不主动记录 | B端任务驱动、提醒、报告解读、家庭健康 |
| 模型不可评估 | 不知道效果好坏 | AI调用日志、确认率、编辑率、评估集 |
| 过早诊疗化 | 合规和医疗风险 | 先做健康管理和辅助，不替代医生 |

---

## 13. 对外可表达的技术路线

对外可以这样表达：

> 我们采用“基层服务工作流 + 居民 C 端协同 + AI 结构化引擎 + 可信归档机制 + 健康数据资产层 + 模型飞轮”的技术路线。平台不是简单调用大模型做健康问答，而是把社区、机构和居民服务过程中产生的报告、随访、记录和反馈，转化为可信、连续、可计算、可建模的健康数据资产，最终反哺健康管理垂类模型、专病模型和区域健康智能。

---

## 14. 推荐首个 MVP Demo

### Demo 名称

**检验/体检报告 AI 解析与基层健康管理闭环 Demo**

### Demo 流程

```text
1. 社区工作人员为居民上传体检报告
2. 系统启动 Temporal 解析流程
3. AI 自动识别报告内容
4. 提取尿酸、血脂、血糖等指标
5. 生成报告摘要和异常关注项
6. 生成待确认归档卡
7. 工作人员或居民确认
8. 指标进入正式健康档案
9. 风险规则生成提醒
10. B端工作台出现高风险居民和复查任务
11. C端居民收到报告解读和复查提醒
```

### Demo 价值

这个 Demo 可以同时展示：

1. AI多模态解析能力。
2. 健康数据结构化能力。
3. Temporal工作流能力。
4. 人机确认归档机制。
5. B+C协同闭环。
6. 风险预警与随访任务。
7. 健康数据资产沉淀。

---

## 15. 当前路线修正：先完整实现 C 端对话能力与归档能力

前文保留了 B+C 协同和 B 端基层工作台的完整规划，但当前研发优先级建议调整为：

> 第一阶段先不把 B 端作为主线，而是先完整打通 C 端的 AI 对话、资料解析、健康数据归档、健康记忆和 RAG 能力。B 端可以作为后续独立路线，在 C 端健康数据底座成熟后再扩展。

原因：

1. C 端是健康数据资产沉淀的基础入口。
2. AI 对话能力和归档能力是平台核心技术主干。
3. 健康记忆、RAG、结构化数据库、原始资料库都是基础能力，不能依赖 B 端之后再补。
4. 先做 C 端可以快速验证“AI 对话自动收集 + 用户轻确认归档 + 长期健康档案”的核心体验。
5. B 端未来可以复用 C 端已经沉淀的数据底座、AI 编排层、归档体系、风险规则和健康记忆能力。

因此，当前阶段推荐的技术主线调整为：

```text
C端居民输入 / 上传 / 对话
→ AI理解意图
→ 多模态资料解析 / 自然语言健康信号提取
→ 结构化健康事实生成
→ 半结构化健康摘要生成
→ 待确认归档卡
→ 用户确认 / 编辑 / 忽略
→ 正式健康档案
→ 趋势 / 风险 / 提醒 / 报告
→ 健康记忆更新
→ RAG 个性化问答增强
```

---

## 16. C端完整技术实现主线

## 16.1 C端核心能力范围

当前 C 端优先实现以下能力：

1. AI 健康助手对话。
2. 图片 / PDF / 文本 / 语音资料上传。
3. 体检报告、检验单、处方、病历解析。
4. 对话中自动识别健康记录。
5. 待确认归档卡。
6. 用户确认、编辑、忽略归档。
7. 正式健康档案馆。
8. 健康时间轴。
9. 指标趋势。
10. 风险提醒。
11. 用药 / 复查 / 记录提醒。
12. 周期健康报告。
13. 健康记忆。
14. 个人健康 RAG。
15. 公共健康知识 RAG。

## 16.2 C端核心闭环

```text
用户自然输入
  ├── 对话文本
  ├── 图片/PDF报告
  ├── 语音记录
  ├── 手动记录
  └── 设备数据
        ↓
Health Input Router
        ↓
Intent Classifier
        ↓
Context Planner
        ↓
C端 Agent Flow 编排
        ↓
工具调用：OCR / Vision / LLM / SQL / RAG / Memory / Risk
        ↓
结构化结果 + 半结构化摘要 + 待确认归档卡
        ↓
用户轻确认
        ↓
正式健康档案
        ↓
趋势、风险、提醒、健康报告、健康记忆更新
```

## 16.3 C端基础能力分层

C 端完整实现不是只做一个 AI 聊天框，而是需要以下几层能力共同支撑：

```text
原始资料层
结构化数据库层
半结构化摘要层
RAG 检索层
健康记忆层
工作流层
Agent Flow 编排层
风险规则层
提醒通知层
评估与审计层
```

这些能力都是基础设施，不是后期增强项。

---

## 17. C端需要实现的几层存储能力

## 17.1 原始资料存储层

### 定位

保存所有用户上传或产生的原始健康资料。

### 存储内容

1. 体检报告图片。
2. 检验单图片。
3. PDF 报告。
4. 处方图片。
5. 病历图片。
6. 出院小结。
7. 药品照片。
8. 语音记录。
9. 原始对话消息。
10. 设备原始数据文件。

### 技术实现

推荐：

```text
OSS / MinIO / S3 兼容对象存储
+ PostgreSQL 元数据表 health_source_materials
```

### 核心价值

1. 可追溯。
2. 可复核。
3. 可重新解析。
4. 可作为证据链。
5. 可用于后续模型评估样本。

---

## 17.2 结构化数据库层

### 定位

保存可信、可计算、可查询的正式健康事实。

### 存储内容

1. 指标记录：血压、血糖、尿酸、血脂、体重等。
2. 用药记录。
3. 过敏记录。
4. 慢病记录。
5. 检查结论。
6. 医疗事件。
7. 随访记录。
8. 复查提醒。
9. 风险提醒。
10. 健康时间轴事件。

### 技术实现

推荐：

```text
PostgreSQL
+ 明确结构化字段
+ JSONB 扩展字段
+ 指标字典
+ 单位标准化规则
```

### 核心原则

不要把所有数据都存成 JSONB。核心健康事实必须拆成可查询字段：

```text
resident_id
metric_code
value_number
unit
record_time
source_id
confirm_status
abnormal_flag
```

### 核心价值

1. 趋势分析。
2. 风险规则。
3. 健康报告。
4. 精确查询。
5. 区域统计。
6. 未来模型训练标签。

---

## 17.3 半结构化摘要层

### 定位

保存 AI 对健康资料和健康状态生成的可读摘要。

### 存储内容

1. 报告摘要。
2. 本次重点关注。
3. 健康状态描述。
4. 周期总结。
5. 随访摘要。
6. 医生沟通摘要。
7. AI 解读报告。

### 技术实现

推荐：

```text
PostgreSQL health_semantic_summaries
+ JSONB structured_summary
+ Markdown / plain text summary
+ source references
```

### 核心价值

1. 比纯 JSON 更适合模型理解。
2. 比原始资料更适合快速阅读。
3. 支撑 AI 个性化问答。
4. 支撑健康报告生成。
5. 支撑健康师/医生快速理解。

---

## 17.4 待确认归档层

### 定位

AI 输出进入正式档案前的缓冲区。

### 存储内容

1. 指标候选。
2. 用药候选。
3. 过敏候选。
4. 慢病候选。
5. 重点关注项候选。
6. 复查提醒候选。
7. 健康记忆候选。

### 技术实现

推荐：

```text
archive_drafts
archive_confirmations
Temporal Signal 等待确认
```

### 核心价值

1. 控制 AI 写库风险。
2. 提升健康数据质量。
3. 形成用户确认样本。
4. 支撑模型评估。
5. 支撑审计和追溯。

---

## 17.5 RAG 检索层

### 定位

为 AI 回答提供可检索上下文。

### RAG 类型

#### 个人健康 RAG

来源：

1. 已确认健康档案。
2. 报告摘要。
3. 健康时间轴。
4. 风险提醒。
5. 周期健康报告。
6. 健康记忆。

用途：

1. 个性化健康问答。
2. 趋势解释。
3. 用药风险提示。
4. 体检建议。
5. 健康报告生成。

#### 公共健康知识 RAG

来源：

1. 指标解释知识库。
2. 慢病管理知识库。
3. 健康宣教知识库。
4. 用药注意知识库。
5. 体检建议知识库。

用途：

1. 通用健康问答。
2. 报告解读。
3. 指标解释。
4. 健康宣教。
5. 生活方式建议。

### 技术实现

推荐第一阶段：

```text
PostgreSQL + pgvector
```

后续数据量扩大后可引入：

```text
Qdrant / Milvus / Weaviate
```

### 核心价值

1. 降低大模型胡编。
2. 回答可引用来源。
3. 支撑个性化上下文。
4. 支撑公共知识一致性。
5. 支撑长期健康管理。

---

## 17.6 健康记忆层

### 定位

健康记忆不是简单聊天记忆，而是面向 AI 服务的长期健康上下文。

### 记忆类型

```text
fact_memory          事实记忆：过敏、用药、慢病
state_memory         状态记忆：当前健康状态
risk_memory          风险记忆：长期关注项
preference_memory    偏好记忆：解释偏好、提醒偏好
summary_memory       摘要记忆：报告摘要、周期总结
behavior_memory      行为记忆：运动、饮食、睡眠习惯
```

### 技术实现

第一阶段推荐自研轻量健康记忆：

```text
health_memory_items
+ health_memory_chunks
+ pgvector
+ 写入规则
+ 用户可管理
```

后续可参考或集成开源 Memory 框架：

```text
Mem0
Zep
Letta
LangMem
```

### 为什么第一阶段建议自研

健康记忆有强业务约束：

1. 不能随意记住敏感信息。
2. 不能把未确认数据写入长期记忆。
3. 记忆必须能追溯来源。
4. 用户要能查看和删除。
5. 医疗健康场景需要更强审计。

通用 Memory 框架可以降低工程成本，但不能完全替代健康记忆治理规则。

---

## 17.7 短期会话记忆层

### 定位

保存一次对话内和近期对话上下文。

### 技术实现

推荐：

```text
Redis
+ conversation_messages
+ conversation_summary
```

### 存储策略

1. 最近 N 条对话进入上下文。
2. 超长对话生成对话摘要。
3. 有健康价值的信息进入待确认归档。
4. 普通闲聊不进入健康记忆。

---

## 17.8 模型评估与样本层

### 定位

沉淀模型持续优化所需的数据。

### 存储内容

1. AI 输入。
2. AI 输出。
3. 用户确认结果。
4. 用户编辑内容。
5. 用户忽略原因。
6. 人工复核结果。
7. 风险命中结果。
8. 随访反馈。

### 技术实现

```text
ai_call_logs
ai_task_results
archive_confirmations
model_eval_samples
```

### 核心价值

1. 形成评估集。
2. 支撑模型调优。
3. 评估不同模型效果。
4. 支撑未来垂类模型训练。

---

## 18. 可借鉴的开源方案与选型建议（Go 技术栈优先版）

当前团队主技术栈是 Go / Gin / PostgreSQL / Temporal，并且已经具备模型服务与 OCR 服务。因此，技术选型应遵循以下原则：

```text
能用 Go 实现的，不优先引入 Python 服务；
能用现有模型服务和 OCR 服务的，不重复建设；
能用 PostgreSQL/pgvector 支撑早期闭环的，不提前引入复杂向量平台；
当 pgvector 性能或规模不足时，再平滑升级到 Qdrant 或 Milvus；
RAG、记忆、Agent Flow 优先自研轻量能力，后续再按需引入独立组件。
```

### 18.1 Go 技术栈下的整体推荐

当前推荐技术组合调整为：

```text
Go / Gin：核心业务服务、API、AI编排服务
Temporal Go SDK：长流程、异步任务、等待确认、定时提醒
PostgreSQL：结构化健康事实库、业务主库
pgvector：P0/P1 阶段 RAG 与健康记忆向量检索
Qdrant：pgvector 不满足性能、规模或检索需求时的优先升级方案
Milvus：大规模向量数据、海量知识库、模型训练样本检索时再考虑
Redis：短期会话、缓存、限流、幂等锁
OSS / MinIO：原始资料存储
现有 OCR 服务：报告、处方、病历图片识别
现有模型服务：LLM、多模态、Embedding、结构化抽取、总结生成
自研 Health AI Orchestrator：Prompt、Schema、模型路由、日志、RAG调用
自研轻量 Agent Flow：意图识别、上下文规划、工具路由、结果校验
```

---

## 18.2 RAG 实现方案：优先 Go 自研轻量 RAG

### 为什么不优先引入 LlamaIndex / LangChain

LlamaIndex、LangChain、Haystack 等开源框架在 RAG 生态中很成熟，但主要以 Python 生态为主。如果当前团队尽量不想引入其他技术栈，则第一阶段不建议直接把这些框架作为核心链路。

原因：

1. 会引入 Python 服务，增加部署和运维复杂度。
2. C 端健康档案、权限、归档、记忆治理具有强业务属性，通用 RAG 框架无法直接解决。
3. 当前已有模型服务和 OCR 服务，最需要的是业务化编排，而不是重新搭一套 AI 框架。
4. Go 自研轻量 RAG 足以支撑 P0/P1 阶段。

### Go 自研轻量 RAG 组成

```text
KnowledgeIngestor       知识导入
Chunker                 文档切片
EmbeddingClient         调用现有模型服务生成向量
VectorStore             pgvector / Qdrant / Milvus 适配层
Retriever               检索器
Reranker                可选重排器
ContextBuilder          上下文拼装
CitationBuilder         引用来源构造
RAGAnswerGenerator      调用模型服务生成回答
RAGTraceLogger          检索与回答日志
```

### 轻量 RAG 目录建议

```text
/internal/ai/rag
  ├── ingest.go
  ├── chunker.go
  ├── embedding.go
  ├── retriever.go
  ├── vectorstore.go
  ├── context_builder.go
  ├── reranker.go
  ├── answer.go
  └── trace.go
```

### RAG 类型

第一阶段需要两类 RAG：

#### 公共健康知识 RAG

用于：

1. 指标解释。
2. 慢病知识。
3. 健康宣教。
4. 生活方式建议。
5. 体检建议。

#### 个人健康上下文 RAG

用于：

1. 用户报告摘要检索。
2. 用户健康记忆检索。
3. 历史重点关注项检索。
4. 周期健康报告检索。
5. 长期健康画像检索。

### Go 方案结论

```text
P0：Go 自研轻量 RAG + pgvector
P1：增加混合检索、重排、引用、RAG评估
P2：如 pgvector 不够，切换 VectorStore 到 Qdrant 或 Milvus
```

---

## 18.3 向量数据库选型：pgvector → Qdrant → Milvus

### P0/P1：优先 pgvector

pgvector 适合当前阶段，因为：

1. 已经使用 PostgreSQL，技术栈简单。
2. 结构化健康事实和向量上下文可以在同一数据库体系内管理。
3. 支持按照 user_id / resident_id / memory_type / doc_type 做过滤。
4. 适合早期个人健康记忆、报告摘要、公共知识库检索。
5. 运维成本最低。

适用数据规模：

```text
个人健康记忆：适合
报告摘要向量：适合
小中型公共知识库：适合
早期 RAG：适合
```

### pgvector 设计建议

建议封装 VectorStore 接口，不要在业务代码中直接绑定 pgvector SQL。

```go
type VectorStore interface {
    Upsert(ctx context.Context, chunks []VectorChunk) error
    Search(ctx context.Context, req VectorSearchRequest) ([]VectorSearchResult, error)
    DeleteBySource(ctx context.Context, sourceType string, sourceID string) error
}
```

这样未来可以平滑切换 Qdrant 或 Milvus。

### P1/P2：pgvector 不够时优先 Qdrant

Qdrant 适合以下情况：

1. 向量数据量明显增长。
2. pgvector 检索延迟变高。
3. 需要更强的 payload filter。
4. 希望独立扩展向量检索服务。
5. 希望 Go 服务通过 HTTP/gRPC 简单接入。

适合场景：

```text
个人健康记忆大规模检索
公共健康知识库检索
专病知识库检索
多租户向量数据隔离
```

推荐作为 pgvector 后的第一升级选择。

### P2/P3：大规模场景再考虑 Milvus

Milvus 适合：

1. 大规模向量数据。
2. 多模态向量检索。
3. 海量文档或模型训练样本检索。
4. 亿级向量数据。
5. 专业向量平台团队运维。

不建议当前阶段直接上 Milvus，原因：

1. 运维复杂度较高。
2. 当前 C 端闭环验证阶段没有必要。
3. 会增加部署、监控、调优成本。

### 向量库最终推荐

```text
当前：pgvector
pgvector 不够：Qdrant
数据规模非常大或专门向量平台化：Milvus
```

---

## 18.4 Agent / Flow 框架：Go 自研轻量编排优先

### 当前不建议直接引入 Python Agent 框架

LangGraph、AutoGen、CrewAI 等框架适合复杂 Agent Flow，但当前团队是 Go 技术栈，且业务重点是健康档案和归档闭环，不建议第一阶段引入 Python Agent 服务。

原因：

1. 增加技术栈和部署复杂度。
2. 健康数据写入和归档需要强业务控制，通用 Agent 框架不能直接处理。
3. 当前更需要可控流程，而不是开放式多 Agent。
4. Temporal 已经承担长流程能力，无需再引入复杂工作流框架。

### 推荐方案

```text
Go 自研轻量 Agent Flow
+ Temporal 负责长流程
+ 模型服务负责 AI 推理
+ PostgreSQL 负责状态与事实
```

### Go Agent Flow 组成

```text
InputRouter          输入路由
IntentClassifier     意图识别
ContextPlanner       上下文规划
FlowSelector         流程选择
ToolRegistry         工具注册
ToolExecutor         工具执行
ResultValidator      结果校验
ArchiveDraftBuilder  归档卡生成
ResponseComposer     回复生成
TraceLogger          全链路日志
```

### 第一阶段 Flow

```text
GeneralQAFlow                 普通健康问答
ReportAnalysisFlow            报告解析
HealthRecordExtractFlow       对话式健康记录提取
MedicationConsultFlow         用药咨询与风险提示
TrendQueryFlow                趋势查询
ArchiveConfirmFlow            归档确认
ReminderCreateFlow            提醒创建
```

### Eino 的使用建议

如果当前愿意引入 Go 生态 AI 编排框架，可以把 Eino 放在 AI Orchestrator 内部，用于：

```text
Prompt 编排
Tool 调用
RAG Chain
结构化输出
模型适配
```

但不建议让 Eino 接管业务状态，也不建议把正式归档逻辑放入 Eino。

### 推荐结论

```text
P0：Go 自研轻量 Agent Flow
P1：按需引入 Eino 增强 AI Chain 组织
P2：复杂多步骤推理明显增加时，再评估 LangGraph 独立服务
```

---

## 18.5 Memory 开源框架：借鉴思路，不直接托管健康记忆

### 为什么不建议第一阶段直接用 Mem0 / Zep 托管健康记忆

通用 Memory 框架适合通用 AI 助手，但健康记忆有更强约束：

1. 未确认数据不能进入长期健康记忆。
2. 记忆必须能追溯来源。
3. 用户必须能查看、管理、删除记忆。
4. 过敏、用药、慢病等属于高价值健康事实，必须和结构化数据库一致。
5. 敏感健康信息需要权限和审计。
6. AI 不能自由决定长期记住所有健康内容。

### 推荐实现

```text
自研 health_memory_items
+ health_memory_chunks
+ pgvector / Qdrant
+ 记忆写入规则
+ 用户可管理
+ 来源追溯
```

### 可借鉴的开源方案

#### Mem0

可借鉴：

1. 记忆抽取。
2. 记忆更新。
3. 用户级记忆检索。
4. SDK 设计。

#### Zep

可借鉴：

1. 会话摘要。
2. 长期对话上下文。
3. 用户上下文组织。
4. 对话历史压缩。

#### Letta / LangMem

可作为后续复杂 Agent 记忆系统参考。

### 推荐结论

```text
P0：自研健康记忆表 + pgvector
P1：借鉴 Mem0/Zep 做记忆抽取与会话摘要
P2：如引入 LangGraph，再评估 LangMem
```

---

## 18.6 OCR / 文档解析：使用现有 OCR 服务优先

当前已经有 OCR 服务，因此 OCR 方向调整为：

```text
P0：直接接入现有 OCR 服务
P1：根据效果补充图片质量检测、版面识别、表格结构化
P2：必要时引入 PaddleOCR / Docling / Unstructured 作为备选或离线补充
```

### OCR 服务在平台中的定位

OCR 服务负责：

1. 图片文字识别。
2. PDF 文字提取。
3. 表格文字识别。
4. 基础版面信息输出。

AI Orchestrator 负责：

1. 根据 OCR 文本做文档类型识别。
2. 指标提取。
3. 单位标准化。
4. 异常项识别。
5. 摘要生成。
6. 归档候选生成。

### OCR 输出建议

OCR 服务最好输出：

```json
{
  "text": "完整OCR文本",
  "pages": [
    {
      "page_no": 1,
      "text": "页面文本",
      "blocks": [
        {
          "type": "text/table",
          "text": "块文本",
          "bbox": [0, 0, 100, 100]
        }
      ]
    }
  ],
  "quality": {
    "blur_score": 0.92,
    "rotation": 0,
    "confidence": 0.88
  }
}
```

### 开源 OCR 备选

如果现有 OCR 服务在某些场景效果不足，可补充调研：

```text
PaddleOCR：中文图片 OCR 备选
Docling：PDF文档结构化解析备选
Unstructured：复杂文档切分与预处理备选
Marker：PDF转Markdown备选
```

但这些不作为当前主路线。

---

## 18.7 LLM 可观测与评估：先自研日志，再按需引入

### P0：自研 ai_call_logs

当前必须先自研 AI 调用日志，记录：

1. trace_id。
2. resident_id。
3. task_type。
4. model_name。
5. prompt_template_id。
6. input_snapshot。
7. output_snapshot。
8. parsed_json。
9. latency_ms。
10. token_usage。
11. success。
12. error_message。
13. user_confirm_result。

### P1：可考虑 Langfuse / Phoenix

如果后续模型调用量增加、Prompt 版本增多、需要可视化 Trace，可以引入：

```text
Langfuse：Prompt、Trace、反馈、评估管理
Phoenix：RAG调试、Embedding可观测、Trace分析
```

### P2：自动评估

后续可以引入：

```text
Ragas：RAG质量评估
DeepEval：LLM输出评估
Promptfoo：Prompt回归测试和多模型对比
```

### 推荐结论

```text
P0：自研日志表和Trace
P1：Langfuse/Phoenix可选
P2：Ragas/DeepEval/Promptfoo可选
```

---

## 18.8 低代码 AI 平台：只做辅助，不进核心链路

Dify、FastGPT、Flowise 等平台可以用于：

1. 内部 Prompt Demo。
2. 公共健康知识问答验证。
3. 运营侧宣教助手。
4. 非敏感知识库问答。

不建议用于：

1. 正式健康档案归档。
2. 个人健康记忆。
3. 敏感健康数据主流程。
4. 用户授权与审计。
5. 风险预警核心逻辑。

### 推荐结论

```text
核心链路 Go 自研；
低代码平台只用于 Demo、运营和非核心知识库。
```

---

## 19. C端优先的开源减负实现路径

## 19.1 P0 最简技术组合

为了降低第一阶段实现复杂度，并保持 Go 技术栈统一，推荐：

```text
Go / Gin
Temporal Go SDK
PostgreSQL
pgvector
Redis
OSS / MinIO
现有 OCR 服务
现有模型服务
自研 Health AI Orchestrator
自研轻量 Agent Flow
自研轻量 RAG
自研健康记忆表
自研 ai_call_logs
```

P0 暂不强依赖：

```text
Python LangChain / LlamaIndex / LangGraph
Mem0 / Zep
Dify / FastGPT
Milvus
Langfuse / Phoenix
```

原因：

1. 当前最重要的是把 C 端对话、解析、确认、归档和档案闭环跑通。
2. 引入太多跨语言框架会增加部署和调试复杂度。
3. 现有 OCR 服务和模型服务已经能覆盖关键 AI 能力。
4. 健康归档、确认、权限、记忆治理具有强业务约束，必须掌控在 Go 业务系统内。
5. pgvector 足够支撑早期健康记忆和 RAG 验证，后续可通过 VectorStore 接口升级。

## 19.2 P1 可引入开源组件

当 P0 跑通后，可按需引入：

```text
Qdrant：pgvector 不满足向量检索性能时优先考虑
Langfuse / Phoenix：AI调用可观测和调试
Ragas / DeepEval / Promptfoo：RAG与Prompt评估
PaddleOCR / Docling / Unstructured：仅作为现有OCR服务的补充或备选
```

不建议 P1 主动引入 Python RAG 框架，除非公共知识库复杂度明显提高，且团队可以接受独立 Python AI 服务。

## 19.3 P2 可引入复杂框架

当 C 端对话复杂度、RAG规模或模型评估复杂度明显提升后，可评估：

```text
LangGraph：复杂 Agent Flow，但建议作为独立 AI 服务，不进入 P0/P1 主链路
LlamaIndex / Haystack：复杂公共知识库 RAG，可作为独立知识服务
Mem0 / Zep：借鉴或部分接入长期对话记忆，但健康记忆治理仍自研
Milvus：大规模向量数据和海量样本检索
Dify / FastGPT：运营侧知识库助手，不承载核心健康档案链路
```

整体原则：

```text
核心健康数据链路 Go 自研；
AI辅助工具按需外接；
向量检索先 pgvector，后 Qdrant，再 Milvus；
OCR 使用现有服务为主。
```

---

## 20. C端第一阶段完整研发路线

## 阶段 C0：基础数据底座与 AI 调用底座

周期：1-2 周

目标：把 C 端 AI 能力所需的基础设施准备好。

任务：

1. 用户体系。
2. 家庭成员体系。
3. 会话表 conversation_messages。
4. 原始资料表 health_source_materials。
5. 文件上传 OSS / MinIO。
6. AI 调用日志 ai_call_logs。
7. Prompt 模板 prompt_templates。
8. 模型服务 Client。
9. Temporal Worker。
10. pgvector 初始化。

交付：

```text
用户可以发起对话、上传文件，系统可以调用模型并记录日志。
```

---

## 阶段 C1：报告解析与待确认归档

周期：2-4 周

目标：打通最核心的数据归档闭环。

任务：

1. 报告上传。
2. ReportAnalysisWorkflow。
3. OCR / Vision Parse。
4. 文档类型识别。
5. 指标结构化提取。
6. 生成报告摘要。
7. 生成重点关注项。
8. 生成 AI 解读。
9. 生成 archive_drafts。
10. 用户确认 / 编辑 / 忽略。
11. 正式 health_metric_records 入库。
12. 健康时间轴事件生成。

交付：

```text
用户上传报告 → AI解析 → 待确认归档 → 确认后进入健康档案。
```

---

## 阶段 C2：对话式健康记录与归档

周期：2-3 周

目标：实现“对话中自动收集健康数据”。

任务：

1. IntentClassifier。
2. HealthSignalExtractFlow。
3. 从自然语言提取体重、血压、血糖、运动、睡眠、情绪等。
4. 生成记录型 archive_drafts。
5. 用户轻确认。
6. 正式记录入库。
7. 趋势更新。

交付：

```text
用户说“今天体重72.5kg，跑步30分钟” → AI生成归档卡 → 用户确认 → 形成健康记录。
```

---

## 阶段 C3：健康档案馆、时间轴与趋势

周期：2-4 周

目标：让用户能看到沉淀的数据价值。

任务：

1. 健康档案馆首页。
2. 资料列表。
3. 报告详情。
4. AI 解读详情。
5. 健康时间轴。
6. 指标趋势。
7. 指标详情。
8. 异常项列表。

交付：

```text
用户可以查看自己的长期健康资料、指标趋势和健康事件。
```

---

## 阶段 C4：风险提醒与任务提醒

周期：2-3 周

目标：让健康档案产生行动价值。

任务：

1. 基础风险规则。
2. RiskEvaluateWorkflow。
3. AI 风险解释。
4. 复查提醒。
5. 用药提醒。
6. 记录提醒。
7. 提醒中心。

交付：

```text
已确认健康数据可以自动触发关注提醒、复查提醒和记录提醒。
```

---

## 阶段 C5：RAG 与健康记忆

周期：4-6 周

目标：让 AI 健康助手真正个性化。

任务：

1. 公共健康知识库。
2. 知识切片。
3. Embedding 入库。
4. 个人健康摘要向量化。
5. 健康记忆写入规则。
6. health_memory_items。
7. RAG Retriever。
8. Context Planner。
9. 个性化问答。
10. 用户可管理记忆。

交付：

```text
AI 回答时可以结合用户已确认健康档案、长期健康记忆和公共健康知识。
```

---

## 阶段 C6：周期健康报告与模型评估

周期：3-5 周

目标：形成长期健康管理和模型优化闭环。

任务：

1. 周报 / 月报生成。
2. 健康画像快照。
3. 周期报告入库。
4. 记忆更新。
5. 归档确认率统计。
6. 模型解析准确率评估。
7. RAG 质量评估。
8. 用户反馈采集。

交付：

```text
系统可以周期性总结用户健康状态，并沉淀模型评估样本。
```

---

## 21. C端优先后的 B端复用关系

虽然当前先不实现 B 端，但 C 端阶段实现的能力必须为 B 端预留复用空间。

| C端基础能力 | 未来B端复用方式 |
|---|---|
| 报告解析 | 社区批量建档、体检中心检后管理 |
| 待确认归档 | 工作人员代确认、发送居民确认 |
| 健康档案 | 居民详情页、健康师工作台 |
| 健康摘要 | AI居民摘要、医生沟通摘要 |
| 风险提醒 | 高风险居民列表、复查逾期列表 |
| 趋势分析 | 慢病管理、干预效果评估 |
| 健康记忆 | 个性化随访、专病管理 |
| RAG知识库 | 健康宣教、工作人员辅助问答 |
| AI调用日志 | 模型评估、机构服务质量评估 |

因此当前 C 端实现时要注意：

1. resident_id 不要只等于 user_id，要支持家庭成员和未来机构管理。
2. 健康档案表要预留 org_id / source_org_id / uploader_type。
3. 归档确认要支持 user_confirmed、staff_confirmed、doctor_confirmed。
4. 权限模型要预留居民授权机构查看。
5. 风险提醒要支持个人提醒和机构任务两种出口。

---

## 22. 最新最终实施建议

当前阶段最重要的是先完整实现 C 端基础闭环，而不是同时铺开 B 端。

推荐优先级：

```text
第一优先级：C端报告解析 + 待确认归档 + 正式健康档案
第二优先级：C端对话式健康记录 + 自动归档建议
第三优先级：健康档案馆 + 时间轴 + 趋势
第四优先级：风险提醒 + 复查/用药/记录任务
第五优先级：RAG + 健康记忆 + 个性化AI问答
第六优先级：周期健康报告 + 模型评估闭环
第七优先级：B端基层工作台复用C端数据底座
```

当前推荐技术组合：

```text
Go/Gin：业务服务与API
Temporal Go SDK：长流程、异步、等待确认、提醒任务
PostgreSQL：结构化健康事实库
pgvector：P0/P1阶段RAG与健康记忆初版
Qdrant：pgvector不满足性能或规模时的优先升级方案
Milvus：海量向量和大规模模型样本检索时再考虑
Redis：短期会话、缓存、限流
OSS/MinIO：原始资料存储
现有OCR服务：报告、处方、病历识别
现有模型服务：LLM、多模态、Embedding、结构化抽取、总结生成
自研 Health AI Orchestrator：Prompt、Schema、模型调用、日志、RAG调用
自研轻量 Agent Flow：意图识别、上下文规划、工具路由
```

开源减负策略：

```text
P0：保持Go技术栈统一，使用现有OCR和模型服务，自研最小闭环。
P1：pgvector不够时优先引入Qdrant；AI可观测可引入Langfuse/Phoenix。
P2：只有在RAG/Agent复杂度明显提升时，再评估LangGraph、LlamaIndex/Haystack、Mem0/Zep。
P3：向量规模非常大或模型样本检索复杂时，再考虑Milvus。
```

核心判断：

> 数据库、RAG、健康记忆、原始资料库、待确认归档、AI调用日志不是可选功能，而是 C 端 AI 健康助手和健康档案馆的基础能力。先把这些基础能力在 C 端完整实现，再扩展 B 端，平台会更稳。

