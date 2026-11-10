package model

// RemainingDetail represents KYC limit remaining detail
type RemainingDetail struct {
	CashInLimit            string `json:"cashInLimit,omitempty"`
	CashInRemaining        string `json:"cashInRemaining,omitempty"`
	CashOutLimit           string `json:"cashOutLimit,omitempty"`
	CashOutRemaining       string `json:"cashOutRemaining,omitempty"`
	TotalWithdrawLimit     string `json:"totalWithdrawLimit,omitempty"`
	TotalWithdrawRemaining string `json:"totalWithdrawRemaining,omitempty"`
}

// KycLimitRemainingVo represents KYC limit remaining
type KycLimitRemainingVo struct {
	TokenId    string           `json:"tokenId,omitempty"`
	FiatSymbol string           `json:"fiatSymbol,omitempty"`
	Daily      *RemainingDetail `json:"daily,omitempty"`
	Monthly    *RemainingDetail `json:"monthly,omitempty"`
	Annually   *RemainingDetail `json:"annually,omitempty"`
}

// AccountInfoResponse represents account information
type AccountInfoResponse struct {
	CanTrade                bool             `json:"canTrade,omitempty"`
	CanDeposit              bool             `json:"canDeposit,omitempty"`
	CanWithdraw             bool             `json:"canWithdraw,omitempty"`
	AccountType             string           `json:"accountType,omitempty"`
	UpdateTime              int64            `json:"updateTime,omitempty"`
	Balances                []BalanceSimVo   `json:"balances,omitempty"`
	Token                   string           `json:"token,omitempty"`
	Email                   string           `json:"email,omitempty"`
	EnableWithdrawWhitelist bool             `json:"enableWithdrawWhitelist,omitempty"`
	Daily                   *RemainingDetail `json:"daily,omitempty"`
	Monthly                 *RemainingDetail `json:"monthly,omitempty"`
	Annually                *RemainingDetail `json:"annually,omitempty"`
}

// BalanceApiVo represents balance info
type BalanceApiVo struct {
	Asset  string `json:"asset"`
	Free   string `json:"free"`
	Locked string `json:"locked"`
}

// BalanceSimVo represents simplified balance info
type BalanceSimVo struct {
	Asset  string `json:"asset"`
	Free   string `json:"free"`
	Locked string `json:"locked"`
}

// WalletAssetConfigVo represents wallet asset configuration
type WalletAssetConfigVo struct {
	Coin        string               `json:"coin"`
	Name        string               `json:"name"`
	NetworkList []TokenNetworkInfoVo `json:"networkList,omitempty"`
}

// TokenNetworkInfoVo represents token network information
type TokenNetworkInfoVo struct {
	Coin                    string `json:"coin"`
	Network                 string `json:"network"`
	Name                    string `json:"name"`
	IsDefault               bool   `json:"isDefault"`
	DepositEnable           bool   `json:"depositEnable"`
	WithdrawEnable          bool   `json:"withdrawEnable"`
	WithdrawFee             string `json:"withdrawFee"`
	WithdrawMin             string `json:"withdrawMin"`
	WithdrawMax             string `json:"withdrawMax"`
	MinConfirm              int    `json:"minConfirm"`
	UnLockConfirm           int    `json:"unLockConfirm"`
	AddressRegex            string `json:"addressRegex,omitempty"`
	MemoRegex               string `json:"memoRegex,omitempty"`
	DepositDesc             string `json:"depositDesc,omitempty"`
	WithdrawDesc            string `json:"withdrawDesc,omitempty"`
	SpecialTips             string `json:"specialTips,omitempty"`
	ContractAddress         string `json:"contractAddress,omitempty"`
	WithdrawIntegerMultiple string `json:"withdrawIntegerMultiple,omitempty"`
}

// DepositAddressApiRequest represents a deposit address request
type DepositAddressApiRequest struct {
	Coin    string `json:"coin" validate:"required"`
	Network string `json:"network,omitempty"`
}

// DepositAddress represents a deposit address
type DepositAddress struct {
	Coin    string `json:"coin"`
	Address string `json:"address"`
	Tag     string `json:"tag,omitempty"`
	URL     string `json:"url,omitempty"`
}

// DepositRecordVo represents a deposit record
type DepositRecordVo struct {
	Id           string `json:"id"`
	Amount       string `json:"amount"`
	Coin         string `json:"coin"`
	Network      string `json:"network"`
	Status       int    `json:"status"`
	Address      string `json:"address"`
	AddressTag   string `json:"addressTag,omitempty"`
	TxId         string `json:"txId,omitempty"`
	InsertTime   int64  `json:"insertTime"`
	TransferType int    `json:"transferType"`
	ConfirmTimes string `json:"confirmTimes,omitempty"`
}

// WithdrawApplyRequest represents a withdrawal request
type WithdrawApplyRequest struct {
	Coin            string `json:"coin" validate:"required"`
	Address         string `json:"address" validate:"required"`
	AddressTag      string `json:"addressTag,omitempty"`
	Amount          string `json:"amount" validate:"required"`
	Network         string `json:"network,omitempty"`
	WithdrawOrderId string `json:"withdrawOrderId,omitempty"`
}

// WithdrawApplyVo represents a withdrawal result
type WithdrawApplyVo struct {
	Id string `json:"id"`
}

// WithdrawHistoryQueryRequest represents a withdraw history query
type WithdrawHistoryQueryRequest struct {
	Coin            interface{} `json:"coin,omitempty"`
	WithdrawOrderId interface{} `json:"withdrawOrderId,omitempty"`
	Status          interface{} `json:"status,omitempty"`
	StartTime       interface{} `json:"startTime,omitempty"`
	EndTime         interface{} `json:"endTime,omitempty"`
	Offset          interface{} `json:"offset,omitempty"`
	Limit           interface{} `json:"limit,omitempty"`
}

// WithdrawRecordVo represents a withdrawal record
type WithdrawRecordVo struct {
	Id              string `json:"id"`
	Amount          string `json:"amount"`
	TransactionFee  string `json:"transactionFee"`
	Coin            string `json:"coin"`
	Status          int    `json:"status"`
	Address         string `json:"address"`
	AddressTag      string `json:"addressTag,omitempty"`
	TxId            string `json:"txId,omitempty"`
	ApplyTime       int64  `json:"applyTime,omitempty"`
	Network         string `json:"network,omitempty"`
	TransferType    int    `json:"transferType"`
	WithdrawOrderId string `json:"withdrawOrderId,omitempty"`
}

// GetTransactionHistoryRequest represents a transaction history query request
type GetTransactionHistoryRequest struct {
	TokenId   interface{} `json:"tokenId,omitempty"`
	StartTime interface{} `json:"startTime,omitempty"`
	EndTime   interface{} `json:"endTime,omitempty"`
	SubUserId interface{} `json:"subUserId,omitempty"`
	PageNum   interface{} `json:"pageNum,omitempty"`
	PageSize  interface{} `json:"pageSize,omitempty"`
}

// GetTransactionHistoryResponse represents transaction history response
type GetTransactionHistoryResponse struct {
	Transactions []TransactionHistoryVo `json:"transactions,omitempty"`
	Meta         *TransactionMeta       `json:"meta,omitempty"`
}

// TransactionMeta represents pagination meta for transaction history
type TransactionMeta struct {
	HasNext      bool `json:"has_next,omitempty"`
	NextPage     int  `json:"next_page,omitempty"`
	PreviousPage int  `json:"previous_page,omitempty"`
}

// TransactionHistoryVo represents a transaction history record
type TransactionHistoryVo struct {
	TxId       string `json:"txId,omitempty"`
	BizSubject string `json:"bizSubject,omitempty"`
	TokenId    string `json:"tokenId,omitempty"`
	Status     string `json:"status,omitempty"`
	Changed    string `json:"changed,omitempty"`
	Time       string `json:"time,omitempty"`
}

// WithdrawWhitelistQueryRequest represents a whitelist query
type WithdrawWhitelistQueryRequest struct {
	Coin    interface{} `json:"coin,omitempty"`
	Network interface{} `json:"network,omitempty"`
	Address interface{} `json:"address,omitempty"`
}

// AddressWhitelistVo represents a whitelisted address
type AddressWhitelistVo struct {
	Coin       string `json:"coin"`
	Network    string `json:"network,omitempty"`
	Address    string `json:"address"`
	Label      string `json:"label,omitempty"`
	AddressTag string `json:"addressTag,omitempty"`
}

// WalletAccount represents a wallet account
type WalletAccount struct {
	Id       string `json:"id"`
	Currency string `json:"currency"`
	Balance  string `json:"balance"`
	Name     string `json:"name,omitempty"`
}

// CryptoAccount represents a crypto account
type CryptoAccount struct {
	Id               string `json:"id"`
	Currency         string `json:"currency"`
	Balance          string `json:"balance"`
	PendingBalance   string `json:"pendingBalance,omitempty"`
	AvailableBalance string `json:"availableBalance,omitempty"`
	Name             string `json:"name,omitempty"`
}

// CryptoAccountsResponse represents crypto accounts response
type CryptoAccountsResponse struct {
	CryptoAccounts []CryptoAccount `json:"crypto-accounts,omitempty"`
}
