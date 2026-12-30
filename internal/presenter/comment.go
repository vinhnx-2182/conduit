package presenter

import (
	"time"

	"github.com/vinhnx-2182/conduit/internal/models"
)

type CommentDTO struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Body      string     `json:"body"`
	Author    ProfileDTO `json:"author"`
}

type SingleComment struct {
	Comment CommentDTO `json:"comment"`
}

type CommentList struct {
	Comments []CommentDTO `json:"comments"`
}

func comment(c models.Comment) CommentDTO {
	return CommentDTO{
		ID:        c.ID,
		CreatedAt: c.CreatedAt.UTC(),
		UpdatedAt: c.UpdatedAt.UTC(),
		Body:      c.Body,
		Author:    profile(c.Author),
	}
}

func Comment(c models.Comment) SingleComment {
	return SingleComment{Comment: comment(c)}
}

func Comments(list []models.Comment) CommentList {
	out := make([]CommentDTO, 0, len(list))
	for _, c := range list {
		out = append(out, comment(c))
	}
	return CommentList{Comments: out}
}
