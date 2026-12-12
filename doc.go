// Package notifyme is the Go client for the notify-me messaging API: SMS,
// WhatsApp, Telegram and email with channel fallback, webhooks and billing.
//
//	client, err := notifyme.New(os.Getenv("NOTIFY_ME_API_KEY"))
//	if err != nil { ... }
//	sent, err := client.Messages.Send(ctx, notifyme.SendOutboundBody{
//		ClientRef: "order-1042-shipped", // your id for this send: a retry never sends it twice
//		Recipient: notifyme.OutboundRecipientBody{Ref: "cust_1", Phone: notifyme.Ptr("+233200000000")},
//		Category:  notifyme.SendOutboundBodyCategoryUtility,
//		Content:   notifyme.Content{Sms: &notifyme.SMSContent{SenderId: "YourSender", Text: notifyme.Ptr("Hello")}},
//	})
//
// Every error is typed: test it with errors.Is against the Err* kinds
// (errors.Is(err, notifyme.ErrRateLimit)) or read the details with errors.As
// into *APIError. Idempotent requests are retried on 408, 425, 429 and 5xx
// and on a lost connection, honouring Retry-After; a send is idempotent
// through its ClientRef, which every send must carry.
//
// The models (models.gen.go) are generated from the public OpenAPI
// document; the rest is written by hand. The package has no dependencies.
package notifyme
