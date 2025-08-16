package main

import (
    "log"

    "github.com/gin-gonic/gin"
    "github.com/hyperledger/fabric-gateway/pkg/client"
    "github.com/hyperledger/fabric-contract-api-go/contractapi"
    "github.com/joho/godotenv"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials"
)

func main() {
    cc, err := contractapi.NewChaincode(new(AssetContract))
    if err != nil {
        log.Panicf("new chaincode: %v", err)
    }
    if err := cc.Start(); err != nil {
        log.Panicf("start: %v", err)
    }
}