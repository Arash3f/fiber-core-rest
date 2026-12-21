package user

type deleteSuccess struct {
	Success bool `json:"success"`
}

type createInput struct {
	Name     *string `json:"name"`
	Username *string `json:"username"`
	Password *string `json:"password"`
	Role     *string `json:"role"`
}

type updateMeInput struct {
	Name     *string `json:"name"`
	Username *string `json:"username"`
}

type idInput struct {
	ID *string `json:"id"`
}

type updateDataInput struct {
	Username *string `json:"username"`
	Active   *bool   `json:"active"`
	Role     *string `json:"role"`
	Name     *string `json:"name"`
}

type updateUserInput struct {
	Where *idInput         `json:"where"`
	Data  *updateDataInput `json:"data"`
}
