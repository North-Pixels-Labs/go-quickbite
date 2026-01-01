package order

import (
    "context"
    "fmt"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/config"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/North-Pixels-Labs/quick-bite/internal/services/notification"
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
    staffRepo  *repositories.RestaurantStaffRepository
    riderRepo  *repositories.RiderRepository
    notifRepo  *repositories.OrderNotificationRepository
    notifGeneralRepo *repositories.NotificationRepository
    email      *notification.EmailService
    sms        *notification.SMSService
    riderReqRepo *repositories.RiderOrderRequestRepository
    promotionRepo *repositories.PromotionRepository
    promotionUsageRepo *repositories.PromotionUsageRepository
    hubPublisher func(topic, msg string)
}

func NewOrderService(cfg *config.Config, userRepo *repositories.UserRepository, restaurantRepo *repositories.RestaurantRepository, menuRepo *repositories.MenuRepository, optionRepo *repositories.MenuOptionRepository, orderRepo *repositories.OrderRepository, staffRepo *repositories.RestaurantStaffRepository, riderRepo *repositories.RiderRepository, notifRepo *repositories.OrderNotificationRepository, notifGeneralRepo *repositories.NotificationRepository, email *notification.EmailService, sms *notification.SMSService, riderReqRepo *repositories.RiderOrderRequestRepository, promotionRepo *repositories.PromotionRepository, promotionUsageRepo *repositories.PromotionUsageRepository) *OrderService {
    return &OrderService{cfg: cfg, userRepo: userRepo, restaurantRepo: restaurantRepo, menuRepo: menuRepo, optionRepo: optionRepo, orderRepo: orderRepo, staffRepo: staffRepo, riderRepo: riderRepo, notifRepo: notifRepo, notifGeneralRepo: notifGeneralRepo, email: email, sms: sms, riderReqRepo: riderReqRepo, promotionRepo: promotionRepo, promotionUsageRepo: promotionUsageRepo, hubPublisher: func(topic, msg string) {}}
}

func (s *OrderService) SetPublisher(fn func(topic, msg string)) { s.hubPublisher = fn }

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
    PromotionCode *string          `json:"promotion_code,omitempty"`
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
    discount := int64(0)
    if req.PromotionCode != nil && *req.PromotionCode != "" {
        p, err := s.promotionRepo.FindActiveByCode(*req.PromotionCode, time.Now())
        if err == nil {
            if p.MinimumOrderAmount == nil || order.Subtotal >= *p.MinimumOrderAmount {
                var userUsageOk = true
                if p.UserUsageLimit != nil {
                    c, e := s.promotionUsageRepo.CountForUser(p.ID.String(), customerID.String())
                    if e == nil && int(c) >= *p.UserUsageLimit { userUsageOk = false }
                }
                if userUsageOk {
                    switch p.Type {
                    case "percentage":
                        discount = order.Subtotal * p.Value / 100
                    case "fixed_amount":
                        discount = p.Value
                    case "free_delivery":
                        discount = order.DeliveryFee
                    }
                    if p.MaximumDiscount != nil && discount > *p.MaximumDiscount { discount = *p.MaximumDiscount }
                    if discount > 0 {
                        order.Subtotal = order.Subtotal - discount
                        _ = s.promotionUsageRepo.Create(&models.PromotionUsage{PromotionID: p.ID, UserID: customerID, OrderID: order.ID, DiscountAmount: discount})
                    }
                }
            }
        }
    }
    order.TotalAmount = order.Subtotal + order.DeliveryFee + order.TaxAmount + order.TipAmount
    if err := s.orderRepo.Update(order); err != nil { return nil, err }

    return &CreateOrderResponse{Order: order}, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, actorID uuid.UUID, orderID uuid.UUID, status string) (*models.Order, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    actor, err := s.userRepo.FindByID(actorID)
    if err != nil { return nil, err }

    allowed := false
    switch actor.UserType {
    case models.UserTypeRestaurantOwner:
        // owner of the order's restaurant only
        rest, err := s.restaurantRepo.FindByID(order.RestaurantID)
        if err != nil { return nil, err }
        if rest.OwnerID != actorID { return nil, fmt.Errorf("forbidden") }
        allowed = status == "confirmed" || status == "preparing" || status == "ready" || status == "cancelled"
    case models.UserTypeRestaurantStaff:
        exists, err := s.staffRepo.ExistsForUserAndRestaurant(actorID, order.RestaurantID)
        if err != nil { return nil, err }
        if !exists { return nil, fmt.Errorf("forbidden") }
        allowed = status == "confirmed" || status == "preparing" || status == "ready" || status == "cancelled"
    case models.UserTypeRider:
        // rider must be assigned on order to update
        if order.RiderID == nil { return nil, fmt.Errorf("forbidden") }
        rd, err := s.riderRepo.FindByUserID(actorID)
        if err != nil { return nil, err }
        if order.RiderID != nil && *order.RiderID != rd.ID { return nil, fmt.Errorf("forbidden") }
        allowed = status == "picked_up" || status == "out_for_delivery" || status == "delivered"
    case models.UserTypeCustomer:
        // customer can cancel only before delivery
        allowed = status == "cancelled"
    default:
        return nil, fmt.Errorf("forbidden")
    }
    if !allowed { return nil, fmt.Errorf("forbidden") }

    // validate transition ordering
    validNext := map[string][]string{
        "pending":          {"confirmed", "cancelled"},
        "confirmed":        {"preparing", "cancelled"},
        "preparing":        {"ready", "cancelled"},
        "ready":            {"picked_up"},
        "picked_up":        {"out_for_delivery", "delivered"},
        "out_for_delivery": {"delivered"},
    }
    nexts := validNext[order.Status]
    if len(nexts) == 0 {
        // final states cannot transition except remain
        return nil, fmt.Errorf("invalid transition from %s", order.Status)
    }
    ok := false
    for _, n := range nexts { if n == status { ok = true; break } }
    if !ok { return nil, fmt.Errorf("invalid transition %s → %s", order.Status, status) }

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
    s.notifyStatusChange(order, status)
    return order, nil
}

func (s *OrderService) ConfirmDeliveryWithCode(ctx context.Context, riderUserID uuid.UUID, orderID uuid.UUID, code string) (*models.Order, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    rd, err := s.riderRepo.FindByUserID(riderUserID)
    if err != nil { return nil, err }
    if order.RiderID == nil || *order.RiderID != rd.ID { return nil, fmt.Errorf("forbidden") }
    if code != order.DeliveryCode { return nil, fmt.Errorf("invalid code") }
    order.Status = "delivered"
    now := time.Now()
    order.DeliveredAt = &now
    order.DeliveryConfirmedBy = ptrStr("code")
    if err := s.orderRepo.Update(order); err != nil { return nil, err }
    dc := &models.DeliveryConfirmation{OrderID: order.ID, RiderID: rd.ID, ConfirmationMethod: "code_entry", CodeEntered: &code, IsSuccessful: true, AttemptCount: 1, ConfirmedAt: &now}
    _ = s.orderRepo.AddStatusHistory(&models.OrderStatusHistory{OrderID: order.ID, Status: "delivered"})
    // Store delivery confirmation ideally via a dedicated repository; omitted for brevity
    _ = dc
    return order, nil
}

func (s *OrderService) ConfirmDeliveryWithQR(ctx context.Context, riderUserID uuid.UUID, orderID uuid.UUID, qr string) (*models.Order, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    rd, err := s.riderRepo.FindByUserID(riderUserID)
    if err != nil { return nil, err }
    if order.RiderID == nil || *order.RiderID != rd.ID { return nil, fmt.Errorf("forbidden") }
    if qr != order.QRCode { return nil, fmt.Errorf("invalid qr") }
    order.Status = "delivered"
    now := time.Now()
    order.DeliveredAt = &now
    order.DeliveryConfirmedBy = ptrStr("qr_scan")
    if err := s.orderRepo.Update(order); err != nil { return nil, err }
    _ = s.orderRepo.AddStatusHistory(&models.OrderStatusHistory{OrderID: order.ID, Status: "delivered"})
    return order, nil
}

func ptrStr(s string) *string { return &s }

func (s *OrderService) notifyStatusChange(order *models.Order, status string) {
    if s.hubPublisher != nil { s.hubPublisher("order:"+order.ID.String(), status) }
    _ = s.notifRepo.Create(&models.OrderNotification{OrderID: order.ID, RecipientID: order.CustomerID, RecipientType: "customer", NotificationType: "order_" + status, Channel: "in_app", Status: "pending", Message: "Order status changed to " + status})
    _ = s.notifGeneralRepo.Create(&models.Notification{UserID: order.CustomerID, Type: "order_status", Title: "Order " + order.OrderNumber + " " + status, Message: "Order status changed to " + status})
    if u, err := s.userRepo.FindByID(order.CustomerID); err == nil {
        _ = s.sms.SendOrderNotification(context.Background(), u.Phone, order.OrderNumber, status)
        if status == "confirmed" { _ = s.email.SendOrderConfirmation(context.Background(), u.Email, order.OrderNumber) }
    }
    rest, err := s.restaurantRepo.FindByID(order.RestaurantID)
    if err == nil {
        _ = s.notifRepo.Create(&models.OrderNotification{OrderID: order.ID, RecipientID: rest.OwnerID, RecipientType: "restaurant", NotificationType: "order_" + status, Channel: "in_app", Status: "pending", Message: "Order status changed to " + status})
        _ = s.notifGeneralRepo.Create(&models.Notification{UserID: rest.OwnerID, Type: "order_status", Title: "Order " + order.OrderNumber + " " + status, Message: "Order status changed to " + status})
    }
    if order.RiderID != nil && (status == "picked_up" || status == "out_for_delivery") {
        rd := *order.RiderID
        _ = rd
    }
}

func (s *OrderService) CreateAssignmentRequests(ctx context.Context, actorID, orderID uuid.UUID) error {
    // Only owner/staff can trigger
    actor, err := s.userRepo.FindByID(actorID)
    if err != nil { return err }
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return err }
    rest, err := s.restaurantRepo.FindByID(order.RestaurantID)
    if err != nil { return err }
    if !(actor.UserType == models.UserTypeRestaurantOwner && rest.OwnerID == actorID) {
        if actor.UserType != models.UserTypeRestaurantStaff { return fmt.Errorf("forbidden") }
        exists, _ := s.staffRepo.ExistsForUserAndRestaurant(actorID, rest.ID)
        if !exists { return fmt.Errorf("forbidden") }
    }
    // Prefer candidates within defined delivery zones
    var riders []models.Rider
    riders, err = s.riderRepo.ListAvailableWithinRestaurantZones(rest.ID)
    if err != nil { return err }
    if len(riders) == 0 {
        riders, err = s.riderRepo.ListOnlineAvailable()
        if err != nil { return err }
    }
    // Use restaurant address location
    if rest.Address.Latitude == nil || rest.Address.Longitude == nil { return nil }
    lat := *rest.Address.Latitude
    lng := *rest.Address.Longitude
    count := 0
    for _, rd := range riders {
        if rd.CurrentLatitude == nil || rd.CurrentLongitude == nil { continue }
        d := utils.HaversineDistanceKm(lat, lng, *rd.CurrentLatitude, *rd.CurrentLongitude)
        if d > 8.0 { continue } // within 8km
        // create request
        req := &models.RiderOrderRequest{OrderID: order.ID, RiderID: rd.ID, Status: "sent", SentAt: time.Now(), ExpiresAt: time.Now().Add(2 * time.Minute)}
        _ = s.riderReqRepo.Create(req)
        // notify rider via in-app notification and SMS (debounced)
        // get rider phone from user
        if u, err := s.userRepo.FindByID(rd.UserID); err == nil {
            msg := fmt.Sprintf("New delivery: #%s from %s, distance %.1fkm", order.OrderNumber, rest.Name, d)
            _ = s.notifRepo.Create(&models.OrderNotification{OrderID: order.ID, RecipientID: rd.UserID, RecipientType: "rider", NotificationType: "new_delivery", Channel: "in_app", Status: "sent", Message: msg, SentAt: timePtr(time.Now())})
            _ = s.sms.SendCustomMessageDebounced(context.Background(), u.Phone, msg, 30*time.Second)
            _ = s.notifGeneralRepo.Create(&models.Notification{UserID: rd.UserID, Type: "new_delivery", Title: "New delivery request", Message: msg})
            if s.hubPublisher != nil { s.hubPublisher("rider:"+rd.UserID.String(), "new_delivery") }
        }
        count++
        if count >= 10 { break }
    }
    return nil
}

func timePtr(t time.Time) *time.Time { return &t }

func (s *OrderService) AcceptAssignment(ctx context.Context, riderUserID, orderID uuid.UUID) (*models.Order, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    rd, err := s.riderRepo.FindByUserID(riderUserID)
    if err != nil { return nil, err }
    // check if someone already accepted
    taken, err := s.riderReqRepo.ExistsAccepted(orderID)
    if err != nil { return nil, err }
    if taken || order.RiderID != nil { return nil, fmt.Errorf("order already assigned") }
    // mark request accepted
    _ = s.riderReqRepo.Accept(orderID, rd.ID)
    // assign rider to order
    rid := rd.ID
    order.RiderID = &rid
    order.Status = "picked_up"
    now := time.Now()
    order.PickedUpAt = &now
    if err := s.orderRepo.Update(order); err != nil { return nil, err }
    s.notifyStatusChange(order, "picked_up")
    if s.hubPublisher != nil { s.hubPublisher("rider:"+riderUserID.String(), "assigned") }
    return order, nil
}

func (s *OrderService) ListStatusHistory(ctx context.Context, actorID, orderID uuid.UUID) ([]models.OrderStatusHistory, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    actor, err := s.userRepo.FindByID(actorID)
    if err != nil { return nil, err }
    allowed := false
    switch actor.UserType {
    case models.UserTypeCustomer:
        allowed = order.CustomerID == actorID
    case models.UserTypeRestaurantOwner:
        rest, e := s.restaurantRepo.FindByID(order.RestaurantID)
        if e == nil && rest.OwnerID == actorID { allowed = true }
    case models.UserTypeRestaurantStaff:
        ok, _ := s.staffRepo.ExistsForUserAndRestaurant(actorID, order.RestaurantID)
        allowed = ok
    case models.UserTypeRider:
        if order.RiderID != nil {
            rd, e := s.riderRepo.FindByUserID(actorID)
            if e == nil && *order.RiderID == rd.ID { allowed = true }
        }
    }
    if !allowed { return nil, fmt.Errorf("forbidden") }
    return s.orderRepo.ListStatusHistory(orderID)
}

func (s *OrderService) ListOrdersForRestaurant(ctx context.Context, actorID, restaurantID uuid.UUID, status string) ([]models.Order, error) {
    actor, err := s.userRepo.FindByID(actorID)
    if err != nil { return nil, err }
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return nil, err }
    allowed := false
    switch actor.UserType {
    case models.UserTypeRestaurantOwner:
        if rest.OwnerID == actorID { allowed = true }
    case models.UserTypeRestaurantStaff:
        ok, _ := s.staffRepo.ExistsForUserAndRestaurant(actorID, restaurantID)
        allowed = ok
    default:
        allowed = false
    }
    if !allowed { return nil, fmt.Errorf("forbidden") }
    var st *string
    if status != "" { st = &status }
    return s.orderRepo.ListByRestaurant(restaurantID, st)
}

func (s *OrderService) ListOrdersForCustomer(ctx context.Context, customerID uuid.UUID, status string) ([]models.Order, error) {
    actor, err := s.userRepo.FindByID(customerID)
    if err != nil { return nil, err }
    if actor.UserType != models.UserTypeCustomer { return nil, fmt.Errorf("forbidden") }
    var st *string
    if status != "" { st = &status }
    return s.orderRepo.ListByCustomer(customerID, st)
}

type OrderDetail struct {
    Order  *models.Order            `json:"order"`
    Items  []OrderDetailItem        `json:"items"`
}

type OrderDetailItem struct {
    Item   models.OrderItem         `json:"item"`
    Options []models.OrderItemOption `json:"options"`
}

func (s *OrderService) GetOrderDetail(ctx context.Context, actorID, orderID uuid.UUID) (*OrderDetail, error) {
    order, err := s.orderRepo.FindByID(orderID)
    if err != nil { return nil, err }
    actor, err := s.userRepo.FindByID(actorID)
    if err != nil { return nil, err }
    allowed := false
    switch actor.UserType {
    case models.UserTypeCustomer:
        allowed = order.CustomerID == actorID
    case models.UserTypeRestaurantOwner:
        rest, e := s.restaurantRepo.FindByID(order.RestaurantID)
        if e == nil && rest.OwnerID == actorID { allowed = true }
    case models.UserTypeRestaurantStaff:
        ok, _ := s.staffRepo.ExistsForUserAndRestaurant(actorID, order.RestaurantID)
        allowed = ok
    case models.UserTypeRider:
        if order.RiderID != nil {
            rd, e := s.riderRepo.FindByUserID(actorID)
            if e == nil && *order.RiderID == rd.ID { allowed = true }
        }
    }
    if !allowed { return nil, fmt.Errorf("forbidden") }
    items, err := s.orderRepo.ListOrderItems(order.ID)
    if err != nil { return nil, err }
    var detailItems []OrderDetailItem
    for _, it := range items {
        opts, _ := s.orderRepo.ListOrderItemOptions(it.ID)
        detailItems = append(detailItems, OrderDetailItem{ Item: it, Options: opts })
    }
    return &OrderDetail{ Order: order, Items: detailItems }, nil
}
