package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const customUIBodyLimit = 4096

var customUIHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type customUIConfig struct {
	Version      int    `json:"version"`
	AccentLight  string `json:"accentLight,omitempty"`
	AccentDark   string `json:"accentDark,omitempty"`
	ContentWidth string `json:"contentWidth,omitempty"`
	Density      string `json:"density,omitempty"`
	Radius       string `json:"radius,omitempty"`
	SurfaceStyle string `json:"surfaceStyle,omitempty"`
}

type customUIPreference struct {
	Config *customUIConfig `json:"config"`
	Shared bool            `json:"shared"`
}

func (value *customUIConfig) valid() bool {
	return value.Version == 1 &&
		(value.AccentLight == "" || customUIHexColor.MatchString(value.AccentLight)) &&
		(value.AccentDark == "" || customUIHexColor.MatchString(value.AccentDark)) &&
		slices.Contains([]string{"", "narrow", "standard", "wide"}, value.ContentWidth) &&
		slices.Contains([]string{"", "compact", "comfortable"}, value.Density) &&
		slices.Contains([]string{"", "sharp", "soft", "rounded"}, value.Radius) &&
		(value.SurfaceStyle == "" || value.SurfaceStyle == "paper")
}

func getCustomUIPreference(query *gorm.DB) (customUIPreference, error) {
	var row struct {
		Config []byte
		Shared bool
	}
	err := query.Select("p_user_ui_preference.config", "p_user_ui_preference.shared").Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return customUIPreference{}, nil
	}
	if err != nil {
		return customUIPreference{}, xerror.ServerError
	}
	var config customUIConfig
	if json.Unmarshal(row.Config, &config) != nil || !config.valid() {
		return customUIPreference{}, xerror.ServerError
	}
	return customUIPreference{Config: &config, Shared: row.Shared}, nil
}

func registerCustomUI(e *gin.Engine, db *gorm.DB) {
	owner := e.Group("/v1/user/ui-config", chain.JWT(), chain.Authorize())
	owner.GET("", securityHandler(func(c *gin.Context) (any, error) {
		query := db.WithContext(c.Request.Context()).Table("p_user_ui_preference").Where("user_id = ?", currentSecurityUser(c).ID)
		return getCustomUIPreference(query)
	}))
	owner.PUT("", securityHandler(func(c *gin.Context) (any, error) {
		decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, customUIBodyLimit))
		decoder.DisallowUnknownFields()
		var input struct {
			Config json.RawMessage `json:"config"`
			Shared bool            `json:"shared"`
		}
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || len(input.Config) == 0 {
			return nil, xerror.InvalidParams
		}
		uid := currentSecurityUser(c).ID
		tx := db.WithContext(c.Request.Context())
		if string(input.Config) == "null" {
			if tx.Exec("DELETE FROM p_user_ui_preference WHERE user_id = ?", uid).Error != nil {
				return nil, xerror.ServerError
			}
			return customUIPreference{}, nil
		}
		var config customUIConfig
		configDecoder := json.NewDecoder(strings.NewReader(string(input.Config)))
		configDecoder.DisallowUnknownFields()
		if configDecoder.Decode(&config) != nil || !config.valid() {
			return nil, xerror.InvalidParams
		}
		value, err := json.Marshal(&config)
		if err != nil {
			return nil, xerror.ServerError
		}
		if tx.Exec(`INSERT INTO p_user_ui_preference (user_id, config, shared) VALUES (?, ?::jsonb, ?)
			ON CONFLICT (user_id) DO UPDATE SET config = EXCLUDED.config, shared = EXCLUDED.shared`, uid, string(value), input.Shared).Error != nil {
			return nil, xerror.ServerError
		}
		return customUIPreference{Config: &config, Shared: input.Shared}, nil
	}))
	e.GET("/v1/user/ui-config/shared", chain.JwtLoose(), chain.Authorize(), securityHandler(func(c *gin.Context) (any, error) {
		username := strings.TrimSpace(c.Query("username"))
		if username == "" || len(username) > 48 {
			return nil, xerror.InvalidParams
		}
		query := db.WithContext(c.Request.Context()).Table("p_user_ui_preference").
			Joins("JOIN p_user ON p_user.id = p_user_ui_preference.user_id").
			Where("p_user_ui_preference.shared AND p_user.username = ? AND p_user.status = ? AND p_user.is_del = 0", username, ms.UserStatusNormal)
		return getCustomUIPreference(query)
	}))
}
