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

func TestNewClient_UsesDefaultHttpClient(t *testing.T) {
	hosts := Hosts{API: "https://example.com/api/"}
	client := NewClient(nil, hosts)

	if client.httpClient != http.DefaultClient {
		t.Errorf("NewClient(nil) http client: got %v, want http.DefaultClient", client.httpClient)
	}

	testResponseStruct(t, "NewClient", client.Hosts, hosts)
}

func TestClient_SendRequest_ReturnsErrorForInvalidHost(t *testing.T) {
	client := NewClient(nil, Hosts{API: "%zz"})

	response, err := client.SendRequest(context.Background(), "GET", "blocks", nil, nil, nil, "api")
	if err == nil {
		t.Fatal("expected an error for an invalid host")
	}

	if response != nil {
		t.Errorf("expected no response, got %v", response)
	}
}

func TestClient_SendRequest_AddsTrailingSlashToHost(t *testing.T) {
	client, mux, serverURL, teardown := setupTest()
	defer teardown()

	client.Hosts.API = serverURL + baseURLPath

	mux.HandleFunc("/blocks", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, "{}")
	})

	var model map[string]interface{}
	response, err := client.SendRequest(context.Background(), "GET", "blocks", nil, nil, &model, "api")
	testGeneralError(t, "SendRequest", err)
	testResponseUrl(t, "SendRequest", response, baseURLPath+"/blocks")
}

func TestClient_SendRequest_ReturnsErrorForInvalidEndpoint(t *testing.T) {
	client, _, _, teardown := setupTest()
	defer teardown()

	if _, err := client.SendRequest(context.Background(), "GET", "%zz", nil, nil, nil, "api"); err == nil {
		t.Error("expected an error for an invalid endpoint")
	}
}

func TestClient_SendRequest_ReturnsErrorForInvalidMethod(t *testing.T) {
	client, _, _, teardown := setupTest()
	defer teardown()

	if _, err := client.SendRequest(context.Background(), "BAD METHOD", "blocks", nil, nil, nil, "api"); err == nil {
		t.Error("expected an error for an invalid method")
	}
}

func TestClient_SendRequest_ReturnsErrorWhenServerIsUnreachable(t *testing.T) {
	client, _, _, teardown := setupTest()
	teardown()

	response, err := client.SendRequest(context.Background(), "GET", "blocks", nil, nil, nil, "api")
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

	if _, err := client.SendRequest(ctx, "GET", "blocks", nil, nil, nil, "api"); err != context.Canceled {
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

	if _, err := client.SendRequest(ctx, "GET", "blocks", nil, nil, nil, "api"); err != context.Canceled {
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
	response, err := client.SendRequest(nil, "GET", "blocks", nil, nil, &model, "api")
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
	_, err := client.SendRequest(context.Background(), "GET", "raw", nil, nil, &buffer, "api")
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
	_, err := client.SendRequest(context.Background(), "GET", "empty", nil, nil, &model, "api")
	testGeneralError(t, "SendRequest", err)

	if model != nil {
		t.Errorf("expected an empty model, got %v", model)
	}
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

	calls := map[string]func() (interface{}, *http.Response, error){
		"ApiNodes.All":        func() (interface{}, *http.Response, error) { return client.ApiNodes.All(ctx, nil) },
		"Blockchain.Info":     func() (interface{}, *http.Response, error) { return client.Blockchain.Info(ctx) },
		"Blocks.List":         func() (interface{}, *http.Response, error) { return client.Blocks.List(ctx, nil) },
		"Blocks.Get":          func() (interface{}, *http.Response, error) { return client.Blocks.Get(ctx, "dummy") },
		"Blocks.First":        func() (interface{}, *http.Response, error) { return client.Blocks.First(ctx) },
		"Blocks.Last":         func() (interface{}, *http.Response, error) { return client.Blocks.Last(ctx) },
		"Blocks.Transactions": func() (interface{}, *http.Response, error) { return client.Blocks.Transactions(ctx, "dummy", nil) },
		"Commits.GetCommit":   func() (interface{}, *http.Response, error) { return client.Commits.GetCommit(ctx, 1) },
		"Contracts.All":       func() (interface{}, *http.Response, error) { return client.Contracts.All(ctx) },
		"Contracts.Abi":       func() (interface{}, *http.Response, error) { return client.Contracts.Abi(ctx, "dummy", "dummy") },
		"EVM.Call":            func() (interface{}, *http.Response, error) { return client.EVM.Call(ctx, &EvmRequest{}) },
		"Legacy.ColdWallets":  func() (interface{}, *http.Response, error) { return client.Legacy.ColdWallets(ctx, nil) },
		"Legacy.ColdWallet":   func() (interface{}, *http.Response, error) { return client.Legacy.ColdWallet(ctx, "dummy") },
		"Node.Status":         func() (interface{}, *http.Response, error) { return client.Node.Status(ctx) },
		"Node.Syncing":        func() (interface{}, *http.Response, error) { return client.Node.Syncing(ctx) },
		"Node.Configuration":  func() (interface{}, *http.Response, error) { return client.Node.Configuration(ctx) },
		"Node.Crypto":         func() (interface{}, *http.Response, error) { return client.Node.Crypto(ctx) },
		"Node.Fees":           func() (interface{}, *http.Response, error) { return client.Node.Fees(ctx, 7) },
		"Peers.List":          func() (interface{}, *http.Response, error) { return client.Peers.List(ctx, nil) },
		"Peers.Get":           func() (interface{}, *http.Response, error) { return client.Peers.Get(ctx, "127.0.0.1") },
		"Receipts.All":        func() (interface{}, *http.Response, error) { return client.Receipts.All(ctx, nil) },
		"Receipts.Get":        func() (interface{}, *http.Response, error) { return client.Receipts.Get(ctx, "dummy", nil) },
		"Receipts.Contracts":  func() (interface{}, *http.Response, error) { return client.Receipts.Contracts(ctx, nil) },
		"Rounds.Validators":   func() (interface{}, *http.Response, error) { return client.Rounds.Validators(ctx, "1") },
		"Rounds.All":          func() (interface{}, *http.Response, error) { return client.Rounds.All(ctx, nil) },
		"Rounds.Show":         func() (interface{}, *http.Response, error) { return client.Rounds.Show(ctx, "1") },
		"Tokens.All":          func() (interface{}, *http.Response, error) { return client.Tokens.All(ctx, nil) },
		"Tokens.Transfers":    func() (interface{}, *http.Response, error) { return client.Tokens.Transfers(ctx, nil) },
		"Tokens.Approvals":    func() (interface{}, *http.Response, error) { return client.Tokens.Approvals(ctx, nil) },
		"Tokens.Whitelist":    func() (interface{}, *http.Response, error) { return client.Tokens.Whitelist(ctx, nil) },
		"Tokens.Get":          func() (interface{}, *http.Response, error) { return client.Tokens.Get(ctx, "dummy") },
		"Tokens.TransfersFor": func() (interface{}, *http.Response, error) { return client.Tokens.TransfersFor(ctx, "dummy", nil) },
		"Tokens.ApprovalsFor": func() (interface{}, *http.Response, error) { return client.Tokens.ApprovalsFor(ctx, "dummy", nil) },
		"Tokens.HoldersFor":   func() (interface{}, *http.Response, error) { return client.Tokens.HoldersFor(ctx, "dummy") },
		"Transactions.List":   func() (interface{}, *http.Response, error) { return client.Transactions.List(ctx, nil) },
		"Transactions.Create": func() (interface{}, *http.Response, error) {
			return client.Transactions.Create(ctx, &CreateTransactionRequest{})
		},
		"Transactions.Get":             func() (interface{}, *http.Response, error) { return client.Transactions.Get(ctx, "dummy", nil) },
		"Transactions.ListUnconfirmed": func() (interface{}, *http.Response, error) { return client.Transactions.ListUnconfirmed(ctx, nil) },
		"Transactions.GetUnconfirmed":  func() (interface{}, *http.Response, error) { return client.Transactions.GetUnconfirmed(ctx, "dummy") },
		"Transactions.Configuration":   func() (interface{}, *http.Response, error) { return client.Transactions.Configuration(ctx) },
		"Validators.List":              func() (interface{}, *http.Response, error) { return client.Validators.List(ctx, nil) },
		"Validators.Get":               func() (interface{}, *http.Response, error) { return client.Validators.Get(ctx, "dummy") },
		"Validators.Blocks":            func() (interface{}, *http.Response, error) { return client.Validators.Blocks(ctx, "dummy", nil) },
		"Validators.Voters":            func() (interface{}, *http.Response, error) { return client.Validators.Voters(ctx, "dummy", nil) },
		"Votes.List":                   func() (interface{}, *http.Response, error) { return client.Votes.List(ctx, nil) },
		"Votes.Get":                    func() (interface{}, *http.Response, error) { return client.Votes.Get(ctx, "dummy", nil) },
		"Wallets.List":                 func() (interface{}, *http.Response, error) { return client.Wallets.List(ctx, nil) },
		"Wallets.Top":                  func() (interface{}, *http.Response, error) { return client.Wallets.Top(ctx, nil) },
		"Wallets.Get":                  func() (interface{}, *http.Response, error) { return client.Wallets.Get(ctx, "dummy") },
		"Wallets.Transactions":         func() (interface{}, *http.Response, error) { return client.Wallets.Transactions(ctx, "dummy", nil) },
		"Wallets.SentTransactions":     func() (interface{}, *http.Response, error) { return client.Wallets.SentTransactions(ctx, "dummy", nil) },
		"Wallets.ReceivedTransactions": func() (interface{}, *http.Response, error) {
			return client.Wallets.ReceivedTransactions(ctx, "dummy", nil)
		},
		"Wallets.Votes":     func() (interface{}, *http.Response, error) { return client.Wallets.Votes(ctx, "dummy", nil) },
		"Wallets.TokensFor": func() (interface{}, *http.Response, error) { return client.Wallets.TokensFor(ctx, "dummy", nil) },
		"Wallets.Tokens":    func() (interface{}, *http.Response, error) { return client.Wallets.Tokens(ctx, nil) },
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
