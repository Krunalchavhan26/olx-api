package handlers

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type CreateListingRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
}

type CreateListingResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

const (
	maxTitleLen       = 100
	maxDescriptionLen = 5000
	maxCityLen        = 100
)

func (req CreateListingRequest) Validate() error {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return &ValidationError{Field: "title", Message: "must not be empty"}
	}
	if utf8.RuneCountInString(title) > maxTitleLen {
		return &ValidationError{Field: "title", Message: fmt.Sprintf("must be at most %d characters", maxTitleLen)}
	}

	description := strings.TrimSpace(req.Description)
	if description == "" {
		return &ValidationError{Field: "description", Message: "must not be empty"}
	}
	if utf8.RuneCountInString(description) > maxDescriptionLen {
		return &ValidationError{Field: "description", Message: fmt.Sprintf("must be at most %d characters", maxDescriptionLen)}
	}

	if req.Price < 0 {
		return &ValidationError{Field: "price", Message: "must not be negative"}
	}

	city := strings.TrimSpace(req.City)
	if city == "" {
		return &ValidationError{Field: "city", Message: "must not be empty"}
	}
	if utf8.RuneCountInString(city) > maxCityLen {
		return &ValidationError{Field: "city", Message: fmt.Sprintf("must be at most %d characters", maxCityLen)}
	}

	return nil
}
