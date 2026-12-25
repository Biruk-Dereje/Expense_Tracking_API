package request

type CreateLibraryRequest struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type UpdateLibraryRequest struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}
