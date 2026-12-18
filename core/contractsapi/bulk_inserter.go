package contractsapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	pkgerrors "github.com/pkg/errors"
	kwilclient "github.com/trufnetwork/kwil-db/core/client/types"
	"github.com/trufnetwork/kwil-db/core/crypto/auth"
	"github.com/trufnetwork/kwil-db/core/log"
	kwiltypes "github.com/trufnetwork/kwil-db/core/types"
	sdktypes "github.com/trufnetwork/sdk-go/core/types"
)

// BulkInsertBroadcaster is the minimal broadcast interface BulkInserter needs.
// sdktypes.IPrimitiveAction satisfies this; declaring a smaller interface
// makes the helper trivially mockable in unit tests.
type BulkInsertBroadcaster interface {
	InsertRecords(ctx context.Context, inputs []sdktypes.InsertRecordInput, opts ...kwilclient.TxOpt) (kwiltypes.Hash, error)
}

// BulkInsertTxClient is the minimal tx/account interface BulkInserter needs.
// kwilclient.Client (and *gatewayclient.GatewayClient) satisfy this.
type BulkInsertTxClient interface {
	GetAccount(ctx context.Context, accountID *kwiltypes.AccountID, status kwiltypes.AccountStatus) (*kwiltypes.Account, error)
	WaitTx(ctx context.Context, txHash kwiltypes.Hash, interval time.Duration) (*kwiltypes.TxQueryResponse, error)
}

// BulkInserter pipelines insert_records broadcasts against a single signer to
// achieve high throughput within the protocol's 10-row-per-tx cap.
//
// Mirrors the cached-nonce + fire-and-forget pattern from
// node/extensions/tn_attestation/extension.go (PR kwilteam/node#1356), which
// solves the same problem for the settlement cron submitter.
//
// The mempool admits transactions strictly in nonce order
// (kwil-db/node/txapp/mempool.go:180-204): tx N+2 only enters once tx N+1 has
// been admitted. Crucially, admission is fast (~50ms HTTP) while inclusion is
// slow (~1-2s block time). Pipelined sequential broadcast over a single
// connection lets us submit ~20 tx/s versus ~0.5 tx/s when waiting for
// inclusion between every broadcast.
//
// Concurrent broadcast from one signer is NOT safe: HTTP reordering produces
// out-of-order arrivals which the mempool rejects with ErrInvalidNonce. Use
// one BulkInserter per signer key, single-threaded.
//
// Recovery: on ErrInvalidNonce the cache is cleared and re-fetched from the
// ledger on the next call. On ErrMempoolFull and "node is catching up" we
// backoff but keep the cache (the nonce is still valid; the network or the
// receiving backend is just busy).
type BulkInserter struct {
	broadcaster BulkInsertBroadcaster
	txClient    BulkInsertTxClient
	accountID   *kwiltypes.AccountID
	logger      log.Logger

	batchSize          int
	maxInflight        int
	maxAttempts        int
	catchupMaxAttempts int
	infraMaxAttempts   int
	retryBackoff       time.Duration
	catchupBackoff     time.Duration
	waitInterval       time.Duration
	progressLogEveryN  int

	mu               sync.Mutex
	pendingNonce     int64
	nonceInitialized bool
}

// BulkInserterOption configures a BulkInserter.
type BulkInserterOption func(*BulkInserter)

// WithBatchSize sets how many records go into each insert_records transaction.
// Must be <= the protocol cap (currently 10). Default: 10.
func WithBatchSize(n int) BulkInserterOption {
	return func(b *BulkInserter) {
		if n > 0 {
			b.batchSize = n
		}
	}
}

// WithMaxInflight sets how many broadcasts may be queued before InsertAll
// drains them via WaitTx. Lower values use less memory but await more often.
// Default: 200.
func WithMaxInflight(n int) BulkInserterOption {
	return func(b *BulkInserter) {
		if n > 0 {
			b.maxInflight = n
		}
	}
}

// WithMaxAttempts sets the maximum number of attempts per chunk (initial
// attempt plus retries) on non-catchup transient errors (invalid nonce,
// mempool full). Catch-up errors have their own budget — see
// WithCatchupMaxAttempts. Default: 15.
func WithMaxAttempts(n int) BulkInserterOption {
	return func(b *BulkInserter) {
		if n > 0 {
			b.maxAttempts = n
		}
	}
}

// WithCatchupMaxAttempts sets the maximum number of attempts per chunk on
// "node is catching up" rejections. Separate from WithMaxAttempts because
// real catch-up events on the public RPC backend can run minutes long
// (sentry replaying blocks after a peer flap or restart) while invalid-nonce
// and mempool-full are typically resolved within seconds. Sharing one
// budget would either fail too quickly on a real catch-up or waste
// retries on a hopeless nonce. Default: 20.
func WithCatchupMaxAttempts(n int) BulkInserterOption {
	return func(b *BulkInserter) {
		if n > 0 {
			b.catchupMaxAttempts = n
		}
	}
}

// WithInfraMaxAttempts sets the maximum number of attempts per chunk on
// transient infrastructure errors that are unambiguously pre-broadcast --
// see isInfraErr for the matched patterns ("no available backend",
// "connection refused", "no such host"). Pre-broadcast means the request
// demonstrably never reached kwild, so retrying with the same nonce is
// safe and cannot produce duplicate transactions. Errors that may fire
// after the tx was admitted (EOF, connection reset, context deadline
// exceeded) deliberately stay in the default-fall-through bucket and
// bubble up to the caller's resume layer, which can recover via partial
// progress without risking duplicate inserts. Reuses retryBackoff for
// the inter-attempt sleep. Default: 10.
func WithInfraMaxAttempts(n int) BulkInserterOption {
	return func(b *BulkInserter) {
		if n > 0 {
			b.infraMaxAttempts = n
		}
	}
}

// WithProgressLogEveryN enables INFO-level progress logging from InsertAll
// every N chunks. Useful for long-running bulk loads where the operator
// otherwise has no visibility between the "submitting" and "submitted"
// log lines (which can be hours apart). Logs include chunks done / total,
// rows done, elapsed time, current chunks/sec rate, and an ETA.
// 0 disables progress logging. Default: 0.
func WithProgressLogEveryN(n int) BulkInserterOption {
	return func(b *BulkInserter) {
		if n > 0 {
			b.progressLogEveryN = n
		}
	}
}

// WithRetryBackoff sets the base backoff duration. Actual delay is
// backoff * (attempt + 1). Default: 2s.
func WithRetryBackoff(d time.Duration) BulkInserterOption {
	return func(b *BulkInserter) {
		if d > 0 {
			b.retryBackoff = d
		}
	}
}

// WithCatchupBackoff sets the base backoff used when the broadcast backend
// rejects with "node is catching up". Catch-up events typically resolve in
// tens of seconds (and occasionally minutes when a sentry is replaying
// significant history), so this defaults much higher than WithRetryBackoff.
// Actual delay is catchupBackoff * (attempt + 1). With the default of 15s
// and WithCatchupMaxAttempts default 20, the loop runs 20 attempts with 19
// sleeps in between (the 20th attempt's failure exits before backing off),
// so the worst-case wait per chunk is 15+30+45+...+285s = 2850s ≈ 47.5
// minutes — comfortably long enough to ride out every catch-up event seen
// in production so far without abandoning the whole batch. Default: 15s.
func WithCatchupBackoff(d time.Duration) BulkInserterOption {
	return func(b *BulkInserter) {
		if d > 0 {
			b.catchupBackoff = d
		}
	}
}

// WithWaitInterval sets the polling interval passed to WaitTx during drain.
// Default: 1s.
func WithWaitInterval(d time.Duration) BulkInserterOption {
	return func(b *BulkInserter) {
		if d > 0 {
			b.waitInterval = d
		}
	}
}

// WithLogger attaches a logger. Default: discard.
func WithLogger(logger log.Logger) BulkInserterOption {
	return func(b *BulkInserter) {
		b.logger = logger
	}
}

// NewBulkInserter constructs a BulkInserter wired to a broadcaster (for
// insert_records) and a tx client (for account/nonce queries and tx waits).
// The signer is used once to derive the account ID for nonce lookups.
//
// In production, pass an sdktypes.IPrimitiveAction as the broadcaster and a
// kwilclient.Client (or *gatewayclient.GatewayClient) as the tx client.
// Tests can pass any types satisfying BulkInsertBroadcaster and
// BulkInsertTxClient.
//
// Most callers should use tnclient.Client.LoadBulkInserter() instead.
func NewBulkInserter(
	broadcaster BulkInsertBroadcaster,
	txClient BulkInsertTxClient,
	signer auth.Signer,
	opts ...BulkInserterOption,
) (*BulkInserter, error) {
	if broadcaster == nil {
		return nil, errors.New("broadcaster is required")
	}
	if txClient == nil {
		return nil, errors.New("tx client is required")
	}
	if signer == nil {
		return nil, errors.New("signer is required")
	}

	accountID, err := kwiltypes.GetSignerAccount(signer)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "derive account id from signer")
	}

	b := &BulkInserter{
		broadcaster:        broadcaster,
		txClient:           txClient,
		accountID:          accountID,
		logger:             log.DiscardLogger,
		batchSize:          10,
		maxInflight:        200,
		// 15 transient attempts (invalid nonce / mempool full) is the lowest
		// default that handles a thousand-chunk insert running through brief
		// mempool congestion without bottlenecking on the adapter resume layer
		// above (which only gets 5 partial-progress passes). With linear backoff
		// of 2s, that's ~4 minutes of waiting per chunk before bubbling up.
		maxAttempts:        15,
		catchupMaxAttempts: 20,
		// Pre-broadcast infra errors (KGW backend-unavailable, TCP refused, DNS):
		// 10 attempts × 2s linear backoff = 9 sleeps summing to 90s wait per chunk.
		// Sized to ride out a typical 1-2 minute KGW-no-backend window without
		// bubbling up; longer outages still hit the adapter resume layer.
		infraMaxAttempts:   10,
		retryBackoff:       2 * time.Second,
		catchupBackoff:     15 * time.Second,
		waitInterval:       1 * time.Second,
		progressLogEveryN:  0,
	}
	for _, opt := range opts {
		opt(b)
	}
	return b, nil
}

// BulkInsertError reports a bulk insert failure.
//
// When DrainFailure is false, FailedChunkIndex is the index of a chunk
// that failed, and the caller can resume from
// inputs[FailedChunkIndex*batchSize:] after fixing the underlying issue.
// The chunk failed for one of two reasons:
//
//   - Its broadcast failed after exhausting retries. The returned hashes
//     cover chunks 0 to FailedChunkIndex-1, so len(hashes) equals
//     FailedChunkIndex. Chunks broadcast since the last drain were not
//     waited for.
//   - Its transaction was included in a block with a non-OK result code.
//     LastError carries the code and the node's Result.Log, and
//     hashes[FailedChunkIndex] is the failed transaction, so len(hashes)
//     is greater than FailedChunkIndex. The drain stops at that
//     transaction, so hashes[FailedChunkIndex+1:] were broadcast but not
//     checked and may have succeeded. Resuming from FailedChunkIndex sends
//     them again, and insert_records then inserts their records a second
//     time and charges the write fee again. To avoid that, wait for each
//     of those hashes, check its Result.Code, and resend only the chunks
//     that did not succeed.
//
// When DrainFailure is true, all broadcasts succeeded but waiting for
// inclusion (WaitTx) failed. FailedChunkIndex equals the total number of
// chunks broadcast (i.e. all of them); the broadcast hashes are returned
// as the first value alongside the error so the caller can investigate
// or poll inclusion separately.
type BulkInsertError struct {
	FailedChunkIndex int
	DrainFailure     bool
	LastError        error
}

func (e *BulkInsertError) Error() string {
	if e.DrainFailure {
		return fmt.Sprintf("bulk insert drain failed after %d chunks broadcast: %v",
			e.FailedChunkIndex, e.LastError)
	}
	return fmt.Sprintf("bulk insert failed at chunk %d: %v", e.FailedChunkIndex, e.LastError)
}

func (e *BulkInsertError) Unwrap() error {
	return e.LastError
}

// InsertAll chunks inputs into batchSize-sized groups, broadcasts each
// chunk pipelined (no wait between broadcasts), and drains the inflight
// queue every maxInflight broadcasts plus once at the end.
//
// Returns the tx hashes in submission order. On a chunk failure after
// retries, or when a drained transaction was included with a non-OK
// result code, returns the hashes broadcast so far plus a
// *BulkInsertError indicating where to resume.
//
// When WithProgressLogEveryN(n>0) is set, emits an INFO log every n chunks
// with chunks done / total / rate / ETA so operators have visibility into
// long-running loads. Without it, the only logs are the WARN lines on
// retry events (invalid nonce, mempool full, catching up) — which means
// silence between start and finish, which may be hours apart.
func (b *BulkInserter) InsertAll(
	ctx context.Context,
	inputs []sdktypes.InsertRecordInput,
) ([]kwiltypes.Hash, error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	chunks := chunkInputs(inputs, b.batchSize)
	allHashes := make([]kwiltypes.Hash, 0, len(chunks))
	inflight := make([]kwiltypes.Hash, 0, b.maxInflight)
	start := time.Now()
	rowsDone := 0

	for i, chunk := range chunks {
		hash, err := b.broadcastWithRetry(ctx, chunk)
		if err != nil {
			return allHashes, &BulkInsertError{FailedChunkIndex: i, LastError: err}
		}
		allHashes = append(allHashes, hash)
		inflight = append(inflight, hash)
		rowsDone += len(chunk)

		if b.progressLogEveryN > 0 && (i+1)%b.progressLogEveryN == 0 {
			b.logProgress(i+1, len(chunks), rowsDone, start)
		}

		if len(inflight) >= b.maxInflight {
			if err := b.drain(ctx, inflight, len(allHashes)-len(inflight)); err != nil {
				return allHashes, err
			}
			inflight = inflight[:0]
		}
	}

	if len(inflight) > 0 {
		if err := b.drain(ctx, inflight, len(allHashes)-len(inflight)); err != nil {
			return allHashes, err
		}
	}

	// Skip the terminal log if the in-loop tick already covered the last
	// chunk (i.e., len(chunks) is a multiple of progressLogEveryN); otherwise
	// emit so operators always see one final line for the load.
	if b.progressLogEveryN > 0 && len(chunks)%b.progressLogEveryN != 0 {
		b.logProgress(len(chunks), len(chunks), rowsDone, start)
	}

	return allHashes, nil
}

// logProgress emits a structured progress line. Best effort — the logger may
// be DiscardLogger (the default) in which case this is a no-op besides the
// time math, which is cheap. rowsDone is the cumulative count of input rows
// actually broadcast so far (sum of len(chunk) over completed chunks), so a
// partial final chunk doesn't get inflated to a full batchSize.
func (b *BulkInserter) logProgress(done, total, rowsDone int, start time.Time) {
	elapsed := time.Since(start)
	var chunksPerSec, etaSec float64
	if elapsed.Seconds() > 0 {
		chunksPerSec = float64(done) / elapsed.Seconds()
	}
	if chunksPerSec > 0 {
		etaSec = float64(total-done) / chunksPerSec
	}
	b.logger.Info("bulk_inserter: progress",
		"chunks_done", done,
		"chunks_total", total,
		"rows_done", rowsDone,
		"elapsed_sec", int(elapsed.Seconds()),
		"chunks_per_sec", chunksPerSec,
		"eta_sec", int(etaSec),
	)
}

func (b *BulkInserter) broadcastWithRetry(
	ctx context.Context,
	chunk []sdktypes.InsertRecordInput,
) (hash kwiltypes.Hash, retErr error) {
	var (
		nonce             int64
		nonceLoaded       bool
		transientAttempts int // counts ErrInvalidNonce + ErrMempoolFull tries
		catchupAttempts   int // counts "node is catching up" tries
		infraAttempts     int // counts pre-broadcast infra errors (see isInfraErr)
	)
	// On any error exit (attempt exhaustion, context cancellation during
	// backoff, or an unhandled error), drop the cached nonce. The reserved
	// nonce was never admitted to the network, so a subsequent InsertAll
	// would otherwise broadcast the next nonce first and only recover via
	// ErrInvalidNonce — wasting one round-trip every time. Forcing a fresh
	// GetAccount on the next call resyncs us with what the ledger actually
	// admitted. Idempotent with the ErrInvalidNonce path's reset.
	defer func() {
		if retErr != nil && nonceLoaded {
			b.resetNonce()
		}
	}()
	for {
		// Pull a fresh nonce only on the first attempt OR after an
		// ErrInvalidNonce reset. On ErrMempoolFull we keep the same nonce
		// because the tx was rejected at admission — the mempool's
		// expected nonce for this account hasn't moved.
		if !nonceLoaded {
			n, err := b.nextNonce(ctx)
			if err != nil {
				return kwiltypes.Hash{}, pkgerrors.Wrap(err, "fetch nonce")
			}
			nonce = n
			nonceLoaded = true
		}

		hash, err := b.broadcaster.InsertRecords(ctx, chunk,
			kwilclient.WithNonce(nonce),
			kwilclient.WithSyncBroadcast(false),
		)
		if err == nil {
			return hash, nil
		}

		switch {
		case errors.Is(err, kwiltypes.ErrInvalidNonce):
			if transientAttempts+1 >= b.maxAttempts {
				return kwiltypes.Hash{}, err
			}
			b.logger.Warn("bulk_inserter: invalid nonce, resetting cache",
				"attempt", transientAttempts+1, "nonce", nonce, "err", err)
			b.resetNonce()
			nonceLoaded = false // force re-fetch on next attempt
			if waitErr := b.backoff(ctx, transientAttempts); waitErr != nil {
				return kwiltypes.Hash{}, waitErr
			}
			transientAttempts++
		case errors.Is(err, kwiltypes.ErrMempoolFull):
			if transientAttempts+1 >= b.maxAttempts {
				return kwiltypes.Hash{}, err
			}
			b.logger.Warn("bulk_inserter: mempool full, backing off",
				"attempt", transientAttempts+1, "nonce", nonce, "err", err)
			// Keep nonceLoaded=true so we retry with the same nonce.
			if waitErr := b.backoff(ctx, transientAttempts); waitErr != nil {
				return kwiltypes.Hash{}, waitErr
			}
			transientAttempts++
		case isCatchingUpErr(err):
			// Catch-up gets its own larger budget — see WithCatchupMaxAttempts
			// rationale. Real catch-up events on a public RPC backend (sentry
			// replaying blocks after a peer flap) routinely run minutes long;
			// sharing the transient budget here is what previously aborted
			// 4-hour BulkInserter runs after just 75 seconds of waiting.
			if catchupAttempts+1 >= b.catchupMaxAttempts {
				return kwiltypes.Hash{}, err
			}
			b.logger.Warn("bulk_inserter: backend catching up, backing off",
				"attempt", catchupAttempts+1,
				"max_attempts", b.catchupMaxAttempts,
				"nonce", nonce, "err", err)
			// Keep nonceLoaded=true — the backend never admitted the tx, our
			// cached nonce is still correct.
			if waitErr := b.backoffCatchup(ctx, catchupAttempts); waitErr != nil {
				return kwiltypes.Hash{}, waitErr
			}
			catchupAttempts++
		case isInfraErr(err):
			// Pre-broadcast infra failure: KGW had no backend, TCP refused,
			// or DNS missed -- the request demonstrably never reached kwild,
			// so retrying with the same cached nonce is safe and won't
			// produce duplicate transactions. See WithInfraMaxAttempts and
			// isInfraErr for the exact patterns.
			if infraAttempts+1 >= b.infraMaxAttempts {
				return kwiltypes.Hash{}, err
			}
			b.logger.Warn("bulk_inserter: pre-broadcast infra error, backing off",
				"attempt", infraAttempts+1,
				"max_attempts", b.infraMaxAttempts,
				"nonce", nonce, "err", err)
			// Keep nonceLoaded=true — the backend never saw the tx.
			if waitErr := b.backoff(ctx, infraAttempts); waitErr != nil {
				return kwiltypes.Hash{}, waitErr
			}
			infraAttempts++
		default:
			return kwiltypes.Hash{}, err
		}
	}
}

func (b *BulkInserter) backoff(ctx context.Context, attempt int) error {
	delay := b.retryBackoff * time.Duration(attempt+1)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		return nil
	}
}

// backoffCatchup uses a longer base than backoff() because catch-up events
// typically resolve in tens of seconds, not single seconds. Linear ramp.
func (b *BulkInserter) backoffCatchup(ctx context.Context, attempt int) error {
	delay := b.catchupBackoff * time.Duration(attempt+1)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		return nil
	}
}

// isCatchingUpErr reports whether err is a kwild "node is catching up"
// rejection. kwild emits this from node/node.go as a raw errors.New and the
// RPC layer surfaces it as a BroadcastError with TxCode 65535
// (CodeUnknownError). There is no exported sentinel in kwil-db today, so we
// match by substring on the literal message kwild produces.
//
// TODO: replace with errors.Is(err, kwiltypes.ErrCatchingUp) once kwil-db
// exports a typed sentinel + dedicated TxCode (P1 follow-up tracked in
// 0MainnetPredictionMarket/6IncidentTriage-NodeCatchingUp-2026-04-21.md).
func isCatchingUpErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "node is catching up")
}

// isInfraErr reports whether err is an unambiguously *pre-broadcast*
// infrastructure failure -- the request never reached kwild, so retrying
// with the same cached nonce is safe and cannot produce duplicate
// transactions.
//
// Allowed patterns:
//   - "no available backend"  -- KGW returns this 500 when its active health
//     check has zero healthy upstreams. The request is rejected at the
//     gateway before any backend connection is opened.
//   - "connection refused"    -- TCP layer refused the connection. Nothing
//     was sent on the wire.
//   - "no such host"          -- DNS resolution failed. No connection
//     attempted.
//
// Deliberately excluded (mid-request / post-broadcast ambiguity):
//   - "EOF"                       -- can fire after kwild accepted the tx
//     and started replying; retry would re-broadcast the same payload at a
//     bumped nonce and duplicate the insert.
//   - "connection reset by peer"  -- can fire mid-response, same risk as EOF.
//   - "context deadline exceeded" -- the deadline can elapse while kwild
//     is processing the broadcast; retry has the same duplication risk.
//
// These ambiguous errors fall through to the default branch and bubble up
// to the caller's resume layer, which can recover via partial-progress
// slicing without risking duplicate inserts.
func isInfraErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "no available backend") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such host")
}

// drain waits for each hash in turn and returns a *BulkInsertError on the
// first failure. firstChunk is the chunk index of hashes[0], so hashes[i]
// belongs to chunk firstChunk+i.
//
// WaitTx returns a nil error once a transaction is included in a block,
// even when it failed, so drain also checks Result.Code. A non-OK code is
// reported with FailedChunkIndex set to that chunk and the node's
// Result.Log in LastError. An error from WaitTx itself is reported as a
// DrainFailure. The node sets Result on every included transaction; the
// nil checks only keep test doubles that return an empty response from
// panicking.
func (b *BulkInserter) drain(ctx context.Context, hashes []kwiltypes.Hash, firstChunk int) error {
	for i, h := range hashes {
		res, err := b.txClient.WaitTx(ctx, h, b.waitInterval)
		if err != nil {
			return &BulkInsertError{
				FailedChunkIndex: firstChunk + len(hashes),
				DrainFailure:     true,
				LastError:        pkgerrors.Wrapf(err, "wait for tx %s", h),
			}
		}
		if res != nil && res.Result != nil && res.Result.Code != uint32(kwiltypes.CodeOk) {
			return &BulkInsertError{
				FailedChunkIndex: firstChunk + i,
				LastError: fmt.Errorf("tx %s failed with code %d: %s",
					h, res.Result.Code, res.Result.Log),
			}
		}
	}
	return nil
}

func (b *BulkInserter) nextNonce(ctx context.Context) (int64, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.nonceInitialized {
		nonce := b.pendingNonce
		b.pendingNonce++
		return nonce, nil
	}

	account, err := b.txClient.GetAccount(ctx, b.accountID, kwiltypes.AccountStatusPending)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "get account")
	}

	nonce := account.Nonce + 1
	b.pendingNonce = nonce + 1
	b.nonceInitialized = true
	return nonce, nil
}

func (b *BulkInserter) resetNonce() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nonceInitialized = false
	b.pendingNonce = 0
}

func chunkInputs(inputs []sdktypes.InsertRecordInput, size int) [][]sdktypes.InsertRecordInput {
	if size <= 0 {
		size = 10
	}
	chunks := make([][]sdktypes.InsertRecordInput, 0, (len(inputs)+size-1)/size)
	for i := 0; i < len(inputs); i += size {
		end := i + size
		if end > len(inputs) {
			end = len(inputs)
		}
		chunks = append(chunks, inputs[i:end])
	}
	return chunks
}
