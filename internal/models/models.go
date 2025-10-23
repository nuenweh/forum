package models

import (
	"time"
)

type Model interface {
	Table() string
}

type User struct {
	ID       uint   `json:"id" db:"id" dbguarded:"true"`
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email"`
	Password string `json:"password" db:"password"`
}

func (*User) Table() string { return "users" }

type Post struct {
	ID       uint      `json:"id" db:"id" dbguarded:"true"`
	Title    string    `json:"title" db:"title"`
	Body     string    `json:"body" db:"body"`
	Tags     []string  `json:"tags"`
	ParentID *uint     `json:"post_id" db:"parent_id"`
	PostedBy uint      `json:"posted_by" db:"posted_by"`
	PostedAt time.Time `json:"posted_at" db:"posted_at" dbguarded:"true"`
}

func (*Post) Table() string { return "posts" }

type Reaction struct {
	UserID    uint `json:"user_id" db:"user_id"`
	PostID    uint `json:"post_id" db:"post_id"`
	IsDislike bool `json:"is_dislike" db:"is_dislike"`
}

func (*Reaction) Table() string { return "post_reactions" }

type Tag struct {
	ID   uint   `json:"id" db:"id" dbguarded:"true"`
	Name string `json:"name" db:"name"`
}

func (*Tag) Table() string { return "tags" }

type PostTagRelation struct {
	PostID uint `json:"post_id" db:"post_id"`
	TagID  uint `json:"tag_id" db:"tag_id"`
}

func (*PostTagRelation) Table() string { return "post_tags" }

type PostComment struct {
	ID       uint      `json:"id" db:"id" dbguarded:"true"`
	Body     string    `json:"body" db:"body"`
	Title    string    `json:"title" db:"title"`
	ParentID *uint     `json:"post_id" db:"parent_id"`
	PostedBy uint      `json:"posted_by" db:"posted_by"`
	PostedAt time.Time `json:"posted_at" db:"posted_at" dbguarded:"true"`
}

func (*PostComment) Table() string { return "posts" }

type Session struct {
	UserID    uint      `json:"user_id" db:"user_id"`
	Token     string    `json:"token" db:"token"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
}

func (*Session) Table() string { return "sessions" }
