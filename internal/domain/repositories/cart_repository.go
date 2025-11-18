package repositories

import (
    "github.com/North-Pixels-Labs/quick-bite/internal/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type CartRepository struct { db *gorm.DB }

func NewCartRepository(db *gorm.DB) *CartRepository { return &CartRepository{db: db} }

func (r *CartRepository) FindOrCreateByUser(userID uuid.UUID) (*models.Cart, error) {
    var c models.Cart
    err := r.db.First(&c, "user_id = ?", userID).Error
    if err != nil {
        c = models.Cart{UserID: userID}
        if e := r.db.Create(&c).Error; e != nil { return nil, e }
    }
    return &c, nil
}

func (r *CartRepository) ListItems(cartID uuid.UUID) ([]models.CartItem, error) {
    var items []models.CartItem
    if err := r.db.Where("cart_id = ?", cartID).Find(&items).Error; err != nil { return nil, err }
    return items, nil
}

func (r *CartRepository) AddItem(ci *models.CartItem) error { return r.db.Create(ci).Error }
func (r *CartRepository) UpdateItem(ci *models.CartItem) error { return r.db.Save(ci).Error }
func (r *CartRepository) FindItemByID(id uuid.UUID) (*models.CartItem, error) {
    var ci models.CartItem
    if err := r.db.First(&ci, "id = ?", id).Error; err != nil { return nil, err }
    return &ci, nil
}
func (r *CartRepository) RemoveItem(id uuid.UUID) error { return r.db.Delete(&models.CartItem{}, "id = ?", id).Error }
func (r *CartRepository) Clear(cartID uuid.UUID) error { return r.db.Delete(&models.CartItem{}, "cart_id = ?", cartID).Error }