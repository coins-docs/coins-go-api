package model

import (
	"encoding/json"
	"fmt"
)

// APIResponse represents a generic API response with data field
type APIResponse struct {
	Code    int             `json:"code,omitempty"`
	Msg     string          `json:"msg,omitempty"`
	Success bool            `json:"success,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// UnmarshalAPIResponseData extracts and unmarshals the data field from an APIResponse into the specified type
func UnmarshalAPIResponseData[T any](response APIResponse) (T, error) {
	var result T
	if response.Data == nil {
		return result, nil
	}
	if err := json.Unmarshal(response.Data, &result); err != nil {
		return result, fmt.Errorf("failed to unmarshal API response data: %w", err)
	}
	return result, nil
}

// ErrorRet represents an error response
type ErrorRet struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// WebResponse represents a generic web response
type WebResponse struct {
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
}

// WebPageResponse represents a paginated web response
type WebPageResponse struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Total   int64           `json:"total,omitempty"`
}

// OrderSide represents the side of an order
type OrderSide string

const (
	OrderSideBuy  OrderSide = "BUY"
	OrderSideSell OrderSide = "SELL"
)

// OrderType represents the type of an order
type OrderType string

const (
	OrderTypeLimit           OrderType = "LIMIT"
	OrderTypeMarket          OrderType = "MARKET"
	OrderTypeLimitMaker      OrderType = "LIMIT_MAKER"
	OrderTypeStopLoss        OrderType = "STOP_LOSS"
	OrderTypeStopLossLimit   OrderType = "STOP_LOSS_LIMIT"
	OrderTypeTakeProfit      OrderType = "TAKE_PROFIT"
	OrderTypeTakeProfitLimit OrderType = "TAKE_PROFIT_LIMIT"
)

// BizType represents the business type for transactions
type BizType string

const (
	BizTypeDeposit           BizType = "DEPOSIT"
	BizTypeWithdraw          BizType = "WITHDRAW"
	BizTypeTrade             BizType = "TRADE"
	BizTypeTransfer          BizType = "TRANSFER"
	BizTypeOtherIn           BizType = "OTHER_IN"
	BizTypeOtherOut          BizType = "OTHER_OUT"
	BizTypeFeeIn             BizType = "FEE_IN"
	BizTypeFeeOut            BizType = "FEE_OUT"
	BizTypeConvert           BizType = "CONVERT"
	BizTypeCommission        BizType = "COMMISSION"
	BizTypeLightning         BizType = "LIGHTNING"
	BizTypeLightningWithdraw BizType = "LIGHTNING_WITHDRAW"
	BizTypeOTC               BizType = "OTC"
)
