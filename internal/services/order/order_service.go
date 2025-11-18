package order

import (
    "context"
    "fmt"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"
    "github.com/google/uuid"
)

type OrderService struct {
    cfg        *config.Config
    userRepo   *repositories.UserRepository
    restaurantRepo *repositories.RestaurantRepository
    menuRepo   *repositories.MenuRepository
    optionRepo *repositories.MenuOptionRepository
    orderRepo  *repositories.OrderRepository
}

func NewOrderService(cfg *config.Config, userRepo *repositories.UserRepository, restaurantRepo *repositories.RestaurantRepository, menuRepo *repositories.MenuRepository, optionRepo *repositories.MenuOptionRepository, orderRepo *repositories.OrderRepository) *OrderService {
    return &OrderService{cfg: cfg, userRepo: userRepo, restaurantRepo: restaurantRepo, menuRepo: menuRepo, optionRepo: optionRepo, orderRepo: orderRepo}
}

type CreateOrderItem struct {
    MenuItemID uuid.UUID   `json:"menu_item_id"`
    Quantity   int         `json:"quantity"`
    OptionValueIDs []uuid.UUID `json:"option_value_ids"`
    SpecialInstructions *string `json:"special_instructions,omitempty"`
}

type CreateOrderRequest struct {
    RestaurantID uuid.UUID `json:"restaurant_id"`
    DeliveryAddressID uuid.UUID `json:"delivery_address_id"`
    TipAmount    int64     `json:"tip_amount"`
    Items        []CreateOrderItem `json:"items"`
    SpecialInstructions *string    `json:"special_instructions,omitempty"`
}

type CreateOrderResponse struct {
    Order *models.Order `json:"order"`
}

func (s *OrderService) CreateOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest) (*CreateOrderResponse, error) {
    user, err := s.userRepo.FindByID(customerID)
    if err != nil { return nil, err }
    if user.UserType != models.UserTypeCustomer { return nil, fmt.Errorf("forbidden") }

    rest, err := s.restaurantRepo.FindByID(req.RestaurantID)
    if err != nil { return nil, err }

    // pricing calculated per item below

    // create order
    on := fmt.Sprintf("QB-%d", time.Now().UnixNano())
    code, err := utils.GenerateNDigitCode(4)
    if err != nil { return nil, err }
    qr := on
    order := &models.Order{CustomerID: customerID, RestaurantID: req.RestaurantID, OrderNumber: on, DeliveryCode: code, QRCode: qr, Status: "pending", DeliveryAddressID: req.DeliveryAddressID, Subtotal: 0, DeliveryFee: rest.DeliveryFee, TaxAmount: 0, TipAmount: req.TipAmount, TotalAmount: 0, SpecialInstructions: req.SpecialInstructions, UsesPlatformDelivery: !rest.HasOwnDelivery}
    if err := s.orderRepo.Create(order); err != nil { return nil, err }

    var runningSubtotal int64
    for _, it := range req.Items {
        items, err := s.menuRepo.ListItemsByRestaurant(req.RestaurantID)
        if err != nil { return nil, err }
        var mi *models.MenuItem
        for i := range items { if items[i].ID == it.MenuItemID { mi = &items[i]; break } }
        if mi == nil { return nil, fmt.Errorf("invalid menu item") }
        base := mi.Price * int64(it.Quantity)
        var mods int64
        for _, valID := range it.OptionValueIDs {
            v, err := s.optionRepo.FindValueByID(valID)
            if err != nil { continue }
            mods += v.PriceModifier * int64(it.Quantity)
        }
        oi := &models.OrderItem{OrderID: order.ID, MenuItemID: mi.ID, Quantity: it.Quantity, UnitPrice: mi.Price, TotalPrice: base + mods, SpecialInstructions: it.SpecialInstructions}
        if err := s.orderRepo.AddItem(oi); err != nil { return nil, err }
        for _, valID := range it.OptionValueIDs {
            v, err := s.optionRepo.FindValueByID(valID)
            if err != nil { continue }
            oio := &models.OrderItemOption{OrderItemID: oi.ID, OptionValueID: v.ID, PriceModifier: v.PriceModifier}
            _ = s.orderRepo.AddItemOption(oio)
        }
        runningSubtotal += oi.TotalPrice
    }

    order.Subtotal = runningSubtotal
    order.TotalAmount = order.Subtotal + order.DeliveryFee + order.TaxAmount + order.TipAmount
    if err := s.orderRepo.Update(order); err != nil { return nil, err }

    return &CreateOrderResponse{Order: order}, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, status string) (*models.Order, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    // basic role checks omitted for brevity
    order.Status = status
    now := time.Now()
    switch status {
    case "confirmed": order.ConfirmedAt = &now
    case "preparing":
    case "ready": order.ReadyAt = &now
    case "picked_up": order.PickedUpAt = &now
    case "delivered": order.DeliveredAt = &now
    }
    if err := s.orderRepo.Update(order); err != nil { return nil, err }
    h := &models.OrderStatusHistory{OrderID: order.ID, Status: status, UpdatedBy: &actorID}
    _ = s.orderRepo.AddStatusHistory(h)
    return order, nil
}