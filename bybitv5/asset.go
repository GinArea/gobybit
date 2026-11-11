package bybitv5

import (
	"errors"

	"github.com/google/uuid"
	"github.com/msw-x/moon/ujson"
)

// Get Coin Exchange Records
// https://bybit-exchange.github.io/docs/v5/asset/exchange
//
//	fromCoin string  The currency to convert from. e.g,BTC
//	toCoin   string  The currency to convert to. e.g,USDT
//	limit    integer Limit for data size per page. [1, 50]. Default: 10
//	cursor   string  Cursor. Used for pagination
type GetCoinRecords struct {
	FromCoin string `url:",omitempty"`
	ToCoin   string `url:",omitempty"`
	Limit    int    `url:",omitempty"`
	Cursor   string `url:",omitempty"`
}

type CoinRecord struct {
	Fromcoin     string
	Fromamount   string
	Tocoin       string
	Toamount     string
	Exchangerate string
	Createdtime  string
	Exchangetxid string
}

func (o GetCoinRecords) Do(c *Client) Response[[]CoinRecord] {
	type result struct {
		OrderBody      []CoinRecord
		NextPageCursor string
	}
	return Get(c.asset(), "exchange/order-record", o, func(r result) ([]CoinRecord, error) {
		return r.OrderBody, nil
	})
}

func (o *Client) GetCoinRecords(v GetCoinRecords) Response[[]CoinRecord] {
	return v.Do(o)
}

// Get Delivery Record
// https://bybit-exchange.github.io/docs/v5/asset/delivery
//
// category Required string  Product type. option, linear
// symbol            string  Symbol name
// expDate           string  Expiry date. 25MAR22. Default: return all
// limit             integer Limit for data size per page. [1, 50]. Default: 20
// cursor            string  Cursor. Used for pagination
type GetDeliveryRecords struct {
	Category Category
	Symbol   string `url:",omitempty"`
	Expdate  string `url:",omitempty"`
	Limit    int    `url:",omitempty"`
	Cursor   string `url:",omitempty"`
}

type DeliveryRecord struct {
	Symbol        string
	Side          Side
	DeliveryTime  int64
	Strike        string
	Fee           string
	Position      string
	DeliveryPrice string
	DeliveryRpl   string
}

func (o GetDeliveryRecords) Do(c *Client) Response[[]DeliveryRecord] {
	type result struct {
		Category       Category
		NextPageCursor string
		List           []DeliveryRecord
	}
	return Get(c.asset(), "delivery-record", o, func(r result) ([]DeliveryRecord, error) {
		return r.List, nil
	})
}

func (o *Client) GetDeliveryRecords(v GetDeliveryRecords) Response[[]DeliveryRecord] {
	return v.Do(o)
}

// Get USDC Session Settlement
// https://bybit-exchange.github.io/docs/v5/asset/settlement
// category Required string  Product type. linear
// symbol            string  Symbol name
// limit             integer Limit for data size per page. [1, 50]. Default: 20
// cursor            string  Cursor. Used for pagination
type GetSettlement struct {
	Category Category
	Symbol   string `url:",omitempty"`
	Limit    int    `url:",omitempty"`
	Cursor   string `url:",omitempty"`
}

type Settlement struct {
	RealisedPnl     string
	Symbol          string
	Side            string
	MarkPrice       string
	Size            string
	CreatedTime     string
	SessionAvgPrice string
}

func (o GetSettlement) Do(c *Client) Response[[]Settlement] {
	type result struct {
		Category       Category
		NextPageCursor string
		List           []Settlement
	}
	return Get(c.asset(), "settlement-record", o, func(r result) ([]Settlement, error) {
		return r.List, nil
	})
}

func (o *Client) GetSettlement(v GetSettlement) Response[[]Settlement] {
	return v.Do(o)
}

// Get Asset Info
// https://bybit-exchange.github.io/docs/v5/asset/asset-info
//
//	accountType Required string Account type. SPOT
//	coin                 string Coin name
type GetAssetInfo struct {
	AccountType AccountType
	Coin        string `url:",omitempty"`
}

type SpotAssetInfo struct {
	Status string
	Assets []AssetInfo
}

type AssetInfo struct {
	Coin     string
	Frozen   string
	Free     string
	Withdraw string
}

func (o GetAssetInfo) Do(c *Client) Response[SpotAssetInfo] {
	type result struct {
		Spot SpotAssetInfo
	}
	return Get(c.asset(), "transfer/query-asset-info", o, func(r result) (SpotAssetInfo, error) {
		return r.Spot, nil
	})
}

func (o *Client) GetAssetInfo(v GetAssetInfo) Response[SpotAssetInfo] {
	return v.Do(o)
}

// Get All Coins Balance
// https://bybit-exchange.github.io/docs/v5/asset/all-balance
//
//	accountType Required string Account type
//	memberId             string User Id. It is required when you use master api key to check sub account coin balance
//	coin                 string Coin name
//	withBonus            string Whether query bonus or not. 0(default)：false; 1：true
type GetCoinsBalance struct {
	AccountType AccountType
	MemberId    string `url:",omitempty"`
	Coin        string `url:",omitempty"`
	WithBonus   string `url:",omitempty"`
}

type CoinsBalance struct {
	AccountType AccountType
	MemberId    string
	Balance     []CoinBalance
}

type CoinBalance struct {
	Coin            string
	TransferBalance ujson.Float64
	WalletBalance   ujson.Float64
	Bonus           string
}

func (o GetCoinsBalance) Do(c *Client) Response[CoinsBalance] {
	return Get(c.asset(), "transfer/query-account-coins-balance", o, forward[CoinsBalance])
}

func (o *Client) GetCoinsBalance(v GetCoinsBalance) Response[CoinsBalance] {
	return v.Do(o)
}

func (o *Client) GetAccountCoinsBalance(accountType AccountType) Response[CoinsBalance] {
	return o.GetCoinsBalance(GetCoinsBalance{
		AccountType: accountType,
	})
}

// Get Single Coin Balance
// https://bybit-exchange.github.io/docs/v5/asset/account-coin-balance
//
//	accountType            Required string  Account type
//	coin                   Required string  Coin name
//	memberId                        string  User Id. It is required when you use master api key to check sub account coin balance
//	withBonus                       integer Whether query bonus or not. 0(default)：false; 1：true
//	withTransferSafeAmount          integer Whether query delay withdraw/transfer safe amount
type GetCoinBalance struct {
	AccountType            AccountType
	Coin                   string
	MemberId               string `url:",omitempty"`
	WithBonus              int    `url:",omitempty"`
	WithTransferSafeAmount int    `url:",omitempty"`
}

type SingleCoinBalance struct {
	AccountType AccountType
	MemberId    string
	BizType     int
	AccountId   string
	Balance     CoinBalanceExt
}

type CoinBalanceExt struct {
	CoinBalance
	TransferSafeAmount string
}

func (o GetCoinBalance) Do(c *Client) Response[SingleCoinBalance] {
	return Get(c.asset(), "transfer/query-account-coin-balance", o, forward[SingleCoinBalance])
}

func (o *Client) GetCoinBalance(v GetCoinBalance) Response[SingleCoinBalance] {
	return v.Do(o)
}

// Get Transferable Coin
// https://bybit-exchange.github.io/docs/v5/asset/transferable-coin
//
//	fromAccountType Required string From account type
//	toAccountType   Required string To account type
type GetTransferableCoin struct {
	FromAccountType AccountType
	ToAccountType   AccountType
}

func (o GetTransferableCoin) Do(c *Client) Response[[]string] {
	type result struct {
		List []string
	}
	return Get(c.asset(), "transfer/query-transfer-coin-list", o, func(r result) ([]string, error) {
		return r.List, nil
	})
}

func (o *Client) GetTransferableCoin(v GetTransferableCoin) Response[[]string] {
	return v.Do(o)
}

// Create Internal Transfer
// https://bybit-exchange.github.io/docs/v5/asset/create-inter-transfer
//
//	transferId      Required string UUID. Please manually generate a UUID
//	coin            Required string Coin
//	amount          Required string Amount
//	fromAccountType Required string From account type
//	toAccountType   Required string To account type
type CreateInternalTransfer struct {
	TransferId      uuid.UUID
	Coin            string
	Amount          ujson.Float64
	FromAccountType AccountType
	ToAccountType   AccountType
}

func (o CreateInternalTransfer) Do(c *Client) Response[uuid.UUID] {
	if o.TransferId == uuid.Nil {
		o.TransferId = uuid.New()
	}
	type result struct {
		TransferId uuid.UUID
	}
	return Post(c.asset(), "transfer/inter-transfer", o, func(r result) (uuid.UUID, error) {
		return r.TransferId, nil
	})
}

func (o *Client) CreateInternalTransfer(v CreateInternalTransfer) Response[uuid.UUID] {
	return v.Do(o)
}

// Get Master Deposit Address
// https://bybit-exchange.github.io/docs/v5/asset/deposit/master-deposit-addr

type MasterDepositAddressRequest struct {
	Coin      string `url:"coin"` // required
	ChainType string `url:",omitempty"`
}

type CoinDepositAddress struct {
	ChainType         string
	AddressDeposit    string
	TagDeposit        string
	Chain             string
	BatchReleaseLimit string
	ContractAddress   string
}

func (o *Client) GetMasterDepositAddress(v MasterDepositAddressRequest) Response[[]CoinDepositAddress] {
	return v.Do(o)
}

func (o MasterDepositAddressRequest) Do(c *Client) Response[[]CoinDepositAddress] {

	type result struct {
		Coin   string
		Chains []CoinDepositAddress
	}

	return Get(c.asset(), "deposit/query-address", o, func(r result) ([]CoinDepositAddress, error) {
		return r.Chains, nil
	})
}

// Create Universal Transfer
// https://bybit-exchange.github.io/docs/v5/asset/transfer/unitransfer
//
// Transfer between sub-sub or main-sub. A sub account key can transfer
// only to the main account and needs the "SubMemberTransferList" permission.
//
// TransferId is the idempotency key and must be generated by the caller:
// the same id is used later to query the transfer status. A request with
// an empty id is rejected without a network call.
//
//	transferId      Required string  UUID
//	coin            Required string  Coin, uppercase only
//	amount          Required string  Amount
//	fromMemberId    Required integer From UID
//	toMemberId      Required integer To UID
//	fromAccountType Required string  From account type
//	toAccountType   Required string  To account type
type CreateUniversalTransfer struct {
	TransferId      uuid.UUID
	Coin            string
	Amount          string
	FromMemberId    int64
	ToMemberId      int64
	FromAccountType AccountType
	ToAccountType   AccountType
}

type UniversalTransfer struct {
	TransferId uuid.UUID
	Status     TransferStatus
}

func (o CreateUniversalTransfer) Do(c *Client) (r Response[UniversalTransfer]) {
	if o.TransferId == uuid.Nil {
		r.Error = errors.New("universal transfer: transferId is empty")
		return
	}
	return Post(c.asset(), "transfer/universal-transfer", o, forward[UniversalTransfer])
}

func (o *Client) CreateUniversalTransfer(v CreateUniversalTransfer) Response[UniversalTransfer] {
	return v.Do(o)
}

// Get Universal Transfer Records
// https://bybit-exchange.github.io/docs/v5/asset/transfer/unitransfer-list
//
// Without startTime and endTime the exchange returns the last 7 days only,
// and the range between them cannot exceed 7 days. To find an older
// transfer by its id, pass the time it was created.
//
//	transferId   string  UUID used when the transfer was created
//	coin         string  Coin, uppercase only
//	status       string  Transfer status: SUCCESS, FAILED, PENDING
//	startTime    integer The start timestamp (ms)
//	endTime      integer The end timestamp (ms)
//	fromMemberId string  From UID
//	toMemberId   string  To UID
//	limit        integer Limit for data size per page. [1, 50]. Default: 20
//	cursor       string  Cursor. Use the nextPageCursor value of the previous response
type GetUniversalTransfers struct {
	TransferId   string         `url:",omitempty"`
	Coin         string         `url:",omitempty"`
	Status       TransferStatus `url:",omitempty"`
	StartTime    int64          `url:",omitempty"`
	EndTime      int64          `url:",omitempty"`
	FromMemberId string         `url:",omitempty"`
	ToMemberId   string         `url:",omitempty"`
	Limit        int            `url:",omitempty"`
	Cursor       string         `url:",omitempty"`
}

type UniversalTransferRecord struct {
	TransferId      string
	Coin            string
	Amount          string
	FromMemberId    string
	ToMemberId      string
	WithdrawReqId   string
	DepositReqId    string
	FromAccountType AccountType
	ToAccountType   AccountType
	Timestamp       string
	Status          TransferStatus
}

type UniversalTransfersPage struct {
	List           []UniversalTransferRecord
	NextPageCursor string
}

func (o GetUniversalTransfers) Do(c *Client) Response[UniversalTransfersPage] {
	return Get(c.asset(), "transfer/query-universal-transfer-list", o, forward[UniversalTransfersPage])
}

func (o *Client) GetUniversalTransfers(v GetUniversalTransfers) Response[UniversalTransfersPage] {
	return v.Do(o)
}
