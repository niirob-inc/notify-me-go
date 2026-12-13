> **Deprecated.** notify-me is now **Sendgong**. Use [github.com/sendgong/sendgong-go](https://github.com/sendgong/sendgong-go) (`go get github.com/sendgong/sendgong-go`) instead; this repository is archived and gets no further releases.

# notify-me Go SDK

`github.com/niirob-inc/notify-me-go`: SMS, WhatsApp, Telegram and email with
channel fallback, webhooks and billing. No dependencies; Go 1.23+.

```sh
go get github.com/niirob-inc/notify-me-go@latest
```

```go
import notifyme "github.com/niirob-inc/notify-me-go"
```

```go
client, err := notifyme.New(os.Getenv("NOTIFY_ME_API_KEY"))
if err != nil {
	return err
}
sent, err := client.Messages.Send(ctx, notifyme.SendOutboundBody{
	ClientRef: "order-1042-shipped", // your id for this send: a retry never sends it twice
	Recipient: notifyme.OutboundRecipientBody{Ref: "cust_1", Phone: notifyme.Ptr("+233200000000")},
	Category:  notifyme.SendOutboundBodyCategoryUtility,
	Content:   notifyme.Content{Sms: &notifyme.SMSContent{SenderId: "YourSender", Text: notifyme.Ptr("Hello")}},
})
```

- **Context first, functional options**: `New(key, WithBaseURL(…), WithTimeout(…),
  WithMaxRetries(…), WithAPIVersion("2026-12-11"), WithHTTPClient(…),
  WithOnRequest(…))`; per call `WithIdempotencyKey`, `WithCallTimeout`, …
- **Retries**: idempotent requests (GET, PUT, DELETE, a send, which is idempotent
  through its `clientRef`, a cancel, anything with an Idempotency-Key) on
  408, 425, 429 and 5xx and on a lost connection. Retry-After is honoured,
  otherwise exponential backoff with full jitter. Default 2 retries.
- **Typed errors**: `errors.Is(err, notifyme.ErrRateLimit)` and the other
  `Err*` kinds; `errors.As` into `*APIError` (status, code, field errors,
  request id, Retry-After), `*ConnectionError`, `*DecodeError`,
  `*ConfigurationError`.
- **Pagination**: `for m, err := range client.Messages.Iterate(ctx, params)`
  (`iter.Seq2`), fetching lazily.
- **Webhooks**: `VerifyWebhook(rawBody, r.Header, secret)` checks the HMAC
  and the timestamp tolerance, then returns the event with its id to dedupe
  on, taken from the signed body (`IDSigned`; the legacy `message.status`
  body has none) and `X-Webhook-Id` as `WebhookID`, the event-log cursor.
- **Any operation**: `client.Do(ctx, method, path, query, body, &out)` with
  `Path("/v1/x/{id}", id)` for safe path parameters.
- **Security**: https only (http for localhost, or `WithInsecureHTTP`), and
  redirects are never followed, so the key cannot leave for another host.

## Development

The models (`models.gen.go`) are generated from
`../openapi.public.3.0.json`, which notify-me's `task openapi:snapshot`
keeps current. After a spec change, run `go generate ./...`.
`go test ./...` runs the unit tests, the generation check
(`TestModelsAreCurrent`, skipped with `-short`) and the shared conformance
suite (`../conformance`, which needs `node`).

