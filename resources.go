package notifyme

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"strings"
)

// Messages sends and follows messages (/v1/outbound-messages).
type Messages struct{ c *Client }

// Send sends one message through the channel order. A send is idempotent
// through its ClientRef, which is required: derive it from what the send is
// about (order-1042-shipped), so a retry from anywhere (this client, a job
// runner, a restarted process) reuses it and the message is never sent
// twice. A send without one is refused with *ConfigurationError before any
// request.
func (m *Messages) Send(ctx context.Context, in SendOutboundBody, opts ...CallOption) (*SendOutboundResponseBody, error) {
	if strings.TrimSpace(in.ClientRef) == "" {
		return nil, &ConfigurationError{Msg: "ClientRef is required: give each send your own id, derived from what it is about (for example order-1042-shipped), so a retry never sends it twice"}
	}
	var out SendOutboundResponseBody
	return &out, m.c.do(ctx, http.MethodPost, "/v1/outbound-messages", nil, in, &out, true, opts)
}

// Get reads a message with its attempts and cost.
func (m *Messages) Get(ctx context.Context, id string, opts ...CallOption) (*OutboundMessageView, error) {
	p, err := Path("/v1/outbound-messages/{id}", id)
	if err != nil {
		return nil, err
	}
	var out OutboundMessageView
	return &out, m.c.do(ctx, http.MethodGet, p, nil, nil, &out, false, opts)
}

// Cancel stops a message's further channels. Cancelling twice is harmless.
func (m *Messages) Cancel(ctx context.Context, id string, opts ...CallOption) (*OutboundMessageView, error) {
	p, err := Path("/v1/outbound-messages/{id}/cancel", id)
	if err != nil {
		return nil, err
	}
	var out OutboundMessageView
	return &out, m.c.do(ctx, http.MethodPost, p, nil, nil, &out, true, opts)
}

// List reads one page, newest first; pass NextAfter back as After for the next.
func (m *Messages) List(ctx context.Context, params *ListOutboundMessagesParams, opts ...CallOption) (*ListOutboundResponseBody, error) {
	var out ListOutboundResponseBody
	return &out, m.c.do(ctx, http.MethodGet, "/v1/outbound-messages", params, nil, &out, false, opts)
}

// Iterate yields every message matching params, fetching a page only when
// the one before it is used up; breaking out of the loop stops fetching.
func (m *Messages) Iterate(ctx context.Context, params *ListOutboundMessagesParams, opts ...CallOption) iter.Seq2[OutboundMessageView, error] {
	return paginate(func(after *string) ([]OutboundMessageView, *string, error) {
		p := ListOutboundMessagesParams{}
		if params != nil {
			p = *params
		}
		p.After = after
		page, err := m.List(ctx, &p, opts...)
		if err != nil {
			return nil, nil, err
		}
		return deref(page.Items), page.NextAfter, nil
	})
}

// FindByClientRef is the message sent under clientRef, or nil when there is none.
func (m *Messages) FindByClientRef(ctx context.Context, clientRef string, opts ...CallOption) (*OutboundMessageView, error) {
	page, err := m.List(ctx, &ListOutboundMessagesParams{ClientRef: &clientRef}, opts...)
	if err != nil {
		return nil, err
	}
	for _, it := range deref(page.Items) {
		if it.ClientRef == clientRef {
			return &it, nil
		}
	}
	return nil, nil
}

// Account reads the workspace (/v1/account, /v1/channels).
type Account struct{ c *Client }

// Get reads the account with its channel balances.
func (a *Account) Get(ctx context.Context, opts ...CallOption) (*AccountResponseBody, error) {
	var out AccountResponseBody
	return &out, a.c.do(ctx, http.MethodGet, "/v1/account", nil, nil, &out, false, opts)
}

// Channels lists the channels the account can send on and why each is or is not used.
func (a *Account) Channels(ctx context.Context, opts ...CallOption) (*ChannelsResponseBody, error) {
	var out ChannelsResponseBody
	return &out, a.c.do(ctx, http.MethodGet, "/v1/channels", nil, nil, &out, false, opts)
}

// WebhookEndpoints manages webhook endpoints (/v1/webhook-endpoints).
type WebhookEndpoints struct{ c *Client }

// Create adds an endpoint. Its secret is in this response only: store it.
// Not retried: a repeat would create a second endpoint.
func (w *WebhookEndpoints) Create(ctx context.Context, in WebhookEndpointCreate, opts ...CallOption) (*CreatedWebhookEndpointResponseBody, error) {
	var out CreatedWebhookEndpointResponseBody
	return &out, w.c.do(ctx, http.MethodPost, "/v1/webhook-endpoints", nil, in, &out, false, opts)
}

// Webhook is the single-URL webhook subscription and its event log
// (/v1/webhook, /v1/webhook-events).
type Webhook struct{ c *Client }

// Set creates or replaces the subscription.
func (w *Webhook) Set(ctx context.Context, in WebhookBody, opts ...CallOption) (*WebhookResponseBody, error) {
	var out WebhookResponseBody
	return &out, w.c.do(ctx, http.MethodPut, "/v1/webhook", nil, in, &out, false, opts)
}

// WebhookEvent is one logged event. Payload is the event body exactly as
// notify-me sent it (the generated WebhookEventView decodes it to any, which
// loses number precision and key order).
type WebhookEvent struct {
	ID              string          `json:"id"`
	Type            string          `json:"type"`
	Version         int64           `json:"version"`
	Sequence        int64           `json:"sequence"`
	OccurredAt      string          `json:"occurredAt"`
	SubjectID       *string         `json:"subjectId,omitempty"`
	RecipientErased bool            `json:"recipientErased,omitempty"`
	Payload         json.RawMessage `json:"payload"`
}

// WebhookEventPage is one page of the event log.
type WebhookEventPage struct {
	Items     []WebhookEvent `json:"items"`
	NextAfter *string        `json:"nextAfter,omitempty"`
}

// Events reads one page of the event log, to catch up on missed deliveries.
func (w *Webhook) Events(ctx context.Context, params *ListWebhookEventsParams, opts ...CallOption) (*WebhookEventPage, error) {
	var out WebhookEventPage
	return &out, w.c.do(ctx, http.MethodGet, "/v1/webhook-events", params, nil, &out, false, opts)
}

// RequestLogs reads the requests made with this workspace's API keys over
// the last 30 days (/v1/request-logs; account:read).
type RequestLogs struct{ c *Client }

// List reads one page: newest first, older with Before; or with After,
// oldest first and a few seconds behind, for a tail (keep NextAfter).
func (l *RequestLogs) List(ctx context.Context, params *ListRequestLogsParams, opts ...CallOption) (*RequestLogsResponseBody, error) {
	var out RequestLogsResponseBody
	return &out, l.c.do(ctx, http.MethodGet, "/v1/request-logs", params, nil, &out, false, opts)
}

// Email is the batch email endpoint (/v1/email).
type Email struct{ c *Client }

// Send sends an email batch. idempotencyKey makes it safe to retry: the same
// key returns the original batch.
func (e *Email) Send(ctx context.Context, in SendEmailBody, idempotencyKey string, opts ...CallOption) (*SendSmsResponseBody, error) {
	if idempotencyKey == "" {
		return nil, &ConfigurationError{"an email send needs an idempotency key"}
	}
	var out SendSmsResponseBody
	return &out, e.c.do(ctx, http.MethodPost, "/v1/email", nil, in, &out, false, append(opts, WithIdempotencyKey(idempotencyKey)))
}

// Telegram issues Telegram deep links (/v1/telegram/link-tokens).
type Telegram struct{ c *Client }

// CreateLinkToken issues a link a recipient opens to connect their chat.
func (t *Telegram) CreateLinkToken(ctx context.Context, in TelegramLinkTokenBody, opts ...CallOption) (*TelegramLinkTokenResponseBody, error) {
	var out TelegramLinkTokenResponseBody
	return &out, t.c.do(ctx, http.MethodPost, "/v1/telegram/link-tokens", nil, in, &out, false, opts)
}

// paginate walks pages lazily.
func paginate[T any](fetch func(after *string) ([]T, *string, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var after *string
		for {
			items, next, err := fetch(after)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, it := range items {
				if !yield(it, nil) {
					return
				}
			}
			if next == nil || *next == "" {
				return
			}
			after = next
		}
	}
}

func deref[T any](p *[]T) []T {
	if p == nil {
		return nil
	}
	return *p
}
