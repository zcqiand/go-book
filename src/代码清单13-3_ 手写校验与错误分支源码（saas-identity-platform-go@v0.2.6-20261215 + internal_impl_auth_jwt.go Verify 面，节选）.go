// Verify 验签 HS256：结构三段、header alg 恒等 HS256（alg 混淆拒）、签名 HMAC 比对、
// exp/iss/aud 全验。任一不过返回带语义的错误（上层统一转 401）。
func Verify(token string) (map[string]any, error) {
	key, issuer, audience, _, err := jwtEnv()
	if err != nil {
		return nil, err
	}
	parts := splitSegments(token)
	if len(parts) != 3 {
		return nil, errors.New("token 段数非 3")
	}
	headerRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("header 解码失败: %w", err)
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return nil, fmt.Errorf("header 解析失败: %w", err)
	}
	if header.Alg != "HS256" {
		return nil, fmt.Errorf("alg %q 非法（仅接受 HS256）", header.Alg)
	}
	signingInput := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(hs256(key, signingInput)), []byte(parts[2])) {
		return nil, errors.New("签名校验失败")
	}
	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("payload 解码失败: %w", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadRaw, &claims); err != nil {
		return nil, fmt.Errorf("payload 解析失败: %w", err)
	}
	if exp, ok := numField(claims, "exp"); ok && time.Now().Unix() >= int64(exp) {
		return nil, errors.New("token 已过期")
	}
	if iss, _ := claims["iss"].(string); iss != issuer {
		return nil, fmt.Errorf("iss %q 不符", iss)
	}
	if aud, _ := claims["aud"].(string); aud != audience {
		return nil, fmt.Errorf("aud %q 不符", aud)
	}
	return claims, nil
}

func splitSegments(tok string) []string {
	segs := []string{}
	cur := []rune{}
	for _, r := range tok {
		if r == '.' {
			segs = append(segs, string(cur))
			cur = []rune{}
			continue
		}
		cur = append(cur, r)
	}
	return append(segs, string(cur))
}

// numField 取数值 claim（json 反序列化数字落 float64）。
func numField(claims map[string]any, key string) (float64, bool) {
	v, ok := claims[key].(float64)
	return v, ok
}