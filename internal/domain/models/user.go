package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserType string

const (
	UserTypeCustomer        UserType = "customer"
	UserTypeRestaurantOwner UserType = "restaurant_owner"
	UserTypeRestaurantStaff UserType = "restaurant_staff"
	UserTypeRider           UserType = "rider"
	UserTypeSuperAdmin      UserType = "super_admin"
)

type User struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Email           string         `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash    *string        `gorm:"type:varchar(255)" json:"-"`
	Phone           string         `gorm:"not null" json:"phone"`
	UserType        UserType       `gorm:"type:varchar(50);not null" json:"user_type"`
	IsActive        bool           `gorm:"default:true" json:"is_active"`
	IsVerified      bool           `gorm:"default:false" json:"is_verified"`
	EmailVerifiedAt *time.Time     `json:"email_verified_at,omitempty"`
	PhoneVerifiedAt *time.Time     `json:"phone_verified_at,omitempty"`
	LastLogin       *time.Time     `json:"last_login,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Profile *UserProfile `gorm:"foreignKey:UserID" json:"profile,omitempty"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type UserProfile struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key" json:"id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	FirstName   *string    `gorm:"type:varchar(100)" json:"first_name,omitempty"`
	LastName    *string    `gorm:"type:varchar(100)" json:"last_name,omitempty"`
	AvatarURL   *string    `gorm:"type:varchar(500)" json:"avatar_url,omitempty"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	Preferences *string    `gorm:"type:jsonb" json:"preferences,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (up *UserProfile) BeforeCreate(tx *gorm.DB) error {
	if up.ID == uuid.Nil {
		up.ID = uuid.New()
	}
	return nil
}
