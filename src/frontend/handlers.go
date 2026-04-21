// Copyright 2018 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/frontend/genproto"
	"github.com/GoogleCloudPlatform/microservices-demo/src/frontend/money"
)

type platformDetails struct {
	css      string
	provider string
}

var (
	templates = template.Must(template.New("").
			Funcs(template.FuncMap{
			"renderMoney": renderMoney,
		}).ParseGlob("templates/*.html"))
	plat platformDetails
)

func (fe *frontendServer) homeHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	log.WithField("currency", currentCurrency(r)).Info("home")
	currencies, err := fe.getCurrencies(r.Context())
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}
	products, err := fe.getProducts(r.Context())
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve products"), http.StatusInternalServerError)
		return
	}
	cart, err := fe.getCart(r.Context(), cartID(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
		return
	}

	type productView struct {
		Item  *pb.Product
		Price *pb.Money
	}
	ps := make([]productView, len(products))
	for i, p := range products {
		price, err := fe.convertCurrency(r.Context(), p.GetPriceUsd(), currentCurrency(r))
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrapf(err, "failed to do currency conversion for product %s", p.GetId()), http.StatusInternalServerError)
			return
		}
		ps[i] = productView{p, price}
	}

	//get env and render correct platform banner.
	var env = os.Getenv("ENV_PLATFORM")
	plat = platformDetails{}
	plat.setPlatformDetails(strings.ToLower(env))

	if err := templates.ExecuteTemplate(w, "home", map[string]interface{}{
		"session_id":    sessionID(r),
		"request_id":    r.Context().Value(ctxKeyRequestID{}),
		"user_id":       userID(r),
		"username":      username(r),
		"user_currency": currentCurrency(r),
		"show_currency": true,
		"currencies":    currencies,
		"products":      ps,
		"cart_size":     cartSize(cart),
		"banner_color":  os.Getenv("BANNER_COLOR"),
		"ad":            fe.chooseAd(r.Context(), []string{}, log),
		"platform_css":  plat.css,
		"platform_name": plat.provider,
	}); err != nil {
		log.Error(err)
	}
}

func (fe *frontendServer) searchHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	log.WithField("query", query).WithField("currency", currentCurrency(r)).Info("search")

	products, err := fe.searchProducts(r.Context(), query)
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not search products"), http.StatusInternalServerError)
		return
	}
	currencies, err := fe.getCurrencies(r.Context())
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}
	cart, err := fe.getCart(r.Context(), cartID(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
		return
	}

	type productView struct {
		Item  *pb.Product
		Price *pb.Money
	}
	ps := make([]productView, len(products))
	for i, p := range products {
		price, err := fe.convertCurrency(r.Context(), p.GetPriceUsd(), currentCurrency(r))
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrapf(err, "failed to do currency conversion for product %s", p.GetId()), http.StatusInternalServerError)
			return
		}
		ps[i] = productView{p, price}
	}

	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "search", map[string]interface{}{
		"session_id":    sessionID(r),
		"request_id":    r.Context().Value(ctxKeyRequestID{}),
		"user_id":       userID(r),
		"username":      username(r),
		"user_currency": currentCurrency(r),
		"show_currency": true,
		"currencies":    currencies,
		"products":      ps,
		"query":         query,
		"result_count":  len(products),
		"cart_size":     cartSize(cart),
		"ad":            fe.chooseAd(r.Context(), []string{}, log),
		"platform_css":  plat.css,
		"platform_name": plat.provider,
	}); err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to render search page"), http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}

func (plat *platformDetails) setPlatformDetails(env string) {
	if env == "aws" {
		plat.provider = "AWS"
		plat.css = "aws-platform"
	} else if env == "onprem" {
		plat.provider = "On-Premises"
		plat.css = "onprem-platform"
	} else if env == "azure" {
		plat.provider = "Azure"
		plat.css = "azure-platform"
	} else {
		plat.provider = "Google Cloud"
		plat.css = "gcp-platform"
	}
}

func (fe *frontendServer) productHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	id := mux.Vars(r)["id"]
	if id == "" {
		renderHTTPError(log, r, w, errors.New("product id not specified"), http.StatusBadRequest)
		return
	}
	log.WithField("id", id).WithField("currency", currentCurrency(r)).
		Debug("serving product page")

	p, err := fe.getProduct(r.Context(), id)
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve product"), http.StatusInternalServerError)
		return
	}
	currencies, err := fe.getCurrencies(r.Context())
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}

	cart, err := fe.getCart(r.Context(), cartID(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
		return
	}

	price, err := fe.convertCurrency(r.Context(), p.GetPriceUsd(), currentCurrency(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to convert currency"), http.StatusInternalServerError)
		return
	}

	recommendations, err := fe.getRecommendations(r.Context(), cartID(r), []string{id})
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to get product recommendations"), http.StatusInternalServerError)
		return
	}

	product := struct {
		Item  *pb.Product
		Price *pb.Money
	}{p, price}

	if err := templates.ExecuteTemplate(w, "product", map[string]interface{}{
		"session_id":      sessionID(r),
		"request_id":      r.Context().Value(ctxKeyRequestID{}),
		"user_id":         userID(r),
		"username":        username(r),
		"ad":              fe.chooseAd(r.Context(), p.Categories, log),
		"user_currency":   currentCurrency(r),
		"show_currency":   true,
		"currencies":      currencies,
		"product":         product,
		"recommendations": recommendations,
		"cart_size":       cartSize(cart),
		"platform_css":    plat.css,
		"platform_name":   plat.provider,
	}); err != nil {
		log.Println(err)
	}
}

func (fe *frontendServer) addToCartHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	quantity, _ := strconv.ParseUint(r.FormValue("quantity"), 10, 32)
	productID := r.FormValue("product_id")
	if productID == "" || quantity == 0 {
		renderHTTPError(log, r, w, errors.New("invalid form input"), http.StatusBadRequest)
		return
	}
	log.WithField("product", productID).WithField("quantity", quantity).Debug("adding to cart")

	p, err := fe.getProduct(r.Context(), productID)
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve product"), http.StatusInternalServerError)
		return
	}

	if err := fe.insertCart(r.Context(), cartID(r), p.GetId(), int32(quantity)); err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to add to cart"), http.StatusInternalServerError)
		return
	}
	w.Header().Set("location", "/cart")
	w.WriteHeader(http.StatusFound)
}

func (fe *frontendServer) emptyCartHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	log.Debug("emptying cart")

	if err := fe.emptyCart(r.Context(), cartID(r)); err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to empty cart"), http.StatusInternalServerError)
		return
	}
	w.Header().Set("location", "/")
	w.WriteHeader(http.StatusFound)
}

// cartUpdateHandler handles POST /cart/update (application/x-www-form-urlencoded).
// Form fields: product_id (required), op one of inc | dec | remove | set.
// For op=set, quantity is the target line quantity (0 removes the line).
func (fe *frontendServer) cartUpdateHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	if err := r.ParseForm(); err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "invalid form"), http.StatusBadRequest)
		return
	}
	productID := r.FormValue("product_id")
	op := r.FormValue("op")
	if productID == "" || op == "" {
		renderHTTPError(log, r, w, errors.New("invalid form input"), http.StatusBadRequest)
		return
	}
	uid := cartID(r)
	var cartErr error

	switch op {
	case "inc":
		p, err := fe.getProduct(r.Context(), productID)
		if err != nil {
			if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
				renderHTTPError(log, r, w, errors.New("unknown product"), http.StatusBadRequest)
				return
			}
			renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve product"), http.StatusInternalServerError)
			return
		}
		cartErr = fe.insertCart(r.Context(), uid, p.GetId(), 1)
	case "dec":
		items, err := fe.getCart(r.Context(), uid)
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
			return
		}
		var cur int32
		found := false
		for _, it := range items {
			if it.GetProductId() == productID {
				cur = it.GetQuantity()
				found = true
				break
			}
		}
		if !found {
			w.Header().Set("location", "/cart")
			w.WriteHeader(http.StatusSeeOther)
			return
		}
		if cur <= 1 {
			cartErr = fe.updateCartLineQuantity(r.Context(), uid, productID, 0)
		} else {
			cartErr = fe.updateCartLineQuantity(r.Context(), uid, productID, cur-1)
		}
	case "remove":
		cartErr = fe.updateCartLineQuantity(r.Context(), uid, productID, 0)
	case "set":
		qty64, err := strconv.ParseInt(r.FormValue("quantity"), 10, 32)
		if err != nil || qty64 < 0 {
			renderHTTPError(log, r, w, errors.New("invalid quantity"), http.StatusBadRequest)
			return
		}
		cartErr = fe.updateCartLineQuantity(r.Context(), uid, productID, int32(qty64))
	default:
		renderHTTPError(log, r, w, errors.New("invalid op"), http.StatusBadRequest)
		return
	}

	if cartErr != nil {
		if st, ok := status.FromError(cartErr); ok && st.Code() == codes.InvalidArgument {
			renderHTTPError(log, r, w, errors.New(st.Message()), http.StatusBadRequest)
			return
		}
		renderHTTPError(log, r, w, errors.Wrap(cartErr, "cart update failed"), http.StatusInternalServerError)
		return
	}
	w.Header().Set("location", "/cart")
	w.WriteHeader(http.StatusSeeOther)
}

func (fe *frontendServer) viewCartHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	log.Debug("view user cart")
	currencies, err := fe.getCurrencies(r.Context())
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}
	cart, err := fe.getCart(r.Context(), cartID(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
		return
	}

	recommendations, err := fe.getRecommendations(r.Context(), cartID(r), cartIDs(cart))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to get product recommendations"), http.StatusInternalServerError)
		return
	}

	shippingCost, err := fe.getShippingQuote(r.Context(), cart, currentCurrency(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to get shipping quote"), http.StatusInternalServerError)
		return
	}

	type cartItemView struct {
		Item     *pb.Product
		Quantity int32
		Price    *pb.Money
	}
	items := make([]cartItemView, len(cart))
	totalPrice := pb.Money{CurrencyCode: currentCurrency(r)}
	for i, item := range cart {
		p, err := fe.getProduct(r.Context(), item.GetProductId())
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrapf(err, "could not retrieve product #%s", item.GetProductId()), http.StatusInternalServerError)
			return
		}
		price, err := fe.convertCurrency(r.Context(), p.GetPriceUsd(), currentCurrency(r))
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrapf(err, "could not convert currency for product #%s", item.GetProductId()), http.StatusInternalServerError)
			return
		}

		multPrice := money.MultiplySlow(*price, uint32(item.GetQuantity()))
		items[i] = cartItemView{
			Item:     p,
			Quantity: item.GetQuantity(),
			Price:    &multPrice}
		totalPrice = money.Must(money.Sum(totalPrice, multPrice))
	}
	totalPrice = money.Must(money.Sum(totalPrice, *shippingCost))

	year := time.Now().Year()
	if err := templates.ExecuteTemplate(w, "cart", map[string]interface{}{
		"session_id":       sessionID(r),
		"request_id":       r.Context().Value(ctxKeyRequestID{}),
		"user_id":          userID(r),
		"username":         username(r),
		"user_currency":    currentCurrency(r),
		"currencies":       currencies,
		"recommendations":  recommendations,
		"cart_size":        cartSize(cart),
		"shipping_cost":    shippingCost,
		"show_currency":    true,
		"total_cost":       totalPrice,
		"items":            items,
		"expiration_years": []int{year, year + 1, year + 2, year + 3, year + 4},
		"platform_css":     plat.css,
		"platform_name":    plat.provider,
	}); err != nil {
		log.Println(err)
	}
}

func (fe *frontendServer) placeOrderHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	log.Debug("placing order")

	var (
		email         = r.FormValue("email")
		streetAddress = r.FormValue("street_address")
		zipCode, _    = strconv.ParseInt(r.FormValue("zip_code"), 10, 32)
		city          = r.FormValue("city")
		state         = r.FormValue("state")
		country       = r.FormValue("country")
		ccNumber      = r.FormValue("credit_card_number")
		ccMonth, _    = strconv.ParseInt(r.FormValue("credit_card_expiration_month"), 10, 32)
		ccYear, _     = strconv.ParseInt(r.FormValue("credit_card_expiration_year"), 10, 32)
		ccCVV, _      = strconv.ParseInt(r.FormValue("credit_card_cvv"), 10, 32)
	)

	order, err := pb.NewCheckoutServiceClient(fe.checkoutSvcConn).
		PlaceOrder(r.Context(), &pb.PlaceOrderRequest{
			Email: email,
			CreditCard: &pb.CreditCardInfo{
				CreditCardNumber:          ccNumber,
				CreditCardExpirationMonth: int32(ccMonth),
				CreditCardExpirationYear:  int32(ccYear),
				CreditCardCvv:             int32(ccCVV)},
			UserId:       cartID(r),
			UserCurrency: currentCurrency(r),
			Address: &pb.Address{
				StreetAddress: streetAddress,
				City:          city,
				State:         state,
				ZipCode:       int32(zipCode),
				Country:       country},
		})
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to complete the order"), http.StatusInternalServerError)
		return
	}
	log.WithField("order", order.GetOrder().GetOrderId()).Info("order placed")

	order.GetOrder().GetItems()
	recommendations, _ := fe.getRecommendations(r.Context(), cartID(r), nil)

	totalPaid := *order.GetOrder().GetShippingCost()
	for _, v := range order.GetOrder().GetItems() {
		totalPaid = money.Must(money.Sum(totalPaid, *v.GetCost()))
	}

	currencies, err := fe.getCurrencies(r.Context())
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}

	if err := templates.ExecuteTemplate(w, "order", map[string]interface{}{
		"session_id":      sessionID(r),
		"request_id":      r.Context().Value(ctxKeyRequestID{}),
		"user_id":         userID(r),
		"username":        username(r),
		"user_currency":   currentCurrency(r),
		"show_currency":   false,
		"currencies":      currencies,
		"order":           order.GetOrder(),
		"total_paid":      &totalPaid,
		"recommendations": recommendations,
		"platform_css":    plat.css,
		"platform_name":   plat.provider,
	}); err != nil {
		log.Println(err)
	}
}

type orderHistoryRow struct {
	OrderID         string
	PlacedDate      string
	StatusLabel     string
	StatusBadgeMod  string // e.g. delivered → CSS .ob-status-badge--delivered
	ItemCount       int
	TotalDisplay    *pb.Money
	OrderDetailPath string
}

// orderStatusBadge returns label + orders.css modifier suffix (Figma badge colors).
func orderStatusBadge(s pb.OrderStatus) (label, modifier string) {
	switch s {
	case pb.OrderStatus_ORDER_STATUS_DELIVERED:
		return "Delivered", "delivered"
	case pb.OrderStatus_ORDER_STATUS_SHIPPED:
		return "Shipped", "shipped"
	case pb.OrderStatus_ORDER_STATUS_OUT_FOR_DELIVERY:
		return "Out for delivery", "out_for_delivery"
	case pb.OrderStatus_ORDER_STATUS_PROCESSING:
		return "Processing", "processing"
	case pb.OrderStatus_ORDER_STATUS_CONFIRMED:
		return "Confirmed", "confirmed"
	case pb.OrderStatus_ORDER_STATUS_CANCELLED:
		return "Cancelled", "cancelled"
	case pb.OrderStatus_ORDER_STATUS_RETURNED:
		return "Returned", "returned"
	default:
		return "Unknown", "unknown"
	}
}

type orderTimelineStep struct {
	Label string
	State string // done, current, upcoming
}

type orderDetailLine struct {
	ProductID   string
	Name        string
	Picture     string
	Unavailable bool
	Quantity    int32
	UnitDisplay *pb.Money
	LineTotal   *pb.Money
}

func orderStatusRank(s pb.OrderStatus) int {
	switch s {
	case pb.OrderStatus_ORDER_STATUS_CONFIRMED:
		return 1
	case pb.OrderStatus_ORDER_STATUS_PROCESSING:
		return 2
	case pb.OrderStatus_ORDER_STATUS_SHIPPED:
		return 3
	case pb.OrderStatus_ORDER_STATUS_OUT_FOR_DELIVERY:
		return 4
	case pb.OrderStatus_ORDER_STATUS_DELIVERED:
		return 5
	case pb.OrderStatus_ORDER_STATUS_RETURNED:
		return 6
	default:
		return 0
	}
}

func buildOrderTimeline(ord *pb.Order) (steps []orderTimelineStep, cancelled, returned bool) {
	canon := []struct {
		label string
		st    pb.OrderStatus
	}{
		{"Confirmed", pb.OrderStatus_ORDER_STATUS_CONFIRMED},
		{"Processing", pb.OrderStatus_ORDER_STATUS_PROCESSING},
		{"Shipped", pb.OrderStatus_ORDER_STATUS_SHIPPED},
		{"Out for delivery", pb.OrderStatus_ORDER_STATUS_OUT_FOR_DELIVERY},
		{"Delivered", pb.OrderStatus_ORDER_STATUS_DELIVERED},
	}
	cur := ord.GetStatus()
	if cur == pb.OrderStatus_ORDER_STATUS_RETURNED {
		returned = true
		for _, c := range canon {
			steps = append(steps, orderTimelineStep{Label: c.label, State: "done"})
		}
		return steps, false, returned
	}
	if cur == pb.OrderStatus_ORDER_STATUS_CANCELLED {
		cancelled = true
		maxR := 0
		for _, ch := range ord.GetStatusHistory() {
			ss := ch.GetStatus()
			if ss == pb.OrderStatus_ORDER_STATUS_CANCELLED || ss == pb.OrderStatus_ORDER_STATUS_RETURNED {
				continue
			}
			if r := orderStatusRank(ss); r > 0 && r <= 5 && r > maxR {
				maxR = r
			}
		}
		if maxR == 0 {
			maxR = 1
		}
		for _, c := range canon {
			r := orderStatusRank(c.st)
			step := orderTimelineStep{Label: c.label}
			if r <= maxR {
				step.State = "done"
			} else {
				step.State = "upcoming"
			}
			steps = append(steps, step)
		}
		return steps, cancelled, false
	}

	cr := orderStatusRank(cur)
	if cr > 5 {
		cr = 5
	}
	for _, c := range canon {
		r := orderStatusRank(c.st)
		step := orderTimelineStep{Label: c.label}
		if cr == 0 {
			step.State = "upcoming"
		} else if r < cr {
			step.State = "done"
		} else if r == cr {
			step.State = "current"
		} else {
			step.State = "upcoming"
		}
		steps = append(steps, step)
	}
	return steps, false, false
}

func formatShippingAddress(a *pb.Address) string {
	if a == nil {
		return ""
	}
	var b strings.Builder
	if s := strings.TrimSpace(a.GetStreetAddress()); s != "" {
		b.WriteString(s)
	}
	if s := strings.TrimSpace(a.GetCity()); s != "" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	if s := strings.TrimSpace(a.GetState()); s != "" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	if z := a.GetZipCode(); z != 0 {
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(strconv.Itoa(int(z)))
	}
	if s := strings.TrimSpace(a.GetCountry()); s != "" {
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	return b.String()
}

func moneyDivQty(m *pb.Money, qty int32) *pb.Money {
	if m == nil || qty <= 0 {
		return nil
	}
	n := m.GetUnits()*1000000000 + int64(m.GetNanos())
	n /= int64(qty)
	return &pb.Money{
		Units:        n / 1000000000,
		Nanos:        int32(n % 1000000000),
		CurrencyCode: m.GetCurrencyCode(),
	}
}

func trackingHREF(ord *pb.Order) string {
	tu := strings.TrimSpace(ord.GetTrackingUrl())
	if tu != "" {
		return tu
	}
	tid := strings.TrimSpace(ord.GetShippingTrackingId())
	if tid == "" {
		return ""
	}
	return "https://www.google.com/search?q=" + url.QueryEscape("track package "+tid)
}

func (fe *frontendServer) orderHistoryHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	uid := userID(r)
	if uid == "" {
		http.Redirect(w, r, "/login?redirect="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		return
	}
	if fe.orderSvcConn == nil {
		renderHTTPError(log, r, w, errors.New("order history is unavailable (ORDER_SERVICE_ADDR not configured)"), http.StatusServiceUnavailable)
		return
	}

	cursor := r.URL.Query().Get("cursor")
	offset := 0
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}
	ctx := r.Context()
	resp, err := pb.NewOrderServiceClient(fe.orderSvcConn).ListOrders(ctx, &pb.ListOrdersRequest{
		UserId:    uid,
		PageSize:  20,
		PageToken: cursor,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.InvalidArgument {
			http.Redirect(w, r, "/orders", http.StatusFound)
			return
		}
		if ok && st.Code() == codes.Unavailable {
			renderHTTPError(log, r, w, errors.Wrap(err, "order service unavailable"), http.StatusServiceUnavailable)
			return
		}
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to list orders"), http.StatusInternalServerError)
		return
	}

	userCur := currentCurrency(r)
	rows := make([]orderHistoryRow, 0, len(resp.GetOrders()))
	for _, o := range resp.GetOrders() {
		total := o.GetTotal()
		if total == nil {
			total = &pb.Money{CurrencyCode: o.GetCurrencyCode()}
		}
		conv, cerr := fe.convertCurrency(ctx, total, userCur)
		if cerr != nil {
			renderHTTPError(log, r, w, errors.Wrap(cerr, "currency conversion"), http.StatusInternalServerError)
			return
		}
		lbl, mod := orderStatusBadge(o.GetStatus())
		dateStr := ""
		if ts := o.GetCreatedAt(); ts > 0 {
			dateStr = time.Unix(ts, 0).UTC().Format("2 Jan 2006")
		}
		oid := o.GetOrderId()
		rows = append(rows, orderHistoryRow{
			OrderID:         oid,
			PlacedDate:      dateStr,
			StatusLabel:     lbl,
			StatusBadgeMod:  mod,
			ItemCount:       len(o.GetItems()),
			TotalDisplay:    conv,
			OrderDetailPath: "/orders/" + url.PathEscape(oid),
		})
	}

	currencies, err := fe.getCurrencies(ctx)
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}
	cart, err := fe.getCart(ctx, cartID(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
		return
	}

	var env = os.Getenv("ENV_PLATFORM")
	plat = platformDetails{}
	plat.setPlatformDetails(strings.ToLower(env))

	nextPageURL := ""
	if t := resp.GetNextPageToken(); t != "" {
		nextOff := offset + len(rows)
		nextPageURL = "/orders?cursor=" + url.QueryEscape(t) + "&offset=" + strconv.Itoa(nextOff)
	}

	totalCount := resp.GetTotalCount()
	showingFrom := 0
	showingTo := 0
	if len(rows) > 0 {
		showingFrom = offset + 1
		showingTo = offset + len(rows)
	}

	if err := templates.ExecuteTemplate(w, "orders", map[string]interface{}{
		"session_id":        sessionID(r),
		"request_id":        r.Context().Value(ctxKeyRequestID{}),
		"user_id":           uid,
		"username":          username(r),
		"user_currency":     userCur,
		"show_currency":     true,
		"currencies":        currencies,
		"cart_size":         cartSize(cart),
		"platform_css":      plat.css,
		"platform_name":     plat.provider,
		"order_rows":        rows,
		"next_page_url":     nextPageURL,
		"cursor":            cursor,
		"show_cursor_nav":   cursor != "",
		"nav_orders_active": true,
		"total_count":       totalCount,
		"showing_from":      showingFrom,
		"showing_to":        showingTo,
		"list_offset":       offset,
	}); err != nil {
		log.Error(err)
	}
}

// renderOrderNotFoundForUser writes the order-not-found page (HTTP 404) for an authenticated user.
func (fe *frontendServer) renderOrderNotFoundForUser(w http.ResponseWriter, r *http.Request, log logrus.FieldLogger, uid string) bool {
	ctx := r.Context()
	currencies, cErr := fe.getCurrencies(ctx)
	if cErr != nil {
		renderHTTPError(log, r, w, errors.Wrap(cErr, "could not retrieve currencies"), http.StatusInternalServerError)
		return true
	}
	cart, cErr := fe.getCart(ctx, cartID(r))
	if cErr != nil {
		renderHTTPError(log, r, w, errors.Wrap(cErr, "could not retrieve cart"), http.StatusInternalServerError)
		return true
	}
	var env = os.Getenv("ENV_PLATFORM")
	plat = platformDetails{}
	plat.setPlatformDetails(strings.ToLower(env))
	w.WriteHeader(http.StatusNotFound)
	if err := templates.ExecuteTemplate(w, "order_not_found", map[string]interface{}{
		"session_id":        sessionID(r),
		"request_id":        r.Context().Value(ctxKeyRequestID{}),
		"user_id":           uid,
		"username":          username(r),
		"user_currency":     currentCurrency(r),
		"show_currency":     true,
		"currencies":        currencies,
		"cart_size":         cartSize(cart),
		"platform_css":      plat.css,
		"platform_name":     plat.provider,
		"nav_orders_active": true,
	}); err != nil {
		log.Error(err)
	}
	return true
}

func (fe *frontendServer) cancelOrderHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	uid := userID(r)
	if uid == "" {
		http.Redirect(w, r, "/login?redirect="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		return
	}
	if fe.orderSvcConn == nil {
		renderHTTPError(log, r, w, errors.New("order history is unavailable (ORDER_SERVICE_ADDR not configured)"), http.StatusServiceUnavailable)
		return
	}
	orderID := mux.Vars(r)["id"]
	if orderID == "" {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	_, err := pb.NewOrderServiceClient(fe.orderSvcConn).CancelOrder(ctx, &pb.GetOrderRequest{
		OrderId: orderID,
		UserId:  uid,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			fe.renderOrderNotFoundForUser(w, r, log, uid)
			return
		}
		if ok && st.Code() == codes.InvalidArgument {
			http.Redirect(w, r, "/orders/"+url.PathEscape(orderID)+"?cancel_err=1", http.StatusFound)
			return
		}
		if ok && st.Code() == codes.Unavailable {
			renderHTTPError(log, r, w, errors.Wrap(err, "order service unavailable"), http.StatusServiceUnavailable)
			return
		}
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to cancel order"), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/orders/"+url.PathEscape(orderID)+"?cancelled=1", http.StatusFound)
}

func (fe *frontendServer) orderDetailHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	uid := userID(r)
	if uid == "" {
		http.Redirect(w, r, "/login?redirect="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		return
	}
	if fe.orderSvcConn == nil {
		renderHTTPError(log, r, w, errors.New("order history is unavailable (ORDER_SERVICE_ADDR not configured)"), http.StatusServiceUnavailable)
		return
	}
	orderID := mux.Vars(r)["id"]
	if orderID == "" {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	ord, err := pb.NewOrderServiceClient(fe.orderSvcConn).GetOrder(ctx, &pb.GetOrderRequest{
		OrderId: orderID,
		UserId:  uid,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			fe.renderOrderNotFoundForUser(w, r, log, uid)
			return
		}
		if ok && st.Code() == codes.Unavailable {
			renderHTTPError(log, r, w, errors.Wrap(err, "order service unavailable"), http.StatusServiceUnavailable)
			return
		}
		renderHTTPError(log, r, w, errors.Wrap(err, "failed to get order"), http.StatusInternalServerError)
		return
	}

	userCur := currentCurrency(r)
	total := ord.GetTotal()
	if total == nil {
		total = &pb.Money{CurrencyCode: ord.GetCurrencyCode()}
	}
	convTotal, cerr := fe.convertCurrency(ctx, total, userCur)
	if cerr != nil {
		renderHTTPError(log, r, w, errors.Wrap(cerr, "currency conversion"), http.StatusInternalServerError)
		return
	}

	var convSubtotal *pb.Money
	if sub := ord.GetSubtotal(); sub != nil {
		var err error
		convSubtotal, err = fe.convertCurrency(ctx, sub, userCur)
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrap(err, "currency conversion (subtotal)"), http.StatusInternalServerError)
			return
		}
	}

	var convShipping *pb.Money
	if sc := ord.GetShippingCost(); sc != nil {
		var err error
		convShipping, err = fe.convertCurrency(ctx, sc, userCur)
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrap(err, "currency conversion (shipping)"), http.StatusInternalServerError)
			return
		}
	}

	currencies, err := fe.getCurrencies(ctx)
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve currencies"), http.StatusInternalServerError)
		return
	}
	cart, err := fe.getCart(ctx, cartID(r))
	if err != nil {
		renderHTTPError(log, r, w, errors.Wrap(err, "could not retrieve cart"), http.StatusInternalServerError)
		return
	}

	var env = os.Getenv("ENV_PLATFORM")
	plat = platformDetails{}
	plat.setPlatformDetails(strings.ToLower(env))

	lbl, mod := orderStatusBadge(ord.GetStatus())
	dateStr := ""
	if ts := ord.GetCreatedAt(); ts > 0 {
		dateStr = time.Unix(ts, 0).UTC().Format("02 Jan 2006, 15:04")
	}

	timelineSteps, timelineCancelled, timelineReturned := buildOrderTimeline(ord)

	var detailLines []orderDetailLine
	for _, it := range ord.GetItems() {
		pid := it.GetProductId()
		qty := it.GetQuantity()
		cost := it.GetCost()
		if cost == nil {
			continue
		}
		lineConv, err := fe.convertCurrency(ctx, cost, userCur)
		if err != nil {
			renderHTTPError(log, r, w, errors.Wrap(err, "currency conversion"), http.StatusInternalServerError)
			return
		}
		unitSrc := moneyDivQty(cost, qty)
		var unitConv *pb.Money
		if unitSrc != nil {
			unitConv, err = fe.convertCurrency(ctx, unitSrc, userCur)
			if err != nil {
				renderHTTPError(log, r, w, errors.Wrap(err, "currency conversion"), http.StatusInternalServerError)
				return
			}
		}
		prod, perr := fe.getProduct(ctx, pid)
		if perr != nil {
			st, ok := status.FromError(perr)
			if ok && st.Code() == codes.NotFound {
				detailLines = append(detailLines, orderDetailLine{
					ProductID:   pid,
					Name:        "Product no longer available",
					Picture:     "",
					Unavailable: true,
					Quantity:    qty,
					UnitDisplay: unitConv,
					LineTotal:   lineConv,
				})
				continue
			}
			renderHTTPError(log, r, w, errors.Wrapf(perr, "could not retrieve product #%s", pid), http.StatusInternalServerError)
			return
		}
		detailLines = append(detailLines, orderDetailLine{
			ProductID:   pid,
			Name:        prod.GetName(),
			Picture:     prod.GetPicture(),
			Unavailable: false,
			Quantity:    qty,
			UnitDisplay: unitConv,
			LineTotal:   lineConv,
		})
	}

	orderCurrency := ord.GetCurrencyCode()
	showDualCurrency := orderCurrency != "" && userCur != orderCurrency
	trackID := strings.TrimSpace(ord.GetShippingTrackingId())
	trackLink := trackingHREF(ord)
	shippingAddr := formatShippingAddress(ord.GetShippingAddress())

	q := r.URL.Query()
	showCancelCTA := ord.GetStatus() == pb.OrderStatus_ORDER_STATUS_CONFIRMED ||
		ord.GetStatus() == pb.OrderStatus_ORDER_STATUS_PROCESSING

	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "order_detail", map[string]interface{}{
		"session_id": sessionID(r),
		"request_id":           r.Context().Value(ctxKeyRequestID{}),
		"user_id":              uid,
		"username":             username(r),
		"user_currency":        userCur,
		"show_currency":        true,
		"currencies":           currencies,
		"cart_size":            cartSize(cart),
		"platform_css":         plat.css,
		"platform_name":        plat.provider,
		"nav_orders_active":    true,
		"order":                ord,
		"order_total":          convTotal,
		"order_subtotal":       convSubtotal,
		"order_shipping":       convShipping,
		"placed_display":       dateStr,
		"status_label":         lbl,
		"status_badge_mod":     mod,
		"item_lines":           detailLines,
		"timeline_steps":       timelineSteps,
		"timeline_cancelled":   timelineCancelled,
		"timeline_returned":    timelineReturned,
		"tracking_id":          trackID,
		"tracking_href":        trackLink,
		"shipping_address":     shippingAddr,
		"order_currency":       orderCurrency,
		"show_dual_currency":   showDualCurrency,
		"show_cancel_cta":      showCancelCTA,
		"cancel_error_banner":  q.Get("cancel_err") == "1",
		"cancelled_notice":     q.Get("cancelled") == "1",
	}); err != nil {
		log.Error(err)
		return
	}
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.WithField("error", err).Warn("failed to write order detail response")
	}
}

func (fe *frontendServer) logoutHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	log.Debug("logging out")
	for _, c := range r.Cookies() {
		c.Expires = time.Now().Add(-time.Hour * 24 * 365)
		c.MaxAge = -1
		http.SetCookie(w, c)
	}
	w.Header().Set("Location", "/")
	w.WriteHeader(http.StatusFound)
}

func (fe *frontendServer) setCurrencyHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)
	cur := r.FormValue("currency_code")
	log.WithField("curr.new", cur).WithField("curr.old", currentCurrency(r)).
		Debug("setting currency")

	if cur != "" {
		http.SetCookie(w, &http.Cookie{
			Name:   cookieCurrency,
			Value:  cur,
			MaxAge: cookieMaxAge,
		})
	}
	referer := r.Header.Get("referer")
	if referer == "" {
		referer = "/"
	}
	w.Header().Set("Location", referer)
	w.WriteHeader(http.StatusFound)
}

// chooseAd queries for advertisements available and randomly chooses one, if
// available. It ignores the error retrieving the ad since it is not critical.
func (fe *frontendServer) chooseAd(ctx context.Context, ctxKeys []string, log logrus.FieldLogger) *pb.Ad {
	ads, err := fe.getAd(ctx, ctxKeys)
	if err != nil {
		log.WithField("error", err).Warn("failed to retrieve ads")
		return nil
	}
	return ads[rand.Intn(len(ads))]
}

func renderHTTPError(log logrus.FieldLogger, r *http.Request, w http.ResponseWriter, err error, code int) {
	log.WithField("error", err).Error("request error")
	errMsg := fmt.Sprintf("%+v", err)

	w.WriteHeader(code)
	if templateErr := templates.ExecuteTemplate(w, "error", map[string]interface{}{
		"session_id":  sessionID(r),
		"request_id":  r.Context().Value(ctxKeyRequestID{}),
		"user_id":     userID(r),
		"username":    username(r),
		"error":       errMsg,
		"status_code": code,
		"status":      http.StatusText(code),
	}); templateErr != nil {
		log.Println(templateErr)
	}
}

func currentCurrency(r *http.Request) string {
	c, _ := r.Cookie(cookieCurrency)
	if c != nil {
		return c.Value
	}
	return defaultCurrency
}

func sessionID(r *http.Request) string {
	v := r.Context().Value(ctxKeySessionID{})
	if v != nil {
		return v.(string)
	}
	return ""
}

func cartIDs(c []*pb.CartItem) []string {
	out := make([]string, len(c))
	for i, v := range c {
		out[i] = v.GetProductId()
	}
	return out
}

// get total # of items in cart
func cartSize(c []*pb.CartItem) int {
	cartSize := 0
	for _, item := range c {
		cartSize += int(item.GetQuantity())
	}
	return cartSize
}

func userID(r *http.Request) string {
	v := r.Context().Value(ctxKeyUserID{})
	if v != nil {
		return v.(string)
	}
	return ""
}

func username(r *http.Request) string {
	v := r.Context().Value(ctxKeyUsername{})
	if v != nil {
		return v.(string)
	}
	return ""
}

func cartID(r *http.Request) string {
	if uid := userID(r); uid != "" {
		return uid
	}
	return sessionID(r)
}

func renderMoney(money pb.Money) string {
	return fmt.Sprintf("%s %d.%02d", money.GetCurrencyCode(), money.GetUnits(), money.GetNanos()/10000000)
}

func (fe *frontendServer) registerHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)

	if userID(r) != "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if r.Method == http.MethodPost {
		uname := r.FormValue("username")
		log.WithField("username", uname).Info("register attempt")

		if fe.authSvcConn == nil {
			renderHTTPError(log, r, w, errors.New("auth service not configured"), http.StatusInternalServerError)
			return
		}

		resp, err := pb.NewAuthServiceClient(fe.authSvcConn).
			Register(r.Context(), &pb.RegisterRequest{Username: uname})
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.AlreadyExists:
					renderRegisterForm(w, r, uname, fmt.Sprintf("Username '%s' is already taken. Please choose a different one.", uname))
					return
				case codes.InvalidArgument:
					renderRegisterForm(w, r, uname, st.Message())
					return
				}
			}
			renderHTTPError(log, r, w, errors.Wrap(err, "failed to register"), http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{Name: cookieUserID, Value: resp.GetUserId(), MaxAge: cookieMaxAge})
		http.SetCookie(w, &http.Cookie{Name: cookieUsername, Value: resp.GetUsername(), MaxAge: cookieMaxAge})

		fe.migrateCart(r.Context(), sessionID(r), resp.GetUserId(), log)

		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	renderRegisterForm(w, r, "", "")
}

func renderRegisterForm(w http.ResponseWriter, r *http.Request, uname, errMsg string) {
	_ = templates.ExecuteTemplate(w, "register", map[string]interface{}{
		"session_id":    sessionID(r),
		"request_id":    r.Context().Value(ctxKeyRequestID{}),
		"user_id":       userID(r),
		"username":      username(r),
		"form_username": uname,
		"form_error":    errMsg,
	})
}

func (fe *frontendServer) loginHandler(w http.ResponseWriter, r *http.Request) {
	log := r.Context().Value(ctxKeyLog{}).(logrus.FieldLogger)

	redirect := r.URL.Query().Get("redirect")
	if redirect == "" {
		redirect = "/"
	}

	if userID(r) != "" {
		http.Redirect(w, r, redirect, http.StatusFound)
		return
	}

	if r.Method == http.MethodPost {
		uname := r.FormValue("username")
		redirect = r.FormValue("redirect")
		if redirect == "" {
			redirect = "/"
		}
		log.WithField("username", uname).Info("login attempt")

		if fe.authSvcConn == nil {
			renderHTTPError(log, r, w, errors.New("auth service not configured"), http.StatusInternalServerError)
			return
		}

		resp, err := pb.NewAuthServiceClient(fe.authSvcConn).
			Login(r.Context(), &pb.LoginRequest{Username: uname})
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					renderLoginForm(w, r, uname, redirect, "No account found with that username. <a href=\"/register\">Register instead?</a>")
					return
				case codes.InvalidArgument:
					renderLoginForm(w, r, uname, redirect, st.Message())
					return
				}
			}
			renderHTTPError(log, r, w, errors.Wrap(err, "failed to login"), http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{Name: cookieUserID, Value: resp.GetUserId(), MaxAge: cookieMaxAge})
		http.SetCookie(w, &http.Cookie{Name: cookieUsername, Value: resp.GetUsername(), MaxAge: cookieMaxAge})

		fe.migrateCart(r.Context(), sessionID(r), resp.GetUserId(), log)

		http.Redirect(w, r, redirect, http.StatusFound)
		return
	}

	renderLoginForm(w, r, "", redirect, "")
}

func renderLoginForm(w http.ResponseWriter, r *http.Request, uname, redirect, errMsg string) {
	_ = templates.ExecuteTemplate(w, "login", map[string]interface{}{
		"session_id":    sessionID(r),
		"request_id":    r.Context().Value(ctxKeyRequestID{}),
		"user_id":       userID(r),
		"username":      username(r),
		"form_username": uname,
		"form_redirect": redirect,
		"form_error":    errMsg,
	})
}
