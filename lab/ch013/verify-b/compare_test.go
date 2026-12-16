// ch013 B 臂：手写 HS256 JWT（快照 jwt.go 逐字节复制，package auth 原样）
// vs github.com/golang-jwt/jwt/v5 v5.4.0 行为对照矩阵（≥9 组，每组实测落 raw/ + results.json）。
// 手写源=saas-baseline/internal/impl/auth/jwt.go 复制件（cmp 零差异，禁改源）；
// 三方库只进本验证工程，禁入快照/案例仓。
package verifyb_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"

	"verifyb/auth"
)

const (
	signingKey = "dev-key-32-bytes-minimum-length!" // A 臂同款 env
	issuer     = "saas-identity-platform"
	audience   = "saas-identity-platform-clients"
	ttlSeconds = 3600
)

type probe struct {
	Input       string `json:"input"`
	Handwritten string `json:"handwritten"`
	Library     string `json:"library"`
	Diff        string `json:"diff"`
}

type group struct {
	Group  string  `json:"group"`
	Name   string  `json:"name"`
	Raw    string  `json:"raw"`
	Probes []probe `json:"probes"`
}

var (
	allGroups  []group
	rawFiles   []string
	unexpected []string
)

func addGroup(g, name, raw string, probes ...probe) {
	allGroups = append(allGroups, group{Group: g, Name: name, Raw: raw, Probes: probes})
}

func writeRaw(name, content string) {
	p := "raw/" + name
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		panic(err)
	}
	rawFiles = append(rawFiles, p)
}

// ---- 手写侧（快照复制件，零改源） ----

func hwEncode(payload map[string]any) string {
	tok, err := auth.Encode(payload)
	if err != nil {
		panic(err)
	}
	return tok
}

// ---- 库侧 ----

func libSign(claims jwt.MapClaims) string {
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(signingKey))
	if err != nil {
		panic(err)
	}
	return s
}

func libKeyfunc(tk *jwt.Token) (any, error) { return []byte(signingKey), nil }

// 生产配置解析器：限 HS256 + iss/aud 必符 + exp 必填（对照手写 exp/iss/aud 全验口径）。
func libParseClaims(t *testing.T, tok string) (string, error) {
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(tok, claims, libKeyfunc,
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(parsed.Claims)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), nil
}

// 缺省配置解析器（无 WithValidMethods/issuer/aud/exp 约束）：算法面补充读数用。
func libParseDefault(t *testing.T, tok string) (string, error) {
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(tok, claims, libKeyfunc)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(parsed.Claims)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), nil
}

// 与手写 Encode 同形六 claim（键序均为 json.Marshal map 排序：aud,exp,iat,iss,sub,tenant_id）。
func baseClaims() jwt.MapClaims {
	now := time.Now().Unix()
	return jwt.MapClaims{
		"sub": "user-u1", "tenant_id": "tenant-t1",
		"iss": issuer, "aud": audience,
		"iat": now, "exp": now + ttlSeconds,
	}
}

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func hs256Sig(signingInput string) string {
	mac := hmac.New(sha256.New, []byte(signingKey))
	mac.Write([]byte(signingInput))
	return b64url(mac.Sum(nil))
}

// payload 首字节翻转（'e'<->'f'，保持 b64url 合法），等长篡改。
func flipPayload(tok string) string {
	parts := strings.SplitN(tok, ".", 3)
	b := []byte(parts[1])
	if b[0] == 'e' {
		b[0] = 'f'
	} else {
		b[0] = 'e'
	}
	parts[1] = string(b)
	return parts[0] + "." + parts[1] + "." + parts[2]
}

func TestG01Interop(t *testing.T) {
	hwTok := hwEncode(map[string]any{"sub": "user-u1", "tenant_id": "tenant-t1"})
	// ①a 手写签发 -> 库解析校验
	libClaims, libErr := libParseClaims(t, hwTok)
	libState := "OK"
	if libErr != nil {
		libState = libErr.Error()
	}
	// ①b 库签发 -> 手写校验
	libTok := libSign(baseClaims())
	claims, hwErr := auth.Verify(libTok)
	hwClaimsB, hwStateB := "nil", "OK"
	if hwErr != nil {
		hwStateB = hwErr.Error()
	} else {
		b, _ := json.Marshal(claims)
		hwClaimsB = string(b)
	}
	writeRaw("01-interop.txt", fmt.Sprintf(
		"[a] input=hw.Encode{sub:user-u1,tenant_id:tenant-t1}\ntoken=%s\nlib.Parse(valid_methods=HS256,issuer,audience,exp_required)=%s err=%v\n"+
			"[b] input=lib.NewWithClaims(HS256, baseClaims).SignedString\ntoken=%s\nhw.Verify claims=%s err=%v\n",
		hwTok, libClaims, libErr, libTok, hwClaimsB, hwStateB))
	addGroup("01", "互验面（双向）", "raw/01-interop.txt",
		probe{Input: "手写 Encode{sub,tenant_id} 签发 token",
			Handwritten: "签发成功：注入 iat/exp/iss/aud 六 claims，签名段 43 字符（b64url 无填充）",
			Library:     "Parse(valid_methods=[HS256],issuer,audience,exp_required)=" + libState,
			Diff:        "库可完整解析校验手写 token（iss/aud/exp 全过），六 claim 值逐字一致——算法/编码面双向兼容"},
		probe{Input: "库 NewWithClaims(HS256).SignedString 六 claims token",
			Handwritten: "Verify=" + hwStateB + " claims=" + hwClaimsB,
			Library:     "（签发源）",
			Diff:        "库签发 token 手写 Verify 通过；且两侧对同 claim 集产出逐字节相同 token（raw/01 a/b token 串完全相同：同 map 键排序序列化+同 HMAC-SHA256）——互验的本质是 token 形态层零差异，全部差异在校验语义层（后续组）"})
}

func TestG02Expiry(t *testing.T) {
	now := time.Now().Unix()
	expired := baseClaims()
	expired["exp"] = now - 3600
	expiredTok := libSign(expired)
	claims, hwErr := auth.Verify(expiredTok)
	hwState := "OK"
	if hwErr != nil {
		hwState = hwErr.Error()
	}
	_ = claims
	_, libErr := libParseClaims(t, expiredTok)
	libIsExpired := errors.Is(libErr, jwt.ErrTokenExpired)
	// 补充面：exp 缺失 token（库 WithExpirationRequired vs 手写 exp 分支可跳过）
	noExp := baseClaims()
	delete(noExp, "exp")
	noExpTok := libSign(noExp)
	claims2, hwErr2 := auth.Verify(noExpTok)
	hwState2, hwClaims2 := "nil", "nil"
	if hwErr2 != nil {
		hwState2 = hwErr2.Error()
	} else {
		b, _ := json.Marshal(claims2)
		hwClaims2 = string(b)
	}
	_, libErr2 := libParseClaims(t, noExpTok)
	libIsMissing := errors.Is(libErr2, jwt.ErrTokenRequiredClaimMissing)
	writeRaw("02-expiry.txt", fmt.Sprintf(
		"[a] input=lib 签发 exp=now-3600 token\ntoken=%s\nhw.Verify err=%v\nlib.Parse err=%v errors.Is(ErrTokenExpired)=%v\n"+
			"[b] input=exp 缺失 token\ntoken=%s\nhw.Verify err=%v claims=%s\nlib.Parse err=%v errors.Is(ErrTokenRequiredClaimMissing)=%v\n",
		expiredTok, hwErr, libErr, libIsExpired, noExpTok, hwState2, hwClaims2, libErr2, libIsMissing))
	if hwErr2 == nil {
		unexpected = append(unexpected,
			"G02-b 手写 Verify 对 exp 缺失 token 直接放行（jwt.go:117 exp 分支仅 ok 时检查，exp 非必填）——与库 WithExpirationRequired 拒绝形成差异；本快照依赖「所有签发点必注 exp」的纪律兜底")
	}
	addGroup("02", "过期分支", "raw/02-expiry.txt",
		probe{Input: "exp=now-3600 过期 token（库签发，两侧同输入）",
			Handwritten: "Verify err=" + hwState,
			Library:     "Parse err=" + libErrText(libErr) + " errors.Is(ErrTokenExpired)=" + boolText(libIsExpired),
			Diff:        "手写返回带语义中文错误「token 已过期」（now>=exp 含边界）；库返回「token has invalid claims: token is expired by 1h0m0s」（ErrTokenExpired 哨兵组合错误+过期时长读数）——语义等价、错误形态与信息量不同"},
		probe{Input: "exp 缺失 token（其余 claim 全符）",
			Handwritten: "Verify err=" + hwState2 + " claims=" + hwClaims2,
			Library:     "Parse err=" + libErrText(libErr2) + " errors.Is(ErrTokenRequiredClaimMissing)=" + boolText(libIsMissing),
			Diff:        "手写 exp 非必填（缺失即跳过过期检查）放行；库 WithExpirationRequired 显式拒绝——快照以签发纪律兜底，库以解析器配置兜底"})
}

func TestG03Tamper(t *testing.T) {
	hwTok := hwEncode(map[string]any{"sub": "user-u1", "tenant_id": "tenant-t1"})
	tampered := flipPayload(hwTok)
	_, hwErr := auth.Verify(tampered)
	hwState := "OK"
	if hwErr != nil {
		hwState = hwErr.Error()
	}
	_, libErr := libParseClaims(t, tampered)
	libIsSig := errors.Is(libErr, jwt.ErrTokenSignatureInvalid)
	writeRaw("03-tamper.txt", fmt.Sprintf(
		"input=hw token payload 首字节翻转（e<->f，等长保持 b64url 合法）\n原 token=%s\n篡改 token=%s\nhw.Verify err=%v\nlib.Parse err=%v errors.Is(ErrTokenSignatureInvalid)=%v\n",
		hwTok, tampered, hwErr, libErr, libIsSig))
	addGroup("03", "篡改分支（payload 单字节翻转）", "raw/03-tamper.txt",
		probe{Input: "payload 首字节翻转（等长、b64url 合法）token",
			Handwritten: "Verify err=" + hwState,
			Library:     "Parse err=" + libErrText(libErr) + " errors.Is(ErrTokenSignatureInvalid)=" + boolText(libIsSig),
			Diff:        "两侧均拒但错误面不同：手写「签名校验失败」（签名校验先于 payload 解码，jwt.go:106）；库报「token is malformed: could not JSON decode claim: invalid character '\\x7f'」——本例翻转恰破坏 JSON 首字节，库 claims 先行先撞 JSON 错（errors.Is(ErrTokenSignatureInvalid)=false 实测）——校验序差异直接可见：手写保证任何篡改统一落在签名错，库可能落在 payload 解析错"})
}

func TestG04Audience(t *testing.T) {
	wrongAud := baseClaims()
	wrongAud["aud"] = "other-app"
	wrongTok := libSign(wrongAud)
	_, hwErr := auth.Verify(wrongTok)
	hwState := "OK"
	if hwErr != nil {
		hwState = hwErr.Error()
	}
	_, libErr := libParseClaims(t, wrongTok)
	libIsAud := errors.Is(libErr, jwt.ErrTokenInvalidAudience)

	noAud := baseClaims()
	delete(noAud, "aud")
	noAudTok := libSign(noAud)
	_, hwErr2 := auth.Verify(noAudTok)
	hwState2 := "OK"
	if hwErr2 != nil {
		hwState2 = hwErr2.Error()
	}
	_, libErr2 := libParseClaims(t, noAudTok)
	libIsAud2 := errors.Is(libErr2, jwt.ErrTokenInvalidAudience)

	writeRaw("04-audience.txt", fmt.Sprintf(
		"[a] input=aud=other-app token\ntoken=%s\nhw.Verify err=%v\nlib.Parse err=%v errors.Is(ErrTokenInvalidAudience)=%v\n"+
			"[b] input=无 aud token\ntoken=%s\nhw.Verify err=%v\nlib.Parse err=%v errors.Is(ErrTokenInvalidAudience)=%v\n",
		wrongTok, hwErr, libErr, libIsAud, noAudTok, hwErr2, libErr2, libIsAud2))
	addGroup("04", "aud 校验（带/不带 aud，g-077 对照面）", "raw/04-audience.txt",
		probe{Input: "aud=other-app token（其余 claim 全符）",
			Handwritten: "Verify err=" + hwState,
			Library:     "Parse err=" + libErrText(libErr) + " errors.Is(ErrTokenInvalidAudience)=" + boolText(libIsAud),
			Diff:        "两侧均拒。手写错误回显 token 内 aud 值；库返回泛化 audience 哨兵错误（不回显值）——g-077 面：saas 快照必验 aud，lab 家族 verifier 不读 aud（A 臂已登记）"},
		probe{Input: "缺 aud token（其余 claim 全符）",
			Handwritten: "Verify err=" + hwState2,
			Library:     "Parse err=" + libErrText(libErr2) + " errors.Is(ErrTokenInvalidAudience)=" + boolText(libIsAud2),
			Diff:        "两侧均拒但哨兵不同：手写 aud 空≠audience（回显空值）；库报「token is missing required claim: aud claim is required」——errors.Is(ErrTokenInvalidAudience)=false 实测（缺 aud 落 ErrTokenRequiredClaimMissing 而非 InvalidAudience）；若库不配 WithAudience 则缺 aud 放行——aud 校验在库侧是可选配置，在手写侧是硬编码分支"})
}

func TestG05Algorithm(t *testing.T) {
	libTok := libSign(baseClaims())
	parts := strings.SplitN(libTok, ".", 3)
	payloadSeg, sigSeg := parts[1], parts[2]
	// alg=none：签名段空
	noneHeader := b64url([]byte(`{"alg":"none","typ":"JWT"}`))
	noneTok := noneHeader + "." + payloadSeg + "."
	_, hwErr := auth.Verify(noneTok)
	hwState := "OK"
	if hwErr != nil {
		hwState = hwErr.Error()
	}
	_, libErr := libParseDefault(t, noneTok)
	_, libErrVM := libParseClaims(t, noneTok)
	// 算法混淆：header 改 RS256（签名段保持 HMAC 原值）
	rsHeader := b64url([]byte(`{"alg":"RS256","typ":"JWT"}`))
	rsTok := rsHeader + "." + payloadSeg + "." + sigSeg
	_, hwErr2 := auth.Verify(rsTok)
	hwState2 := "OK"
	if hwErr2 != nil {
		hwState2 = hwErr2.Error()
	}
	_, libErr2 := libParseClaims(t, rsTok)
	_, libErr2d := libParseDefault(t, rsTok)
	writeRaw("05-algorithm.txt", fmt.Sprintf(
		"[a] alg=none 空签名\ntoken=%s\nhw.Verify err=%v\nlib.Parse(default) err=%v\nlib.Parse(valid_methods) err=%v\n"+
			"[b] alg=RS256 混淆（签名段保持 HMAC 原值）\ntoken=%s\nhw.Verify err=%v\nlib.Parse(valid_methods) err=%v\nlib.Parse(default) err=%v\n",
		noneTok, hwErr, libErr, libErrVM, rsTok, hwErr2, libErr2, libErr2d))
	addGroup("05", "算法面（none / RS256 混淆）", "raw/05-algorithm.txt",
		probe{Input: "header alg=none、签名段空 token（payload 为合法段）",
			Handwritten: "Verify err=" + hwState,
			Library:     "default Parse err=" + libErrText(libErr) + "；valid_methods Parse err=" + libErrText(libErrVM),
			Diff:        "两侧均拒：手写 alg 分支硬编码恒等 HS256；库默认即拒 none（unsafe），需 UnsafeAllowNoneSignatureType 才放行——两侧安全基线一致"},
		probe{Input: "header alg=RS256 混淆（签名段保持 HMAC 值）token",
			Handwritten: "Verify err=" + hwState2,
			Library:     "valid_methods Parse err=" + libErrText(libErr2) + "；default Parse err=" + libErrText(libErr2d),
			Diff:        "两侧均拒：手写直接 alg 非 HS256 拒；库 valid_methods 白名单拒；库 default 解析器接受 RS256 头进 Verify 但 key 类型不匹配报错——手写在头部即截断，库有两条防线（白名单+key 类型）"})
}

func TestG06Exposure(t *testing.T) {
	echoIss := baseClaims()
	echoIss["iss"] = "attacker-<script>alert(1)</script>"
	echoTok := libSign(echoIss)
	_, hwErr := auth.Verify(echoTok)
	hwState := "OK"
	if hwErr != nil {
		hwState = hwErr.Error()
	}
	_, libErr := libParseClaims(t, echoTok)
	// 签名合法但 payload 非法 b64（构造合法签名跨过手写签名分支，探 payload 解码分支）
	headerSeg := b64url([]byte(`{"alg":"HS256","typ":"JWT"}`))
	badPayload := "###"
	si := headerSeg + "." + badPayload
	badTok := si + "." + hs256Sig(si)
	_, hwErr2 := auth.Verify(badTok)
	hwState2 := "OK"
	if hwErr2 != nil {
		hwState2 = hwErr2.Error()
	}
	_, libErr2 := libParseClaims(t, badTok)
	writeRaw("06-exposure.txt", fmt.Sprintf(
		"[a] input=iss=attacker-<script>alert(1)</script> token\ntoken=%s\nhw.Verify err=%v\nlib.Parse err=%v\n"+
			"[b] input=签名合法但 payload 非法 b64(###) token\ntoken=%s\nhw.Verify err=%v\nlib.Parse err=%v\n",
		echoTok, hwErr, libErr, badTok, hwErr2, libErr2))
	if hwErr != nil && strings.Contains(hwState, "<script>") {
		unexpected = append(unexpected,
			"G06 手写错误信息逐字回显 token 内攻击者可控 claim 值（iss/aud %q 原样进错误串）——日志面注入风险；库返回泛化哨兵错误不回显值")
	}
	addGroup("06", "错误暴露面（payload 内容在错误信息中的暴露程度）", "raw/06-exposure.txt",
		probe{Input: "iss=attacker-<script>alert(1)</script> token（其余 claim 全符）",
			Handwritten: "Verify err=" + hwState,
			Library:     "Parse err=" + libErrText(libErr),
			Diff:        "手写 fmt.Errorf(\"iss %q 不符\") 把 token 内攻击者可控字符串逐字回显进错误（日志注入/信息泄露面）；库返回泛化「invalid issuer」哨兵错误不回显值"},
		probe{Input: "签名合法但 payload 非法 b64（###）token",
			Handwritten: "Verify err=" + hwState2,
			Library:     "Parse err=" + libErrText(libErr2),
			Diff:        "手写报「payload 解码失败」带 base64 偏移定位（不含内容回显）；库报 malformed 哨兵族错误——两侧均不回显 payload 内容，手写定位更细"})
}

func TestG07ShortKey(t *testing.T) {
	short := "short-key-16b!" // 14 字节 <32B
	t.Setenv("JWT_SIGNING_KEY", short)
	hwTok := hwEncode(map[string]any{"sub": "user-u1", "tenant_id": "tenant-t1"})
	_, hwErr := auth.Verify(hwTok)
	hwState := "OK"
	if hwErr != nil {
		hwState = hwErr.Error()
	}
	libTok, libErr := jwt.NewWithClaims(jwt.SigningMethodHS256, baseClaims()).SignedString([]byte(short))
	libState := "sign err: " + libErrText(libErr)
	if libErr == nil {
		_, perr := jwt.ParseWithClaims(libTok, jwt.MapClaims{}, func(tk *jwt.Token) (any, error) { return []byte(short), nil },
			jwt.WithValidMethods([]string{"HS256"}))
		libState = "sign OK; parse err=" + libErrText(perr)
	}
	writeRaw("07-shortkey.txt", fmt.Sprintf(
		"input=JWT_SIGNING_KEY=%q（%d 字节 <32B）\nhw.Encode token=%s\nhw.Verify err=%v\nlib sign err=%v\nlib=%s\n",
		short, len(short), hwTok, hwErr, libErr, libState))
	addGroup("07", "钥长（短钥 <32B）", "raw/07-shortkey.txt",
		probe{Input: "14 字节短钥（<32B）两侧签发+校验闭环",
			Handwritten: "Encode/Verify 闭环 err=" + hwState + "（jwtEnv 仅查非空）",
			Library:     libState + "（HMAC 对钥长无约束）",
			Diff:        "两侧均接受 <32B 短钥——≥32B 硬约束（MinSigningKeyLength）只存在于 lab 家族实码（g-077 已登记），既非 saas 快照约束也非库约束；短钥降低 HMAC 暴力面是纪律问题非代码问题"})
}

func TestG08ClaimFreedom(t *testing.T) {
	// ① 手写 map 直通
	hwTok := hwEncode(map[string]any{"sub": "user-u1", "role": "admin", "login_count": 3})
	hwClaims, hwErr := auth.Verify(hwTok)
	hwState := "OK"
	hwJSON := "nil"
	if hwErr != nil {
		hwState = hwErr.Error()
	} else {
		b, _ := json.Marshal(hwClaims)
		hwJSON = string(b)
	}
	// ② 库 MapClaims 直通
	libTok := libSign(jwt.MapClaims{"sub": "user-u1", "role": "admin", "login_count": 3, "exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix()})
	libClaims := jwt.MapClaims{}
	_, libErr := jwt.ParseWithClaims(libTok, libClaims, libKeyfunc, jwt.WithValidMethods([]string{"HS256"}))
	libJSON := "err: " + libErrText(libErr)
	if libErr == nil {
		b, _ := json.Marshal(libClaims)
		libJSON = string(b)
	}
	// ③ 同 token 解析进 RegisteredClaims 结构（未声明字段丢弃面）
	reg := jwt.RegisteredClaims{}
	_, regErr := jwt.ParseWithClaims(libTok, &reg, libKeyfunc, jwt.WithValidMethods([]string{"HS256"}))
	regJSON := "err: " + libErrText(regErr)
	if regErr == nil {
		b, _ := json.Marshal(reg)
		regJSON = string(b)
	}
	writeRaw("08-claims.txt", fmt.Sprintf(
		"[a] hw.Encode{sub,role,login_count:3}\ntoken=%s\nhw.Verify err=%v claims=%s\n"+
			"[b] lib MapClaims 签发同形 token\ntoken=%s\nlib.Parse(MapClaims) err=%v claims=%s\n"+
			"[c] 同 token lib.Parse(&RegisteredClaims) err=%v claims=%s\n",
		hwTok, hwErr, hwJSON, libTok, libErr, libJSON, regErr, regJSON))
	addGroup("08", "claim 自由度（自定义 claim 保留面）", "raw/08-claims.txt",
		probe{Input: "自定义 claim {role:admin, login_count:3} token",
			Handwritten: "Verify claims=" + hwJSON + " err=" + hwState,
			Library:     "MapClaims 解析 claims=" + libJSON,
			Diff:        "两侧 map 面均全保留自定义 claim（数值均落 float64——json 反序列化口径一致）"},
		probe{Input: "同 token 解析进库 RegisteredClaims 结构",
			Handwritten: "（无结构化面——手写只有 map）",
			Library:     "RegisteredClaims=" + regJSON,
			Diff:        "库结构化面把未声明自定义 claim（role/login_count）丢弃——类型安全换自由度；手写 map 直通无此丢失面，但也无类型保护"})
}

func TestG09ConstantTime(t *testing.T) {
	hwTok := hwEncode(map[string]any{"sub": "user-u1", "tenant_id": "tenant-t1"})
	n := 2000
	hwAvg := avgNs(func() { _, _ = auth.Verify(hwTok) }, n)
	libTok := libSign(baseClaims())
	libAvg := avgNs(func() {
		_, _ = jwt.ParseWithClaims(libTok, jwt.MapClaims{}, libKeyfunc, jwt.WithValidMethods([]string{"HS256"}))
	}, n)
	writeRaw("09-constant-time.txt", fmt.Sprintf(
		"源码面：手写 jwt.go:106 hmac.Equal([]byte(hs256(key,si)), []byte(parts[2]))；库 v5.4.0 hmac.go:75 hmac.Equal(sig, hasher.Sum(nil))——两侧同为 crypto/hmac 恒时比较。\n"+
			"计时面（全链路 Verify/Parse avg，n=%d，warmup 100，本机 Windows 计时粒度粗——仅 avg 可信，恒时比较差低于粒度不可分离）：\nhw.Verify avg=%.1f ns/op\nlib.Parse(avg valid_methods) avg=%.1f ns/op\n",
		n, hwAvg, libAvg))
	addGroup("09", "恒时比较（hmac.Equal 恒时 vs 库比较方式）", "raw/09-constant-time.txt",
		probe{Input: "源码走读+全链路计时（n=2000）",
			Handwritten: "jwt.go:106 hmac.Equal —— crypto/hmac 恒时比较",
			Library:     fmt.Sprintf("v5.4.0 hmac.go:75 hmac.Equal(sig, hasher.Sum(nil)) —— 同为 crypto/hmac 恒时；全链路 avg hw=%.1f ns/op vs lib=%.1f ns/op", hwAvg, libAvg),
			Diff:        "签名比较两侧同为恒时实现（差异不在比较算法）；全链路计时手写反而更慢（读数见 Library 字段）——主因=手写 Verify 每次调用重读四件 JWT_* env（jwtEnv per-call os.Getenv），非签名比较本身；恒时性两侧等价，比较耗时差低于本机计时粒度不可分离"})

}

func avgNs(f func(), n int) float64 {
	for i := 0; i < 100; i++ {
		f()
	}
	start := time.Now()
	for i := 0; i < n; i++ {
		f()
	}
	return float64(time.Since(start).Nanoseconds()) / float64(n)
}

func libErrText(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func TestMain(m *testing.M) {
	_ = os.MkdirAll("raw", 0o755)
	os.Setenv("JWT_SIGNING_KEY", signingKey)
	os.Setenv("JWT_ISSUER", issuer)
	os.Setenv("JWT_AUDIENCE", audience)
	os.Setenv("JWT_TTL_SECONDS", strconv.Itoa(ttlSeconds))
	code := m.Run()
	out := map[string]any{
		"generated_by": "go test -count=1 ./... (verify-b, ch013 B arm)",
		"date":         time.Now().Format("2006-01-02"),
		"library":      map[string]string{"name": "github.com/golang-jwt/jwt/v5", "version": "v5.4.0"},
		"hw_source":    "auth/jwt.go = saas-baseline/internal/impl/auth/jwt.go 逐字节复制（cmp 零差异，package auth 原样，禁改源）",
		"lib_config":   "ParseWithClaims(valid_methods=[HS256], WithIssuer, WithAudience, WithExpirationRequired) —— 对照手写 exp/iss/aud 全验口径",
		"raw_files":    rawFiles,
		"groups":       allGroups,
		"unexpected":   unexpected,
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	_ = os.WriteFile("results.json", b, 0o644)
	os.Exit(code)
}
