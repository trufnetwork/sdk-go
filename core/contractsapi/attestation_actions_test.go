package contractsapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	kwilclient "github.com/trufnetwork/kwil-db/core/client"
	kwilTypes "github.com/trufnetwork/kwil-db/core/types"
	"github.com/trufnetwork/sdk-go/core/types"
)

// The node declares list_attestations as
// ($requester BYTEA, $request_tx_id TEXT, $attestation_hash BYTEA,
// $result_canonical BYTEA, $limit INT, $offset INT, $order_by TEXT).
const listAttestationsArgCount = 7

func TestBuildListAttestationsArgs_NoFilters(t *testing.T) {
	args, err := buildListAttestationsArgs(types.ListAttestationsInput{})
	require.NoError(t, err)
	require.Len(t, args, listAttestationsArgCount)

	assert.True(t, args[0] == nil, "requester should be nil, got %#v", args[0])
	assert.True(t, args[1] == nil, "request_tx_id should be nil, got %#v", args[1])
	assert.True(t, args[2] == nil, "attestation_hash should be nil, got %#v", args[2])
	assert.True(t, args[3] == nil, "result_canonical should be nil, got %#v", args[3])
	assert.Equal(t, 5000, args[4], "limit should default to 5000")
	assert.Equal(t, 0, args[5], "offset should default to 0")
	assert.True(t, args[6] == nil, "order_by should be nil, got %#v", args[6])

	// On the wire, unset filters are NULL and limit/offset are INT8.
	assertWireTypes(t, args, []string{
		kwilTypes.NullType.Name,
		kwilTypes.NullType.Name,
		kwilTypes.NullType.Name,
		kwilTypes.NullType.Name,
		kwilTypes.IntType.Name,
		kwilTypes.IntType.Name,
		kwilTypes.NullType.Name,
	})
}

func TestBuildListAttestationsArgs_AllFiltersInOrder(t *testing.T) {
	requester := make([]byte, 20)
	requester[19] = 0x01
	requestTxID := "737c91e3a16b4d70f53f8336a00805fdcc8838720a1f8659e223a2a66bd3bbfe"
	attestationHash := []byte{0xaa, 0xbb, 0xcc}
	resultCanonical := []byte{0x01, 0x02, 0x03, 0x04}
	limit := 10
	offset := 20
	orderBy := "created_height asc"

	args, err := buildListAttestationsArgs(types.ListAttestationsInput{
		Requester:       requester,
		RequestTxID:     &requestTxID,
		AttestationHash: attestationHash,
		ResultCanonical: resultCanonical,
		Limit:           &limit,
		Offset:          &offset,
		OrderBy:         &orderBy,
	})
	require.NoError(t, err)
	require.Len(t, args, listAttestationsArgCount)

	assert.Equal(t, requester, args[0], "argument 1 should be requester")
	assert.Equal(t, requestTxID, args[1], "argument 2 should be request_tx_id")
	assert.Equal(t, attestationHash, args[2], "argument 3 should be attestation_hash")
	assert.Equal(t, resultCanonical, args[3], "argument 4 should be result_canonical")
	assert.Equal(t, limit, args[4], "argument 5 should be limit")
	assert.Equal(t, offset, args[5], "argument 6 should be offset")
	assert.Equal(t, orderBy, args[6], "argument 7 should be order_by")

	// The wire types must match the declared parameter types, position by position.
	assertWireTypes(t, args, []string{
		kwilTypes.ByteaType.Name,
		kwilTypes.TextType.Name,
		kwilTypes.ByteaType.Name,
		kwilTypes.ByteaType.Name,
		kwilTypes.IntType.Name,
		kwilTypes.IntType.Name,
		kwilTypes.TextType.Name,
	})
}

func TestBuildListAttestationsArgs_EmptyByteFiltersAreNil(t *testing.T) {
	args, err := buildListAttestationsArgs(types.ListAttestationsInput{
		Requester:       []byte{},
		AttestationHash: []byte{},
		ResultCanonical: []byte{},
	})
	require.NoError(t, err)
	require.Len(t, args, listAttestationsArgCount)

	for i := 0; i < 4; i++ {
		assert.True(t, args[i] == nil, "argument %d should be nil, got %#v", i+1, args[i])
	}
}

func TestBuildListAttestationsArgs_EmptyRequestTxIDIsSent(t *testing.T) {
	// A set RequestTxID is a filter even when empty, as in sdk-js. Sent as NULL,
	// the node would skip it and, with no other filter set, return every
	// attestation.
	empty := ""
	args, err := buildListAttestationsArgs(types.ListAttestationsInput{RequestTxID: &empty})
	require.NoError(t, err)
	require.Len(t, args, listAttestationsArgCount)

	assert.Equal(t, "", args[1], "request_tx_id should be sent as an empty string")

	encoded, err := kwilclient.EncodeInputs(args)
	require.NoError(t, err)
	assert.Equal(t, kwilTypes.TextType.Name, encoded[1].Type.Name, "request_tx_id wire type")
}

func TestBuildListAttestationsArgs_SingleFilterKeepsOtherSlotsNil(t *testing.T) {
	requestTxID := "abc"

	args, err := buildListAttestationsArgs(types.ListAttestationsInput{RequestTxID: &requestTxID})
	require.NoError(t, err)
	require.Len(t, args, listAttestationsArgCount)

	assert.True(t, args[0] == nil, "requester should be nil")
	assert.Equal(t, requestTxID, args[1])
	assert.True(t, args[2] == nil, "attestation_hash should be nil")
	assert.True(t, args[3] == nil, "result_canonical should be nil")
	assert.True(t, args[6] == nil, "order_by should be nil")
}

func TestBuildListAttestationsArgs_Validation(t *testing.T) {
	zero := 0
	tooMany := 5001
	negative := -1
	badOrder := "created_at desc"

	cases := []struct {
		name  string
		input types.ListAttestationsInput
		want  string
	}{
		{"limit zero", types.ListAttestationsInput{Limit: &zero}, "limit must be between 1 and 5000"},
		{"limit too large", types.ListAttestationsInput{Limit: &tooMany}, "limit must be between 1 and 5000"},
		{"negative offset", types.ListAttestationsInput{Offset: &negative}, "offset must be non-negative"},
		{"requester too long", types.ListAttestationsInput{Requester: make([]byte, 21)}, "requester must be at most 20 bytes"},
		{"unknown order_by", types.ListAttestationsInput{OrderBy: &badOrder}, "order_by must be one of"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildListAttestationsArgs(tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestBuildListAttestationsArgs_OrderBy(t *testing.T) {
	for _, order := range []string{"created_height ASC", "created_height DESC", "created_height asc", "created_height desc"} {
		t.Run(order, func(t *testing.T) {
			args, err := buildListAttestationsArgs(types.ListAttestationsInput{OrderBy: &order})
			require.NoError(t, err)
			assert.Equal(t, order, args[6])
		})
	}

	// The node does not sort by signed_height.
	for _, order := range []string{"signed_height ASC", "signed_height DESC", "signed_height asc", "signed_height desc"} {
		t.Run(order, func(t *testing.T) {
			_, err := buildListAttestationsArgs(types.ListAttestationsInput{OrderBy: &order})
			require.EqualError(t, err, "order_by must be one of: created_height ASC, created_height DESC, created_height asc, created_height desc")
		})
	}
}

func TestParseAttestationMetadataRows(t *testing.T) {
	// Row shape as the gateway returns it: TEXT and INT8 as strings, BYTEA as
	// base64, BOOLEAN as bool.
	rows := [][]any{
		{
			"737c91e3a16b4d70f53f8336a00805fdcc8838720a1f8659e223a2a66bd3bbfe",
			"qrvM",                         // attestation_hash 0xaabbcc
			"AAAAAAAAAAAAAAAAAAAAAAAAAAE=", // requester, 20 bytes ending in 0x01
			"0x373A2e33FE142E81A2767ee5398ECE79c017E4eb",
			"st79443fb3876b1ac1e19cd1f8adcff0",
			"16227025",
			"16227026",
			false,
		},
		{
			"9e2880694741422236c8b873fae90a97d06d60865123f5dcff242fac943a15ff",
			"qrvM",
			"AAAAAAAAAAAAAAAAAAAAAAAAAAE=",
			nil, // data_provider is NULL for rows written before the column existed
			nil, // stream_id likewise
			"100",
			nil, // not yet signed
			false,
		},
	}

	got, err := parseAttestationMetadataRows(rows)
	require.NoError(t, err)
	require.Len(t, got, 2)

	wantRequester := make([]byte, 20)
	wantRequester[19] = 0x01

	first := got[0]
	assert.Equal(t, "737c91e3a16b4d70f53f8336a00805fdcc8838720a1f8659e223a2a66bd3bbfe", first.RequestTxID)
	assert.Equal(t, []byte{0xaa, 0xbb, 0xcc}, first.AttestationHash)
	assert.Equal(t, wantRequester, first.Requester)
	assert.Equal(t, "0x373A2e33FE142E81A2767ee5398ECE79c017E4eb", first.DataProvider)
	assert.Equal(t, "st79443fb3876b1ac1e19cd1f8adcff0", first.StreamID)
	assert.Equal(t, int64(16227025), first.CreatedHeight)
	require.NotNil(t, first.SignedHeight)
	assert.Equal(t, int64(16227026), *first.SignedHeight)
	assert.False(t, first.EncryptSig)

	second := got[1]
	assert.Empty(t, second.DataProvider)
	assert.Empty(t, second.StreamID)
	assert.Equal(t, int64(100), second.CreatedHeight)
	assert.Nil(t, second.SignedHeight)
}

func TestParseAttestationMetadataRows_ShortRow(t *testing.T) {
	// The six-column shape the SDK used to expect is rejected.
	_, err := parseAttestationMetadataRows([][]any{{"tx", "qrvM", "qrvM", "1", nil, false}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected 8, got 6")
}

func assertWireTypes(t *testing.T, args []any, want []string) {
	t.Helper()

	encoded, err := kwilclient.EncodeInputs(args)
	require.NoError(t, err)
	require.Len(t, encoded, len(want))

	for i, ev := range encoded {
		assert.Equal(t, want[i], ev.Type.Name, "argument %d wire type", i+1)
	}
}
