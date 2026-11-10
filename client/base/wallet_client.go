package base

import (
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
	"github.com/coins-docs/coins-go-api/util"
)

// API endpoint constants
const (
	accountEndpoint            = "openapi/v1/account"
	configGetAllEndpoint       = "openapi/wallet/v1/config/getall"
	depositAddressEndpoint     = "openapi/wallet/v1/deposit/address"
	depositHistoryEndpoint     = "openapi/wallet/v1/deposit/history"
	withdrawHistoryEndpoint    = "openapi/wallet/v1/withdraw/history"
	withdrawApplyEndpoint      = "openapi/wallet/v1/withdraw/apply"
	transactionHistoryEndpoint = "openapi/v1/asset/transaction/history"
	addressWhitelistEndpoint   = "openapi/wallet/v1/withdraw/address-whitelist"
)

// WalletClient is the client for Wallet API operations
type WalletClient struct {
	httpClient *HTTPClient
}

// NewWalletClient creates a new WalletClient
func NewWalletClient(cfg *config.CoinsApiConfig) *WalletClient {
	return &WalletClient{
		httpClient: NewHTTPClient(cfg),
	}
}

// GetAccount gets account information
func (c *WalletClient) GetAccount(recvWindow *int64) (*model.AccountInfoResponse, error) {
	urlBuilder := util.NewUrlBuilder("")
	if recvWindow != nil {
		urlBuilder.AddParameter("recvWindow", *recvWindow)
	}

	var result model.AccountInfoResponse
	err := c.httpClient.Get(accountEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAllConfigs gets all wallet configurations
func (c *WalletClient) GetAllConfigs() ([]model.WalletAssetConfigVo, error) {
	var result []model.WalletAssetConfigVo
	err := c.httpClient.Get(configGetAllEndpoint, util.NewUrlBuilder(""), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetDepositAddress gets deposit address
func (c *WalletClient) GetDepositAddress(request *model.DepositAddressApiRequest) (*model.DepositAddress, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("coin", request.Coin).
		AddParameter("network", request.Network)

	var result model.DepositAddress
	err := c.httpClient.Get(depositAddressEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetDepositHistory gets deposit history
func (c *WalletClient) GetDepositHistory(
	coin *string,
	txId *string,
	status *int,
	statuses *string,
	startTime *int64,
	endTime *int64,
	offset *int,
	limit *int,
) ([]model.DepositRecordVo, error) {
	urlBuilder := util.NewUrlBuilder("").
		AddParameter("coin", coin).
		AddParameter("txId", txId).
		AddParameter("status", status).
		AddParameter("statuses", statuses).
		AddParameter("startTime", startTime).
		AddParameter("endTime", endTime).
		AddParameter("offset", offset).
		AddParameter("limit", limit)

	var result []model.DepositRecordVo
	err := c.httpClient.Get(depositHistoryEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetWithdrawHistory gets withdraw history
func (c *WalletClient) GetWithdrawHistory(request *model.WithdrawHistoryQueryRequest) ([]model.WithdrawRecordVo, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("coin", request.Coin).
		AddParameter("withdrawOrderId", request.WithdrawOrderId).
		AddParameter("status", request.Status).
		AddParameter("startTime", request.StartTime).
		AddParameter("endTime", request.EndTime).
		AddParameter("offset", request.Offset).
		AddParameter("limit", request.Limit)

	var result []model.WithdrawRecordVo
	err := c.httpClient.Get(withdrawHistoryEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApplyWithdraw applies for withdrawal
func (c *WalletClient) ApplyWithdraw(request *model.WithdrawApplyRequest) (*model.WithdrawApplyVo, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var result model.WithdrawApplyVo
	err := c.httpClient.PostWithBody(withdrawApplyEndpoint, request, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetTransactionHistory gets transaction history
func (c *WalletClient) GetTransactionHistory(request *model.GetTransactionHistoryRequest) (*model.GetTransactionHistoryResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("tokenId", request.TokenId).
		AddParameter("startTime", request.StartTime).
		AddParameter("endTime", request.EndTime).
		AddParameter("subUserId", request.SubUserId).
		AddParameter("pageNum", request.PageNum).
		AddParameter("pageSize", request.PageSize)

	var result model.GetTransactionHistoryResponse
	err := c.httpClient.Get(transactionHistoryEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAddressWhitelist gets address whitelist
func (c *WalletClient) GetAddressWhitelist(request *model.WithdrawWhitelistQueryRequest) ([]model.AddressWhitelistVo, error) {
	urlBuilder := util.NewUrlBuilder("").
		AddParameter("coin", request.Coin).
		AddParameter("network", request.Network).
		AddParameter("address", request.Address)

	var result []model.AddressWhitelistVo
	err := c.httpClient.Get(addressWhitelistEndpoint, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
