package bybitv5

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/msw-x/moon/ufmt"
	"github.com/msw-x/moon/uhttp"
)

// rawJsonBody is implemented by POST requests that build their JSON body
// themselves. The default path lower-cases the first letter of every JSON
// key at any depth, so a request that must send a key starting with a
// capital letter (for example "ContractTrade" inside "permissions") cannot
// use it. A body returned by jsonBody is sent and signed as is.
type rawJsonBody interface {
	jsonBody() ([]byte, error)
}

func req[R, T any](c *Client, method string, path string, request any, transform func(R) (T, error), sign bool) (r Response[T]) {
	var perf *uhttp.Performer
	switch method {
	case http.MethodGet:
		perf = c.c.Get(path).Params(request)
	case http.MethodPost:
		if raw, ok := request.(rawJsonBody); ok {
			body, err := raw.jsonBody()
			if err != nil {
				r.Error = err
				return
			}
			perf = c.c.Post(path).ContentTypeJson().Body(body)
		} else {
			perf = c.c.Post(path).Json(request)
		}
	default:
		r.Error = fmt.Errorf("forbidden method: %s", method)
		return
	}
	if sign && c.s != nil {
		if perf.Request.Header == nil {
			perf.Request.Header = make(http.Header)
		}
		switch method {
		case http.MethodGet:
			c.s.HeaderGet(perf.Request.Header, perf.Request.Params)
		case http.MethodPost:
			c.s.HeaderPost(perf.Request.Header, perf.Request.Body)
			if c.referer != "" {
				perf.Header("Referer", c.referer).Header("x-referer", c.referer)
			}
		}
	}
	h := perf.Do()
	if h.Error == nil {
		r.StatusCode = h.StatusCode
		if h.StatusCode == http.StatusOK {
			if h.BodyExists() {
				// fmt.Println(string(h.Body))
				raw := new(response[R])
				r.Time = raw.Time
				r.Error = h.Json(raw)
				if r.Ok() {
					r.Error = raw.Error()
					if r.Ok() {
						r.Data, r.Error = transform(raw.Result)
					}
				}
			}
		} else {
			r.Error = errors.New(ufmt.Join(h.Status, h.Text()))
		}
		if sign {
			r.SetErrorIfNil(h.HeaderTo(&r.Limit))
		}
	} else {
		r.Error = h.Error
	}
	return
}

func request[R, T any](c *Client, method string, path string, request any, transform func(R) (T, error), sign bool) (r Response[T]) {
	var attempt int
	for {
		r = req(c, method, path, request, transform, sign)
		if r.StatusCode != http.StatusOK && c.onTransportError != nil {
			if c.onTransportError(r.Error, method, r.StatusCode, attempt) {
				attempt++
				continue
			}
		}
		break
	}
	return
}

func GetPub[R, T any](c *Client, path string, req any, transform func(R) (T, error)) Response[T] {
	return request(c, http.MethodGet, path, req, transform, false)
}

func Get[R, T any](c *Client, path string, req any, transform func(R) (T, error)) Response[T] {
	return request(c, http.MethodGet, path, req, transform, true)
}

func Post[R, T any](c *Client, path string, req any, transform func(R) (T, error)) Response[T] {
	return request(c, http.MethodPost, path, req, transform, true)
}
