package realtime

import (
	"acrocuit/internal/logs"
	"acrocuit/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	spaceGroupChannelPrefix = "acrocuit:space-group:"
	listenerBufSize         = 8
)

var (
	ErrEmptySpaceGroupId = errors.New("realtime: space group id must not be empty")
	ErrClosed            = errors.New("realtime: hub is closed")
)

func SpaceGroupChannel(spaceGroupId models.SpaceGroupId) string {
	return spaceGroupChannelPrefix + string(spaceGroupId)
}

type cleanupRequest struct {
	spaceGroupId models.SpaceGroupId
	group        *group
	ch           chan string
}

type group struct {
	mu         sync.RWMutex
	listeners  map[chan string]struct{}
	subscribed bool
	removed    bool
}

type Hub struct {
	mu     sync.RWMutex
	groups map[models.SpaceGroupId]*group
	closed bool

	cleanupMu     sync.Mutex
	cleanupQueue  []cleanupRequest
	cleanupSignal chan struct{}

	client    *redis.Client
	sub       *redis.PubSub
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	closeOnce sync.Once
	closeErr  error
}

func NewHub(client *redis.Client) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	h := &Hub{
		groups:        make(map[models.SpaceGroupId]*group),
		cleanupSignal: make(chan struct{}, 1),
		client:        client,
		ctx:           ctx,
		cancel:        cancel,
	}

	h.wg.Add(1)
	go h.cleanupWorker()

	if client != nil {
		h.sub = client.Subscribe(ctx)
		h.wg.Add(1)
		go h.consumeMessages()
	}

	return h
}

func (h *Hub) Publish(ctx context.Context, spaceGroupId models.SpaceGroupId, event Event) error {
	if spaceGroupId == "" {
		return ErrEmptySpaceGroupId
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("realtime: failed to encode event %q: %w", event.Type, err)
	}

	if h.client == nil {
		h.broadcast(spaceGroupId, string(payload))
		return nil
	}

	redisChannel := SpaceGroupChannel(spaceGroupId)
	if err := h.client.Publish(ctx, redisChannel, payload).Err(); err != nil {
		return fmt.Errorf("realtime: failed to publish event %q: %w", event.Type, err)
	}

	return nil
}

func (h *Hub) consumeMessages() {
	defer h.wg.Done()

	msgCh := h.sub.Channel()
	for {
		select {
		case msg, ok := <-msgCh:
			if !ok {
				return
			}
			rawSpaceGroupId, found := strings.CutPrefix(msg.Channel, spaceGroupChannelPrefix)
			if !found {
				continue
			}
			spaceGroupId := models.SpaceGroupId(rawSpaceGroupId)
			h.broadcast(spaceGroupId, msg.Payload)
		case <-h.ctx.Done():
			return
		}
	}
}

func (h *Hub) broadcast(spaceGroupId models.SpaceGroupId, payload string) {
	h.mu.RLock()
	g := h.groups[spaceGroupId]
	h.mu.RUnlock()

	if g == nil {
		return
	}

	g.mu.RLock()
	defer g.mu.RUnlock()

	for ch := range g.listeners {
		select {
		case ch <- payload:
		default:
			logs.Out.Warn("listener buffer full, dropping event", zap.String("spaceGroupId", string(spaceGroupId)))
		}
	}
}

func (h *Hub) Listen(spaceGroupId models.SpaceGroupId) (<-chan string, func(), error) {
	if spaceGroupId == "" {
		return nil, nil, ErrEmptySpaceGroupId
	}

	for {
		g, err := h.acquireGroup(spaceGroupId)
		if err != nil {
			return nil, nil, err
		}

		g.mu.Lock()
		if g.removed {
			g.mu.Unlock()
			continue
		}

		if err := h.subscribe(g, spaceGroupId); err != nil {
			g.mu.Unlock()
			h.enqueueCleanup(cleanupRequest{spaceGroupId: spaceGroupId, group: g})
			return nil, nil, err
		}

		ch := make(chan string, listenerBufSize)
		g.listeners[ch] = struct{}{}
		g.mu.Unlock()

		var once sync.Once
		unsubscribe := func() {
			once.Do(func() { h.enqueueCleanup(cleanupRequest{spaceGroupId: spaceGroupId, group: g, ch: ch}) })
		}

		return ch, unsubscribe, nil
	}
}

func (h *Hub) acquireGroup(spaceGroupId models.SpaceGroupId) (*group, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil, ErrClosed
	}

	g, exists := h.groups[spaceGroupId]
	if !exists {
		g = &group{listeners: make(map[chan string]struct{})}
		h.groups[spaceGroupId] = g
	}

	return g, nil
}

func (h *Hub) subscribe(g *group, spaceGroupId models.SpaceGroupId) error {
	if h.sub == nil || g.subscribed {
		return nil
	}

	redisChannel := SpaceGroupChannel(spaceGroupId)
	if err := h.sub.Subscribe(h.ctx, redisChannel); err != nil {
		return fmt.Errorf("realtime: failed to subscribe space group %q: %w", spaceGroupId, err)
	}

	g.subscribed = true
	return nil
}

func (h *Hub) unsubscribe(g *group, spaceGroupId models.SpaceGroupId) {
	if h.sub == nil || !g.subscribed {
		return
	}

	g.subscribed = false

	redisChannel := SpaceGroupChannel(spaceGroupId)
	if err := h.sub.Unsubscribe(h.ctx, redisChannel); err != nil {
		logs.Out.Error("failed to unsubscribe space group", zap.String("spaceGroupId", string(spaceGroupId)), zap.Error(err))
	}
}

func (h *Hub) enqueueCleanup(req cleanupRequest) {
	if h.ctx.Err() != nil {
		return
	}

	h.cleanupMu.Lock()
	h.cleanupQueue = append(h.cleanupQueue, req)
	h.cleanupMu.Unlock()

	select {
	case h.cleanupSignal <- struct{}{}:
	default:
	}
}

func (h *Hub) cleanupWorker() {
	defer h.wg.Done()

	for {
		select {
		case <-h.cleanupSignal:
			h.cleanupMu.Lock()
			pending := h.cleanupQueue
			h.cleanupQueue = nil
			h.cleanupMu.Unlock()

			byGroup := make(map[*group][]cleanupRequest)
			for _, req := range pending {
				byGroup[req.group] = append(byGroup[req.group], req)
			}

			for g, reqs := range byGroup {
				if h.removeListeners(g, reqs) {
					h.release(reqs[0].spaceGroupId)
				}
			}
		case <-h.ctx.Done():
			return
		}
	}
}

func (h *Hub) removeListeners(g *group, reqs []cleanupRequest) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	for _, req := range reqs {
		if _, exists := g.listeners[req.ch]; exists {
			delete(g.listeners, req.ch)
			close(req.ch)
		}
	}

	return len(g.listeners) == 0 && !g.removed
}

func (h *Hub) release(spaceGroupId models.SpaceGroupId) {
	h.mu.RLock()
	g := h.groups[spaceGroupId]
	h.mu.RUnlock()

	if g == nil {
		return
	}

	g.mu.Lock()
	if len(g.listeners) > 0 {
		g.mu.Unlock()
		return
	}
	h.unsubscribe(g, spaceGroupId)
	g.mu.Unlock()

	h.mu.Lock()
	defer h.mu.Unlock()
	g.mu.Lock()
	defer g.mu.Unlock()

	if len(g.listeners) == 0 && !g.subscribed && !g.removed {
		g.removed = true
		delete(h.groups, spaceGroupId)
	}
}

func (h *Hub) Close() error {
	h.closeOnce.Do(func() {
		h.mu.Lock()
		h.closed = true
		h.mu.Unlock()

		h.cancel()
		if h.sub != nil {
			if err := h.sub.Close(); err != nil {
				h.closeErr = fmt.Errorf("realtime: failed to close redis subscription: %w", err)
			}
		}
		h.wg.Wait()

		h.mu.Lock()
		defer h.mu.Unlock()

		for spaceGroupId, g := range h.groups {
			g.mu.Lock()
			for ch := range g.listeners {
				close(ch)
			}
			clear(g.listeners)
			g.removed = true
			g.mu.Unlock()

			delete(h.groups, spaceGroupId)
		}
	})

	return h.closeErr
}
