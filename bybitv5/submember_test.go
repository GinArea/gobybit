package bybitv5

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// capture is the request seen by the mock server.
type capture struct {
	method string
	path   string
	query  string
	body   string
	sign   string
	ts     string
	window string
	calls  int
}

// newCaptureServer answers every request with the given body and records
// the last request. Requests go through the real transport chain of the
// client: parameter encoding, signing, HTTP, response parsing.
func newCaptureServer(t *testing.T, response string) (*Client, *capture) {
	t.Helper()
	got := new(capture)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got.method, got.path, got.query, got.body = r.Method, r.URL.Path, r.URL.RawQuery, string(b)
		got.sign = r.Header.Get("X-BAPI-SIGN")
		got.ts, got.window = r.Header.Get("X-BAPI-TIMESTAMP"), r.Header.Get("X-BAPI-RECV-WINDOW")
		got.calls++
		w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv, true), got
}

func okResponse(result string) string {
	return `{"retCode":0,"retMsg":"OK","result":` + result + `,"retExtInfo":{},"time":1676429344202}`
}

// bodyKeys decodes a JSON object body into its top-level keys.
func bodyKeys(t *testing.T, body string) map[string]json.RawMessage {
	t.Helper()
	m := make(map[string]json.RawMessage)
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("body is not a JSON object: %v: %s", err, body)
	}
	return m
}

func wantRequest(t *testing.T, got *capture, method, path string) {
	t.Helper()
	if got.method != method || got.path != path {
		t.Fatalf("request: %s %s, want %s %s", got.method, got.path, method, path)
	}
}

func wantKeys(t *testing.T, m map[string]json.RawMessage, keys ...string) {
	t.Helper()
	if len(m) != len(keys) {
		t.Fatalf("body keys: %v, want exactly %v", m, keys)
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			t.Fatalf("body has no key %q: %v", k, m)
		}
	}
}

func TestCreateSubMember(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{"uid":"53888000","username":"xxx0001","memberType":1,"status":1,"remark":"test"}`))
	r := c.CreateSubMember(CreateSubMember{Username: "xxx0001", MemberType: 1})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/user/create-sub-member")
	m := bodyKeys(t, got.body)
	wantKeys(t, m, "username", "memberType")
	if string(m["username"]) != `"xxx0001"` || string(m["memberType"]) != `1` {
		t.Fatalf("body values: %s", got.body)
	}
	if r.Data.Uid != "53888000" || r.Data.Username != "xxx0001" || r.Data.MemberType != 1 || r.Data.Status != 1 || r.Data.Remark != "test" {
		t.Fatalf("result mismatch: %+v", r.Data)
	}
}

func TestSubMembersLists(t *testing.T) {
	list := `{"subMembers":[{"uid":"106314365","username":"xxxx02","memberType":1,"status":1,"accountMode":5,"remark":""},{"uid":"106279879","username":"xxxx01","memberType":1,"status":1,"accountMode":6,"remark":"r"}],"nextCursor":"344"}`

	c, got := newCaptureServer(t, okResponse(list))
	all := c.GetSubMembers()
	if all.Error != nil {
		t.Fatalf("error: %v", all.Error)
	}
	wantRequest(t, got, http.MethodGet, "/v5/user/query-sub-members")
	if len(all.Data) != 2 || all.Data[0].Uid != "106314365" || all.Data[1].AccountMode != 6 || all.Data[1].Remark != "r" {
		t.Fatalf("list mismatch: %+v", all.Data)
	}

	page := c.GetSubMembersPage(GetSubMembersPage{PageSize: 100, NextCursor: "x"})
	if page.Error != nil {
		t.Fatalf("error: %v", page.Error)
	}
	wantRequest(t, got, http.MethodGet, "/v5/user/submembers")
	if !strings.Contains(got.query, "pageSize=100") || !strings.Contains(got.query, "nextCursor=x") {
		t.Fatalf("query: %s", got.query)
	}
	if len(page.Data.SubMembers) != 2 || page.Data.NextCursor != "344" {
		t.Fatalf("page mismatch: %+v", page.Data)
	}
	if page.Data.Last() {
		t.Fatalf("page with cursor 344 must not be the last one")
	}

	first := c.GetSubMembersPage(GetSubMembersPage{})
	if first.Error != nil {
		t.Fatalf("error: %v", first.Error)
	}
	if got.query != "" {
		t.Fatalf("unset params must not be sent: %s", got.query)
	}

	for _, cursor := range []string{"", "0"} {
		if !(SubMembersPage{NextCursor: cursor}).Last() {
			t.Fatalf("cursor %q must mean the last page", cursor)
		}
	}
}

func TestCreateSubApiKeyBodyCase(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{"id":"16651283","note":"pool","apiKey":"SUBKEY","readOnly":0,"secret":"SUBSECRET","permissions":{"ContractTrade":["Order","Position"],"Spot":[],"Wallet":[],"Options":[],"Derivatives":[],"CopyTrading":[],"BlockTrade":[],"Exchange":[],"NFT":[]}}`))
	r := c.CreateSubApiKey(CreateSubApiKey{
		Subuid:      53888000,
		Ips:         "192.168.0.1,192.168.0.2",
		Permissions: SubApiPermissions{ContractTrade: []string{"Order", "Position"}},
	})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/user/create-sub-api")
	want := `{"subuid":53888000,"readOnly":0,"ips":"192.168.0.1,192.168.0.2","permissions":{"ContractTrade":["Order","Position"]}}`
	if got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
	// the signature must cover exactly the body that was sent
	if want := signHmac(got.ts+"test-key"+got.window+got.body, "test-secret"); got.sign != want {
		t.Fatalf("signature does not match the sent body")
	}
	if r.Data.ApiKey != "SUBKEY" || r.Data.Secret != "SUBSECRET" || r.Data.ReadOnly.Value() || r.Data.Note != "pool" {
		t.Fatalf("result mismatch: %+v", r.Data)
	}
	if len(r.Data.Permissions.ContractTrade) != 2 {
		t.Fatalf("permissions mismatch: %+v", r.Data.Permissions)
	}
}

func TestUpdateSubApiKeyPartial(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{"id":"16651283","note":"pool","apiKey":"SUBKEY","readOnly":0,"secret":"","permissions":{"ContractTrade":["Order"]},"ips":["10.0.0.1","10.0.0.2"]}`))

	r := c.UpdateSubApiKey(UpdateSubApiKey{ApiKey: "SUBKEY", Ips: "10.0.0.1,10.0.0.2"})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/user/update-sub-api")
	if want := `{"apikey":"SUBKEY","ips":"10.0.0.1,10.0.0.2"}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
	if len(r.Data.Ips) != 2 || r.Data.Ips[1] != "10.0.0.2" {
		t.Fatalf("ips mismatch: %+v", r.Data.Ips)
	}

	// an explicit zero must reach the exchange
	zero := 0
	if r := c.UpdateSubApiKey(UpdateSubApiKey{ApiKey: "SUBKEY", ReadOnly: &zero}); r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	if want := `{"apikey":"SUBKEY","readOnly":0}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}

	perm := &SubApiPermissions{Wallet: []string{"AccountTransfer"}}
	if r := c.UpdateSubApiKey(UpdateSubApiKey{ApiKey: "SUBKEY", Permissions: perm}); r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	if want := `{"apikey":"SUBKEY","permissions":{"Wallet":["AccountTransfer"]}}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
}

func TestDeleteSubApiKeyAndSubMember(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{}`))

	k := c.DeleteSubApiKey(DeleteSubApiKey{ApiKey: "SUBKEY"})
	if k.Error != nil || !k.Data {
		t.Fatalf("delete key: %v %v", k.Data, k.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/user/delete-sub-api")
	if want := `{"apikey":"SUBKEY"}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}

	// signed by the sub key itself: the parameter must be absent
	if r := c.DeleteSubApiKey(DeleteSubApiKey{}); r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	if got.body != `{}` {
		t.Fatalf("body: %s", got.body)
	}

	m := c.DeleteSubMember(DeleteSubMember{SubMemberId: "53888000"})
	if m.Error != nil || !m.Data {
		t.Fatalf("delete member: %v %v", m.Data, m.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/user/del-submember")
	if want := `{"subMemberId":"53888000"}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
}

func TestGetSubApiKeys(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{"result":[{"id":"24828209","ips":["1.1.1.1","2.2.2.2","3.3.3.3"],"apiKey":"SUBKEY","note":"pool","status":1,"expiredAt":"2023-12-01T02:36:06Z","createdAt":"2023-08-25T06:42:39Z","type":1,"permissions":{"ContractTrade":["Order","Position"],"Spot":[],"Wallet":[]},"secret":"********","readOnly":false,"deadlineDay":-1,"flag":"hmac"}],"nextPageCursor":"next"}`))
	r := c.GetSubApiKeys(GetSubApiKeys{SubMemberId: "53888000"})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodGet, "/v5/user/sub-apikeys")
	if got.query != "subMemberId=53888000" {
		t.Fatalf("query: %s", got.query)
	}
	if len(r.Data.Result) != 1 || r.Data.NextPageCursor != "next" {
		t.Fatalf("page mismatch: %+v", r.Data)
	}
	k := r.Data.Result[0]
	if k.Type != 1 || len(k.Ips) != 3 || k.Status != 1 || k.ApiKey != "SUBKEY" || k.ReadOnly.Value() || k.DeadlineDay != -1 || k.Flag != "hmac" || k.ExpiredAt != "2023-12-01T02:36:06Z" {
		t.Fatalf("key mismatch: %+v", k)
	}
	if len(k.Permissions.ContractTrade) != 2 {
		t.Fatalf("permissions mismatch: %+v", k.Permissions)
	}

	if r := c.GetSubApiKeys(GetSubApiKeys{SubMemberId: "1", Limit: 20, Cursor: "c"}); r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	if !strings.Contains(got.query, "limit=20") || !strings.Contains(got.query, "cursor=c") {
		t.Fatalf("query: %s", got.query)
	}
}

// TestPostDefaultBodyUnchanged guards the default POST path: a request
// without its own JSON body keeps the first letter of every key lower-cased.
func TestPostDefaultBodyUnchanged(t *testing.T) {
	c, got := newCaptureServer(t, okResponse(`{}`))
	r := c.SwitchPositionMode(SwitchPositionMode{Category: Linear, Symbol: "BTCUSDT", Mode: 3})
	if r.Error != nil {
		t.Fatalf("error: %v", r.Error)
	}
	wantRequest(t, got, http.MethodPost, "/v5/position/switch-mode")
	if want := `{"category":"linear","symbol":"BTCUSDT","mode":3}`; got.body != want {
		t.Fatalf("body:\n got %s\nwant %s", got.body, want)
	}
}
