// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package search

import (
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/meilisearch/meilisearch-go"
	"github.com/sirupsen/logrus"
)

func meiliSettings() *meilisearch.Settings {
	return &meilisearch.Settings{
		SearchableAttributes: []string{"content", "tags"},
		SortableAttributes:   []string{"is_top", "latest_replied_on"},
		FilterableAttributes: []string{"tags", "visibility", "user_id", "audit_status"},
	}
}

func hasAttributes(current, expected []string) bool {
	present := make(map[string]bool, len(current))
	for _, attribute := range current {
		present[attribute] = true
	}
	for _, attribute := range expected {
		if !present[attribute] {
			return false
		}
	}
	return true
}

func NewMeiliTweetSearchService() (core.TweetSearchService, core.VersionInfo) {
	s := conf.MeiliSetting
	client := meilisearch.NewClient(meilisearch.ClientConfig{
		Host:   s.Endpoint(),
		APIKey: s.ApiKey,
	})
	index := client.Index(s.Index)
	settings := meiliSettings()

	if _, err := index.FetchInfo(); err != nil {
		logrus.Debugf("create meili index because fetch index info error: %v", err)
		if _, err := client.CreateIndex(&meilisearch.IndexConfig{
			Uid:        s.Index,
			PrimaryKey: "id",
		}); err == nil {
			if _, err = index.UpdateSettings(settings); err != nil {
				logrus.Errorf("update meili settings error: %s", err)
			}
		} else {
			logrus.Errorf("create meili index error: %s", err)
		}
	} else if current, err := index.GetSettings(); err != nil {
		logrus.Errorf("get meili settings error: %s", err)
	} else if !hasAttributes(current.FilterableAttributes, settings.FilterableAttributes) ||
		!hasAttributes(current.SearchableAttributes, settings.SearchableAttributes) ||
		!hasAttributes(current.SortableAttributes, settings.SortableAttributes) {
		// Upgrade indexes created before audit_status became a filterable attribute.
		if _, err = index.UpdateSettings(settings); err != nil {
			logrus.Errorf("update meili settings error: %s", err)
		} else {
			logrus.Warn("meili settings upgraded with audit_status filter; run SyncSearchIndex to reindex existing posts and remove stale documents")
		}
	}

	mts := &meiliTweetSearchServant{
		client:       client,
		index:        index,
		publicFilter: fmt.Sprintf("visibility=%d", core.PostVisitPublic),
		topicSearch:  &sqlTweetSearchServant{db: conf.MustGormDB()},
	}
	return mts, mts
}

// NewSqlTweetSearchService SQL 直查搜索（无外部搜索引擎时的默认回退实现）
func NewSqlTweetSearchService() (core.TweetSearchService, core.VersionInfo) {
	sts := &sqlTweetSearchServant{
		db: conf.MustGormDB(),
	}
	return sts, sts
}

func NewBridgeTweetSearchService(ts core.TweetSearchService) core.TweetSearchService {
	capacity := conf.TweetSearchSetting.MaxUpdateQPS
	if capacity < 10 {
		capacity = 10
	} else if capacity > 10000 {
		capacity = 10000
	}
	bts := &bridgeTweetSearchServant{
		ts:               ts,
		updateDocsCh:     make(chan *documents, capacity),
		updateDocsTempCh: make(chan *documents, 100),
	}

	numWorker := conf.TweetSearchSetting.MinWorker
	if numWorker < 5 {
		numWorker = 5
	} else if numWorker > 1000 {
		numWorker = 1000
	}
	logrus.Debugf("use %d backend worker to update documents to search engine", numWorker)
	// 启动文档更新器
	for ; numWorker > 0; numWorker-- {
		go bts.startUpdateDocs()
	}

	return bts
}
