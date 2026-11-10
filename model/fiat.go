package model

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// NumberString is a custom type that can unmarshal both JSON numbers and strings into a string value
type NumberString string

func (ns *NumberString) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as string first
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*ns = NumberString(s)
		return nil
	}

	// Try to unmarshal as number
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*ns = NumberString(n.String())
		return nil
	}

	return fmt.Errorf("cannot unmarshal %s into NumberString", string(data))
}

func (ns NumberString) MarshalJSON() ([]byte, error) {
	// Try to marshal as number if it's numeric
	if _, err := strconv.ParseFloat(string(ns), 64); err == nil {
		return []byte(string(ns)), nil
	}
	return json.Marshal(string(ns))
}

func (ns NumberString) String() string {
	return string(ns)
}

// FiatChannelConfigRequest represents fiat channel config request
type FiatChannelConfigRequest struct {
	TransactionType string `json:"transactionType,omitempty"`
	Currency        string `json:"currency,omitempty"`
}

// FiatChannelConfigResponse represents fiat channel config response
type FiatChannelConfigResponse struct {
	ChannelName     string       `json:"channelName,omitempty"`
	ChannelAlias    string       `json:"channelAlias,omitempty"`
	TransactionType NumberString `json:"transactionType,omitempty"`
	Currency        NumberString `json:"currency,omitempty"`
	MinAmount       NumberString `json:"minAmount,omitempty"`
	MaxAmount       NumberString `json:"maxAmount,omitempty"`
	Fee             NumberString `json:"fee,omitempty"`
	FeeType         string       `json:"feeType,omitempty"`
	Icon            string       `json:"icon,omitempty"`
}

// FiatOrderDetailsRequest represents fiat order details request
type FiatOrderDetailsRequest struct {
	InternalOrderId interface{} `json:"internalOrderId,omitempty"`
	ExternalOrderId interface{} `json:"externalOrderId,omitempty"`
}

// FiatOrderCommonResponse represents fiat order common response
type FiatOrderCommonResponse struct {
	InternalOrderId        string       `json:"internalOrderId,omitempty"`
	ExternalOrderId        string       `json:"externalOrderId,omitempty"`
	PaymentOrderId         string       `json:"paymentOrderId,omitempty"`
	TransactionType        NumberString `json:"transactionType,omitempty"`
	Status                 string       `json:"status,omitempty"`
	FiatCurrency           string       `json:"fiatCurrency,omitempty"`
	FiatAmount             NumberString `json:"fiatAmount,omitempty"`
	ChannelFee             NumberString `json:"channelFee,omitempty"`
	PlatformFee            NumberString `json:"platformFee,omitempty"`
	FeeCurrency            string       `json:"feeCurrency,omitempty"`
	TransactionChannel     string       `json:"transactionChannel,omitempty"`
	TransactionChannelName string       `json:"transactionChannelName,omitempty"`
	TransactionSubject     string       `json:"transactionSubject,omitempty"`
	TransactionSubjectName string       `json:"transactionSubjectName,omitempty"`
	TransactionSubjectType string       `json:"transactionSubjectType,omitempty"`
	ErrorCode              string       `json:"errorCode,omitempty"`
	ErrorMessage           string       `json:"errorMessage,omitempty"`
	CompletedTime          string       `json:"completedTime,omitempty"`
	Source                 string       `json:"source,omitempty"`
	CreatedAt              string       `json:"createdAt,omitempty"`
	UpdatedAt              string       `json:"updatedAt,omitempty"`
	DealCancel             bool         `json:"dealCancel,omitempty"`
}

// QueryFiatOrderRequest represents fiat order query request
type QueryFiatOrderRequest struct {
	OrderType string `json:"orderType,omitempty"`
	Status    string `json:"status,omitempty"`
	Currency  string `json:"currency,omitempty"`
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
	PageNum   *int   `json:"pageNum,omitempty"`
	PageSize  *int   `json:"pageSize,omitempty"`
}

// FiatTransactionHistoryResponse represents fiat transaction history response
type FiatTransactionHistoryResponse struct {
	Total string                    `json:"total"`
	Data  []FiatOrderCommonResponse `json:"data,omitempty"`
}

// FiatCashOutRequest represents fiat cash out request
type FiatCashOutRequest struct {
	UserId          string            `json:"userId,omitempty"`
	InternalOrderId string            `json:"internalOrderId,omitempty"`
	Currency        string            `json:"currency" validate:"required"`
	Amount          string            `json:"amount" validate:"required"`
	ChannelName     string            `json:"channelName" validate:"required"`
	ChannelSubject  string            `json:"channelSubject" validate:"required"`
	ExtendInfo      map[string]string `json:"extendInfo,omitempty"`
}

// FiatCashOutResponse represents fiat cash out response
type FiatCashOutResponse struct {
	ExternalOrderId string `json:"externalOrderId,omitempty"`
	InternalOrderId string `json:"internalOrderId,omitempty"`
}

// FiatOrder represents a fiat order
type FiatOrder struct {
	InternalOrderId string `json:"internalOrderId,omitempty"`
	ExternalOrderId string `json:"externalOrderId,omitempty"`
	OrderType       string `json:"orderType,omitempty"`
	Status          string `json:"status,omitempty"`
	Currency        string `json:"currency,omitempty"`
	Amount          string `json:"amount,omitempty"`
}

// OpenApiQrCodeGenerateRequest represents QR code generation request
type OpenApiQrCodeGenerateRequest struct {
	RequestId          string `json:"requestId,omitempty"`
	Source             string `json:"source,omitempty"`
	Amount             string `json:"amount,omitempty"`
	Currency           string `json:"currency,omitempty"`
	Remark             string `json:"remark,omitempty"`
	ExpiredSeconds     string `json:"expiredSeconds,omitempty"`
	QrCodeMerchantName string `json:"qrCodeMerchantName,omitempty"`
}

// OpenApiQrCodeGenerateResponse represents QR code generation response
type OpenApiQrCodeGenerateResponse struct {
	QrCode           string       `json:"qrCode,omitempty"`
	RequestId        string       `json:"requestId,omitempty"`
	ReferenceId      string       `json:"referenceId,omitempty"`
	ExpiredTime      string       `json:"expiredTime,omitempty"`
	Amount           NumberString `json:"amount,omitempty"`
	Currency         string       `json:"currency,omitempty"`
	Status           string       `json:"status,omitempty"`
	ErrorCode        string       `json:"errorCode,omitempty"`
	ErrorMsg         string       `json:"errorMsg,omitempty"`
	Remark           string       `json:"remark,omitempty"`
	ChannelInvoiceNo string       `json:"channelInvoiceNo,omitempty"`
	CashInBank       string       `json:"cashInBank,omitempty"`
	SettleDate       *int64       `json:"settleDate,omitempty"`
}

// OpenApiStaticQrCodeGenerateRequest represents static QR code generation request
type OpenApiStaticQrCodeGenerateRequest struct {
	RequestId          string `json:"requestId,omitempty"`
	Source             string `json:"source,omitempty"`
	Currency           string `json:"currency,omitempty"`
	Remark             string `json:"remark,omitempty"`
	QrCodeMerchantName string `json:"qrCodeMerchantName,omitempty"`
}

// OpenApiStaticQrCodeGenResponse represents static QR code generation response
type OpenApiStaticQrCodeGenResponse struct {
	QrCode      string `json:"qrCode,omitempty"`
	RequestId   string `json:"requestId,omitempty"`
	ReferenceId string `json:"referenceId,omitempty"`
	Status      string `json:"status,omitempty"`
	QrCodeType  string `json:"qrCodeType,omitempty"`
}

// FiatCancelQrCodeRequest represents QR code cancellation request
type FiatCancelQrCodeRequest struct {
	ReferenceId string `json:"referenceId,omitempty"`
}

// OpenApiCancelQrCodeResponse represents QR code cancellation response
type OpenApiCancelQrCodeResponse struct {
	RequestId string `json:"requestId,omitempty"`
	Status    string `json:"status,omitempty"`
}

// OpenApiUpdateQrCodeRequest represents QR code update request
type OpenApiUpdateQrCodeRequest struct {
	RequestId string `json:"requestId,omitempty"`
	Amount    string `json:"amount,omitempty"`
	Status    string `json:"status,omitempty"`
}

// OpenApiUpdateQrCodeResponse represents QR code update response
type OpenApiUpdateQrCodeResponse struct {
	RequestId string `json:"requestId,omitempty"`
	Status    string `json:"status,omitempty"`
}

// GetQrCodeRequest represents get QR code request
type GetQrCodeRequest struct {
	RequestId interface{} `json:"requestId,omitempty"`
}

// GetStaticQrCodeListRequest represents get static QR code list request
type GetStaticQrCodeListRequest struct {
	Status interface{} `json:"status,omitempty"`
}

// OpenApiQrCodeResponse represents QR code response
type OpenApiQrCodeResponse struct {
	RequestId          string `json:"requestId,omitempty"`
	QrCode             string `json:"qrCode,omitempty"`
	Status             string `json:"status,omitempty"`
	QrCodeMerchantName string `json:"qrCodeMerchantName,omitempty"`
}

// QrCode represents a QR code
type QrCode struct {
	RequestId string `json:"requestId,omitempty"`
	QrCodeUrl string `json:"qrCodeUrl,omitempty"`
	Amount    string `json:"amount,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Status    string `json:"status,omitempty"`
}

// QrCodeResponse represents QR code response
type QrCodeResponse struct {
	Code int     `json:"code"`
	Msg  string  `json:"msg,omitempty"`
	Data *QrCode `json:"data,omitempty"`
}

// QrCodeOperationResponse represents QR code operation response
type QrCodeOperationResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg,omitempty"`
}

// StaticQrCodeListResponse represents static QR code list response
type StaticQrCodeListResponse struct {
	Code int                     `json:"code"`
	Msg  string                  `json:"msg,omitempty"`
	Data []OpenApiQrCodeResponse `json:"data,omitempty"`
}

// PayoutOutlet represents a payout outlet
type PayoutOutlet struct {
	Id          string `json:"id,omitempty"`
	OutletId    string `json:"outletId,omitempty"`
	Name        string `json:"name,omitempty"`
	PaymentType string `json:"paymentType,omitempty"`
}
