package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type AssetContract struct{ contractapi.Contract }

func (c *AssetContract) key(id string) string { return "account:" + id }

func (c *AssetContract) CreateAccount(ctx contractapi.TransactionContextInterface, id, dealerId, msisdn, mpin string, balance float64, status, remarks string) error {
	exists, err := c.AccountExists(ctx, id)
	if err != nil { return err }
	if exists { return fmt.Errorf("account %s already exists", id) }
	acc := &Account{ID:id, DealerID:dealerId, MSISDN:msisdn, MPIN:mpin, Balance:balance, Status:status, TransAmount:0, TransType:"", Remarks:remarks, UpdatedAt:NewTimestamp()}
	b, _ := json.Marshal(acc)
	return ctx.GetStub().PutState(c.key(id), b)
}

func (c *AssetContract) ReadAccount(ctx contractapi.TransactionContextInterface, id string) (*Account, error) {
	b, err := ctx.GetStub().GetState(c.key(id))
	if err != nil { return nil, err }
	if b == nil { return nil, fmt.Errorf("account %s does not exist", id) }
	var acc Account
	if err := json.Unmarshal(b, &acc); err != nil { return nil, err }
	return &acc, nil
}

func (c *AssetContract) UpdateAccount(ctx contractapi.TransactionContextInterface, id, dealerId, msisdn, mpin, status, remarks string, balance, transAmount float64, transType string) error {
	acc, err := c.ReadAccount(ctx, id)
	if err != nil { return err }
	acc.DealerID, acc.MSISDN, acc.MPIN, acc.Status = dealerId, msisdn, mpin, status
	acc.Balance, acc.TransAmount, acc.TransType, acc.Remarks = balance, transAmount, transType, remarks
	acc.UpdatedAt = NewTimestamp()
	b, _ := json.Marshal(acc)
	return ctx.GetStub().PutState(c.key(id), b)
}

func (c *AssetContract) UpdateBalance(ctx contractapi.TransactionContextInterface, id string, delta float64, remarks, transType string) (*Account, error) {
	acc, err := c.ReadAccount(ctx, id)
	if err != nil { return nil, err }
	acc.Balance += delta
	acc.TransAmount, acc.TransType, acc.Remarks = delta, transType, remarks
	acc.UpdatedAt = NewTimestamp()
	b, _ := json.Marshal(acc)
	if err := ctx.GetStub().PutState(c.key(id), b); err != nil { return nil, err }
	return acc, nil
}

func (c *AssetContract) GetAllAccounts(ctx contractapi.TransactionContextInterface) ([]*Account, error) {
	iter, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil { return nil, err }
	defer iter.Close()
	var out []*Account
	for iter.HasNext() {
		kv, err := iter.Next(); if err != nil { return nil, err }
		if !strings.HasPrefix(kv.Key, "account:") { continue }
		var a Account
		if err := json.Unmarshal(kv.Value, &a); err == nil { out = append(out, &a) }
	}
	return out, nil
}

func (c *AssetContract) AccountExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	b, err := ctx.GetStub().GetState(c.key(id))
	if err != nil { return false, err }
	return b != nil, nil
}

func (c *AssetContract) GetAccountHistory(ctx contractapi.TransactionContextInterface, id string) ([]map[string]interface{}, error) {
	iter, err := ctx.GetStub().GetHistoryForKey(c.key(id))
	if err != nil { return nil, err }
	defer iter.Close()
	var history []map[string]interface{}
	for iter.HasNext() {
		rec, err := iter.Next(); if err != nil { return nil, err }
		var val map[string]interface{}
		if rec.Value != nil { _ = json.Unmarshal(rec.Value, &val) }
		history = append(history, map[string]interface{}{"txId": rec.TxId, "value": val, "timestamp": rec.Timestamp, "isDelete": rec.IsDelete})
	}
	return history, nil
}
