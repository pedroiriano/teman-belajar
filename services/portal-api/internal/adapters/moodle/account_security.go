package moodle

import (
	"context"
	"net/url"
)

func (c *Client) RevokeAccountSessions(ctx context.Context, subject, username string) error {
	params := url.Values{"subject": {subject}, "username": {username}}
	var result struct {
		Revoked bool `json:"revoked"`
	}
	return c.callWS(ctx, "local_temanbelajar_revoke_user_sessions", params, &result)
}
