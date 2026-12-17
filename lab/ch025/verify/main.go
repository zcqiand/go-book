// apiguard — OpenAPI 契约 lint + 破坏性变更检测（xr-know-029 ch025 verify 实测工程，写作期新增素材锚）
//
// 血统:  ch023 driftcheck 同款纪律（单文件、零三方依赖、exit 0/2 家族口径）。
// 输入:  apiguard lint -spec <openapi.json>             规范检查
//        apiguard diff -old <old.json> -new <new.json>  两版契约比对
// Output: stdout 文本报告；exit 0=全绿/无破坏 2=ERROR/BREAK 命中 1=运行错误(参数/IO/JSON)
//
// 是否确定性: 是（同输入同输出，零随机零时钟零网络零数据库）。
// 复用提示: 解析器是「约定最小子集」专用路线——只消费两仓工具链(TypeSpec emit)
//           产出的 OpenAPI 3.0 JSON 形态(paths/responses/parameters/components.
//           schemas 的 type/format/$ref/items/anyOf/oneOf/required/properties)。
//           不支持 YAML、不解析外部 $ref、不做 deep schema 校验（限界详见 receipt-b）。
//
// lint 规则面（E=ERROR 命中即 exit 2；W=WARN 只报告不拦截）:
//   E-L1 operationId 存在且全文档唯一
//   E-L2 每 operation responses 至少一个 2xx 成功响应
//   E-L3 path 模板 {参数} 必须在该 operation 声明为 path 参数
//   E-L4 schema required[] 每项必须存在于 properties
//   E-L5 openapi 版本字段存在且以 3 开头
//   W-L6 operation 无错误响应（无任何非 2xx 条目，default 计入）
//   W-L7 参数缺 description
//   W-L8 schema 缺 description
//   W-L9 property 缺 description
//
// diff 破坏性规则面（BREAK 命中即 exit 2）:
//   D1 删除 path
//   D2 删除 operation（既有 path 下方法消失）
//   D3 删除响应码（含 default）
//   D4 既有 schema property 签名变更（type/format/$ref/items/组合递归）
//   D5 既有 schema required[] 新增项——仅当 schema 被某 requestBody $ref 引用
//      （消费方旧请求被拒）；非请求侧 required 收紧降级为 WARN 注记。
//      inline（非 $ref）requestBody 不在侦测面（saas 4 / lab 8 处，见 requestSchemaNames 注释）
// 非破坏白名单（SAFE，只报告不拦截，对照验证防误报）:
//   W1 新增 path / 既有 path 新增 operation
//   W2 新增响应码
//   W3 新增可选字段（properties 新项且未进 required）
//   另: 新增/删除 schema、删除 property、新增 parameter 一律按 NOTE 注记不拦截
//   （消费面取决于读写方，限界见 receipt-b）。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	exitOK    = 0
	exitBlock = 2
	exitErr   = 1
)

var httpMethods = map[string]bool{
	"get": true, "post": true, "put": true, "patch": true,
	"delete": true, "head": true, "options": true,
}

var tmplParamRe = regexp.MustCompile(`\{(\w+)\}`)
var code2xxRe = regexp.MustCompile(`^2\d\d$`)

// ---- 文档模型（约定最小子集） ----

type schemaNode struct {
	Type        string                 `json:"type"`
	Format      string                 `json:"format"`
	Ref         string                 `json:"$ref"`
	Items       *schemaNode            `json:"items"`
	Properties  map[string]*schemaNode `json:"properties"`
	Required    []string               `json:"required"`
	Description string                 `json:"description"`
	AnyOf       []*schemaNode          `json:"anyOf"`
	OneOf       []*schemaNode          `json:"oneOf"`
}

type paramSpec struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Required    bool        `json:"required"`
	Description string      `json:"description"`
	Schema      *schemaNode `json:"schema"`
}

type mediaSpec struct {
	Schema *schemaNode `json:"schema"`
}

type responseSpec struct {
	Description string                `json:"description"`
	Content     map[string]*mediaSpec `json:"content"`
}

type requestBodySpec struct {
	Required bool                  `json:"required"`
	Content  map[string]*mediaSpec `json:"content"`
}

type operationSpec struct {
	OperationID string                   `json:"operationId"`
	Parameters  []*paramSpec             `json:"parameters"`
	RequestBody *requestBodySpec         `json:"requestBody"`
	Responses   map[string]*responseSpec `json:"responses"`
}

type docSpec struct {
	OpenAPI    string                               `json:"openapi"`
	Paths      map[string]map[string]*operationSpec `json:"-"`
	Components struct {
		Schemas map[string]*schemaNode `json:"schemas"`
	} `json:"components"`

	// IgnoredPathItemKeys 记录解析时跳过的非方法键（x-* 扩展、summary 等），
	// 快照实测：两仓各 1 处 x-fuzz（/api/v1/oauth/token，string 值形态）。
	IgnoredPathItemKeys []string
}

// loadDoc 两段式解析：先取 paths 原始键集，再逐 path 分拣——
// HTTP 方法键 → operationSpec；其余键（x-fuzz 等扩展/注记键）跳过并计数。
// 这是「约定最小子集」解析器的核心容错点：OpenAPI path item 允许任意
// 非方法键共存，直解析到 map[string]operationSpec 会被 string 值击穿。
func loadDoc(path string) (*docSpec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var top struct {
		OpenAPI    string `json:"openapi"`
		Paths      map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]*schemaNode `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, fmt.Errorf("json decode %s: %w", path, err)
	}
	if top.Paths == nil {
		return nil, fmt.Errorf("%s: no paths object (not a supported OpenAPI JSON form)", path)
	}
	d := &docSpec{OpenAPI: top.OpenAPI, Paths: map[string]map[string]*operationSpec{}}
	d.Components = top.Components
	for pth, rawItem := range top.Paths {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(rawItem, &fields); err != nil {
			return nil, fmt.Errorf("json decode path item %s in %s: %w", pth, path, err)
		}
		ops := map[string]*operationSpec{}
		for k, rv := range fields {
			if httpMethods[k] {
				var op operationSpec
				if err := json.Unmarshal(rv, &op); err != nil {
					return nil, fmt.Errorf("json decode operation %s %s in %s: %w", k, pth, path, err)
				}
				ops[k] = &op
			} else {
				d.IgnoredPathItemKeys = append(d.IgnoredPathItemKeys, pth+" "+k)
			}
		}
		d.Paths[pth] = ops
	}
	sort.Strings(d.IgnoredPathItemKeys)
	return d, nil
}

func refName(ref string) string {
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}
	return ref
}

// sig 生成 schema 节点的比对签名：type/format/$ref/items/anyOf/oneOf 递归展开
// （properties/required 不进签名——字段增删由 W3/D5 规则单独判定，避免重复计伤）。
func sig(s *schemaNode) string {
	if s == nil {
		return "<nil>"
	}
	if s.Ref != "" {
		return "ref:" + refName(s.Ref)
	}
	var b strings.Builder
	b.WriteString("t:" + s.Type)
	if s.Format != "" {
		b.WriteString("/" + s.Format)
	}
	if s.Items != nil {
		b.WriteString("[" + sig(s.Items) + "]")
	}
	if len(s.AnyOf) > 0 {
		parts := make([]string, 0, len(s.AnyOf))
		for _, a := range s.AnyOf {
			parts = append(parts, sig(a))
		}
		sort.Strings(parts)
		b.WriteString("anyOf{" + strings.Join(parts, "|") + "}")
	}
	if len(s.OneOf) > 0 {
		parts := make([]string, 0, len(s.OneOf))
		for _, o := range s.OneOf {
			parts = append(parts, sig(o))
		}
		sort.Strings(parts)
		b.WriteString("oneOf{" + strings.Join(parts, "|") + "}")
	}
	return b.String()
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedMethods(item map[string]*operationSpec) []string {
	out := make([]string, 0, len(item))
	for m := range item {
		if httpMethods[m] {
			out = append(out, m)
		}
	}
	sort.Strings(out)
	return out
}

func sortedPaths(d *docSpec) []string {
	return sortedKeys(d.Paths)
}

// ---- lint ----

type lintFinding struct {
	severity string // ERROR / WARN
	rule     string
	msg      string
}

func lintDoc(d *docSpec) []lintFinding {
	var finds []lintFinding
	push := func(sev, rule, msg string) {
		finds = append(finds, lintFinding{sev, rule, msg})
	}

	if d.OpenAPI == "" || !strings.HasPrefix(d.OpenAPI, "3") {
		push("ERROR", "E-L5", fmt.Sprintf("openapi version field missing or not 3.x: %q", d.OpenAPI))
	}

	schemas := d.Components.Schemas
	for _, sname := range sortedKeys(schemas) {
		s := schemas[sname]
		if s == nil {
			continue
		}
		if strings.TrimSpace(s.Description) == "" {
			push("WARN", "W-L8", "schema description empty: "+sname)
		}
		props := map[string]*schemaNode{}
		if s.Properties != nil {
			props = s.Properties
		}
		for _, r := range s.Required {
			if _, ok := props[r]; !ok {
				push("ERROR", "E-L4",
					fmt.Sprintf("required field %q not in properties of schema %s", r, sname))
			}
		}
		for _, pname := range sortedKeys(props) {
			if ps := props[pname]; ps != nil && strings.TrimSpace(ps.Description) == "" {
				push("WARN", "W-L9", fmt.Sprintf("property description empty: %s.%s", sname, pname))
			}
		}
	}

	opIDSeen := map[string]string{} // operationId -> 首次出现位置
	for _, pth := range sortedPaths(d) {
		item := d.Paths[pth]
		tmpl := map[string]bool{}
		for _, m := range tmplParamRe.FindAllStringSubmatch(pth, -1) {
			tmpl[m[1]] = true
		}
		for _, m := range sortedMethods(item) {
			op := item[m]
			loc := strings.ToUpper(m) + " " + pth
			if strings.TrimSpace(op.OperationID) == "" {
				push("ERROR", "E-L1", "operationId missing: "+loc)
			} else if prev, dup := opIDSeen[op.OperationID]; dup {
				push("ERROR", "E-L1",
					fmt.Sprintf("operationId duplicated %q: %s (first seen %s)", op.OperationID, loc, prev))
			} else {
				opIDSeen[op.OperationID] = loc
			}
			declared := map[string]bool{}
			for _, p := range op.Parameters {
				if p.In == "path" {
					declared[p.Name] = true
				}
				if strings.TrimSpace(p.Description) == "" {
					push("WARN", "W-L7", "parameter description empty: "+p.Name+" ("+loc+")")
				}
			}
			for name := range tmpl {
				if !declared[name] {
					push("ERROR", "E-L3",
						fmt.Sprintf("path template {%s} not declared as path parameter: %s", name, loc))
				}
			}
			has2xx, hasErr := false, false
			for code := range op.Responses {
				if code2xxRe.MatchString(code) {
					has2xx = true
				} else {
					hasErr = true
				}
			}
			if !has2xx {
				push("ERROR", "E-L2", "no 2xx success response: "+loc)
			}
			if !hasErr {
				push("WARN", "W-L6", "no error response (only 2xx): "+loc)
			}
		}
	}
	return finds
}

func opCount(d *docSpec) int {
	n := 0
	for _, item := range d.Paths {
		n += len(sortedMethods(item))
	}
	return n
}

func runLint(specPath string, out io.Writer) int {
	d, err := loadDoc(specPath)
	if err != nil {
		fmt.Fprintf(out, "APIGUARD LINT error: %v\n", err)
		return exitErr
	}
	finds := lintDoc(d)
	errCount, warnCount := 0, 0
	fmt.Fprintf(out, "APIGUARD LINT spec=%s\n", filepath.ToSlash(specPath))
	for _, f := range finds {
		if f.severity == "ERROR" {
			errCount++
		} else {
			warnCount++
		}
		fmt.Fprintf(out, "[%s] %s %s\n", f.rule, f.severity, f.msg)
	}
	result := "PASS"
	if errCount > 0 {
		result = "FAIL"
	}
	fmt.Fprintf(out, "summary: paths=%d ops=%d ERROR=%d WARN=%d RESULT: %s\n",
		len(d.Paths), opCount(d), errCount, warnCount, result)
	if errCount > 0 {
		return exitBlock
	}
	return exitOK
}

// ---- diff ----

type diffFinding struct {
	tag string // D1..D5 / W1 / W2 / W3 / NOTE
	sev string // BREAK / SAFE / WARN
	msg string
}

// requestSchemaNames 收集所有 requestBody 里以 $ref 引用的 schema 名。
// 限界：inline（非 $ref）requestBody 不入集合——快照实测内联并非零：
// saas 4 处 / lab 8 处（多为小型状态字段对象，如 patch status），
// 该形态的 required 变更不在 D5 侦测面（receipt-b 如实申报）。
func requestSchemaNames(d *docSpec) map[string]bool {
	set := map[string]bool{}
	for _, item := range d.Paths {
		for _, m := range sortedMethods(item) {
			rb := item[m].RequestBody
			if rb == nil {
				continue
			}
			for _, mt := range rb.Content {
				if mt != nil && mt.Schema != nil && mt.Schema.Ref != "" {
					set[refName(mt.Schema.Ref)] = true
				}
			}
		}
	}
	return set
}

func diffDocs(oldD, newD *docSpec) []diffFinding {
	var finds []diffFinding
	add := func(tag, sev, msg string) {
		finds = append(finds, diffFinding{tag, sev, msg})
	}
	reqSchemas := requestSchemaNames(newD)

	// 路径面：D1 删 path / D2 删 operation / D3 删响应码；W1、W2 白名单
	for _, pth := range sortedPaths(oldD) {
		oldItem := oldD.Paths[pth]
		newItem, ok := newD.Paths[pth]
		if !ok {
			add("D1", "BREAK", "path removed: "+pth)
			continue
		}
		for _, m := range sortedMethods(oldItem) {
			newOp, ok := newItem[m]
			if !ok {
				add("D2", "BREAK", fmt.Sprintf("operation removed: %s %s", strings.ToUpper(m), pth))
				continue
			}
			oldOp := oldItem[m]
			for _, code := range sortedKeys(oldOp.Responses) {
				if _, ok := newOp.Responses[code]; !ok {
					add("D3", "BREAK",
						fmt.Sprintf("response removed: %s %s loses %s", strings.ToUpper(m), pth, code))
				}
			}
			for _, code := range sortedKeys(newOp.Responses) {
				if _, ok := oldOp.Responses[code]; !ok {
					add("W2", "SAFE",
						fmt.Sprintf("response added: %s %s gains %s", strings.ToUpper(m), pth, code))
				}
			}
		}
		for _, m := range sortedMethods(newItem) {
			if _, ok := oldItem[m]; !ok {
				add("W1", "SAFE", fmt.Sprintf("operation added: %s %s", strings.ToUpper(m), pth))
			}
		}
	}
	for _, pth := range sortedPaths(newD) {
		if _, ok := oldD.Paths[pth]; !ok {
			add("W1", "SAFE", "path added: "+pth)
		}
	}

	// schema 面：D5 required 新增（请求侧 BREAK / 其余 WARN）、D4 签名变更、W3 可选新增
	oldSchemas := oldD.Components.Schemas
	newSchemas := newD.Components.Schemas
	for _, sname := range sortedKeys(oldSchemas) {
		oldS := oldSchemas[sname]
		newS, ok := newSchemas[sname]
		if !ok {
			add("NOTE", "WARN", "schema removed: "+sname) // 消费面看引用处，此处只注记
			continue
		}
		if oldS == nil || newS == nil {
			continue
		}
		oldReq := map[string]bool{}
		for _, r := range oldS.Required {
			oldReq[r] = true
		}
		var reqAdded []string
		for _, r := range newS.Required {
			if !oldReq[r] {
				reqAdded = append(reqAdded, r)
			}
		}
		if len(reqAdded) > 0 {
			sort.Strings(reqAdded)
			if reqSchemas[sname] {
				add("D5", "BREAK", fmt.Sprintf("required added on request schema %s: %s",
					sname, strings.Join(reqAdded, ",")))
			} else {
				add("NOTE", "WARN", fmt.Sprintf("required added on non-request schema %s: %s",
					sname, strings.Join(reqAdded, ",")))
			}
		}
		oldProps := map[string]*schemaNode{}
		if oldS.Properties != nil {
			oldProps = oldS.Properties
		}
		newProps := map[string]*schemaNode{}
		if newS.Properties != nil {
			newProps = newS.Properties
		}
		for _, pname := range sortedKeys(oldProps) {
			newPs, exists := newProps[pname]
			if !exists {
				// property 删除：消费面取决于读方/写方，保守只注记（限界见 receipt-b）
				add("NOTE", "WARN", fmt.Sprintf("property removed: %s.%s", sname, pname))
				continue
			}
			if before, after := sig(oldProps[pname]), sig(newPs); before != after {
				add("D4", "BREAK", fmt.Sprintf("property type changed: %s.%s %s -> %s",
					sname, pname, before, after))
			}
		}
		for _, pname := range sortedKeys(newProps) {
			if _, ok := oldProps[pname]; ok {
				continue
			}
			isReq := false
			for _, r := range newS.Required {
				if r == pname {
					isReq = true
					break
				}
			}
			if isReq {
				continue // 已由 D5 计伤，不重复报
			}
			add("W3", "SAFE", fmt.Sprintf("optional property added: %s.%s", sname, pname))
		}
	}
	for _, sname := range sortedKeys(newSchemas) {
		if _, ok := oldSchemas[sname]; !ok {
			add("NOTE", "SAFE", "schema added: "+sname)
		}
	}
	return finds
}

func runDiff(oldPath, newPath string, out io.Writer) int {
	oldD, err := loadDoc(oldPath)
	if err != nil {
		fmt.Fprintf(out, "APIGUARD DIFF error: %v\n", err)
		return exitErr
	}
	newD, err := loadDoc(newPath)
	if err != nil {
		fmt.Fprintf(out, "APIGUARD DIFF error: %v\n", err)
		return exitErr
	}
	finds := diffDocs(oldD, newD)
	breakCount, safeCount, warnCount := 0, 0, 0
	fmt.Fprintf(out, "APIGUARD DIFF old=%s new=%s\n", filepath.ToSlash(oldPath), filepath.ToSlash(newPath))
	for _, f := range finds {
		switch f.sev {
		case "BREAK":
			breakCount++
		case "SAFE":
			safeCount++
		default:
			warnCount++
		}
		fmt.Fprintf(out, "[%s] %s %s\n", f.tag, f.sev, f.msg)
	}
	result := "CLEAN"
	if breakCount > 0 {
		result = "BLOCKED"
	}
	fmt.Fprintf(out, "summary: BREAK=%d SAFE=%d WARN=%d RESULT: %s\n",
		breakCount, safeCount, warnCount, result)
	if breakCount > 0 {
		return exitBlock
	}
	return exitOK
}

func run(args []string, out io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(out, "usage: apiguard lint -spec <openapi.json> | apiguard diff -old <old.json> -new <new.json>")
		return exitErr
	}
	switch args[0] {
	case "lint":
		fs := flag.NewFlagSet("lint", flag.ContinueOnError)
		fs.SetOutput(out)
		spec := fs.String("spec", "", "openapi.json path")
		if err := fs.Parse(args[1:]); err != nil || *spec == "" {
			fmt.Fprintln(out, "usage: apiguard lint -spec <openapi.json>")
			return exitErr
		}
		return runLint(*spec, out)
	case "diff":
		fs := flag.NewFlagSet("diff", flag.ContinueOnError)
		fs.SetOutput(out)
		oldP := fs.String("old", "", "old openapi.json path")
		newP := fs.String("new", "", "new openapi.json path")
		if err := fs.Parse(args[1:]); err != nil || *oldP == "" || *newP == "" {
			fmt.Fprintln(out, "usage: apiguard diff -old <old.json> -new <new.json>")
			return exitErr
		}
		return runDiff(*oldP, *newP, out)
	default:
		fmt.Fprintln(out, "unknown subcommand:", args[0])
		return exitErr
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
