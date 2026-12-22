# 跳 1：lab 跳板，返回登录页地址与 state
curl "http://localhost:5211/api/auth/sso/authorize?redirect_uri=http%3A%2F%2Flocalhost%3A5201%2Flogin&state=st_ch031_e2e_final&client_id=lab-management&response_type=code"
# 跳 2：saas 授权码签发（Bearer 获取：先 POST http://localhost:5111/api/v1/auth/login，body {"username":"alice","password":"dev123456","clientId":"lab-management"}，200 返回的 accessToken 即此令牌；实测实录见 receipts-ch031）
curl -X POST http://localhost:5111/api/v1/oauth/authorize -H "Authorization: Bearer <alice 的令牌>" \
  -d '{"clientId":"lab-management","redirectUri":"http://localhost:5201/login","responseType":"code","scope":"lab.read lab.write","state":"st_ch031_e2e_final"}'
# 跳 3：lab 回调，出站换令牌（注意 JSON tag 是 snake_case）
curl -X POST http://localhost:5211/api/auth/sso/callback \
  -d '{"code":"ac_8fd18a20-ae59-4666-a2fe-6a3d54277534","redirect_uri":"http://localhost:5201/login"}'