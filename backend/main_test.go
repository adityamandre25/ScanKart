package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"scankart/config"
	"scankart/database"
	"scankart/handlers"
	"scankart/middleware"
	"scankart/models"
	"scankart/routes"
)

func setupTestServer(t *testing.T) *echo.Echo {
	t.Helper()

	ctx := context.Background()
	db, err := database.Open(ctx, ":memory:", schemaSQL)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	cfg := config.Config{
		Port:          "8080",
		DatabasePath:  ":memory:",
		SessionSecret: "test-secret-key",
		FrontendURL:   "http://localhost:5173",
		CookieSecure:  false,
	}

	sessions := middleware.NewSessionManager(cfg.SessionSecret, cfg.CookieSecure)
	authHandler := handlers.NewAuthHandler(db, sessions)
	productHandler := handlers.NewProductHandler(db)
	cartHandler := handlers.NewCartHandler(db)

	e := echo.New()
	routes.Register(e, cfg, sessions, authHandler, productHandler, cartHandler)
	return e
}

func doJSONRequest(e *echo.Echo, method, path string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	e := setupTestServer(t)

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/me"},
		{http.MethodGet, "/api/products/SKU-1001"},
		{http.MethodGet, "/api/cart"},
		{http.MethodGet, "/api/cart/total"},
	}

	for _, ep := range endpoints {
		rec := doJSONRequest(e, ep.method, ep.path, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: expected 401, got %d", ep.method, ep.path, rec.Code)
		}
	}
}

func TestAuthAndShoppingFlow(t *testing.T) {
	e := setupTestServer(t)

	rec := doJSONRequest(e, http.MethodPost, "/auth/signup", models.AuthRequest{
		Username: "alice",
		Password: "password123",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie on signup")
	}

	dupRec := doJSONRequest(e, http.MethodPost, "/auth/signup", models.AuthRequest{
		Username: "alice",
		Password: "password123",
	})
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("duplicate signup expected 409, got %d", dupRec.Code)
	}

	badLogin := doJSONRequest(e, http.MethodPost, "/auth/login", models.AuthRequest{
		Username: "alice",
		Password: "wrongpassword",
	})
	if badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("bad login expected 401, got %d", badLogin.Code)
	}

	loginRec := doJSONRequest(e, http.MethodPost, "/auth/login", models.AuthRequest{
		Username: "alice",
		Password: "password123",
	})
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login expected 200, got %d", loginRec.Code)
	}
	aliceCookies := loginRec.Result().Cookies()

	prodRec := doJSONRequest(e, http.MethodGet, "/api/products/SKU-1001", nil, aliceCookies...)
	if prodRec.Code != http.StatusOK {
		t.Fatalf("product lookup expected 200, got %d", prodRec.Code)
	}
	var prod models.Product
	if err := json.Unmarshal(prodRec.Body.Bytes(), &prod); err != nil {
		t.Fatalf("decode product: %v", err)
	}
	if prod.SKU != "SKU-1001" || prod.Price != 3.49 {
		t.Fatalf("unexpected product: %+v", prod)
	}

	notFoundRec := doJSONRequest(e, http.MethodGet, "/api/products/NO-SUCH-SKU", nil, aliceCookies...)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("unknown sku expected 404, got %d", notFoundRec.Code)
	}

	add1 := doJSONRequest(e, http.MethodPost, "/api/cart/add", models.AddToCartRequest{
		SKU:      "SKU-1001",
		Quantity: 2,
	}, aliceCookies...)
	if add1.Code != http.StatusOK {
		t.Fatalf("add1 expected 200, got %d: %s", add1.Code, add1.Body.String())
	}

	add2 := doJSONRequest(e, http.MethodPost, "/api/cart/add", models.AddToCartRequest{
		SKU:      "SKU-1001",
		Quantity: 1,
	}, aliceCookies...)
	if add2.Code != http.StatusOK {
		t.Fatalf("add2 expected 200, got %d", add2.Code)
	}
	var cart models.CartResponse
	if err := json.Unmarshal(add2.Body.Bytes(), &cart); err != nil {
		t.Fatalf("decode cart: %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 3 || cart.FinalAmount != 10.47 {
		t.Fatalf("unexpected merged cart: %+v", cart)
	}

	oosRec := doJSONRequest(e, http.MethodPost, "/api/cart/add", models.AddToCartRequest{
		SKU:      "SKU-1005",
		Quantity: 1,
	}, aliceCookies...)
	if oosRec.Code != http.StatusBadRequest {
		t.Fatalf("out of stock expected 400, got %d", oosRec.Code)
	}

	overRec := doJSONRequest(e, http.MethodPost, "/api/cart/add", models.AddToCartRequest{
		SKU:      "SKU-1002",
		Quantity: 99,
	}, aliceCookies...)
	if overRec.Code != http.StatusBadRequest {
		t.Fatalf("over stock expected 400, got %d", overRec.Code)
	}

	patchRec := doJSONRequest(e, http.MethodPatch, "/api/cart/SKU-1001", models.UpdateCartRequest{
		Quantity: 2,
	}, aliceCookies...)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch expected 200, got %d", patchRec.Code)
	}

	totalRec := doJSONRequest(e, http.MethodGet, "/api/cart/total", nil, aliceCookies...)
	if totalRec.Code != http.StatusOK {
		t.Fatalf("total expected 200, got %d", totalRec.Code)
	}
	var bill models.CartResponse
	if err := json.Unmarshal(totalRec.Body.Bytes(), &bill); err != nil {
		t.Fatalf("decode bill: %v", err)
	}
	if bill.FinalAmount != 6.98 {
		t.Fatalf("expected FinalAmount 6.98, got %v", bill.FinalAmount)
	}

	bobSignup := doJSONRequest(e, http.MethodPost, "/auth/signup", models.AuthRequest{
		Username: "bob",
		Password: "password123",
	})
	bobCookies := bobSignup.Result().Cookies()
	bobCartRec := doJSONRequest(e, http.MethodGet, "/api/cart", nil, bobCookies...)
	var bobCart models.CartResponse
	_ = json.Unmarshal(bobCartRec.Body.Bytes(), &bobCart)
	if len(bobCart.Items) != 0 || bobCart.FinalAmount != 0 {
		t.Fatalf("expected bob cart empty, got %+v", bobCart)
	}

	delRec := doJSONRequest(e, http.MethodDelete, "/api/cart/SKU-1001", nil, aliceCookies...)
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete expected 200, got %d", delRec.Code)
	}
	var emptyCart models.CartResponse
	_ = json.Unmarshal(delRec.Body.Bytes(), &emptyCart)
	if len(emptyCart.Items) != 0 || emptyCart.FinalAmount != 0 {
		t.Fatalf("expected empty cart after delete, got %+v", emptyCart)
	}

	logoutRec := doJSONRequest(e, http.MethodPost, "/auth/logout", nil, aliceCookies...)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("logout expected 200, got %d", logoutRec.Code)
	}
}
