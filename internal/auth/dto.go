package auth

type loginInput struct {
	Username *string `json:"username"`
	Password *string `json:"password"`
}

type registerInput struct {
	Name     *string `json:"name"`
	Username *string `json:"username"`
	Password *string `json:"password"`
}

type refreshInput struct {
	RefreshToken *string `json:"refreshToken"`
}

type changeMyPasswordInput struct {
	CurrentPassword *string `json:"currentPassword"`
	NewPassword     *string `json:"newPassword"`
}

type changePasswordData struct {
	NewPassword *string `json:"newPassword"`
}

type changePasswordInput struct {
	Where *struct {
		ID *string `json:"id"`
	} `json:"where"`
	Data *changePasswordData `json:"data"`
}
