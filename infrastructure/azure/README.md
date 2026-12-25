# Deploy ขึ้น Azure

> คำสั่งในหน้านี้ยังไม่เคยรันกับ Azure จริง ตรวจ flag กับ `az <คำสั่ง> --help` และเช็คราคาก่อนสร้าง resource
> ทุก resource มีค่าใช้จ่าย เลิกใช้แล้วให้ลบทั้งกลุ่มด้วย `az group delete -n $RG`

## ภาพรวม

| ในเครื่อง | บน Azure |
|---|---|
| 3 service | Container Apps (image อยู่ใน Container Registry) |
| PostgreSQL | Database for PostgreSQL Flexible Server |
| Kafka | Event Hubs (tier Standard, ต่อด้วย Kafka protocol) |
| volume รูป | Blob Storage (container เป็น private, user-service อ่านมาส่งให้) |
| migrations | Container Apps Job |
| frontend | Static Web Apps |

ต้องมี Azure CLI (`az login` แล้ว), extension `containerapp` และ Node.js
รันคำสั่งจากโฟลเดอร์หลักของโปรเจกต์ ใน shell เดียวกันตลอด

## 1. ตัวแปร

บางบัญชี (เช่น Azure for Students) จำกัด region ดูได้ด้วย `az policy assignment list` แล้วตั้ง `LOC` ให้อยู่ในรายการ

ชื่อที่ต้องไม่ซ้ำกับคนอื่นให้เปลี่ยน `SUFFIX`

```bash
SUFFIX=ep$RANDOM; RG=employee-portal; LOC=eastasia
ACR=acr$SUFFIX; PG=pg-$SUFFIX; EH=evhns-employee-portal; ST=employeeportalfile; ENV=cae-$SUFFIX
PGUSER=portal; PGPASS=$(openssl rand -hex 24); JWT=$(openssl rand -hex 32)
az group create -n $RG -l $LOC
```

## 2. Database, Event Hubs, Blob

```bash
az postgres flexible-server create -g $RG -n $PG -l $LOC --version 16 \
  --tier Burstable --sku-name Standard_B1ms --storage-size 32 \
  --admin-user $PGUSER --admin-password "$PGPASS" --public-access 0.0.0.0
for db in user_db catalog_db history_db; do
  az postgres flexible-server db create -g $RG -s $PG -d $db
done

az eventhubs namespace create -g $RG -n $EH -l $LOC --sku Standard
az eventhubs eventhub create -g $RG --namespace-name $EH -n employee.profile.updated --partition-count 3
EHCONN=$(az eventhubs namespace authorization-rule keys list -g $RG --namespace-name $EH \
  --name RootManageSharedAccessKey --query primaryConnectionString -o tsv)

az storage account create -g $RG -n $ST -l $LOC --sku Standard_LRS --allow-blob-public-access false
STCONN=$(az storage account show-connection-string -g $RG -n $ST --query connectionString -o tsv)
az storage container create -n uploads --connection-string "$STCONN"
```

`--public-access 0.0.0.0` อนุญาตให้บริการใน Azure ต่อ database ได้ เหมาะกับ demo ส่วน production ควรใช้ private network

## 3. Build image

Build บน Azure จึงไม่ต้องกังวลว่าเครื่องเป็น arm64

```bash
az acr create -g $RG -n $ACR --sku Basic
for s in user catalog history; do
  az acr build -r $ACR -t $s-service:1 services/$s-service
  az acr build -r $ACR -t $s-migrate:1 -f services/$s-service/migrate.Dockerfile services/$s-service
done
```

ถ้าได้ error `TasksOperationsNotAllowed` (พบในบัญชี Student) ให้ build ในเครื่องแล้ว push แทน:

```bash
az acr login -n $ACR
for s in user catalog history; do
  docker buildx build --platform linux/amd64 -t $ACR.azurecr.io/$s-service:1 --push services/$s-service
  docker buildx build --platform linux/amd64 -t $ACR.azurecr.io/$s-migrate:1 -f services/$s-service/migrate.Dockerfile --push services/$s-service
done
```

## 4. Environment และ migrations

```bash
# บาง region (เช่น eastasia) สร้างได้เป็นแบบ express ซึ่งไม่รองรับ job จึงต้องระบุ environmentMode เอง
WS=log-$SUFFIX
az monitor log-analytics workspace create -g $RG -n $WS -l $LOC -o none
CID=$(az monitor log-analytics workspace show -g $RG -n $WS --query customerId -o tsv)
KEY=$(az monitor log-analytics workspace get-shared-keys -g $RG -n $WS --query primarySharedKey -o tsv)
SUB=$(az account show --query id -o tsv)
az rest --method put \
  --url "https://management.azure.com/subscriptions/$SUB/resourceGroups/$RG/providers/Microsoft.App/managedEnvironments/$ENV?api-version=2026-03-02-preview" \
  --body '{"location":"'$LOC'","properties":{"environmentMode":"WorkloadProfiles","workloadProfiles":[{"name":"Consumption","workloadProfileType":"Consumption"}],"appLogsConfiguration":{"destination":"log-analytics","logAnalyticsConfiguration":{"customerId":"'$CID'","sharedKey":"'$KEY'"}}}}'
# รอจนได้ Succeeded
az containerapp env show -g $RG -n $ENV --query properties.provisioningState -o tsv
DOMAIN=$(az containerapp env show -g $RG -n $ENV --query properties.defaultDomain -o tsv)
db() { echo "postgres://$PGUSER:$PGPASS@$PG.postgres.database.azure.com:5432/$1?sslmode=require"; }

for s in user catalog history; do
  az containerapp job create -g $RG -n $s-migrate --environment $ENV \
    --trigger-type Manual --replica-timeout 300 \
    --image $ACR.azurecr.io/$s-migrate:1 --registry-server $ACR.azurecr.io --registry-identity system \
    --secrets db="$(db ${s}_db)" --env-vars DATABASE_URL=secretref:db
  az containerapp job start -g $RG -n $s-migrate
done
```

ถ้าสร้าง job แล้วขึ้น `unable to pull image using Managed identity` ให้รันคำสั่งสร้าง job นั้นซ้ำ

รอให้ job สำเร็จก่อนไปต่อ: `az containerapp job execution list -g $RG -n user-migrate -o table`

## 5. Services

`user-service` และ `history-service` ต้องมีอย่างน้อย 1 ตัวเสมอ เพราะทำงานเบื้องหลัง (ส่ง outbox และรับ event)
ตั้ง `user-service` ไม่เกิน 1 ตัว เพราะ rate limit นับใน memory และหลายตัวอาจส่ง event สลับลำดับ

กำหนด URL ของ frontend หลังสร้าง Static Web App:

```bash
az staticwebapp create -g $RG -n web-$SUFFIX -l eastasia --sku Free
WEB=https://$(az staticwebapp show -g $RG -n web-$SUFFIX --query defaultHostname -o tsv)
USER_URL=https://user-service.$DOMAIN
CATALOG_URL=https://catalog-service.$DOMAIN
HISTORY_URL=https://history-service.$DOMAIN
common() { echo "-g $RG --environment $ENV --ingress external --min-replicas 1 --max-replicas 1 --registry-server $ACR.azurecr.io --registry-identity system"; }
```

```bash
az containerapp create -n catalog-service $(common) --target-port 8083 \
  --image $ACR.azurecr.io/catalog-service:1 \
  --secrets db="$(db catalog_db)" jwt="$JWT" \
  --env-vars PORT=8083 DATABASE_URL=secretref:db JWT_SECRET=secretref:jwt ALLOWED_ORIGINS=$WEB

az containerapp create -n user-service $(common) --target-port 8081 \
  --image $ACR.azurecr.io/user-service:1 \
  --secrets db="$(db user_db)" jwt="$JWT" kafka="$EHCONN" blob="$STCONN" \
  --env-vars PORT=8081 DATABASE_URL=secretref:db JWT_SECRET=secretref:jwt ALLOWED_ORIGINS=$WEB \
    CATALOG_URL=$CATALOG_URL PUBLIC_BASE_URL=$USER_URL TRUSTED_PROXY_HOPS=1 \
    KAFKA_BROKERS=$EH.servicebus.windows.net:9093 KAFKA_TOPIC=employee.profile.updated \
    KAFKA_TLS=true 'KAFKA_SASL_USERNAME=$ConnectionString' KAFKA_SASL_PASSWORD=secretref:kafka \
    AZURE_STORAGE_CONNECTION_STRING=secretref:blob AZURE_STORAGE_CONTAINER=uploads

az containerapp create -n history-service $(common) --target-port 8084 \
  --image $ACR.azurecr.io/history-service:1 \
  --secrets db="$(db history_db)" jwt="$JWT" kafka="$EHCONN" \
  --env-vars PORT=8084 DATABASE_URL=secretref:db JWT_SECRET=secretref:jwt ALLOWED_ORIGINS=$WEB \
    KAFKA_BROKERS=$EH.servicebus.windows.net:9093 KAFKA_TOPIC=employee.profile.updated KAFKA_GROUP_ID=history-service \
    KAFKA_TLS=true 'KAFKA_SASL_USERNAME=$ConnectionString' KAFKA_SASL_PASSWORD=secretref:kafka
```

ความลับเก็บเป็น secret ของ Container Apps ถ้าต้องการ Key Vault ให้เปลี่ยน `--secrets` เป็น reference ไปยัง Key Vault ภายหลัง

## 6. Frontend

ค่า `VITE_*` ถูกฝังตอน build

```bash
(cd frontend && npm ci && VITE_USER_API_URL=$USER_URL VITE_CATALOG_API_URL=$CATALOG_URL VITE_HISTORY_API_URL=$HISTORY_URL npm run build)
TOKEN=$(az staticwebapp secrets list -g $RG -n web-$SUFFIX --query properties.apiKey -o tsv)
npx @azure/static-web-apps-cli deploy frontend/dist --deployment-token "$TOKEN" --env production
echo $WEB
```

## 7. ข้อมูลตัวอย่าง (ถ้าต้องการ)

รัน `bash infrastructure/azure/seed.sh` ได้เลย (อนุญาต extension `pgcrypto` ให้ด้วย) หรือทำเองตามด้านล่าง

ผู้ใช้ตัวอย่างมีไว้ demo เท่านั้น ตั้งรหัสใหม่ ไม่ใช้รหัสเดียวกับในเครื่อง

```bash
MYIP=<IP ของเครื่องคุณ>
az postgres flexible-server firewall-rule create -g $RG -n $PG --rule-name seed --start-ip-address $MYIP --end-ip-address $MYIP
printf 'demo password: '; read -rs DEMOPASS; echo
run() { docker run --rm -v "$PWD/infrastructure/postgres/seed:/seed:ro" -e PGPASSWORD="$PGPASS" postgres:16-alpine \
  psql "host=$PG.postgres.database.azure.com user=$PGUSER sslmode=require dbname=$1" -v ON_ERROR_STOP=1 "${@:2}"; }
run catalog_db -f /seed/catalog.sql
run user_db -v seed_password="$DEMOPASS" -f /seed/user.sql
az postgres flexible-server firewall-rule delete -g $RG -n $PG --rule-name seed --yes
```

## 8. ตรวจหลัง deploy

- `curl $USER_URL/healthz` ได้ `{"status":"ok"}`
- login, อัปโหลดรูป แล้วรูปยังอยู่หลัง restart user-service
- แก้โปรไฟล์แล้วรายการขึ้นในหน้า Change History (ยืนยันว่า Event Hubs ทำงาน)
- ดู log: `az containerapp logs show -g $RG -n history-service --follow`
