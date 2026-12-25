package entity

type Library struct{
	ID string `json:"id"`
	Name string `json:"name"`
	Category string `json:"category"`
	Is_Deleted bool `json:"is_deleted"`
	
}