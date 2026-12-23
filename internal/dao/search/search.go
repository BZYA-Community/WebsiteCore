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

var requiredFilterableAttributes = []string{"tags", "visibility", "user_id", "audit_status"}

func meiliSettings() *meilisearch.Settings {
	return &meilisearch.Settings{
		SearchableAttributes: []string{"content", "tags"},
		SortableAttributes:   []string{"is_top", "latest_replied_on"},
		FilterableAttributes: append([]string(nil), requiredFilterableAttributes...),
	}
}

// mergeFilterableAttributes adds missing required filterable attributes while
// preserving existing/custom entries so upgrades never replace unrelated
// searchable or sortable settings.
func mergeFilterableAttributes(current []string) ([]string, bool) {
	present := make(map[string]bool, len(current))
	merged := append([]string(nil), current...)
	for _, attribute := range current {
		present[attribute] = true
	}
	changed := false
	for _, attribute := range requiredFilterableAttributes {
		if !present[attribute] {
			merged = append(merged, attribute)
			present[attribute] = true
			changed = true
		}
	}
	return merged, changed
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
	} else if filterable, changed := mergeFilterableAttributes(current.FilterableAttributes); changed {
		// Upgrade only filterable attributes added after the index was created;
		// keep operator-customized searchable/sortable settings untouched.
		if _, err = index.UpdateSettings(&meilisearch.Settings{FilterableAttributes: filterable}); err != nil {
			logrus.Errorf("update meili settings error: %s", err)
		} else {
			logrus.Warn("meili filter settings upgraded; run SyncSearchIndex to reindex existing posts and remove stale documents")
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
