-- 确定性生成语料（generate_series，同输入同输出）。
-- 行数：contracts=12000 / sample_receipts=12000 / samples=18000（各域 ≥10000）。
-- 关键词覆盖设计（供检索面命中）：
--   contracts.project_name 含「住宅小区」「合同段」「高新区」等
--   contracts.witness_unit 三分之一行为「…检测实验室」类（「实验室」命中面）
--   sample_receipts.remark 十分之一行含「检测报告编号 RCP-…」
--   samples.sample_name 六类基名：「C30混凝土试块/C35混凝土抗渗试块/HRB400E钢筋原材/
--     SBS改性沥青防水卷材/M10砂浆试块/烧结普通砖」（「混凝土」「防水」命中面）

INSERT INTO contracts (
    id, contract_code, client_unit, project_name, project_location,
    construction_unit, inspection_specialty_code, building_unit, supervisor_unit,
    inspection_person, inspection_phone, witness_unit, witness, witness_phone,
    contact_person, contact_phone, entrusted_date, status, created_at, updated_at, tenant_id
)
SELECT
    'ctr-' || lpad(s::text, 8, '0'),
    'HT-2026-' || lpad(s::text, 6, '0'),
    (ARRAY[
        '恒基建设集团有限公司','中南建工股份有限公司','宏远建筑工程有限公司',
        '天正建设集团有限公司','华宇置业发展有限公司','广厦建设工程有限公司'
    ])[1 + s % 6],
    CASE WHEN s % 6 = 4
        THEN (ARRAY['江州','临海','青云','望城','南川','安宁','庆阳','龙泉','峡江','白云'])[1 + s % 10]
             || '市' || (ARRAY['高新区','城东区','滨江新区','经开区','老城区','云谷片区'])[1 + s % 6]
             || '市政道路' || ((s % 3) + 1)::text || '标段合同段工程'
        ELSE (ARRAY['江州','临海','青云','望城','南川','安宁','庆阳','龙泉','峡江','白云'])[1 + s % 10]
             || '市' || (ARRAY['高新区','城东区','滨江新区','经开区','老城区','云谷片区'])[1 + s % 6]
             || (ARRAY['住宅小区','实验学校','综合医院','产业园区','文体中心','安置房','物流园'])[1 + s % 7]
             || ((s % 3) + 1)::text || '期工程'
    END,
    (ARRAY['江州','临海','青云','望城','南川','安宁','庆阳','龙泉','峡江','白云'])[1 + s % 10] || '市' || '学府路' || ((s % 200) + 1)::text || '号',
    (ARRAY[
        '恒基建设集团有限公司','中南建工股份有限公司','宏远建筑工程有限公司',
        '天正建设集团有限公司','华宇置业发展有限公司','广厦建设工程有限公司'
    ])[1 + (s + 2) % 6],
    'JZ-' || lpad(((s % 12) + 1)::text, 2, '0'),
    (ARRAY[
        '恒基建设集团有限公司','中南建工股份有限公司','宏远建筑工程有限公司',
        '天正建设集团有限公司','华宇置业发展有限公司','广厦建设工程有限公司'
    ])[1 + (s + 1) % 6],
    (ARRAY['江州工程监理有限公司','临海监理咨询有限公司','青云监理有限公司','望城监理有限公司'])[1 + s % 4],
    '检查员' || ((s % 40) + 1)::text || '号',
    '138' || lpad(((s * 7) % 100000000)::text, 8, '0'),
    CASE WHEN s % 3 = 0
        THEN (ARRAY['江州建工检测实验室','临海工程质量检测实验室','青云建工实验室','望城安检实验室'])[1 + s % 4]
        ELSE (ARRAY['江州工程监理有限公司','临海监理咨询有限公司','青云监理有限公司','望城监理有限公司'])[1 + s % 4]
    END,
    '见证员' || ((s % 30) + 1)::text || '号',
    '139' || lpad(((s * 11) % 100000000)::text, 8, '0'),
    '联系人' || ((s % 25) + 1)::text,
    '137' || lpad(((s * 13) % 100000000)::text, 8, '0'),
    to_char(make_date(2026, 1, 1) + (s % 330) * INTERVAL '1 day', 'YYYY-MM-DD'),
    CASE WHEN s % 10 = 0 THEN 'archived' WHEN s % 5 = 0 THEN 'pending' ELSE 'active' END,
    make_timestamptz(2026, 1, 1, 8, 0, 0) + s * INTERVAL '5 minutes',
    make_timestamptz(2026, 1, 1, 8, 0, 0) + s * INTERVAL '5 minutes',
    'tenant-01'
FROM generate_series(1, 12000) AS s;

INSERT INTO sample_receipts (
    id, contract_id, commission_code, commission_date, commission_register_code,
    commission_register_date, category_code, project_name, client_unit, building_unit,
    supervisor_unit, construction_unit, witness_unit, sampling_location, witness,
    witness_phone, inspector, inspector_phone, received_by, sample_source,
    test_category, test_environment, main_equipment, test_operator, test_start_date,
    test_end_date, original_record_no, remark, flow_status, tenant_id, retest_mode
)
SELECT
    'rcp-' || lpad(s::text, 8, '0'),
    'ctr-' || lpad((((s * 3) % 12000) + 1)::text, 8, '0'),
    'WT-2026-' || lpad(s::text, 6, '0'),
    to_char(make_date(2026, 1, 5) + (s % 320) * INTERVAL '1 day', 'YYYY-MM-DD'),
    'CR-' || lpad(s::text, 6, '0'),
    to_char(make_date(2026, 1, 6) + (s % 318) * INTERVAL '1 day', 'YYYY-MM-DD'),
    'CAT-' || lpad(((s % 18) + 1)::text, 3, '0'),
    (ARRAY['江州','临海','青云','望城','南川','安宁','庆阳','龙泉','峡江','白云'])[1 + s % 10]
        || '市' || (ARRAY['高新区','城东区','滨江新区','经开区','老城区','云谷片区'])[1 + s % 6]
        || (ARRAY['住宅小区','实验学校','综合医院','产业园区','文体中心','安置房','物流园'])[1 + s % 7]
        || ((s % 3) + 1)::text || '期工程',
    (ARRAY[
        '恒基建设集团有限公司','中南建工股份有限公司','宏远建筑工程有限公司',
        '天正建设集团有限公司','华宇置业发展有限公司','广厦建设工程有限公司'
    ])[1 + s % 6],
    (ARRAY[
        '恒基建设集团有限公司','中南建工股份有限公司','宏远建筑工程有限公司',
        '天正建设集团有限公司','华宇置业发展有限公司','广厦建设工程有限公司'
    ])[1 + (s + 1) % 6],
    (ARRAY['江州工程监理有限公司','临海监理咨询有限公司','青云监理有限公司','望城监理有限公司'])[1 + s % 4],
    (ARRAY[
        '恒基建设集团有限公司','中南建工股份有限公司','宏远建筑工程有限公司',
        '天正建设集团有限公司','华宇置业发展有限公司','广厦建设工程有限公司'
    ])[1 + (s + 2) % 6],
    CASE WHEN s % 3 = 0
        THEN (ARRAY['江州建工检测实验室','临海工程质量检测实验室','青云建工实验室','望城安检实验室'])[1 + s % 4]
        ELSE (ARRAY['江州工程监理有限公司','临海监理咨询有限公司','青云监理有限公司','望城监理有限公司'])[1 + s % 4]
    END,
    '工地现场' || ((s % 9) + 1)::text || '区',
    '见证员' || ((s % 30) + 1)::text || '号',
    '139' || lpad(((s * 11) % 100000000)::text, 8, '0'),
    '检测员' || ((s % 22) + 1)::text || '号',
    '136' || lpad(((s * 17) % 100000000)::text, 8, '0'),
    '收样员' || ((s % 12) + 1)::text || '号',
    CASE WHEN s % 4 = 0 THEN '施工现场取样' WHEN s % 4 = 1 THEN '见证取样' WHEN s % 4 = 2 THEN '监督抽样' ELSE '送样' END,
    (ARRAY['常规检测','节能检测','主体结构检测','防水专项检测'])[1 + s % 4],
    CASE WHEN s % 2 = 0 THEN '常温' ELSE '标养室' END,
    (ARRAY[
        'WAW-1000B Universal Testing Machine',
        'YAW-3000 Compression Testing Machine',
        'WDW-100 Electronic Universal Testing Machine',
        'HJS-60 Concrete Twin-shaft Mixer',
        'DY-200 Digital Display Pressure Testing Machine'
    ])[1 + s % 5],
    '操作员' || ((s % 15) + 1)::text || '号',
    to_char(make_date(2026, 1, 10) + (s % 300) * INTERVAL '1 day', 'YYYY-MM-DD'),
    to_char(make_date(2026, 1, 12) + (s % 300) * INTERVAL '1 day', 'YYYY-MM-DD'),
    'OR-2026-' || lpad(s::text, 6, '0'),
    CASE WHEN s % 10 = 0
        THEN '检测报告编号 RCP-2026-' || lpad(s::text, 6, '0') || '，结果已通知委托方'
        ELSE NULL
    END,
    CASE WHEN s % 7 = 0 THEN 'completed' WHEN s % 7 = 1 THEN 'submitted' ELSE 'draft' END,
    'tenant-01',
    CASE WHEN s % 9 = 0 THEN 'full' WHEN s % 9 = 1 THEN 'partial' ELSE 'none' END
FROM generate_series(1, 12000) AS s;

INSERT INTO samples (
    id, receipt_id, sample_code, sample_name, model, specification, grade, brand,
    manufacturer, structural_part, represent_quantity, sample_quantity, batch_number,
    supply_unit, arrival_date, sampling_date, ext, remark, created_at, updated_at, tenant_id
)
SELECT
    'spl-' || lpad(s::text, 8, '0'),
    'rcp-' || lpad((((s * 5) % 12000) + 1)::text, 8, '0'),
    'YP-2026-' || lpad(s::text, 6, '0'),
    (ARRAY[
        'C30混凝土试块',
        'C35混凝土抗渗试块',
        'HRB400E钢筋原材',
        'SBS改性沥青防水卷材',
        'M10砂浆试块',
        '烧结普通砖'
    ])[1 + s % 6],
    (ARRAY['GB/T 50081','GB/T 1499.2','GB 18242','JG/T 70','GB 5101','GB 175'])[1 + s % 6],
    '150x150x150 标准试模' AS specification,
    (ARRAY['C30','C35','HRB400E','SBS I型','M10','MU10'])[1 + s % 6],
    (ARRAY['金桥牌','海螺牌','华新牌','长城牌','东南牌','恒力牌'])[1 + s % 6],
    (ARRAY['江州金桥建材有限公司','临海海螺水泥有限公司','青云华新新型建材有限公司',
           '望城长城墙体材料有限公司','南川东南混凝土公司','安宁恒力钢构有限公司'])[1 + s % 6],
    (ARRAY['主体结构','主体结构','钢筋工程','屋面工程','砌体工程','砌体工程'])[1 + s % 6],
    ((s % 600) + 100)::text || ' 件',
    ((s % 30) + 3)::text || ' 组',
    'BATCH-2026-' || lpad(((s % 900) + 1)::text, 4, '0'),
    (ARRAY['江州金桥建材有限公司','临海海螺水泥有限公司','青云华新新型建材有限公司',
           '望城长城墙体材料有限公司','南川东南混凝土公司','安宁恒力钢构有限公司'])[1 + s % 6],
    to_char(make_date(2026, 1, 8) + (s % 310) * INTERVAL '1 day', 'YYYY-MM-DD'),
    to_char(make_date(2026, 1, 7) + (s % 310) * INTERVAL '1 day', 'YYYY-MM-DD'),
    jsonb_build_object('batch_idx', s % 900),
    CASE WHEN s % 8 = 0 THEN '委托方自检合格后送检' ELSE NULL END,
    make_timestamptz(2026, 1, 1, 9, 0, 0) + s * INTERVAL '3 minutes',
    make_timestamptz(2026, 1, 1, 9, 0, 0) + s * INTERVAL '3 minutes',
    'tenant-01'
FROM generate_series(1, 18000) AS s;
