package dto

type UpdateProfileInput struct {
	Name      string `json:"name" binding:"omitempty,min=2,max=120"`
	Phone     string `json:"phone" binding:"omitempty,max=30"`
	AvatarURL string `json:"avatar_url" binding:"omitempty,url,max=500"`
}
