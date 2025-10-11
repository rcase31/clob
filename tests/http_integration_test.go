package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/rcase31/clob/internal"
	"github.com/rcase31/clob/internal/domain"
	"go.uber.org/fx"
)

type createOrderReq struct {
	Type      string `json:"type"`
	Quantity  int64  `json:"quantity"`
	AccountID string `json:"account_id"`
	Currency  string `json:"currency"`
}

type createOrderResp struct {
	ID string `json:"id"`
}

func TestHTTP_CreateGetCancelOrder(t *testing.T) {
	const port = ":8082"
	t.Setenv("PORT", port)
	app := fx.New(internal.Module)
	go app.Run()
	defer app.Stop(t.Context())

	url := "http://localhost" + port
	var orderID string

	// create order
	t.Run("Create new order", func(t *testing.T) {
		reqBody := createOrderReq{
			Type:      "BUY",
			Quantity:  5,
			AccountID: "acct-http",
			Currency:  "BTC",
		}
		b, _ := json.Marshal(reqBody)
		resp, err := http.Post(url+"/orders", "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatalf("post create order failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status create: %v", resp.Status)
		}
		var cr createOrderResp
		if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
			t.Fatalf("decode create resp: %v", err)
		}
		if cr.ID == "" {
			t.Fatalf("expected created id")
		}
		orderID = cr.ID
	})

	// get order
	t.Run("Get order", func(t *testing.T) {
		resp2, err := http.Get(url + "/orders/" + orderID)
		if err != nil {
			t.Fatalf("get order failed: %v", err)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status get: %v", resp2.Status)
		}
		var got domain.Order
		if err := json.NewDecoder(resp2.Body).Decode(&got); err != nil {
			t.Fatalf("decode get resp: %v", err)
		}
		if got.ID != orderID {
			t.Fatalf("get returned wrong id: want %s got %s", orderID, got.ID)
		}
		if got.Status != domain.PENDING {
			t.Fatalf("expected PENDING, got %v", got.Status)
		}
	})

	// cancel
	t.Run("Cancel order", func(t *testing.T) {

		cancelResp, err := http.Post(url+"/orders/"+orderID+"/cancel", "", nil)
		if err != nil {
			t.Fatalf("cancel request failed: %v", err)
		}
		defer cancelResp.Body.Close()
		if cancelResp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status cancel: %v", cancelResp.Status)
		}
		var cancelled domain.Order
		if err := json.NewDecoder(cancelResp.Body).Decode(&cancelled); err != nil {
			t.Fatalf("decode cancel resp: %v", err)
		}
		if cancelled.Status != domain.CANCELLED {
			t.Fatalf("expected CANCELLED after cancel, got %v", cancelled.Status)
		}
	})
}
