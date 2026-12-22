// env 必需四件（fail-fast，无兜底——suite-hard-rules §1）。
func jwtEnv() (key, issuer, audience string, ttl int, err error) {
	key = os.Getenv("JWT_SIGNING_KEY")
	if key == "" {
		return "", "", "", 0, errors.New("缺少环境变量 JWT_SIGNING_KEY（禁默认值兜底）")
	}
	issuer = os.Getenv("JWT_ISSUER")
	if issuer == "" {
		return "", "", "", 0, errors.New("缺少环境变量 JWT_ISSUER（禁默认值兜底）")
	}
	audience = os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		return "", "", "", 0, errors.New("缺少环境变量 JWT_AUDIENCE（禁默认值兜底）")
	}
	raw := os.Getenv("JWT_TTL_SECONDS")
	ttl, err = strconv.Atoi(raw)
	if err != nil || ttl <= 0 {
		return "", "", "", 0, fmt.Errorf("JWT_TTL_SECONDS 非法 %q: %w", raw, err)
	}
	return key, issuer, audience, ttl, nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// TTLSeconds 取 JWT_TTL_SECONDS（login payload expires_in 用；fail-fast 同 encode）。
func TTLSeconds() (int, error) {
	_, _, _, ttl, err := jwtEnv()
	return ttl, err
}

func hs256(key string, signingInput string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(signingInput))
	return b64(mac.Sum(nil))
}

// Encode 签发 HS256：payload 注入 iat/exp/iss/aud（rails Auth::JwtVerifier.encode 同形）。
func Encode(payload map[string]any) (string, error) {
	key, issuer, audience, ttl, err := jwtEnv()
	if err != nil {
		return "", err
	}
	now := time.Now().Unix()
	full := make(map[string]any, len(payload)+4)
	for k, v := range payload {
		full[k] = v
	}
	full["iat"] = now
	full["exp"] = now + int64(ttl)
	full["iss"] = issuer
	full["aud"] = audience

	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(full)
	if err != nil {
		return "", err
	}
	signingInput := b64(header) + "." + b64(body)
	return signingInput + "." + hs256(key, signingInput), nil
}