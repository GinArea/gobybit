package bybitv5

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestSetLeverage(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{}`))
	r := c.SetLeverage(SetLeverage{Category: Linear, Symbol: "BTCUSDT", BuyLeverage: "10", SellLeverage: "10"})
	if r.Error != nil || !r.Data {
		t.Fatalf("set leverage: %v %v", r.Data, r.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/position/set-leverage")
	if want := `{"category":"linear","symbol":"BTCUSDT","buyLeverage":"10","sellLeverage":"10"}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
}

// TestManagedErrorCodes checks that an exchange error of every new method
// reaches the caller as *Error and that exactly one new predicate matches.
func TestManagedErrorCodes(t *testing.T) {
	predicates := map[string]func(*Error) bool{
		"LeverageNotModified":      (*Error).LeverageNotModified,
		"TransferBalanceNotEnough": (*Error).TransferBalanceNotEnough,
		"TransferIdExists":         (*Error).TransferIdExists,
		"SubMemberTransferDenied":  (*Error).SubMemberTransferDenied,
		"SubMemberHasAssets":       (*Error).SubMemberHasAssets,
		"SubMemberNotBelongs":      (*Error).SubMemberNotBelongs,
	}
	transfer := CreateUniversalTransfer{TransferId: uuid.New(), Coin: "USDT", Amount: "1"}
	cases := []struct {
		code int
		name string
		call func(c *Client) error
	}{
		{110043, "LeverageNotModified", func(c *Client) error {
			return c.SetLeverage(SetLeverage{Category: Linear, Symbol: "BTCUSDT", BuyLeverage: "10", SellLeverage: "10"}).Error
		}},
		{131228, "TransferBalanceNotEnough", func(c *Client) error { return c.CreateUniversalTransfer(transfer).Error }},
		{131212, "TransferBalanceNotEnough", func(c *Client) error { return c.CreateUniversalTransfer(transfer).Error }},
		{131214, "TransferIdExists", func(c *Client) error { return c.CreateUniversalTransfer(transfer).Error }},
		{131227, "SubMemberTransferDenied", func(c *Client) error { return c.CreateUniversalTransfer(transfer).Error }},
		{141025, "SubMemberHasAssets", func(c *Client) error {
			return c.DeleteSubMember(DeleteSubMember{SubMemberId: "1"}).Error
		}},
		{500010, "SubMemberNotBelongs", func(c *Client) error {
			return c.CreateSubApiKey(CreateSubApiKey{Subuid: 1, Permissions: SubApiPermissions{Spot: []string{"SpotTrade"}}}).Error
		}},
		{40021, "SubMemberNotBelongs", func(c *Client) error {
			return c.GetSubApiKeys(GetSubApiKeys{SubMemberId: "1"}).Error
		}},
	}
	for _, tc := range cases {
		c, _ := newCaptureServer(t, fmt.Sprintf(`{"retCode":%d,"retMsg":"denied","result":{},"retExtInfo":{},"time":1}`, tc.code))
		err := tc.call(c)
		var e *Error
		if !errors.As(err, &e) {
			t.Fatalf("code %d: error is not *Error: %v", tc.code, err)
		}
		if e.Code != tc.code || e.Text != "denied" {
			t.Fatalf("code %d: error mismatch: %+v", tc.code, e)
		}
		for name, is := range predicates {
			if is(e) != (name == tc.name) {
				t.Fatalf("code %d: predicate %s = %v", tc.code, name, is(e))
			}
		}
	}
}
