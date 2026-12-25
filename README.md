# Employee Portal

ระบบสำหรับพนักงานดูและแก้ไขโปรไฟล์ของตัวเอง ดูประวัติการแก้ไข และให้ admin จัดการ Skills, Departments และ Positions

## โครงสร้าง

| ส่วน | พอร์ต | หน้าที่ |
|---|---|---|
| `frontend` | 5173 | React + Vite + Tailwind |
| `services/user-service` | 8081 | Login, token, โปรไฟล์, รูปภาพ (`user_db`) |
| `services/catalog-service` | 8083 | Skills, Departments, Positions (`catalog_db`) |
| `services/history-service` | 8084 | ประวัติการแก้ไขโปรไฟล์ (`history_db`) |
| PostgreSQL | 5432 | ฐานข้อมูลแยกตาม service |
| Kafka | 9092 | ส่ง event จาก user-service ไป history-service |

## สิ่งที่ต้องมี

- Docker และ Docker Compose
- Node.js 18 ขึ้นไป (สำหรับ frontend)
- Go 1.26 (เฉพาะเมื่อจะรันเทสต์หรือแก้ backend นอก Docker)

## เริ่มใช้งาน

รันคำสั่งจากโฟลเดอร์หลักของโปรเจกต์

### 1. ตั้งค่า environment

```bash
cp .env.example .env
```

ค่าที่ต้องกรอกใน `.env`:

| ตัวแปร | คำอธิบาย |
|---|---|
| `POSTGRES_USER` | ชื่อผู้ใช้ฐานข้อมูล |
| `POSTGRES_PASSWORD` | รหัสผ่านฐานข้อมูล (เลี่ยง `@ : / ?` เพราะค่านี้ถูกใส่ใน URL) |
| `JWT_SECRET` | อย่างน้อย 16 ตัวอักษร |
| `SEED_USER_PASSWORD` | รหัสผ่านของผู้ใช้ตัวอย่าง |

ตัวแปรอื่นเว้นว่างได้ ระบบจะใช้ค่าเริ่มต้น เช่น access token อายุ 15 นาที refresh token 7 วัน และเก็บประวัติ 7 วัน

### 2. รัน backend

```bash
docker compose up -d --build
```

คำสั่งนี้สร้างฐานข้อมูล รัน migrations สร้าง Kafka topic และเปิดทั้ง 3 service

### 3. ใส่ข้อมูลตัวอย่าง

```bash
docker compose --profile seed up seed
```

| อีเมล | สิทธิ์ |
|---|---|
| `somchai@example.com` | employee |
| `suda@example.com` | admin |

รหัสผ่านคือค่า `SEED_USER_PASSWORD` ใน `.env`

### 4. รัน frontend

```bash
cd frontend
```

```bash
cp .env.example .env
```

```bash
npm install
```

```bash
npm run dev
```

เปิด http://localhost:5173 ค่าใน `frontend/.env` เว้นว่างได้ ระบบจะเรียก backend ที่พอร์ตเริ่มต้นบน localhost

## วิธีใช้งาน

| หน้า | URL | ทำอะไรได้ |
|---|---|---|
| Login | `/login` | เข้าสู่ระบบด้วยอีเมลและรหัสผ่าน |
| Profile | `/profile` | ดูข้อมูลของตัวเอง |
| Edit profile | `/profile/edit` | เปลี่ยนรูป (JPG, PNG, WebP ไม่เกิน 5 MB), เบอร์โทร, ที่อยู่, Skills และอีเมล (ต้องยืนยันรหัสผ่าน) |
| History | `/history` | ดูประวัติการแก้ไขโปรไฟล์ |
| Manage catalog | `/admin/catalog` | เฉพาะ admin: เพิ่ม แก้ไข ปิดใช้งาน และลบ Skills, Departments, Positions |

ประวัติถูกส่งผ่าน Kafka จึงอาจแสดงช้ากว่าการบันทึกเล็กน้อย

## ความปลอดภัย

- **จำกัดการเดารหัส:** login และเปลี่ยนอีเมล ทำติดกันได้ 5 ครั้ง แล้วได้เพิ่ม 1 ครั้งทุก 6 วินาที ต่อ IP (เกินได้ 429) นับใน memory ของ `user-service` จึงรีเซ็ตเมื่อ restart และนับแยกกันถ้ารันหลายตัว เมื่อรันผ่าน Docker Desktop ทุกเครื่องอาจถูกเห็นเป็น IP เดียวกันและใช้โควตาร่วมกัน
- **Log การ login:** ดูด้วย `docker compose logs user-service` (อีเมลถูกปิดบางส่วน ไม่เก็บรหัสผ่าน)
- **เปลี่ยนอีเมล:** session อื่นของผู้ใช้ถูกยกเลิก เครื่องที่เปลี่ยนยังใช้ต่อได้ access token ที่ออกไปแล้วใช้ได้จนหมดอายุ (15 นาที)
- **Security headers:** ทุก service ส่ง `nosniff`, `X-Frame-Options`, CSP และ `Referrer-Policy`
- **พอร์ต:** PostgreSQL และ Kafka เปิดเฉพาะ `127.0.0.1`
- **ก่อนขึ้น production:** ต้องใช้ HTTPS (พร้อม HSTS), เปิด authentication ของ Kafka และแยกผู้ใช้ฐานข้อมูลตาม service

## ขึ้น Azure

ดู [คู่มือ deploy](infrastructure/azure/README.md)

## คำสั่งที่ใช้บ่อย

ดูสถานะ:

```bash
docker compose ps
```

ดู log:

```bash
docker compose logs -f user-service
```

หยุดระบบ (ข้อมูลยังอยู่):

```bash
docker compose down
```

ล้างข้อมูลทั้งหมด รวมฐานข้อมูลและรูปที่อัปโหลด (**กู้คืนไม่ได้**):

```bash
docker compose down -v
```

หลังล้างแล้วให้ทำขั้นตอนที่ 2 และ 3 ใหม่

## ทดสอบ

Frontend (รันใน `frontend/`):

```bash
npm test
```

```bash
npm run typecheck
```

Backend (รันในโฟลเดอร์ของแต่ละ service):

```bash
go test ./...
```

## แก้ปัญหาเบื้องต้น

- **Service ไม่ยอมเปิด:** ดู `docker compose logs <ชื่อ service>` และตรวจว่า `JWT_SECRET` ยาวพอ
- **พอร์ตชนกับโปรแกรมอื่น:** เปลี่ยน `POSTGRES_PORT`, `USER_PORT` และพอร์ตอื่นใน `.env` ถ้าเปลี่ยนพอร์ตของ service ให้แก้ URL ใน `frontend/.env` ด้วย (ถ้าเปลี่ยน `USER_PORT` ให้ตั้ง `USER_PUBLIC_URL` ด้วย เพื่อให้รูปแสดงได้)
- **Browser ติด CORS:** `ALLOWED_ORIGINS` ต้องตรงกับ URL ของ frontend
- **เปลี่ยน `POSTGRES_PASSWORD` แล้วเชื่อมต่อไม่ได้:** รหัสถูกตั้งตอนสร้าง volume ครั้งแรก

## เอกสารเพิ่มเติม

ดูในโฟลเดอร์ [`docs/`](docs/)
