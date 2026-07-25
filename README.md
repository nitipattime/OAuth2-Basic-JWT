# OAuth2 Demo — 2 Systems (Vue3 + Go)

โปรเจกต์เดโมสอน OAuth2 Authorization Code Flow แบบเต็มรูปแบบ ระหว่าง 2 ระบบที่แยกกันจริงๆ
(คนละ port, คนละ codebase) เพื่อให้เห็นภาพว่า production จริงทำงานยังไง

## สถาปัตยกรรม

```
┌─────────────────┐         ┌─────────────────┐
│   System A      │         │   System B      │
│ (Authorization  │         │ (Client App /   │
│    Server)      │         │ Relying Party)  │
│                 │         │                 │
│ auth-server      :9000    │ client-app        :8000
│ auth-server-web  :5173    │ client-app-web     :5174
└─────────────────┘         └─────────────────┘
```

- **auth-server** (Go) — ออก authorization code / access token, เก็บ user, ยืนยันตัวตน
- **auth-server-web** (Vue3) — หน้า Login + Consent ("System B ขอสิทธิ์... Allow/Deny")
- **client-app** (Go) — Client (Relying Party) แลก code เป็น token, เรียก userinfo แทน user
- **client-app-web** (Vue3) — หน้า "Login with System A" + Dashboard แสดงโปรไฟล์

**บัญชีทดสอบ:** `user@example.com` / `password123`
**Client ที่ลงทะเบียนไว้แล้ว:** `client_id=client-app-demo`, `client_secret=supersecret123`

## วิธีรัน (ต้องเปิด 4 terminal พร้อมกัน)

### 1) auth-server (Go backend, System A)
```bash
cd auth-server
cp .env.example .env
go run ./cmd/main.go
# → http://localhost:9000
```

### 2) auth-server-web (Vue3, System A)
```bash
cd auth-server-web
npm install
npm run dev
# → http://localhost:5173
```

### 3) client-app (Go backend, System B)
```bash
cd client-app
cp .env.example .env
go run ./cmd/main.go
# → http://localhost:8000
```

### 4) client-app-web (Vue3, System B)
```bash
cd client-app-web
npm install
npm run dev
# → http://localhost:5174
```

จากนั้นเปิดเบราว์เซอร์ไปที่ **http://localhost:5174** (System B) แล้วกด **"Login with System A"**

## Flow ที่จะเห็น

1. กด Login ที่ System B (`:5174`) → redirect ไป backend System B (`:8000/login`)
2. Backend System B สร้าง `state` แล้ว redirect ไป System A (`:5173/authorize?...`)
3. ถ้ายังไม่ login จะเด้งไปหน้า Login ของ System A ก่อน (ทดสอบด้วยบัญชีด้านบน)
4. เจอหน้า **Consent**: "Client App Demo ต้องการเข้าถึง... " กด **อนุญาต**
5. System A redirect กลับ System B พร้อม `?code=...&state=...`
6. Backend System B เอา `code` ไปแลก token กับ System A แบบ **server-to-server** (ไม่ผ่าน browser)
7. Backend System B เรียก `/api/userinfo` ด้วย token ที่ได้ → สร้าง session ของตัวเอง
8. Redirect ไปหน้า Dashboard (`:5174/dashboard`) → เห็นโปรไฟล์ที่ดึงมาจาก System A จริงๆ

## จุดที่ควรอ่านโค้ดเพื่อเข้าใจ OAuth2 ให้ลึกขึ้น

| ต้องการเข้าใจเรื่อง | ไปดูไฟล์ |
|---|---|
| การออก code / แลก token | `auth-server/internal/service/oauth_service.go` |
| **JWT (HS256) เขียนเองด้วย stdlib — sign/verify** | `auth-server/internal/jwtutil/jwtutil.go` |
| การป้องกัน CSRF ด้วย `state` | `client-app/internal/handler/login.go` + `callback.go` |
| การป้องกัน open redirect | `ValidateClientRedirect` ใน `oauth_service.go` |
| หน้า consent (หัวใจของ user consent) | `auth-server-web/src/views/ConsentView.vue` |
| การเรียก token endpoint แบบ server-to-server | `client-app/internal/oauthclient/client.go` |
| Token response format มาตรฐาน (RFC 6749) | `auth-server/internal/handler/token.go` |
| การ verify JWT แบบ stateless (ไม่ query store) | `UserInfo` ใน `auth-server/internal/handler/userinfo.go` |

## ข้อจำกัดของเดโมนี้ (ของจริงต้องทำเพิ่ม)

- ใช้ **in-memory store** (`map` ใน RAM) — restart แล้วข้อมูลหาย ของจริงต้องใช้ PostgreSQL + Redis
- **password เก็บเป็น plain text** — ของจริงต้อง hash ด้วย bcrypt/argon2
- ไม่มี **PKCE** — ถ้าจะทำ public client (เช่น SPA ที่ไม่มี backend, mobile app) ต้องเพิ่ม PKCE
- ไม่มี **rate limiting / logging / HTTPS** — ต้องเพิ่มก่อนขึ้น production จริง
- **JWT เขียนเอง (HS256)** — ใช้ได้ในเดโมนี้ แต่ของจริงแนะนำให้ใช้ library ที่ผ่าน audit แล้ว เช่น `github.com/golang-jwt/jwt` แทนการเขียนเอง เพราะ JWT มี edge case ด้าน security เยอะกว่าที่เห็น (เช่น `alg: none` attack)

### Trade-off ของ JWT ที่ควรรู้ (หลังปรับมาใช้แล้ว)

- **Revoke ยาก** — access_token (JWT) ใช้ได้จนกว่าจะหมดอายุเอง (15 นาที) ต่อให้ revoke ที่ server แล้วก็ตาม เพราะไม่มีการ query กลับมาเช็ค ถ้าอยาก revoke ทันทีต้องเพิ่ม blacklist (เก็บ jti ที่ถูก revoke ไว้เช็ค ซึ่งทำให้กลับไปมี state อีกครั้ง)
- **ข้อมูลอาจเก่า (staleness)** — ถ้า user เปลี่ยนชื่อ/อีเมลหลัง token ออกไปแล้ว ข้อมูลใน `/api/userinfo` จะยังเป็นค่าตอนออก token จนกว่าจะ refresh ใหม่
- **ขนาดใหญ่กว่า** — JWT ยาวกว่า opaque token มาก (มี header+payload+signature) ถ้าส่งไปกับทุก request บ่อยๆ มีผลต่อ bandwidth เล็กน้อย
- ตรงข้ามกับข้อเสียคือ **เร็วกว่าและ scale ง่ายกว่า** เพราะ verify ได้เองไม่ต้องพึ่ง network call ไปหา database ทุกครั้ง — เหมาะกับระบบที่มี microservices หลายตัวต้อง verify token บ่อยๆ
