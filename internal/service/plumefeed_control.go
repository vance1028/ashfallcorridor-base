package service

import (
	"context"
	"time"

	"ashfall-corridor-control/internal/plumefeed"
)

type PlumeFeedControl struct {
	manager  *plumefeed.Manager
	capacity *plumefeed.Capacity
	lease    plumefeed.FenceLease
	bus      *plumefeed.Broadcaster
}

func NewPlumeFeedControl(manager *plumefeed.Manager) *PlumeFeedControl {
	if manager == nil {
		manager = plumefeed.NewManager()
	}
	return &PlumeFeedControl{manager: manager, capacity: plumefeed.NewCapacity(), bus: plumefeed.NewBroadcaster()}
}

func (c *PlumeFeedControl) Open(scope plumefeed.Scope, expected int, labels map[string]string) (plumefeed.Stream, error) {
	return c.manager.Open(scope, expected, labels)
}

func (c *PlumeFeedControl) Append(ctx context.Context, key string, index int, digest string, payload []byte) (bool, error) {
	return c.manager.Append(ctx, key, index, digest, payload)
}

func (c *PlumeFeedControl) Snapshot(key string) (plumefeed.Stream, bool) {
	return c.manager.Snapshot(key)
}

func (c *PlumeFeedControl) Finalize(ctx context.Context, key string, version int64, checksum string, audit func(plumefeed.Record) error) (plumefeed.Record, error) {
	return c.manager.Finalize(ctx, key, version, checksum, audit)
}

func (c *PlumeFeedControl) AwaitComplete(ctx context.Context, key string) error {
	return c.manager.AwaitComplete(ctx, key)
}

func (c *PlumeFeedControl) Decode(ctx context.Context, timeout time.Duration, decoder plumefeed.Decoder, codec string, payload []byte) ([]byte, error) {
	decodeCtx, cancel := plumefeed.DerivedContext(ctx, timeout)
	defer cancel()
	if err := decodeCtx.Err(); err != nil {
		return nil, err
	}
	return plumefeed.Decode(decoder, codec, payload)
}

func (c *PlumeFeedControl) ReserveChannel(scope string, limit int) error {
	return c.capacity.Reserve(scope, limit)
}

func (c *PlumeFeedControl) ChannelUsage(scope string) int { return c.capacity.Used(scope) }

func (c *PlumeFeedControl) AcquireWorker(owner string, now time.Time, ttl time.Duration) (uint64, bool) {
	return c.lease.Acquire(owner, now, ttl)
}

func (c *PlumeFeedControl) CommitWorker(owner string, token uint64, now time.Time) bool {
	return c.lease.Commit(owner, token, now)
}

func (c *PlumeFeedControl) WaitRetry(ctx context.Context, delay time.Duration) error {
	return plumefeed.WaitRetry(ctx, delay)
}

func (c *PlumeFeedControl) WrapAndClassify(operation string, err error) (int, string) {
	return plumefeed.Classify(plumefeed.Wrap(operation, err))
}

func (c *PlumeFeedControl) RunLimited(ctx context.Context, limiter *plumefeed.Limiter, operation func() error) error {
	return limiter.Run(ctx, operation)
}

func (c *PlumeFeedControl) DecodeBatch(ctx context.Context, tracker *plumefeed.ResourceTracker, inputs [][]byte, decode func([]byte) error) error {
	return plumefeed.DecodeBatch(ctx, tracker, inputs, decode)
}

func (c *PlumeFeedControl) Subscribe(buffer int) (<-chan []byte, func()) {
	return c.bus.Subscribe(buffer)
}

func (c *PlumeFeedControl) Publish(payload []byte) { c.bus.Publish(payload) }

func (c *PlumeFeedControl) Deliver(ctx context.Context, sink plumefeed.Sink, payload []byte, attempts int, wait time.Duration) error {
	return plumefeed.Deliver(ctx, sink, payload, attempts, wait)
}

func (c *PlumeFeedControl) RunWorker(ctx context.Context, source <-chan []byte, handle func([]byte) error) error {
	return plumefeed.RunWorker(ctx, source, handle)
}
