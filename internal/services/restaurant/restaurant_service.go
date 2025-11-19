package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	item := &models.MenuItem{RestaurantID: restaurantID, CategoryID: req.CategoryID, Name: req.Name, Description: req.Description, Price: req.Price, ImageURL: req.ImageURL, IsVegetarian: req.IsVegetarian, IsVegan: req.IsVegan, IsGlutenFree: req.IsGlutenFree, Calories: req.Calories, PreparationTime: req.PreparationTime, SortOrder: req.SortOrder}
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
