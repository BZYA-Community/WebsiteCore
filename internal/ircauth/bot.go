package ircauth

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const liberaHost = "irc.libera.chat"
const maxIRCLine = 8192 + 512

type Bot struct {
	nick, account, password, realname string
	approve                           func(context.Context, string, string)
	ready                             atomic.Bool
}

func NewBot(nick, account, password, realname string, approve func(context.Context, string, string)) *Bot {
	return &Bot{nick: nick, account: account, password: password, realname: realname, approve: approve}
}

func (b *Bot) Ready() bool { return b != nil && b.ready.Load() }

// FoldName normalizes Libera.Chat identities using its RFC 1459 casemapping.
func FoldName(name string) string {
	if len(name) == 0 || len(name) > 16 {
		return ""
	}
	folded := []byte(name)
	for i, ch := range folded {
		switch {
		case ch >= 'A' && ch <= '^':
			folded[i] += 'a' - 'A'
		case ch >= 'a' && ch <= '~', ch == '_':
		case i != 0 && (ch == '-' || ch >= '0' && ch <= '9'):
		default:
			return ""
		}
	}
	return string(folded)
}

func ValidCode(value string) bool {
	return len(value) == 26 && strings.IndexFunc(value, func(ch rune) bool {
		return !(ch >= 'A' && ch <= 'Z' || ch >= '2' && ch <= '7')
	}) == -1
}

// Run owns a single connection and reconnects after the network drops it.
func (b *Bot) Run(ctx context.Context) {
	dialer := tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 12 * time.Second},
		Config:    &tls.Config{ServerName: liberaHost, MinVersion: tls.VersionTLS12},
	}
	for backoff := 5 * time.Second; ctx.Err() == nil; backoff = min(backoff*2, 2*time.Minute) {
		started := time.Now()
		conn, err := dialer.DialContext(ctx, "tcp", liberaHost+":6697")
		if err == nil {
			b.serve(ctx, conn)
		}
		if time.Since(started) >= 2*time.Minute {
			backoff = 5 * time.Second
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (b *Bot) serve(ctx context.Context, conn net.Conn) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	defer conn.Close()
	defer b.ready.Store(false)
	write := func(line string) error {
		if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		_, err := io.WriteString(conn, line+"\r\n")
		return err
	}
	for _, line := range []string{"CAP LS 302", "NICK " + b.nick, "USER starisle 0 * :" + b.realname} {
		if write(line) != nil {
			return
		}
	}
	if conn.SetReadDeadline(time.Now().Add(30*time.Second)) != nil {
		return
	}
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 1024), maxIRCLine)
	session := registration{write: write, nick: FoldName(b.nick), sendSASL: b.sendSASL}
	for scanner.Scan() {
		message, ok := parse(scanner.Text())
		if !ok {
			continue
		}
		if session.handle(message) != nil {
			return
		}
		if !session.registered {
			continue
		}
		if !b.ready.Swap(true) && write("MODE "+b.nick+" +B") != nil {
			return
		}
		if conn.SetReadDeadline(time.Now().Add(4*time.Minute)) != nil {
			return
		}
		if account, code := approval(message, session.nick); account != "" {
			b.approve(ctx, account, code)
		}
	}
}

func (b *Bot) sendSASL(write func(string) error) error {
	payload := base64.StdEncoding.EncodeToString([]byte("\x00" + b.account + "\x00" + b.password))
	for len(payload) >= 400 {
		if err := write("AUTHENTICATE " + payload[:400]); err != nil {
			return err
		}
		payload = payload[400:]
	}
	if payload == "" {
		payload = "+"
	}
	return write("AUTHENTICATE " + payload)
}

type registration struct {
	write    func(string) error
	sendSASL func(func(string) error) error
	nick     string

	hasAccountTag, hasSASL                               bool
	ackAccountTag, ackSASL                               bool
	requested, saslStarted, saslSent, saslOK, registered bool
}

var errRegistration = errors.New("Libera.Chat registration failed")

func (r *registration) handle(message ircMessage) error {
	if message.command == "PING" && len(message.params) == 1 {
		return r.write("PONG :" + message.params[0])
	}
	if message.command == "ERROR" {
		return errRegistration
	}
	if message.prefix == "" && message.command != "AUTHENTICATE" || strings.ContainsAny(message.prefix, "!@") {
		if message.command == "NICK" && FoldName(message.sourceNick()) == r.nick {
			return errRegistration
		}
		return nil
	}
	switch message.command {
	case "CAP":
		return r.capabilities(message.params)
	case "AUTHENTICATE":
		if !r.saslStarted || r.saslSent || len(message.params) != 1 || message.params[0] != "+" {
			return errRegistration
		}
		r.saslSent = true
		return r.sendSASL(r.write)
	case "903":
		if !r.saslSent || r.saslOK {
			return errRegistration
		}
		r.saslOK = true
		return r.write("CAP END")
	case "001":
		if !r.saslOK || len(message.params) == 0 || FoldName(message.params[0]) != r.nick {
			return errRegistration
		}
		r.registered = true
	case "005":
		for _, param := range message.params {
			if strings.HasPrefix(param, "CASEMAPPING=") && param != "CASEMAPPING=rfc1459" {
				return errRegistration
			}
		}
	case "432", "433", "436", "437", "901", "902", "904", "905", "906", "907":
		return errRegistration
	}
	return nil
}

func (r *registration) capabilities(params []string) error {
	if len(params) < 3 {
		return errRegistration
	}
	values := strings.Fields(params[len(params)-1])
	switch params[1] {
	case "LS":
		if r.requested {
			return errRegistration
		}
		for _, token := range values {
			name, mechanisms, hasValue := strings.Cut(token, "=")
			r.hasAccountTag = r.hasAccountTag || name == "account-tag"
			r.hasSASL = r.hasSASL || name == "sasl" && (!hasValue || slices.Contains(strings.Split(mechanisms, ","), "PLAIN"))
		}
		if len(params) == 4 && params[2] == "*" {
			return nil
		}
		if !r.hasAccountTag || !r.hasSASL {
			return errRegistration
		}
		r.requested = true
		return r.write("CAP REQ :account-tag sasl")
	case "ACK":
		if !r.requested {
			return errRegistration
		}
		r.ackAccountTag = r.ackAccountTag || slices.Contains(values, "account-tag")
		r.ackSASL = r.ackSASL || slices.Contains(values, "sasl")
		if r.ackAccountTag && r.ackSASL && !r.saslStarted {
			r.saslStarted = true
			return r.write("AUTHENTICATE PLAIN")
		}
	case "NAK":
		return errRegistration
	case "DEL":
		if slices.Contains(values, "account-tag") || slices.Contains(values, "sasl") {
			return errRegistration
		}
	}
	return nil
}
