#!/usr/bin/env bash
set -euo pipefail

CC_NAME=account_cc
CC_PATH="/mnt/data/fabric-asset-mgmt-go/chaincode"
CC_LANG=golang
CC_VERSION=1.0
CHANNEL=mychannel
TEST_NETWORK=~/fabric-samples/test-network

pushd "$TEST_NETWORK" >/dev/null

./network.sh deployCC -c $CHANNEL -ccn $CC_NAME -ccp "$CC_PATH" -ccl $CC_LANG -ccv $CC_VERSION -ccs 1 -cci ""

popd >/dev/null
echo "Deployed chaincode $CC_NAME on channel $CHANNEL"
