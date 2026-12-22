// 摘自 lab-management-system-go@v0.2.6-20261210 快照三文件逐字行引录：business_plane_service.go L83/L86/L89、receipts_service.go L124/L133、sample_plane_service.go L91/L97，段间以注释分隔。
// business_plane_service.go：合同域 ListContracts 的条件构造
q := s.DB.Table(contractsTable).Where("tenant_id = ?", tenantID)
q = q.Where("LOWER(contract_code) LIKE ? OR LOWER(project_name) LIKE ?", kw, kw)
q = q.Where("status = ?", status)

// receipts_service.go：接样单域 ListReceipts 的条件构造
q := s.DB.Table(receiptsTable).Where("tenant_id = ?", tenantID)
q = q.Where("LOWER(commission_code) LIKE ? OR LOWER(project_name) LIKE ?", kw, kw)

// sample_plane_service.go：样品域 ListSamples 的条件构造
q := s.DB.Table(samplesTable).Where("tenant_id = ?", tenantID)
q = q.Where("LOWER(sample_code) LIKE ? OR LOWER(sample_name) LIKE ?", kw, kw)