package bybitv5

import (
	"encoding/json"
	"time"

	"github.com/msw-x/moon/ujson"
)

// Get API Key Information
// https://bybit-exchange.github.io/docs/v5/user/apikey-info
type GetKeyInfo struct {
}

type KeyInfo struct {
	Id            ujson.Float64
	Note          string
	ApiKey        string
	ReadOnly      ujson.Bool
	Secret        string
	Permissions   Permissions
	Ips           []string
	Type          int
	DeadlineDay   int
	CreatedAt     time.Time
	ExpiredAt     time.Time
	Unified       int
	Uta           int
	UserID        int
	InviterID     int
	VipLevel      string
	MktMakerLevel string
	AffiliateID   int
	RsaPublicKey  string
	IsMaster      bool
	ParentUid     string
	KycLevel      string
	KycRegion     string
}

type Permissions struct {
	ContractTrade []string
	Spot          []string
	Wallet        []string
	Options       []string
	Derivatives   []string
	CopyTrading   []string
	BlockTrade    []string
	Exchange      []string
	NFT           []string
}

func (o GetKeyInfo) Do(c *Client) Response[KeyInfo] {
	return Get(c.user(), "query-api", o, forward[KeyInfo])
}

func (o *Client) GetKeyInfo() Response[KeyInfo] {
	return GetKeyInfo{}.Do(o)
}

// SubMember is a sub account of the master account.
//
//	MemberType  1: normal sub account, 6: custodial sub account
//	Status      1: normal, 2: login banned, 4: frozen
//	AccountMode 5: UTA2.0, 6: UTA2.0 Pro (list endpoints only)
type SubMember struct {
	Uid         string
	Username    string
	MemberType  int
	Status      int
	AccountMode int
	Remark      string
}

// Create Sub UID
// https://bybit-exchange.github.io/docs/v5/user/create-subuid
//
// Master account API key only.
//
//	username   Required string  6-16 characters, must include both numbers and letters.
//	                            Cannot be the same as an existing or deleted one
//	password            string  8-30 characters, numbers, upper and lowercase letters
//	memberType Required integer 1: normal sub account, 6: custodial sub account
//	switch              integer 0: turn off quick login (default), 1: turn on quick login
//	note                string  Remark
type CreateSubMember struct {
	Username   string
	Password   string `json:",omitempty"`
	MemberType int
	Switch     int    `json:",omitempty"`
	Note       string `json:",omitempty"`
}

func (o CreateSubMember) Do(c *Client) Response[SubMember] {
	return Post(c.user(), "create-sub-member", o, forward[SubMember])
}

func (o *Client) CreateSubMember(v CreateSubMember) Response[SubMember] {
	return v.Do(o)
}

// Get Sub UID List (Limited)
// https://bybit-exchange.github.io/docs/v5/user/subuid-list
//
// Master account API key only. Returns at most 1000 sub accounts;
// use GetSubMembersPage when the master account has more.
type GetSubMembers struct {
}

func (o GetSubMembers) Do(c *Client) Response[[]SubMember] {
	type result struct {
		SubMembers []SubMember
	}
	return Get(c.user(), "query-sub-members", o, func(r result) ([]SubMember, error) {
		return r.SubMembers, nil
	})
}

func (o *Client) GetSubMembers() Response[[]SubMember] {
	return GetSubMembers{}.Do(o)
}

// Get Sub UID List (Unlimited)
// https://bybit-exchange.github.io/docs/v5/user/page-subuid
//
// Master account API key only.
//
//	pageSize   string Data size per page. Maximum 100
//	nextCursor string Cursor. Use the nextCursor value of the previous response
type GetSubMembersPage struct {
	PageSize   int    `url:",omitempty"`
	NextCursor string `url:",omitempty"`
}

type SubMembersPage struct {
	SubMembers []SubMember
	NextCursor string
}

// Last reports whether the page is the final one: the exchange returns
// the cursor "0" (or no cursor) when there is nothing left to read.
func (o SubMembersPage) Last() bool {
	return o.NextCursor == "" || o.NextCursor == "0"
}

func (o GetSubMembersPage) Do(c *Client) Response[SubMembersPage] {
	return Get(c.user(), "submembers", o, forward[SubMembersPage])
}

func (o *Client) GetSubMembersPage(v GetSubMembersPage) Response[SubMembersPage] {
	return v.Do(o)
}

// Delete Sub UID
// https://bybit-exchange.github.io/docs/v5/user/rm-subuid
//
// Master account API key only. The exchange rejects the request while
// the sub account holds assets (see Error.SubMemberHasAssets).
//
//	subMemberId Required string Sub UID
type DeleteSubMember struct {
	SubMemberId string
}

func (o DeleteSubMember) Do(c *Client) Response[bool] {
	// the endpoint returns an empty result object
	return Post(c.user(), "del-submember", o, func(struct{}) (bool, error) {
		return true, nil
	})
}

func (o *Client) DeleteSubMember(v DeleteSubMember) Response[bool] {
	return v.Do(o)
}

// SubApiPermissions is the "permissions" object of the sub account API key
// requests. The exchange names its keys with a capital first letter, so the
// requests that carry it build their JSON body themselves (see rawJsonBody).
// An empty group is not sent.
//
//	ContractTrade ["Order","Position"]
//	Spot          ["SpotTrade"]
//	Wallet        ["AccountTransfer","SubMemberTransferList"]
//	Options       ["OptionsTrade"]
//	Derivatives   ["DerivativesTrade"]
//	Exchange      ["ExchangeHistory"]
//	Earn          ["Earn"]
type SubApiPermissions struct {
	ContractTrade []string `json:"ContractTrade,omitempty"`
	Spot          []string `json:"Spot,omitempty"`
	Wallet        []string `json:"Wallet,omitempty"`
	Options       []string `json:"Options,omitempty"`
	Derivatives   []string `json:"Derivatives,omitempty"`
	Exchange      []string `json:"Exchange,omitempty"`
	Earn          []string `json:"Earn,omitempty"`
}

// SubApiKey is the result of creating or updating a sub account API key.
// Secret is returned only by the create request and cannot be read later.
type SubApiKey struct {
	Id          ujson.Float64
	Note        string
	ApiKey      string
	ReadOnly    ujson.Bool
	Secret      string
	Permissions Permissions
	Ips         []string
}

// Create Sub UID API Key
// https://bybit-exchange.github.io/docs/v5/user/create-subuid-apikey
//
// Master account API key only.
//
//	subuid      Required integer Sub user Id
//	note                 string  Remark
//	readOnly    Required integer 0: read and write, 1: read only
//	ips                  string  IP binding, comma separated: "192.168.0.1,192.168.0.2".
//	                             Empty or "*" means no binding; such a key expires in 90 days
//	permissions Required object  At least one permission group must be passed
type CreateSubApiKey struct {
	Subuid      int64
	Note        string
	ReadOnly    int
	Ips         string
	Permissions SubApiPermissions
}

func (o CreateSubApiKey) jsonBody() ([]byte, error) {
	return json.Marshal(struct {
		Subuid      int64             `json:"subuid"`
		Note        string            `json:"note,omitempty"`
		ReadOnly    int               `json:"readOnly"`
		Ips         string            `json:"ips,omitempty"`
		Permissions SubApiPermissions `json:"permissions"`
	}{o.Subuid, o.Note, o.ReadOnly, o.Ips, o.Permissions})
}

func (o CreateSubApiKey) Do(c *Client) Response[SubApiKey] {
	return Post(c.user(), "create-sub-api", o, forward[SubApiKey])
}

func (o *Client) CreateSubApiKey(v CreateSubApiKey) Response[SubApiKey] {
	return v.Do(o)
}

// Modify Sub API Key
// https://bybit-exchange.github.io/docs/v5/user/modify-sub-apikey
//
// Only the passed fields are changed: a nil ReadOnly, an empty Ips and
// a nil Permissions keep the current values of the key.
//
//	apikey      string  Sub account API key. Required when the request is signed by
//	                    the master key; must be empty when signed by the sub key itself
//	readOnly    integer 0: read and write, 1: read only
//	ips         string  IP binding, comma separated. "*" removes the binding
//	permissions object  Permission groups to set
type UpdateSubApiKey struct {
	ApiKey      string
	ReadOnly    *int
	Ips         string
	Permissions *SubApiPermissions
}

func (o UpdateSubApiKey) jsonBody() ([]byte, error) {
	return json.Marshal(struct {
		ApiKey      string             `json:"apikey,omitempty"`
		ReadOnly    *int               `json:"readOnly,omitempty"`
		Ips         string             `json:"ips,omitempty"`
		Permissions *SubApiPermissions `json:"permissions,omitempty"`
	}{o.ApiKey, o.ReadOnly, o.Ips, o.Permissions})
}

func (o UpdateSubApiKey) Do(c *Client) Response[SubApiKey] {
	return Post(c.user(), "update-sub-api", o, forward[SubApiKey])
}

func (o *Client) UpdateSubApiKey(v UpdateSubApiKey) Response[SubApiKey] {
	return v.Do(o)
}

// Delete Sub API Key
// https://bybit-exchange.github.io/docs/v5/user/rm-sub-apikey
//
// The key becomes invalid immediately.
//
//	apikey string Sub account API key. Required when the request is signed by
//	              the master key; must be empty when signed by the sub key itself
type DeleteSubApiKey struct {
	ApiKey string
}

func (o DeleteSubApiKey) jsonBody() ([]byte, error) {
	return json.Marshal(struct {
		ApiKey string `json:"apikey,omitempty"`
	}{o.ApiKey})
}

func (o DeleteSubApiKey) Do(c *Client) Response[bool] {
	// the endpoint returns an empty result object
	return Post(c.user(), "delete-sub-api", o, func(struct{}) (bool, error) {
		return true, nil
	})
}

func (o *Client) DeleteSubApiKey(v DeleteSubApiKey) Response[bool] {
	return v.Do(o)
}

// Get Sub Account All API Keys
// https://bybit-exchange.github.io/docs/v5/user/list-sub-apikeys
//
// Master account API key only.
//
//	subMemberId Required string  Sub UID
//	limit                integer Limit for data size per page. [1, 20]. Default: 20
//	cursor               string  Cursor. Use the nextPageCursor value of the previous response
type GetSubApiKeys struct {
	SubMemberId string
	Limit       int    `url:",omitempty"`
	Cursor      string `url:",omitempty"`
}

// SubApiKeyInfo describes one API key of a sub account.
//
//	Status      1: permanent, 2: expired, 3: within the validity period,
//	            4: expires soon (less than 7 days)
//	Type        1: personal, 2: connected to a third-party app
//	DeadlineDay remaining valid days; set only for a key without IP binding
//	ExpiredAt   set only for a key without IP binding
//	Secret      always masked
type SubApiKeyInfo struct {
	Id          ujson.Float64
	Ips         []string
	ApiKey      string
	Note        string
	Status      int
	ExpiredAt   string
	CreatedAt   string
	Type        int
	Permissions Permissions
	Secret      string
	ReadOnly    ujson.Bool
	DeadlineDay int
	Flag        string
}

type SubApiKeysPage struct {
	Result         []SubApiKeyInfo
	NextPageCursor string
}

func (o GetSubApiKeys) Do(c *Client) Response[SubApiKeysPage] {
	return Get(c.user(), "sub-apikeys", o, forward[SubApiKeysPage])
}

func (o *Client) GetSubApiKeys(v GetSubApiKeys) Response[SubApiKeysPage] {
	return v.Do(o)
}
