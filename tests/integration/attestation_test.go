package integration

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	kwilcrypto "github.com/trufnetwork/kwil-db/core/crypto"
	"github.com/trufnetwork/kwil-db/core/crypto/auth"
	kwiltypes "github.com/trufnetwork/kwil-db/core/types"
	"github.com/trufnetwork/sdk-go/core/tnclient"
	"github.com/trufnetwork/sdk-go/core/types"
)

// TestListAttestations lists attestations on a local node. A fresh node holds
// no attestations and request_attestation cannot run here (see the note on
// TestAttestationE2E), so the test writes two rows straight into the
// attestations table as the database owner, then lists them with each filter.
func TestListAttestations(t *testing.T) {
	ctx := context.Background()

	fixture := NewServerFixture(t)
	err := fixture.Setup()
	t.Cleanup(func() {
		fixture.Teardown()
	})
	require.NoError(t, err, "Failed to setup server fixture")

	owner, err := tnclient.NewClient(ctx, TestKwilProvider,
		tnclient.WithSigner(auth.GetUserSigner(fixture.DBOwnerPrivateKey)))
	require.NoError(t, err, "failed to create database owner client")

	// Every BYTEA value differs from all the others, so a filter sent in the
	// wrong argument slot matches nothing.
	signedHeight := int64(12)
	first := types.AttestationMetadata{
		RequestTxID:     strings.Repeat("a1", 32),
		AttestationHash: bytes.Repeat([]byte{0x11}, 32),
		Requester:       bytes.Repeat([]byte{0x21}, 20),
		DataProvider:    "0x4710a8d8f0d845da110086812a32de6d90d7ff5c",
		StreamID:        "stai0000000000000000000000000000",
		CreatedHeight:   10,
		SignedHeight:    &signedHeight,
	}
	firstCanonical := bytes.Repeat([]byte{0x31}, 16)

	// data_provider, stream_id and signed_height stay NULL in the second row
	second := types.AttestationMetadata{
		RequestTxID:     strings.Repeat("b2", 32),
		AttestationHash: bytes.Repeat([]byte{0x12}, 32),
		Requester:       bytes.Repeat([]byte{0x22}, 20),
		CreatedHeight:   20,
	}
	secondCanonical := bytes.Repeat([]byte{0x32}, 16)

	execSQL := func(stmt string, params map[string]any) {
		t.Helper()
		txHash, err := owner.GetKwilClient().ExecuteSQL(ctx, stmt, params)
		require.NoError(t, err, "failed to send SQL")
		waitTxToBeMinedWithSuccess(t, ctx, owner, txHash)
	}

	execSQL(`INSERT INTO attestations (request_tx_id, attestation_hash, requester, data_provider,
		stream_id, result_canonical, encrypt_sig, created_height, signed_height)
		VALUES ($tx, $hash, $requester, $provider, $stream, $canonical, false, $created, $signed)`,
		map[string]any{
			"tx":        first.RequestTxID,
			"hash":      first.AttestationHash,
			"requester": first.Requester,
			"provider":  first.DataProvider,
			"stream":    first.StreamID,
			"canonical": firstCanonical,
			"created":   first.CreatedHeight,
			"signed":    *first.SignedHeight,
		})
	execSQL(`INSERT INTO attestations (request_tx_id, attestation_hash, requester, data_provider,
		stream_id, result_canonical, encrypt_sig, created_height, signed_height)
		VALUES ($tx, $hash, $requester, NULL, NULL, $canonical, false, $created, NULL)`,
		map[string]any{
			"tx":        second.RequestTxID,
			"hash":      second.AttestationHash,
			"requester": second.Requester,
			"canonical": secondCanonical,
			"created":   second.CreatedHeight,
		})

	// list_attestations is a public view, so any wallet can list
	wallet, err := kwilcrypto.Secp256k1PrivateKeyFromHex(AnonWalletPK)
	require.NoError(t, err, "failed to parse test wallet private key")

	client, err := tnclient.NewClient(ctx, TestKwilProvider,
		tnclient.WithSigner(auth.GetUserSigner(wallet)))
	require.NoError(t, err, "failed to create TN client")

	attestations, err := client.LoadAttestationActions()
	require.NoError(t, err, "failed to load attestation actions")

	limit := 1
	offset := 1
	asc := "created_height asc"
	firstTxID := first.RequestTxID
	emptyTxID := ""
	none := []types.AttestationMetadata{}

	cases := []struct {
		name  string
		input types.ListAttestationsInput
		want  []types.AttestationMetadata
	}{
		{"NoFilters", types.ListAttestationsInput{}, []types.AttestationMetadata{second, first}},
		{"OrderByAsc", types.ListAttestationsInput{OrderBy: &asc}, []types.AttestationMetadata{first, second}},
		{"Pagination", types.ListAttestationsInput{Limit: &limit, Offset: &offset, OrderBy: &asc}, []types.AttestationMetadata{second}},
		{"Requester", types.ListAttestationsInput{Requester: second.Requester}, []types.AttestationMetadata{second}},
		{"RequestTxID", types.ListAttestationsInput{RequestTxID: &firstTxID}, []types.AttestationMetadata{first}},
		{"EmptyRequestTxID", types.ListAttestationsInput{RequestTxID: &emptyTxID}, none},
		{"AttestationHash", types.ListAttestationsInput{AttestationHash: second.AttestationHash}, []types.AttestationMetadata{second}},
		{"ResultCanonical", types.ListAttestationsInput{ResultCanonical: firstCanonical}, []types.AttestationMetadata{first}},
		{"NoMatch", types.ListAttestationsInput{AttestationHash: bytes.Repeat([]byte{0x99}, 32)}, none},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list, err := attestations.ListAttestations(ctx, tc.input)
			require.NoError(t, err, "failed to list attestations")
			assert.Equal(t, tc.want, list)
		})
	}
}

// TestAttestationE2E tests attestation functionality.
//
// NOTE: Attestation actions require the ethereum_bridge precompile to be enabled
// in the node for fee handling. The standard SDK test environment does not include
// bridge precompiles. For full end-to-end attestation testing including execution,
// please refer to the attestation tests in the node repository where the bridge
// precompile is properly configured and available.
//
// This test verifies the SDK API interface and type handling but skips actual
// execution tests that require bridge functionality.
func TestAttestationE2E(t *testing.T) {
	t.Skip("Attestation execution requires ethereum_bridge precompile. See node repository tests for full E2E testing.")

	ctx := context.Background()

	// Setup test environment (starts Docker containers + runs migrations)
	fixture := NewServerFixture(t)
	err := fixture.Setup()
	require.NoError(t, err, "Failed to setup server fixture")

	// Teardown when test completes
	t.Cleanup(func() {
		fixture.Teardown()
	})

	// Create SDK client with test wallet
	wallet, err := kwilcrypto.Secp256k1PrivateKeyFromHex(AnonWalletPK)
	require.NoError(t, err, "failed to parse test wallet private key")

	client, err := tnclient.NewClient(ctx, TestKwilProvider,
		tnclient.WithSigner(auth.GetUserSigner(wallet)))
	require.NoError(t, err, "failed to create TN client")

	// Load attestation actions (just creates the struct, doesn't make network calls)
	attestations, err := client.LoadAttestationActions()
	require.NoError(t, err, "failed to load attestation actions")

	// Test 1: Request Attestation
	t.Run("RequestAttestation", func(t *testing.T) {
		// Prepare test arguments for get_record action
		// Args: [data_provider, stream_id, date_from, date_to, composition_ids, use_cache]
		args := []any{
			"0x4710a8d8f0d845da110086812a32de6d90d7ff5c", // data_provider
			"stai0000000000000000000000000000",           // stream_id
			int64(1609459200),                             // date_from (2021-01-01)
			int64(1640995200),                             // date_to (2022-01-01)
			nil,                                           // composition_ids (nil = all)
			false,                                         // use_cache (must be false for attestations)
		}

		result, err := attestations.RequestAttestation(ctx, types.RequestAttestationInput{
			DataProvider: "0x4710a8d8f0d845da110086812a32de6d90d7ff5c",
			StreamID:     "stai0000000000000000000000000000",
			ActionName:   "get_record",
			Args:         args,
			EncryptSig:   false,
			MaxFee:       "100000000000000000000", // 100 TRUF with 18 decimals (100 * 10^18)
		})

		require.NoError(t, err, "failed to request attestation")
		assert.NotEmpty(t, result.RequestTxID, "request_tx_id should not be empty")

		// Wait for transaction to be mined so INSERT completes
		// Parse the TX hash (remove 0x prefix if present)
		txHashStr := strings.TrimPrefix(result.RequestTxID, "0x")
		txHash, err := kwiltypes.NewHashFromString(txHashStr)
		require.NoError(t, err, "failed to parse request_tx_id as hash")
		waitTxToBeMinedWithSuccess(t, ctx, client, txHash)

		// Test 2: Get Signed Attestation (nested to use result from Test 1)
		t.Run("GetSignedAttestation", func(t *testing.T) {
			// Wait for attestation to be signed (up to 30 seconds)
			// In production, you'd implement proper polling with exponential backoff
			var signedResult *types.SignedAttestationResult
			var lastErr error

			maxAttempts := 30
			for i := 0; i < maxAttempts; i++ {
				signedResult, lastErr = attestations.GetSignedAttestation(ctx,
					types.GetSignedAttestationInput{
						RequestTxID: result.RequestTxID,
					})

				// If we got the signed attestation, break
				if lastErr == nil && signedResult != nil && len(signedResult.Payload) > 0 {
					break
				}

				// If it's not a "not found" or "not yet signed" error, fail immediately
				if lastErr != nil &&
					!strings.Contains(lastErr.Error(), "not found") &&
					!strings.Contains(lastErr.Error(), "not yet signed") {
					break
				}

				// Wait 1 second before retrying
				time.Sleep(1 * time.Second)
			}

			require.NoError(t, lastErr, "failed to get signed attestation after 30s")
			require.NotNil(t, signedResult, "signed result should not be nil")
			assert.NotEmpty(t, signedResult.Payload, "payload should not be empty")

			// Payload should contain: canonical (8 fields) + signature (65 bytes)
			// Minimum size check (actual size depends on args/result encoding)
			assert.Greater(t, len(signedResult.Payload), 65,
				"payload should contain canonical data + signature (>65 bytes)")

			t.Logf("Successfully retrieved signed attestation. Payload size: %d bytes", len(signedResult.Payload))
		})
	})

	// Test 3: List Attestations
	t.Run("ListAttestations", func(t *testing.T) {
		limit := 10
		list, err := attestations.ListAttestations(ctx, types.ListAttestationsInput{
			Limit: &limit,
		})

		require.NoError(t, err, "failed to list attestations")
		require.NotEmpty(t, list, "should have at least one attestation")

		// Verify metadata fields on first attestation
		att := list[0]
		assert.NotEmpty(t, att.RequestTxID, "request_tx_id should not be empty")
		assert.NotEmpty(t, att.AttestationHash, "attestation_hash should not be empty")
		assert.Greater(t, att.CreatedHeight, int64(0), "created_height should be positive")

		if att.SignedHeight != nil {
			assert.Greater(t, *att.SignedHeight, int64(0), "signed_height should be positive")
			assert.GreaterOrEqual(t, *att.SignedHeight, att.CreatedHeight,
				"signed_height should be >= created_height")
		}

		t.Logf("Found %d attestations. First attestation: TX=%s, Height=%d",
			len(list), att.RequestTxID, att.CreatedHeight)
	})

	// Test 4: List Attestations with Filters
	t.Run("ListAttestationsWithFilters", func(t *testing.T) {
		limit := 5
		orderBy := "created_height desc"

		list, err := attestations.ListAttestations(ctx, types.ListAttestationsInput{
			Limit:   &limit,
			OrderBy: &orderBy,
		})

		require.NoError(t, err, "failed to list attestations with filters")
		require.NotEmpty(t, list, "should have at least one attestation")

		assert.LessOrEqual(t, len(list), limit, "should respect limit")

		if len(list) > 1 {
			for i := 1; i < len(list); i++ {
				assert.GreaterOrEqual(t, list[i-1].CreatedHeight, list[i].CreatedHeight,
					"attestations should be ordered by created_height desc")
			}
		}
	})
}
