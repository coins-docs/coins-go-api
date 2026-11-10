package client

import (
	"github.com/coins-docs/coins-go-api/client/base"
	"github.com/coins-docs/coins-go-api/config"
)

// CoinsApiClient is the main client that aggregates all sub-clients
type CoinsApiClient struct {
	wallet      *base.WalletClient
	spotTrading *base.SpotTradingClient
	convert     *base.ConvertClient
	fiat        *base.FiatClient
	payment     *base.InvoicePaymentClient
	p2pTransfer *base.P2pTransferClient
}

// NewCoinsApiClient creates a new CoinsApiClient with the given configuration
func NewCoinsApiClient(cfg *config.CoinsApiConfig) *CoinsApiClient {
	return &CoinsApiClient{
		wallet:      base.NewWalletClient(cfg),
		spotTrading: base.NewSpotTradingClient(cfg),
		convert:     base.NewConvertClient(cfg),
		fiat:        base.NewFiatClient(cfg),
		payment:     base.NewInvoicePaymentClient(cfg),
		p2pTransfer: base.NewP2pTransferClient(cfg),
	}
}

// Wallet returns the Wallet API client
func (c *CoinsApiClient) Wallet() *base.WalletClient {
	return c.wallet
}

// SpotTrading returns the Spot Trading API client
func (c *CoinsApiClient) SpotTrading() *base.SpotTradingClient {
	return c.spotTrading
}

// Convert returns the Convert API client
func (c *CoinsApiClient) Convert() *base.ConvertClient {
	return c.convert
}

// Fiat returns the Fiat API client
func (c *CoinsApiClient) Fiat() *base.FiatClient {
	return c.fiat
}

// Payment returns the Invoice Payment API client
func (c *CoinsApiClient) Payment() *base.InvoicePaymentClient {
	return c.payment
}

// P2pTransfer returns the P2P Transfer API client
func (c *CoinsApiClient) P2pTransfer() *base.P2pTransferClient {
	return c.p2pTransfer
}
