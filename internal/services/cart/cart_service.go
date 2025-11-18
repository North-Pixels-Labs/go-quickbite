package cart

import (
    "context"
    "encoding/json"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
    "github.com/google/uuid"
)

type CartService struct {
    cartRepo *repositories.CartRepository
    menuRepo *repositories.MenuRepository
}

func NewCartService(cartRepo *repositories.CartRepository, menuRepo *repositories.MenuRepository) *CartService {
    return &CartService{cartRepo: cartRepo, menuRepo: menuRepo}
}

type AddItemRequest struct {
    MenuItemID uuid.UUID `json:"menu_item_id"`
    Quantity   int       `json:"quantity"`
    OptionValueIDs []uuid.UUID `json:"option_value_ids"`
    SpecialInstructions *string `json:"special_instructions,omitempty"`
}

type UpdateItemRequest struct {
    Quantity   *int `json:"quantity,omitempty"`
    OptionValueIDs []uuid.UUID `json:"option_value_ids"`
    SpecialInstructions *string `json:"special_instructions,omitempty"`
}

func (s *CartService) GetCart(ctx context.Context, userID uuid.UUID) (*models.Cart, []models.CartItem, error) {
    c, err := s.cartRepo.FindOrCreateByUser(userID)
    if err != nil { return nil, nil, err }
    items, err := s.cartRepo.ListItems(c.ID)
    if err != nil { return nil, nil, err }
    return c, items, nil
}

func (s *CartService) AddItem(ctx context.Context, userID uuid.UUID, req *AddItemRequest) (*models.CartItem, error) {
    c, err := s.cartRepo.FindOrCreateByUser(userID)
    if err != nil { return nil, err }
    mi, err := s.menuRepo.FindItemByID(req.MenuItemID)
    if err != nil { return nil, err }
    var optStr *string
    if len(req.OptionValueIDs) > 0 { b, _ := json.Marshal(req.OptionValueIDs); s := string(b); optStr = &s }
    total := mi.Price*int64(req.Quantity)
    ci := &models.CartItem{CartID: c.ID, MenuItemID: mi.ID, Quantity: req.Quantity, SelectedOptionValueIDs: optStr, SpecialInstructions: req.SpecialInstructions, UnitPrice: mi.Price, TotalPrice: total}
    if err := s.cartRepo.AddItem(ci); err != nil { return nil, err }
    return ci, nil
}

func (s *CartService) UpdateItem(ctx context.Context, userID, itemID uuid.UUID, req *UpdateItemRequest) (*models.CartItem, error) {
    ci, err := s.cartRepo.FindItemByID(itemID)
    if err != nil { return nil, err }
    if req.Quantity != nil { ci.Quantity = *req.Quantity }
    if req.SpecialInstructions != nil { ci.SpecialInstructions = req.SpecialInstructions }
    if req.OptionValueIDs != nil { b, _ := json.Marshal(req.OptionValueIDs); s := string(b); ci.SelectedOptionValueIDs = &s }
    ci.TotalPrice = ci.UnitPrice*int64(ci.Quantity)
    if err := s.cartRepo.UpdateItem(ci); err != nil { return nil, err }
    return ci, nil
}

func (s *CartService) RemoveItem(ctx context.Context, userID, itemID uuid.UUID) error {
    return s.cartRepo.RemoveItem(itemID)
}

func (s *CartService) Clear(ctx context.Context, userID uuid.UUID) error {
    c, err := s.cartRepo.FindOrCreateByUser(userID)
    if err != nil { return err }
    return s.cartRepo.Clear(c.ID)
}