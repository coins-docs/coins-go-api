package base

import (
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/exception"
	"github.com/coins-docs/coins-go-api/model"
	"github.com/coins-docs/coins-go-api/util"
)

// SpotTrading API endpoint URLs
const (
	myTradesURL      = "openapi/v1/myTrades"
	tradeFeeURL      = "openapi/v1/asset/tradeFee"
	orderTestURL     = "openapi/v1/order/test"
	orderURL         = "openapi/v1/order"
	openOrdersURL    = "openapi/v1/openOrders"
	historyOrdersURL = "openapi/v1/historyOrders"
	cancelReplaceURL = "openapi/v1/order/cancelReplace"
)

// SpotTradingClient is the client for Spot Trading API operations
type SpotTradingClient struct {
	httpClient *HTTPClient
}

// NewSpotTradingClient creates a new SpotTradingClient
func NewSpotTradingClient(cfg *config.CoinsApiConfig) *SpotTradingClient {
	return &SpotTradingClient{
		httpClient: NewHTTPClient(cfg),
	}
}

// GetMyTrades gets account trade list
func (c *SpotTradingClient) GetMyTrades(request *model.HistoryTradeRequest) ([]model.TradeVo, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("symbol", request.Symbol)

	if request.OrderId != nil && *request.OrderId > 0 {
		urlBuilder.AddParameter("orderId", *request.OrderId)
	}
	if request.StartTime != nil && *request.StartTime > 0 {
		urlBuilder.AddParameter("startTime", *request.StartTime)
	}
	if request.EndTime != nil && *request.EndTime > 0 {
		urlBuilder.AddParameter("endTime", *request.EndTime)
	}
	if request.FromId != nil && *request.FromId > 0 {
		urlBuilder.AddParameter("fromId", *request.FromId)
	}
	if request.Limit != nil && *request.Limit > 0 {
		urlBuilder.AddParameter("limit", *request.Limit)
	}

	var result []model.TradeVo
	err := c.httpClient.Get(myTradesURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetTradeFee gets trade fee for symbols
func (c *SpotTradingClient) GetTradeFee(request *model.TradeFeeRequest) ([]model.TradeFeeResponse, error) {
	if request != nil {
		if err := util.Validate(request); err != nil {
			return nil, err
		}
	}

	urlBuilder := util.NewUrlBuilder("")
	if request != nil && request.Symbol != nil && len(*request.Symbol) > 0 {
		urlBuilder.AddParameter("symbol", *request.Symbol)
	}

	var result []model.TradeFeeResponse
	err := c.httpClient.Get(tradeFeeURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// buildNewOrderUrlBuilder builds UrlBuilder for new order request
func buildNewOrderUrlBuilder(request *model.NewOrderRequest) *util.UrlBuilder {
	return util.NewUrlBuilder("").
		AddParameter("symbol", request.Symbol).
		AddParameter("side", request.Side).
		AddParameter("type", request.Type).
		AddParameter("timeInForce", request.TimeInForce).
		AddParameter("quantity", request.Quantity).
		AddParameter("quoteOrderQty", request.QuoteOrderQty).
		AddParameter("price", request.Price).
		AddParameter("newClientOrderId", request.NewClientOrderId).
		AddParameter("stopPrice", request.StopPrice).
		AddParameter("newOrderRespType", request.NewOrderRespType).
		AddParameter("stpFlag", request.StpFlag)
}

// TestNewOrder tests new order creation (validation only)
func (c *SpotTradingClient) TestNewOrder(request *model.NewOrderRequest) (interface{}, error) {
	if request == nil {
		return nil, exception.NewCoinsApiException(-1, "Request cannot be null")
	}
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := buildNewOrderUrlBuilder(request)
	var result interface{}
	err := c.httpClient.Post(orderTestURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// NewOrder creates a new order
func (c *SpotTradingClient) NewOrder(request *model.NewOrderRequest) (*model.NewOrderResponse, error) {
	if request == nil {
		return nil, exception.NewCoinsApiException(-1, "Request cannot be null")
	}
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := buildNewOrderUrlBuilder(request)
	var result model.NewOrderResponse
	err := c.httpClient.Post(orderURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetHistoryOrders gets history orders
func (c *SpotTradingClient) GetHistoryOrders(request *model.HistoryOrdersRequest) ([]model.OrderResponse, error) {
	if request != nil {
		if err := util.Validate(request); err != nil {
			return nil, err
		}
	}

	urlBuilder := util.NewUrlBuilder("")

	if request != nil {
		if request.Symbol != nil && len(*request.Symbol) > 0 {
			urlBuilder.AddParameter("symbol", *request.Symbol)
		}
		if request.OrderId != nil && *request.OrderId > 0 {
			urlBuilder.AddParameter("orderId", *request.OrderId)
		}
		if request.StartTime != nil && *request.StartTime > 0 {
			urlBuilder.AddParameter("startTime", *request.StartTime)
		}
		if request.EndTime != nil && *request.EndTime > 0 {
			urlBuilder.AddParameter("endTime", *request.EndTime)
		}
		if request.Limit != nil {
			urlBuilder.AddParameter("limit", *request.Limit)
		}
	}

	var result []model.OrderResponse
	err := c.httpClient.Get(historyOrdersURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetOrder gets order information
func (c *SpotTradingClient) GetOrder(request *model.GetOrderRequest) (interface{}, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("orderId", request.OrderId)

	if len(request.OrigClientOrderId) > 0 {
		urlBuilder.AddParameter("origClientOrderId", request.OrigClientOrderId)
	}

	var result interface{}
	err := c.httpClient.Get(orderURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CancelOrder cancels an order
func (c *SpotTradingClient) CancelOrder(request *model.CancelOrderRequest) (*model.CancelOrderResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("orderId", request.OrderId)

	if len(request.OrigClientOrderId) > 0 {
		urlBuilder.AddParameter("origClientOrderId", request.OrigClientOrderId)
	}

	var result model.CancelOrderResponse
	err := c.httpClient.Delete(orderURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetOpenOrders gets open orders
func (c *SpotTradingClient) GetOpenOrders(request *model.OpenOrdersRequest) ([]model.OrderResponse, error) {
	urlBuilder := util.NewUrlBuilder("")

	if request != nil && request.Symbol != nil && len(*request.Symbol) > 0 {
		urlBuilder.AddParameter("symbol", *request.Symbol)
	}

	var result []model.OrderResponse
	err := c.httpClient.Get(openOrdersURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CancelAllOrders cancels all open orders
func (c *SpotTradingClient) CancelAllOrders(request *model.CancelAllOrdersRequest) ([]model.CancelOrderResponse, error) {
	if err := util.Validate(request); err != nil {
		return nil, err
	}

	urlBuilder := util.NewUrlBuilder("").
		AddParameter("symbol", request.Symbol)

	var result []model.CancelOrderResponse
	err := c.httpClient.Delete(openOrdersURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// buildCancelReplaceUrlBuilder builds UrlBuilder for cancel replace request
func buildCancelReplaceUrlBuilder(request *model.CancelReplaceRequest) *util.UrlBuilder {
	ub := util.NewUrlBuilder("").
		AddParameter("symbol", request.Symbol).
		AddParameter("side", request.Side).
		AddParameter("type", request.Type).
		AddParameter("cancelReplaceMode", request.CancelReplaceMode)

	if request.TimeInForce != "" {
		ub.AddParameter("timeInForce", request.TimeInForce)
	}
	if request.Quantity != "" {
		ub.AddParameter("quantity", request.Quantity)
	}
	if request.QuoteOrderQty != "" {
		ub.AddParameter("quoteOrderQty", request.QuoteOrderQty)
	}
	if request.Price != "" {
		ub.AddParameter("price", request.Price)
	}
	if request.NewClientOrderId != "" {
		ub.AddParameter("newClientOrderId", request.NewClientOrderId)
	}
	if request.CancelOrigClientOrderId != "" {
		ub.AddParameter("cancelOrigClientOrderId", request.CancelOrigClientOrderId)
	}
	if request.CancelOrderId != nil {
		ub.AddParameter("cancelOrderId", *request.CancelOrderId)
	}
	if request.StopPrice != "" {
		ub.AddParameter("stopPrice", request.StopPrice)
	}
	if request.NewOrderRespType != "" {
		ub.AddParameter("newOrderRespType", request.NewOrderRespType)
	}
	if request.StpFlag != "" {
		ub.AddParameter("stpFlag", request.StpFlag)
	}
	if request.CancelRestrictions != "" {
		ub.AddParameter("cancelRestrictions", request.CancelRestrictions)
	}

	return ub
}

// validateCancelReplaceRequest validates cancel replace request parameters
func validateCancelReplaceRequest(request *model.CancelReplaceRequest) error {
	if len(request.Symbol) == 0 {
		return exception.NewCoinsApiException(-1, "Symbol is required")
	}
	if len(request.Symbol) > 20 {
		return exception.NewCoinsApiException(-1, "Symbol length cannot exceed 20 characters")
	}
	if len(request.Side) == 0 {
		return exception.NewCoinsApiException(-1, "Side is required")
	}
	if len(request.Type) == 0 {
		return exception.NewCoinsApiException(-1, "Type is required")
	}
	if len(request.CancelReplaceMode) == 0 {
		return exception.NewCoinsApiException(-1, "CancelReplaceMode is required")
	}
	return nil
}

// CancelReplace cancels and replaces an order
func (c *SpotTradingClient) CancelReplace(request *model.CancelReplaceRequest) (interface{}, error) {
	if request == nil {
		return nil, exception.NewCoinsApiException(-1, "Request cannot be null")
	}

	if err := validateCancelReplaceRequest(request); err != nil {
		return nil, err
	}

	urlBuilder := buildCancelReplaceUrlBuilder(request)
	var result interface{}
	err := c.httpClient.Post(cancelReplaceURL, urlBuilder, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
