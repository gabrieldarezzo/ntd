package dtos

// CategoryDTO is the outbound representation of a Category record.
type CategoryDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
