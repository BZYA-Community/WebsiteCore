package web

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

const uiBundleCSP = "sandbox allow-scripts; default-src 'none'; script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; " +
	"media-src 'self' data: blob:; connect-src 'none'; frame-src 'none'; worker-src 'none'; " +
	"object-src 'none'; form-action 'none'; base-uri 'none'; frame-ancestors 'self'"

var (
	uiBundleIDPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]{32}$`)
	uiBundleOriginHost = regexp.MustCompile(`^(?:[A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(?::[0-9]{1,5})?$`)
)

type uiBundleMetadata struct {
	ID          string `json:"id"`
	Bytes       int    `json:"bytes"`
	Files       int    `json:"files"`
	DefaultHome bool   `json:"default_home"`
}

type uiBundleResponse struct {
	Bundle *uiBundleMetadata `json:"bundle"`
}

type uiBundleService struct {
	db       *gorm.DB
	csp      string
	inflight chan struct{}
}

func registerUIBundle(e *gin.Engine, db *gorm.DB, frontendOrigins []string) {
	s := &uiBundleService{
		// SQL logging of uploaded content or opaque read keys would disclose user data.
		db:  db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}),
		csp: uiBundleContentSecurityPolicy(frontendOrigins), inflight: make(chan struct{}, 2),
	}
	owner := e.Group("/v1/user/ui-bundle", chain.JWT(), chain.Authorize())
	owner.GET("", securityHandler(s.ownerBundle))
	owner.PUT("", s.upload)
	owner.PUT("/preference", securityHandler(s.savePreference))
	owner.DELETE("", securityHandler(s.deleteBundle))
	e.GET(conf.UIBundleAssetPath+":id/*asset", s.serveAsset)
	e.HEAD(conf.UIBundleAssetPath+":id/*asset", s.serveAsset)
}

func findUIBundle(db *gorm.DB, owner int64) (uiBundleResponse, error) {
	var bundle uiBundleMetadata
	err := db.Table("p_user_ui_bundle").Where("user_id = ?", owner).Take(&bundle).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return uiBundleResponse{}, nil
	}
	if err != nil {
		return uiBundleResponse{}, xerror.ServerError
	}
	return uiBundleResponse{Bundle: &bundle}, nil
}

func (s *uiBundleService) ownerBundle(c *gin.Context) (any, error) {
	return findUIBundle(s.db.WithContext(c.Request.Context()), currentSecurityUser(c).ID)
}

func (s *uiBundleService) upload(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	response := app.NewResponse(c)
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || contentType != "application/zip" {
		response.ToErrorResponse(xerror.InvalidParams)
		return
	}
	if c.Request.ContentLength > uiBundleZipMax {
		uiBundleTooLarge(c)
		return
	}
	select {
	case s.inflight <- struct{}{}:
		defer func() { <-s.inflight }()
	default:
		response.ToErrorResponse(xerror.TooManyRequests)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, uiBundleZipMax))
	if err != nil {
		if _, exceeded := errors.AsType[*http.MaxBytesError](err); exceeded {
			uiBundleTooLarge(c)
		} else {
			response.ToErrorResponse(xerror.InvalidParams)
		}
		return
	}
	assets, size, err := parseUIBundleZip(c.Request.Context(), body)
	if err != nil {
		response.ToErrorResponse(xerror.InvalidParams)
		return
	}
	var entropy [24]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		response.ToErrorResponse(xerror.ServerError)
		return
	}
	metadata := uiBundleMetadata{
		ID: base64.RawURLEncoding.EncodeToString(entropy[:]), Bytes: size, Files: len(assets),
	}
	for index := range assets {
		assets[index].BundleID = metadata.ID
	}
	err = s.withOwnerTransaction(c, func(tx *gorm.DB, owner int64) error {
		existing, err := findUIBundle(tx, owner)
		if err != nil {
			return err
		}
		if existing.Bundle != nil {
			metadata.DefaultHome = existing.Bundle.DefaultHome
			if err := tx.Exec("DELETE FROM p_user_ui_bundle WHERE user_id = ?", owner).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(`INSERT INTO p_user_ui_bundle (user_id, id, bytes, files, default_home)
			VALUES (?, ?, ?, ?, ?)`, owner, metadata.ID, metadata.Bytes, metadata.Files, metadata.DefaultHome).Error; err != nil {
			return err
		}
		return tx.Table("p_user_ui_bundle_asset").CreateInBatches(assets, 16).Error
	})
	if err != nil {
		response.ToErrorResponse(xerror.ServerError)
		return
	}
	response.ToResponse(uiBundleResponse{Bundle: &metadata})
}

func uiBundleTooLarge(c *gin.Context) {
	c.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": xerror.InvalidParams.StatusCode(), "msg": xerror.InvalidParams.Msg()})
}

func (s *uiBundleService) withOwnerTransaction(c *gin.Context, operation func(*gorm.DB, int64) error) error {
	owner := currentSecurityUser(c).ID
	return s.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		// Bundle changes are serialized for this account across backend processes.
		var row struct{ ID int64 }
		err := tx.Table("p_user").Select("id").Where("id = ? AND status = ? AND is_del = 0", owner, ms.UserStatusNormal).
			Clauses(clause.Locking{Strength: "UPDATE"}).Take(&row).Error
		if err != nil {
			return err
		}
		return operation(tx, owner)
	})
}

func (s *uiBundleService) savePreference(c *gin.Context) (any, error) {
	request := struct {
		DefaultHome *bool `json:"default_home"`
	}{}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || request.DefaultHome == nil {
		return nil, xerror.InvalidParams
	}
	var result uiBundleResponse
	err := s.withOwnerTransaction(c, func(tx *gorm.DB, owner int64) error {
		if err := tx.Exec("UPDATE p_user_ui_bundle SET default_home = ? WHERE user_id = ?", *request.DefaultHome, owner).Error; err != nil {
			return err
		}
		var err error
		result, err = findUIBundle(tx, owner)
		return err
	})
	if err != nil {
		return nil, xerror.ServerError
	}
	return result, nil
}

func (s *uiBundleService) deleteBundle(c *gin.Context) (any, error) {
	err := s.withOwnerTransaction(c, func(tx *gorm.DB, owner int64) error {
		return tx.Exec("DELETE FROM p_user_ui_bundle WHERE user_id = ?", owner).Error
	})
	if err != nil {
		return nil, xerror.ServerError
	}
	return uiBundleResponse{}, nil
}

func uiBundleContentSecurityPolicy(origins []string) string {
	policy := uiBundleCSP
	for _, input := range origins {
		origin := strings.TrimSpace(input)
		parsed, err := url.Parse(origin)
		if err != nil || !uiBundleOriginHost.MatchString(parsed.Host) || parsed.User != nil ||
			parsed.Path != "" || parsed.RawQuery != "" || parsed.ForceQuery || strings.Contains(origin, "#") {
			continue
		}
		host := parsed.Hostname()
		if parsed.Scheme != "https" && (parsed.Scheme != "http" || host != "localhost" && host != "127.0.0.1" && host != "::1") {
			continue
		}
		if port := parsed.Port(); port != "" {
			number, err := strconv.Atoi(port)
			if err != nil || number < 1 || number > 65535 {
				continue
			}
		}
		policy += " " + parsed.Scheme + "://" + parsed.Host
	}
	return policy
}

func (s *uiBundleService) serveAsset(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Security-Policy", s.csp)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")
	id := c.Param("id")
	asset := strings.TrimPrefix(c.Param("asset"), "/")
	contentType := uiBundleContentType(asset)
	if !uiBundleIDPattern.MatchString(id) || !validUIBundlePath(asset) || contentType == "" {
		c.Status(http.StatusNotFound)
		return
	}
	query := s.db.WithContext(c.Request.Context()).Table("p_user_ui_bundle_asset AS asset").
		Joins("JOIN p_user_ui_bundle AS bundle ON bundle.id = asset.bundle_id").
		Joins("JOIN p_user AS owner ON owner.id = bundle.user_id").
		Where("asset.bundle_id = ? AND asset.path = ? AND owner.status = ? AND owner.is_del = 0", id, asset, ms.UserStatusNormal)
	if c.Request.Method == http.MethodHead {
		var result struct{ Size int }
		if err := query.Select("octet_length(asset.content) AS size").Take(&result).Error; err != nil {
			uiBundleAssetError(c, err)
			return
		}
		c.Header("Content-Type", contentType)
		c.Header("Content-Length", strconv.Itoa(result.Size))
		c.Status(http.StatusOK)
		return
	}
	var result struct{ Content []byte }
	if err := query.Select("asset.content").Take(&result).Error; err != nil {
		uiBundleAssetError(c, err)
		return
	}
	c.Data(http.StatusOK, contentType, result.Content)
}

func uiBundleAssetError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.Status(http.StatusNotFound)
	} else {
		c.Status(http.StatusInternalServerError)
	}
}
