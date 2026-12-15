package web

import (
	"html"
	"strings"
	"unicode"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/textcontent"
	"github.com/sirupsen/logrus"
)

func validateTextFormatting(texts ...string) error {
	for _, text := range texts {
		if strings.ContainsRune(text, 0) || textcontent.HasUnsafeDirection(text) {
			return web.ErrUnsupportedTextFormatting
		}
	}
	return nil
}

func requireVisibleText(text string) error {
	if err := validateTextFormatting(text); err != nil {
		return err
	}
	if !textcontent.HasVisibleText(text) {
		return web.ErrPostContentsEmpty
	}
	return nil
}

func requireVisibleRenderedText(text string) error {
	// Inspect both spellings without modifying the source stored for rendering.
	if err := validateTextFormatting(text); err != nil {
		return err
	}
	return requireVisibleText(html.UnescapeString(text))
}

func validateSingleLineText(text string) error {
	if strings.ContainsFunc(text, func(ch rune) bool {
		return unicode.IsControl(ch) || ch == '\u2028' || ch == '\u2029'
	}) {
		return web.ErrUnsupportedTextFormatting
	}
	return validateTextFormatting(text)
}

func requireVisibleName(text string) error {
	if err := validateSingleLineText(text); err != nil {
		return err
	}
	if !textcontent.HasVisibleText(text) {
		return web.ErrPostContentsEmpty
	}
	return nil
}

func supportedContentBlock(kind ms.PostContentT) bool {
	switch kind {
	case ms.ContentTypeTitle, ms.ContentTypeText, ms.ContentTypeImage, ms.ContentTypeVideo,
		ms.ContentTypeAudio, ms.ContentTypeLink, ms.ContentTypeAttachment,
		ms.ContentTypeChargeAttachment, ms.ContentTypeMarkdown:
		return true
	default:
		return false
	}
}

func validateContentBlocks(contents []*web.PostContentItem) error {
	nonempty := false
	for _, item := range contents {
		if item == nil {
			continue
		}
		if err := validateTextFormatting(item.Content); err != nil {
			return err
		}
		visibleText := item.Content
		switch item.Type {
		case ms.ContentTypeTitle, ms.ContentTypeText, ms.ContentTypeMarkdown:
			// DOMParser-backed post text and Markdown-it both decode entities.
			visibleText = html.UnescapeString(visibleText)
		}
		if item.Type == ms.ContentTypeTitle {
			if err := validateSingleLineText(visibleText); err != nil {
				return err
			}
		} else if visibleText != item.Content {
			if err := validateTextFormatting(visibleText); err != nil {
				return err
			}
		}
		if supportedContentBlock(item.Type) && textcontent.HasVisibleText(visibleText) {
			nonempty = true
		}
	}
	if !nonempty {
		return web.ErrPostContentsEmpty
	}
	return nil
}

func checkedDiscussionContents(attachments core.AttachmentCheckService, contents []*web.PostContentItem) ([]*web.PostContentItem, error) {
	checked := make([]*web.PostContentItem, 0, len(contents))
	for _, item := range contents {
		if item == nil || !supportedContentBlock(item.Type) {
			continue
		}
		if err := item.Check(attachments); err != nil {
			logrus.Infof("discussion content reference validation failed: %s", err)
			continue
		}
		checked = append(checked, item)
	}
	// A rejected attachment or link cannot satisfy the nonempty-content check.
	return checked, validateContentBlocks(checked)
}
