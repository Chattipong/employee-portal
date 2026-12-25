#!/usr/bin/env bash
# ให้ GitHub Actions (เฉพาะ branch main ของ repo นี้) deploy ขึ้น Azure ได้โดยไม่ต้องเก็บรหัส
# รันครั้งเดียว: สร้าง managed identity และให้สิทธิ์ Contributor เฉพาะ resource group ของโปรเจกต์
set -euo pipefail
RG=employee-portal; LOC=eastasia; NAME=id-github-deploy
REPO=Chattipong/employee-portal

az identity create -g $RG -n $NAME -l $LOC -o none
PRINCIPAL=$(az identity show -g $RG -n $NAME --query principalId -o tsv)
az role assignment create --assignee-object-id "$PRINCIPAL" --assignee-principal-type ServicePrincipal \
  --role Contributor --scope "$(az group show -n $RG --query id -o tsv)" -o none
az identity federated-credential create -g $RG --identity-name $NAME -n github-main \
  --issuer https://token.actions.githubusercontent.com \
  --subject "repo:Chattipong@46434126/employee-portal@1509793646:ref:refs/heads/main" --audiences api://AzureADTokenExchange -o none

echo
echo "เพิ่ม 3 ค่านี้ที่ https://github.com/$REPO/settings/variables/actions (แท็บ Variables)"
echo "AZURE_CLIENT_ID=$(az identity show -g $RG -n $NAME --query clientId -o tsv)"
echo "AZURE_TENANT_ID=$(az account show --query tenantId -o tsv)"
echo "AZURE_SUBSCRIPTION_ID=$(az account show --query id -o tsv)"
