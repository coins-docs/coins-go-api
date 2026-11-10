package model

// HistoryTradeRequest represents history trade query request
// Java: HistoryTradeRequest
type HistoryTradeRequest struct {
	Symbol    string `json:"symbol" validate:"required"` // Java: @NotBlank String symbol
	OrderId   *int64 `json:"orderId,omitempty"`          // Java: Long orderId
	StartTime *int64 `json:"startTime,omitempty"`        // Java: Long startTime
	EndTime   *int64 `json:"endTime,omitempty"`          // Java: Long endTime
	FromId    *int64 `json:"fromId,omitempty"`           // Java: Long fromId
	Limit     *int   `json:"limit,omitempty"`            // Java: Integer limit (default 500)
}

// TradeFeeRequest represents trade fee query request
// Java: TradeFeeRequest
type TradeFeeRequest struct {
	Symbol *string `json:"symbol,omitempty"` // Java: String symbol
}

// TradeFeeResponse represents trade fee response
// Java: TradeFeeResponse
type TradeFeeResponse struct {
	Symbol          string `json:"symbol"`
	MakerCommission string `json:"makerCommission"`
	TakerCommission string `json:"takerCommission"`
}

// TradeVo represents a trade record
// Java: TradeVo
type TradeVo struct {
	Symbol          string `json:"symbol"`             // Java: String symbol
	Id              int64  `json:"id"`                 // Java: Long id
	OrderId         int64  `json:"orderId"`            // Java: Long orderId
	Price           string `json:"price"`              // Java: BigDecimal price
	Qty             string `json:"qty"`                // Java: BigDecimal qty
	QuoteQty        string `json:"quoteQty,omitempty"` // Java: BigDecimal quoteQty
	Commission      string `json:"commission"`         // Java: BigDecimal commission
	CommissionAsset string `json:"commissionAsset"`    // Java: String commissionAsset
	Time            int64  `json:"time"`               // Java: Long time
	IsBuyer         bool   `json:"isBuyer"`            // Java: Boolean isBuyer
	IsMaker         bool   `json:"isMaker"`            // Java: Boolean isMaker
	IsBestMatch     bool   `json:"isBestMatch"`        // Java: Boolean isBestMatch
}

// NewOrderRequest represents a new order request
// Java: NewOrderRequest
type NewOrderRequest struct {
	Symbol           string `json:"symbol" validate:"required"` // Java: @NotBlank String symbol
	Side             string `json:"side" validate:"required"`   // Java: @NotBlank String side
	Type             string `json:"type" validate:"required"`   // Java: @NotBlank String type
	TimeInForce      string `json:"timeInForce,omitempty"`      // Java: String timeInForce
	Quantity         string `json:"quantity,omitempty"`         // Java: BigDecimal quantity
	QuoteOrderQty    string `json:"quoteOrderQty,omitempty"`    // Java: BigDecimal quoteOrderQty
	Price            string `json:"price,omitempty"`            // Java: BigDecimal price
	NewClientOrderId string `json:"newClientOrderId,omitempty"` // Java: String newClientOrderId
	StopPrice        string `json:"stopPrice,omitempty"`        // Java: BigDecimal stopPrice
	NewOrderRespType string `json:"newOrderRespType,omitempty"` // Java: String newOrderRespType
	StpFlag          string `json:"stpFlag,omitempty"`          // Java: String stpFlag
}

// FillInfo represents fill information for an order
// Java: NewOrderResponse.FillInfo
type FillInfo struct {
	Price           string `json:"price,omitempty"`           // Java: BigDecimal price
	Qty             string `json:"qty,omitempty"`             // Java: BigDecimal qty
	Commission      string `json:"commission,omitempty"`      // Java: BigDecimal commission
	CommissionAsset string `json:"commissionAsset,omitempty"` // Java: String commissionAsset
	TradeId         string `json:"tradeId,omitempty"`         // Java: Long tradeId
}

// NewOrderResponse represents a new order response
// Java: NewOrderResponse
type NewOrderResponse struct {
	Symbol              string     `json:"symbol"`                        // Java: String symbol
	OrderId             int64      `json:"orderId"`                       // Java: Long orderId
	ClientOrderId       string     `json:"clientOrderId,omitempty"`       // Java: String clientOrderId
	TransactTime        int64      `json:"transactTime"`                  // Java: Long transactTime
	Price               string     `json:"price,omitempty"`               // Java: BigDecimal price
	OrigQty             string     `json:"origQty,omitempty"`             // Java: BigDecimal origQty
	ExecutedQty         string     `json:"executedQty,omitempty"`         // Java: BigDecimal executedQty
	CummulativeQuoteQty string     `json:"cummulativeQuoteQty,omitempty"` // Java: BigDecimal cummulativeQuoteQty
	Status              string     `json:"status,omitempty"`              // Java: String status
	TimeInForce         string     `json:"timeInForce,omitempty"`         // Java: String timeInForce
	Type                string     `json:"type,omitempty"`                // Java: String type
	Side                string     `json:"side,omitempty"`                // Java: String side
	StopPrice           string     `json:"stopPrice,omitempty"`           // Java: BigDecimal stopPrice
	Fills               []FillInfo `json:"fills,omitempty"`               // Java: List<FillInfo> fills
}

// OrderResponse represents an order response
// Java: OrderResponse
type OrderResponse struct {
	Symbol              string `json:"symbol"`                        // Java: String symbol
	OrderId             int64  `json:"orderId"`                       // Java: Long orderId
	ClientOrderId       string `json:"clientOrderId,omitempty"`       // Java: String clientOrderId
	Price               string `json:"price,omitempty"`               // Java: BigDecimal price
	OrigQty             string `json:"origQty,omitempty"`             // Java: BigDecimal origQty
	ExecutedQty         string `json:"executedQty,omitempty"`         // Java: BigDecimal executedQty
	CummulativeQuoteQty string `json:"cummulativeQuoteQty,omitempty"` // Java: BigDecimal cummulativeQuoteQty
	Status              string `json:"status,omitempty"`              // Java: String status
	TimeInForce         string `json:"timeInForce,omitempty"`         // Java: String timeInForce
	Type                string `json:"type,omitempty"`                // Java: String type
	Side                string `json:"side,omitempty"`                // Java: String side
	StopPrice           string `json:"stopPrice,omitempty"`           // Java: BigDecimal stopPrice
	Time                int64  `json:"time,omitempty"`                // Java: Long time
	UpdateTime          int64  `json:"updateTime,omitempty"`          // Java: Long updateTime
	IsWorking           bool   `json:"isWorking,omitempty"`           // Java: Boolean isWorking
	OrigQuoteOrderQty   string `json:"origQuoteOrderQty,omitempty"`   // Java: BigDecimal origQuoteOrderQty
}

// CancelOrderRequest represents a cancel order request
// Java: CancelOrderRequest
type CancelOrderRequest struct {
	OrderId           *int64 `json:"orderId" validate:"required"` // Java: Long orderId
	OrigClientOrderId string `json:"origClientOrderId,omitempty"` // Java: String origClientOrderId
}

// CancelOrderResponse represents a cancel order response
// Java: CancelOrderResponse
type CancelOrderResponse struct {
	Symbol              string `json:"symbol"`                        // Java: String symbol
	OrderId             int64  `json:"orderId"`                       // Java: Long orderId
	ClientOrderId       string `json:"clientOrderId,omitempty"`       // Java: String clientOrderId
	Price               string `json:"price,omitempty"`               // Java: BigDecimal price
	OrigQty             string `json:"origQty,omitempty"`             // Java: BigDecimal origQty
	ExecutedQty         string `json:"executedQty,omitempty"`         // Java: BigDecimal executedQty
	CummulativeQuoteQty string `json:"cummulativeQuoteQty,omitempty"` // Java: BigDecimal cummulativeQuoteQty
	Status              string `json:"status,omitempty"`              // Java: String status
	TimeInForce         string `json:"timeInForce,omitempty"`         // Java: String timeInForce
	Type                string `json:"type,omitempty"`                // Java: String type
	Side                string `json:"side,omitempty"`                // Java: String side
	StopPrice           string `json:"stopPrice,omitempty"`           // Java: BigDecimal stopPrice
	OrigQuoteOrderQty   string `json:"origQuoteOrderQty,omitempty"`   // Java: BigDecimal origQuoteOrderQty
}

// GetOrderRequest represents a get order request
// Java: GetOrderRequest
type GetOrderRequest struct {
	OrderId           *int64 `json:"orderId" validate:"required"` // Java: Long orderId
	OrigClientOrderId string `json:"origClientOrderId,omitempty"` // Java: String origClientOrderId
}

// OpenOrdersRequest represents open orders request
// Java: OpenOrdersRequest (inline in SpotTradingClient)
type OpenOrdersRequest struct {
	Symbol *string `json:"symbol,omitempty"` // Java: String symbol
}

// CancelAllOrdersRequest represents cancel all orders request
// Java: CancelAllOrdersRequest
type CancelAllOrdersRequest struct {
	Symbol string `json:"symbol" validate:"required"` // Java: @NotBlank String symbol
}

// HistoryOrdersRequest represents history orders request
// Java: HistoryOrdersRequest
type HistoryOrdersRequest struct {
	Symbol    *string `json:"symbol,omitempty"`    // Java: String symbol
	OrderId   *int64  `json:"orderId,omitempty"`   // Java: Long orderId
	StartTime *int64  `json:"startTime,omitempty"` // Java: Long startTime
	EndTime   *int64  `json:"endTime,omitempty"`   // Java: Long endTime
	Limit     *int    `json:"limit,omitempty"`     // Java: Integer limit
}

// CancelReplaceRequest represents a cancel and replace order request
// Java: CancelReplaceRequest
type CancelReplaceRequest struct {
	Symbol                  string `json:"symbol" validate:"required"`            // Java: @NotBlank String symbol
	Side                    string `json:"side" validate:"required"`              // Java: @NotBlank String side
	Type                    string `json:"type" validate:"required"`              // Java: @NotBlank String type
	CancelReplaceMode       string `json:"cancelReplaceMode" validate:"required"` // Java: @NotBlank String cancelReplaceMode
	TimeInForce             string `json:"timeInForce,omitempty"`                 // Java: String timeInForce
	Quantity                string `json:"quantity,omitempty"`                    // Java: BigDecimal quantity
	QuoteOrderQty           string `json:"quoteOrderQty,omitempty"`               // Java: BigDecimal quoteOrderQty
	Price                   string `json:"price,omitempty"`                       // Java: BigDecimal price
	NewClientOrderId        string `json:"newClientOrderId,omitempty"`            // Java: String newClientOrderId
	CancelOrigClientOrderId string `json:"cancelOrigClientOrderId,omitempty"`     // Java: String cancelOrigClientOrderId
	CancelOrderId           *int64 `json:"cancelOrderId,omitempty"`               // Java: Long cancelOrderId
	StopPrice               string `json:"stopPrice,omitempty"`                   // Java: BigDecimal stopPrice
	NewOrderRespType        string `json:"newOrderRespType,omitempty"`            // Java: String newOrderRespType
	StpFlag                 string `json:"stpFlag,omitempty"`                     // Java: String stpFlag
	CancelRestrictions      string `json:"cancelRestrictions,omitempty"`          // Java: String cancelRestrictions
}

// CancelOrderInfo represents cancel order details in cancel-replace
// Java: CancelReplaceResponse.CancelOrderInfo
type CancelOrderInfo struct {
	Symbol              string `json:"symbol,omitempty"`              // Java: String symbol
	OrderId             *int64 `json:"orderId,omitempty"`             // Java: Long orderId
	ClientOrderId       string `json:"clientOrderId,omitempty"`       // Java: String clientOrderId
	TransactTime        *int64 `json:"transactTime,omitempty"`        // Java: Long transactTime
	Price               string `json:"price,omitempty"`               // Java: BigDecimal price
	OrigQty             string `json:"origQty,omitempty"`             // Java: BigDecimal origQty
	ExecutedQty         string `json:"executedQty,omitempty"`         // Java: BigDecimal executedQty
	OrigQuoteOrderQty   string `json:"origQuoteOrderQty,omitempty"`   // Java: BigDecimal origQuoteOrderQty
	CummulativeQuoteQty string `json:"cummulativeQuoteQty,omitempty"` // Java: BigDecimal cummulativeQuoteQty
	Status              string `json:"status,omitempty"`              // Java: String status
	TimeInForce         string `json:"timeInForce,omitempty"`         // Java: String timeInForce
	Type                string `json:"type,omitempty"`                // Java: String type
	Side                string `json:"side,omitempty"`                // Java: String side
	StpFlag             string `json:"stpFlag,omitempty"`             // Java: String stpFlag
	StopPrice           string `json:"stopPrice,omitempty"`           // Java: BigDecimal stopPrice
}

// NewOrderInfo represents new order details in cancel-replace
// Java: CancelReplaceResponse.NewOrderInfo
type NewOrderInfo struct {
	Symbol              string `json:"symbol,omitempty"`              // Java: String symbol
	OrderId             *int64 `json:"orderId,omitempty"`             // Java: Long orderId
	ClientOrderId       string `json:"clientOrderId,omitempty"`       // Java: String clientOrderId
	TransactTime        *int64 `json:"transactTime,omitempty"`        // Java: Long transactTime
	Price               string `json:"price,omitempty"`               // Java: BigDecimal price
	OrigQty             string `json:"origQty,omitempty"`             // Java: BigDecimal origQty
	ExecutedQty         string `json:"executedQty,omitempty"`         // Java: BigDecimal executedQty
	CummulativeQuoteQty string `json:"cummulativeQuoteQty,omitempty"` // Java: BigDecimal cummulativeQuoteQty
	Status              string `json:"status,omitempty"`              // Java: String status
	TimeInForce         string `json:"timeInForce,omitempty"`         // Java: String timeInForce
	Type                string `json:"type,omitempty"`                // Java: String type
	Side                string `json:"side,omitempty"`                // Java: String side
	StopPrice           string `json:"stopPrice,omitempty"`           // Java: BigDecimal stopPrice
}

// CancelReplaceResponse represents cancel replace response
// Java: CancelReplaceResponse
type CancelReplaceResponse struct {
	CancelResult     string           `json:"cancelResult,omitempty"`
	NewOrderResult   string           `json:"newOrderResult,omitempty"`
	CancelResponse   string           `json:"cancelResponse,omitempty"`
	NewOrderResponse string           `json:"newOrderResponse,omitempty"`
	CancelOrderInfo  *CancelOrderInfo `json:"cancelOrderInfo,omitempty"`
	NewOrderInfo     *NewOrderInfo    `json:"newOrderInfo,omitempty"`
	Code             int              `json:"code,omitempty"` // Java: ErrorRet @JsonUnwrapped
	Msg              string           `json:"msg,omitempty"`  // Java: ErrorRet @JsonUnwrapped
}

// SellOrder represents a sell order
type SellOrder struct {
	Price string `json:"price"`
	Qty   string `json:"qty"`
}
