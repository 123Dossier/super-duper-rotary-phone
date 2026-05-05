package models

import "time"

type User struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	Email           string     `gorm:"uniqueIndex;size:255" json:"email"`
	PasswordHash    string     `gorm:"size:255" json:"-"`
	Nickname        string     `gorm:"size:100" json:"nickname"`
	AvatarURL       string     `gorm:"size:500" json:"avatar_url"`
	BackgroundURL   string     `gorm:"size:500" json:"background_url"`
	BackgroundColor string     `gorm:"size:20" json:"background_color"`
	InviteCode      string     `gorm:"uniqueIndex;size:10" json:"invite_code"`
	PairedWith      *uint      `gorm:"index" json:"paired_with"`
	PairedAt        *time.Time `json:"paired_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Diary struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	User      User      `json:"user"`
	Title     string    `gorm:"size:200" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	Visibility string   `gorm:"size:20" json:"visibility"`
	Emotion   string    `gorm:"size:50" json:"emotion"`
	PostDate  time.Time `gorm:"index" json:"post_date"`
	Photos    []Photo   `gorm:"foreignKey:DiaryID" json:"photos,omitempty"`
	Likes     []Like    `gorm:"foreignKey:DiaryID" json:"likes,omitempty"`
	Comments  []Comment `gorm:"foreignKey:DiaryID" json:"comments,omitempty"`
	LikeCount int       `gorm:"-" json:"like_count"`
	IsLiked   bool      `gorm:"-" json:"is_liked"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Photo struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	DiaryID uint   `gorm:"index" json:"diary_id"`
	URL     string `gorm:"size:500" json:"url"`
	Caption string `gorm:"size:200" json:"caption"`
	Order   int    `json:"order"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DiaryID   uint      `gorm:"index" json:"diary_id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	User      User      `json:"user"`
	Content   string    `gorm:"type:text" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Like struct {
	ID      uint      `gorm:"primaryKey" json:"id"`
	DiaryID uint      `gorm:"index" json:"diary_id"`
	UserID  uint      `gorm:"index" json:"user_id"`
	User    User      `json:"user"`
	Diary   Diary     `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	User      User      `json:"-"`
	Type      string    `gorm:"size:50" json:"type"`
	Title     string    `gorm:"size:200" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	IsRead    bool      `json:"is_read"`
	RelatedID uint      `gorm:"index" json:"related_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Anniversary struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	User      User      `json:"-"`
	Name      string    `gorm:"size:100" json:"name"`
	Date      time.Time `gorm:"index" json:"date"`
	Type      string    `gorm:"size:50" json:"type"`
	CreatedAt time.Time `json:"created_at"`
}
