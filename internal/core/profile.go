package core

// Only fields intended for publication may be included in a review snapshot.
type About struct {
	Status        string   `json:"status,omitempty"`
	Bio           string   `json:"bio,omitempty"`
	Readme        string   `json:"readme,omitempty"`
	Cover         string   `json:"cover,omitempty"`
	Interests     []string `json:"interests,omitempty"`
	Skills        []string `json:"skills,omitempty"`
	Learning      string   `json:"learning,omitempty"`
	Collaboration string   `json:"collaboration,omitempty"`
	Language      string   `json:"language,omitempty"`
	GitHub        string   `json:"github,omitempty"`
	Website       string   `json:"website,omitempty"`
	Other         string   `json:"other,omitempty"`
}
type ProfileVisibility struct {
	ShowLinks        bool     `json:"showLinks"`
	Pin              string   `json:"pin"` // First entry, for older clients.
	Pins             []string `json:"pins,omitempty"`
	ShowLevel        bool     `json:"showLevel"`
	ShowStreak       bool     `json:"showStreak"`
	ShowCertificates bool     `json:"showCertificates"`
}
type ProfileAward struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Certificate string `json:"certificate"`
	AwardedOn   int64  `json:"awarded_on"`
}
type CommunityProfile struct {
	About        About             `json:"about"`
	Pending      *About            `json:"pending,omitempty"`
	Visibility   ProfileVisibility `json:"visibility"`
	Level        int               `json:"level,omitempty"`
	Trophy       int               `json:"trophy,omitempty"`
	Certificates []ProfileAward    `json:"certificates,omitempty"`
}
