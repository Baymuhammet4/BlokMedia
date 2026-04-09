package request

type AllMediaRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}
