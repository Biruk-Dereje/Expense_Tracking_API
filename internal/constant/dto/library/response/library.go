package response

type LibraryResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	IsDeleted bool   `json:"is_deleted"`
}
