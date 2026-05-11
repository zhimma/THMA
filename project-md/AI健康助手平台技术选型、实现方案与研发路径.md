

> 角色视角：高级架构师方案稿  
> 适用范围：C端个人健康档案馆 + AI健康助手 + 轻确认归档 + 健康记忆/RAG + 趋势预警 + 后续B端/G端扩展  
> 当前阶段：技术路线规划与研发路径设计

---

## 1. 项目技术目标

本项目的核心目标不是简单构建一个健康App，也不是单纯接入大模型问答，而是建设一套长期可演进的健康数据与AI能力底座。

平台需要支持：

1. 用户通过对话、图片、PDF、语音、手动记录、设备同步等方式输入健康资料。
2. AI自动识别用户意图，完成报告解读、指标提取、重点关注项识别和建议生成。
3. AI识别结果不直接进入正式档案，而是生成“待确认归档卡”，由用户轻确认后保存。
4. 系统同时保存原始资料、结构化指标、半结构化摘要、重点关注项、AI解读、健康记忆。
5. 后续AI对话时可以调用用户的长期健康上下文，而不是孤立回答。
6. 系统支持趋势分析、风险预警、周期健康报告、复查/用药/随访提醒。
7. 架构应支持未来扩展到健康师、社区基层卫生组织、医院科室、区域健康分析和产业服务。

一句话总结：

```text
建立一套以健康数据为事实源、以AI理解为入口、以记忆/RAG为上下文、以轻确认归档为可信机制的智能健康管理平台。
```

---

## 2. 总体架构原则

### 2.1 AI不直接写正式档案

AI只能生成候选结果，正式健康档案必须来自：

1. 用户确认。
2. 用户编辑后确认。
3. 授权健康师/医生确认。
4. 可信设备/可信系统来源自动归档。

这保证数据可信度、可审计和可纠错。

---

### 2.2 数据、摘要、记忆、RAG分层设计

平台不应只保存结构化表，也不应只依赖向量库。

应采用四层数据设计：

```text
原始资料层：图片、PDF、OCR文本、原始对话，用于追溯和复核。
结构化事实层：指标、用药、过敏、慢病、体重、血压等，用于趋势和规则。
半结构化语义层：报告摘要、健康状态描述、重点关注说明，用于AI理解和报告。
健康记忆/RAG层：长期上下文、用户画像、重要事实摘要，用于个性化AI回答。
```

---

### 2.3 结构化查询 + RAG检索 + 当前对话共同构建上下文

健康场景不能只靠RAG。

例如用户问“这个药我能不能吃”，必须精确查询：

- 当前用药
- 过敏史
- 慢病史
- 肝肾功能
- 孕产状态
- 最近异常指标

同时通过RAG检索：

- 体检摘要
- 近期健康状态
- 用药知识库
- 过往AI总结

最终将结构化事实、语义记忆和当前问题共同输入模型。

---

### 2.4 Go业务系统为主体，AI框架只做AI编排

Eino等AI框架不应接管业务系统。

推荐分工：

```text
Go/Gin：业务API、权限、健康档案、归档、趋势、预警、通知。
Temporal：长流程、异步任务、定时任务、等待用户确认。
Eino：AI链路编排、RAG、工具调用、Prompt组织。
PostgreSQL：核心健康数据事实源。
pgvector：健康记忆和知识库向量检索。
Redis：缓存、会话、限流、短期状态。
千问模型平台：文本、视觉、Embedding、大模型能力。
```

---

## 3. 推荐技术选型总览

| 技术领域 | 推荐选型 | 作用 | 选型理由 |
|---|---|---|---|
| 后端语言 | Go | 主业务系统 | 你已有基础，高并发、工程化好 |
| Web框架 | Gin | API服务 | 轻量、成熟、适合REST接口 |
| 主数据库 | PostgreSQL | 健康事实数据、业务数据 | 强事务、JSONB、复杂查询能力强 |
| 向量检索 | pgvector | RAG、健康记忆检索 | 与PostgreSQL整合，便于权限过滤 |
| 缓存 | Redis | 缓存、限流、验证码、短期上下文 | 你已有基础，通用成熟 |
| 工作流 | Temporal | 异步长流程、定时任务、等待确认 | 非常适合报告解析和归档确认 |
| AI编排 | Eino | AI链路、工具调用、RAG编排 | Go生态，适合你的技术栈 |
| 模型平台 | 千问/百炼 | 对话、视觉、Embedding | 国内可用性好，支持多模态和兼容接口 |
| 对象存储 | MinIO / 阿里云OSS / 腾讯COS | 保存报告、图片、PDF | 原始资料必须独立存储 |
| OCR/视觉 | 千问VL + OCR服务 | 报告、处方、药盒识别 | 多模态场景必备 |
| AI观测 | 自研轻量日志 / Langfuse | AI调用、Prompt、RAG追踪 | 后续调优必备 |
| 消息推送 | 站内信 + 短信/微信/Push | 提醒、归档、报告通知 | 提升C端留存 |
| 图表 | ECharts / AntV / Flutter Charts | 趋势可视化 | C端趋势和报告展示 |

---

## 4. 技术架构总览

### 4.1 系统分层

```text
客户端层
  ├── C端App / 小程序 / H5
  ├── 后续B端Web工作台
  └── 后续区域数据驾驶舱

API接入层
  ├── Gin API Server
  ├── 鉴权中间件
  ├── 限流中间件
  ├── 文件上传接口
  └── SSE/WebSocket AI对话接口

业务服务层
  ├── 用户与家庭成员服务
  ├── 健康资料服务
  ├── AI对话服务
  ├── 归档草稿服务
  ├── 正式健康档案服务
  ├── 健康时间轴服务
  ├── 趋势分析服务
  ├── 风险预警服务
  ├── 健康报告服务
  ├── 消息通知服务
  └── 权限与审计服务

AI编排层
  ├── Eino Intent Chain
  ├── Eino Report Analysis Chain
  ├── Eino Health Signal Extract Chain
  ├── Eino RAG QA Chain
  ├── Eino Report Generation Chain
  └── Model Provider Adapter

工作流层
  ├── ReportAnalysisWorkflow
  ├── ArchiveConfirmWorkflow
  ├── RiskCheckWorkflow
  ├── WeeklyReportWorkflow
  ├── FollowupWorkflow
  └── ReminderWorkflow

数据存储层
  ├── PostgreSQL
  ├── pgvector
  ├── Redis
  ├── Object Storage
  └── AI调用与审计日志
```

---

## 5. 核心模块设计

## 5.1 C端输入处理模块

### 目标

统一接收用户的各种健康输入，包括文本、图片、PDF、语音、手动记录和设备数据。

### 输入类型

```text
text           文本输入
image          图片上传
pdf            PDF上传
audio          语音输入
manual         手动记录
device         设备同步
chat           对话消息
```

### 处理流程

```text
用户输入
→ 保存原始资料/消息
→ 意图识别
→ 判断同步/异步
→ 路由到对应处理器
→ AI分析/提取
→ 生成回复和归档草稿
→ 必要时触发工作流
```

### 推荐接口

```text
POST /api/v1/health-inputs
POST /api/v1/materials/upload
POST /api/v1/conversations/{id}/messages
GET  /api/v1/health-inputs/{id}/status
```

---

## 5.2 AI健康编排器 Health AI Orchestrator

### 定位

Health AI Orchestrator 是AI业务中枢，负责统一组织意图识别、工具路由、上下文检索、模型调用、结构化输出和结果处理。

### 建议组成

```text
IntentClassifier           意图识别器
ToolRouter                 工具路由器
ReportAnalyzer             报告分析器
HealthSignalExtractor      健康信号提取器
ArchiveDraftGenerator      归档卡生成器
MemoryRetriever            健康记忆检索器
RiskExplainer              风险解释器
ResponseComposer           回复生成器
```

### 是否需要Agent？

需要“轻量Agent能力”，但不建议初期做不可控自主Agent。

建议形态：

```text
固定流程 + 有限工具 + 明确状态 + 可审计输出
```

Eino用于实现AI链路，而不是让模型自由规划所有行为。

---

## 5.3 Eino链路设计

### 5.3.1 IntentChain：意图识别链

用途：识别用户输入意图和处理策略。

输入示例：

```text
今天体重72.5kg，跑步30分钟，晚上有点焦虑
```

输出示例：

```json
{
  "intent": "health_checkin",
  "sub_intents": ["weight_record", "exercise_record", "emotion_record"],
  "need_archive": true,
  "need_rag": false,
  "need_async": false,
  "confidence": 0.92
}
```

---

### 5.3.2 ReportAnalysisChain：报告分析链

用途：体检报告、检验单、检查报告、处方、病历解析。

流程：

```text
OCR/视觉文本
→ 报告类型识别
→ 指标结构化提取
→ 正常项/异常项分类
→ 重点关注项生成
→ 半结构化摘要生成
→ 用户解读生成
→ 归档卡生成
```

输出应包含：

1. `medical_document`
2. `metrics[]`
3. `concerns[]`
4. `semantic_summary`
5. `user_facing_analysis`
6. `archive_drafts[]`

---

### 5.3.3 HealthSignalExtractChain：健康信号提取链

用途：从自然语言对话中提取健康记录。

适用场景：

- 体重打卡
- 血压记录
- 血糖记录
- 情绪记录
- 睡眠记录
- 用药记录
- 症状记录

输出示例：

```json
{
  "signals": [
    {
      "record_type": "body_weight",
      "value": 72.5,
      "unit": "kg",
      "record_time": "2026-05-07",
      "confidence": 0.95
    }
  ],
  "archive_suggestion": true
}
```

---

### 5.3.4 HealthRAGQAChain：健康RAG问答链

用途：结合用户健康上下文和公共知识库进行个性化回答。

流程：

```text
用户问题
→ 意图识别
→ 查询结构化事实
→ 检索用户健康记忆
→ 检索公共知识库
→ 构建上下文
→ 模型回答
→ 安全边界处理
```

适用问题：

- “我最近尿酸怎么样？”
- “这个药我能不能吃？”
- “我下次体检应该查什么？”
- “这次报告和上次比有什么变化？”

---

### 5.3.5 PeriodicReportChain：周期报告生成链

用途：生成周报、月报、专项报告。

输入：

- 已确认结构化指标
- 健康时间轴
- 重点关注项
- 健康记忆
- 用户计划/任务完成情况

输出：

- 周期摘要
- 变化趋势
- 重点关注
- 建议行动
- 归档为新的半结构化摘要和记忆片段

---

## 5.4 Temporal工作流设计

### 5.4.1 ReportAnalysisWorkflow

用于报告上传后的异步解析。

```text
1. SaveMaterialActivity 保存原始资料
2. OCRActivity OCR或视觉识别
3. ReportAnalysisActivity 调用Eino报告分析链
4. PersistParseResultActivity 保存识别结果
5. PersistDocumentActivity 保存医疗文档
6. PersistMetricDraftActivity 保存指标候选
7. PersistSemanticSummaryActivity 保存半结构化摘要
8. PersistArchiveDraftActivity 保存归档草稿
9. RiskPreCheckActivity 初步风险检查
10. NotifyUserActivity 通知用户查看结果
11. WaitForArchiveConfirmSignal 等待用户确认
12. ArchiveConfirmedDataActivity 正式归档
13. UpdateTimelineActivity 更新时间轴
14. UpdateMemoryActivity 更新健康记忆
15. TriggerTrendAndRiskActivity 更新趋势与风险
```

---

### 5.4.2 ArchiveConfirmWorkflow

用于用户轻确认归档。

```text
待确认卡生成
→ 用户确认/编辑/忽略
→ 写入正式健康档案
→ 更新健康时间轴
→ 更新健康画像快照
→ 必要时更新RAG记忆
→ 触发风险规则
```

---

### 5.4.3 WeeklyHealthReportWorkflow

用于生成周期健康报告。

```text
定时触发
→ 聚合近7天/30天数据
→ 获取重点关注项
→ 查询趋势变化
→ 调用AI生成报告
→ 保存报告
→ 生成健康记忆片段
→ 通知用户
```

---

### 5.4.4 RiskCheckWorkflow

用于风险预警。

```text
数据更新触发/定时触发
→ 查询关键指标
→ 运行风险规则
→ 生成风险提醒
→ AI生成解释
→ 通知用户
→ 如绑定机构则同步B端
```

---

## 6. 数据存储架构设计

## 6.1 数据分层

```text
第一层：原始资料层
第二层：解析结果层
第三层：结构化事实层
第四层：半结构化语义层
第五层：重点关注与风险层
第六层：健康记忆与RAG层
第七层：正式档案与时间轴层
```

---

## 6.2 核心表设计建议

### 6.2.1 原始资料层

```text
health_source_materials        用户上传/输入的原始资料
material_parse_results         OCR/视觉模型解析结果
raw_files                      对象存储文件元信息，可选
```

作用：

- 保存证据
- 支持复核
- 支持重新解析
- 用户查看原件

---

### 6.2.2 医疗文档层

```text
medical_documents
```

作用：

- 将原始文件转成业务文档对象
- 支持一份PDF多份文档
- 支持多张图片合并成一份报告

字段建议：

```text
id
user_id
family_member_id
material_id
document_type
hospital_name
department_name
doctor_name
examined_at
reported_at
summary
status
metadata
```

---

### 6.2.3 结构化事实层

```text
health_metric_records          指标记录
health_records                 统一健康记录
user_medications               当前用药
user_allergies                 过敏史
user_health_conditions         慢病/病史/特殊状态
```

作用：

- 趋势图
- 规则预警
- 精确查询
- 数据统计
- 后续区域汇总

---

### 6.2.4 半结构化语义层

```text
health_semantic_summaries      语义摘要
ai_analysis_reports            AI展示解读
periodic_health_reports        周报/月报/专项报告
health_profile_snapshots       健康画像快照
```

作用：

- AI长期理解
- 周期报告
- 健康师摘要
- 医生沟通材料
- 用户当前状态描述

---

### 6.2.5 重点关注与风险层

```text
health_concern_items           重点关注项
risk_rules                     风险规则
risk_alerts                    风险提醒
risk_alert_actions             风险处理记录
```

作用：

- 首页提醒
- 风险中心
- 随访任务
- 健康报告重点部分
- 后续B端风险列表

---

### 6.2.6 健康记忆与RAG层

```text
health_memory_items            长期健康记忆条目
health_memory_chunks           可向量检索的记忆片段
knowledge_documents            公共知识文档
knowledge_chunks               公共知识片段
retrieval_logs                 检索日志
memory_update_logs             记忆更新日志
```

作用：

- AI对话长期上下文
- 个性化体检建议
- 用药风险提示
- 健康报告生成
- 用户画像持续更新

---

### 6.2.7 时间轴与归档层

```text
archive_drafts                 待确认归档草稿
archive_confirmations          归档确认记录
health_timeline_events         健康时间轴事件
```

作用：

- 支撑轻确认归档
- 记录用户操作轨迹
- 构建健康档案馆体验

---

## 7. RAG与健康记忆设计

### 7.1 为什么需要健康记忆系统

用户健康数据不是孤岛。每次AI回答都需要知道用户历史上下文。

例如：

- 体检定制需要知道历史异常、年龄、性别、慢病、用药。
- 用药咨询需要知道过敏史、当前用药、肝肾功能、孕产状态。
- 健康报告需要知道近期趋势、重点关注、过去建议。
- 情绪陪伴需要知道近期睡眠和压力变化。

因此必须建设健康记忆系统。

---

### 7.2 记忆与RAG的关系

```text
记忆系统：定义什么值得长期记、怎么更新、怎么失效、谁可见、怎么追溯。
RAG系统：在AI任务发生时，把相关记忆和知识检索出来。
```

记忆是业务能力，RAG是技术手段。

---

### 7.3 记忆类型

```text
fact_memory           事实记忆：过敏、用药、慢病、重要病史
state_memory          状态记忆：当前健康状态、阶段性总结
risk_memory           风险记忆：长期关注项、未处理风险
preference_memory     偏好记忆：解释偏好、提醒偏好
conversation_memory   对话记忆：重要对话摘要
```

---

### 7.4 RAG检索来源

每次AI对话可组合以下上下文：

```text
1. 健康画像快照
2. 结构化事实查询结果
3. 用户健康记忆向量检索结果
4. 公共健康知识库检索结果
5. 当前会话上下文
6. 当前上传资料解析结果
```

---

### 7.5 RAG使用原则

1. 用药、过敏、慢病、指标数值必须走结构化查询。
2. 报告摘要、周期总结、健康状态描述适合走RAG。
3. 公共知识库必须有来源、版本、适用人群、可信等级。
4. RAG召回内容必须进入日志，便于审计和调优。
5. 用户个人记忆必须做权限过滤。

---

## 8. 风险预警与报告引擎

## 8.1 风险引擎设计

风险判断不应完全交给大模型，应采用：

```text
规则引擎 + 趋势判断 + AI解释
```

例如：

```text
连续3次收缩压 >= 140
→ 触发血压偏高提醒
→ AI生成温和解释和建议
→ 通知用户
→ 若绑定健康师，则同步机构端
```

---

### 8.2 风险规则类型

```text
单次指标异常
连续指标异常
趋势升高/下降
长期未复查
用药中断
长期未记录
情绪/睡眠持续异常
多指标组合风险
```

---

### 8.3 周期报告设计

报告生成依赖：

```text
结构化数据：计算变化。
半结构化摘要：生成自然语言总结。
重点关注项：提炼报告重点。
健康记忆：补充长期背景。
AI模型：生成用户可读报告。
```

报告类型：

```text
周报
月报
年度报告
体检报告解读
慢病专项报告
减重专项报告
情绪睡眠报告
用药依从性报告
```

---

## 9. 安全、权限与合规设计

## 9.1 核心原则

```text
用户健康数据默认归用户所有。
机构查看必须经过授权。
AI处理必须留痕。
区域和产业端只能使用脱敏汇总数据。
用户可以查看、编辑、删除、撤销授权。
```

---

## 9.2 权限模型

第一阶段C端即可预留：

```text
用户
家庭成员
健康师/机构
平台管理员
```

后续扩展：

```text
社区人员
医生
护士
科室管理员
区域监管人员
产业合作方
```

建议采用：

```text
RBAC：角色权限
ABAC：数据访问范围、用户授权、组织关系
```

---

## 9.3 审计日志

必须记录：

```text
用户上传资料
AI解析调用
AI输出结果
用户确认归档
数据修改
数据删除
机构查看
数据导出
RAG召回内容
Prompt版本
模型返回结果
```

---

## 10. AI安全边界

### 10.1 AI可以做

```text
报告解读
指标解释
健康资料整理
风险提示
复查提醒
用药注意事项提醒
健康建议
医生沟通问题清单
```

### 10.2 AI不应做

```text
明确疾病诊断
替代医生开药
擅自修改治疗方案
承诺治疗效果
忽略医生建议
给出高风险医疗决策
```

### 10.3 输出原则

C端表达应尽量温和：

```text
需要关注
建议观察
建议复查
建议咨询医生/药师
不代表一定存在疾病
请结合医生意见
```

---

## 11. 研发路径规划

## 11.1 阶段一：C端核心闭环验证

### 目标

打通最核心闭环：

```text
用户输入/上传资料
→ AI解析
→ 结构化提取
→ 半结构化摘要
→ 待确认归档
→ 正式健康档案
→ 时间轴/趋势/风险提醒
```

### 功能范围

1. 用户与家庭成员
2. AI健康助手基础对话
3. 图片/PDF上传
4. 体检报告/检验单解析
5. 健康信号提取
6. 待确认归档
7. 健康档案馆
8. 健康时间轴
9. 指标趋势
10. 基础风险提醒
11. 基础健康记忆
12. AI调用日志

### 技术任务

1. 搭建Go/Gin模块化服务。
2. 设计PostgreSQL核心表。
3. 接入对象存储。
4. 接入千问文本和视觉模型。
5. 引入Eino，实现IntentChain、ReportAnalysisChain、SignalExtractChain。
6. 引入Temporal，实现ReportAnalysisWorkflow。
7. 建立ArchiveDraft状态机。
8. 建立基础RiskRule引擎。
9. 建立health_memory_chunks和pgvector检索。
10. 建立AI调用日志。

### 验证指标

1. 报告上传解析成功率。
2. 指标提取准确率。
3. 用户确认归档率。
4. AI解读满意度。
5. 平均处理耗时。
6. 归档后趋势可展示比例。

---

## 11.2 阶段二：健康记忆与个性化AI增强

### 目标

让AI回答不再孤立，而是能够结合用户长期健康上下文。

### 功能范围

1. 健康画像快照
2. 用户健康记忆管理
3. 公共健康知识库
4. RAG问答链
5. 用药上下文查询
6. 体检定制建议
7. 周/月健康报告
8. 复查/用药/打卡提醒

### 技术任务

1. 建立health_profile_snapshots。
2. 建立health_memory_items/chunks。
3. 建立knowledge_documents/chunks。
4. 实现结构化查询 + RAG召回 + Prompt组装。
5. 实现PeriodicReportChain。
6. 实现WeeklyHealthReportWorkflow。
7. 建立MemoryUpdateWorkflow。
8. 建立retrieval_logs。

---

## 11.3 阶段三：B端健康管理协同

### 目标

支持健康师、机构、社区、医院科室管理用户。

### 功能范围

1. 机构组织管理
2. 用户授权绑定机构
3. 健康师工作台
4. 服务对象列表
5. 用户健康档案查看
6. AI健康摘要
7. 高风险用户列表
8. 随访任务
9. 干预计划
10. 机构报表

### 技术任务

1. 建立组织/角色/权限体系。
2. 建立用户授权模型。
3. 建立随访任务系统。
4. 建立机构数据看板。
5. 扩展风险预警同步。
6. 增加B端审计日志。

---

## 11.4 阶段四：区域与产业数据能力

### 目标

面向卫健委、疾控、区域机构和产业方提供脱敏汇总分析。

### 功能范围

1. 区域健康驾驶舱
2. 慢病趋势分析
3. 人群分层分析
4. 公共卫生异常监测
5. 脱敏统计报表
6. 开放API
7. 产业数据服务

### 技术任务

1. 建立数据脱敏与汇总任务。
2. 建立区域统计模型。
3. 建立数据导出审批。
4. 建立开放API网关。
5. 建立区域报表生成任务。
6. 完善合规与审计体系。

---

## 12. 推荐代码工程结构

```text
cmd/
  api-server/
  temporal-worker/

internal/
  app/
    http/
    middleware/
  domain/
    user/
    family/
    material/
    document/
    healthrecord/
    archive/
    timeline/
    trend/
    risk/
    memory/
    report/
    notification/
    audit/
  ai/
    provider/
    eino/
      chains/
        intent/
        report_analysis/
        signal_extract/
        rag_qa/
        periodic_report/
      tools/
      prompts/
    rag/
    memory/
    logs/
  workflow/
    report_analysis/
    archive_confirm/
    risk_check/
    weekly_report/
  infrastructure/
    postgres/
    redis/
    objectstorage/
    temporal/
    vector/
  pkg/
    errors/
    logger/
    idgen/
    jsonschema/
    validator/
```

---

## 13. 关键接口建议

### 13.1 C端输入

```text
POST /api/v1/health-inputs
POST /api/v1/materials/upload
GET  /api/v1/materials/{id}/parse-status
```

### 13.2 AI对话

```text
POST /api/v1/conversations
POST /api/v1/conversations/{id}/messages
GET  /api/v1/conversations/{id}/stream
```

### 13.3 归档草稿

```text
GET  /api/v1/archive-drafts
POST /api/v1/archive-drafts/{id}/confirm
POST /api/v1/archive-drafts/{id}/edit-confirm
POST /api/v1/archive-drafts/{id}/ignore
```

### 13.4 健康档案

```text
GET /api/v1/health-records
GET /api/v1/health-timeline
GET /api/v1/medical-documents
GET /api/v1/metrics/{metric_code}/trend
```

### 13.5 风险与报告

```text
GET /api/v1/risk-alerts
POST /api/v1/risk-alerts/{id}/handle
GET /api/v1/health-reports
GET /api/v1/health-reports/{id}
```

### 13.6 健康记忆

```text
GET    /api/v1/health-memory
DELETE /api/v1/health-memory/{id}
POST   /api/v1/health-memory/{id}/disable
```

---

## 14. 研发优先级

## P0：核心闭环

```text
用户/家庭成员
健康资料上传
AI报告解析
健康信号提取
待确认归档
正式健康档案
健康时间轴
基础趋势
基础风险提醒
AI日志
```

---

## P1：AI上下文与个性化

```text
健康画像快照
用户健康记忆
pgvector检索
公共知识库
RAG问答
周期健康报告
主动提醒
用药/过敏/慢病上下文查询
```

---

## P2：机构协同

```text
组织与权限
用户授权
健康师工作台
随访任务
干预计划
高风险用户列表
机构数据看板
```

---

## P3：区域和产业扩展

```text
区域驾驶舱
脱敏统计
公共卫生预警
开放API
产业数据服务
数据导出审批
```

---

## 15. 主要技术风险与应对

| 风险 | 表现 | 应对 |
|---|---|---|
| OCR识别不准 | 指标数字错误 | OCR+视觉模型双路校验，用户确认 |
| AI提取不稳定 | JSON格式错误 | JSON Schema校验，重试，降级人工编辑 |
| 医疗风险 | AI表达过度诊断 | 提示词约束，安全过滤，免责声明 |
| 数据过多上下文混乱 | AI回答不聚焦 | 健康画像快照 + RAG检索 + 结构化查询 |
| 用户不确认归档 | 数据无法沉淀 | 轻量卡片、批量确认、延迟提醒 |
| 权限复杂 | B端扩展困难 | 第一版预留tenant/org/auth模型 |
| Prompt难维护 | 输出不可控 | Prompt版本化、AI日志、评估集 |
| 成本过高 | 大量模型调用 | 分层模型、缓存、异步处理、摘要复用 |

---

## 16. 最终推荐落地方案

从架构角度，推荐采用以下组合：

```text
Go/Gin：主业务系统
Temporal：长流程与异步任务
Eino：AI编排与RAG链路
PostgreSQL：健康数据事实源
pgvector：健康记忆与知识库检索
Redis：缓存、限流、短期上下文
千问：文本、视觉、Embedding模型能力
对象存储：图片/PDF/原始资料
自研AI日志：Prompt、模型输出、RAG召回、用户反馈
```

第一阶段重点不要做大而全，而是先打通C端最关键闭环：

```text
上传/对话
→ AI理解
→ 结构化提取
→ 半结构化总结
→ 待确认归档
→ 正式档案
→ 趋势/风险/记忆
→ 个性化AI回答
```

这条链路一旦跑通，后面扩展用药、慢病、减重、情绪、家庭健康、健康师协同、区域分析都会比较自然。

---

## 17. 下一步建议

建议下一步继续输出三份更细的技术文档：

1. **核心数据表设计文档**  
   详细定义表结构、字段、索引、状态流转。

2. **AI编排链路设计文档**  
   详细定义Eino链、Prompt、输入输出Schema、模型调用和错误处理。

3. **C端MVP接口设计文档**  
   明确第一阶段API、请求响应、业务流程和前后端协作方式。

