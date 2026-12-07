package sleeper

import (
	"context"
	"fmt"
)

const (
	avatarBaseURL string = "https://sleepercdn.com/avatars"
)

// Get the user's avatar picture.
// (GET `https://sleepercdn.com/avatars/<avatarID>`)
func (c *Client) GetAvatar(ctx context.Context, avatarID string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.avatarURL, avatarID)
	return c.getRequest(ctx, url)
}

// Get the user's avatar picture thumbnail.
// (GET `https://sleepercdn.com/avatars/thumbs/<avatarID>`)
func (c *Client) GetAvatarThumbnail(ctx context.Context, avatarID string) ([]byte, error) {
	url := fmt.Sprintf("%s/thumbs/%s", c.avatarURL, avatarID)
	return c.getRequest(ctx, url)
}
