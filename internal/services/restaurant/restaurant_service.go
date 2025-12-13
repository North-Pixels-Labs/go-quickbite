package restaurant

import (
    "context"
    "encoding/json"
    "errors"
    "os"
    "path/filepath"
    "strings"
    "time"
    "github.com/North-Pixels-Labs/quick-bite/internal/utils"

	"github.com/North-Pixels-Labs/quick-bite/internal/config"
	"github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
	"github.com/North-Pixels-Labs/quick-bite/internal/domain/repositories"
	"github.com/google/uuid"
)

type RestaurantService struct {
	cfg            *config.Config
	userRepo       *repositories.UserRepository
	restaurantRepo *repositories.RestaurantRepository
	menuRepo       *repositories.MenuRepository
	zoneRepo       *repositories.DeliveryZoneRepository
	staffRepo      *repositories.RestaurantStaffRepository
	optionRepo     *repositories.MenuOptionRepository
	addressRepo    *repositories.AddressRepository
}

func NewRestaurantService(cfg *config.Config, userRepo *repositories.UserRepository, restaurantRepo *repositories.RestaurantRepository, menuRepo *repositories.MenuRepository, zoneRepo *repositories.DeliveryZoneRepository, staffRepo *repositories.RestaurantStaffRepository, optionRepo *repositories.MenuOptionRepository, addressRepo *repositories.AddressRepository) *RestaurantService {
	return &RestaurantService{cfg: cfg, userRepo: userRepo, restaurantRepo: restaurantRepo, menuRepo: menuRepo, zoneRepo: zoneRepo, staffRepo: staffRepo, optionRepo: optionRepo, addressRepo: addressRepo}
}

func (s *RestaurantService) RestaurantRepo() *repositories.RestaurantRepository {
	return s.restaurantRepo
}

type UpsertZoneRequest struct {
	ZoneName              string `json:"zone_name" binding:"required"`
	PolygonCoordinates    string `json:"polygon_coordinates" binding:"required"`
	DeliveryFeeOverride   *int64 `json:"delivery_fee_override,omitempty"`
	EstimatedDeliveryTime *int   `json:"estimated_delivery_time,omitempty"`
	IsActive              *bool  `json:"is_active,omitempty"`
}

func (s *RestaurantService) CreateZone(ctx context.Context, ownerID, restaurantID uuid.UUID, req *UpsertZoneRequest) (*models.DeliveryZone, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	zone := &models.DeliveryZone{RestaurantID: restaurantID, ZoneName: req.ZoneName, PolygonCoordinates: req.PolygonCoordinates, DeliveryFeeOverride: req.DeliveryFeeOverride, EstimatedDeliveryTime: req.EstimatedDeliveryTime, IsActive: true}
	if err := s.zoneRepo.Create(zone); err != nil {
		return nil, err
	}
	return zone, nil
}

func (s *RestaurantService) UpdateZone(ctx context.Context, ownerID, restaurantID, zoneID uuid.UUID, req *UpsertZoneRequest) (*models.DeliveryZone, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	zone, err := s.zoneRepo.FindByID(zoneID)
	if err != nil {
		return nil, err
	}
	if zone.RestaurantID != restaurantID {
		return nil, errors.New("forbidden")
	}
	zone.ZoneName = req.ZoneName
	zone.PolygonCoordinates = req.PolygonCoordinates
	zone.DeliveryFeeOverride = req.DeliveryFeeOverride
	zone.EstimatedDeliveryTime = req.EstimatedDeliveryTime
	if req.IsActive != nil {
		zone.IsActive = *req.IsActive
	}
	if err := s.zoneRepo.Update(zone); err != nil {
		return nil, err
	}
	return zone, nil
}

func (s *RestaurantService) ListZones(ctx context.Context, restaurantID uuid.UUID) ([]models.DeliveryZone, error) {
	return s.zoneRepo.ListByRestaurant(restaurantID)
}

type CreateStaffRequest struct {
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	Role        string    `json:"role" binding:"required"`
	Permissions *string   `json:"permissions,omitempty"`
}

type UpdateStaffRequest struct {
    Role        *string `json:"role,omitempty"`
    Permissions *string `json:"permissions,omitempty"`
    IsActive    *bool   `json:"is_active,omitempty"`
}

func (s *RestaurantService) CreateStaff(ctx context.Context, ownerID, restaurantID uuid.UUID, req *CreateStaffRequest) (*models.RestaurantStaff, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	staff := &models.RestaurantStaff{RestaurantID: restaurantID, UserID: req.UserID, Role: req.Role, Permissions: req.Permissions, IsActive: true, HiredAt: time.Now(), CreatedBy: ownerID}
	if err := s.staffRepo.Create(staff); err != nil {
		return nil, err
	}
	return staff, nil
}

func (s *RestaurantService) UpdateStaff(ctx context.Context, ownerID, restaurantID, staffID uuid.UUID, req *UpdateStaffRequest) (*models.RestaurantStaff, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	staff, err := s.staffRepo.FindByID(staffID)
	if err != nil {
		return nil, err
	}
	if staff.RestaurantID != restaurantID {
		return nil, errors.New("forbidden")
	}
	if req.Role != nil {
		staff.Role = *req.Role
	}
	if req.Permissions != nil {
		staff.Permissions = req.Permissions
	}
	if req.IsActive != nil {
		staff.IsActive = *req.IsActive
	}
	if err := s.staffRepo.Update(staff); err != nil {
		return nil, err
	}
	return staff, nil
}

func (s *RestaurantService) ListStaff(ctx context.Context, restaurantID uuid.UUID) ([]models.RestaurantStaff, error) {
    return s.staffRepo.ListByRestaurant(restaurantID)
}

func (s *RestaurantService) DeleteStaff(ctx context.Context, ownerID, restaurantID, staffID uuid.UUID) error {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return err }
    if rest.OwnerID != ownerID { return errors.New("forbidden") }
    st, err := s.staffRepo.FindByID(staffID)
    if err != nil { return err }
    if st.RestaurantID != restaurantID { return errors.New("forbidden") }
    return s.staffRepo.Delete(staffID)
}

type CreateStaffWithUserRequest struct {
    Email      string   `json:"email" binding:"required"`
    Phone      string   `json:"phone" binding:"required"`
    Password   *string  `json:"password,omitempty"`
    FirstName  string   `json:"first_name" binding:"required"`
    LastName   string   `json:"last_name" binding:"required"`
    Role       string   `json:"role" binding:"required"`
    Permissions []string `json:"permissions"`
}

func (s *RestaurantService) CreateStaffWithUser(ctx context.Context, ownerID, restaurantID uuid.UUID, req *CreateStaffWithUserRequest) (*models.RestaurantStaff, *models.User, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return nil, nil, err }
    if rest.OwnerID != ownerID { return nil, nil, errors.New("forbidden") }
    var user *models.User
    user, err = s.userRepo.FindByEmail(req.Email)
    if err != nil {
        // create new user
        var pwHash *string
        if req.Password != nil && *req.Password != "" {
            h, herr := utils.HashPassword(*req.Password)
            if herr == nil { pwHash = &h }
        }
        u := &models.User{ Email: req.Email, Phone: req.Phone, PasswordHash: pwHash, UserType: models.UserTypeRestaurantStaff, IsActive: true, IsVerified: true }
        if err := s.userRepo.Create(u); err != nil { return nil, nil, err }
        fn := req.FirstName
        ln := req.LastName
        prof := &models.UserProfile{ UserID: u.ID, FirstName: &fn, LastName: &ln }
        _ = s.userRepo.CreateProfile(prof)
        user = u
    }
    // default permissions based on role if none provided
    permsMap := map[string]bool{ "orders": true }
    if req.Role == "manager" { permsMap["menu"] = true; permsMap["zones"] = true }
    for _, p := range req.Permissions { permsMap[p] = true }
    b, _ := json.Marshal(permsMap)
    sjson := string(b)
    staff := &models.RestaurantStaff{ RestaurantID: restaurantID, UserID: user.ID, Role: req.Role, Permissions: &sjson, IsActive: true, HiredAt: time.Now(), CreatedBy: ownerID }
    if err := s.staffRepo.Create(staff); err != nil { return nil, nil, err }
    return staff, user, nil
}

type CreateOptionRequest struct {
	Name       string `json:"name" binding:"required"`
	Type       string `json:"type" binding:"required"`
	IsRequired bool   `json:"is_required"`
	SortOrder  int    `json:"sort_order"`
}

func (s *RestaurantService) CreateOption(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID, req *CreateOptionRequest) (*models.MenuItemOption, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	opt := &models.MenuItemOption{MenuItemID: itemID, Name: req.Name, Type: req.Type, IsRequired: req.IsRequired, SortOrder: req.SortOrder}
	if err := s.optionRepo.CreateOption(opt); err != nil {
		return nil, err
	}
	return opt, nil
}

func (s *RestaurantService) ListOptions(ctx context.Context, itemID uuid.UUID) ([]models.MenuItemOption, error) {
	return s.optionRepo.ListOptionsByItem(itemID)
}

type CreateOptionValueRequest struct {
	Name          string `json:"name" binding:"required"`
	PriceModifier int64  `json:"price_modifier"`
	IsDefault     bool   `json:"is_default"`
	SortOrder     int    `json:"sort_order"`
}

func (s *RestaurantService) CreateOptionValue(ctx context.Context, ownerID, restaurantID, optionID uuid.UUID, req *CreateOptionValueRequest) (*models.MenuItemOptionValue, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	val := &models.MenuItemOptionValue{OptionID: optionID, Name: req.Name, PriceModifier: req.PriceModifier, IsDefault: req.IsDefault, SortOrder: req.SortOrder}
	if err := s.optionRepo.CreateValue(val); err != nil {
		return nil, err
	}
	return val, nil
}

func (s *RestaurantService) ListOptionValues(ctx context.Context, optionID uuid.UUID) ([]models.MenuItemOptionValue, error) {
    return s.optionRepo.ListValuesByOption(optionID)
}

type UpdateOptionRequest struct {
    Name       *string `json:"name,omitempty"`
    Type       *string `json:"type,omitempty"`
    IsRequired *bool   `json:"is_required,omitempty"`
    SortOrder  *int    `json:"sort_order,omitempty"`
}

func (s *RestaurantService) UpdateOption(ctx context.Context, ownerID, restaurantID, optionID uuid.UUID, req *UpdateOptionRequest) (*models.MenuItemOption, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return nil, err }
    if rest.OwnerID != ownerID { return nil, errors.New("forbidden") }
    opt, err := s.optionRepo.FindOptionByID(optionID)
    if err != nil { return nil, err }
    item, err := s.menuRepo.FindItemByID(opt.MenuItemID)
    if err != nil { return nil, err }
    if item.RestaurantID != restaurantID { return nil, errors.New("forbidden") }
    if req.Name != nil { opt.Name = *req.Name }
    if req.Type != nil { opt.Type = *req.Type }
    if req.IsRequired != nil { opt.IsRequired = *req.IsRequired }
    if req.SortOrder != nil { opt.SortOrder = *req.SortOrder }
    if err := s.optionRepo.UpdateOption(opt); err != nil { return nil, err }
    return opt, nil
}

type UpdateOptionValueRequest struct {
    Name          *string `json:"name,omitempty"`
    PriceModifier *int64  `json:"price_modifier,omitempty"`
    IsDefault     *bool   `json:"is_default,omitempty"`
    SortOrder     *int    `json:"sort_order,omitempty"`
}

func (s *RestaurantService) UpdateOptionValue(ctx context.Context, ownerID, restaurantID, valueID uuid.UUID, req *UpdateOptionValueRequest) (*models.MenuItemOptionValue, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return nil, err }
    if rest.OwnerID != ownerID { return nil, errors.New("forbidden") }
    val, err := s.optionRepo.FindValueByID(valueID)
    if err != nil { return nil, err }
    opt, err := s.optionRepo.FindOptionByID(val.OptionID)
    if err != nil { return nil, err }
    item, err := s.menuRepo.FindItemByID(opt.MenuItemID)
    if err != nil { return nil, err }
    if item.RestaurantID != restaurantID { return nil, errors.New("forbidden") }
    if req.Name != nil { val.Name = *req.Name }
    if req.PriceModifier != nil { val.PriceModifier = *req.PriceModifier }
    if req.IsDefault != nil { val.IsDefault = *req.IsDefault }
    if req.SortOrder != nil { val.SortOrder = *req.SortOrder }
    if err := s.optionRepo.UpdateValue(val); err != nil { return nil, err }
    return val, nil
}

func (s *RestaurantService) DeleteOption(ctx context.Context, ownerID, restaurantID, optionID uuid.UUID) error {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return err }
    if rest.OwnerID != ownerID { return errors.New("forbidden") }
    opt, err := s.optionRepo.FindOptionByID(optionID)
    if err != nil { return err }
    item, err := s.menuRepo.FindItemByID(opt.MenuItemID)
    if err != nil { return err }
    if item.RestaurantID != restaurantID { return errors.New("forbidden") }
    return s.optionRepo.DeleteOption(optionID)
}

func (s *RestaurantService) DeleteOptionValue(ctx context.Context, ownerID, restaurantID, valueID uuid.UUID) error {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil { return err }
    if rest.OwnerID != ownerID { return errors.New("forbidden") }
    val, err := s.optionRepo.FindValueByID(valueID)
    if err != nil { return err }
    opt, err := s.optionRepo.FindOptionByID(val.OptionID)
    if err != nil { return err }
    item, err := s.menuRepo.FindItemByID(opt.MenuItemID)
    if err != nil { return err }
    if item.RestaurantID != restaurantID { return errors.New("forbidden") }
    return s.optionRepo.DeleteValue(valueID)
}

type CreateRestaurantRequest struct {
	Name                  string     `json:"name" binding:"required"`
	Description           *string    `json:"description,omitempty"`
	CuisineType           string     `json:"cuisine_type" binding:"required"`
	Phone                 string     `json:"phone" binding:"required"`
	Email                 string     `json:"email" binding:"required,email"`
	AddressID             *uuid.UUID `json:"address_id,omitempty"`
	StreetAddress         string     `json:"street_address"`
	City                  string     `json:"city"`
	State                 string     `json:"state"`
	PostalCode            string     `json:"postal_code"`
	Country               string     `json:"country"`
	DeliveryFee           int64      `json:"delivery_fee"`
	MinimumOrder          int64      `json:"minimum_order"`
	EstimatedDeliveryTime int        `json:"estimated_delivery_time"`
	HasOwnDelivery        bool       `json:"has_own_delivery"`
}

type UpdateRestaurantRequest struct {
    Description           *string `json:"description,omitempty"`
    DeliveryFee           *int64  `json:"delivery_fee,omitempty"`
    MinimumOrder          *int64  `json:"minimum_order,omitempty"`
    EstimatedDeliveryTime *int    `json:"estimated_delivery_time,omitempty"`
    OperatingHours        *string `json:"operating_hours,omitempty"`
    IsActive              *bool   `json:"is_active,omitempty"`
    HasOwnDelivery        *bool   `json:"has_own_delivery,omitempty"`
}

func (s *RestaurantService) CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Restaurant, error) {
	user, err := s.userRepo.FindByID(ownerID)
	if err != nil {
		return nil, err
	}
	if user.UserType != models.UserTypeRestaurantOwner {
		return nil, errors.New("forbidden")
	}

	var addressID uuid.UUID
	if req.AddressID != nil {
		addressID = *req.AddressID
	} else {
		// Create address
		if req.StreetAddress == "" || req.City == "" || req.Country == "" {
			return nil, errors.New("address details required")
		}
		addr := &models.Address{
			UserID:        &ownerID,
			StreetAddress: req.StreetAddress,
			City:          req.City,
			State:         req.State,
			PostalCode:    req.PostalCode,
			Country:       req.Country,
			IsDefault:     true,
		}
		if err := s.addressRepo.Create(addr); err != nil {
			return nil, err
		}
		addressID = addr.ID
	}

	rest := &models.Restaurant{
		OwnerID:               ownerID,
		Name:                  req.Name,
		Description:           req.Description,
		CuisineType:           req.CuisineType,
		Phone:                 req.Phone,
		Email:                 req.Email,
		AddressID:             addressID,
		DeliveryFee:           req.DeliveryFee,
		MinimumOrder:          req.MinimumOrder,
		EstimatedDeliveryTime: req.EstimatedDeliveryTime,
		HasOwnDelivery:        req.HasOwnDelivery,
		IsActive:              true,
	}
	if err := s.restaurantRepo.Create(rest); err != nil {
		return nil, err
	}
	return rest, nil
}

func (s *RestaurantService) UpdateRestaurant(ctx context.Context, ownerID, restaurantID uuid.UUID, req *UpdateRestaurantRequest) (*models.Restaurant, error) {
	user, err := s.userRepo.FindByID(ownerID)
	if err != nil {
		return nil, err
	}
	if user.UserType != models.UserTypeRestaurantOwner {
		return nil, errors.New("forbidden")
	}
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	if req.Description != nil {
		rest.Description = req.Description
	}
	if req.DeliveryFee != nil {
		rest.DeliveryFee = *req.DeliveryFee
	}
	if req.MinimumOrder != nil {
		rest.MinimumOrder = *req.MinimumOrder
	}
	if req.EstimatedDeliveryTime != nil {
		rest.EstimatedDeliveryTime = *req.EstimatedDeliveryTime
	}
	if req.OperatingHours != nil {
		if err := validateOperatingHoursJSON(*req.OperatingHours); err != nil {
			return nil, errors.New("invalid operating_hours")
		}
		rest.OperatingHours = req.OperatingHours
	}
    if req.IsActive != nil {
        rest.IsActive = *req.IsActive
    }
    if req.HasOwnDelivery != nil {
        rest.HasOwnDelivery = *req.HasOwnDelivery
    }
	if err := s.restaurantRepo.Update(rest); err != nil {
		return nil, err
	}
	return rest, nil
}

type dayRange struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

var validDays = map[string]struct{}{"sunday": {}, "monday": {}, "tuesday": {}, "wednesday": {}, "thursday": {}, "friday": {}, "saturday": {}}

func validateOperatingHoursJSON(raw string) error {
	var m map[string][]dayRange
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return err
	}
	for k, arr := range m {
		if _, ok := validDays[strings.ToLower(k)]; !ok {
			return errors.New("invalid day")
		}
		for _, dr := range arr {
			if !isValidHM(dr.Open) || !isValidHM(dr.Close) {
				return errors.New("invalid time")
			}
			oh, om := splitHM(dr.Open)
			ch, cm := splitHM(dr.Close)
			if ch < oh || (ch == oh && cm <= om) {
				return errors.New("close must be after open")
			}
		}
	}
	return nil
}

func isValidHM(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	oh, om := splitHM(s)
	if oh < 0 || oh > 23 || om < 0 || om > 59 {
		return false
	}
	return true
}

func splitHM(s string) (int, int) {
	h := 0
	m := 0
	for i := 0; i < 2; i++ {
		h = h*10 + int(s[i]-'0')
	}
	for i := 3; i < 5; i++ {
		m = m*10 + int(s[i]-'0')
	}
	return h, m
}

type CreateCategoryRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description,omitempty"`
	SortOrder   int     `json:"sort_order"`
}

func (s *RestaurantService) CreateCategory(ctx context.Context, ownerID, restaurantID uuid.UUID, req *CreateCategoryRequest) (*models.MenuCategory, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	cat := &models.MenuCategory{RestaurantID: restaurantID, Name: req.Name, Description: req.Description, SortOrder: req.SortOrder, IsActive: true}
	if err := s.menuRepo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

type CreateItemRequest struct {
    CategoryID      uuid.UUID `json:"category_id" binding:"required"`
    Name            string    `json:"name" binding:"required"`
    Description     *string   `json:"description,omitempty"`
    Price           int64     `json:"price" binding:"required"`
    ImageURL        *string   `json:"image_url,omitempty"`
    IsVegetarian    bool      `json:"is_vegetarian"`
    IsVegan         bool      `json:"is_vegan"`
    IsGlutenFree    bool      `json:"is_gluten_free"`
    Calories        *int      `json:"calories,omitempty"`
    PreparationTime *int      `json:"preparation_time,omitempty"`
    Ingredients     *string   `json:"ingredients,omitempty"`
    Allergens       *string   `json:"allergens,omitempty"`
    SortOrder       int       `json:"sort_order"`
}

func (s *RestaurantService) CreateItem(ctx context.Context, ownerID, restaurantID uuid.UUID, req *CreateItemRequest) (*models.MenuItem, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
    item := &models.MenuItem{RestaurantID: restaurantID, CategoryID: req.CategoryID, Name: req.Name, Description: req.Description, Price: req.Price, ImageURL: req.ImageURL, IsVegetarian: req.IsVegetarian, IsVegan: req.IsVegan, IsGlutenFree: req.IsGlutenFree, Calories: req.Calories, PreparationTime: req.PreparationTime, Ingredients: req.Ingredients, Allergens: req.Allergens, SortOrder: req.SortOrder}
    if err := s.menuRepo.CreateItem(item); err != nil {
        return nil, err
    }
    return item, nil
}

type UpdateItemAvailabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}

func (s *RestaurantService) UpdateItemAvailability(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID, req *UpdateItemAvailabilityRequest) (*models.MenuItem, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	item, err := s.menuRepo.FindItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.RestaurantID != restaurantID {
		return nil, errors.New("forbidden")
	}
	item.IsAvailable = req.IsAvailable
	if err := s.menuRepo.UpdateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

type UpdateItemPriceRequest struct {
	Price int64 `json:"price"`
}

func (s *RestaurantService) UpdateItemPrice(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID, req *UpdateItemPriceRequest) (*models.MenuItem, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	item, err := s.menuRepo.FindItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.RestaurantID != restaurantID {
		return nil, errors.New("forbidden")
	}
	item.Price = req.Price
	if err := s.menuRepo.UpdateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *RestaurantService) ListCategories(ctx context.Context, restaurantID uuid.UUID) ([]models.MenuCategory, error) {
	return s.menuRepo.ListCategoriesByRestaurant(restaurantID)
}

func (s *RestaurantService) ListItems(ctx context.Context, restaurantID uuid.UUID) ([]models.MenuItem, error) {
	return s.menuRepo.ListItemsByRestaurant(restaurantID)
}

func (s *RestaurantService) UpdateItemImage(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID, imageURL string) (*models.MenuItem, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	item, err := s.menuRepo.FindItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.RestaurantID != restaurantID {
		return nil, errors.New("forbidden")
	}
	item.ImageURL = &imageURL
	if err := s.menuRepo.UpdateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *RestaurantService) DeleteItemImage(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID) (*models.MenuItem, error) {
	rest, err := s.restaurantRepo.FindByID(restaurantID)
	if err != nil {
		return nil, err
	}
	if rest.OwnerID != ownerID {
		return nil, errors.New("forbidden")
	}
	item, err := s.menuRepo.FindItemByID(itemID)
	if err != nil {
		return nil, err
	}
	if item.RestaurantID != restaurantID {
		return nil, errors.New("forbidden")
	}
	// delete file if exists
	if item.ImageURL != nil {
		// imageURL format: /uploads/<name>
		// compute absolute path from cfg.Upload.Path
		// best-effort removal
		name := *item.ImageURL
		if strings.HasPrefix(name, "/uploads/") {
			p := filepath.Join(s.cfg.Upload.Path, strings.TrimPrefix(name, "/uploads/"))
			_ = os.Remove(p)
		}
	}
	item.ImageURL = nil
	if err := s.menuRepo.UpdateItem(item); err != nil {
		return nil, err
	}
    return item, nil
}

// UpdateItemRequest represents partial fields for updating a menu item
type UpdateItemRequest struct {
    CategoryID      *uuid.UUID `json:"category_id,omitempty"`
    Name            *string    `json:"name,omitempty"`
    Description     *string    `json:"description,omitempty"`
    Price           *int64     `json:"price,omitempty"`
    IsVegetarian    *bool      `json:"is_vegetarian,omitempty"`
    IsVegan         *bool      `json:"is_vegan,omitempty"`
    IsGlutenFree    *bool      `json:"is_gluten_free,omitempty"`
    Calories        *int       `json:"calories,omitempty"`
    PreparationTime *int       `json:"preparation_time,omitempty"`
    Ingredients     *string    `json:"ingredients,omitempty"`
    Allergens       *string    `json:"allergens,omitempty"`
    SortOrder       *int       `json:"sort_order,omitempty"`
}

// UpdateItem updates a menu item's core fields
func (s *RestaurantService) UpdateItem(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID, req *UpdateItemRequest) (*models.MenuItem, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil {
        return nil, err
    }
    if rest.OwnerID != ownerID {
        return nil, errors.New("forbidden")
    }
    item, err := s.menuRepo.FindItemByID(itemID)
    if err != nil {
        return nil, err
    }
    if item.RestaurantID != restaurantID {
        return nil, errors.New("forbidden")
    }
    if req.CategoryID != nil {
        cat, err := s.menuRepo.FindCategoryByID(*req.CategoryID)
        if err != nil {
            return nil, err
        }
        if cat.RestaurantID != restaurantID {
            return nil, errors.New("invalid category")
        }
        item.CategoryID = *req.CategoryID
    }
    if req.Name != nil {
        item.Name = *req.Name
    }
    if req.Description != nil {
        item.Description = req.Description
    }
    if req.Price != nil {
        item.Price = *req.Price
    }
    if req.IsVegetarian != nil {
        item.IsVegetarian = *req.IsVegetarian
    }
    if req.IsVegan != nil {
        item.IsVegan = *req.IsVegan
    }
    if req.IsGlutenFree != nil {
        item.IsGlutenFree = *req.IsGlutenFree
    }
    if req.Calories != nil {
        item.Calories = req.Calories
    }
    if req.PreparationTime != nil {
        item.PreparationTime = req.PreparationTime
    }
    if req.Ingredients != nil {
        item.Ingredients = req.Ingredients
    }
    if req.Allergens != nil {
        item.Allergens = req.Allergens
    }
    if req.SortOrder != nil {
        item.SortOrder = *req.SortOrder
    }
    if err := s.menuRepo.UpdateItem(item); err != nil {
        return nil, err
    }
    return item, nil
}

// DeleteItem removes a menu item and its image file if present
func (s *RestaurantService) DeleteItem(ctx context.Context, ownerID, restaurantID, itemID uuid.UUID) error {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil {
        return err
    }
    if rest.OwnerID != ownerID {
        return errors.New("forbidden")
    }
    item, err := s.menuRepo.FindItemByID(itemID)
    if err != nil {
        return err
    }
    if item.RestaurantID != restaurantID {
        return errors.New("forbidden")
    }
    // cascade delete options and values
    opts, err := s.optionRepo.ListOptionsByItem(itemID)
    if err != nil {
        return err
    }
    for i := range opts {
        _ = s.optionRepo.DeleteValuesByOption(opts[i].ID)
    }
    _ = s.optionRepo.DeleteOptionsByItem(itemID)

    if item.ImageURL != nil {
        name := *item.ImageURL
        if strings.HasPrefix(name, "/uploads/") {
            p := filepath.Join(s.cfg.Upload.Path, strings.TrimPrefix(name, "/uploads/"))
            _ = os.Remove(p)
        }
    }
    return s.menuRepo.DeleteItem(itemID)
}

// UpdateCategoryRequest represents partial fields for updating a category
type UpdateCategoryRequest struct {
    Name        *string `json:"name,omitempty"`
    Description *string `json:"description,omitempty"`
    SortOrder   *int    `json:"sort_order,omitempty"`
    IsActive    *bool   `json:"is_active,omitempty"`
}

// UpdateCategory updates a menu category
func (s *RestaurantService) UpdateCategory(ctx context.Context, ownerID, restaurantID, categoryID uuid.UUID, req *UpdateCategoryRequest) (*models.MenuCategory, error) {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil {
        return nil, err
    }
    if rest.OwnerID != ownerID {
        return nil, errors.New("forbidden")
    }
    cat, err := s.menuRepo.FindCategoryByID(categoryID)
    if err != nil {
        return nil, err
    }
    if cat.RestaurantID != restaurantID {
        return nil, errors.New("forbidden")
    }
    if req.Name != nil {
        cat.Name = *req.Name
    }
    if req.Description != nil {
        cat.Description = req.Description
    }
    if req.SortOrder != nil {
        cat.SortOrder = *req.SortOrder
    }
    if req.IsActive != nil {
        cat.IsActive = *req.IsActive
    }
    if err := s.menuRepo.UpdateCategory(cat); err != nil {
        return nil, err
    }
    return cat, nil
}

// DeleteCategory deletes a menu category
func (s *RestaurantService) DeleteCategory(ctx context.Context, ownerID, restaurantID, categoryID uuid.UUID) error {
    rest, err := s.restaurantRepo.FindByID(restaurantID)
    if err != nil {
        return err
    }
    if rest.OwnerID != ownerID {
        return errors.New("forbidden")
    }
    cat, err := s.menuRepo.FindCategoryByID(categoryID)
    if err != nil {
        return err
    }
    if cat.RestaurantID != restaurantID {
        return errors.New("forbidden")
    }
    // delete items within category (and their options/values/images)
    items, err := s.menuRepo.ListItemsByCategory(categoryID)
    if err != nil {
        return err
    }
    for i := range items {
        if err := s.DeleteItem(ctx, ownerID, restaurantID, items[i].ID); err != nil {
            return err
        }
    }
    return s.menuRepo.DeleteCategory(categoryID)
}
