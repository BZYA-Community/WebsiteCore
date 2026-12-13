package ircauth

import "strings"

type ircMessage struct {
	tags, prefix, command string
	params                []string
}

func parse(line string) (ircMessage, bool) {
	var result ircMessage
	if strings.IndexAny(line, "\r\n\x00") != -1 {
		return result, false
	}
	if tags, rest, ok := readPrefixed(line, '@'); ok {
		result.tags, line = tags, rest
	}
	if prefix, rest, ok := readPrefixed(line, ':'); ok {
		result.prefix, line = prefix, rest
	}
	result.command, line, _ = strings.Cut(line, " ")
	for line != "" && len(result.params) < 15 {
		line = strings.TrimLeft(line, " ")
		if value, trailing := strings.CutPrefix(line, ":"); trailing {
			result.params = append(result.params, value)
			line = ""
			break
		}
		var value string
		value, line, _ = strings.Cut(line, " ")
		if value != "" {
			result.params = append(result.params, value)
		}
	}
	return result, result.command != "" && line == ""
}

func readPrefixed(line string, marker byte) (string, string, bool) {
	if line == "" || line[0] != marker {
		return "", "", false
	}
	value, rest, ok := strings.Cut(line[1:], " ")
	return value, strings.TrimLeft(rest, " "), ok
}

func (m ircMessage) sourceNick() string {
	nick, userhost, ok := strings.Cut(m.prefix, "!")
	if !ok || !strings.Contains(userhost, "@") {
		return ""
	}
	return nick
}

// Only an account tag attached by the server identifies the sender. In
// particular, use neither the sender's current nickname nor a client-only tag.
func approval(message ircMessage, botNickname string) (string, string) {
	if message.command != "PRIVMSG" || len(message.params) != 2 ||
		FoldName(message.params[0]) != botNickname || message.sourceNick() == "" {
		return "", ""
	}
	code, matched := strings.CutPrefix(message.params[1], "AUTH ")
	if !matched || !ValidCode(code) {
		return "", ""
	}
	account := ""
	for _, tag := range strings.Split(message.tags, ";") {
		key, value, _ := strings.Cut(tag, "=")
		if key != "account" {
			continue
		}
		if account != "" || FoldName(value) == "" {
			return "", ""
		}
		account = FoldName(value)
	}
	return account, code
}
