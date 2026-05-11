INSERT INTO ai_prompt_templates (
    id, code, version, locale, task_type, content, input_schema, metadata, status
) VALUES
(
    'prompt_report_parse_v1',
    'report_parse',
    'v1',
    'zh-CN',
    'report_analysis',
    '你是健康资料解析助手。请从用户提供的报告文本或视觉识别结果中提取摘要、指标、关注项，只输出符合 schema 的 JSON。不要直接写正式健康档案。',
    '{"required":["title","content"]}'::jsonb,
    '{"owner":"health-ai-foundation"}'::jsonb,
    'active'
),
(
    'prompt_health_input_v1',
    'health_input_parse',
    'v1',
    'zh-CN',
    'health_input',
    '你是健康输入理解助手。请识别用户输入中的健康事件、指标、用药、症状和可归档候选项，只输出结构化 JSON。',
    '{"required":["content"]}'::jsonb,
    '{"owner":"health-ai-foundation"}'::jsonb,
    'active'
),
(
    'prompt_risk_explain_v1',
    'risk_explain',
    'v1',
    'zh-CN',
    'risk_explanation',
    '你是健康风险解释助手。风险等级由系统规则提供，你只负责用居民能理解的语言解释原因和建议。',
    '{"required":["risk","facts"]}'::jsonb,
    '{"owner":"health-ai-foundation"}'::jsonb,
    'active'
),
(
    'prompt_memory_extract_v1',
    'memory_extract',
    'v1',
    'zh-CN',
    'memory_extraction',
    '你是健康记忆抽取助手。只能从已确认健康事实中抽取长期记忆候选，必须保留证据链。',
    '{"required":["confirmed_facts"]}'::jsonb,
    '{"owner":"health-ai-foundation"}'::jsonb,
    'active'
)
ON CONFLICT (code, version) DO UPDATE SET
    content = EXCLUDED.content,
    input_schema = EXCLUDED.input_schema,
    metadata = EXCLUDED.metadata,
    status = EXCLUDED.status,
    updated_at = NOW();

INSERT INTO ai_schema_contracts (
    id, code, version, schema, status
) VALUES
(
    'schema_report_parse_result_v1',
    'report_parse_result',
    'v1',
    '{
      "type":"object",
      "required":["summary","metrics","concerns"],
      "properties":{
        "summary":{"type":"string"},
        "metrics":{"type":"array"},
        "concerns":{"type":"array"},
        "archive_drafts":{"type":"array"}
      }
    }'::jsonb,
    'active'
),
(
    'schema_health_input_result_v1',
    'health_input_result',
    'v1',
    '{
      "type":"object",
      "required":["summary","archive_drafts"],
      "properties":{
        "summary":{"type":"string"},
        "archive_drafts":{"type":"array"},
        "memory_candidates":{"type":"array"}
      }
    }'::jsonb,
    'active'
),
(
    'schema_risk_explanation_v1',
    'risk_explanation',
    'v1',
    '{
      "type":"object",
      "required":["title","description","suggestions"],
      "properties":{
        "title":{"type":"string"},
        "description":{"type":"string"},
        "suggestions":{"type":"array"}
      }
    }'::jsonb,
    'active'
),
(
    'schema_memory_candidate_v1',
    'memory_candidate',
    'v1',
    '{
      "type":"object",
      "required":["memory_type","content","evidence","confidence"],
      "properties":{
        "memory_type":{"type":"string"},
        "content":{"type":"string"},
        "evidence":{"type":"object"},
        "confidence":{"type":"number"}
      }
    }'::jsonb,
    'active'
)
ON CONFLICT (code, version) DO UPDATE SET
    schema = EXCLUDED.schema,
    status = EXCLUDED.status,
    updated_at = NOW();

INSERT INTO ai_flow_definitions (
    id, code, flow_type, version, engine, prompt_codes, schema_codes, context_policy, status
) VALUES
(
    'flow_report_analysis_v1',
    'report-analysis-v1',
    'report_analysis',
    'v1',
    'eino',
    '["report_parse"]'::jsonb,
    '["report_parse_result"]'::jsonb,
    '{"use_structured_facts":true,"use_health_memory":true,"use_personal_rag":true,"use_public_knowledge":true,"recent_message_limit":8}'::jsonb,
    'active'
),
(
    'flow_health_input_v1',
    'health-input-v1',
    'health_input',
    'v1',
    'eino',
    '["health_input_parse"]'::jsonb,
    '["health_input_result"]'::jsonb,
    '{"use_structured_facts":true,"use_health_memory":true,"use_personal_rag":true,"use_public_knowledge":false,"recent_message_limit":12}'::jsonb,
    'active'
),
(
    'flow_risk_explain_v1',
    'risk-explain-v1',
    'risk_explanation',
    'v1',
    'eino',
    '["risk_explain"]'::jsonb,
    '["risk_explanation"]'::jsonb,
    '{"use_structured_facts":true,"use_health_memory":true,"use_personal_rag":false,"use_public_knowledge":true,"recent_message_limit":0}'::jsonb,
    'active'
),
(
    'flow_memory_extract_v1',
    'memory-extract-v1',
    'memory_extraction',
    'v1',
    'eino',
    '["memory_extract"]'::jsonb,
    '["memory_candidate"]'::jsonb,
    '{"use_structured_facts":true,"use_health_memory":false,"use_personal_rag":false,"use_public_knowledge":false,"recent_message_limit":0}'::jsonb,
    'active'
)
ON CONFLICT (code) DO UPDATE SET
    version = EXCLUDED.version,
    engine = EXCLUDED.engine,
    prompt_codes = EXCLUDED.prompt_codes,
    schema_codes = EXCLUDED.schema_codes,
    context_policy = EXCLUDED.context_policy,
    status = EXCLUDED.status,
    updated_at = NOW();

INSERT INTO rag_corpora (
    id, code, name, scope, description, metadata
) VALUES
(
    'rag_corpus_public_health',
    'public-health-knowledge',
    '公共健康知识库',
    'public',
    '用于居民健康解释、宣教和风险说明的公共知识库。',
    '{"owner":"health-ai-foundation"}'::jsonb
),
(
    'rag_corpus_personal_health',
    'personal-health-memory',
    '个人健康上下文库',
    'personal',
    '用于个人报告摘要、历史健康上下文和长期记忆检索。',
    '{"owner":"health-ai-foundation"}'::jsonb
)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    scope = EXCLUDED.scope,
    description = EXCLUDED.description,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();
