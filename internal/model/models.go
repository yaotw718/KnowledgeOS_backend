package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint64 `gorm:"primaryKey;autoIncrement"`
	Email        string `gorm:"size:255;not null;uniqueIndex"`
	PasswordHash string `gorm:"size:255;not null"`
	Nickname     string `gorm:"size:64;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

type Workspace struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement"`
	Name      string `gorm:"size:100;not null"`
	Type      string `gorm:"size:20;not null;default:personal;index"`
	OwnerID   uint64 `gorm:"not null;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type WorkspaceMember struct {
	WorkspaceID uint64 `gorm:"primaryKey"`
	UserID      uint64 `gorm:"primaryKey"`
	Role        string `gorm:"size:20;not null;default:viewer;index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Folder struct {
	ID          uint64  `gorm:"primaryKey;autoIncrement"`
	WorkspaceID uint64  `gorm:"not null;index"`
	ParentID    *uint64 `gorm:"index"`
	Name        string  `gorm:"size:100;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type Tag struct {
	ID          uint64 `gorm:"primaryKey;autoIncrement"`
	WorkspaceID uint64 `gorm:"not null;index:idx_tags_workspace_name,unique"`
	Name        string `gorm:"size:64;not null;index:idx_tags_workspace_name,unique"`
	Color       string `gorm:"size:20"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type Note struct {
	ID          uint64  `gorm:"primaryKey;autoIncrement"`
	WorkspaceID uint64  `gorm:"not null;index"`
	FolderID    *uint64 `gorm:"index"`
	Title       string  `gorm:"size:200;not null"`
	Content     string  `gorm:"type:longtext"`
	Summary     string  `gorm:"type:text"`
	IsPinned    bool    `gorm:"not null;default:false"`
	IsArchived  bool    `gorm:"not null;default:false"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type NoteTag struct {
	NoteID    uint64 `gorm:"primaryKey"`
	TagID     uint64 `gorm:"primaryKey"`
	CreatedAt time.Time
}
