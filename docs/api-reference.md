# API Reference

## TRUF.NETWORK SDK Overview

The TRUF.NETWORK SDK provides a comprehensive toolkit for developers to interact with decentralized data streams. It enables seamless creation, management, and consumption of economic and financial data streams.

### Key Features

- Stream creation and management
- Primitive and composed stream support
- Flexible data retrieval
- Advanced permission management
- Secure, blockchain-backed data streams

## Interfaces

The SDK is structured around several key interfaces:

- [Client](#client-interface): Primary entry point for network interactions
- [Stream](#stream-interface): Core stream operations and access control
- [Primitive Stream](#primitive-stream-interface): Raw data stream management (includes [`BulkInserter`](#bulk-insertion) for high-throughput ingestion)
- [Composed Stream](#composed-stream-interface): Aggregated data stream handling and taxonomy management
- [Transaction Actions](#transaction-actions-interface): Query transaction history, fees, and distributions
- [Attestation Actions](#attestation-actions-interface): Request and parse cryptographically signed attestations for on-chain verification
- [Local Stream Actions](#local-off-chain-stream-actions): Node-local streams via the admin port (off-chain, operator-owned, optional operator-key auth)

## Core Concepts

### Streams

- **Primitive Streams**: Direct data sources with raw data points
- **Composed Streams**: Aggregated streams combining multiple data sources

### Data Management

- Secure, immutable data recording
- Flexible querying and indexing
- Granular access control

### Cache Support

The SDK supports transparent caching through an optional `useCache` parameter on data retrieval methods (`GetRecord`, `GetIndex`, `GetFirstRecord`, `GetIndexChange`). When enabled, queries can leverage node-side caching for improved performance, with detailed cache metadata returned in all responses.

## Example Usage

```go
package main

import (
	"context"
	"github.com/trufnetwork/sdk-go/core/tnclient"
	"github.com/trufnetwork/sdk-go/core/types"
	"github.com/trufnetwork/sdk-go/core/util"
)

func main() {
	ctx := context.Background()

	// Initialize client with mainnet endpoint
	tnClient, err := tnclient.NewClient(
		ctx,
		"https://gateway.mainnet.truf.network",
		tnclient.WithSigner(mySigner),
	)
	if err != nil {
		// Handle client initialization error
	}

	// Deploy a primitive stream
	streamId := util.GenerateStreamId("my-economic-stream")
	deployTx, err := tnClient.DeployStream(
		ctx,
		streamId,
		types.StreamTypePrimitive,
	)
	// Handle deployment and further stream operations
}
```

## Getting Started

1. Install the SDK
2. Configure your network endpoint
3. Initialize a client
4. Create and manage streams

## Support and Community

- [GitHub Repository](https://github.com/trufnetwork/sdk-go)
- [Issue Tracker](https://github.com/trufnetwork/sdk-go/issues)
- [Documentation](https://docs.truf.network)

## Client Interface

### Overview

The Client Interface is the primary entry point for interacting with the TRUF.NETWORK ecosystem. It provides a comprehensive set of methods for managing streams, handling transactions, and interfacing with the underlying blockchain infrastructure.

### Key Features

- Stream lifecycle management
- Transaction handling
- Network interaction
- Address and identity management

### Initialization

#### `NewClient`

Create a client connection to the TRUF.NETWORK:

```go
tnClient, err := tnclient.NewClient(
	ctx,
	"https://gateway.mainnet.truf.network",
	tnclient.WithSigner(mySigner),
	// Optional configuration options
)
```

### Configuration Options

The SDK provides flexible configuration through functional options:

#### Standard Configuration

```go
client, err := tnclient.NewClient(
	ctx,
	"https://gateway.mainnet.truf.network",
	tnclient.WithSigner(signer),        // Required: Authentication signer
	tnclient.WithLogger(logger),        // Optional: Custom logger
)
```

#### Advanced Configuration

**WithTransport** - Use custom transport implementation:

```go
// For specialized environments (e.g., Chainlink Runtime Environment)
customTransport, err := NewCustomTransport(...)
if err != nil {
	return err
}

client, err := tnclient.NewClient(ctx, endpoint,
	tnclient.WithTransport(customTransport),
	tnclient.WithSigner(signer),
)
```

**Use cases for custom transports:**
- Chainlink Runtime Environment (CRE) workflows
- Testing with mock transports
- Custom HTTP client requirements
- Alternative communication protocols

#### Chainlink Runtime Environment (CRE)

The SDK provides specialized options for Chainlink Runtime Environment workflows.

##### WithCRETransport

Configures the client to use CRE's HTTP client instead of standard `net/http`.

```go
func WithCRETransport(runtime cre.NodeRuntime, endpoint string) Option
```

**Parameters:**
- `runtime` (cre.NodeRuntime): The NodeRuntime from `cre.RunInNodeMode()`
- `endpoint` (string): TRUF.NETWORK gateway URL

**Build Requirement:** Must use `//go:build wasip1` tag

**Example:**

```go
//go:build wasip1

package main

import (
    "github.com/smartcontractkit/cre-sdk-go/cre"
    "github.com/trufnetwork/sdk-go/core/tnclient"
)

func onTrigger(config *Config, runtime cre.Runtime) (*Result, error) {
    return cre.RunInNodeMode(config, runtime,
        func(config *Config, nodeRuntime cre.NodeRuntime) (*Result, error) {
            client, err := tnclient.NewClient(ctx, config.Endpoint,
                tnclient.WithCRETransport(nodeRuntime, config.Endpoint),
            )
            if err != nil {
                return nil, err
            }

            // All read operations work
            streams, err := client.ListStreams(ctx, types.ListStreamsInput{})
            actions, err := client.LoadActions()
            records, err := actions.GetRecord(ctx, getRecordInput)

            return &Result{Records: records}, nil
        },
        cre.ConsensusAggregationFromTags[*Result](),
    ).Await()
}
```

**When to use:**
- CRE workflows requiring read-only access
- Listing streams
- Reading records
- Querying data

---

##### WithCRETransportAndSigner

Convenience function combining signer and CRE transport configuration for write operations.

```go
func WithCRETransportAndSigner(runtime cre.NodeRuntime, endpoint string, signer auth.Signer) Option
```

**Parameters:**
- `runtime` (cre.NodeRuntime): The NodeRuntime from `cre.RunInNodeMode()`
- `endpoint` (string): TRUF.NETWORK gateway URL
- `signer` (auth.Signer): Cryptographic signer for transactions

**Build Requirement:** Must use `//go:build wasip1` tag

**Example:**

```go
//go:build wasip1

package main

import (
    "fmt"

    "github.com/smartcontractkit/cre-sdk-go/cre"
    "github.com/trufnetwork/kwil-db/core/crypto/auth"
    kwiltypes "github.com/trufnetwork/kwil-db/core/types"
    "github.com/trufnetwork/sdk-go/core/tnclient"
)

func onTrigger(config *Config, runtime cre.Runtime) (*Result, error) {
    return cre.RunInNodeMode(config, runtime,
        func(config *Config, nodeRuntime cre.NodeRuntime) (*Result, error) {
            // Create signer
            signer := &auth.EthPersonalSigner{Key: privateKey}

            // Create client with both transport and signer
            client, err := tnclient.NewClient(ctx, config.Endpoint,
                tnclient.WithCRETransportAndSigner(nodeRuntime, config.Endpoint, signer),
            )
            if err != nil {
                return nil, err
            }

            // Now you can perform write operations
            actions, err := client.LoadActions()

            // Insert records
            txHash, err := actions.InsertRecords(ctx, types.InsertRecordsInput{
                DataProvider: config.DataProvider,
                StreamId:     config.StreamId,
                Records: [][]interface{}{
                    {"value1", "value2"},
                },
            })

            // Wait for the transaction to be included, then check its result:
            // a nil error alone does not mean the insert succeeded
            txRes, err := client.WaitForTx(ctx, txHash, 2*time.Second)
            if err != nil {
                return nil, err
            }
            if txRes.Result.Code != uint32(kwiltypes.CodeOk) {
                return nil, fmt.Errorf("insert failed: %s", txRes.Result.Log)
            }

            return &Result{TxHash: txHash}, nil
        },
        cre.ConsensusAggregationFromTags[*Result](),
    ).Await()
}
```

**When to use:**
- CRE workflows requiring write access
- Inserting records
- Deploying streams
- Any operation requiring transaction signing

**Equivalent to:**

```go
client, err := tnclient.NewClient(ctx, endpoint,
    tnclient.WithSigner(signer),
    tnclient.WithCRETransport(nodeRuntime, endpoint),
)
```

---

##### CRE Build Requirements

All CRE-specific code must include the build tag:

```go
//go:build wasip1

package main
```

**Compilation:**

```bash
# Build for CRE (WASM)
GOOS=wasip1 GOARCH=wasm go build -o workflow.wasm

# Regular build (excludes CRE code)
go build
```

---

##### CRE Limitations

- **Build tag required**: All files using CRE transport must have `//go:build wasip1`
- **No net/http**: Standard HTTP client not available in WASM
- **Context handling**: Use `context.WithTimeout` for all operations
- **Error handling**: Implement robust error handling for network operations

---

##### CRE Resources

📖 **Complete Guide:** [CRE Integration Guide](./CRE_INTEGRATION.md)

🎯 **Working Example:** [examples/truf-cre-demo/](../examples/truf-cre-demo/)

🔗 **CRE Documentation:** [docs.chain.link/cre](https://docs.chain.link/cre)

---

**GetKwilClient()** - Access underlying GatewayClient (HTTP transport only):

```go
// For advanced use cases requiring low-level control
if gwClient := client.GetKwilClient(); gwClient != nil {
	// Direct GatewayClient access for advanced scenarios
	result, err := gwClient.Call(ctx, "", "custom_action", args)
}
// Returns nil for non-HTTP transports
```

> **Important**: `GetKwilClient()` is provided for advanced use cases that require direct low-level access. For most scenarios, prefer using the high-level Client methods which are transport-agnostic.

### Transport Abstraction

The SDK uses a pluggable transport layer that allows different communication implementations:

- **HTTPTransport** (default): Standard `net/http` communication with the TRUF.NETWORK
- **Custom transports**: For specialized runtime environments (e.g., Chainlink CRE)
- **Mock transports**: For testing without network dependencies

This abstraction enables the SDK to work in various runtime environments while maintaining a consistent, high-level API. All Client methods work transparently with any transport implementation.

### Core Methods

#### Transaction Management

##### Understanding Async Operations and Race Conditions

**Critical**: All TN operations are asynchronous by default. They return success when transactions enter the mempool, NOT when they're executed on-chain.

> 📚 **Complete Example**: See [`examples/transaction-lifecycle-example/main.go`](../examples/transaction-lifecycle-example/main.go) for a comprehensive demonstration of safe transaction patterns with detailed explanations.

**Common Race Condition:**
```go
// ❌ DANGEROUS - Race condition
deployTx, _ := tnClient.DeployStream(ctx, streamId, types.StreamTypePrimitive)
insertTx, _ := primitiveActions.InsertRecord(ctx, input) // Might fail!
```

**Two Solutions for Safe Operations:**

##### `WaitForTx` (Recommended for Critical Operations)

Waits for a transaction to be mined and confirmed. **Always check the `Result.Code`** to detect failures:

```go
import (
    kwiltypes "github.com/trufnetwork/kwil-db/core/types"
    // ... other imports
)

// Deploy stream
deployTx, err := tnClient.DeployStream(ctx, streamId, types.StreamTypePrimitive)
if err != nil {
    return err
}

// Wait for deployment to complete
txResponse, err := tnClient.WaitForTx(ctx, deployTx, time.Second*5)
if err != nil {
    return err
} else if txResponse.Result.Code != uint32(kwiltypes.CodeOk) {
    return fmt.Errorf("deployment failed: %d", txResponse.Result.Code)
}

// Now safe to proceed
insertTx, err := primitiveActions.InsertRecord(ctx, input)
```

##### `WithSyncBroadcast` Option (For TxOpt-Enabled Operations)

For operations that support TxOpt parameters, use `WithSyncBroadcast(true)`:

```go
import (
    client "github.com/trufnetwork/kwil-db/core/client/types"
    // ... other imports
)

// Synchronous record insertion (waits for mining)
insertTx, err := primitiveActions.InsertRecord(ctx, input,
    client.WithSyncBroadcast(true))

// Synchronous taxonomy update (waits for mining)  
taxonomyTx, err := composedActions.InsertTaxonomy(ctx, taxonomy,
    client.WithSyncBroadcast(true))
```

**Note**: `DeployStream` and `DestroyStream` don't support TxOpt, so use `WaitForTx` with them.

#### Stream Lifecycle

##### `DeployStream`

Deploy a new stream (primitive or composed):

```go
streamId := util.GenerateStreamId("my-economic-stream")
txHash, err := tnClient.DeployStream(
	ctx,
	streamId,
	types.StreamTypePrimitive
)
```

##### `DeployStreamWithOptions`

Deploy a new stream and apply per-stream options. Use this instead of
`DeployStream` when you need non-default behavior — currently the
`AllowZeros` toggle for streams where `value=0` is a meaningful measurement.

```go
txHash, err := tnClient.DeployStreamWithOptions(
	ctx,
	streamId,
	types.StreamTypePrimitive,
	tnclient.DeployStreamOptions{AllowZeros: true},
)
```

`AllowZeros` defaults to `false` — zeros are dropped at insert time and
excluded from `get_record` results, matching the historical behavior. The
toggle can be flipped post-deployment via `IAction.SetAllowZeros`.

##### `IAction.SetAllowZeros` / `IAction.GetAllowZeros`

Owner-gated mutator and public reader for the per-stream `allow_zeros`
flag. The flip is forward-only — historical inserts are not rewritten.

```go
action, _ := tnClient.LoadActions()
_, _ = action.SetAllowZeros(ctx, tnClient.OwnStreamLocator(streamId), true)

current, _ := action.GetAllowZeros(ctx, tnClient.OwnStreamLocator(streamId))
// current == true
```

`StreamDefinition` (used with `BatchDeployStreams`) also exposes
`AllowZeros` per definition; the zero-value field defaults to `false` so
pre-existing batch callers continue to deploy zero-filtered streams.

##### `DestroyStream`

Remove an existing stream:

```go
txHash, err := tnClient.DestroyStream(ctx, streamId)
```

#### Stream Loading

##### `LoadPrimitiveStream`

Load an existing primitive stream:

```go
primitiveStream, err := tnClient.LoadPrimitiveStream(
	tnClient.OwnStreamLocator(streamId)
)
```

##### `LoadComposedStream`

Load an existing composed stream:

```go
composedStream, err := tnClient.LoadComposedStream(
	tnClient.OwnStreamLocator(streamId)
)
```

#### Identity Management

##### `OwnStreamLocator`

Generate a stream locator using the current client's address:

```go
streamLocator := tnClient.OwnStreamLocator(streamId)
```

##### `Address`

Retrieve the client's Ethereum address:

```go
clientAddress := tnClient.Address()
addressString := clientAddress.String()
```

### Example: Complete Stream Workflow

```go
func createAndManageStream(ctx context.Context, tnClient *tnclient.Client) error {
	// Generate unique stream ID
	streamId := util.GenerateStreamId("market-data-stream")

	// Deploy stream
	deployTx, err := tnClient.DeployStream(
		ctx,
		streamId,
		types.StreamTypePrimitive,
	)
	if err != nil {
		return fmt.Errorf("stream deployment failed: %v", err)
	}

	// Wait for deployment confirmation
	txRes, err := tnClient.WaitForTx(ctx, deployTx, time.Second * 5)
	if err != nil {
		return fmt.Errorf("deployment confirmation failed: %v", err)
	} else if txRes.Result.Code != uint32(kwiltypes.CodeOk) {
		return fmt.Errorf("deployment failed: %s", txRes.Result.Log)
	}

	// Load the stream
	primitiveStream, err := tnClient.LoadPrimitiveStream(
		tnClient.OwnStreamLocator(streamId)
	)
	if err != nil {
		return fmt.Errorf("stream loading failed: %v", err)
	}

	// Perform stream operations...
	return nil
}
```

### Best Practices

1. **Always handle errors**
2. **Use appropriate context timeouts**
3. **Log important transactions**
4. **Implement retry mechanisms**

### Considerations

- Ensure proper error handling and logging

## Stream Interface

### Overview

The Stream Interface is the core abstraction for data streams in the TRUF.NETWORK ecosystem. It provides a comprehensive set of methods for managing stream lifecycle, visibility, and access control.

### Key Concepts

- **Immutable Data**: Streams store data points that cannot be altered once recorded
- **Visibility Control**: Fine-grained access management
- **Flexible Querying**: Multiple methods for data retrieval
- **Permissions Management**: Granular control over stream access
- **Unified Data Types**: All stream data operations return `StreamResult` or `ActionResult` for consistency

### Data Type Unification

The SDK uses a unified approach for all stream data operations:

- **StreamResult**: Core data structure with `EventTime` and `Value` fields
- **ActionResult**: Contains an array of `StreamResult` plus `CacheMetadata`
- All data retrieval methods (`GetRecord`, `GetIndex`, `GetIndexChange`) return `ActionResult`
- This unified approach eliminates the need for separate `StreamIndex` and `StreamIndexChange` types, and provides cache metadata by default

### Cache Metadata

All stream data operations return cache metadata that provides insights into query performance and cache behavior:

#### CacheMetadata Structure

```go
type CacheMetadata struct {
    // Cache hit/miss statistics
    CacheHit      bool  `json:"cache_hit"`        // Whether the query hit the cache
    CacheDisabled bool  `json:"cache_disabled"`   // Whether caching is disabled
    
    // Cache height information
    CacheHeight   *int64 `json:"cache_height"`    // Block height when data was cached
    
    // Query context (populated by SDK)
    StreamId      string `json:"stream_id"`       // Stream identifier
    DataProvider  string `json:"data_provider"`   // Data provider address
    From          *int64 `json:"from"`           // Query start time
    To            *int64 `json:"to"`             // Query end time
    FrozenAt      *int64 `json:"frozen_at"`      // Time-travel timestamp
    RowsServed    int    `json:"rows_served"`    // Number of rows returned
}
```

#### Performance Analysis

Use cache metadata to optimize query performance:

```go
result, err := primitiveActions.GetRecord(ctx, types.GetRecordInput{
    DataProvider: provider,
    StreamId:     streamId,
    From:         &from,
    To:           &to,
    UseCache:     &[]bool{true}[0],
})
if err != nil {
    return err
}

// Analyze cache performance
if result.Metadata.CacheHit {
    fmt.Printf("Cache hit! Served %d rows from cache\n", result.Metadata.RowsServed)
    if result.Metadata.CacheHeight != nil {
        fmt.Printf("Cache height: %d\n", *result.Metadata.CacheHeight)
    }
} else {
    fmt.Printf("Cache miss - data retrieved from database\n")
}
```

#### Cache Metadata Aggregation

For batch operations, use `AggregateCacheMetadata` to analyze overall cache performance:

```go
// Collect metadata from multiple queries
var metadataList []types.CacheMetadata
// ... perform multiple queries and collect metadata ...

// Aggregate statistics
aggregated := types.AggregateCacheMetadata(metadataList)
fmt.Printf("Cache hit rate: %.2f%% (%d hits / %d queries)\n", 
    aggregated.CacheHitRate * 100, 
    aggregated.CacheHits, 
    aggregated.TotalQueries)
fmt.Printf("Total rows served: %d\n", aggregated.TotalRowsServed)
```

### Methods

#### `GetRecord`

```go
GetRecord(ctx context.Context, input types.GetRecordInput) (types.ActionResult, error)
```

Retrieves the **raw time-series data** for the specified stream, including cache metadata. Internally the SDK calls the on-chain action `get_record`, which automatically delegates to either `get_record_primitive` or `get_record_composed` depending on the type of the stream.

**Returns `types.ActionResult`:**
- `Results`: Array of `StreamResult` containing the actual data
- `Metadata`: Cache performance and hit/miss statistics

**Usage Example:**
```go
// Basic usage without caching
result, err := primitiveActions.GetRecord(ctx, types.GetRecordInput{
    DataProvider: provider,
    StreamId:     streamId,
    From:         &from,
    To:           &to,
})
if err != nil {
    return err
}

// Access the results
for _, record := range result.Results {
    fmt.Printf("Time: %d, Value: %s\n", record.EventTime, record.Value.String())
}

// Access cache metadata
fmt.Printf("Cache Hit: %v\n", result.Metadata.CacheHit)
fmt.Printf("Rows Served: %d\n", result.Metadata.RowsServed)
```

**Cache-Optimized Usage:**
```go
// Enable caching for improved performance
useCache := true
result, err := primitiveActions.GetRecord(ctx, types.GetRecordInput{
    DataProvider: provider,
    StreamId:     streamId,
    From:         &from,
    To:           &to,
    UseCache:     &useCache,
})
if err != nil {
    return err
}

// Performance analysis
if result.Metadata.CacheHit {
    fmt.Printf("✓ Cache hit! Query served in optimized time\n")
    if result.Metadata.CacheHeight != nil {
        fmt.Printf("Cache height: %d\n", *result.Metadata.CacheHeight)
    }
} else {
    fmt.Printf("○ Cache miss - data retrieved from source\n")
}


```

**Behaviour**

1. If both `From` and `To` are `nil`, the latest data-point (LOCF-filled for composed streams) is returned.
2. Gap-filling logic is applied to primitive streams so that the value immediately preceding `From` is included—this guarantees that visualisations can safely draw a continuous line.
3. For composed streams, the value is calculated recursively by aggregating the weighted values of all child primitives **at each point in time**. All permission checks (`read`, `compose`) are enforced inside the SQL action.

**Input fields (types.GetRecordInput):**

- `DataProvider` (string) Owner address of the stream.
- `StreamId` (string) ID of the stream (`stxxxxxxxxxxxxxxxxxxxxxxxxxxxx`).
- `From`, `To` (\*int) Unix timestamp range (inclusive). Pass `nil` to make the bound open-ended.
- `FrozenAt` (\*int) Time-travel flag. Only events created **on or before** this block-timestamp are considered.
- `BaseDate` (\*int) Base date for index calculations. If not provided, defaults to the stream's `default_base_time` metadata.
- `Prefix` (\*string) Optional prefix filter for stream operations.
- `UseCache` (\*bool) Enable/disable caching for this query. When `nil`, defaults to `false`. When `true`, enables server-side caching for improved performance on repeated queries.

**Returned slice:** each `StreamResult` contains

- `EventTime` (int) Unix timestamp of the point.
- `Value` (apd.Decimal) Raw numeric value.

#### `GetIndex`

```go
GetIndex(ctx context.Context, input types.GetIndexInput) ([]types.StreamResult, error)
```

Returns a **rebased index** of the stream where the value at `BaseDate` (defaults to metadata key `default_base_time`) is normalised to **100**.

Mathematically:

```
index(t) = 100 × value(t) / value(baseDate)
```

The same recursive aggregation, gap-filling and permission rules described in `GetRecord` apply here; the only difference is the final normalisation step.

Important details

1. If `BaseDate` is `nil` the function will fall back to the first available record for the stream.
2. Division-by-zero protection is enforced in the SQL action—an error is thrown when the base value is 0.
3. For single-point queries (`From==To==nil`) only the latest indexed value is returned.

The returned `types.ActionResult` has the same structure as `GetRecord` but semantically represents an **index** instead of raw values, with each record's `Value` field containing the indexed data. Access the results via the `Results` field.

#### `GetIndexChange`

```go
GetIndexChange(ctx context.Context, input types.GetIndexChangeInput) (types.ActionResult, error)
```

Computes the **percentage change** of the index over a fixed time interval. Internally the SDK obtains the indexed series via `get_index` and then, for every returned row whose timestamp is `t`, finds the closest index value **at or before** `t − timeInterval`.

Formula:

```
Δindex(t) = ( index(t) − index(t − Δ ) ) / index(t − Δ ) × 100
```

where `Δ = timeInterval` (in seconds).

Only rows for which a matching _previous_ value exists and is non-zero are emitted. This is performed server-side by the SQL action `get_index_change`, ensuring minimal bandwidth usage.

Typical use-cases:

- **Day-over-day change**: pass `86400` seconds.
- **Year-on-year change**: pass `31 536 000` seconds.

**Input fields (types.GetIndexChangeInput):**

All fields from `GetIndexInput` plus:
- `TimeInterval` (int) Interval in seconds used for the delta computation (mandatory).
- `UseCache` (\*bool) Enable/disable caching for this query. When `nil`, defaults to `false`. When `true`, enables server-side caching for improved performance on repeated queries.

**Return value:** Returns `types.ActionResult` where each `Value` in the `Results` array represents **percentage change**, e.g. `2.5` means **+2.5 %**.

#### `GetFirstRecord`

```go
GetFirstRecord(ctx context.Context, input types.GetFirstRecordInput) (types.ActionResult, error)
```

Retrieves the first record from a stream, optionally after a specified timestamp.

**Parameters:**

- `ctx`: The context for the operation
- `input`: GetFirstRecordInput containing query parameters

**Input fields (types.GetFirstRecordInput):**

- `DataProvider` (string): Owner address of the stream
- `StreamId` (string): ID of the stream
- `After` (\*int): Optional timestamp to search after. If provided, returns the first record after this time
- `FrozenAt` (\*int): Time-travel flag. Only events created on or before this block-timestamp are considered
- `UseCache` (\*bool): Enable/disable caching for this query. When `nil`, defaults to `false`

**Returns `types.ActionResult`:**
- `Results`: Array containing a single `StreamResult` with the first record
- `Metadata`: Cache performance and hit/miss statistics

**Usage Example:**
```go
// Get the very first record in a stream
result, err := primitiveActions.GetFirstRecord(ctx, types.GetFirstRecordInput{
    DataProvider: provider,
    StreamId:     streamId,
    UseCache:     &[]bool{true}[0],
})
if err != nil {
    return err
}

if len(result.Results) > 0 {
    firstRecord := result.Results[0]
    fmt.Printf("First record: Time=%d, Value=%s\n", 
        firstRecord.EventTime, firstRecord.Value.String())
}

// Get the first record after a specific timestamp
after := int(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
result, err = primitiveActions.GetFirstRecord(ctx, types.GetFirstRecordInput{
    DataProvider: provider,
    StreamId:     streamId,
    After:        &after,
    UseCache:     &[]bool{true}[0],
})
```

#### `SetReadVisibility`

```go
SetReadVisibility(ctx context.Context, visibility util.VisibilityEnum) (transactions.TxHash, error)
```

Sets the read visibility of the stream.

**Parameters:**

- `ctx`: The context for the operation.
- `visibility`: The visibility setting (`Public`, `Private`).

**Returns:**

- `transactions.TxHash`: The transaction hash for the operation.
- `error`: An error if the operation fails.

#### `SetComposeVisibility`

```go
SetComposeVisibility(ctx context.Context, visibility util.VisibilityEnum) (transactions.TxHash, error)
```

Sets the compose visibility of the stream.

**Parameters:**

- `ctx`: The context for the operation.
- `visibility`: The visibility setting (`Public`, `Private`).

**Returns:**

- `transactions.TxHash`: The transaction hash for the operation.
- `error`: An error if the operation fails.

#### `AllowReadWallet`

```go
AllowReadWallet(ctx context.Context, wallet util.EthereumAddress) (transactions.TxHash, error)
```

Allows a wallet to read the stream.

**Parameters:**

- `ctx`: The context for the operation.
- `wallet`: The Ethereum address of the wallet.

**Returns:**

- `transactions.TxHash`: The transaction hash for the operation.
- `error`: An error if the operation fails.

#### `DisableReadWallet`

```go
DisableReadWallet(ctx context.Context, wallet util.EthereumAddress) (transactions.TxHash, error)
```

Disables a wallet from reading the stream.

**Parameters:**

- `ctx`: The context for the operation.
- `wallet`: The Ethereum address of the wallet.

**Returns:**

- `transactions.TxHash`: The transaction hash for the operation.
- `error`: An error if the operation fails.

#### `AllowComposeStream`

```go
AllowComposeStream(ctx context.Context, locator StreamLocator) (transactions.TxHash, error)
```

Allows a stream to use this stream as a child.

**Parameters:**

- `ctx`: The context for the operation.
- `locator`: The locator of the composed stream.

**Returns:**

- `transactions.TxHash`: The transaction hash for the operation.
- `error`: An error if the operation fails.

#### `DisableComposeStream`

```go
DisableComposeStream(ctx context.Context, locator StreamLocator) (transactions.TxHash, error)
```

Disables a stream from using this stream as a child.

**Parameters:**

- `ctx`: The context for the operation.
- `locator": The locator of the composed stream.

**Returns:**

- `transactions.TxHash`: The transaction hash for the operation.
- `error`: An error if the operation fails.

#### `CallProcedure`

```go
CallProcedure(ctx context.Context, procedure string, args []any) (*kwiltypes.QueryResult, error)
```

Invokes a **read-only** stored procedure on the underlying database and returns a `QueryResult` that you can inspect or decode into typed structs using `contractsapi.DecodeCallResult[T]`.

**Parameters:**

- `ctx`: Operation context.
- `procedure`: The name of the stored procedure to execute.
- `args`: A positional slice (`[]any`) containing the arguments expected by the procedure. Use `nil` for optional parameters you wish to skip.

**Returns:**

- `*kwiltypes.QueryResult`: The raw query result.
- `error`: An error if the call fails.

##### Example: Calling a Custom Read-Only Procedure

```go
// Load the generic Action API
actions, _ := tnClient.LoadActions()

// Prepare arguments
from := int(time.Now().AddDate(0, 0, -7).Unix())
to   := int(time.Now().Unix())
args := []any{from, to, nil, nil, 31_536_000} // 1-year interval

// Call the procedure
result, err := actions.CallProcedure(ctx, "get_divergence_index_change", args)
if err != nil {
	return err
}

fmt.Println("Columns:", result.ColumnNames)
for _, row := range result.Values {
	fmt.Println(row)
}
```

#### `GetHistory`

```go
GetHistory(ctx context.Context, input types.GetHistoryInput) ([]types.BridgeHistory, error)
```

Retrieves the transaction history for a wallet on a specific bridge.

**Parameters:**

- `ctx`: Operation context.
- `input`: Input containing:
  - `BridgeIdentifier`: The unique identifier of the bridge (e.g., "hoodi_tt2")
  - `Wallet`: The wallet address to query
  - `Limit`: Max number of records to return (optional, default 20)
  - `Offset`: Number of records to skip (optional, default 0)

**Returns:**

- `[]types.BridgeHistory`: List of history records
- `error`: Error if query fails

**Example:**

```go
history, err := client.GetHistory(ctx, types.GetHistoryInput{
    BridgeIdentifier: "hoodi_tt2",
    Wallet:           "0x...",
})
```

#### `BridgeHistory` Struct

```go
type BridgeHistory struct {
    Type                string  `json:"type"`                // "deposit", "withdrawal" or "transfer"
    Amount              string  `json:"amount"`              // NUMERIC(78,0) as string
    FromAddress         []byte  `json:"from_address"`        // Sender address (if available)
    ToAddress           []byte  `json:"to_address"`          // Recipient address
    InternalTxHash      []byte  `json:"internal_tx_hash"`    // Kwil TX hash
    ExternalTxHash      []byte  `json:"external_tx_hash"`    // Ethereum TX hash
    Status              string  `json:"status"`              // "completed", "claimed", "pending_epoch"
    BlockHeight         uint64  `json:"block_height"`        // Kwil block height
    BlockTimestamp      int64   `json:"block_timestamp"`     // Kwil block timestamp
    ExternalBlockHeight *int64  `json:"external_block_height"` // Ethereum block height
}
```

### Performance Optimization

#### Cache Strategy

The SDK provides intelligent caching to optimize query performance:

**When to Use Caching:**
- Repeated queries with identical parameters
- Dashboard or monitoring applications
- Data visualization with frequent refreshes
- Batch processing where data consistency is acceptable

**Cache Behavior:**
- Cache is pre-configured for specific streams by node operators
- No automatic invalidation when new data arrives - cache refreshes periodically based on operator configuration
- When `FrozenAt` or `BaseDate` parameters are specified, cache is bypassed
- Cache date is returned allowing users to determine acceptable data freshness
- Users can contact node operators for additional cached streams or host their own node

**Performance Tips:**
```go
// 1. Use caching for repeated queries
useCache := true
result, err := stream.GetRecord(ctx, types.GetRecordInput{
    DataProvider: provider,
    StreamId:     streamId,
    UseCache:     &useCache,
})

// 2. Monitor cache hit rates (batch example)
if aggregated.CacheHitRate < 0.5 {
    log.Printf("Low cache hit rate: %.2f%%", aggregated.CacheHitRate*100)
}

// 3. Analyze cache height for data consistency
if result.Metadata.CacheHeight != nil {
    fmt.Printf("Data cached at block height: %d\n", *result.Metadata.CacheHeight)
}
```

#### Batch Operations

For multiple stream queries, leverage batch operations and cache aggregation:

```go
// Batch cache analysis
var allMetadata []types.CacheMetadata

// Perform multiple queries
for _, streamId := range streamIds {
    result, err := stream.GetRecord(ctx, types.GetRecordInput{
        DataProvider: provider,
        StreamId:     streamId,
        UseCache:     &[]bool{true}[0],
    })
    if err != nil {
        continue
    }
    allMetadata = append(allMetadata, result.Metadata)
}

// Analyze overall performance
aggregated := types.AggregateCacheMetadata(allMetadata)
fmt.Printf("Overall cache performance: %.2f%% hit rate\n", 
    aggregated.CacheHitRate*100)
```

#### Query Optimization

**Time Range Queries:**
- Use specific time ranges instead of open-ended queries when possible
- Note: `FrozenAt` parameter bypasses cache - use for consistent historical data when cache freshness is not suitable
- Consider pagination for large datasets

**Index Operations:**
- Note: `BaseDate` parameter bypasses cache - use when precise index calculations are required
- For frequently accessed base dates, consider working with node operators to ensure proper caching
- Monitor cache metadata to understand data freshness for your use case

### Best Practices

1. **Always handle errors**
2. **Use context with appropriate timeouts**
3. **Validate wallet addresses**
4. **Log permission changes**
5. **Implement retry mechanisms**
6. **Use caching strategically for improved performance**
7. **Monitor cache hit rates and data freshness**
8. **Aggregate cache metadata for batch operations**

### Considerations

- Visibility changes are blockchain transactions
- Cache metadata is always returned, even when caching is disabled
- Cache refresh intervals are configured by node operators
- Cache is bypassed when `FrozenAt` or `BaseDate` parameters are used

## Primitive Stream Interface

### Overview

Primitive streams are the foundational data sources in the TRUF.NETWORK ecosystem. They represent raw, unprocessed data points that can be used directly or as components in more complex composed streams.

### Key Characteristics

- Direct data input mechanism
- Immutable record storage

### Record Insertion

#### `InsertRecords`

```go
InsertRecords(ctx context.Context, inputs []types.InsertRecordInput) (transactions.TxHash, error)
```

Allows insertion of one or multiple records into a primitive stream.

##### Record Input Structure

```go
type InsertRecordInput struct {
	DataProvider string    // Address of the data provider
	StreamId     string    // Unique stream identifier
	EventTime    int       // Unix timestamp of the record
	Value        float64   // Numeric value of the record
}
```

##### Example Usage

```go
// Insert a single record
records := []types.InsertRecordInput{
	{
		DataProvider: myAddress,
		StreamId:     "my-economic-stream",
		EventTime:    int(time.Now().Unix()),
		Value:        105.75,  // Economic indicator value
	},
}

txHash, err := primitiveStream.InsertRecords(ctx, records)
```

### Best Practices

1. **Consistent Timestamps**

   - Use UTC timestamps
   - Handle potential time zone complexities

2. **Data Validation**

   - Validate input values before insertion

3. **Error Handling**
   - Implement retry mechanisms
   - Log insertion failures

### Performance Considerations

- Batch record insertions when possible
- For bulk ingestion of hundreds or thousands of records, use [`BulkInserter`](#bulk-insertion) — it pipelines broadcasts so admission (~50ms) becomes the rate limit instead of inclusion (~1–2s per block)

### Bulk Insertion

For high-throughput ingestion (hundreds or thousands of records), use
`BulkInserter`. It chunks records to the protocol's per-tx cap and broadcasts
each chunk fire-and-forget with a locally-cached nonce — typically reducing
ingestion time from hours to minutes for a single signer.

#### `LoadBulkInserter`

```go
inserter, err := tnClient.LoadBulkInserter(opts ...contractsapi.BulkInserterOption)
```

Returns a `*contractsapi.BulkInserter` wired to the client's primitive action,
gateway client, and signer. Requires HTTP transport.

##### Options

```go
contractsapi.WithBatchSize(n int)                  // records per tx; default 10 (protocol cap)
contractsapi.WithMaxInflight(n int)                // broadcasts queued before forced drain; default 200
contractsapi.WithMaxAttempts(n int)                // initial + retries per chunk on non-catchup transient
                                                   // errors (invalid nonce, mempool full); default 15
contractsapi.WithCatchupMaxAttempts(n int)         // initial + retries per chunk on "node is catching up"
                                                   // rejections (separate budget from above because catch-up
                                                   // events on a public RPC routinely run minutes long);
                                                   // default 20
contractsapi.WithInfraMaxAttempts(n int)           // initial + retries per chunk on pre-broadcast infra errors
                                                   // ("no available backend", "connection refused",
                                                   // "no such host"); reuses retryBackoff for inter-attempt
                                                   // sleep. Mid-request errors (EOF, connection reset, context
                                                   // deadline) deliberately stay fatal — they may have fired
                                                   // post-admit and retrying risks duplicate inserts.
                                                   // Default: 10 (90s wait per chunk before bubbling up)
contractsapi.WithRetryBackoff(d time.Duration)     // base backoff for invalid-nonce / mempool-full;
                                                   // actual delay = backoff * (attempt + 1); default 2s
contractsapi.WithCatchupBackoff(d time.Duration)   // base backoff when the backend rejects with "node is
                                                   // catching up"; actual delay = backoff * (attempt + 1).
                                                   // With default 15s and CatchupMaxAttempts=20, the loop
                                                   // does 20 attempts with 19 backoffs (the last attempt
                                                   // fails without sleeping), so worst-case wait per chunk
                                                   // is 15+30+...+285s ≈ 47.5 min; default 15s
contractsapi.WithProgressLogEveryN(n int)          // emit INFO progress line every N chunks (chunks done /
                                                   // total, rows done, elapsed, chunks/sec, ETA);
                                                   // 0 disables; default 0
contractsapi.WithWaitInterval(d time.Duration)     // polling interval for WaitTx during drain; default 1s
contractsapi.WithLogger(log.Logger)                // structured logger; default discard
```

#### `InsertAll`

```go
hashes, err := inserter.InsertAll(ctx, inputs []types.InsertRecordInput) ([]kwiltypes.Hash, error)
```

Chunks `inputs` by `batchSize`, broadcasts each chunk pipelined (no wait
between broadcasts), and drains the inflight queue every `maxInflight` plus
once at the end. Returns hashes in submission order.

##### Example

```go
inserter, err := tnClient.LoadBulkInserter()
if err != nil { /* ... */ }

inputs := []types.InsertRecordInput{
    {DataProvider: addr, StreamId: streamID, EventTime: 1700000000, Value: 1.5},
    // ... thousands more
}

hashes, err := inserter.InsertAll(ctx, inputs)
if err != nil {
    var bie *contractsapi.BulkInsertError
    if errors.As(err, &bie) {
        if bie.DrainFailure {
            // All broadcasts succeeded; only WaitTx failed.
            // hashes contains every submitted tx — investigate or poll later.
        } else if len(hashes) > bie.FailedChunkIndex {
            // The tx for chunk bie.FailedChunkIndex was included with a
            // non-OK result code. hashes[bie.FailedChunkIndex+1:] were
            // broadcast but not checked: wait for each and resend only
            // the chunks that did not succeed.
        } else {
            // Broadcast failed at chunk bie.FailedChunkIndex.
            // Resume from inputs[bie.FailedChunkIndex*batchSize:].
        }
    }
}
```

##### Constraints

- **One BulkInserter per signer key.** The cache is per-instance; concurrent
  inserters from the same signer will collide on nonces because the mempool
  admits transactions strictly in nonce order
  (`kwil-db/node/txapp/mempool.go:180-204`).
- **Sequential per signer, not concurrent.** Out-of-order HTTP arrival from
  one signer triggers `ErrInvalidNonce` rejections; the helper is
  single-threaded by design.
- **Different signers are independent.** Per-signer nonces are independent, so
  multiple BulkInserters with different keys run safely in parallel.

##### Error semantics

`BulkInsertError` covers three cases: a chunk whose broadcast failed, a chunk
whose transaction was included with a non-OK result code, and a drain whose
`WaitTx` failed:

```go
type BulkInsertError struct {
    FailedChunkIndex int   // for broadcast failures and failed txs: the chunk that failed
                           // for drain failures: total chunks broadcast
    DrainFailure     bool  // true if all broadcasts succeeded but WaitTx failed
    LastError        error
}
```

`Unwrap()` exposes the underlying error, so `errors.Is(err, kwiltypes.ErrInvalidNonce)` works.

A transaction that is included in a block but fails when it runs is a chunk
failure, not a drain failure. `WaitTx` returns no error for it, so the drain
step checks `Result.Code` and returns a `BulkInsertError` with
`DrainFailure: false`, `FailedChunkIndex` set to that chunk, and the code and
`Result.Log` in `LastError`. `hashes[FailedChunkIndex]` is the failed
transaction, so `len(hashes) > FailedChunkIndex`; after a broadcast failure,
`len(hashes) == FailedChunkIndex`.

The drain stops at the failed transaction, so the chunks after it in the same
drain window (up to `maxInflight - 1` of them) were broadcast but not checked,
and may have succeeded. Resuming from `FailedChunkIndex` sends them again, and
`insert_records` then inserts their records a second time and charges the
write fee again. Wait for each of `hashes[FailedChunkIndex+1:]`, check its
`Result.Code`, and resend only the chunks that did not succeed.

##### Reference

- Source: [`core/contractsapi/bulk_inserter.go`](../core/contractsapi/bulk_inserter.go)
- Working example: [`examples/bulk_insert_example`](../examples/bulk_insert_example)
- Mirrors the cached-nonce pattern from `node/extensions/tn_attestation/extension.go`
  (kwilteam/node#1356) which solves the same problem on the node side for the
  attestation submitter.

## Composed Stream Interface

### Overview

The Composed Stream interface provides advanced capabilities for creating and managing aggregated data streams in the TRUF.NETWORK ecosystem.

### Taxonomy Concept

A taxonomy defines how multiple primitive or composed streams are combined to create a new, more complex stream. Key components include:

- **Parent Stream**: The new composed stream being created
- **Child Streams**: Source streams used for aggregation
- **Weights**: Relative importance of each child stream

#### Taxonomy Example

```go
taxonomy := types.Taxonomy{
	ParentStream: composedStreamLocator,
	TaxonomyItems: []types.TaxonomyItem{
		{
			ChildStream: primitiveStream1Locator,
			Weight:      0.6,  // 60% contribution
		},
		{
			ChildStream: primitiveStream2Locator,
			Weight:      0.4,  // 40% contribution
		},
	},
	StartDate: &startTimestamp,
}
```

### Methods

#### `DescribeTaxonomies` 🔍

```go
DescribeTaxonomies(ctx context.Context, params types.DescribeTaxonomiesParams) (types.Taxonomy, error)
```

Retrieves the current taxonomy configuration for a composed stream. This is the key method for discovering how composed streams aggregate their child streams.

**Parameters:**

- `ctx`: Operation context
- `params`: Taxonomy description parameters
  - `Stream`: Stream locator (identifies the composed stream)
  - `LatestVersion`: Flag to return only the most recent taxonomy version

**Returns:**

- A `types.Taxonomy` containing:
  - `ParentStream`: The stream from `params.Stream`
  - `TaxonomyItems`: List of `TaxonomyItem` objects, each with:
    - `ChildStream`: Locator of the child stream
    - `Weight`: Weight/contribution of the child stream
  - `StartDate`, `CreatedAt`, `GroupSequence`: Read from the first row the node returns
- Error if retrieval fails

**Example Usage:**
```go
// Get the latest taxonomy for a composed stream
params := types.DescribeTaxonomiesParams{
    Stream:        tnClient.OwnStreamLocator(composedStreamId),
    LatestVersion: true,
}
taxonomy, err := composedActions.DescribeTaxonomies(ctx, params)
if err != nil {
    log.Printf("Failed to describe taxonomies: %v", err)
    return
}

fmt.Printf("Taxonomy for stream %s:\n", composedStreamId.String())
for _, item := range taxonomy.TaxonomyItems {
    fmt.Printf("  Child: %s (Weight: %.2f)\n", 
        item.ChildStream.StreamId.String(), item.Weight)
}
```

#### `InsertTaxonomy`

```go
InsertTaxonomy(ctx context.Context, taxonomies types.Taxonomy) (kwiltypes.Hash, error)
```

Adds a new taxonomy version to a composed stream through the node action `insert_taxonomy`. Each call starts a new group sequence for the parent stream. The Python SDK names this operation `set_taxonomy` and the JavaScript SDK names it `setTaxonomy`.

**Parameters:**

- `ctx`: Operation context
- `taxonomies`: a `types.Taxonomy` (see the example above)
  - `ParentStream`: Locator of the composed stream
  - `TaxonomyItems`: Child stream locators and their weights
  - `StartDate`: Optional Unix time the version applies from; the SDK sends 0 when it is nil

**Returns:**

- Transaction hash
- Error if setting taxonomy fails

### Best Practices

1. Carefully design taxonomy weights

### Error Handling

Always check for errors when working with composed streams:

- Validate taxonomy before setting
- Handle potential child stream access issues
- Manage weight distribution carefully

### Example Usage

```go
// Create a composed stream aggregating market sentiment and economic indicators
composedStreamId := util.GenerateStreamId("market-composite-index")
err := tnClient.DeployStream(ctx, composedStreamId, types.StreamTypeComposed)

composedActions, err := tnClient.LoadComposedActions()
taxonomyTx, err := composedActions.InsertTaxonomy(ctx, types.Taxonomy{
	ParentStream: tnClient.OwnStreamLocator(composedStreamId),
	TaxonomyItems: []types.TaxonomyItem{
		{
			ChildStream: sentimentStreamLocator,
			Weight:      0.6,
		},
		{
			ChildStream: economicIndicatorLocator,
			Weight:      0.4,
		},
	},
})
```

## Transaction Actions Interface

### Overview

The Transaction Actions Interface provides methods for querying transaction history, fees, and distributions from the TRUF.NETWORK ledger. This interface is essential for auditing, analytics, and tracking fee distributions across the network.

### Key Features

- Query detailed transaction information by hash
- List transactions by wallet with flexible filtering
- Track fee distributions to validators and proposers
- Pagination support for large result sets
- Filter by transaction type (paid, received, or both)

### Initialization

#### `LoadTransactionActions`

```go
func (c *Client) LoadTransactionActions() (*contractsapi.TransactionActions, error)
```

Initializes the transaction actions interface for querying transaction data.

**Returns:**
- `*TransactionActions`: Interface for transaction queries
- `error`: Error if initialization fails

**Example:**
```go
txActions, err := client.LoadTransactionActions()
if err != nil {
    log.Fatalf("Failed to load transaction actions: %v", err)
}
```

### Core Methods

#### `GetTransactionEvent`

```go
func (a *TransactionActions) GetTransactionEvent(
    ctx context.Context,
    input types.GetTransactionEventInput,
) (*types.TransactionEvent, error)
```

Retrieves detailed information about a specific transaction by its hash.

**Parameters:**
- `ctx`: Context for the operation
- `input`: Input containing:
  - `TxID`: Transaction hash (with or without `0x` prefix)

**Returns:**
- `*TransactionEvent`: Complete transaction details including:
  - `TxID`: Transaction hash (0x-prefixed)
  - `BlockHeight`: Block number where transaction was included
  - `Method`: Method name (e.g., "deployStream", "insertRecords")
  - `Caller`: Ethereum address of the caller (lowercase, 0x-prefixed)
  - `FeeAmount`: Total fee amount as string (handles large numbers)
  - `FeeRecipient`: Primary fee recipient address (nullable)
  - `Metadata`: Optional metadata JSON (nullable)
  - `FeeDistributions`: Array of fee distributions showing who received what amount
- `error`: Error if query fails or transaction not found

**Example:**
```go
txEvent, err := txActions.GetTransactionEvent(ctx, types.GetTransactionEventInput{
    TxID: "0xabcdef123456...",
})
if err != nil {
    log.Fatalf("Failed to get transaction: %v", err)
}

fmt.Printf("Method: %s\n", txEvent.Method)
fmt.Printf("Caller: %s\n", txEvent.Caller)
fmt.Printf("Fee: %s wei\n", txEvent.FeeAmount)
fmt.Printf("Block: %d\n", txEvent.BlockHeight)

// Check fee distributions
for _, dist := range txEvent.FeeDistributions {
    fmt.Printf("  → %s: %s wei\n", dist.Recipient, dist.Amount)
}
```

#### `ListTransactionFees`

```go
func (a *TransactionActions) ListTransactionFees(
    ctx context.Context,
    input types.ListTransactionFeesInput,
) ([]types.TransactionFeeEntry, error)
```

Lists transactions filtered by wallet address and mode, with pagination support.

**Parameters:**
- `ctx`: Context for the operation
- `input`: Input containing:
  - `Wallet`: Ethereum address to query (required)
  - `Mode`: Filter mode - one of:
    - `types.TransactionFeeModePaid`: Transactions where wallet paid fees
    - `types.TransactionFeeModeReceived`: Transactions where wallet received fee distributions
    - `types.TransactionFeeModeBoth`: All transactions involving the wallet
  - `Limit`: Maximum results to return (optional, default: 20, max: 1000)
  - `Offset`: Pagination offset (optional, default: 0)

**Returns:**
- `[]TransactionFeeEntry`: Array of transaction entries, each containing:
  - `TxID`: Transaction hash
  - `BlockHeight`: Block number
  - `Method`: Method name
  - `Caller`: Caller address
  - `TotalFee`: Total fee amount
  - `FeeRecipient`: Primary recipient (nullable)
  - `Metadata`: Optional metadata (nullable)
  - `DistributionSequence`: Distribution index (for multiple distributions)
  - `DistributionRecipient`: Recipient address for this distribution (nullable)
  - `DistributionAmount`: Amount for this distribution (nullable)
- `error`: Error if query fails

**Note:** This method returns one row per fee distribution. If a transaction has multiple distributions, it will appear multiple times with different `DistributionSequence` values.

**Example - List Fees Paid:**
```go
wallet := client.Address().Address()
limit := 10

entries, err := txActions.ListTransactionFees(ctx, types.ListTransactionFeesInput{
    Wallet: wallet,
    Mode:   types.TransactionFeeModePaid,
    Limit:  &limit,
})
if err != nil {
    log.Fatalf("Failed to list fees: %v", err)
}

for _, entry := range entries {
    fmt.Printf("%s: %s wei (block %d)\n",
        entry.Method, entry.TotalFee, entry.BlockHeight)
}
```

**Example - Pagination:**
```go
limit := 20
offset := 0

// Get first page
page1, err := txActions.ListTransactionFees(ctx, types.ListTransactionFeesInput{
    Wallet: wallet,
    Mode:   types.TransactionFeeModeBoth,
    Limit:  &limit,
    Offset: &offset,
})

// Get second page
offset = 20
page2, err := txActions.ListTransactionFees(ctx, types.ListTransactionFeesInput{
    Wallet: wallet,
    Mode:   types.TransactionFeeModeBoth,
    Limit:  &limit,
    Offset: &offset,
})
```

**Example - Fees Received:**
```go
// Track fee distributions received by a validator
entries, err := txActions.ListTransactionFees(ctx, types.ListTransactionFeesInput{
    Wallet: validatorAddress,
    Mode:   types.TransactionFeeModeReceived,
    Limit:  &limit,
})

totalReceived := big.NewInt(0)
for _, entry := range entries {
    if entry.DistributionAmount != nil {
        amount, _ := new(big.Int).SetString(*entry.DistributionAmount, 10)
        totalReceived.Add(totalReceived, amount)
    }
}
fmt.Printf("Total fees received: %s wei\n", totalReceived.String())
```

### Types

#### `TransactionEvent`

```go
type TransactionEvent struct {
    TxID             string
    BlockHeight      int64
    Method           string
    Caller           string
    FeeAmount        string
    FeeRecipient     *string
    Metadata         *string
    FeeDistributions []FeeDistribution
}
```

#### `FeeDistribution`

```go
type FeeDistribution struct {
    Recipient string `json:"recipient"`
    Amount    string `json:"amount"`
}
```

#### `TransactionFeeEntry`

```go
type TransactionFeeEntry struct {
    TxID                   string
    BlockHeight            int64
    Method                 string
    Caller                 string
    TotalFee               string
    FeeRecipient           *string
    Metadata               *string
    DistributionSequence   int
    DistributionRecipient  *string
    DistributionAmount     *string
}
```

#### `TransactionFeeMode`

```go
type TransactionFeeMode string

const (
    TransactionFeeModePaid     TransactionFeeMode = "paid"
    TransactionFeeModeReceived TransactionFeeMode = "received"
    TransactionFeeModeBoth     TransactionFeeMode = "both"
)
```

### Use Cases

#### Auditing: Track Monthly Spending

```go
// Calculate total fees paid by wallet in last 30 days
entries, err := txActions.ListTransactionFees(ctx, types.ListTransactionFeesInput{
    Wallet: myWallet,
    Mode:   types.TransactionFeeModePaid,
})

totalSpent := big.NewInt(0)
for _, entry := range entries {
    amount, _ := new(big.Int).SetString(entry.TotalFee, 10)
    totalSpent.Add(totalSpent, amount)
}

fmt.Printf("Total spent: %s wei\n", totalSpent.String())
```

#### Analytics: Transaction Patterns

```go
// Analyze transaction types and their costs
methodCounts := make(map[string]int)
methodCosts := make(map[string]*big.Int)

entries, err := txActions.ListTransactionFees(ctx, types.ListTransactionFeesInput{
    Wallet: myWallet,
    Mode:   types.TransactionFeeModePaid,
})

for _, entry := range entries {
    methodCounts[entry.Method]++

    if _, ok := methodCosts[entry.Method]; !ok {
        methodCosts[entry.Method] = big.NewInt(0)
    }

    amount, _ := new(big.Int).SetString(entry.TotalFee, 10)
    methodCosts[entry.Method].Add(methodCosts[entry.Method], amount)
}

for method, count := range methodCounts {
    avgCost := new(big.Int).Div(methodCosts[method], big.NewInt(int64(count)))
    fmt.Printf("%s: %d calls, avg cost %s wei\n", method, count, avgCost.String())
}
```

#### Fee Distribution Tracking

```go
// Monitor where your fees are going
txEvent, err := txActions.GetTransactionEvent(ctx, types.GetTransactionEventInput{
    TxID: deployTxHash,
})

fmt.Printf("Transaction: %s\n", txEvent.TxID)
fmt.Printf("Total Fee: %s wei\n", txEvent.FeeAmount)
fmt.Println("\nFee Distributions:")

for i, dist := range txEvent.FeeDistributions {
    fmt.Printf("  %d. %s: %s wei\n", i+1, dist.Recipient, dist.Amount)
}
```

### Best Practices

1. **Error Handling**: Always check for errors, especially for transaction not found
   ```go
   txEvent, err := txActions.GetTransactionEvent(ctx, input)
   if err != nil {
       if strings.Contains(err.Error(), "not found") {
           // Handle missing transaction
       }
       return err
   }
   ```

2. **Pagination**: Use reasonable page sizes to avoid overwhelming the API
   ```go
   limit := 100 // Good balance between API calls and memory
   ```

3. **Large Numbers**: Use `big.Int` for fee calculations to avoid overflow
   ```go
   amount, ok := new(big.Int).SetString(entry.TotalFee, 10)
   if !ok {
       return fmt.Errorf("invalid fee amount: %s", entry.TotalFee)
   }
   ```

4. **Context Timeout**: Set reasonable timeouts for large queries
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
   defer cancel()
   ```

### Error Handling

Common errors and how to handle them:

```go
entries, err := txActions.ListTransactionFees(ctx, input)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "invalid wallet"):
        // Handle invalid wallet address
    case strings.Contains(err.Error(), "invalid mode"):
        // Handle invalid mode value
    case strings.Contains(err.Error(), "limit"):
        // Handle limit out of range
    default:
        // Handle other errors
    }
}
```

## Outcome Markets

Requires node v2.6.8 (migration 063).

A market on an outcome action (ids 13 to 16) always ends. Each action answers
YES, NO or INVALID. A capture taken at or after block time `timestamp + window`
that finds no qualifying record answers INVALID, and the market is refunded:
every YES and NO share is paid $0.50, every open bid is refunded at its locked
price, and no fee is taken. The rule applies at capture time: a record written
after the deadline but before the first capture still decides the market, so a
late print does not guarantee a refund.

| ID | Action | Args, in order | YES when |
|----|--------|----------------|----------|
| 13 | `index_change_in_range_v2` | data_provider, stream_id, timestamp, window, tolerance, time_interval, min_change, max_change | `min_change <= change % < max_change` |
| 14 | `price_above_threshold_v2` | data_provider, stream_id, timestamp, window, tolerance, threshold | `value > threshold` |
| 15 | `price_below_threshold_v2` | data_provider, stream_id, timestamp, window, tolerance, threshold | `value < threshold` |
| 16 | `value_in_range_v2` | data_provider, stream_id, timestamp, window, tolerance, min_value, max_value | `min_value <= value < max_value` |

These actions take no `frozen_at` and no `base_time`. A nil bound on 13 or 16 is
an open tail; both nil is refused. Unlike `value_in_range` (id 8), the range of
`value_in_range_v2` is half-open, so a set of buckets tiles the line and exactly
one settles YES.

Which records are read:

- 14, 15 and 16 read the latest record stamped in `[timestamp - tolerance, timestamp]`.
- 13 reads the first record stamped in `[timestamp, timestamp + tolerance]` as the
  current value, and the record nearest `current - time_interval`, at most
  `tolerance` away, as the prior. A zero prior is INVALID.
- Before block time `timestamp` a capture waits. With no record it keeps waiting
  until block time `timestamp + window`; a capture from then on that still finds
  no record answers INVALID.
- Only primitive streams can be read; `create_market` refuses a composed stream.

### Bounds

`Validate()` on each input type applies the node's checks, and never stricter
ones:

| Field | Rule |
|-------|------|
| `DataProvider` | `0x` (or `0X`) and 40 hex characters; the builders lowercase it |
| `StreamID` | exactly 32 characters |
| `Timestamp` | `>= 0`. The node also refuses one more than 10 years past the block time, which only it can check |
| `Window` | `0 < Window <= types.OutcomeMaxSpanSeconds` (315360000, 10 years) |
| `Tolerance` | `0 <= Tolerance <= types.OutcomeMaxToleranceSeconds` (3888000, 45 days), and `Window >= Tolerance` |
| `TimeInterval` (13) | `0 < TimeInterval <= types.OutcomeMaxSpanSeconds` and `2 * Tolerance < TimeInterval` |
| `Threshold` (14, 15) | required, a number; `NaN` is refused |
| bounds (13, 16) | not both nil; `""` is refused (use nil for an open tail); `NaN` is refused; `min < max`, compared as NUMERIC(36,18), so `"2.0"` and `"2"` are equal |

### Defaults

| Series | Actions | `timestamp` | `tolerance` | `window` | `time_interval` |
|--------|---------|-------------|-------------|----------|-----------------|
| Month-start series (CPI, PCE), year over year | 13 | the data month start | 172800 (2 days) | 7776000 (90 days) | 31536000 |
| Daily ladders | 14 to 16 | the market's reference time | 86400 (1 day) | 259200 (3 days) | |
| EPS level markets | 14 to 16 | after the stamp (the settle time) | 1728000 (20 days) | 1728000 | |

Strike every bucket of a ladder with `value_in_range_v2`, the two outer ones
with open tails. A top bucket on `price_above_threshold_v2` would pay nothing
when the value lands exactly on its strike: the bucket below it stops short of
the strike, and the top one needs a value above it.

### Creating a market

Each action has a create method on `*contractsapi.OrderBook` and a builder that
returns the `query_components` without sending anything:

```go
func (o *OrderBook) CreateIndexChangeInRangeV2Market(ctx context.Context, input CreateIndexChangeInRangeV2MarketInput, opts ...kwilClientType.TxOpt) (kwiltypes.Hash, error)
func (o *OrderBook) CreatePriceAboveThresholdV2Market(ctx context.Context, input CreatePriceAboveThresholdV2MarketInput, opts ...kwilClientType.TxOpt) (kwiltypes.Hash, error)
func (o *OrderBook) CreatePriceBelowThresholdV2Market(ctx context.Context, input CreatePriceBelowThresholdV2MarketInput, opts ...kwilClientType.TxOpt) (kwiltypes.Hash, error)
func (o *OrderBook) CreateValueInRangeV2Market(ctx context.Context, input CreateValueInRangeV2MarketInput, opts ...kwilClientType.TxOpt) (kwiltypes.Hash, error)

func BuildIndexChangeInRangeV2QueryComponents(input types.IndexChangeInRangeV2Input) ([]byte, error)
func BuildPriceAboveThresholdV2QueryComponents(input types.PriceAboveThresholdV2Input) ([]byte, error)
func BuildPriceBelowThresholdV2QueryComponents(input types.PriceBelowThresholdV2Input) ([]byte, error)
func BuildValueInRangeV2QueryComponents(input types.ValueInRangeV2Input) ([]byte, error)
```

The create inputs carry the query fields (`DataProvider`, `StreamID`,
`Timestamp`, `Window`, `Tolerance`, then `TimeInterval`, `MinChange`,
`MaxChange` for 13, `Threshold` for 14 and 15, `MinValue`, `MaxValue` for 16)
and the market fields (`Bridge`, `SettleTime`, `MaxSpread`, `MinOrderSize`).
`MinOrderSize` (`min_order_size`) must be at least 1. The node stores it with
the market and returns it from the market reads, but does not enforce it on
orders: no order action compares an order's amount to it.

The args are encoded as the action declares them: INT8 for the four time
fields, NUMERIC(36,18) for thresholds and bounds, and NULL for an open tail. The
data provider is lowercased in the args, as every SDK does for these actions, so
one question has one market hash. `core/contractsapi/testdata/outcome_v2_golden.json`
holds the exact bytes of one example per action.

**Example:** the buckets of a year-over-year CPI ladder.

```go
orderBook, err := client.LoadOrderBook()
if err != nil {
    log.Fatal(err)
}
// The create helpers hang off the concrete type.
book := orderBook.(*contractsapi.OrderBook)

// The current data month. Its print is due in the middle of next month, and
// create_market refuses a settle time that has already passed.
now := time.Now().UTC()
monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
settleTime := monthStart.AddDate(0, 1, 17).Unix() // the 18th of next month

ptr := func(s string) *string { return &s }
strikes := []*string{nil, ptr("2"), ptr("2.5"), ptr("3"), nil}
for i := 0; i+1 < len(strikes); i++ {
    txHash, err := book.CreateIndexChangeInRangeV2Market(ctx,
        contractsapi.CreateIndexChangeInRangeV2MarketInput{
            DataProvider: dataProvider, // the stream owner's 0x address
            StreamID:     "stcpiyoy000000000000000000000000",
            Timestamp:    monthStart.Unix(), // the data month start
            Window:       7776000,
            Tolerance:    172800,
            TimeInterval: 31536000,
            MinChange:    strikes[i],   // nil: open below
            MaxChange:    strikes[i+1], // nil: open above
            Bridge:       "eth_usdc",
            SettleTime:   settleTime, // after the month's print is due
            MaxSpread:    5,
            MinOrderSize: 20,
        })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(txHash)
}
```

### Reading the result: `ParseOutcomeResult`

```go
func ParseOutcomeResult(payload []byte) (outcome int, actionID uint16, err error)
```

Reads a signed attestation of an outcome action (the canonical payload, without
the 65-byte signature). The result is one row whose value is `1e18`, `0` or
`-1e18`; `outcome` is `contractsapi.OutcomeYes` (1), `contractsapi.OutcomeNo`
(0) or `contractsapi.OutcomeInvalid` (-1). Any other value, any number of rows
other than one, and any action id other than 13 to 16 is an error.

`ParseBooleanResult` refuses ids 13 to 16, since a boolean cannot carry
INVALID. `ParseAttestationPayload` reads them like any numeric result: the value
column is `"1"`, `"0"` or `"-1"`.

```go
outcome, actionID, err := contractsapi.ParseOutcomeResult(canonicalPayload)
if err != nil {
    log.Fatal(err)
}
switch outcome {
case contractsapi.OutcomeYes:
    fmt.Println(actionID, "YES")
case contractsapi.OutcomeNo:
    fmt.Println(actionID, "NO")
case contractsapi.OutcomeInvalid:
    fmt.Println(actionID, "INVALID: the market is refunded")
}
```

### Refunded markets

A market that settled with no winner has `Settled == true` and
`WinningOutcome == nil`. `MarketInfo.Refunded()` and `MarketSummary.Refunded()`
report exactly that. `WinningOutcome == nil` alone does not mean unsettled.
A refunded market pays no fees, so `GetDistributionSummary` returns nil for it
for good.

| `Settled` | `WinningOutcome` | Meaning |
|-----------|------------------|---------|
| `false` | `nil` | not settled |
| `true` | `true` / `false` | YES / NO won |
| `true` | `nil` | refunded: every share paid $0.50, open bids refunded at their locked price |

### Registry

`types.IsOutcomeAction(name)` and `types.IsOutcomeActionID(id)` report the
outcome actions, and `ActionInfo.IsOutcome` marks them in `ActionRegistry`. They
have `IsBinary == false`, so `IsBinaryAction` and `IsBinaryActionID` keep
answering for ids 6 to 9 and 12 only.

---

## Prediction Market Data Decoding

The `contractsapi` package provides high-level utilities for decoding prediction market query components. This is essential for extracting market types (above, below, between) and threshold values from `marketInfo.QueryComponents`.

### Core Methods

#### `DecodeMarketData`

Decodes ABI-encoded `query_components` into a structured `MarketData` object.

**Signature:**
```go
func DecodeMarketData(encoded []byte) (*MarketData, error)
```

**Parameters:**
- `encoded` ([]byte): The `QueryComponents` field from a `MarketInfo` object.

**Returns:**
- `*MarketData`: Structured market information.
- `error`: Error if decoding fails.

**Example:**
```go
import "github.com/trufnetwork/sdk-go/core/contractsapi"

// market.QueryComponents is []byte from the node
data, err := contractsapi.DecodeMarketData(market.QueryComponents)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Type: %s\n", data.Type)             // e.g. "above"
fmt.Printf("Thresholds: %v\n", data.Thresholds) // e.g. ["100000"]
```

---

#### `DecodeActionArgs`

Decodes Kwil-native canonical bytes back into a slice of action arguments.

**Signature:**
```go
func DecodeActionArgs(data []byte) ([]any, error) {
```

**Example:**
```go
args, err := contractsapi.DecodeActionArgs(argsBytes)
for i, arg := range args {
    fmt.Printf("Arg %d: %v (Type: %T)\n", i, arg, arg)
}
```

### Types

#### `MarketData`

```go
type MarketData struct {
    DataProvider string   `json:"data_provider"`
    StreamID     string   `json:"stream_id"`
    ActionID     string   `json:"action_id"`
    Type         string   `json:"type"`       // "above", "below", "between", "equals", "change_between", "range" or "unknown"
    Thresholds   []string `json:"thresholds"` // Formatted numeric values as strings
    Timestamp    *int64   `json:"timestamp"`  // Query observation time, unix seconds
    FrozenAt     *int64   `json:"frozen_at"`  // Pinned block height; nil means latest
    BaseTime     *int64   `json:"base_time"`     // index_change_in_range only; nil means the stream's default base
    TimeInterval *int64   `json:"time_interval"` // "change_between" only, seconds; e.g. 31536000 for YoY
    Window       *int64   `json:"window"`        // outcome actions (ids 13-16) only, seconds
    Tolerance    *int64   `json:"tolerance"`     // outcome actions (ids 13-16) only, seconds
}
```

`Thresholds` holds one entry per strike slot the action declares, in order. A
`"change_between"` or `"range"` market may strike an open tail, which reads back
as an **empty string in place** rather than as a shorter slice — so
`["", "2.000000000000000000"]` is "below 2%", and dropping the empty entry would
slide the surviving bound into the wrong slot.

`BaseTime` and `TimeInterval` are `nil` for every type except `"change_between"`,
which is the only action carrying arguments that change the question without
changing a strike. `index_change_in_range_v2` has no base time, so its
`BaseTime` is `nil`.

The outcome actions (see [Outcome Markets](#outcome-markets)) reuse the types
whose rule they share, and `ActionID` tells them apart from the v1 actions:

| Action | `Type` | `Thresholds` |
|--------|--------|--------------|
| `price_above_threshold_v2` (14) | `"above"` | `[threshold]` |
| `price_below_threshold_v2` (15) | `"below"` | `[threshold]` |
| `value_in_range_v2` (16) | `"range"` | `[min_value, max_value]`, `""` for an open tail |
| `index_change_in_range_v2` (13) | `"change_between"` | `[min_change, max_change]`, `""` for an open tail |

`"range"` is new because its bounds are half-open and may be open, while
`"between"` (id 8) is inclusive at both ends and always has two numbers. For
these actions `Window` and `Tolerance` are set, `FrozenAt` and `BaseTime` are
`nil`, and `TimeInterval` is set for id 13. For every other action `Window` and
`Tolerance` are `nil`. A market whose args are not exactly the count its action
declares decodes with `Timestamp`, `Window`, `Tolerance` and `Thresholds` empty.

---

## Consolidated Order Books

`GetMarketDepth` returns one outcome's ladder, but a binary market's two books
are two views of one position and the matching engine fills across them. A
resting SELL NO at 93c is a standing **bid** for YES at 7c: a trader hits it by
**selling** YES, both sides sell, and the chain burns the share pair. Read only
the YES book and that quote is invisible.

### `OrderBook.GetFullMarketDepth`

Returns aggregated volume per price level for **both** outcomes, from one read.

**Signature:**
```go
func (o *OrderBook) GetFullMarketDepth(
    ctx context.Context, input types.GetFullMarketDepthInput,
) ([]types.FullDepthLevel, error)
```

**Parameters:**
- `input.QueryID` (int): the market to read.

Same aggregation as `GetMarketDepth`, for the whole market instead of one
outcome, with each level tagged by the outcome it rests on. Rows arrive YES first
then NO, price ascending within each.

One statement means one snapshot. Anything comparing the two outcomes to each
other wants this rather than two `GetMarketDepth` calls, because between two
calls an order can land on one side and not the other.

**Example:**
```go
depth, err := orderBook.GetFullMarketDepth(ctx, types.GetFullMarketDepthInput{QueryID: 419})
if err != nil {
    return err
}
for _, level := range depth {
    side := "NO"
    if level.Outcome {
        side = "YES"
    }
    fmt.Printf("%s %dc: %d buy, %d sell\n", side, level.Price, level.BuyVolume, level.SellVolume)
}
```

`GetMarketDepth` is unchanged and stays the right call when you want one
outcome — a depth chart, a market-making bot quoting one side.

### `OrderBook.GetConsolidatedOrderBook`

Returns one outcome's book with the opposite outcome's quotes folded in.

**Signature:**
```go
func (o *OrderBook) GetConsolidatedOrderBook(
    ctx context.Context, input types.GetConsolidatedOrderBookInput,
) (*forecast.ConsolidatedOrderBook, error)
```

**Parameters:**
- `input.QueryID` (int): the market to read.
- `input.Outcome` (bool): the outcome to frame prices in, true=YES. The
  NO-framed book is the YES-framed book reflected, so one call answers either
  tab.

In the YES frame:

```text
consolidated bids = YES bids + (100 - p for every NO ask)
consolidated asks = YES asks + (100 - p for every NO bid)
```

The sides swap. A NO ask arrives as a YES bid, because hitting it means both
parties sell and the share pair burns; hitting a consolidated ask means both buy
and a pair mints.

**Example:**
```go
book, err := orderBook.GetConsolidatedOrderBook(ctx, types.GetConsolidatedOrderBookInput{
    QueryID: 419, Outcome: true,
})
if err != nil {
    return err
}
for _, level := range book.Asks {
    fmt.Printf("%.0fc: %.0f shares (%.0f direct, %.0f mint)\n",
        level.Price, level.Total, level.Native, level.Inverse)
}
```

**This is not a sweepable ladder.** A direct same-outcome match crosses prices,
but mint and burn fire only when the two prices sum to exactly 100. So one order
fills every native level past its limit plus exactly **one** inverse level.
Walking these levels the way you would walk `GetMarketDepth` quotes fills the
chain will not produce, which is why each level keeps `Native` and `Inverse`
separate rather than only their sum.

A consolidated book can also sit crossed indefinitely, which `IsCrossed` reports:
a YES bid at 61 against a NO bid at 45 shows a bid at 61 over an ask at 55, and
61 + 45 is not 100 so nothing matches. Render it rather than treating it as bad
data.

Costs one `get_full_market_depth` read, so both sides are one snapshot of the
chain and `IsCrossed` describes a state the book was really in. This used to take
two `get_market_depth` calls, where an order landing between them could make the
stitched ladder read as crossed when neither height was. Requires a node carrying
`get_full_market_depth`.

### `forecast.ReflectConsolidatedBook`

Returns the same market in the opposite outcome's frame, with no second chain
read.

**Signature:**
```go
func ReflectConsolidatedBook(book ConsolidatedOrderBook) ConsolidatedOrderBook
```

Both outcome views come from one `get_full_market_depth` response, so the
opposite view is an exact reflection rather than new information: prices
complement to 100, bids and asks swap, and native and inverse volume swap with
them, because a resting order belongs to the other outcome once the frame flips.

**Example:**
```go
yes, err := orderBook.GetConsolidatedOrderBook(ctx, types.GetConsolidatedOrderBookInput{
    QueryID: 419, Outcome: true,
})
if err != nil {
    return err
}
no := forecast.ReflectConsolidatedBook(yes)
```

Anything rendering both outcomes wants this rather than a second
`GetConsolidatedOrderBook` call. It halves the round trips, and it removes the
chance of stitching two different moments of the chain into one view.

### Quoting a fill

`forecast.QuoteConsolidatedBuy` and `forecast.QuoteConsolidatedSell` answer what
an order of a given size will actually do against a consolidated ladder, so no
caller has to re-derive the matching rules.

**Signatures:**
```go
func QuoteConsolidatedBuy(levels []ConsolidatedLevel, shares float64) ConsolidatedBuyQuote
func QuoteConsolidatedSell(levels []ConsolidatedLevel, shares float64) ConsolidatedSellQuote

func QuoteConsolidatedBuyAtPrice(levels []ConsolidatedLevel, shares, limit float64) ConsolidatedBuyQuote
func QuoteConsolidatedSellAtPrice(levels []ConsolidatedLevel, shares, limit float64) ConsolidatedSellQuote
```

Pass `book.Asks` to buy and `book.Bids` to sell.

**Example:**
```go
quote := forecast.QuoteConsolidatedBuy(book.Asks, 700)
fmt.Printf("submit %0.fc for %.0f shares, $%.2f\n",
    quote.LimitPrice, quote.FilledShares, quote.EstimatedTotalCost)
for _, fill := range quote.Fills {
    fmt.Printf("  %.0f @ %.0fc by %s\n", fill.Shares, fill.Price, fill.Path)
}
```

Three things the returned quote makes explicit, each of which a hand-rolled
ladder walk gets wrong:

- **`AvailableShares` is not the ladder's total.** It is the most any single
  order can take, which is smaller whenever inverse volume rests at more than
  one price. A ladder summing to 350 can cap one order at 200.
- **Fillable size is not monotonic in the limit price.** Raising the limit can
  lose the inverse level the fill was counting on, so the model evaluates every
  candidate price instead of walking down the ladder.
- **A sell pays its limit on every share.** A direct match pays the seller the
  ask price and refunds the buyer the difference, so crediting each resting bid
  its own price overstates any sell reaching past one level.

`Fills` carries each leg's `Path` — `FillDirect`, `FillMint` or `FillBurn` — for
callers that want to show how the order settles.

Each leg also carries two prices, and they are not the same thing. `Price` is
what a share on that leg pays or receives; `LevelPrice` is the ladder level the
liquidity rested at. They agree on every buy leg. They diverge on a sell, where
a direct match pays the seller the submitted limit rather than each resting
bid's own price, so one order can take three bids and be paid the same on all
three. Anything rendering which levels an order consumed wants `LevelPrice`;
anything totalling money wants `Price`.

**Choosing the limit is the caller's policy, not the SDK's.**
`QuoteConsolidatedBuy` and `QuoteConsolidatedSell` apply one reasonable default:
the limit that fills the most, cheapest for a buy and highest for a sell. A
caller wanting a price ceiling, the least market impact, or a price something
downstream already settled on passes it to the `AtPrice` variants instead.

A limit only counts if an order could carry it: a whole cent from 1 through 99,
which is what the node accepts. `forecast.Submittable` is that check. The model
never chooses a limit that fails it, and the `AtPrice` variants quote nothing
when handed one — `AvailableShares` is still filled in, so a zero fill beside a
non-zero `AvailableShares` says the limit was the problem rather than the book.

The quote assumes the order reaches the front of the queue at its price. Matching
is FIFO within a level, so an older order resting at the same price takes the
counterparty first and the real fill comes up short.

---

## Market Activity

The calls above answer what is resting on a book right now. `GetMarketActivity`
answers how much traded: filled volume and unique traders for one order book
over a time window.

### `OrderBook.GetMarketActivity`

**Signature:**
```go
func (o *OrderBook) GetMarketActivity(
    ctx context.Context, input types.GetMarketActivityInput,
) (*types.MarketActivity, error)
```

**Parameters:**
- `input.QueryID` (int): the market to read.
- `input.FromTs` (int64): window start, unix seconds, inclusive.
- `input.ToTs` (int64): window end, unix seconds, inclusive. A window that ends
  before it starts is rejected rather than read as empty.

Maps to the node action `get_market_activity($query_id, $from_ts, $to_ts)`
(migration `058-order-book-market-activity.sql`), which holds the one definition
of volume, so every SDK reads the same figures. Requires a node carrying that
action. A market that does not exist is an error: `market <id> not found`.

**Returns** `*types.MarketActivity`:

| Field | Type | Meaning |
|---|---|---|
| `Bridge` | `string` | The collateral token the figures are in |
| `VolumeCents` | `string` | Filled volume in cents, `NUMERIC(78,0)` as a decimal string |
| `DirectCents` | `string` | The part of `VolumeCents` from counterparty matches |
| `MintBurnCents` | `string` | The part of `VolumeCents` from mint and burn matches |
| `UniqueTraders` | `int` | Distinct participants on either side of a fill |
| `FillCount` | `int` | Fills, one per trade |
| `DirectFillCount` | `int` | The part of `FillCount` that were counterparty matches |
| `SharesTraded` | `int64` | Shares across those fills |
| `FirstEventTs` | `*int64` | First fill inside the window, nil when nothing traded |
| `LastEventTs` | `*int64` | Last fill inside the window, nil when nothing traded |
| `CoverageFromBlock` | `int64` | Earliest block whose events the node still holds |
| `CoverageComplete` | `bool` | False when the market is older than `CoverageFromBlock` |

Volume counts each trade once. A direct match counts its buy side at
`price * amount`, and a mint or burn counts its YES side at `100 * amount`.
Splits, placements, cancels, amends and settlement are not volume.
`VolumeCents` always equals `DirectCents + MintBurnCents`, and `DirectFillCount`
never exceeds `FillCount`.

**Example:**
```go
now := time.Now().Unix()
activity, err := orderBook.GetMarketActivity(ctx, types.GetMarketActivityInput{
    QueryID: 782, FromTs: now - 7*24*3600, ToTs: now,
})
if err != nil {
    return err
}
if activity.FillCount == 0 && !activity.CoverageComplete {
    fmt.Println("no fills retained; the node may have trimmed them")
}
fmt.Printf("%s cents of %s across %d fills by %d traders\n",
    activity.VolumeCents, activity.Bridge, activity.FillCount, activity.UniqueTraders)
```

**Volume is per bridge.** It is in cents of the market's own collateral. Base
units differ between collateral tokens by orders of magnitude, so never add
volumes from markets on different bridges. Unique traders do compare across
bridges.

**A zero can be truncation.** The node trims order events once they are indexed
and keeps a rolling window. When `CoverageComplete` is false, the market was
created before the earliest block the node still holds, so fills may be missing
and a zero says nothing about activity. It is also false on a node that holds
no order events at all.

**A call costs what its window holds.** The node indexes order events by market
and time, so a short window reads only the events inside it.

---

## Market Forecasting

Prediction markets price **ranges**, not values. A five-bucket EPS market says
"34% chance EPS lands between $2.06 and $2.21"; it never says "EPS will be
$2.14". The `core/forecast` package inverts that, collapsing the order books
across every bucket of one market into the single number they collectively
imply.

```text
market says                     ->  forecast says
"34% between 2.06 and 2.21"         "2.14, p10..p90 1.91..2.35"
```

This is the same algorithm as `sdk-py` and `sdk-js`, verified to produce the
same numbers.

### Core Methods

#### `OrderBook.GetMarketForecast`

Collapses a market's bucket books into the single value they imply.

**Signature:**
```go
func (o *OrderBook) GetMarketForecast(ctx context.Context, input types.GetMarketForecastInput) (
    *forecast.MarketForecast, error,
)
```

**Parameters:**
- `input.QueryIDs` ([]int): The bucket market IDs of **one** market. Order does
  not matter; they are sorted by bound internally. See *Finding a market's
  query IDs* below.

**Returns:**
- `*forecast.MarketForecast`: the forecast, or `nil` (with a `nil` error) when
  no bucket has a usable quote.
- `error`: if fewer than two query IDs are given, if any is repeated, if they do
  not all belong to the same market, or if a market is missing the
  `QueryComponents` needed to derive its bounds.

One forecast covers the buckets of **one** market. A repeated query ID would
have its bucket counted twice, and mixing two markets would normalise unrelated
probabilities into a single distribution — both are rejected rather than
warned about. Buckets of one market differ only in their strike, so the identity
compared is `(data_provider, stream_id, bridge, settle_time, timestamp,
frozen_at, base_time, time_interval, window, tolerance)`.

The query's own time is included because two markets can settle at the same
moment while observing the stream at different points. The bridge is included
because it is a `create_market` argument, so the same question can be
collateralised two ways. And `base_time` / `time_interval` are included because a
`"change_between"` market measures over an interval: a year-over-year set and a
month-over-month set can otherwise match on every other field, and a
percent-change bucket could join a set struck in the stream's own units.
`window` and `tolerance` are included because only the outcome actions carry
them: they keep a v1 set and a v2 set on the same timestamp apart, and two v2
sets that read the stream over different spans.

The **action id is deliberately not** part of the identity — a complete set tiles
the line with one `price_below_threshold` bucket, one `price_above_threshold`,
and `value_in_range` between, so three different actions is the normal shape of
one market.

**Cost:** two order-book reads plus one market-info read per bucket. Both the
YES and NO books are fetched, because on this venue a resting BUY NO at *p* is
hittable by a BUY YES at *100-p* (mint match), so NO liquidity is executable
YES liquidity and ignoring it would discard real quotes.

**Example:**
```go
import (
    "github.com/trufnetwork/sdk-go/core/forecast"
    "github.com/trufnetwork/sdk-go/core/types"
)

orderBook, err := client.LoadOrderBook()
if err != nil {
    log.Fatal(err)
}

f, err := orderBook.GetMarketForecast(ctx, types.GetMarketForecastInput{
    QueryIDs: []int{419, 420, 421, 422, 423},
})
if err != nil {
    log.Fatal(err)
}
if f == nil {
    log.Println("no bucket of this market carries a usable quote")
    return
}

fmt.Printf("%.4f\n", f.Value) // 2.1361

// P10/P90 are nil when the market has too few strikes to place them.
if f.P10 != nil && f.P90 != nil {
    fmt.Printf("%.4f..%.4f\n", *f.P10, *f.P90) // 1.9100..2.3500
} else {
    fmt.Println("band unresolved")
}

for _, b := range f.Buckets {
    fmt.Printf("  %.1f%%\n", b.Probability*100)
}
for _, w := range f.Warnings {
    fmt.Printf("  ! %s\n", w)
}
```

#### `BucketBoundsFromMarketData`

Converts decoded market data into the bucket's half-open `[lower, upper)`
bounds. A `nil` bound means open-ended, which is how the outer two buckets are
always struck. Handles the `below`, `above`, `between`, `equals`,
`change_between` and `range` market types.

**Signature:**
```go
func BucketBoundsFromMarketData(market *MarketData) (lower, upper *float64, err error)
```

### Types

#### `forecast.MarketForecast`

| Field | Type | Meaning |
|-------|------|---------|
| `Value` | `float64` | The point estimate: the **median** of the implied distribution |
| `P10`, `P90` | `*float64` | The published band. When both ends are interior, the market implies an 80% chance the outcome lands inside it; an end flagged `BasisTail` is the outer strike, and the band then holds less than 80% |
| `MarginOfError` | `float64` | Half the P10..P90 band. **Not** a standard error — see below |
| `Sigma` | `float64` | The band scaled to a normal-equivalent standard deviation |
| `ValueBasis` | `string` | `BasisInterior`, `BasisTail`, or `BasisUnresolved` — see below |
| `P10Basis`, `P90Basis` | `string` | Same flags, for each end of the band |
| `Method` | `string` | `MethodRank` normally, `MethodDiscrete` on a degenerate book |
| `Buckets` | `[]BucketEstimate` | Per-bucket detail |
| `Warnings` | `[]string` | Book-quality problems worth surfacing |
| `Multimodal`, `NPeaks` | `bool`, `int` | Whether the book implies more than one peak |
| `Low()`, `High()` | `float64` | `Value -/+ MarginOfError`. Either can fall past the outer strikes, for example when `Value` is flagged `BasisTail`, so `P10` and `P90` are the ones to show |
| `AsMap()` | `map[string]any` | Flat, JSON-serialisable form |

Each `BucketEstimate` carries `QueryID`, `Lower`, `Upper`, `Probability`
(normalised, sums to 1), `RawProbability`, `Confidence`, `OneSided` and
`Quoted`.

**`MarginOfError` is a band, not a precision.** It is half the P10..P90 spread,
so it describes how uncertain the **outcome** is, not how tightly the book pins
your estimate. Expect it to be large — on a live five-bucket EPS market, roughly
0.22 against a value of 2.14. Publishing it as "± 0.22" is correct; reading it
as "our estimate is accurate to 0.22" is not. The margin is 0 when `P10` and
`P90` both sit at the same outer strike (both flagged `BasisTail`), which
means the book puts nearly all its mass past that strike, not that the value
is certain.

**Check the basis flags before displaying a number.** The outer two buckets are
open-ended, so the books say nothing about how far out they extend. When a
percentile falls inside one, the number is the outer strike; the value lies at
or beyond it, and the corresponding flag reads `BasisTail`. `BasisInterior`
means it was read between real strikes with no shape assumption.
`BasisUnresolved` means the market has too few strikes to place it at all.

**Read `Warnings`.** Unquoted or one-sided buckets, crossed books, and
dutch-book deviations are reported rather than silently smoothed over.

**v2 outcome markets price in the refund.** An outcome market (action ids 13-16,
see [Outcome Markets](#outcome-markets)) that settles INVALID pays $0.50 on every
YES and NO share, so a v2 bucket's YES price is about
`P(YES) + 0.5 × P(INVALID)`. The forecast prices each bucket from its full YES
and NO books, weighted by committed notional, and a NO price read as YES
(1 minus the NO price) carries the same refund share. It normalises those
bucket prices, so for a v2 set the bucket probabilities, and the value and
band read off them, include that refund value. They are not a distribution over
the valid outcomes only. The estimator is the same in every SDK and is not
adjusted for this. Instead, when any bucket of the set is an outcome action,
`GetMarketForecast` adds `contractsapi.ForecastOutcomeRefundWarning` to
`Warnings`:

```text
v2 outcome markets: each YES price includes the $0.50 per share an INVALID result pays, so these probabilities include that refund value and are not a distribution over valid outcomes only
```

### Finding a market's query IDs

Each bucket is a **separate market** with its own query ID, so a "market" is a
set of them. They can be reassembled from chain data alone: buckets of the same
market share a data stream and a settlement time.

```go
active := false // false = active only, per 032-order-book-actions.sql
limit := 100
markets, err := orderBook.ListMarkets(ctx, types.ListMarketsInput{
    SettledFilter: &active, Limit: &limit,
})
if err != nil {
    log.Fatal(err)
}

groups := map[string][]int{}
for _, summary := range markets {
    info, err := orderBook.GetMarketInfo(ctx, types.GetMarketInfoInput{QueryID: summary.ID})
    if err != nil || len(info.QueryComponents) == 0 {
        continue
    }
    data, err := contractsapi.DecodeMarketData(info.QueryComponents)
    if err != nil {
        continue
    }
    key := fmt.Sprintf("%s@%d", data.StreamID, summary.SettleTime)
    groups[key] = append(groups[key], summary.ID)
}

// A complete market tiles the line: one "below" bucket, one "above", ranges
// between. A stream can also carry a market that is not part of a bucket set at
// all, so skip anything too small to forecast rather than letting it error.
for _, queryIDs := range groups {
    if len(queryIDs) < 2 {
        continue
    }
    f, err := orderBook.GetMarketForecast(ctx, types.GetMarketForecastInput{QueryIDs: queryIDs})
    if err != nil {
        log.Printf("skipping market: %v", err)
        continue
    }
    if f == nil {
        continue // nothing quoted
    }
    // An incomplete layout still forecasts; the problem is in f.Warnings.
    fmt.Printf("%.4f %v\n", f.Value, f.Warnings)
}
```

A layout that does not tile the line is still estimated, with the problem
reported in `Warnings` rather than returned as an error.

### Forecasting from your own book data

If you already hold the books, the algorithm is available as pure functions with
no I/O. `forecast.FromDepth` is the preferred entry point; it consolidates the
YES and NO ladders itself.

```go
import "github.com/trufnetwork/sdk-go/core/forecast"

// Full ladders. Prices are positive 1-99 cents on every side.
// forecast.Ptr saves a temporary for the optional bounds and quotes.
buckets := []forecast.BucketDepth{
    {
        Lower:   nil,                 // nil = open-ended outer bucket
        Upper:   forecast.Ptr(1.91),
        YesBids: []forecast.BookLevel{{Price: 4, Size: 386}},
        NoBids:  []forecast.BookLevel{{Price: 83, Size: 25}},
        NoAsks:  []forecast.BookLevel{{Price: 97, Size: 6}},
        QueryID: forecast.Ptr(419),
    },
    // ... remaining buckets, ascending
}
f := forecast.FromDepth(buckets)

// Or, if you only have top-of-book (no consolidation, weaker estimate):
f = forecast.FromBuckets([]forecast.BucketBook{
    {
        Lower: nil, Upper: forecast.Ptr(1.91),
        BestBid: forecast.Ptr(4.0), BestAsk: forecast.Ptr(17.0),
        QueryID: forecast.Ptr(419),
    },
    // ...
})
```

Buckets must span the whole line, with the first open below (`Lower: nil`) and
the last open above (`Upper: nil`). Both entry points return `nil` when the
books carry no usable information at all.

These functions see only books, not action ids, so they never add
`ForecastOutcomeRefundWarning`. For a v2 outcome set the result includes the
INVALID refund value as described above.

---

## Attestation Actions Interface

### Overview

The Attestation Actions Interface enables users to request cryptographically signed attestations of query results from TRUF.NETWORK validators. These signed attestations can be verified on-chain (e.g., in EVM smart contracts) to trustlessly prove that specific data existed at a particular block height.

### Key Features

- **Cryptographic Verification**: Signed by network validators using secp256k1
- **Tamper-Proof**: Immutable attestations linked to specific block heights  
- **EVM-Compatible**: Can be verified in Solidity smart contracts
- **Payload Parsing**: Decode attestation data including timestamps and values
- **Signature Recovery**: Extract validator addresses from signatures

### Use Cases

- **DeFi Protocols**: Verify off-chain data on-chain (oracle alternative)
- **Prediction Markets**: Settle bets with cryptographically verified results
- **Insurance**: Trigger payouts based on attested data
- **Auditing**: Prove data provenance and integrity
- **Cross-Chain Bridges**: Verify state across networks

### Initialization

#### `LoadAttestationActions`

Creates an attestation action handler for requesting and retrieving signed attestations.

**Signature:**
```go
func (c *TNClient) LoadAttestationActions() (types.IAttestationAction, error)
```

**Returns:**
- `types.IAttestationAction`: Attestation action handler
- `error`: Error if initialization fails

**Example:**
```go
attestationActions, err := tnClient.LoadAttestationActions()
if err != nil {
    log.Fatalf("Failed to load attestation actions: %v", err)
}
```

---

### Core Methods

The following methods are part of the `types.IAttestationAction` interface returned by `LoadAttestationActions()`. Call these methods on the attestation action handler.

#### `RequestAttestation`

Requests a signed attestation for a specific query. The validator will execute the query at the current block height and sign the results.

Attest a single-row action such as `get_last_record` or `get_first_record`. The node refuses the multi-row actions `get_record` (action id 1), `get_index` (action id 2) and `get_index_change` (not on the node's attestation list) for attestation. Id 3, which `types.ActionRegistry` still lists as `get_change_over_time`, is retired on the node: no node action has that name, so it cannot be attested either. Requesting an attestation needs no role; the node charges a flat 40 TRUF per request.

**Signature:**
```go
func RequestAttestation(ctx context.Context, input types.RequestAttestationInput) (*types.RequestAttestationResult, error)
```

**Parameters:**

`types.RequestAttestationInput`:
- `DataProvider` (string): Data provider address (0x-prefixed, 42 chars)
- `StreamID` (string): Stream identifier (32 characters)  
- `ActionName` (string): Action to attest (e.g., "get_last_record"); multi-row actions are refused
- `Args` ([]any): Action arguments (will be canonically encoded)
- `EncryptSig` (bool): Must be `false` (encryption not supported in MVP)
- `MaxFee` (string): Maximum fee willing to pay in wei (NUMERIC(78,0) as string)

**Returns:**

`types.RequestAttestationResult`:
- `RequestTxID` (string): Transaction ID for this attestation request

**Example:**
```go
// Request attestation for the latest AI Index record
now := time.Now()

result, err := attestationActions.RequestAttestation(ctx, types.RequestAttestationInput{
    DataProvider: "0x4710a8d8f0d845da110086812a32de6d90d7ff5c",
    StreamID:     "stai0000000000000000000000000000",
    ActionName:   "get_last_record",
    Args: []any{
        "0x4710a8d8f0d845da110086812a32de6d90d7ff5c",
        "stai0000000000000000000000000000",
        int64(now.Unix()), // before: the latest record before this time
        nil,               // frozen_at (optional)
        false,             // use_cache (forced to false for attestations)
    },
    EncryptSig: false,
    MaxFee:     "100000000000000000000", // 100 TRUF cap; the node charges 40 TRUF
})

if err != nil {
    log.Fatalf("Failed to request attestation: %v", err)
}

fmt.Printf("Request TX ID: %s\n", result.RequestTxID)
```

**Notes:**
- Attestation requests require a TRUF balance of at least the 40 TRUF fee
- The validator signs asynchronously (typically 1-2 blocks)
- Use `GetSignedAttestation()` to retrieve the signed payload

---

#### `GetSignedAttestation`

Retrieves a complete signed attestation payload for a previous attestation request.

**Signature:**
```go
func GetSignedAttestation(ctx context.Context, input types.GetSignedAttestationInput) (*types.SignedAttestationResult, error)
```

**Parameters:**

`types.GetSignedAttestationInput`:
- `RequestTxID` (string): Transaction ID from `RequestAttestation()`

**Returns:**

`types.SignedAttestationResult`:
- `Payload` ([]byte): Canonical payload + 65-byte secp256k1 signature

**Payload Format:**

The payload consists of:
1. **Canonical Fields** (variable length):
   - Version (1 byte)
   - Algorithm (1 byte, 0 = secp256k1)
   - Block Height (8 bytes, big-endian uint64)
   - Data Provider (length-prefixed, big-endian uint32 + bytes)
   - Stream ID (length-prefixed, big-endian uint32 + UTF-8)
   - Action ID (2 bytes, big-endian uint16)
   - Arguments (length-prefixed, big-endian uint32 + canonical encoding)
   - Result (length-prefixed, big-endian uint32 + ABI-encoded data)

2. **Signature** (last 65 bytes):
   - R component (32 bytes)
   - S component (32 bytes)
   - V recovery ID (1 byte, typically 27 or 28)

**Example:**
```go
// Poll for signed attestation (max 30 seconds)
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()

ticker := time.NewTicker(2 * time.Second)
defer ticker.Stop()

var signedResult *types.SignedAttestationResult
for {
    select {
    case <-ctx.Done():
        log.Println("Timeout waiting for signature")
        goto afterPoll
    case <-ticker.C:
        signed, err := attestationActions.GetSignedAttestation(ctx, types.GetSignedAttestationInput{
            RequestTxID: result.RequestTxID,
        })
        if err == nil && signed != nil && len(signed.Payload) > 0 {
            signedResult = signed
            goto afterPoll
        }
    }
}

afterPoll:
if signedResult != nil {
    fmt.Printf("Payload size: %d bytes\n", len(signedResult.Payload))
}
```

---

#### `ListAttestations`

Returns metadata for attestations, optionally filtered by requester address, request transaction ID, attestation hash or canonical payload.

**Signature:**
```go
func ListAttestations(ctx context.Context, input types.ListAttestationsInput) ([]types.AttestationMetadata, error)
```

**Parameters:**

`types.ListAttestationsInput`:
- `Requester` ([]byte, optional): Filter by requester address (20 bytes)
- `RequestTxID` (*string, optional): Filter by request transaction ID, as returned by `RequestAttestation`
- `AttestationHash` ([]byte, optional): Filter by attestation hash
- `ResultCanonical` ([]byte, optional): Filter by canonical payload, which is the `GetSignedAttestation` payload without its last 65 bytes (the signature)
- `Limit` (*int, optional): Max results (default/max 5000)
- `Offset` (*int, optional): Pagination offset (default 0)
- `OrderBy` (*string, optional): Sort order (see below)

A nil `RequestTxID` and nil or empty byte filters are sent as NULL. A non-nil `RequestTxID` is sent as given, even when empty. The node applies one filter, in this order: `RequestTxID`, `AttestationHash`, `ResultCanonical`, `Requester`. With `RequestTxID`, `AttestationHash` or `ResultCanonical` set, results come ordered by `created_height` descending and `OrderBy` has no effect.

**Valid `OrderBy` values:**
- `"created_height ASC"` / `"created_height DESC"`
- `"signed_height ASC"` / `"signed_height DESC"`

The node sorts by `created_height` only. The SDK accepts the `signed_height` values, but the node then returns its default order, `created_height DESC`.

**Returns:**

Array of `types.AttestationMetadata`:
- `RequestTxID` (string): Transaction ID of the attestation request
- `AttestationHash` ([]byte): Hash of the attestation
- `Requester` ([]byte): Address that requested the attestation (20 bytes)
- `DataProvider` (string): Data provider of the attested stream (empty if the node has no value)
- `StreamID` (string): Stream ID of the attested stream (empty if the node has no value)
- `CreatedHeight` (int64): Block height when requested
- `SignedHeight` (*int64): Block height when signed (nil if not yet signed)
- `EncryptSig` (bool): Whether signature is encrypted

**Example:**
```go
// List recent attestations for current wallet
myAddress := tnClient.Address()
addressBytes, _ := hex.DecodeString(myAddress.Address()[2:])

limit := 10
attestations, err := attestationActions.ListAttestations(ctx, types.ListAttestationsInput{
    Requester: addressBytes,
    Limit:     &limit,
    OrderBy:   strPtr("created_height desc"),
})

if err != nil {
    log.Fatalf("Failed to list attestations: %v", err)
}

fmt.Printf("Found %d attestations\n", len(attestations))
for i, att := range attestations {
    status := "unsigned"
    if att.SignedHeight != nil {
        status = fmt.Sprintf("signed at height %d", *att.SignedHeight)
    }
    fmt.Printf("%d. TX: %s, Status: %s\n", i+1, att.RequestTxID, status)
}
```

---

### Payload Parsing

#### `ParseAttestationPayload`

Parses a canonical attestation payload (without signature) into structured data.

**Package:** `github.com/trufnetwork/sdk-go/core/contractsapi`

**Signature:**
```go
func ParseAttestationPayload(payload []byte) (*types.ParsedAttestationPayload, error)
```

**Parameters:**
- `payload` ([]byte): Canonical payload **without** the 65-byte signature

**Returns:**

`types.ParsedAttestationPayload`:
- `Version` (uint8): Payload format version
- `Algorithm` (uint8): Signature algorithm (0 = secp256k1)
- `BlockHeight` (uint64): Block height when attested
- `DataProvider` (string): Data provider address (0x-prefixed hex)
- `StreamID` (string): Stream identifier
- `ActionID` (uint16): Action identifier
- `Arguments` ([]any): Decoded action arguments
- `Result` ([]types.DecodedRow): Decoded query results

`types.DecodedRow`:
- `Values` ([]any): Array of decoded column values
  - For attestation results: `Values[0]` is timestamp (string), `Values[1]` is value (string)

**Example:**
```go
import (
    "crypto/sha256"
    "github.com/trufnetwork/kwil-db/core/crypto"
    "github.com/trufnetwork/sdk-go/core/contractsapi"
)

// Split payload into canonical part and signature
signedPayload := signedResult.Payload
canonicalPayload := signedPayload[:len(signedPayload)-65]
signature := signedPayload[len(signedPayload)-65:]

// Parse the canonical payload
parsed, err := contractsapi.ParseAttestationPayload(canonicalPayload)
if err != nil {
    log.Fatalf("Failed to parse payload: %v", err)
}

// Access parsed fields
fmt.Printf("Version: %d\n", parsed.Version)
fmt.Printf("Block Height: %d\n", parsed.BlockHeight)
fmt.Printf("Data Provider: %s\n", parsed.DataProvider)
fmt.Printf("Stream ID: %s\n", parsed.StreamID)

// Access query results
fmt.Printf("Found %d rows:\n", len(parsed.Result))
for i, row := range parsed.Result {
    timestamp := row.Values[0]  // Unix timestamp as string
    value := row.Values[1]      // 18-decimal value as string
    fmt.Printf("Row %d: Timestamp=%v, Value=%v\n", i+1, timestamp, value)
}
```

---

### Signature Verification

To verify the attestation signature and recover the validator's address:

```go
import (
    "crypto/sha256"
    "github.com/trufnetwork/kwil-db/core/crypto"
)

// Extract canonical payload and signature
canonicalPayload := signedPayload[:len(signedPayload)-65]
signature := signedPayload[len(signedPayload)-65:]

// Hash the canonical payload with SHA256
hash := sha256.Sum256(canonicalPayload)

// Adjust signature format for recovery
// Attestation signatures use Ethereum format (V=27/28)
// kwil-db expects raw format (V=0-3)
adjustedSig := make([]byte, 65)
copy(adjustedSig, signature)
if signature[64] >= 27 {
    adjustedSig[64] = signature[64] - 27
}

// Recover validator public key
pubKey, err := crypto.RecoverSecp256k1KeyFromSigHash(hash[:], adjustedSig)
if err != nil {
    log.Fatalf("Failed to recover public key: %v", err)
}

// Derive Ethereum address
validatorAddr := crypto.EthereumAddressFromPubKey(pubKey)
fmt.Printf("Validator Address: 0x%x\n", validatorAddr)
```

**Important Notes:**
- Attestation signatures use **Ethereum format** with V=27/28
- kwil-db's `RecoverSecp256k1KeyFromSigHash` expects V=0-3 (raw format)
- You must subtract 27 from V before calling the recovery function
- The recovered address identifies which validator signed the attestation

---

### Types

#### `ParsedAttestationPayload`

Decoded attestation payload structure.

```go
type ParsedAttestationPayload struct {
    Version      uint8        `json:"version"`
    Algorithm    uint8        `json:"algorithm"`     // 0 = secp256k1
    BlockHeight  uint64       `json:"blockHeight"`
    DataProvider string       `json:"dataProvider"`  // 0x-prefixed hex
    StreamID     string       `json:"streamId"`
    ActionID     uint16       `json:"actionId"`
    Arguments    []any        `json:"arguments"`
    Result       []DecodedRow `json:"result"`
}
```

#### `DecodedRow`

Represents a decoded row from attestation query results.

```go
type DecodedRow struct {
    Values []any `json:"values"`
}
```

**For attestation results:**
- `Values[0]`: Unix timestamp as string (e.g., "1704067200")
- `Values[1]`: 18-decimal fixed-point value as string (e.g., "77.051806494788211665")

For an outcome action (ids 13 to 16) there is one row and `Values[1]` is `"1"`
(YES), `"0"` (NO) or `"-1"` (INVALID); `ParseOutcomeResult` reads it with those
checks. See [Outcome Markets](#outcome-markets).

---

### Result Encoding Format

Attestation results use **ABI encoding** (Ethereum format):

```solidity
abi.encode(uint256[] timestamps, int256[] values)
```

**Details:**
- `timestamps`: Array of Unix timestamps as uint256
- `values`: Array of 18-decimal fixed-point integers as int256
- Negative values are properly handled (two's complement)

**Example decoded result** of a `get_last_record` attestation (one row):
```go
// Raw ABI bytes → Decoded rows
[
    {Values: ["1704067200", "77.051806494788211665"]},
]
```

---

### Complete Example

See [`examples/attestation_example/main.go`](../examples/attestation_example/main.go) for a complete working example demonstrating:

1. **Request Attestation**: Submit attestation request for AI Index data
2. **Poll for Signature**: Wait for validator to sign (1-2 blocks)
3. **Retrieve Payload**: Get the complete signed attestation
4. **Verify Signature**: Recover validator address from signature
5. **Parse Payload**: Decode attestation fields and query results
6. **Display Results**: Show all attested datapoints with full precision

**Key Code Snippets:**

```go
// 1. Request attestation
result, err := attestationActions.RequestAttestation(ctx, types.RequestAttestationInput{
    DataProvider: "0x4710a8d8f0d845da110086812a32de6d90d7ff5c",
    StreamID:     "stai0000000000000000000000000000",
    ActionName:   "get_last_record",
    Args:         args, // data provider, stream id, before, frozen_at, use_cache
    EncryptSig:   false,
    MaxFee:       "100000000000000000000",
})

// 2. Wait for signing (poll with timeout)
signed, err := attestationActions.GetSignedAttestation(ctx, types.GetSignedAttestationInput{
    RequestTxID: result.RequestTxID,
})

// 3. Split payload
canonicalPayload := signed.Payload[:len(signed.Payload)-65]
signature := signed.Payload[len(signed.Payload)-65:]

// 4. Verify signature
hash := sha256.Sum256(canonicalPayload)
adjustedSig := make([]byte, 65)
copy(adjustedSig, signature)
if signature[64] >= 27 {
    adjustedSig[64] = signature[64] - 27
}
pubKey, _ := crypto.RecoverSecp256k1KeyFromSigHash(hash[:], adjustedSig)
validatorAddr := crypto.EthereumAddressFromPubKey(pubKey)

// 5. Parse payload
parsed, _ := contractsapi.ParseAttestationPayload(canonicalPayload)

// 6. Display results
for i, row := range parsed.Result {
    fmt.Printf("Row %d: Timestamp=%v, Value=%v\n", 
        i+1, row.Values[0], row.Values[1])
}
```

---

### EVM Integration

To verify attestations in Solidity smart contracts:

```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract AttestationVerifier {
    address public validatorAddress;
    
    function verifyAttestation(
        bytes memory canonicalPayload,
        bytes memory signature
    ) public view returns (bool) {
        require(signature.length == 65, "Invalid signature length");

        // Hash the canonical payload
        bytes32 digest = sha256(canonicalPayload);

        // Extract r, s, v from signature using assembly
        bytes32 r;
        bytes32 s;
        uint8 v;
        assembly {
            r := mload(add(signature, 32))
            s := mload(add(signature, 64))
            v := byte(0, mload(add(signature, 96)))
        }

        // Recover signer address
        address signer = ecrecover(digest, v, r, s);

        // Verify it matches the known validator
        return signer == validatorAddress;
    }
    
    function parseValue(bytes memory payload) public pure returns (uint256) {
        // Parse and extract specific fields from canonical payload
        // Implementation depends on your use case
    }
}
```

**Usage Pattern:**
1. User requests attestation off-chain
2. Validator signs the query results
3. User submits signed payload to smart contract
4. Contract verifies signature using `ecrecover`
5. Contract parses payload to extract attested data
6. Contract executes logic based on verified data

---

### Best Practices

1. **Always Verify Signatures**
   - Never trust attestation payloads without verifying the validator signature
   - Check that the recovered address matches a known validator

2. **Handle Async Signing**
   - Poll with timeout (typically 30 seconds is sufficient)
   - Check for errors during polling (attestation may fail)

3. **Fee Management**
   - Ensure sufficient TRUF balance before requesting attestations
   - `MaxFee` caps the fee but does not lower it: the node charges a flat 40 TRUF and refuses the request when a nonzero `MaxFee` is below that

4. **Parse Results Carefully**
   - Timestamps are Unix seconds as strings
   - Values are 18-decimal fixed-point as strings
   - Convert to appropriate types for your use case

5. **Store Request IDs**
   - Keep track of `RequestTxID` for later retrieval
   - Use `ListAttestations()` to view attestation history

6. **Test Locally First**
   - Use local node for development
   - Test with mainnet only when ready

---

### Error Handling

Common errors and how to handle them:

```go
// Requesting attestation
result, err := attestationActions.RequestAttestation(ctx, input)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "Insufficient balance"):
        // User needs more TRUF tokens
        log.Println("Please fund your wallet with TRUF tokens")
    case strings.Contains(err.Error(), "invalid"):
        // Input validation failed
        log.Println("Check input parameters")
    default:
        log.Printf("Attestation request failed: %v", err)
    }
}

// Retrieving signed attestation
signed, err := attestationActions.GetSignedAttestation(ctx, input)
if err != nil || len(signed.Payload) < 66 {
    // Attestation not ready or invalid
    log.Println("Attestation not yet signed, try again later")
}

// Parsing payload
parsed, err := contractsapi.ParseAttestationPayload(canonicalPayload)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "too short"):
        // Payload truncated or invalid
        log.Println("Invalid payload format")
    case strings.Contains(err.Error(), "version"):
        // Unsupported payload version
        log.Println("Unsupported attestation version")
    default:
        log.Printf("Parse error: %v", err)
    }
}

// Signature verification
pubKey, err := crypto.RecoverSecp256k1KeyFromSigHash(hash[:], adjustedSig)
if err != nil {
    // Invalid signature or tampering detected
    log.Println("Signature verification failed - payload may be tampered")
}
```

---

### Performance Considerations

- **Attestation Latency**: Typically 1-2 blocks (2-4 seconds) for signing
- **Payload Size**: Varies with result data (typically 1KB-100KB)
- **Fee Costs**: Depends on query complexity and data size
- **Polling Frequency**: Recommended 2-second intervals to balance latency and API load

---

### Security Considerations

1. **Signature Verification**: Always verify signatures before trusting attestation data
2. **Replay Protection**: Check block height to prevent replay attacks
3. **Validator Trust**: Only accept attestations from known validator addresses
4. **Payload Integrity**: Hash payload before verification; detect tampering
5. **Fee Limits**: Set appropriate `MaxFee` to prevent unexpected charges

## Bridge Actions Interface

### Overview

The Bridge Actions Interface enables programmatic interaction with the TRUF.NETWORK bridge system. It allows bots and applications to manage token balances, initiate withdrawals to external chains (like Ethereum), and retrieve cryptographic proofs for claiming assets.

#### Bridge identifiers — mainnet vs testnet

| Identifier | Network | Token | Decimals | Notes |
|---|---|---|---|---|
| `eth_truf` | mainnet | TRUF | 18 | Used for protocol fees (stream write, attestation, market creation) |
| `eth_usdc` | mainnet | USDC | 6 | Used for prediction-market collateral |
| `ethereum_bridge` | mainnet | TRUF | 18 | Legacy — replaced by `eth_truf` |
| `hoodi_tt` | testnet | TRUF (test) | 18 | Hoodi testnet |
| `hoodi_tt2` | testnet | USDC (test) | 18 | Hoodi testnet — prediction-market collateral |
| `sepolia_bridge` | testnet | TRUF (test) | 18 | Sepolia testnet, deprecated |

Examples below use testnet identifiers; substitute the mainnet equivalent for production. Order-book actions (`create_market`, `place_buy_order`, etc.) accept `eth_usdc` or `eth_truf` as the `Bridge` parameter on mainnet.

### Core Methods

These methods are available directly on the `Client` interface.

#### `GetWalletBalance`

Retrieves the token balance for a wallet on a specific bridge instance.

**Signature:**
```go
func (c *Client) GetWalletBalance(bridgeIdentifier string, walletAddress string) (string, error)
```

**Parameters:**
- `bridgeIdentifier` (string): Unique identifier for the bridge (e.g., "hoodi_tt", "sepolia").
- `walletAddress` (string): The wallet address to query (0x-prefixed).

**Returns:**
- `string`: The balance in wei (as a string to preserve precision).
- `error`: Error if the bridge or wallet is invalid.

**Example:**
```go
balance, err := client.GetWalletBalance("hoodi_tt", "0x123...")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Balance: %s wei\n", balance)
```

---

#### `Withdraw`

Initiates a withdrawal by burning tokens on the TRUF.NETWORK. This is the first step in bridging assets back to an external chain.

**Signature:**
```go
func (c *Client) Withdraw(bridgeIdentifier string, amount string, recipient string) (string, error)
```

**Parameters:**
- `bridgeIdentifier` (string): Unique identifier for the bridge (e.g., "hoodi_tt").
- `amount` (string): The amount to withdraw in wei. Must be a valid numeric string.
- `recipient` (string): The EVM address that will receive the funds on the destination chain.

**Returns:**
- `string`: The transaction hash of the burn operation on Kwil.
- `error`: Error if validation fails or the transaction is rejected.

**Example:**
```go
// Withdraw 1 token (18 decimals)
txHash, err := client.Withdraw("hoodi_tt", "1000000000000000000", "0xRecipient...")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Burn TX Hash: %s\n", txHash)
```

---

#### `Transfer`

Sends tokens from the caller to another in-network wallet via the bridge's public transfer action.

The caller pays a **1-token action fee** on top of `amount`, denominated in the same token as the bridge (1 TRUF for `eth_truf`, 1 USDC for `eth_usdc`). The action reverts if the caller balance is below `amount + 1 token`.

**Signature:**
```go
func (c *Client) Transfer(ctx context.Context, bridgeIdentifier string, recipient string, amount string) (string, error)
```

> **Note:** Callers must pass a supported `bridgeIdentifier` — `"eth_truf"` or `"eth_usdc"` on mainnet, `"sepolia"` on dev/test. `Client.Transfer` is **not implemented for custom transports** (e.g. CRE); when used through a non-HTTP transport it returns a runtime error. Use the default HTTP transport, or implement `Transfer` on your custom transport.

**Parameters:**
- `bridgeIdentifier` (string): Supported bridge namespace — `"eth_truf"`, `"eth_usdc"` (mainnet) or `"sepolia"` (dev/test).
- `recipient` (string): Destination wallet address (0x-prefixed 40-char hex). Validated client-side.
- `amount` (string): Transfer amount in wei. Must parse as a positive decimal.

**Returns:**
- `string`: Transaction hash of the transfer.
- `error`: Error if validation fails (empty / invalid recipient, non-positive or non-numeric amount), the custom transport doesn't implement `Transfer`, or the transaction is rejected.

**Example — Refill bot pattern:**
```go
// Top up an adapter wallet to its threshold; budget +1 TRUF for the action fee.
txHash, err := client.Transfer(ctx, "eth_truf", adapterWallet, "100000000000000000000")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Refill TX Hash: %s\n", txHash)
```

---

#### `GetWithdrawalProof`

Retrieves the cryptographic proofs required to claim a withdrawal on the destination chain (e.g., via the `withdraw` function on the bridge contract).

**Signature:**
```go
func (c *Client) GetWithdrawalProof(ctx context.Context, input types.GetWithdrawalProofInput) ([]types.WithdrawalProof, error)
```

**Parameters:**
- `input`:
  - `BridgeIdentifier` (string): The bridge ID (e.g., "hoodi_tt").
  - `Wallet` (string): The wallet address that initiated the withdrawal.

**Returns:**
- `[]types.WithdrawalProof`: A list of proof objects, each containing:
  - `BlockHeight`: Always 0. No `<bridge>_get_withdrawal_proof` action on the node returns a block height.
  - `BlockHash`: Base64 encoded block hash.
  - `Root`: Base64 encoded merkle root.
  - `Signatures`: List of Base64 encoded validator signatures.
  - `Amount`: The amount withdrawn.
  - `Recipient`: The recipient address.

**Example:**
```go
proofs, err := client.GetWithdrawalProof(ctx, types.GetWithdrawalProofInput{
    BridgeIdentifier: "hoodi_tt",
    Wallet:           "0xSender...",
})

if len(proofs) > 0 {
    proof := proofs[0]
    fmt.Printf("Ready to claim %s tokens for recipient %s\n", proof.Amount, proof.Recipient)
    // Use proof.Signatures, proof.Root, etc. to submit claim transaction on Ethereum
}
```

## Local (Off-Chain) Stream Actions

`ILocalActions` talks to the node's admin JSON-RPC server (default port
`8485`) instead of the gateway. Local streams live off-chain on a single
node: no consensus broadcast, no transaction fees, implicitly owned by the
node operator. The server derives `data_provider` from the node's
secp256k1 key — clients never supply it on the wire.

Use local actions when the data should stay on one node (private primitive
data, composed streams that compose local children, node-operator tooling).
Use the full `Client` for anything that needs consensus (cross-node reads,
role management, bridge operations).

### Construction

Three equivalent entry points:

```go
import (
    ethcrypto "github.com/ethereum/go-ethereum/crypto"
    "github.com/trufnetwork/sdk-go/core/tnclient"
    "github.com/trufnetwork/sdk-go/core/types"
)

// 1. Standalone — no gateway, no wallet, no chain id.
local, err := tnclient.NewLocalClient("http://127.0.0.1:8485")

// 2. Standalone + operator-key signing (required on
//    require_signature = true nodes).
priv, _ := ethcrypto.HexToECDSA(os.Getenv("OPERATOR_KEY"))
signed, err := tnclient.NewLocalClientWithSigner("http://127.0.0.1:8485", priv)

// 3. Share the admin transport with a full Client.
client, _ := tnclient.NewClient(ctx, gatewayURL,
    tnclient.WithSigner(walletSigner),
    tnclient.WithAdmin("http://127.0.0.1:8485"),
    tnclient.WithLocalSigner(priv), // attaches _auth to tn_local calls
)
viaClient, _ := client.LoadLocalActions()
```

#### `WithLocalSigner(priv *ecdsa.PrivateKey) Option`

Attaches an operator secp256k1 private key for signing tn_local admin
requests. **Required** when the target node has
`[extensions.tn_local] require_signature = true`. When set, the SDK
attaches a server-recoverable `_auth` envelope (`sig`, `ts`, `ver`) to
every request; the server rejects requests signed by any other key. Pass
`nil` (or leave the option off) to behave identically to the plain
`NewLocalClient` / `LoadLocalActions` — only nodes with the flag off will
accept the request.

Extract the autogenerated operator key from the dev container once:

```bash
export OPERATOR_KEY="$(docker exec tn-db cat /root/.kwild/nodekey.json | jq -r '.key')"
```

### API surface

Every method below accepts only business inputs — no `DataProvider` is
ever sent on the wire. Responses include `DataProvider` (server-derived,
always the node's own address, lowercased).

| Method | Purpose |
|---|---|
| `CreateStream(ctx, LocalCreateStreamInput)` | Create a local primitive or composed stream. |
| `DeleteStream(ctx, LocalDeleteStreamInput)` | Remove a local stream and all child rows (records, taxonomies). |
| `InsertRecords(ctx, LocalInsertRecordsInput)` | Append records. Parallel slices: `StreamID[i]` gets `(EventTime[i], Value[i])`. |
| `InsertTaxonomy(ctx, LocalInsertTaxonomyInput)` | Add a taxonomy group to a composed stream. |
| `DisableTaxonomy(ctx, LocalDisableTaxonomyInput)` | Soft-delete a taxonomy group. |
| `GetRecord(ctx, LocalGetRecordInput)` | Query records (latest if both bounds unset). |
| `GetIndex(ctx, LocalGetIndexInput)` | Query the computed index series. |
| `ListStreams(ctx)` | List every local stream on this node. |

### Auth behavior

- No signer + server `require_signature = false` → request goes through unsigned.
- No signer + server `require_signature = true` → server returns `tn_local: unauthenticated` with `reason: "missing _auth"`.
- Wrong signer + server `require_signature = true` → server returns `tn_local: unauthenticated` with `reason: "signer is not this node's operator"`.
- Operator signer + server `require_signature = true` → every `local.*` call succeeds; `DataProvider` is the operator address.

### Transport auth

The admin server has its own transport-level auth (unix socket, mTLS, or
`--admin.pass`) completely independent of `tn_local`'s
`require_signature`. Pick a transport that matches your trust model:
loopback TCP + `--admin.notls` is fine for on-host dev work but is **not**
equivalent to the default unix socket; any other process running as any
user on the host can still reach it. For production, use the unix socket,
mTLS, or `--admin.pass`. See
[`node/docs/development.md`](https://github.com/trufnetwork/node/blob/main/docs/development.md)
for the full matrix.

### Full example

A working program that creates a primitive stream, a composed stream with
a taxonomy, queries both, and demonstrates wrong-key rejection lives at
[`examples/local_actions_example/`](../examples/local_actions_example/).
Run it against either a flag-off or a flag-on node; its README walks
through both invocation shapes.
