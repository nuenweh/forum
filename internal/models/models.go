package models

import (
	"time"
)

type Model interface {
	Table() string
}

type User struct {
	ID       int    `json:"id" db:"id" dbguarded:"true"`
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email"`
	Password string `json:"password" db:"password"`
}

func (User) Table() string { return "users" }

type Post struct {
	ID       int       `json:"id" db:"id" dbguarded:"true"`
	Title    string    `json:"title" db:"title"`
	PostedBy int       `json:"posted_by" db:"posted_by"`
	PostedAt time.Time `json:"posted_at" db:"posted_at" dbguarded:"true"`
	Body     string    `json:"body" db:"body"`
}

func (Post) Table() string { return "posts" }

type Reaction struct {
	UserID    int  `json:"user_id" db:"user_id"`
	PostID    int  `json:"post_id" db:"post_id"`
	IsDislike bool `json:"is_dislike" db:"is_dislike"`
}

func (Reaction) Table() string { return "post_reactions" }

type Tag struct {
	ID   int    `json:"id" db:"id" dbguarded:"true"`
	Name string `json:"name" db:"name"`
}

func (Tag) Table() string { return "tags" }

type PostTagRelation struct {
	PostID int `json:"post_id" db:"post_id"`
	TagID  int `json:"tag_id" db:"tag_id"`
}

func (*PostTagRelation) Table() string { return "post_tags" }
