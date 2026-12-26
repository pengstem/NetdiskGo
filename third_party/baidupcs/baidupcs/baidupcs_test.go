package baidupcs

import (
	"net/http"
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/requester"
)

type tokenTransport struct {
	t *testing.T
}

func (tr tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if got := req.URL.Query().Get("app_id"); got != "250528" {
		tr.t.Errorf("app_id = %q, want 250528", got)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

func TestPrepareBDStokenDecimalAppID(t *testing.T) {
	client := requester.NewHTTPClient()
	client.SetKeepAlive(false) // Initialize the default transport before replacing it.
	client.Transport = tokenTransport{t}
	pcs := NewPCSWithClient(250528, client)
	body, err := pcs.PrepareBDStoken()
	if err != nil {
		t.Fatal(err)
	}
	body.Close()
}

func TestCopyPCSStartsWithIndependentCache(t *testing.T) {
	pcs := NewPCS(250528, "test")
	original := pcs.cacheOpMap.LazyInitCachePoolOp(OperationFilesDirectoriesList)
	clone := pcs.CopyPCS()
	if clone.client != pcs.client || clone.appID != pcs.appID {
		t.Fatal("copy lost the client or app ID")
	}
	if clone.cacheOpMap.LazyInitCachePoolOp(OperationFilesDirectoriesList) == original {
		t.Fatal("copy reused the original cache")
	}
}
