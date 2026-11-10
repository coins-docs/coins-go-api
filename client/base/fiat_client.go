package base

import (
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
	"github.com/coins-docs/coins-go-api/util"
)

// Fiat API endpoint constants
const (
	supportChannelEndpoint         = "openapi/fiat/v1/support-channel"
	fiatOrderDetailsEndpoint       = "openapi/fiat/v1/details"
	fiatTransactionHistoryEndpoint = "openapi/fiat/v1/history"
	cashOutEndpoint                = "openapi/fiat/v1/cash-out"
	generateQrCodeEndpoint         = "openapi/fiat/v1/generate_qr_code"
	generateStaticQrCodeEndpoint   = "openapi/fiat/v1/generate/static/qr_code"
	cancelQrCodeEndpoint           = "openapi/fiat/v1/cancel_qr_code"
	updateQrCodeEndpoint           = "openapi/fiat/v1/update/qr_code"
	getQrCodeEndpoint              = "openapi/fiat/v1/get_qr_code"
	getStaticQrCodeListEndpoint    = "openapi/fiat/v1/get_qr_code/static/list"
)

// FiatClient is the client for Fiat API operations
type FiatClient struct {
	httpClient *HTTPClient
}

// NewFiatClient creates a new FiatClient
func NewFiatClient(cfg *config.CoinsApiConfig) *FiatClient {
	return &FiatClient{
		httpClient: NewHTTPClient(cfg),
	}
}

// GetSupportedChannels queries supported fiat channels
func (c *FiatClient) GetSupportedChannels(request *model.FiatChannelConfigRequest) ([]model.FiatChannelConfigResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(supportChannelEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	return model.UnmarshalAPIResponseData[[]model.FiatChannelConfigResponse](response)
}

// GetOrderDetails gets fiat order details
func (c *FiatClient) GetOrderDetails(request *model.FiatOrderDetailsRequest) (*model.FiatOrderCommonResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("internalOrderId", request.InternalOrderId).
		AddParameter("externalOrderId", request.ExternalOrderId)

	var response model.APIResponse
	err := c.httpClient.Get(fiatOrderDetailsEndpoint, urlBuilder, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.FiatOrderCommonResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetTransactionHistory queries fiat transaction history
func (c *FiatClient) GetTransactionHistory(request *model.QueryFiatOrderRequest) ([]model.FiatOrderCommonResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(fiatTransactionHistoryEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	// Try to unmarshal as wrapped response (with total and data fields)
	historyResp, err := model.UnmarshalAPIResponseData[model.FiatTransactionHistoryResponse](response)
	if err == nil && len(historyResp.Data) > 0 {
		return historyResp.Data, nil
	}

	// Fallback: try to unmarshal directly as array
	return model.UnmarshalAPIResponseData[[]model.FiatOrderCommonResponse](response)
}

// CashOut executes fiat withdrawal operations
func (c *FiatClient) CashOut(request *model.FiatCashOutRequest) (*model.FiatCashOutResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostJSON(cashOutEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.FiatCashOutResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateQrCode generates payment QR code
func (c *FiatClient) GenerateQrCode(request *model.OpenApiQrCodeGenerateRequest) (*model.OpenApiQrCodeGenerateResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(generateQrCodeEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.OpenApiQrCodeGenerateResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GenerateStaticQrCode generates static QR code
func (c *FiatClient) GenerateStaticQrCode(request *model.OpenApiStaticQrCodeGenerateRequest) (*model.OpenApiStaticQrCodeGenResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(generateStaticQrCodeEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.OpenApiStaticQrCodeGenResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// CancelQrCode cancels existing QR code
func (c *FiatClient) CancelQrCode(request *model.FiatCancelQrCodeRequest) (*model.OpenApiCancelQrCodeResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(cancelQrCodeEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.OpenApiCancelQrCodeResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateQrCode updates QR code status
func (c *FiatClient) UpdateQrCode(request *model.OpenApiUpdateQrCodeRequest) (*model.OpenApiUpdateQrCodeResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	var response model.APIResponse
	err := c.httpClient.PostWithBody(updateQrCodeEndpoint, request, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.OpenApiUpdateQrCodeResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetQrCode retrieves QR code information
func (c *FiatClient) GetQrCode(request *model.GetQrCodeRequest) (*model.OpenApiQrCodeGenerateResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("requestId", request.RequestId)

	var response model.APIResponse
	err := c.httpClient.Get(getQrCodeEndpoint, urlBuilder, &response)
	if err != nil {
		return nil, err
	}

	result, err := model.UnmarshalAPIResponseData[model.OpenApiQrCodeGenerateResponse](response)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetStaticQrCodeList gets static QR code list
func (c *FiatClient) GetStaticQrCodeList(request *model.GetStaticQrCodeListRequest) ([]model.OpenApiQrCodeResponse, error) {
	urlBuilder := util.NewUrlBuilder("").
		AddParameter("status", request.Status)

	var response model.APIResponse
	err := c.httpClient.Get(getStaticQrCodeListEndpoint, urlBuilder, &response)
	if err != nil {
		return nil, err
	}

	return model.UnmarshalAPIResponseData[[]model.OpenApiQrCodeResponse](response)
}
