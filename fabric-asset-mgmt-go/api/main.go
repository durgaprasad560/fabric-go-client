package main

import (
    "crypto/ecdsa"
    "crypto/x509"
    "encoding/pem"
    "fmt"
    "io/ioutil"
    "log"
    "os"

    "github.com/hyperledger/fabric-gateway/pkg/client"
    "github.com/hyperledger/fabric-gateway/pkg/identity"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials"
)

func main() {
    // Paths
    tlsCertPath := "/home/prasad/fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
    certPath := "/home/prasad/fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp/signcerts/cert.pem"
    keyPath := "/home/prasad/fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/users/User1@org1.example.com/msp/keystore/2596ba76a3a544ffa39b0230d4aa2e2dd1375b5dc9eeaf773eb7a5a007ea93cd_sk"

    peerEndpoint := "host.docker.internal:7051"
    channelName := "mychannel"
    chaincodeName := "basic"

    // Load client TLS certificate
    creds, err := credentials.NewClientTLSFromFile(tlsCertPath, "")
    if err != nil {
        log.Fatalf("Failed to create TLS credentials: %v", err)
    }

    // Load user certificate
    certPem, err := ioutil.ReadFile(certPath)
    if err != nil {
        log.Fatalf("Failed to read certificate: %v", err)
    }
    cert, err := identity.CertificateFromPEM(certPem)
    if err != nil {
        log.Fatalf("Failed to parse certificate: %v", err)
    }

    id, err := identity.NewX509Identity("Org1MSP", cert)
    if err != nil {
        log.Fatalf("Failed to create identity: %v", err)
    }

    // Load private key
    keyPem, err := ioutil.ReadFile(keyPath)
    if err != nil {
        log.Fatalf("Failed to read private key: %v", err)
    }
    block, _ := pem.Decode(keyPem)
    if block == nil {
        log.Fatalf("Failed to decode PEM block containing private key")
    }

    parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
    if err != nil {
        log.Fatalf("Failed to parse private key: %v", err)
    }
    ecdsaKey, ok := parsedKey.(*ecdsa.PrivateKey)
    if !ok {
        log.Fatalf("Private key is not ECDSA")
    }

    signer, err := identity.NewPrivateKeySign(ecdsaKey)
    if err != nil {
        log.Fatalf("Failed to create signer: %v", err)
    }

    // Create gRPC connection with TLS
    grpcConn, err := grpc.Dial(peerEndpoint, grpc.WithTransportCredentials(creds))
    if err != nil {
        log.Fatalf("Failed to create gRPC connection: %v", err)
    }
    defer grpcConn.Close()

    // Connect to Fabric Gateway
    gw, err := client.Connect(
        id,
        client.WithSign(signer),
        client.WithClientConnection(grpcConn),
    )
    if err != nil {
        log.Fatalf("Failed to connect to gateway: %v", err)
    }
    defer gw.Close()

    fmt.Println("Connected to Fabric Gateway!")

    network := gw.GetNetwork(channelName)
    contract := network.GetContract(chaincodeName)

    // Read asset details from user input
    if len(os.Args) < 9 {
        fmt.Println("Usage: go run main.go DEALERID MSISDN MPIN BALANCE STATUS TRANSAMOUNT TRANSTYPE REMARKS")
        os.Exit(1)
    }

    dealerID := os.Args[1]
    msisdn := os.Args[2]
    mpin := os.Args[3]
    balance := os.Args[4]
    status := os.Args[5]
    transAmount := os.Args[6]
    transType := os.Args[7]
    remarks := os.Args[8]

    // Create asset dynamically
    fmt.Println("Submitting CreateAsset transaction...")
    _, err = contract.SubmitTransaction(
        "CreateAsset",
        dealerID, msisdn, mpin, balance, status, transAmount, transType, remarks,
    )
    if err != nil {
        log.Fatalf("Failed to submit CreateAsset transaction: %v", err)
    }
    fmt.Println("Asset created successfully!")

    // Query the asset to confirm
    fmt.Println("Evaluating ReadAsset transaction...")
    result, err := contract.EvaluateTransaction("ReadAsset", dealerID)
    if err != nil {
        log.Fatalf("Failed to evaluate ReadAsset transaction: %v", err)
    }
    fmt.Printf("Asset details: %s\n", string(result))
}
