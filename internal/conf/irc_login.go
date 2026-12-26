package conf

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/ircauth"
)

const maxIRCPasswordBytes = 512

type IRCLoginConf struct {
	Enabled      bool   `mapstructure:"enabled"`
	Nickname     string `mapstructure:"nickname"`
	Account      string `mapstructure:"account"`
	PasswordFile string `mapstructure:"password_file" json:"-"`
	Realname     string `mapstructure:"realname"`
	password     string
}

var IRCLoginSetting = &IRCLoginConf{}

func (c *IRCLoginConf) BotPassword() string {
	if c == nil || !c.Enabled {
		return ""
	}
	return c.password
}

// LoadPassword is called during startup. Keep credential bytes and file paths
// out of configuration diagnostics and every API response.
func (c *IRCLoginConf) LoadPassword() error {
	if c == nil {
		return nil
	}
	c.password = ""
	if !c.Enabled {
		return nil
	}
	c.Nickname = strings.TrimSpace(c.Nickname)
	c.Account = strings.TrimSpace(c.Account)
	c.Realname = strings.TrimSpace(c.Realname)
	if ircauth.FoldName(c.Nickname) == "" || ircauth.FoldName(c.Account) == "" {
		return errors.New("irc_login requires a valid Libera.Chat nickname and SASL account")
	}
	if c.Realname == "" || len(c.Realname) > 120 || strings.IndexFunc(c.Realname, func(r rune) bool { return r < ' ' || r == 127 }) >= 0 {
		return errors.New("irc_login.realname must identify the bot and its operator in one line")
	}
	fileError := errors.New("irc_login.password_file must be a readable file containing the bot password on one line")
	path := strings.TrimSpace(c.PasswordFile)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxIRCPasswordBytes {
		return fileError
	}
	file, err := os.Open(path)
	if err != nil {
		return fileError
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxIRCPasswordBytes+1))
	if err != nil || len(data) > maxIRCPasswordBytes {
		return fileError
	}
	password := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(string(data), "\ufeff"), "\n"), "\r")
	if password == "" || strings.IndexFunc(password, func(r rune) bool { return r < ' ' || r == 127 }) >= 0 {
		return fileError
	}
	c.password = password
	return nil
}
