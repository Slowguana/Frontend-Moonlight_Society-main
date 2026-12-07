package request

type RegistrationRequest struct {
	TargetUID string `json:"target_uid" binding:"required"`
}
