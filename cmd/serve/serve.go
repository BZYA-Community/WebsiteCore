// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package serve

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/cmd"
	"github.com/BZYA-Community/WebsiteCore/internal"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/infra/avatar"
	"github.com/BZYA-Community/WebsiteCore/internal/service"
	"github.com/BZYA-Community/WebsiteCore/internal/sitesetting"
	"github.com/BZYA-Community/WebsiteCore/pkg/debug"
	"github.com/BZYA-Community/WebsiteCore/pkg/utils"
	"github.com/BZYA-Community/WebsiteCore/pkg/version"
	"github.com/alimy/tryst/cfg"
	"github.com/fatih/color"
	"github.com/getsentry/sentry-go"
	"github.com/gofrs/uuid/v5"
	"github.com/sirupsen/logrus"
	"github.com/sourcegraph/conc"
	"github.com/spf13/cobra"
	"go.uber.org/automaxprocs/maxprocs"
	"gorm.io/gorm"
)

var (
	noDefaultFeatures bool
	features          []string
)

func init() {
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "start paopao-ce server",
		Long:  "start paopao-ce server",
		Run:   serveRun,
	}

	serveCmd.Flags().BoolVar(&noDefaultFeatures, "no-default-features", false, "whether not use default features")
	serveCmd.Flags().StringSliceVarP(&features, "features", "f", []string{}, "use special features")

	cmd.Register(serveCmd)
}

func deferFn() {
	if cfg.If("Sentry") {
		// Flush buffered events before the program terminates.
		sentry.Flush(2 * time.Second)
	}
	conf.CloseDB()
}

// ensureGhostAvatar 启动时为 Ghost 占位用户(已注销作者)生成本地 identicon 头像,
// 替代旧版外链默认头像(ms 包不能依赖 infra/avatar, 故从 cmd 层注入)。
func ensureGhostAvatar() {
	url, err := avatar.Generate(ms.GhostUserFormated.Username)
	if err != nil {
		logrus.Errorf("generate ghost avatar failure by err: %v", err)
		return
	}
	// avatar.Generate 返回对象键 (#227); GhostUserFormated 已是「已格式化」结构,
	// 没有 Format() 步骤可展开, 因此这里直接展开为可访问地址。
	ms.GhostUserFormated.Avatar = dbr.ObjectURL(url)
}

// ensureOperatorAccount 幂等确保配置的运维账号可用:
// The operator flag is independent of identity groups and owned by deployment config.
func ensureOperatorAccount() {
	op := conf.OperatorSetting
	if op == nil || op.Username == "" {
		return
	}
	db := conf.MustGormDB()
	user := &dbr.User{}
	err := db.Where("username = ?", op.Username).First(user).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			logrus.Errorf("query operator account[%s] failure by err: %v", op.Username, err)
			return
		}
		// 账号不存在: 按配置创建运维账号
		if op.Password == "" {
			logrus.Warnf("operator account[%s] not found and no password configured, skip create", op.Username)
			return
		}
		if utf8.RuneCountInString(op.Password) < 6 || utf8.RuneCountInString(op.Password) > 16 {
			logrus.Errorf("operator account[%s] password invalid(need 6-16 chars), skip create", op.Username)
			return
		}
		salt := uuid.Must(uuid.NewV4()).String()[:8]
		// 默认头像: 本地生成 identicon(与注册流程同源), 生成失败留空,
		// 下次启动走"已存在且头像为空"分支自动补齐
		operatorAvatar, aerr := avatar.Generate(op.Username)
		if aerr != nil {
			logrus.Warnf("generate operator account[%s] avatar failure by err: %v", op.Username, aerr)
		}
		user = &dbr.User{
			Model:      &dbr.Model{},
			Nickname:   op.Username,
			Username:   op.Username,
			Password:   utils.HashPassword(op.Password),
			Salt:       salt,
			Avatar:     operatorAvatar,
			Status:     ms.UserStatusNormal,
			IsOperator: true,
		}
		if err := db.Transaction(func(tx *gorm.DB) error {
			if _, err := user.Create(tx); err != nil {
				return err
			}
			return tx.Create(&dbr.IdentityOperationLog{ActorID: user.ID, UserID: user.ID,
				Action: "operator.bootstrap", Before: "false", After: "true", CreatedOn: time.Now().Unix()}).Error
		}); err != nil {
			logrus.Errorf("create operator account[%s] failure by err: %v", op.Username, err)
			return
		}
		logrus.Infof("create operator account[%s] success", op.Username)
		return
	}

	// 账号已存在: 确保角色/密码与配置一致
	updates := map[string]any{}
	wasOperator := user.IsOperator
	if !user.IsOperator {
		updates["is_operator"] = true
	}
	if op.Password != "" {
		// 密码以配置为准，不一致则重置(bcrypt)
		if !utils.ComparePassword(user.Password, op.Password) {
			if utf8.RuneCountInString(op.Password) < 6 || utf8.RuneCountInString(op.Password) > 16 {
				logrus.Errorf("operator account[%s] password invalid(need 6-16 chars), skip reset", op.Username)
			} else {
				salt := uuid.Must(uuid.NewV4()).String()[:8]
				updates["password"] = utils.HashPassword(op.Password)
				updates["salt"] = salt
			}
		}
	}
	// 头像为空时启动生成补齐(不使用外链默认头像), 已有头像不覆盖
	if user.Avatar == "" {
		if operatorAvatar, aerr := avatar.Generate(op.Username); aerr != nil {
			logrus.Warnf("generate operator account[%s] avatar failure by err: %v", op.Username, aerr)
		} else {
			updates["avatar"] = operatorAvatar
			user.Avatar = operatorAvatar
		}
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(user).Updates(updates).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("user_id = ?", user.ID).Delete(&dbr.UserIdentityGroup{}).Error; err != nil {
			return err
		}
		if !wasOperator {
			return tx.Create(&dbr.IdentityOperationLog{ActorID: user.ID, UserID: user.ID,
				Action: "operator.bootstrap", Before: "false", After: "true", CreatedOn: time.Now().Unix()}).Error
		}
		return nil
	}); err != nil {
		logrus.Errorf("ensure operator account[%s] failure by err: %v", op.Username, err)
		return
	}
	logrus.Infof("ensure independent operator account[%s]", op.Username)
	// 过期该用户缓存，避免旧 gob 数据残留
	ac := cache.NewAppCache()
	ac.Delete(conf.KeyUserInfoById.Get(user.ID),
		conf.KeyUserInfoByName.Get(user.Username),
		conf.KeyUserProfileByName.Get(user.Username))
}

func serveRun(_cmd *cobra.Command, _args []string) {
	utils.PrintHelloBanner(version.VersionInfo())

	// set maxprocs automatic
	maxprocs.Set(maxprocs.Logger(log.Printf))

	// initial configure
	if err := conf.Initial(features, noDefaultFeatures); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// 数据库/缓存初始化失败同样由 cmd 层处理（库代码只返回 error，不再 log.Fatalf）
	if _, err := conf.GormDB(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := conf.RedisClient(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if cfg.If("loggerOtlp") {
		shutdownFn, _ := conf.InitTelemetry()
		defer shutdownFn()
	}
	internal.Initial()
	sitesetting.Bootstrap(_cmd.Context(), conf.MustGormDB())
	ensureGhostAvatar()
	ensureOperatorAccount()
	ss, err := service.InitService()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(ss) < 1 {
		fmt.Fprintln(color.Output, "no service need start so just exit")
		return
	}

	// do defer function
	defer deferFn()

	// start pyroscope if need
	debug.StartPyroscope()

	// start services
	wg := conc.NewWaitGroup()
	fmt.Fprintf(color.Output, "\nstarting run service...\n\n")
	service.Start(wg)

	// graceful stop services
	wg.Go(func() {
		quit := make(chan os.Signal, 1)
		// kill (no param) default send syscall.SIGTERM
		// kill -2 is syscall.SIGINT
		// kill -9 is syscall.SIGKILL but can't be catch, so don't need add it
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		fmt.Fprintf(color.Output, "\nshutting down server...\n\n")
		service.Stop()
	})
	wg.Wait()
}
