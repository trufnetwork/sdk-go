package contractsapi

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
	clientType "github.com/trufnetwork/kwil-db/core/client/types"
	"github.com/trufnetwork/kwil-db/core/gatewayclient"
	kwiltypes "github.com/trufnetwork/kwil-db/core/types"
	"github.com/trufnetwork/sdk-go/core/types"
)

// Replies of hoodi_tt_get_history from the testnet gateway, as it returned
// them: numbers arrive as JSON strings, BYTEA as base64 and NULL as null.
//
// historyReply is the reply for hoodi_tt_get_history(historyWallet, 5, 0).
// historyWallet holds one hoodi_tt deposit. transferReply is the reply for
// hoodi_tt_get_history(transferWallet, 1, 0), a transfer row with no external
// tx hash and no external block height.
const (
	historyWallet  = "0xc11Ff6d3cC60823EcDCAB1089F1A4336053851EF"
	transferWallet = "0x32a46917DF74808b9aDD7DC6eF0c34520412FDF3"

	historyColumns = `"column_names":["type","amount","from_address","to_address","internal_tx_hash","external_tx_hash","status","block_height","block_timestamp","external_block_height"],
		"column_types":[{"name":"text","is_array":false,"metadata":[0,0]},{"name":"numeric","is_array":false,"metadata":[78,0]},{"name":"bytea","is_array":false,"metadata":[0,0]},{"name":"bytea","is_array":false,"metadata":[0,0]},{"name":"bytea","is_array":false,"metadata":[0,0]},{"name":"bytea","is_array":false,"metadata":[0,0]},{"name":"text","is_array":false,"metadata":[0,0]},{"name":"int8","is_array":false,"metadata":[0,0]},{"name":"int8","is_array":false,"metadata":[0,0]},{"name":"int8","is_array":false,"metadata":[0,0]}]`

	historyReply = `{` + historyColumns + `,
		"values":[["deposit","250000000000000000000","wR/208xggj7NyrEInxpDNgU4Ue8=","wR/208xggj7NyrEInxpDNgU4Ue8=",null,"cbe+5C6eQT7RgjoaJzSxSLnvQrZjnURVtYKsFYqNkXQ=","completed","400283","1771445210","2261901"]]}`

	transferReply = `{` + historyColumns + `,
		"values":[["transfer","2000000000000000000","MqRpF990gIua3X3G7ww0UgQS/fM=","Ix6mxCrXcDYjfvHGOYt20K/H/Z4=","5xldquCFK2cu5c5uhC8TMStlhJTY+HfVGZK+ne0UPdk=",null,"completed","15846884","1795067120",null]]}`
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	require.NoError(t, err)
	return b
}

// requireDepositRow checks the one row of historyReply.
func requireDepositRow(t *testing.T, rows []types.BridgeHistory) {
	t.Helper()
	require.Len(t, rows, 1)

	deposit := rows[0]
	require.Equal(t, "deposit", deposit.Type)
	require.Equal(t, "250000000000000000000", deposit.Amount)
	require.Equal(t, mustHex(t, "c11ff6d3cc60823ecdcab1089f1a4336053851ef"), deposit.FromAddress)
	require.Equal(t, mustHex(t, "c11ff6d3cc60823ecdcab1089f1a4336053851ef"), deposit.ToAddress)
	require.Nil(t, deposit.InternalTxHash)
	require.Equal(t, mustHex(t, "71b7bee42e9e413ed1823a1a2734b148b9ef42b6639d4455b582ac158a8d9174"), deposit.ExternalTxHash)
	require.Equal(t, "completed", deposit.Status)
	require.Equal(t, uint64(400283), deposit.BlockHeight)
	require.Equal(t, int64(1771445210), deposit.BlockTimestamp)
	require.NotNil(t, deposit.ExternalBlockHeight)
	require.Equal(t, int64(2261901), *deposit.ExternalBlockHeight)
}

func decodeReply(t *testing.T, reply string) *kwiltypes.QueryResult {
	t.Helper()
	var qr kwiltypes.QueryResult
	require.NoError(t, json.Unmarshal([]byte(reply), &qr))
	return &qr
}

func TestDecodeCallResult_BridgeHistory(t *testing.T) {
	t.Run("deposit", func(t *testing.T) {
		rows, err := DecodeCallResult[types.BridgeHistory](decodeReply(t, historyReply))
		require.NoError(t, err)
		requireDepositRow(t, rows)
	})

	t.Run("transfer with NULL external columns", func(t *testing.T) {
		rows, err := DecodeCallResult[types.BridgeHistory](decodeReply(t, transferReply))
		require.NoError(t, err)
		require.Len(t, rows, 1)

		transfer := rows[0]
		require.Equal(t, "transfer", transfer.Type)
		require.Equal(t, "2000000000000000000", transfer.Amount)
		require.Equal(t, mustHex(t, "32a46917df74808b9add7dc6ef0c34520412fdf3"), transfer.FromAddress)
		require.Equal(t, mustHex(t, "231ea6c42ad77036237ef1c6398b76d0afc7fd9e"), transfer.ToAddress)
		require.Nil(t, transfer.ExternalTxHash)
		require.Equal(t, "completed", transfer.Status)
		require.Equal(t, uint64(15846884), transfer.BlockHeight)
		require.Equal(t, int64(1795067120), transfer.BlockTimestamp)
		require.Nil(t, transfer.ExternalBlockHeight)
	})
}

// TestDecodeCallResult_IntegerConversions covers integer field types that
// kwiltypes.ScanTo cannot write to, with values as they come from JSON
// (strings) and as Go values (int64).
func TestDecodeCallResult_IntegerConversions(t *testing.T) {
	type height uint64
	type row struct {
		U64      uint64  `json:"u64"`
		U32      uint32  `json:"u32"`
		I32      int32   `json:"i32"`
		Named    height  `json:"named"`
		PtrU64   *uint64 `json:"ptr_u64"`
		NilU64   *uint64 `json:"nil_u64"`
		NullU64  uint64  `json:"null_u64"`
		Int64    int64   `json:"int64"`
		Text     string  `json:"text"`
		NullText string  `json:"null_text"`
	}

	columns := []string{"u64", "u32", "i32", "named", "ptr_u64", "nil_u64", "null_u64", "int64", "text", "null_text"}
	qr := &kwiltypes.QueryResult{
		ColumnNames: columns,
		Values: [][]any{
			{"18446744073709551615", int64(7), "-5", "12", "42", nil, nil, "-9", "abc", nil},
			{int64(1), "4294967295", int64(-2147483648), int64(3), int64(0), nil, nil, int64(9), "", nil},
		},
	}

	rows, err := DecodeCallResult[row](qr)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	first := rows[0]
	require.Equal(t, uint64(18446744073709551615), first.U64)
	require.Equal(t, uint32(7), first.U32)
	require.Equal(t, int32(-5), first.I32)
	require.Equal(t, height(12), first.Named)
	require.NotNil(t, first.PtrU64)
	require.Equal(t, uint64(42), *first.PtrU64)
	require.Nil(t, first.NilU64)
	require.Equal(t, uint64(0), first.NullU64)
	require.Equal(t, int64(-9), first.Int64)
	require.Equal(t, "abc", first.Text)
	require.Equal(t, "", first.NullText)

	second := rows[1]
	require.Equal(t, uint64(1), second.U64)
	require.Equal(t, uint32(4294967295), second.U32)
	require.Equal(t, int32(-2147483648), second.I32)
	require.Equal(t, height(3), second.Named)
	require.NotNil(t, second.PtrU64)
	require.Equal(t, uint64(0), *second.PtrU64)
	require.Equal(t, int64(9), second.Int64)
}

func TestDecodeCallResult_IntegerConversionErrors(t *testing.T) {
	type row struct {
		U64 uint64 `json:"u64"`
		U32 uint32 `json:"u32"`
	}

	tests := []struct {
		name    string
		values  []any
		wantErr []string
	}{
		{
			name:    "negative into unsigned",
			values:  []any{"-1", "0"},
			wantErr: []string{"U64", "uint64", "invalid syntax"},
		},
		{
			name:    "out of range for uint32",
			values:  []any{"0", "4294967296"},
			wantErr: []string{"U32", "uint32", "value out of range"},
		},
		{
			name:    "not an integer",
			values:  []any{"1.5", "0"},
			wantErr: []string{"U64", "invalid syntax"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qr := &kwiltypes.QueryResult{
				ColumnNames: []string{"u64", "u32"},
				Values:      [][]any{tt.values},
			}
			_, err := DecodeCallResult[row](qr)
			require.Error(t, err)
			for _, want := range tt.wantErr {
				require.Contains(t, err.Error(), want)
			}
		})
	}
}

func TestDecodeCallResult_ScalarUint64(t *testing.T) {
	qr := &kwiltypes.QueryResult{
		ColumnNames: []string{"height"},
		Values:      [][]any{{"400283"}, {int64(5)}},
	}

	got, err := DecodeCallResult[uint64](qr)
	require.NoError(t, err)
	require.Equal(t, []uint64{400283, 5}, got)

	_, err = DecodeCallResult[uint64](&kwiltypes.QueryResult{
		ColumnNames: []string{"height"},
		Values:      [][]any{{"-1"}},
	})
	require.Error(t, err)
}

// TestGetHistory_WalletWithDeposit calls GetHistory through a gateway client
// against a stub node that answers with historyReply, the testnet reply of
// hoodi_tt_get_history(historyWallet, 5, 0).
func TestGetHistory_WalletWithDeposit(t *testing.T) {
	srv := newLocalRPCServer()
	defer srv.close()
	srv.setResult("user.call", map[string]any{
		"query_result": json.RawMessage(historyReply),
		"logs":         "",
	})

	ctx := context.Background()
	gc, err := gatewayclient.NewClient(ctx, srv.baseURL(), &gatewayclient.GatewayOptions{
		Options: clientType.Options{Silence: true},
	})
	require.NoError(t, err)

	action, err := LoadAction(NewActionOptions{Client: gc})
	require.NoError(t, err)

	limit, offset := 5, 0
	rows, err := action.GetHistory(ctx, types.GetHistoryInput{
		BridgeIdentifier: "hoodi_tt",
		Wallet:           historyWallet,
		Limit:            &limit,
		Offset:           &offset,
	})
	require.NoError(t, err)
	requireDepositRow(t, rows)

	// The node was asked for hoodi_tt_get_history($wallet, $limit, $offset).
	require.Equal(t, "user.call", srv.capturedMethod())
	var msg kwiltypes.CallMessage
	require.NoError(t, json.Unmarshal(srv.capturedParams(), &msg))
	require.NotNil(t, msg.Body)
	var call kwiltypes.ActionCall
	require.NoError(t, call.UnmarshalBinary(msg.Body.Payload))
	require.Equal(t, "hoodi_tt_get_history", call.Action)
	require.Len(t, call.Arguments, 3)
	var args []any
	for _, a := range call.Arguments {
		v, err := a.Decode()
		require.NoError(t, err)
		args = append(args, reflect.Indirect(reflect.ValueOf(v)).Interface())
	}
	require.Equal(t, []any{historyWallet, int64(limit), int64(offset)}, args)
}
