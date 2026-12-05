package http

import (
	"net/http"
	"time"

	"github.com/Timur1414/Smart-Catch-Up/internal/app/api_gateway/domain"
	"github.com/Timur1414/Smart-Catch-Up/pkg/web_helpers"
)

type LoginSuccessResponse web_helpers.UuidResponse

func NewLoginSuccessResponse(requestId string) LoginSuccessResponse {
	return LoginSuccessResponse{
		SimpleResponse: web_helpers.SimpleResponse{
			Code:    http.StatusOK,
			Message: "Ok",
		},
		RequestId: requestId,
	}
}

type LoginErrorResponse web_helpers.ValidationErrorResponse

func NewLoginErrorResponse(requestId string, code int, message string, errors []web_helpers.ValidationError) LoginErrorResponse {
	return LoginErrorResponse{
		UuidResponse: web_helpers.NewUuidResponse(code, message, requestId),
		Errors:       errors,
	}
}

type RegisterSuccessResponse web_helpers.UuidResponse

func NewRegisterSuccessResponse(requestId string) RegisterSuccessResponse {
	return RegisterSuccessResponse{
		SimpleResponse: web_helpers.SimpleResponse{
			Code:    http.StatusOK,
			Message: "Ok",
		},
		RequestId: requestId,
	}
}

type RegisterErrorResponse web_helpers.ValidationErrorResponse

func NewRegisterErrorResponse(requestId string, code int, message string, errors []web_helpers.ValidationError) RegisterErrorResponse {
	return RegisterErrorResponse{
		UuidResponse: web_helpers.NewUuidResponse(code, message, requestId),
		Errors:       errors,
	}
}

type LogoutSuccessResponse web_helpers.UuidResponse

func NewLogoutSuccessResponse(requestId string) LogoutSuccessResponse {
	return LogoutSuccessResponse{
		SimpleResponse: web_helpers.SimpleResponse{
			Code:    http.StatusOK,
			Message: "Ok",
		},
		RequestId: requestId,
	}
}

type UserResponse struct {
	web_helpers.UuidResponse
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"created_at"`
	AvatarUrl  string    `json:"avatar_url"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	IsStaff    bool      `json:"is_staff"`
	Enabled2FA bool      `json:"enabled_2fa"`
	Important  []string  `json:"important"`
}

func NewUserResponse(requestId string, user domain.User, settings domain.Settings) UserResponse {
	return UserResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		Email:        user.Email,
		CreatedAt:    user.CreatedAt,
		AvatarUrl:    settings.AvatarUrl,
		FirstName:    settings.FirstName,
		LastName:     settings.LastName,
		IsStaff:      user.IsStaff,
		Enabled2FA:   user.Enabled2FA,
		Important:    settings.Important,
	}
}

type ShortUserResponse struct {
	Id       int    `json:"id"`
	FullName string `json:"full_name"`
}

func NewShortUserResponse(user domain.User, settings domain.Settings) ShortUserResponse {
	return ShortUserResponse{
		Id:       user.Id,
		FullName: settings.FirstName + " " + settings.LastName,
	}
}

type UpdateProfileResponse UserResponse

func NewUpdateProfileResponse(requestId string, code int, message string, user domain.User, settings domain.Settings) UpdateProfileResponse {
	return UpdateProfileResponse{
		UuidResponse: web_helpers.NewUuidResponse(code, message, requestId),
		Email:        user.Email,
		CreatedAt:    user.CreatedAt,
		AvatarUrl:    settings.AvatarUrl,
		FirstName:    settings.FirstName,
		LastName:     settings.LastName,
		IsStaff:      user.IsStaff,
	}
}

type UserRoleResponse struct {
	web_helpers.UuidResponse
	IsStaff bool `json:"is_staff"`
}

func NewUserRoleResponse(requestId string, user domain.User) UserRoleResponse {
	return UserRoleResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		IsStaff:      user.IsStaff,
	}
}

type ImportantNotificationResponse struct {
	Notification string    `json:"notification"`
	Timestamp    time.Time `json:"timestamp"`
}

func NewImportantNotificationResponse(notification domain.BlockPart) ImportantNotificationResponse {
	return ImportantNotificationResponse{
		Notification: notification.Text,
		Timestamp:    notification.Start,
	}
}

type NotificationCategoryResponse struct {
	CategoryType string `json:"category_type"`
	Text         string `json:"text"`
	Rank         int    `json:"rank"`
}

func NewNotificationCategoryResponse(notificationCategory domain.BlockPart) NotificationCategoryResponse {
	return NotificationCategoryResponse{
		CategoryType: notificationCategory.ClusterType,
		Text:         notificationCategory.Text,
		Rank:         notificationCategory.Rank,
	}
}

type DigestResponse struct {
	web_helpers.UuidResponse
	CreatedAt  time.Time                       `json:"created_at"`
	Important  []ImportantNotificationResponse `json:"important"`
	Categories []NotificationCategoryResponse  `json:"categories"`
}

func NewDigestResponse(requestId string, digest domain.Digest, importantBlocks []domain.BlockPart, categoriesBlocks []domain.BlockPart) DigestResponse {
	importantResponses := make([]ImportantNotificationResponse, len(importantBlocks))
	for i, blockPart := range importantBlocks {
		importantResponses[i] = NewImportantNotificationResponse(blockPart)
	}
	categoriesResponses := make([]NotificationCategoryResponse, len(categoriesBlocks))
	for i, blockPart := range categoriesBlocks {
		categoriesResponses[i] = NewNotificationCategoryResponse(blockPart)
	}
	return DigestResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		CreatedAt:    digest.UpdatedAt,
		Important:    importantResponses,
		Categories:   categoriesResponses,
	}
}

type NotificationActionResponse struct {
	ActionType   string `json:"action_type"`
	ActionTarget string `json:"action_target"`
}

type NotificationResponse struct {
	Id      int                          `json:"id"`
	Img     string                       `json:"img"`
	Actor   string                       `json:"actor"`
	Date    time.Time                    `json:"date"`
	Payload string                       `json:"payload"`
	Actions []NotificationActionResponse `json:"actions"`
}

type NotificationsResponse struct {
	web_helpers.UuidResponse
	Notifications []NotificationResponse `json:"notifications"`
}

func NewNotificationsResponse(requestId string, notifications []domain.Notification) NotificationsResponse {
	notificationResponses := make([]NotificationResponse, len(notifications))
	for i, notification := range notifications {
		actions := make([]NotificationActionResponse, len(notification.Actions))
		for j, action := range notification.Actions {
			actions[j] = NotificationActionResponse{
				ActionType:   action.ActionType,
				ActionTarget: action.ActionTarget,
			}
		}
		notificationResponses[i] = NotificationResponse{
			Id:      notification.Id,
			Img:     "/avatar/123.png",
			Actor:   notification.ActorName,
			Date:    notification.CreatedAt,
			Payload: notification.Payload,
			Actions: actions,
		}
	}
	return NotificationsResponse{
		UuidResponse:  web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		Notifications: notificationResponses,
	}
}

type AllowedUserIdsResponse struct {
	web_helpers.UuidResponse
	Users []ShortUserResponse `json:"users"`
}

func NewAllowedUserIdsResponse(requestId string, users []domain.User, settings []domain.Settings) AllowedUserIdsResponse {
	usersResponse := make([]ShortUserResponse, len(users))
	for i := range len(users) {
		usersResponse[i] = NewShortUserResponse(users[i], settings[i])
	}
	return AllowedUserIdsResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		Users:        usersResponse,
	}
}

type AllowedNotificationTypesResponse struct {
	web_helpers.UuidResponse
	Types []string `json:"types"`
}

func NewAllowedNotificationTypesResponse(requestId string, types []string) AllowedNotificationTypesResponse {
	return AllowedNotificationTypesResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		Types:        types,
	}
}

type LoginMFAResponse struct {
	web_helpers.UuidResponse
	MFARequired bool   `json:"mfa_required"`
	TempToken   string `json:"temp_token"`
}

func NewLoginMFAResponse(requestId string, token string) LoginMFAResponse {
	return LoginMFAResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "2FA verification required", requestId),
		MFARequired:  true,
		TempToken:    token,
	}
}

type Setup2FAResponse struct {
	web_helpers.UuidResponse
	Secret     string `json:"secret"`
	OtpauthUrl string `json:"otpauth_url"`
}

func NewSetup2FAResponse(requestId string, secret string, otpauthUrl string) Setup2FAResponse {
	return Setup2FAResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		Secret:       secret,
		OtpauthUrl:   otpauthUrl,
	}
}

type Enable2FAResponse struct {
	web_helpers.UuidResponse
	BackupCodes []string `json:"backup_codes"`
}

func NewEnable2FAResponse(requestId string, backupCodes []string) Enable2FAResponse {
	return Enable2FAResponse{
		UuidResponse: web_helpers.NewUuidResponse(http.StatusOK, "2FA successfully enabled", requestId),
		BackupCodes:  backupCodes,
	}
}

type ImportantTypesResponse struct {
	web_helpers.UuidResponse
	ImportantTypes []string `json:"important_types"`
}

func NewImportantTypesResponse(requestId string, importantTypes []string) ImportantTypesResponse {
	return ImportantTypesResponse{
		UuidResponse:   web_helpers.NewUuidResponse(http.StatusOK, "Ok", requestId),
		ImportantTypes: importantTypes,
	}
}
