package http

type Generate1Request struct {
	NotificationType string `json:"notification_type"`
	Text             string `json:"text"`
	UserId           int    `json:"user_id"`
}

type GenerateNRequest struct {
	NotificationTypes []string `json:"notification_types"`
	Number            int      `json:"number"`
	UserIds           []int    `json:"user_ids"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type UpdateProfileRequest struct {
	Email          string   `json:"email"`
	FirstName      string   `json:"first_name"`
	LastName       string   `json:"last_name"`
	ImportantTypes []string `json:"important_types"`
}

type Login2FARequest struct {
	TempToken string `json:"temp_token"`
	Code      string `json:"code"`
}

type Enable2FARequest struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}
type Disable2FARequest struct {
	Code string `json:"code"`
}

type ExtensionNotifications struct {
	CreatedAt string `json:"created_at"`
	Author    string `json:"author"`
	Payload   string `json:"payload"`
}

type ExtensionNotificationsRequest struct {
	Notifications []ExtensionNotifications `json:"notifications"`
}

type ImportantTypesRequest struct {
	ImportantTypes []string `json:"important_types"`
}
