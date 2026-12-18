package types

import (
	"context"
	"github.com/trufnetwork/kwil-db/core/gatewayclient"
	"time"

	"github.com/trufnetwork/kwil-db/core/types"
	"github.com/trufnetwork/sdk-go/core/util"
)

type Client interface {
	// WaitForTx waits until the transaction is included in a block on TN.
	// A nil error means the transaction was included, not that it
	// succeeded: a transaction that fails when it runs also returns a nil
	// error. Check Result.Code against kwil-db's types.CodeOk; Result.Log
	// holds the failure message.
	WaitForTx(ctx context.Context, txHash types.Hash, interval time.Duration) (*types.TxQueryResponse, error)
	// GetKwilClient returns the kwil client used by the client
	GetKwilClient() *gatewayclient.GatewayClient
	// DeployStream deploys a new stream
	DeployStream(ctx context.Context, streamId util.StreamId, streamType StreamType) (types.Hash, error)
	// DestroyStream destroys a stream
	DestroyStream(ctx context.Context, streamId util.StreamId) (types.Hash, error)
	// LoadActions loads a already deployed stream, permitting its API usage
	LoadActions() (IAction, error)
	// LoadPrimitiveActions loads a already deployed primitive stream, permitting its API usage
	LoadPrimitiveActions() (IPrimitiveAction, error)
	// LoadComposedActions loads a already deployed composed stream, permitting its API usage
	LoadComposedActions() (IComposedAction, error)
	// LoadRoleManagementActions loads the role management contract API, permitting its API usage
	LoadRoleManagementActions() (IRoleManagement, error)
	// LoadAttestationActions loads the attestation contract API, permitting its API usage
	LoadAttestationActions() (IAttestationAction, error)
	/*
	 * utils for the client
	 */
	// Create a new stream locator
	OwnStreamLocator(streamId util.StreamId) StreamLocator
	// Address of the signer used by the client
	Address() util.EthereumAddress
	// ListStreams returns list streams from the Truf network
	ListStreams(ctx context.Context, input ListStreamsInput) ([]ListStreamsOutput, error)
	// DeployComposedStreamWithTaxonomy deploys a composed stream with a taxonomy
	DeployComposedStreamWithTaxonomy(ctx context.Context, streamId util.StreamId, taxonomy Taxonomy) error
	// BatchDeployStreams deploys multiple streams (primitive and composed).
	// Returns the transaction hash of the batch operation.
	BatchDeployStreams(ctx context.Context, streamDefs []StreamDefinition) (types.Hash, error)
	// BatchStreamExists checks for the existence of multiple streams.
	BatchStreamExists(ctx context.Context, streams []StreamLocator) ([]StreamExistsResult, error)
	// BatchFilterStreamsByExistence filters a list of streams based on their existence in the database.
	// Use this instead of BatchStreamExists if you want less data returned.
	BatchFilterStreamsByExistence(ctx context.Context, streams []StreamLocator, returnExisting bool) ([]StreamLocator, error)
	// GetHistory retrieves the transaction history for a wallet on a specific bridge
	GetHistory(ctx context.Context, input GetHistoryInput) ([]BridgeHistory, error)
	// GetWalletBalance retrieves the wallet balance for a specific bridge instance
	GetWalletBalance(ctx context.Context, bridgeIdentifier string, walletAddress string) (string, error)
	// Withdraw performs a withdrawal operation by bridging tokens from TN to a destination chain
	Withdraw(ctx context.Context, bridgeIdentifier string, amount string, recipient string) (string, error)
	// Transfer sends tokens from the caller to another in-network wallet via the
	// bridge's public transfer action. Costs a 1-token fee in the same token as the bridge.
	Transfer(ctx context.Context, bridgeIdentifier string, recipient string, amount string) (string, error)
	// GetWithdrawalProof retrieves the proofs and signatures needed to claim a withdrawal on EVM.
	GetWithdrawalProof(ctx context.Context, input GetWithdrawalProofInput) ([]WithdrawalProof, error)
}
