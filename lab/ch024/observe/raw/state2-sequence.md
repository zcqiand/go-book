# state2 请求序列（base=http://127.0.0.1:5214，2026-12-17T03:50:39+0800）

## R1 登录 POST /api/v1/auth/login
```
curl -s -i -X POST -H Content-Type:\ application/json -d \{\"username\":\"ch024_bob\"\,\"password\":\"dev123456\"\,\"clientId\":\"ch024-console\"\} http://127.0.0.1:5214/api/v1/auth/login 
```
```
HTTP/1.1 200 OK
Content-Length: 1242
Content-Type: application/json
Date: Wed, 16 Dec 2026 19:50:39 GMT
X-Request-Id: d36e377d7688448a

{"accessToken":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJzYWFzLWlkZW50aXR5LXBsYXRmb3JtLWNsaWVudHMiLCJleHAiOjE3OTc0NTQyMzksImlhdCI6MTc5NzQ1MDYzOSwiaXNzIjoic2Fhcy1pZGVudGl0eS1wbGF0Zm9ybSIsInN1YiI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSIsInRlbmFudF9pZCI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMiJ9.z9QLu_Ue5Ca3PLEejbSMrX6OQBjqTEJiFEmcN0TNsfQ","availableTenants":[{"id":"c2400000-0000-4000-8000-000000000004","joinedAt":"2026-12-17T03:50:01.081368+08:00","roleIds":["c2400000-0000-4000-8000-000000000007"],"status":"active","tenantId":"c2400000-0000-4000-8000-000000000002","userId":"c2400000-0000-4000-8000-000000000001"},{"id":"c2400000-0000-4000-8000-000000000005","joinedAt":"2026-12-17T03:50:02.081368+08:00","roleIds":["c2400000-0000-4000-8000-000000000008"],"status":"active","tenantId":"c2400000-0000-4000-8000-000000000003","userId":"c2400000-0000-4000-8000-000000000001"}],"clientId":"ch024-console","currentTenantId":"c2400000-0000-4000-8000-000000000002","expiresIn":3600,"refreshToken":"rt_345d82f4-33d6-46c7-bbcb-a8de63fad1aa","tokenType":"Bearer","user":{"email":"ch024_bob@drill.local","id":"c2400000-0000-4000-8000-000000000001","username":"ch024_bob"},"userId":"c2400000-0000-4000-8000-000000000001"}
```

## R2 列我的租户 GET /api/v1/me/tenants（token=租户甲）
```
curl -s -i -H Authorization:\ Bearer\ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJzYWFzLWlkZW50aXR5LXBsYXRmb3JtLWNsaWVudHMiLCJleHAiOjE3OTc0NTQyMzksImlhdCI6MTc5NzQ1MDYzOSwiaXNzIjoic2Fhcy1pZGVudGl0eS1wbGF0Zm9ybSIsInN1YiI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSIsInRlbmFudF9pZCI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMiJ9.z9QLu_Ue5Ca3PLEejbSMrX6OQBjqTEJiFEmcN0TNsfQ http://127.0.0.1:5214/api/v1/me/tenants 
```
```
HTTP/1.1 200 OK
Content-Length: 520
Content-Type: application/json
Date: Wed, 16 Dec 2026 19:50:40 GMT
X-Request-Id: 33a83bd12c0f5d77

[{"id":"c2400000-0000-4000-8000-000000000004","joinedAt":"2026-12-17T03:50:01.081368+08:00","roleIds":["c2400000-0000-4000-8000-000000000007"],"status":"active","tenantId":"c2400000-0000-4000-8000-000000000002","userId":"c2400000-0000-4000-8000-000000000001"},{"id":"c2400000-0000-4000-8000-000000000005","joinedAt":"2026-12-17T03:50:02.081368+08:00","roleIds":["c2400000-0000-4000-8000-000000000008"],"status":"active","tenantId":"c2400000-0000-4000-8000-000000000003","userId":"c2400000-0000-4000-8000-000000000001"}]
```

## R3 切换租户 POST /api/v1/me/tenants/<乙>/switch（token=租户甲）
```
curl -s -i -X POST -H Authorization:\ Bearer\ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJzYWFzLWlkZW50aXR5LXBsYXRmb3JtLWNsaWVudHMiLCJleHAiOjE3OTc0NTQyMzksImlhdCI6MTc5NzQ1MDYzOSwiaXNzIjoic2Fhcy1pZGVudGl0eS1wbGF0Zm9ybSIsInN1YiI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSIsInRlbmFudF9pZCI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMiJ9.z9QLu_Ue5Ca3PLEejbSMrX6OQBjqTEJiFEmcN0TNsfQ http://127.0.0.1:5214/api/v1/me/tenants/c2400000-0000-4000-8000-000000000003/switch 
```
```
HTTP/1.1 200 OK
Content-Length: 575
Content-Type: application/json
Date: Wed, 16 Dec 2026 19:50:40 GMT
X-Request-Id: 30c9e233080f7213

{"accessToken":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJzYWFzLWlkZW50aXR5LXBsYXRmb3JtLWNsaWVudHMiLCJleHAiOjE3OTc0NTQyNDAsImlhdCI6MTc5NzQ1MDY0MCwiaXNzIjoic2Fhcy1pZGVudGl0eS1wbGF0Zm9ybSIsInN1YiI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSIsInRlbmFudF9pZCI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMyJ9.9aCWVCyHRbNh3vES1_RyJo2xe5H8MsFccWFR7ArOLYU","expiresAt":"2026-12-17T04:50:40.0672533+08:00","refreshToken":"saas-rt-c2400000-0000-4000-8000-000000000001-1797450640067-ud79c_8iohOQmGMEOpfZMrKCLO4y71LS","tenantId":"c2400000-0000-4000-8000-000000000003"}
```

## R4 查菜单 GET /api/v1/me/menus（新 token，租户乙）
```
curl -s -i -H Authorization:\ Bearer\ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJzYWFzLWlkZW50aXR5LXBsYXRmb3JtLWNsaWVudHMiLCJleHAiOjE3OTc0NTQyNDAsImlhdCI6MTc5NzQ1MDY0MCwiaXNzIjoic2Fhcy1pZGVudGl0eS1wbGF0Zm9ybSIsInN1YiI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSIsInRlbmFudF9pZCI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMyJ9.9aCWVCyHRbNh3vES1_RyJo2xe5H8MsFccWFR7ArOLYU http://127.0.0.1:5214/api/v1/me/menus 
```
```
HTTP/1.1 200 OK
Content-Length: 413
Content-Type: application/json
Date: Wed, 16 Dec 2026 19:50:40 GMT
X-Request-Id: 7d1dcf97b4200451

{"ch024-console":[{"children":[],"clientId":"ch024-console","component":null,"icon":null,"id":"c2400000-0000-4000-8000-000000000009","path":"/orders","perms":null,"sortOrder":1,"title":"订单管理","type":"menu"},{"children":[],"clientId":"ch024-console","component":null,"icon":null,"id":"c2400000-0000-4000-8000-00000000000a","path":"/stock","perms":null,"sortOrder":1,"title":"库存管理","type":"menu"}]}
```

## R5 查菜单 GET /api/v1/me/menus（旧 token=租户甲，报障复现）
```
curl -s -i -H Authorization:\ Bearer\ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJzYWFzLWlkZW50aXR5LXBsYXRmb3JtLWNsaWVudHMiLCJleHAiOjE3OTc0NTQyMzksImlhdCI6MTc5NzQ1MDYzOSwiaXNzIjoic2Fhcy1pZGVudGl0eS1wbGF0Zm9ybSIsInN1YiI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMSIsInRlbmFudF9pZCI6ImMyNDAwMDAwLTAwMDAtNDAwMC04MDAwLTAwMDAwMDAwMDAwMiJ9.z9QLu_Ue5Ca3PLEejbSMrX6OQBjqTEJiFEmcN0TNsfQ http://127.0.0.1:5214/api/v1/me/menus 
```
```
HTTP/1.1 200 OK
Content-Length: 413
Content-Type: application/json
Date: Wed, 16 Dec 2026 19:50:40 GMT
X-Request-Id: ed958d6ce9b6992f

{"ch024-console":[{"children":[],"clientId":"ch024-console","component":null,"icon":null,"id":"c2400000-0000-4000-8000-000000000009","path":"/orders","perms":null,"sortOrder":1,"title":"订单管理","type":"menu"},{"children":[],"clientId":"ch024-console","component":null,"icon":null,"id":"c2400000-0000-4000-8000-00000000000a","path":"/stock","perms":null,"sortOrder":1,"title":"库存管理","type":"menu"}]}
```

（序列完成）
