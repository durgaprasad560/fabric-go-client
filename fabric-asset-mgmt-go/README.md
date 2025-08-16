# Fabric Asset Management (Go) — Hyperledger Fabric Assignment

Golang implementation for managing account assets on Hyperledger Fabric.

## Structure
- `chaincode/` — Smart contract (Go) for accounts: CRUD, balance updates, listing, and history.
- `api/` — REST API (Gin + Fabric Gateway gRPC) to interact with chaincode.
- `scripts/` — Helpers to deploy chaincode to the `fabric-samples` test-network.
- `postman/` — Postman collection for quick calls.
- `LICENSE` — Apache-2.0.

## Quick Start

### 1) Start the Fabric test network
```bash
cd ~/fabric-samples/test-network
./network.sh down
./network.sh up createChannel -c mychannel -ca
```

### 2) Deploy the chaincode
```bash
cd scripts
bash deploy_chaincode.sh
```

### 3) Run the REST API
```bash
cd api
cp .env.example .env
go mod tidy
go run main.go
```

### 4) Sample API calls
Create:
```bash
curl -X POST http://localhost:8080/api/accounts -H "Content-Type: application/json" -d '{"id":"ACC1001","dealerId":"D001","msisdn":"9876543210","mpin":"4321","balance":1000,"status":"ACTIVE","transAmount":0,"transType":"","remarks":"initial"}'
```
Read:
```bash
curl http://localhost:8080/api/accounts/ACC1001
```
Update balance:
```bash
curl -X PUT http://localhost:8080/api/accounts/ACC1001/balance -H "Content-Type: application/json" -d '{"delta":250,"remarks":"topup","transType":"CREDIT"}'
```
History:
```bash
curl http://localhost:8080/api/accounts/ACC1001/history
```

**Chaincode:** `account_cc` on channel `mychannel`.
