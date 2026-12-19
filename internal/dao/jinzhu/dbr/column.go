package dbr

const (
	ColumnArticle                  = "article"
	ColumnCollection               = "collection"
	ReviewColumn                   = "column"
	ReviewColumnComment            = "column_comment"
	ColumnWithdrawn     PostAuditT = 3
)

// Column holds only the approved public content. Submissions never overwrite it.
type Column struct {
	Category string `json:"category"`
	*Model
	UserID             int64             `json:"user_id"`
	Kind               string            `json:"kind"`
	Title              string            `json:"title"`
	Summary            string            `json:"summary"`
	Body               string            `json:"body"`
	Cover              string            `json:"cover"`
	Attachments        []*ColumnContent  `gorm:"serializer:json;type:jsonb" json:"attachments"`
	Tags               []string          `gorm:"serializer:json;type:jsonb;not null;default:'[]'" json:"tags"`
	PublishedOn        int64             `json:"published_on"`
	UpdatedOn          int64             `json:"updated_on"`
	PublicSubmissionID int64             `json:"public_submission_id"`
	SubmissionID       int64             `json:"submission_id"`
	Official           bool              `json:"official"`
	Locked             bool              `json:"locked"`
	Blocked            bool              `json:"blocked"`
	Curated            bool              `json:"curated"`
	AdminDeletedBy     int64             `json:"admin_deleted_by,omitempty"`
	AdminDeletedOn     int64             `json:"admin_deleted_on,omitempty"`
	AdminDeleteReason  string            `json:"admin_delete_reason,omitempty"`
	RecreatedFromID    int64             `json:"-"`
	User               *UserFormated     `gorm:"-" json:"user,omitempty"`
	Submission         *ColumnSubmission `gorm:"-" json:"submission,omitempty"`
}

type ColumnSubmission struct {
	Category string `json:"category"`
	*Model
	ColumnID    int64            `json:"column_id"`
	UserID      int64            `json:"user_id"`
	Title       string           `json:"title"`
	Summary     string           `json:"summary"`
	Body        string           `json:"body"`
	Cover       string           `json:"cover"`
	Attachments []*ColumnContent `gorm:"serializer:json;type:jsonb" json:"attachments"`
	Tags        []string         `gorm:"serializer:json;type:jsonb;not null;default:'[]'" json:"tags"`
	AuditStatus PostAuditT       `json:"audit_status"`
	Reason      string           `json:"reason"`
}

type ColumnContent struct {
	Content string       `json:"content"`
	Type    PostContentT `json:"type"`
	Sort    int64        `json:"sort"`
}

type ColumnEntry struct {
	CollectionID int64 `gorm:"primaryKey" json:"collection_id"`
	ArticleID    int64 `gorm:"primaryKey" json:"article_id"`
	Position     int   `json:"position"`
}

// A parent_id of zero denotes a top-level comment. Replies remain flat.
type ColumnComment struct {
	*Model
	ColumnID    int64            `json:"column_id"`
	ParentID    int64            `json:"parent_id"`
	UserID      int64            `json:"user_id"`
	AtUserID    int64            `json:"at_user_id"`
	Content     string           `json:"content"`
	Contents    []*ColumnContent `gorm:"serializer:json;type:jsonb" json:"contents"`
	Mentions    []string         `gorm:"serializer:json;type:jsonb" json:"-"`
	IPLoc       string           `json:"ip_loc"`
	AuditStatus PostAuditT       `json:"audit_status"`
	Reason      string           `json:"reason"`
	Featured    bool             `json:"featured"`
	Likes       int64            `json:"likes"`
	Dislikes    int64            `json:"-"`
	User        *UserFormated    `gorm:"-" json:"user,omitempty"`
	AtUser      *UserFormated    `gorm:"-" json:"at_user,omitempty"`
	Reaction    int              `gorm:"-" json:"reaction"`
	Replies     []*ColumnComment `gorm:"-" json:"replies"`
}

type ColumnReaction struct {
	CommentID int64 `gorm:"primaryKey"`
	UserID    int64 `gorm:"primaryKey"`
	Value     int
}

// Column rows and their submissions/comments are handed to clients without a
// Format() step, so object keys must be expanded here (#227). ObjectURL leaves
// external links and already-expanded URLs untouched, and isMediaContentType
// keeps text rows (comment bodies) from being rewritten.
func formatColumnContents(items []*ColumnContent) {
	for _, item := range items {
		if item != nil && isMediaContentType(item.Type) {
			item.Content = ObjectURL(item.Content)
		}
	}
}

// FormatColumn expands object keys on a column before it is returned to a client.
func FormatColumn(row *Column) *Column {
	if row == nil {
		return nil
	}
	row.Cover = ObjectURL(row.Cover)
	formatColumnContents(row.Attachments)
	FormatColumnSubmission(row.Submission)
	return row
}

// FormatColumnSubmission expands object keys on a submission snapshot.
func FormatColumnSubmission(s *ColumnSubmission) *ColumnSubmission {
	if s == nil {
		return nil
	}
	s.Cover = ObjectURL(s.Cover)
	formatColumnContents(s.Attachments)
	return s
}

// FormatColumnComment expands object keys on a column comment's media.
func FormatColumnComment(c *ColumnComment) *ColumnComment {
	if c == nil {
		return nil
	}
	formatColumnContents(c.Contents)
	for _, reply := range c.Replies {
		FormatColumnComment(reply)
	}
	return c
}
