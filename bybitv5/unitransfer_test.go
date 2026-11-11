package bybitv5

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestCreateUniversalTransfer(t *testing.T) {
	id := uuid.MustParse("be7a2462-1138-4e27-80b1-62653f24925e")
	c, got := newCaptureServer(t, okResponse(`{"transferId":"be7a2462-1138-4e27-80b1-62653f24925e","status":"SUCCESS"}`))
	r := c.CreateUniversalTransfer(CreateUniversalTransfer{
		TransferId:      id,
		Coin:            "USDT",
		Amount:          "1.5",
		FromMemberId:    592334,
		ToMemberId:      691355,
		FromAccountType: AccountFund,
		ToAccountType:   AccountUnified,
	})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/asset/transfer/universal-transfer")
	want := `{"transferId":"be7a2462-1138-4e27-80b1-62653f24925e","coin":"USDT","amount":"1.5","fromMemberId":592334,"toMemberId":691355,"fromAccountType":"FUND","toAccountType":"UNIFIED"}`
	if got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
	if r.Data.TransferId != id || r.Data.Status != TransferSuccess {
		t.Fatalf("result mismatch: %+v", r.Data)
	}
}

func TestCreateUniversalTransferEmptyId(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{}`))
	r := c.CreateUniversalTransfer(CreateUniversalTransfer{Coin: "USDT", Amount: "1"})
	if r.Error == nil {
		t.Fatalf("empty transferId must be rejected")
	}
	if got.calls != 0 {
		t.Fatalf("no request is expected, got %d", got.calls)
	}
}

func TestGetUniversalTransfers(t *testing.T) {
	list := `{"list":[` +
		`{"transferId":"30effa41-501f-4020-acd8-e57d9f81e23d","coin":"USDC","amount":"1000.00000001","timestamp":"1672134373000","status":"SUCCESS","fromAccountType":"FUND","toAccountType":"UNIFIED","fromMemberId":"533285","toMemberId":"592324","withdrawReqId":"w1","depositReqId":"d1"},` +
		`{"transferId":"a","coin":"USDT","amount":"1","timestamp":"1","status":"PENDING","fromAccountType":"UNIFIED","toAccountType":"FUND","fromMemberId":"1","toMemberId":"2"},` +
		`{"transferId":"b","coin":"USDT","amount":"1","timestamp":"1","status":"FAILED","fromAccountType":"UNIFIED","toAccountType":"FUND","fromMemberId":"1","toMemberId":"2"},` +
		`{"transferId":"c","coin":"USDT","amount":"1","timestamp":"1","status":"STATUS_UNKNOWN","fromAccountType":"UNIFIED","toAccountType":"FUND","fromMemberId":"1","toMemberId":"2"}` +
		`],"nextPageCursor":"cur"}`
	c, got := newCaptureServer(t, okResponse(list))
	r := c.GetUniversalTransfers(GetUniversalTransfers{
		TransferId: "30effa41-501f-4020-acd8-e57d9f81e23d",
		StartTime:  1672134000000,
		EndTime:    1672138000000,
	})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodGet, "/v5/asset/transfer/query-universal-transfer-list")
	for _, p := range []string{"transferId=30effa41-501f-4020-acd8-e57d9f81e23d", "startTime=1672134000000", "endTime=1672138000000"} {
		if !strings.Contains(got.query, p) {
			t.Fatalf("query has no %s: %s", p, got.query)
		}
	}
	for _, p := range []string{"coin", "status", "fromMemberId", "toMemberId", "limit", "cursor"} {
		if strings.Contains(got.query, p+"=") {
			t.Fatalf("unset param %s must not be sent: %s", p, got.query)
		}
	}
	if len(r.Data.List) != 4 || r.Data.NextPageCursor != "cur" {
		t.Fatalf("page mismatch: %+v", r.Data)
	}
	f := r.Data.List[0]
	if f.Amount != "1000.00000001" || f.Status != TransferSuccess || f.FromAccountType != AccountFund || f.ToAccountType != AccountUnified ||
		f.FromMemberId != "533285" || f.ToMemberId != "592324" || f.WithdrawReqId != "w1" || f.DepositReqId != "d1" || f.Timestamp != "1672134373000" {
		t.Fatalf("record mismatch: %+v", f)
	}
	want := []TransferStatus{TransferSuccess, TransferPending, TransferFailed, TransferUnknown}
	for i, s := range want {
		if r.Data.List[i].Status != s {
			t.Fatalf("status %d: %s, want %s", i, r.Data.List[i].Status, s)
		}
	}

	if r := c.GetUniversalTransfers(GetUniversalTransfers{Coin: "USDT", Status: TransferPending, Limit: 50, Cursor: "cur"}); r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	for _, p := range []string{"coin=USDT", "status=PENDING", "limit=50", "cursor=cur"} {
		if !strings.Contains(got.query, p) {
			t.Fatalf("query has no %s: %s", p, got.query)
		}
	}
}

func TestGetTransferableAmount(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{"availableWithdrawal":"4.54549050","availableWithdrawalMap":{"USDT":"4.54549050","BTC":"0.00000001"}}`))
	r := c.GetTransferableAmount(GetTransferableAmount{CoinName: "USDT,BTC"})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodGet, "/v5/account/withdrawal")
	if got.query != "coinName=USDT%2CBTC" && got.query != "coinName=USDT,BTC" {
		t.Fatalf("query: %s", got.query)
	}
	if r.Data.AvailableWithdrawal != "4.54549050" || r.Data.AvailableWithdrawalMap["USDT"] != "4.54549050" || r.Data.AvailableWithdrawalMap["BTC"] != "0.00000001" {
		t.Fatalf("result mismatch: %+v", r.Data)
	}
}
