package service

import "context"

type InternalClient interface {
	NotifyMarketplaceAccountDeleted(ctx context.Context, userID string, deleteAgents bool) error
	NotifySocialAccountDeleted(ctx context.Context, userID string) error
}
