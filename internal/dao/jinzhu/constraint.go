//go:build constraint

package jinzhu

import (
	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

var (
	_ core.CommentService       = (*commentSrv)(nil)
	_ core.CommentManageService = (*commentManageSrv)(nil)

	_ core.FollowingManageService = (*followingManageSrv)(nil)

	_ core.MessageService  = (*messageSrv)(nil)
	_ core.SecurityService = (*securitySrv)(nil)

	_ core.TopicService = (*topicSrv)(nil)

	_ core.TweetService       = (*tweetSrv)(nil)
	_ core.TweetManageService = (*tweetManageSrv)(nil)
	_ core.TweetHelpService   = (*tweetHelpSrv)(nil)

	_ core.UserManageService = (*userManageSrv)(nil)

	_ core.DataService = (*dataSrv)(nil)
	_ core.VersionInfo = (*dataSrv)(nil)
)
