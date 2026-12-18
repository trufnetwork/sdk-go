// Live-network check that GetHistory decodes a real bridge history.
//
// The unit tests under core/contractsapi decode a captured testnet reply of
// hoodi_tt_get_history. What they cannot prove is that a live node still sends
// a reply the SDK decodes. BridgeHistory.BlockHeight is a uint64, which the
// kwil-db scanner cannot write to, and GetHistory once failed on every wallet
// with any history because of it. That is the gap this file covers.
//
// Gated on an env var rather than the kwiltest build tag, because it wants a
// network carrying a bridge with real deposits rather than a fresh local node:
//
//	TN_LIVE_ENDPOINT=https://gateway.testnet.truf.network \
//	    go test ./tests/integration/ -run TestBridgeHistoryLive -v
//
// The wallet below holds a hoodi_tt deposit on testnet, so the test skips on
// any other network.
//
// The action is a view, so the signing key is generated for the run, needs no
// funds and controls nothing.

package integration

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	kwilcrypto "github.com/trufnetwork/kwil-db/core/crypto"
	"github.com/trufnetwork/kwil-db/core/crypto/auth"
	"github.com/trufnetwork/sdk-go/core/tnclient"
	"github.com/trufnetwork/sdk-go/core/types"
)

const (
	// historyLiveChainID is the testnet chain the wallet's deposit is on.
	historyLiveChainID = "testnet-v1"

	// historyLiveBridge and historyLiveWallet name a testnet wallet with one
	// hoodi_tt deposit, at Kwil block historyLiveDepositHeight.
	historyLiveBridge        = "hoodi_tt"
	historyLiveWallet        = "0xc11Ff6d3cC60823EcDCAB1089F1A4336053851EF"
	historyLiveDepositHeight = uint64(400283)
)

func TestBridgeHistoryLive(t *testing.T) {
	endpoint := os.Getenv("TN_LIVE_ENDPOINT")
	if endpoint == "" {
		t.Skip("live network not configured; set TN_LIVE_ENDPOINT to run")
	}

	ctx, cancel := context.WithTimeout(context.Background(), liveTestTimeout)
	defer cancel()

	key, _, err := kwilcrypto.GenerateSecp256k1Key(nil)
	require.NoError(t, err, "failed to generate a signing key")

	client, err := tnclient.NewClient(ctx, endpoint, tnclient.WithSigner(auth.GetUserSigner(key)))
	require.NoError(t, err, "failed to create client")

	if chainID := client.GetKwilClient().ChainID(); chainID != historyLiveChainID {
		t.Skipf("the history wallet's deposit is on %s; %s serves %s",
			historyLiveChainID, endpoint, chainID)
	}

	history, err := client.GetHistory(ctx, types.GetHistoryInput{
		BridgeIdentifier: historyLiveBridge,
		Wallet:           historyLiveWallet,
	})
	require.NoError(t, err, "GetHistory failed")
	require.NotEmpty(t, history, "the wallet's history is empty")

	var deposit *types.BridgeHistory
	for i, row := range history {
		assert.Contains(t, []string{"deposit", "withdrawal", "transfer"}, row.Type, "row %d", i)
		assert.NotZero(t, row.BlockHeight, "row %d", i)
		assert.NotZero(t, row.BlockTimestamp, "row %d", i)
		if row.Type == "deposit" && row.BlockHeight == historyLiveDepositHeight {
			deposit = &history[i]
		}
	}

	require.NotNil(t, deposit, "no deposit at block %d in the wallet's history", historyLiveDepositHeight)
	assert.Equal(t, "completed", deposit.Status)
	assert.NotEmpty(t, deposit.Amount)
	assert.NotEmpty(t, deposit.ExternalTxHash)
	assert.NotNil(t, deposit.ExternalBlockHeight)
}
