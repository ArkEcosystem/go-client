// This file is part of Ark Go Client.
//
// (c) Ark Ecosystem <info@ark.io>
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package client

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"
)

func TestNewClient_UsesDefaults(t *testing.T) {
	client := NewClient(nil)

	if client.client != http.DefaultClient {
		t.Errorf("NewClient(nil) http client: got %v, want http.DefaultClient", client.client)
	}

	if got := client.BaseURL.String(); got != defaultBaseURL {
		t.Errorf("NewClient(nil) BaseURL: got %v, want %v", got, defaultBaseURL)
	}
}

func TestClient_SendRequest_RequiresTrailingSlash(t *testing.T) {
	client, _, serverURL, teardown := setupTest()
	defer teardown()

	client.BaseURL, _ = url.Parse(serverURL + baseURLPath)

	response, err := client.SendRequest(context.Background(), "GET", "blocks", nil, nil, nil)
	if err == nil {
		t.Fatal("expected an error for a BaseURL without a trailing slash")
	}

	if response != nil {
		t.Errorf("expected no response, got %v", response)
	}
}

func TestClient_SendRequest_ReturnsErrorForInvalidEndpoint(t *testing.T) {
	client, _, _, teardown := setupTest()
	defer teardown()

	if _, err := client.SendRequest(context.Background(), "GET", "%zz", nil, nil, nil); err == nil {
		t.Error("expected an error for an invalid endpoint")
	}
}

func TestClient_SendRequest_ReturnsErrorForInvalidMethod(t *testing.T) {
	client, _, _, teardown := setupTest()
	defer teardown()

	if _, err := client.SendRequest(context.Background(), "BAD METHOD", "blocks", nil, nil, nil); err == nil {
		t.Error("expected an error for an invalid method")
	}
}

func TestClient_SendRequest_ReturnsErrorWhenServerIsUnreachable(t *testing.T) {
	client, _, _, teardown := setupTest()
	teardown()

	response, err := client.SendRequest(context.Background(), "GET", "blocks", nil, nil, nil)
	if _, ok := err.(*url.Error); !ok {
		t.Errorf("expected a *url.Error, got %T: %v", err, err)
	}

	if response != nil {
		t.Errorf("expected no response, got %v", response)
	}
}

func TestClient_SendRequest_ReturnsContextErrorWhenCancelled(t *testing.T) {
	client, _, _, teardown := setupTest()
	teardown()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := client.SendRequest(ctx, "GET", "blocks", nil, nil, nil); err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestClient_SendRequest_CancelsInFlightRequest(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	started := make(chan struct{})
	mux.HandleFunc("/blocks", func(writer http.ResponseWriter, request *http.Request) {
		close(started)

		// Without the context attached, the request is never cancelled, so stop waiting eventually
		select {
		case <-request.Context().Done():
		case <-time.After(5 * time.Second):
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()

	if _, err := client.SendRequest(ctx, "GET", "blocks", nil, nil, nil); err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestClient_SendRequest_ReturnsErrorForNilContext(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	mux.HandleFunc("/blocks", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, "{}")
	})

	var model map[string]interface{}

	//lint:ignore SA1012 checking that a nil context is rejected
	response, err := client.SendRequest(nil, "GET", "blocks", nil, nil, &model)
	if err == nil {
		t.Error("expected an error for a nil context")
	}

	if response != nil {
		t.Errorf("expected no response, got %v", response)
	}
}

func TestClient_SendRequest_WritesResponseToWriter(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	mux.HandleFunc("/raw", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, "raw body")
	})

	var buffer bytes.Buffer
	_, err := client.SendRequest(context.Background(), "GET", "raw", nil, nil, &buffer)
	testGeneralError(t, "SendRequest", err)

	if got := buffer.String(); got != "raw body" {
		t.Errorf("response body: got %q, want %q", got, "raw body")
	}
}

func TestClient_SendRequest_AllowsEmptyResponse(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	mux.HandleFunc("/empty", func(writer http.ResponseWriter, request *http.Request) {})

	var model map[string]interface{}
	_, err := client.SendRequest(context.Background(), "GET", "empty", nil, nil, &model)
	testGeneralError(t, "SendRequest", err)

	if model != nil {
		t.Errorf("expected an empty model, got %v", model)
	}
}

func TestClient_SendRequest_DefaultsPaginationToFirstPage(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	mux.HandleFunc("/blocks", func(writer http.ResponseWriter, request *http.Request) {
		if got := request.URL.Query().Get("page"); got != "1" {
			t.Errorf("page: got %q, want %q", got, "1")
		}

		fmt.Fprint(writer, "{}")
	})

	_, _, err := client.Blocks.List(context.Background(), &Pagination{Limit: 1})
	testGeneralError(t, "Blocks.List", err)
}

func TestClient_SendRequest_AllowsNilPagination(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	mux.HandleFunc("/blocks", func(writer http.ResponseWriter, request *http.Request) {
		if got := request.URL.RawQuery; got != "" {
			t.Errorf("query: got %q, want none", got)
		}

		fmt.Fprint(writer, "{}")
	})

	_, _, err := client.Blocks.List(context.Background(), nil)
	testGeneralError(t, "Blocks.List", err)
}

// Every service method should return a nil result and the decoding error
// when the API responds with invalid JSON.
func TestServices_ReturnErrorForInvalidJson(t *testing.T) {
	client, mux, _, teardown := setupTest()
	defer teardown()

	mux.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, "{invalid")
	})

	ctx := context.Background()
	query := &Pagination{}

	calls := map[string]func() (interface{}, *http.Response, error){
		"Blocks.List":         func() (interface{}, *http.Response, error) { return client.Blocks.List(ctx, query) },
		"Blocks.Get":          func() (interface{}, *http.Response, error) { return client.Blocks.Get(ctx, 1) },
		"Blocks.First":        func() (interface{}, *http.Response, error) { return client.Blocks.First(ctx) },
		"Blocks.Last":         func() (interface{}, *http.Response, error) { return client.Blocks.Last(ctx) },
		"Blocks.Transactions": func() (interface{}, *http.Response, error) { return client.Blocks.Transactions(ctx, 1, query) },
		"Delegates.List":      func() (interface{}, *http.Response, error) { return client.Delegates.List(ctx, query) },
		"Delegates.Get":       func() (interface{}, *http.Response, error) { return client.Delegates.Get(ctx, "dummy") },
		"Delegates.Blocks":    func() (interface{}, *http.Response, error) { return client.Delegates.Blocks(ctx, "dummy", query) },
		"Delegates.Voters":    func() (interface{}, *http.Response, error) { return client.Delegates.Voters(ctx, "dummy", query) },
		"Locks.List":          func() (interface{}, *http.Response, error) { return client.Locks.List(ctx, query) },
		"Locks.Get":           func() (interface{}, *http.Response, error) { return client.Locks.Get(ctx, "dummy") },
		"Locks.Unlocked": func() (interface{}, *http.Response, error) {
			return client.Locks.Unlocked(ctx, query, &LocksUnlockedRequest{})
		},
		"Node.Status":        func() (interface{}, *http.Response, error) { return client.Node.Status(ctx) },
		"Node.Syncing":       func() (interface{}, *http.Response, error) { return client.Node.Syncing(ctx) },
		"Node.Configuration": func() (interface{}, *http.Response, error) { return client.Node.Configuration(ctx) },
		"Node.Fees":          func() (interface{}, *http.Response, error) { return client.Node.Fees(ctx, 7) },
		"Peers.List":         func() (interface{}, *http.Response, error) { return client.Peers.List(ctx, query) },
		"Peers.Get":          func() (interface{}, *http.Response, error) { return client.Peers.Get(ctx, "127.0.0.1") },
		"Rounds.Delegates":   func() (interface{}, *http.Response, error) { return client.Rounds.Delegates(ctx, 1) },
		"Transactions.List":  func() (interface{}, *http.Response, error) { return client.Transactions.List(ctx, query) },
		"Transactions.Create": func() (interface{}, *http.Response, error) {
			return client.Transactions.Create(ctx, &CreateTransactionRequest{})
		},
		"Transactions.Get":             func() (interface{}, *http.Response, error) { return client.Transactions.Get(ctx, "dummy") },
		"Transactions.ListUnconfirmed": func() (interface{}, *http.Response, error) { return client.Transactions.ListUnconfirmed(ctx, query) },
		"Transactions.GetUnconfirmed":  func() (interface{}, *http.Response, error) { return client.Transactions.GetUnconfirmed(ctx, "dummy") },
		"Transactions.Types":           func() (interface{}, *http.Response, error) { return client.Transactions.Types(ctx) },
		"Transactions.Fees":            func() (interface{}, *http.Response, error) { return client.Transactions.Fees(ctx) },
		"Votes.List":                   func() (interface{}, *http.Response, error) { return client.Votes.List(ctx, query) },
		"Votes.Get":                    func() (interface{}, *http.Response, error) { return client.Votes.Get(ctx, "dummy") },
		"Wallets.List":                 func() (interface{}, *http.Response, error) { return client.Wallets.List(ctx, query) },
		"Wallets.Top":                  func() (interface{}, *http.Response, error) { return client.Wallets.Top(ctx, query) },
		"Wallets.Get":                  func() (interface{}, *http.Response, error) { return client.Wallets.Get(ctx, "dummy") },
		"Wallets.Locks":                func() (interface{}, *http.Response, error) { return client.Wallets.Locks(ctx, "dummy", query) },
		"Wallets.Transactions":         func() (interface{}, *http.Response, error) { return client.Wallets.Transactions(ctx, "dummy", query) },
		"Wallets.SentTransactions": func() (interface{}, *http.Response, error) {
			return client.Wallets.SentTransactions(ctx, "dummy", query)
		},
		"Wallets.ReceivedTransactions": func() (interface{}, *http.Response, error) {
			return client.Wallets.ReceivedTransactions(ctx, "dummy", query)
		},
		"Wallets.Votes": func() (interface{}, *http.Response, error) { return client.Wallets.Votes(ctx, "dummy", query) },
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			result, response, err := call()
			if err == nil {
				t.Error("expected an error")
			}

			if response == nil {
				t.Error("expected the response to be returned")
			}

			if !reflect.ValueOf(result).IsNil() {
				t.Errorf("expected a nil result, got %v", result)
			}
		})
	}
}
