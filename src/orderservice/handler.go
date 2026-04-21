package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/orderservice/genproto"
)

type orderService struct {
	pb.UnimplementedOrderServiceServer
	db *sql.DB
}

var validTransitions = map[pb.OrderStatus][]pb.OrderStatus{
	pb.OrderStatus_ORDER_STATUS_CONFIRMED:        {pb.OrderStatus_ORDER_STATUS_PROCESSING, pb.OrderStatus_ORDER_STATUS_CANCELLED},
	pb.OrderStatus_ORDER_STATUS_PROCESSING:       {pb.OrderStatus_ORDER_STATUS_SHIPPED, pb.OrderStatus_ORDER_STATUS_CANCELLED},
	pb.OrderStatus_ORDER_STATUS_SHIPPED:          {pb.OrderStatus_ORDER_STATUS_OUT_FOR_DELIVERY},
	pb.OrderStatus_ORDER_STATUS_OUT_FOR_DELIVERY: {pb.OrderStatus_ORDER_STATUS_DELIVERED},
	pb.OrderStatus_ORDER_STATUS_DELIVERED:        {pb.OrderStatus_ORDER_STATUS_RETURNED},
}

func (s *orderService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
	if req.GetUserId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user_id is required")
	}
	orderResult := req.GetOrderResult()
	if orderResult == nil {
		return nil, status.Errorf(codes.InvalidArgument, "order_result is required")
	}

	orderID := orderResult.GetOrderId()
	if orderID == "" {
		orderID = uuid.New().String()
	}
	now := time.Now().Unix()

	shippingCost := orderResult.GetShippingCost()
	shippingAddr := orderResult.GetShippingAddress()

	// Calculate totals from items
	var subtotalUnits int64
	var subtotalNanos int32
	for _, item := range orderResult.GetItems() {
		if item.GetCost() != nil {
			subtotalUnits += item.GetCost().GetUnits()
			subtotalNanos += item.GetCost().GetNanos()
		}
	}
	// Normalize nanos overflow
	subtotalUnits += int64(subtotalNanos / 1_000_000_000)
	subtotalNanos = subtotalNanos % 1_000_000_000

	totalUnits := subtotalUnits
	totalNanos := subtotalNanos
	if shippingCost != nil {
		totalUnits += shippingCost.GetUnits()
		totalNanos += shippingCost.GetNanos()
		totalUnits += int64(totalNanos / 1_000_000_000)
		totalNanos = totalNanos % 1_000_000_000
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		log.Errorf("CreateOrder tx begin: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create order")
	}
	defer tx.Rollback()

	currencyCode := req.GetCurrencyCode()
	if currencyCode == "" {
		currencyCode = "USD"
	}
	shippingCurrency := "USD"
	if shippingCost != nil && shippingCost.GetCurrencyCode() != "" {
		shippingCurrency = shippingCost.GetCurrencyCode()
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO orders (order_id, user_id, email, status, shipping_tracking_id, tracking_url,
			shipping_cost_units, shipping_cost_nanos, shipping_cost_currency,
			street_address, city, state, country, zip_code,
			payment_method, transaction_id,
			subtotal_units, subtotal_nanos, total_units, total_nanos, currency_code,
			created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23)`,
		orderID, req.GetUserId(), req.GetEmail(),
		int32(pb.OrderStatus_ORDER_STATUS_CONFIRMED),
		orderResult.GetShippingTrackingId(), "",
		moneyUnits(shippingCost), moneyNanos(shippingCost), shippingCurrency,
		addrField(shippingAddr, "street"), addrField(shippingAddr, "city"),
		addrField(shippingAddr, "state"), addrField(shippingAddr, "country"),
		addrZip(shippingAddr),
		req.GetPaymentMethod(), req.GetTransactionId(),
		subtotalUnits, subtotalNanos, totalUnits, totalNanos, currencyCode,
		now, now,
	)
	if err != nil {
		log.Errorf("CreateOrder insert: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create order")
	}

	for _, item := range orderResult.GetItems() {
		cartItem := item.GetItem()
		cost := item.GetCost()
		costCurrency := currencyCode
		if cost != nil && cost.GetCurrencyCode() != "" {
			costCurrency = cost.GetCurrencyCode()
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO order_items (order_id, product_id, quantity, cost_units, cost_nanos, cost_currency)
			 VALUES ($1,$2,$3,$4,$5,$6)`,
			orderID, cartItem.GetProductId(), cartItem.GetQuantity(),
			moneyUnits(cost), moneyNanos(cost), costCurrency,
		)
		if err != nil {
			log.Errorf("CreateOrder insert item: %v", err)
			return nil, status.Errorf(codes.Internal, "failed to create order item")
		}
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO status_history (order_id, status, timestamp, reason)
		 VALUES ($1,$2,$3,$4)`,
		orderID, int32(pb.OrderStatus_ORDER_STATUS_CONFIRMED), now, "Order placed",
	)
	if err != nil {
		log.Errorf("CreateOrder insert status_history: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to record status history")
	}

	if err := tx.Commit(); err != nil {
		log.Errorf("CreateOrder tx commit: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create order")
	}

	log.Infof("[CreateOrder] order_id=%s user_id=%s items=%d", orderID, req.GetUserId(), len(orderResult.GetItems()))
	return s.loadOrder(ctx, orderID)
}

func (s *orderService) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user_id is required")
	}

	pageSize := int(req.GetPageSize())
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var totalCount int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders WHERE user_id = $1`, req.GetUserId()).Scan(&totalCount); err != nil {
		log.Errorf("ListOrders count: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list orders: %v", err)
	}

	var cursorTime int64
	if req.GetPageToken() != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.GetPageToken())
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid page_token")
		}
		cursorTime, err = strconv.ParseInt(string(decoded), 10, 64)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid page_token")
		}
	}

	// Fetch one extra to detect if there's a next page
	query := `SELECT order_id FROM orders WHERE user_id = $1`
	args := []interface{}{req.GetUserId()}
	argIdx := 2
	if cursorTime > 0 {
		query += fmt.Sprintf(` AND created_at < $%d`, argIdx)
		args = append(args, cursorTime)
		argIdx++
	}
	query += ` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(argIdx)
	args = append(args, pageSize+1)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Errorf("ListOrders query: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list orders: %v", err)
	}
	defer rows.Close()

	var orderIDs []string
	for rows.Next() {
		var oid string
		if err := rows.Scan(&oid); err != nil {
			log.Errorf("ListOrders scan: %v", err)
			return nil, status.Errorf(codes.Internal, "failed to list orders: %v", err)
		}
		orderIDs = append(orderIDs, oid)
	}

	hasMore := len(orderIDs) > pageSize
	if hasMore {
		orderIDs = orderIDs[:pageSize]
	}

	var orders []*pb.Order
	for _, oid := range orderIDs {
		order, err := s.loadOrder(ctx, oid)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	resp := &pb.ListOrdersResponse{Orders: orders, TotalCount: totalCount}
	if hasMore && len(orders) > 0 {
		lastOrder := orders[len(orders)-1]
		cursor := base64.StdEncoding.EncodeToString([]byte(strconv.FormatInt(lastOrder.GetCreatedAt(), 10)))
		resp.NextPageToken = cursor
	}

	log.Infof("[ListOrders] user_id=%s count=%d has_more=%v", req.GetUserId(), len(orders), hasMore)
	return resp, nil
}

func (s *orderService) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	if req.GetOrderId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "order_id is required")
	}
	if req.GetUserId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user_id is required")
	}

	var ownerUserID string
	err := s.db.QueryRowContext(ctx, `SELECT user_id FROM orders WHERE order_id = $1`, req.GetOrderId()).Scan(&ownerUserID)
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "no order with id '%s'", req.GetOrderId())
	}
	if err != nil {
		log.Errorf("GetOrder query: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get order")
	}

	// Ownership check — return same NOT_FOUND to prevent enumeration
	if ownerUserID != req.GetUserId() {
		return nil, status.Errorf(codes.NotFound, "no order with id '%s'", req.GetOrderId())
	}

	return s.loadOrder(ctx, req.GetOrderId())
}

func (s *orderService) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.Order, error) {
	if req.GetOrderId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "order_id is required")
	}
	if req.GetStatus() == pb.OrderStatus_ORDER_STATUS_UNSPECIFIED {
		return nil, status.Errorf(codes.InvalidArgument, "status is required")
	}

	var currentStatus int32
	err := s.db.QueryRowContext(ctx, `SELECT status FROM orders WHERE order_id = $1`, req.GetOrderId()).Scan(&currentStatus)
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "no order with id '%s'", req.GetOrderId())
	}
	if err != nil {
		log.Errorf("UpdateOrderStatus query: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update order status")
	}

	current := pb.OrderStatus(currentStatus)
	target := req.GetStatus()
	if !isValidTransition(current, target) {
		return nil, status.Errorf(codes.InvalidArgument,
			"invalid status transition from %s to %s", current.String(), target.String())
	}

	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update order status")
	}
	defer tx.Rollback()

	updateQuery := `UPDATE orders SET status = $1, updated_at = $2`
	args := []interface{}{int32(target), now}
	argIdx := 3

	if req.GetTrackingUrl() != "" {
		updateQuery += fmt.Sprintf(`, tracking_url = $%d`, argIdx)
		args = append(args, req.GetTrackingUrl())
		argIdx++
	}
	updateQuery += fmt.Sprintf(` WHERE order_id = $%d`, argIdx)
	args = append(args, req.GetOrderId())

	if _, err := tx.ExecContext(ctx, updateQuery, args...); err != nil {
		log.Errorf("UpdateOrderStatus update: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to update order status")
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO status_history (order_id, status, timestamp, reason)
		 VALUES ($1,$2,$3,$4)`,
		req.GetOrderId(), int32(target), now, "",
	)
	if err != nil {
		log.Errorf("UpdateOrderStatus insert status_history: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to record status history")
	}

	if err := tx.Commit(); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update order status")
	}

	log.Infof("[UpdateOrderStatus] order_id=%s %s->%s", req.GetOrderId(), current.String(), target.String())
	return s.loadOrder(ctx, req.GetOrderId())
}

func (s *orderService) CancelOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	if req.GetOrderId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "order_id is required")
	}
	if req.GetUserId() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user_id is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		log.Errorf("CancelOrder tx begin: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to cancel order")
	}
	defer tx.Rollback()

	var ownerUserID string
	var currentStatus int32
	err = tx.QueryRowContext(ctx,
		`SELECT user_id, status FROM orders WHERE order_id = $1 FOR UPDATE`,
		req.GetOrderId(),
	).Scan(&ownerUserID, &currentStatus)
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "no order with id '%s'", req.GetOrderId())
	}
	if err != nil {
		log.Errorf("CancelOrder query: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to cancel order")
	}
	if ownerUserID != req.GetUserId() {
		return nil, status.Errorf(codes.NotFound, "no order with id '%s'", req.GetOrderId())
	}

	current := pb.OrderStatus(currentStatus)
	target := pb.OrderStatus_ORDER_STATUS_CANCELLED
	if !isValidTransition(current, target) {
		return nil, status.Errorf(codes.InvalidArgument,
			"invalid status transition from %s to %s", current.String(), target.String())
	}

	now := time.Now().Unix()
	if _, err := tx.ExecContext(ctx,
		`UPDATE orders SET status = $1, updated_at = $2 WHERE order_id = $3`,
		int32(target), now, req.GetOrderId(),
	); err != nil {
		log.Errorf("CancelOrder update: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to cancel order")
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO status_history (order_id, status, timestamp, reason)
		 VALUES ($1,$2,$3,$4)`,
		req.GetOrderId(), int32(target), now, "buyer_requested",
	); err != nil {
		log.Errorf("CancelOrder status_history: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to cancel order")
	}
	if err := tx.Commit(); err != nil {
		log.Errorf("CancelOrder commit: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to cancel order")
	}

	log.Infof("[CancelOrder] order_id=%s user_id=%s", req.GetOrderId(), req.GetUserId())
	return s.loadOrder(ctx, req.GetOrderId())
}

// loadOrder fetches a complete Order with items and status history from the DB.
func (s *orderService) loadOrder(ctx context.Context, orderID string) (*pb.Order, error) {
	var o pb.Order
	var statusInt int32
	var scUnits int64
	var scNanos int32
	var scCurrency string
	var street, city, state, country string
	var zip int32
	var stUnits, stNanos int64
	var ttUnits, ttNanos int64

	err := s.db.QueryRowContext(ctx,
		`SELECT order_id, user_id, email, status,
			shipping_tracking_id, tracking_url,
			shipping_cost_units, shipping_cost_nanos, shipping_cost_currency,
			street_address, city, state, country, zip_code,
			payment_method, transaction_id,
			subtotal_units, subtotal_nanos, total_units, total_nanos, currency_code,
			created_at, updated_at
		 FROM orders WHERE order_id = $1`, orderID,
	).Scan(
		&o.OrderId, &o.UserId, &o.Email, &statusInt,
		&o.ShippingTrackingId, &o.TrackingUrl,
		&scUnits, &scNanos, &scCurrency,
		&street, &city, &state, &country, &zip,
		&o.PaymentMethod, &o.TransactionId,
		&stUnits, &stNanos, &ttUnits, &ttNanos, &o.CurrencyCode,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "no order with id '%s'", orderID)
	}
	if err != nil {
		log.Errorf("loadOrder scan: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to load order")
	}

	o.Status = pb.OrderStatus(statusInt)
	o.ShippingCost = &pb.Money{CurrencyCode: scCurrency, Units: scUnits, Nanos: scNanos}
	o.ShippingAddress = &pb.Address{StreetAddress: street, City: city, State: state, Country: country, ZipCode: zip}
	o.Subtotal = &pb.Money{CurrencyCode: o.CurrencyCode, Units: stUnits, Nanos: int32(stNanos)}
	o.Total = &pb.Money{CurrencyCode: o.CurrencyCode, Units: ttUnits, Nanos: int32(ttNanos)}

	// Load items
	itemRows, err := s.db.QueryContext(ctx,
		`SELECT product_id, quantity, cost_units, cost_nanos, cost_currency
		 FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		log.Errorf("loadOrder items query: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to load order items")
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var productID string
		var qty int32
		var costUnits int64
		var costNanos int32
		var costCurrency string
		if err := itemRows.Scan(&productID, &qty, &costUnits, &costNanos, &costCurrency); err != nil {
			return nil, status.Errorf(codes.Internal, "failed to scan order item")
		}
		o.Items = append(o.Items, &pb.OrderItemDetail{
			ProductId: productID,
			Quantity:  qty,
			Cost:      &pb.Money{CurrencyCode: costCurrency, Units: costUnits, Nanos: costNanos},
		})
	}

	// Load status history
	histRows, err := s.db.QueryContext(ctx,
		`SELECT status, timestamp, reason
		 FROM status_history WHERE order_id = $1 ORDER BY timestamp ASC`, orderID)
	if err != nil {
		log.Errorf("loadOrder status_history query: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to load status history")
	}
	defer histRows.Close()

	for histRows.Next() {
		var st int32
		var ts int64
		var reason string
		if err := histRows.Scan(&st, &ts, &reason); err != nil {
			return nil, status.Errorf(codes.Internal, "failed to scan status history")
		}
		o.StatusHistory = append(o.StatusHistory, &pb.StatusChange{
			Status:    pb.OrderStatus(st),
			Timestamp: ts,
			Reason:    reason,
		})
	}

	return &o, nil
}

func isValidTransition(from, to pb.OrderStatus) bool {
	allowed, ok := validTransitions[from]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}

func moneyUnits(m *pb.Money) int64 {
	if m == nil {
		return 0
	}
	return m.GetUnits()
}

func moneyNanos(m *pb.Money) int32 {
	if m == nil {
		return 0
	}
	return m.GetNanos()
}

func addrField(a *pb.Address, field string) string {
	if a == nil {
		return ""
	}
	switch field {
	case "street":
		return a.GetStreetAddress()
	case "city":
		return a.GetCity()
	case "state":
		return a.GetState()
	case "country":
		return a.GetCountry()
	}
	return ""
}

func addrZip(a *pb.Address) int32 {
	if a == nil {
		return 0
	}
	return a.GetZipCode()
}

// suppress unused import warning for some helper packages
var _ = strings.TrimSpace
