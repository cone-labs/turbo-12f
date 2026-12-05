package httpfake

import (
	"context"
	"net/http"
	"net/http/httptest"
)

type transport struct{ handler http.Handler }

func Client(handler http.Handler) *http.Client {
	return &http.Client{Transport: transport{handler}}
}

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	done := make(chan *http.Response, 1)
	go func() {
		rec := httptest.NewRecorder()
		t.handler.ServeHTTP(rec, req)
		done <- rec.Result()
	}()
	select {
	case resp := <-done:
		resp.Request = req
		return resp, nil
	case <-req.Context().Done():
		return nil, context.Cause(req.Context())
	}
}
