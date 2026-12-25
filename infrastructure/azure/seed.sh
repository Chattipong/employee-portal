#!/usr/bin/env bash
# ใส่ข้อมูลตัวอย่าง (catalog และผู้ใช้ demo) ลง database บน Azure ต้องเปิด Docker ก่อน
set -euo pipefail
cd "$(dirname "$0")/../.."
source "$HOME/.employee-portal-azure.env"   # SUFFIX, PGPASS
RG=employee-portal; PG=pg-$SUFFIX

read -rsp 'ตั้งรหัสสำหรับผู้ใช้ demo: ' DEMOPASS; echo
[ -n "$DEMOPASS" ] || { echo "รหัสว่าง"; exit 1; }
MYIP=$(curl -fsS https://api.ipify.org)

# เปิด firewall ให้เครื่องนี้ชั่วคราว แล้วลบออกเสมอเมื่อจบ
az postgres flexible-server firewall-rule create -g $RG -n $PG --rule-name seed \
  --start-ip-address "$MYIP" --end-ip-address "$MYIP" -o none
trap 'az postgres flexible-server firewall-rule delete -g $RG -n $PG --rule-name seed --yes -o none' EXIT

# seed ผู้ใช้ต้องใช้ pgcrypto ซึ่ง Azure ปิดไว้จนกว่าจะอนุญาต
az postgres flexible-server parameter set -g $RG -s $PG --name azure.extensions --value pgcrypto -o none

export PGPASSWORD="$PGPASS"
run() { docker run --rm -v "$PWD/infrastructure/postgres/seed:/seed:ro" -e PGPASSWORD postgres:16-alpine \
  psql "host=$PG.postgres.database.azure.com user=portal sslmode=require dbname=$1" -v ON_ERROR_STOP=1 "${@:2}"; }
run catalog_db -f /seed/catalog.sql
run user_db -v seed_password="$DEMOPASS" -f /seed/user.sql
echo "เสร็จแล้ว"
