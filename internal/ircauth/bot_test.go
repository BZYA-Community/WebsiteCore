package ircauth

import (
	"bufio"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLiberaHandshakeAndAuthoritativePrivateMessage(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	if err := server.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	confirmed := make(chan [2]string, 5)
	bot := NewBot("ForumBot", "ForumBot", "fake-test-secret", "Forum login bot (test operator)", func(_ context.Context, account, code string) {
		confirmed <- [2]string{account, code}
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		bot.serve(ctx, client)
	}()
	input := bufio.NewReader(server)
	expect := func(want string) {
		t.Helper()
		got, err := input.ReadString('\n')
		if err != nil || got != want+"\r\n" {
			t.Fatalf("next IRC command did not match expected %q: %v", strings.SplitN(want, " ", 2)[0], err)
		}
	}
	send := func(line string) {
		t.Helper()
		if _, err := io.WriteString(server, line+"\r\n"); err != nil {
			t.Fatal(err)
		}
	}
	expect("CAP LS 302")
	expect("NICK ForumBot")
	expect("USER starisle 0 * :Forum login bot (test operator)")
	send(":example CAP * LS * :echo-message account-tag")
	send(":example CAP * LS :sasl=EXTERNAL,PLAIN")
	expect("CAP REQ :account-tag sasl")
	send(":example CAP ForumBot ACK :account-tag sasl")
	expect("AUTHENTICATE PLAIN")
	send("AUTHENTICATE +")
	expect("AUTHENTICATE AEZvcnVtQm90AGZha2UtdGVzdC1zZWNyZXQ=")
	send(":example 903 ForumBot :SASL successful")
	expect("CAP END")
	send(":example 001 ForumBot :Welcome")
	expect("MODE ForumBot +B")
	if !bot.Ready() {
		t.Fatal("bot did not become ready after successful SASL and IRC registration")
	}
	code := strings.Repeat("A", 26)
	send("@account=Owner :nick!user@host PRIVMSG #other :AUTH " + code)
	send("@+account=Owner :nick!user@host PRIVMSG ForumBot :AUTH " + code)
	send(":Owner!user@host PRIVMSG ForumBot :AUTH " + code)
	send("@account=Owner;account=Different :nick!user@host PRIVMSG ForumBot :AUTH " + code)
	send("@account=Owner :actualNick!user@host PRIVMSG fOrUmBoT :AUTH " + code)
	select {
	case got := <-confirmed:
		if got != [2]string{"owner", code} {
			t.Fatal("expected the account tag from the authentic private message")
		}
	case <-time.After(time.Second):
		t.Fatal("private authentication message did not reach the approval callback")
	}
	send("PING :sync")
	expect("PONG :sync")
	if len(confirmed) != 0 {
		t.Fatal("non-authoritative messages reached the approval callback")
	}
	send(":example CAP ForumBot DEL :account-tag")
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("bot stayed connected without account-tag")
	}
	if bot.Ready() {
		t.Fatal("bot stayed ready after removing account-tag")
	}
}
