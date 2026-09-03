package helper

import (
	"context"

	"github.com/Golang-Training-Team/pkg/common/constant"
)

func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, constant.UserIDContextKey, userID)
}

func WithUserEmail(ctx context.Context, userEmail string) context.Context {
	return context.WithValue(ctx, constant.UserEmailContextKey, userEmail)
}

func WithUserRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(ctx, constant.UserRolesContextKey, roles)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(constant.UserIDContextKey).(string)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func UserEmailFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(constant.UserEmailContextKey).(string)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func UserRolesFromContext(ctx context.Context) ([]string, bool) {
	v, ok := ctx.Value(constant.UserRolesContextKey).([]string)
	return v, ok
}
