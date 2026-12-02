package product

func Initialize(s ProductService) *Handler {
	return NewHandler(s)
}
