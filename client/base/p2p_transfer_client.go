package base

import (
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
	"github.com/coins-docs/coins-go-api/util"
)

// P2P Transfer API endpoint constants
const (
	cryptoAccountsEndpoint = "openapi/account/v3/crypto-accounts"
	p2pTransferEndpoint    = "openapi/transfer/v3/transfers"
	queryTransferEndpoint  = "openapi/transfer/v3/transfers"
)

// P2pTransferClient is the client for P2P Transfer API operations
type P2pTransferClient struct {
	httpClient *HTTPClient
}

// NewP2pTransferClient creates a new P2pTransferClient
func NewP2pTransferClient(cfg *config.CoinsApiConfig) *P2pTransferClient {
	return &P2pTransferClient{
		httpClient: NewHTTPClient(cfg),
	}
}

// GetCryptoAccounts gets crypto accounts information
func (c *P2pTransferClient) GetCryptoAccounts(currency *string) (*model.GetBalancesResponse, error) {
	urlBuilder := util.NewUrlBuilder("").
		AddParameter("currency", currency)

	var result model.GetBalancesResponse
	err := c.httpClient.Get(cryptoAccountsEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ExecuteTransfer executes P2P transfer
func (c *P2pTransferClient) ExecuteTransfer(request *model.TransferApiRequest) (*model.TransferApiVo, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.TransferApiResponse
	err := c.httpClient.PostWithBody(p2pTransferEndpoint, request, &response)
	if err != nil {
		return nil, err
	}
	return response.Transfer, nil
}

// QueryTransfers queries transfer history
func (c *P2pTransferClient) QueryTransfers(
	clientTransferId *string,
	page *int,
	perPage *int,
	toAddress *string,
	fromAddress *string,
	recvWindow *int64,
) (*model.GetTransfersResponse, error) {
	urlBuilder := util.NewUrlBuilder("").
		AddParameter("client_transfer_id", clientTransferId).
		AddParameter("page", page).
		AddParameter("per_page", perPage).
		AddParameter("to_address", toAddress).
		AddParameter("from_address", fromAddress).
		AddParameter("recvWindow", recvWindow)

	var result model.GetTransfersResponse
	err := c.httpClient.Get(queryTransferEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
