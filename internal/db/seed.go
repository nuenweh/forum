package db

import (
	"fmt"
	"forum/internal/models"
	"forum/internal/pwdhash"
)

func Seed(db *models.DB) error {
	for i, model := range data {
		_, err := db.Create(model)
		if err != nil {
			return fmt.Errorf("error creating model %d: %w", i, err)
		}
	}
	return nil
}

func Seed2(db *models.DB) error {
	return nil
}

func createUser(name, email, password string) *models.User {
	password, _ = pwdhash.HashPassword(password)
	user := models.User{
		Name:     name,
		Email:    email,
		Password: password,
	}
	return &user
}

func uintPtr(i uint) *uint {
	return &i
}

var data = []models.Model{
	createUser("akimka", "admin@example.com", "fdsajkl;"),
	&models.Post{
		Title: `Sysco Is Not "Ruining Restaurants"`,
		Body: `This article is somewhat down so here it is archived: https://archive.is/n08XL
The original article was posted here a couple days ago, someone rightly pointed out that it was a union hit piece and his comment got flagged, despite not breaking any rules. Moderation of this web site is shameful; established users are allowed to remove any comment that they want for political reasons.`,
		PostedBy: 1,
	},
	&models.Post{
		Title: `C Is Not a Low-level Language`,
		Body: `Your computer is not a fast PDP-11.
In the wake of the recent Meltdown and Spectre vulnerabilities, it's worth spending some time looking at root causes. Both of these vulnerabilities involved processors speculatively executing instructions past some kind of access check and allowing the attacker to observe the results via a side channel. The features that led to these vulnerabilities, along with several others, were added to let C programmers continue to believe they were programming in a low-level language, when this hasn't been the case for decades.

Processor vendors are not alone in this. Those of us working on C/C++ compilers have also participated.`,
		PostedBy: 1,
	},
	&models.Post{
		Title: `Superpowers: How I'm using coding agents in October 2025"`,
		Body: `It feels like it was just a couple days ago that I wrote up "How I'm using coding agents in September, 2025".
At the beginning of that post, I alluded to the fact that my process had evolved a bit since then.
I've spent the past couple of weeks working on a set of tools to better extract and systematize my processes and to help better steer my agentic buddy. I'd been planning to start to document the system this weekend, but then this morning, Anthropic went and rolled out a plugin system for claude code.`,
		PostedBy: 1,
	},
	&models.Post{
		Title:    `Embracing Common Lisp in the Modern World`,
		Body:     `In a digital world where languages and technologies evolve at breakneck speed, it’s crucial to understand the foundations that continue to influence our tech choices. This presentation not only reveals how Clojure is deeply rooted in Common Lisp but also explores the grand vision of the JVM as a universal computing platform. It paints a vivid picture of how the tech landscape has transformed since the late ’90s, offering a compelling comparison between then and now. Additionally, it dives into the efficiency and performance disparities between Common Lisp and Clojure, providing valuable insights for developers navigating the complex realm of programming languages.`,
		PostedBy: 1,
	},
	&models.Reaction{UserID: 1, PostID: 1},
	&models.Reaction{UserID: 1, PostID: 3},
	&models.Reaction{UserID: 1, PostID: 4, IsDislike: true},
	&models.Reaction{UserID: 1, PostID: 2, IsDislike: true},
	&models.PostComment{
		Body:     "This article is stupid! You should be ashamed",
		ParentID: uintPtr(4),
		PostedBy: 1,
	},
	&models.Tag{Name: "tech"},
	&models.PostTagRelation{PostID: 1, TagID: 1},
}
