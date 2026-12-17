package api

// parameter_plane_feature_test.go — 参数面 Feature 测试（REQ-2026-004 Task 8）。
//
// 镜像 rails CalculationMethod/ParamInterface/TechnicalRequirement 三 service
// （2026-12-09 --all 真红修复批，五波 shared 摘列消费侧回放）：
// - 计算方法（M06.F05）：V018 三键 PK（object × parameter × testingStandard），
//   平台级；create 必填 testingStandardCode、撞三键 400 禁 merge；契约路径只 2 段
//   ——get/update 取族首行 testing_standard_code ASC、delete 删整族（族空才 404）；
//   reportNameCode/specimenCount 已退役（DTO 不携带）
// - 参数界面（M06.F08）：create 必填仅 code、version 服务端常量 1；
//   componentPath/sortOrder/isOfficial 已退役；config jsonb DTO 端 null→{}；
//   list 信封；link 4 键（config 已出 link 契约，补 inspectionStandardCode）、
//   unlink 幂等 204、list-links 短信封
// - 技术要求（M06.F06）：业务三键 + 平台级编目无租户列（2026-11-09 人裁归全局，
//   认证但不过滤）；9 列复合 PK（三键 × 六变体含 conditions），三键 API=精确命中
//   变体族 '' 行；缺省 numeric/≥/manual/draft；list 裸数组 4 过滤
//
// 真库 lab_test，WithTx 整体回滚（testsupport.Tx）——不污染种子态。

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// jsonArr 裸数组响应解析（list 无信封端点）。
func jsonArr(t *testing.T, rec *httptest.ResponseRecorder) []any {
	t.Helper()
	var arr []any
	if err := json.Unmarshal(rec.Body.Bytes(), &arr); err != nil {
		t.Fatalf("响应非数组: %v: %s", err, rec.Body.String())
	}
	return arr
}

// TestCalculationMethodCycle 计算方法 V018 三键：三键必填 400 → create 缺省 →
// 撞三键 400 禁 merge → get/list/update/delete（2 段路径=族首行/整族）。
// fn: M06.F05.I01
// fn: M06.F05.I02
// fn: M06.F05.I03
// fn: M06.F05.I04
// fn: M06.F05.I05
func TestCalculationMethodCycle(t *testing.T) {
	s := dictServer(t)
	hdr := dictHdr(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	// 三键列均带 FK —— 先造真父行（object/parameter/standard ×2，同事务）
	objCode := seedObject(t, s, hdr, suffix)
	prmCode := "cm-prm-" + suffix
	stdA := "cm-std-a-" + suffix
	stdB := "cm-std-b-" + suffix
	mustCreateParameter(t, s, hdr, prmCode, suffix)
	mustCreateStandard(t, s, hdr, stdA, suffix)
	mustCreateStandard(t, s, hdr, stdB, suffix)

	// create：object+parameter 必填
	rec := doJSON(t, s, "POST", "/api/calculation-methods",
		map[string]any{"inspectionObjectCode": objCode}, hdr)
	if rec.Code != 400 {
		t.Fatalf("缺 inspectionParameterCode 应 400，得 %d", rec.Code)
	}
	// create：testingStandardCode 必填（V018/R6-2 禁兜底）
	rec = doJSON(t, s, "POST", "/api/calculation-methods", map[string]any{
		"inspectionObjectCode": objCode, "inspectionParameterCode": prmCode,
		"formula": "F = P/B"}, hdr)
	if rec.Code != 400 {
		t.Fatalf("缺 testingStandardCode 应 400，得 %d: %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, s, "POST", "/api/calculation-methods", map[string]any{
		"inspectionObjectCode": objCode, "inspectionParameterCode": prmCode,
		"testingStandardCode": stdA, "formula": "F = P/B"}, hdr)
	if rec.Code != 200 {
		t.Fatalf("create 期望 200，得 %d: %s", rec.Code, rec.Body.String())
	}
	created := jsonBody(t, rec)
	if created["algorithmType"] != "manual" || created["sortOrder"].(float64) != 0 ||
		created["testingStandardCode"] != stdA {
		t.Fatalf("create 缺省值不符: %v", created)
	}
	// 退役列不出 DTO（normalize 契约：nil 键不出 JSON）
	if _, has := created["reportNameCode"]; has {
		t.Fatalf("DTO 不应携带 reportNameCode（0012 摘列）: %v", created)
	}
	if _, has := created["specimenCount"]; has {
		t.Fatalf("DTO 不应携带 specimenCount（0011 摘列）: %v", created)
	}

	// 撞三键 400 禁 merge（V018/R6-2，旧 merge 语义退役）
	rec = doJSON(t, s, "POST", "/api/calculation-methods", map[string]any{
		"inspectionObjectCode": objCode, "inspectionParameterCode": prmCode,
		"testingStandardCode": stdA, "formula": "F = P/B 改"}, hdr)
	if rec.Code != 400 {
		t.Fatalf("撞三键 create 应 400 禁 merge，得 %d: %s", rec.Code, rec.Body.String())
	}
	// 同 2 键不同 standard = 不同行（V018 族）
	rec = doJSON(t, s, "POST", "/api/calculation-methods", map[string]any{
		"inspectionObjectCode": objCode, "inspectionParameterCode": prmCode,
		"testingStandardCode": stdB, "formula": "F = P/C"}, hdr)
	if rec.Code != 200 {
		t.Fatalf("不同 standard create 应 200，得 %d: %s", rec.Code, rec.Body.String())
	}

	// get（契约 2 段路径）= 族首行 testing_standard_code ASC（stdA < stdB）
	rec = doReq(t, s, "GET",
		"/api/calculation-methods/"+objCode+"/"+prmCode, "", hdr)
	got := jsonBody(t, rec)
	if got["testingStandardCode"] != stdA || got["formula"] != "F = P/B" {
		t.Fatalf("get 应族首行（stdA）: %v", got)
	}
	rec = doReq(t, s, "GET", "/api/calculation-methods/nope/x", "", hdr)
	if rec.Code != 404 {
		t.Fatalf("未知键 get 应 404，得 %d", rec.Code)
	}

	// list：裸数组 + 三过滤（testingStandardCode 圈 stdB）
	rec = doReq(t, s, "GET",
		"/api/calculation-methods?inspectionObjectCode="+objCode+
			"&inspectionParameterCode="+prmCode+"&testingStandardCode="+stdB, "", hdr)
	arr := jsonArr(t, rec)
	if len(arr) != 1 || arr[0].(map[string]any)["testingStandardCode"] != stdB {
		t.Fatalf("list testingStandardCode 过滤应 1 条 stdB: %v", arr)
	}
	// list 裸数组（无信封）已由上一行断言（[]any 直解）

	// update PATCH（2 段路径=族首行；PK 列不可改，reportNameCode/specimenCount 退役）
	rec = doJSON(t, s, "PUT", "/api/calculation-methods/"+objCode+"/"+prmCode,
		map[string]any{"roundingRule": "四舍五入"}, hdr)
	if rec.Code != 200 || jsonBody(t, rec)["roundingRule"] != "四舍五入" {
		t.Fatalf("PATCH 不符: %d %s", rec.Code, rec.Body.String())
	}

	// delete（契约 2 段路径）：删整族（两行全没），族空才 404
	rec = doReq(t, s, "DELETE", "/api/calculation-methods/"+objCode+"/"+prmCode, "", hdr)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete 期望 204，得 %d", rec.Code)
	}
	rec = doReq(t, s, "GET",
		"/api/calculation-methods?inspectionObjectCode="+objCode+
			"&inspectionParameterCode="+prmCode, "", hdr)
	if got := len(jsonArr(t, rec)); got != 0 {
		t.Fatalf("delete 应删整族（stdA+stdB 全没），得 %d", got)
	}
	rec = doReq(t, s, "DELETE", "/api/calculation-methods/"+objCode+"/"+prmCode, "", hdr)
	if rec.Code != 404 {
		t.Fatalf("复删应 404，得 %d", rec.Code)
	}
}

// TestParamInterfaceCycle 参数界面五件套 + link/unlink/list-links：create 必填仅
// code（400）、version=1、config 缺省 {}、退役列不出 DTO、信封、link 4 键。
// fn: M06.F08.I01
// fn: M06.F08.I02
// fn: M06.F08.I03
// fn: M06.F08.I04
// fn: M06.F08.I05
// fn: M06.F08.I06
// fn: M06.F03.I07
func TestParamInterfaceCycle(t *testing.T) {
	s := dictServer(t)
	hdr := dictHdr(t)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	prmCode := "pi-prm-" + suffix
	mustCreateParameter(t, s, hdr, prmCode, suffix)
	// link 4 键的 reportName/inspectionStandard 带 FK —— 先造真父行
	stdCode := "pi-std-" + suffix
	mustCreateStandard(t, s, hdr, stdCode, suffix)
	rnCode := "pi-rn-" + suffix
	rec := doJSON(t, s, "POST", "/api/report-names",
		map[string]any{"code": rnCode, "name": "界面链报告"}, hdr)
	if rec.Code != 200 {
		t.Fatalf("report-name create 期望 200，得 %d: %s", rec.Code, rec.Body.String())
	}

	// create：必填仅 code（0002/0004 摘列后）
	rec = doJSON(t, s, "POST", "/api/param-interfaces",
		map[string]any{"name": "无名界面"}, hdr)
	if rec.Code != 400 {
		t.Fatalf("缺 code 应 400，得 %d", rec.Code)
	}
	rec = doJSON(t, s, "POST", "/api/param-interfaces", map[string]any{
		"code": "pi-" + suffix, "name": "界面甲"}, hdr)
	if rec.Code != 200 {
		t.Fatalf("create 期望 200，得 %d: %s", rec.Code, rec.Body.String())
	}
	created := jsonBody(t, rec)
	if cfg, ok := created["config"].(map[string]any); !ok || len(cfg) != 0 {
		t.Fatalf("config 缺省应 {}: %v", created["config"])
	}
	if created["version"].(float64) != 1 {
		t.Fatalf("version 服务端常量 1: %v", created)
	}
	for _, k := range []string{"componentPath", "sortOrder", "isOfficial"} {
		if _, has := created[k]; has {
			t.Fatalf("DTO 不应携带 %s（0002/0004 摘列）: %v", k, created)
		}
	}

	// update：config 写入 + PATCH
	rec = doJSON(t, s, "PUT", "/api/param-interfaces/pi-"+suffix, map[string]any{
		"config": map[string]any{"mode": "auto"}}, hdr)
	if rec.Code != 200 {
		t.Fatalf("update 期望 200，得 %d: %s", rec.Code, rec.Body.String())
	}
	updated := jsonBody(t, rec)
	if cfg := updated["config"].(map[string]any); cfg["mode"] != "auto" {
		t.Fatalf("config jsonb 回读不符: %v", updated["config"])
	}
	// get：退役列不出 DTO
	rec = doReq(t, s, "GET", "/api/param-interfaces/pi-"+suffix, "", hdr)
	if jsonBody(t, rec)["name"] != "界面甲" {
		t.Fatalf("get 不符: %s", rec.Body.String())
	}
	rec = doReq(t, s, "GET", "/api/param-interfaces/nope-"+suffix, "", hdr)
	if rec.Code != 404 {
		t.Fatalf("未知 code get 应 404，得 %d", rec.Code)
	}

	// list：信封 + keyword
	rec = doReq(t, s, "GET", "/api/param-interfaces?keyword=pi-"+suffix, "", hdr)
	m := jsonBody(t, rec)
	if m["page"].(float64) != 1 || m["total"].(float64) != 1 {
		t.Fatalf("list 信封不符: %v", m)
	}

	// link：缺键 400 → link（4 键：reportName + inspectionStandard，config 已出契约）
	// → 重复幂等
	rec = doJSON(t, s, "POST", "/api/param-interfaces/links",
		map[string]any{"inspectionParameterCode": prmCode}, hdr)
	if rec.Code != 400 {
		t.Fatalf("link 缺 paramInterfaceCode 应 400，得 %d", rec.Code)
	}
	for i := 0; i < 2; i++ {
		rec = doJSON(t, s, "POST", "/api/param-interfaces/links", map[string]any{
			"inspectionParameterCode": prmCode, "paramInterfaceCode": "pi-" + suffix,
			"reportNameCode": rnCode, "inspectionStandardCode": stdCode}, hdr)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("link #%d 期望 204，得 %d: %s", i, rec.Code, rec.Body.String())
		}
	}

	// list-links：短信封 + DTO 4 键（config 不在 link 契约）
	rec = doReq(t, s, "GET",
		"/api/param-interfaces/links?inspectionParameterCode="+prmCode, "", hdr)
	lm := jsonBody(t, rec)
	if lm["page"].(float64) != 1 || lm["total"].(float64) != 1 {
		t.Fatalf("list-links 信封不符（重复 link 应仍 1 行）: %v", lm)
	}
	item := lm["items"].([]any)[0].(map[string]any)
	if item["paramInterfaceCode"] != "pi-"+suffix ||
		item["reportNameCode"] != rnCode || item["inspectionStandardCode"] != stdCode {
		t.Fatalf("list-links DTO 不符: %v", item)
	}
	if _, has := item["config"]; has {
		t.Fatalf("link DTO 不应携带 config（0007 域重组出契约）: %v", item)
	}

	// unlink：幂等 204（body）
	for i := 0; i < 2; i++ {
		rec = doJSON(t, s, "DELETE", "/api/param-interfaces/links", map[string]any{
			"inspectionParameterCode": prmCode, "paramInterfaceCode": "pi-" + suffix}, hdr)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("unlink #%d 期望幂等 204，得 %d", i, rec.Code)
		}
	}

	// delete 实体 204 + 复删 404
	rec = doReq(t, s, "DELETE", "/api/param-interfaces/pi-"+suffix, "", hdr)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete 期望 204，得 %d", rec.Code)
	}
	rec = doReq(t, s, "DELETE", "/api/param-interfaces/pi-"+suffix, "", hdr)
	if rec.Code != 404 {
		t.Fatalf("复删应 404，得 %d", rec.Code)
	}
}

// TestTechnicalRequirementCycle 技术要求五件套：三键必填 400 → 缺省
// numeric/≥/manual/draft → 同 PK merge（变体族 ” 行）→ 平台级全局共享 →
// list 过滤 → PATCH（PK 列不可改）→ 删除。
// fn: M06.F06.I01
// fn: M06.F06.I02
// fn: M06.F06.I03
// fn: M06.F06.I04
// fn: M06.F06.I05
func TestTechnicalRequirementCycle(t *testing.T) {
	s := dictServer(t)
	hdr1 := map[string]string{"Authorization": "Bearer " + catalogToken(t, "TENANT-001")}
	hdr2 := map[string]string{"Authorization": "Bearer " + catalogToken(t, "TENANT-002")}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	// 三键列均带 FK —— 先造真父行（object/parameter/standard，同事务）
	objCode := seedObject(t, s, hdr1, suffix)
	prmCode := "tr-prm-" + suffix
	stdCode := "tr-std-" + suffix
	mustCreateParameter(t, s, hdr1, prmCode, suffix)
	mustCreateStandard(t, s, hdr1, stdCode, suffix)
	body := map[string]any{
		"inspectionObjectCode": objCode, "inspectionParameterCode": prmCode,
		"judgmentStandardCode": stdCode, "minValue": 10, "unit": "MPa"}

	// create：三键必填
	miss := map[string]any{}
	for k, v := range body {
		if k != "judgmentStandardCode" {
			miss[k] = v
		}
	}
	rec := doJSON(t, s, "POST", "/api/technical-requirements", miss, hdr1)
	if rec.Code != 400 {
		t.Fatalf("缺 judgmentStandardCode 应 400，得 %d", rec.Code)
	}
	rec = doJSON(t, s, "POST", "/api/technical-requirements", body, hdr1)
	if rec.Code != 200 {
		t.Fatalf("create 期望 200，得 %d: %s", rec.Code, rec.Body.String())
	}
	created := jsonBody(t, rec)
	if created["valueType"] != "numeric" || created["comparison"] != "≥" ||
		created["judgmentMode"] != "manual" || created["verificationStatus"] != "draft" {
		t.Fatalf("create 枚举缺省不符: %v", created)
	}
	if created["minValue"].(float64) != 10 {
		t.Fatalf("载荷不符: %v", created)
	}
	// 平台级编目无租户列（2026-11-09 人裁）：DTO tenantId 恒 null → normalize 摘键
	if _, has := created["tenantId"]; has {
		t.Fatalf("DTO 不应携带 tenantId（六裁定摘列）: %v", created)
	}

	// 同 PK 再 create：merge（三键=精确命中变体族 '' 行）
	body2 := map[string]any{}
	for k, v := range body {
		body2[k] = v
	}
	body2["remark"] = "改"
	rec = doJSON(t, s, "POST", "/api/technical-requirements", body2, hdr1)
	if rec.Code != 200 || jsonBody(t, rec)["remark"] != "改" {
		t.Fatalf("同 PK create 应 merge 200: %d %s", rec.Code, rec.Body.String())
	}

	// 平台级全局共享：TENANT-002 同样可见可寻址（认证但不过滤）
	rec = doReq(t, s, "GET",
		"/api/technical-requirements/"+objCode+"/"+prmCode+"/"+stdCode,
		"", hdr2)
	if rec.Code != 200 {
		t.Fatalf("跨租户 get 应全局可达 200，得 %d: %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, s, "GET", "/api/technical-requirements?inspectionObjectCode="+objCode, "", hdr2)
	if got := len(jsonArr(t, rec)); got != 1 {
		t.Fatalf("跨租户 list 应全局可见 1 条，得 %d", got)
	}

	// get：复合三键
	rec = doReq(t, s, "GET",
		"/api/technical-requirements/"+objCode+"/"+prmCode+"/"+stdCode,
		"", hdr1)
	if jsonBody(t, rec)["unit"] != "MPa" {
		t.Fatalf("get 不符: %s", rec.Body.String())
	}

	// list：4 过滤（verificationStatus=verified 不应命中 draft 行）
	rec = doReq(t, s, "GET",
		"/api/technical-requirements?inspectionObjectCode="+objCode+
			"&inspectionParameterCode="+prmCode+"&judgmentStandardCode="+stdCode+
			"&verificationStatus=verified", "", hdr1)
	if got := len(jsonArr(t, rec)); got != 0 {
		t.Fatalf("verificationStatus=verified 不应命中 draft 行，得 %d", got)
	}
	rec = doReq(t, s, "GET",
		"/api/technical-requirements?inspectionObjectCode="+objCode, "", hdr1)
	if got := len(jsonArr(t, rec)); got != 1 {
		t.Fatalf("list 应 1 条，得 %d", got)
	}

	// update PATCH（PK 列六变体不可改；nil 跳过未提字段保留）
	rec = doJSON(t, s, "PUT",
		"/api/technical-requirements/"+objCode+"/"+prmCode+"/"+stdCode,
		map[string]any{"verificationStatus": "verified", "clause": "6.4.2"}, hdr1)
	if rec.Code != 200 {
		t.Fatalf("update 期望 200，得 %d: %s", rec.Code, rec.Body.String())
	}
	updated := jsonBody(t, rec)
	if updated["verificationStatus"] != "verified" || updated["clause"] != "6.4.2" ||
		updated["minValue"].(float64) != 10 {
		t.Fatalf("PATCH 未提字段应保留: %v", updated)
	}

	// delete 204 + 复删 404
	rec = doReq(t, s, "DELETE",
		"/api/technical-requirements/"+objCode+"/"+prmCode+"/"+stdCode,
		"", hdr1)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete 期望 204，得 %d", rec.Code)
	}
	rec = doReq(t, s, "DELETE",
		"/api/technical-requirements/"+objCode+"/"+prmCode+"/"+stdCode,
		"", hdr1)
	if rec.Code != 404 {
		t.Fatalf("复删应 404，得 %d", rec.Code)
	}
}
