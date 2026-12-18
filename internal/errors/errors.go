package errors

import "errors"

var ErrorUserNotFound = errors.New("user not found")
var ErrorInvalidCredentials = errors.New("invalid credentials")
var ErrorUsernameAlreadyExists = errors.New("user with this username already exists")
var ErrorEmailAlreadyExists = errors.New("user with this email already exists")
var ErrorUserUnderage = errors.New("user must be at least 18 years old")
var ErrorRefreshTokenNotFound = errors.New("refresh token not found")

// ErrorInvalidRefreshToken est volontairement générique : elle ne dit pas si le token est inconnu, expiré ou révoqué.
var ErrorInvalidRefreshToken = errors.New("invalid refresh token")
var ErrorInvalidOrExpiredToken = errors.New("invalid or expired token")
var ErrorPasswordTooLong = errors.New("password must not exceed 72 bytes")
var ErrorSamePassword = errors.New("new password must be different from current password")
var ErrorBadGateway = errors.New("upstream service error")
