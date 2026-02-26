package dto

import (
	"orders/model"
	pb "orders/pb/orders"
)

func moneyFromProto(m *pb.Money) model.Money {
	return model.Money{
		Amount:   int(m.Amount * 100),
		Currency: m.Currency,
	}
}

func moneyToProto(m model.Money) *pb.Money {
	return &pb.Money{
		Amount:   float64(m.Amount) / 100,
		Currency: m.Currency,
	}
}

func OrderFromCreateRequest(req *pb.CreateOrderRequest) *model.Order {
	var totalAmountCents int
	currency := "USD"
	items := make([]model.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		price := moneyFromProto(item.Price)
		totalAmountCents += price.Amount * int(item.Quantity)
		if price.Currency != "" {
			currency = price.Currency
		}
		items = append(items, model.OrderItem{
			CatalogItemID: int(item.ItemId),
			Quantity:      item.Quantity,
			Price:         price,
		})
	}
	return &model.Order{
		UserID: req.CustomerId,
		Status: "PENDING",
		Total:  model.Money{Amount: totalAmountCents, Currency: currency},
		Items:  items,
	}
}

func CreateOrderResponseFromModel(order *model.Order) *pb.CreateOrderResponse {
	return &pb.CreateOrderResponse{
		OrderId: int64(order.ID),
		Status:  orderStatusToProto(order.Status),
	}
}

func orderStatusToProto(s model.OrderStatus) pb.OrderStatus {
	switch s {
	case model.OrderStatusConfirmed:
		return pb.OrderStatus_ORDER_STATUS_CONFIRMED
	case model.OrderStatusFailed:
		return pb.OrderStatus_ORDER_STATUS_FAILED
	case model.OrderStatusCompensating:
		return pb.OrderStatus_ORDER_STATUS_COMPENSATING
	default:
		return pb.OrderStatus_ORDER_STATUS_PENDING
	}
}

func GetOrderResponseFromModel(order *model.Order) *pb.GetOrderResponse {
	pbItems := make([]*pb.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		pbItems = append(pbItems, &pb.OrderItem{
			ItemId:   int64(item.CatalogItemID),
			Quantity: item.Quantity,
			Price:    moneyToProto(item.Price),
		})
	}

	return &pb.GetOrderResponse{
		OrderId:    int64(order.ID),
		CustomerId: order.UserID,
		Items:      pbItems,
		Status:     orderStatusToProto(order.Status),
		Total:      moneyToProto(order.Total),
		Message:    "ok",
	}
}
