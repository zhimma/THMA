DELETE FROM rag_corpora WHERE code IN ('public-health-knowledge', 'personal-health-memory');
DELETE FROM ai_flow_definitions WHERE code IN ('report-analysis-v1', 'health-input-v1', 'risk-explain-v1', 'memory-extract-v1');
DELETE FROM ai_schema_contracts WHERE code IN ('report_parse_result', 'health_input_result', 'risk_explanation', 'memory_candidate');
DELETE FROM ai_prompt_templates WHERE code IN ('report_parse', 'health_input_parse', 'risk_explain', 'memory_extract');
