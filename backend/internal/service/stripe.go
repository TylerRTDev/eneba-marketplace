package service

import (
	"fmt"
	"os"

	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/checkout/session"
	"github.com/stripe/stripe-go/v79/webhook"
)

type StripeService struct {
	secretKey string
}

func NewStripeService() *StripeService {
	return &StripeService{
		secretKey: os.Getenv("STRIPE_SECRET_KEY"),
	}
}

type CheckoutSessionResult struct {
	SessionID string `json:"session_id"`
	URL       string `json:"url"`
}

func (s *StripeService) CreateCheckoutSession(orderID int64, amount float64, successURL, cancelURL string) (*CheckoutSessionResult, error) {
	if s.secretKey == "" {
		return nil, fmt.Errorf("STRIPE_SECRET_KEY is not set")
	}

	stripe.Key = s.secretKey

	params := &stripe.CheckoutSessionParams{
		Params: stripe.Params{
			Metadata: map[string]string{
				"order_id": fmt.Sprintf("%d", orderID),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String("eur"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("Marketplace Order"),
					},
					UnitAmount: stripe.Int64(int64(amount * 100)), // cents
				},
				Quantity: stripe.Int64(1),
			},
		},
	}

	sess, err := session.New(params)
	if err != nil {
		return nil, fmt.Errorf("stripe create session: %w", err)
	}

	return &CheckoutSessionResult{
		SessionID: sess.ID,
		URL:       sess.URL,
	}, nil
}

func (s *StripeService) VerifyWebhookSignature(payload []byte, sigHeader string) (bool, error) {
	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if secret == "" {
		return false, fmt.Errorf("STRIPE_WEBHOOK_SECRET is not set")
	}

	event, err := webhook.ConstructEvent(payload, sigHeader, secret)
	if err != nil {
		return false, fmt.Errorf("webhook signature verification: %w", err)
	}

	return event.Type != "", nil
}