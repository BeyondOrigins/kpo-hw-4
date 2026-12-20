package tests

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	paymentPorts "hw-4/internal/payments/ports"
)

type apiClient struct {
	url    string
	client *http.Client
}

type response struct {
	status int
	header http.Header
	body   []byte
}

type order struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func newAPI(t *testing.T) *apiClient {
	t.Helper()
	url := os.Getenv("API_URL")
	if url == "" {
		t.Skip("set API_URL or run docker compose run --rm --build api-tests")
	}
	api := &apiClient{
		url:    strings.TrimRight(url, "/"),
		client: &http.Client{Timeout: 5 * time.Second},
	}
	waitFor(t, "API readiness", func() bool {
		for _, path := range []string{"/accounts/balance", "/orders"} {
			res, err := api.request(http.MethodGet, path, "", "")
			if err != nil || res.status != http.StatusBadRequest {
				return false
			}
		}
		return true
	})
	return api
}

func (api *apiClient) request(method, path, userID, body string) (response, error) {
	req, err := http.NewRequest(method, api.url+path, strings.NewReader(body))
	if err != nil {
		return response{}, err
	}
	if userID != "" {
		req.Header.Set("X-User-ID", userID)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := api.client.Do(req)
	if err != nil {
		return response{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return response{status: res.StatusCode, header: res.Header, body: data}, err
}

func (api *apiClient) expect(t *testing.T, method, path, userID, body string, status int) response {
	t.Helper()
	res, err := api.request(method, path, userID, body)
	if err != nil {
		t.Fatal(err)
	}
	if res.status != status {
		t.Fatalf("%s %s: expected %d, got %d (%s)", method, path, status, res.status, res.body)
	}
	return res
}

func decode[T any](t *testing.T, res response) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(res.body, &value); err != nil {
		t.Fatalf("invalid JSON response %q: %v", res.body, err)
	}
	return value
}

func testUser() string {
	return "api-test-" + rand.Text()
}

func waitFor(t *testing.T, description string, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", description)
}

func (api *apiClient) createAccount(t *testing.T, userID string) {
	t.Helper()
	api.expect(t, "POST", "/accounts", userID, "", 201)
}

func (api *apiClient) topUp(t *testing.T, userID string, amount int64) {
	t.Helper()
	api.expect(t, "POST", "/accounts/top-up", userID, fmt.Sprintf(`{"amount":%d}`, amount), 204)
}

func (api *apiClient) checkBalance(t *testing.T, userID string, expected int64) {
	t.Helper()
	res := api.expect(t, "GET", "/accounts/balance", userID, "", 200)
	balance := decode[struct{ Balance int64 }](t, res)
	if balance.Balance != expected {
		t.Fatalf("balance: expected %d, got %d", expected, balance.Balance)
	}
}

func (api *apiClient) createOrder(t *testing.T, userID string, amount int64) order {
	t.Helper()
	res := api.expect(t, "POST", "/orders", userID, fmt.Sprintf(`{"amount":%d,"description":"test order"}`, amount), 201)
	created := decode[order](t, res)
	if created.ID == "" || created.UserID != userID || created.Amount != amount ||
		created.Description != "test order" || created.Status != "NEW" ||
		res.header.Get("Location") != "/orders/"+created.ID+"/status" {
		t.Fatalf("unexpected created order: %+v", created)
	}
	return created
}

func (api *apiClient) waitStatus(t *testing.T, userID, orderID string) string {
	t.Helper()
	var status string
	waitFor(t, "payment result for "+orderID, func() bool {
		res := api.expect(t, "GET", "/orders/"+orderID+"/status", userID, "", 200)
		status = decode[struct{ Status string }](t, res).Status
		return status == "FINISHED" || status == "CANCELLED"
	})
	return status
}

func TestSwagger(t *testing.T) {
	api := newAPI(t)
	t.Run("redirect without trailing slash", func(t *testing.T) {
		client := &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		res, err := client.Get(api.url + "/swagger")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != "/swagger/" {
			t.Fatalf("invalid redirect: %d %q", res.StatusCode, res.Header.Get("Location"))
		}
	})
	for path, expected := range map[string]string{
		"/swagger/":                       "Swagger UI",
		"/swagger/openapi.yaml":           "openapi: 3.0.3",
		"/swagger/swagger-initializer.js": "openapi.yaml",
		"/swagger/swagger-ui-bundle.js":   "SwaggerUIBundle",
	} {
		t.Run(path, func(t *testing.T) {
			res := api.expect(t, "GET", path, "", "", 200)
			if !strings.Contains(string(res.body), expected) {
				t.Fatalf("missing %q in %s", expected, path)
			}
		})
	}
}

func TestAPI(t *testing.T) {
	api := newAPI(t)

	t.Run("missing user ID on every endpoint", func(t *testing.T) {
		for _, tc := range []struct{ method, path string }{
			{"POST", "/accounts"},
			{"POST", "/accounts/top-up"},
			{"GET", "/accounts/balance"},
			{"POST", "/orders"},
			{"GET", "/orders"},
			{"GET", "/orders/unknown/status"},
		} {
			t.Run(tc.method+" "+tc.path, func(t *testing.T) {
				res := api.expect(t, tc.method, tc.path, "", "", 400)
				if strings.TrimSpace(string(res.body)) != "User ID is required" {
					t.Fatal(string(res.body))
				}
			})
		}
		api.expect(t, "GET", "/orders", "   ", "", 400)
		api.expect(t, "DELETE", "/orders", testUser(), "", 405)
	})

	t.Run("account lifecycle and validation", func(t *testing.T) {
		userID := testUser()
		api.expect(t, "GET", "/accounts/balance", userID, "", 404)
		api.expect(t, "POST", "/accounts/top-up", userID, `{"amount":1}`, 404)
		api.createAccount(t, userID)
		api.expect(t, "POST", "/accounts", userID, "", 409)
		api.checkBalance(t, userID, 0)
		api.topUp(t, userID, 100)
		api.topUp(t, userID, 0)
		api.checkBalance(t, userID, 100)

		for _, body := range []string{
			"", "{}", `{"amount":null}`, `{"amount":-1}`, `{"amount":1.5}`,
			`{"amount":"1"}`, `{"amount":9223372036854775808}`, `{"amount":1}{}`, "{",
		} {
			t.Run("invalid top-up "+body, func(t *testing.T) {
				api.expect(t, "POST", "/accounts/top-up", userID, body, 400)
			})
		}
		api.checkBalance(t, userID, 100)
	})

	t.Run("balance overflow and maximum payment", func(t *testing.T) {
		userID := testUser()
		const maxAmount = int64(9223372036854775807)
		api.createAccount(t, userID)
		api.topUp(t, userID, maxAmount)
		res := api.expect(t, "POST", "/accounts/top-up", userID, `{"amount":1}`, 400)
		if strings.TrimSpace(string(res.body)) != "Balance overflow" {
			t.Fatal(string(res.body))
		}
		api.checkBalance(t, userID, maxAmount)
		created := api.createOrder(t, userID, maxAmount)
		if status := api.waitStatus(t, userID, created.ID); status != "FINISHED" {
			t.Fatal(status)
		}
		api.checkBalance(t, userID, 0)
	})

	t.Run("orders validation and isolation", func(t *testing.T) {
		userID := testUser()
		for _, body := range []string{
			"", "{}", `{"amount":null}`, `{"amount":-1}`, `{"amount":1.5}`,
			`{"amount":"1"}`, `{"amount":9223372036854775808}`, `{"amount":1}{}`, "{",
			`{"amount":1,"description":12}`,
		} {
			t.Run("invalid order "+body, func(t *testing.T) {
				api.expect(t, "POST", "/orders", userID, body, 400)
			})
		}
		empty := api.expect(t, "GET", "/orders", userID, "", 200)
		if strings.TrimSpace(string(empty.body)) != "[]" {
			t.Fatalf("invalid orders were persisted: %s", empty.body)
		}
		api.expect(t, "GET", "/orders/unknown/status", userID, "", 404)
		api.createAccount(t, userID)
		created := api.createOrder(t, userID, 0)
		other := testUser()
		api.expect(t, "GET", "/orders/"+created.ID+"/status", other, "", 404)
		empty = api.expect(t, "GET", "/orders", other, "", 200)
		if len(decode[[]order](t, empty)) != 0 {
			t.Fatal("orders leaked to another user")
		}
		if status := api.waitStatus(t, userID, created.ID); status != "FINISHED" {
			t.Fatal(status)
		}
		api.checkBalance(t, userID, 0)
	})

	t.Run("successful and rejected payments", func(t *testing.T) {
		userID := testUser()
		api.createAccount(t, userID)
		api.topUp(t, userID, 100)
		paid := api.createOrder(t, userID, 40)
		if status := api.waitStatus(t, userID, paid.ID); status != "FINISHED" {
			t.Fatal(status)
		}
		api.checkBalance(t, userID, 60)
		rejected := api.createOrder(t, userID, 61)
		if status := api.waitStatus(t, userID, rejected.ID); status != "CANCELLED" {
			t.Fatal(status)
		}
		api.checkBalance(t, userID, 60)

		orders := decode[[]order](t, api.expect(t, "GET", "/orders", userID, "", 200))
		statuses := make(map[string]string)
		for _, item := range orders {
			statuses[item.ID] = item.Status
		}
		if len(orders) != 2 || statuses[paid.ID] != "FINISHED" || statuses[rejected.ID] != "CANCELLED" {
			t.Fatalf("unexpected orders: %+v", orders)
		}

		missing := testUser()
		created := api.createOrder(t, missing, 1)
		if status := api.waitStatus(t, missing, created.ID); status != "CANCELLED" {
			t.Fatal(status)
		}
		api.expect(t, "GET", "/accounts/balance", missing, "", 404)
	})

	t.Run("concurrent top-ups and payments", func(t *testing.T) {
		userID := testUser()
		api.createAccount(t, userID)
		const count = 10
		type result struct {
			res response
			err error
		}
		requests := make(chan result, count)
		for range count {
			go func() {
				res, err := api.request("POST", "/accounts/top-up", userID, `{"amount":10}`)
				requests <- result{res, err}
			}()
		}
		for range count {
			item := <-requests
			if item.err != nil || item.res.status != 204 {
				t.Fatalf("concurrent top-up failed: %+v", item)
			}
		}
		api.checkBalance(t, userID, 100)

		for range count {
			go func() {
				res, err := api.request("POST", "/orders", userID, `{"amount":30}`)
				requests <- result{res, err}
			}()
		}
		ids := make(map[string]bool)
		for range count {
			item := <-requests
			if item.err != nil || item.res.status != 201 {
				t.Fatalf("concurrent order failed: %+v", item)
			}
			ids[decode[order](t, item.res).ID] = true
		}
		if len(ids) != count {
			t.Fatal("concurrent requests did not create distinct orders")
		}
		paid := 0
		for id := range ids {
			if api.waitStatus(t, userID, id) == "FINISHED" {
				paid++
			}
		}
		if paid != 3 {
			t.Fatalf("expected three payments, got %d", paid)
		}
		api.checkBalance(t, userID, 10)
	})

	t.Run("mixed top-ups and payment deductions", func(t *testing.T) {
		userID := testUser()
		api.createAccount(t, userID)
		api.topUp(t, userID, 100)
		credits := make(chan error, 1)
		go func() {
			for range 20 {
				res, err := api.request("POST", "/accounts/top-up", userID, `{"amount":1}`)
				if err != nil {
					credits <- err
					return
				}
				if res.status != http.StatusNoContent {
					credits <- fmt.Errorf("top-up failed: %d %s", res.status, res.body)
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
			credits <- nil
		}()

		var ids []string
		for range 5 {
			ids = append(ids, api.createOrder(t, userID, 20).ID)
		}
		for _, id := range ids {
			if status := api.waitStatus(t, userID, id); status != "FINISHED" {
				t.Fatal(status)
			}
		}
		if err := <-credits; err != nil {
			t.Fatal(err)
		}
		api.checkBalance(t, userID, 20)
	})
}

func TestMessageRedelivery(t *testing.T) {
	api := newAPI(t)
	natsURL := os.Getenv("NATS_URL")
	paymentsURL := os.Getenv("PAYMENTS_DATABASE_URL")
	ordersURL := os.Getenv("ORDERS_DATABASE_URL")
	if natsURL == "" || paymentsURL == "" || ordersURL == "" {
		t.Skip("run inside Docker Compose to check broker and transactional storage")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	nc, err := nats.Connect(natsURL)
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	payments, err := pgxpool.New(ctx, paymentsURL)
	if err != nil {
		t.Fatal(err)
	}
	defer payments.Close()
	orders, err := pgxpool.New(ctx, ordersURL)
	if err != nil {
		t.Fatal(err)
	}
	defer orders.Close()

	userID := testUser()
	api.createAccount(t, userID)
	api.topUp(t, userID, 100)
	created := api.createOrder(t, userID, 40)
	if status := api.waitStatus(t, userID, created.ID); status != "FINISHED" {
		t.Fatal(status)
	}
	api.checkBalance(t, userID, 60)

	var commandPayload, resultPayload []byte
	waitFor(t, "outbox publication in both services", func() bool {
		err := orders.QueryRow(ctx, "SELECT payload FROM outbox WHERE aggregate_id = $1 AND published_at IS NOT NULL", created.ID).Scan(&commandPayload)
		if err != nil {
			return false
		}
		return payments.QueryRow(ctx, "SELECT payload FROM outbox WHERE aggregate_id = $1 AND published_at IS NOT NULL", created.ID).Scan(&resultPayload) == nil
	})

	replay := func(topic, durable string, payload []byte) {
		t.Helper()
		consumer, err := js.Consumer(ctx, "PAYMENTS", durable)
		if err != nil {
			t.Fatal(err)
		}
		// Новый NATS message ID обходит дедупликацию брокера и проверяет обработчик.
		ack, err := js.Publish(ctx, topic, payload, jetstream.WithMsgID("test-replay:"+rand.Text()))
		if err != nil {
			t.Fatal(err)
		}
		if ack.Duplicate {
			t.Fatal("broker discarded test message")
		}
		waitFor(t, "acknowledgement of "+topic, func() bool {
			info, err := consumer.Info(ctx)
			return err == nil && info.AckFloor.Stream >= ack.Sequence
		})
	}

	replay("payments.requested", "payments-requests", commandPayload)
	var command paymentPorts.PaymentCommand
	if err := json.Unmarshal(commandPayload, &command); err != nil {
		t.Fatal(err)
	}
	command.MessageID = "test-duplicate:" + rand.Text()
	duplicate, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	replay("payments.requested", "payments-requests", duplicate)
	replay("payments.completed", "orders-payment-results", resultPayload)

	var inboxCount, outboxCount int
	if err := payments.QueryRow(ctx, "SELECT COUNT(*) FROM inbox WHERE aggregate_id = $1 AND handled_at IS NOT NULL", created.ID).Scan(&inboxCount); err != nil {
		t.Fatal(err)
	}
	if err := payments.QueryRow(ctx, "SELECT COUNT(*) FROM outbox WHERE aggregate_id = $1", created.ID).Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	var allInboxCount int
	if err := payments.QueryRow(ctx, "SELECT COUNT(*) FROM inbox WHERE aggregate_id = $1", created.ID).Scan(&allInboxCount); err != nil {
		t.Fatal(err)
	}
	if inboxCount != 1 || allInboxCount != 1 || outboxCount != 1 {
		t.Fatalf("duplicate payment persisted: inbox total=%d handled=%d outbox=%d", allInboxCount, inboxCount, outboxCount)
	}
	api.checkBalance(t, userID, 60)
	if status := api.waitStatus(t, userID, created.ID); status != "FINISHED" {
		t.Fatal(status)
	}
}
