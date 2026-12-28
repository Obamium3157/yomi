package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"yomi/internal/account"
	"yomi/internal/database"
	"yomi/internal/testdb"
)

func TestCLIRecoveryRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "short", strings.Repeat("x", 75)} {
		code, output := executeCLIWithInput(t, []string{"recover-password", "--password-stdin"}, nil, input)
		if code != 1 || !strings.Contains(output, "supply a 12–72 byte password") {
			t.Fatalf("invalid recovery input: exit=%d, output=%s", code, output)
		}
	}
}

func TestRecoveryPasswordParsing(t *testing.T) {
	const password = "valid testing password"
	for _, test := range []struct {
		input string
		want  string
	}{
		{input: password, want: password},
		{input: password + "\n", want: password},
		{input: password + "\r\n", want: password},
		{input: password + "\r", want: password + "\r"},
		{input: " " + password + " ", want: " " + password + " "},
		{input: strings.Repeat("x", 72) + "\r\n", want: strings.Repeat("x", 72)},
	} {
		got, err := parseRecoveryPassword([]byte(test.input))
		if err != nil || got != test.want {
			t.Errorf("recovery input was altered beyond the optional line ending: %v", err)
		}
	}
	for _, input := range []string{"short", strings.Repeat("x", 73), strings.Repeat("x", 75), "invalid utf8 \xff"} {
		if _, err := parseRecoveryPassword([]byte(input)); err == nil {
			t.Error("accepted invalid recovery input")
		}
	}
}

func TestCLIRecovery(t *testing.T) {
	url := testdb.New(t)
	if err := database.Migrate(t.Context(), url, "up"); err != nil {
		t.Fatal(err)
	}
	pool, err := database.Open(t.Context(), url, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	s := account.New(pool, time.Now)
	const oldPassword = "original testing password"
	const newPassword = "secret-marker replacement password"
	env := map[string]string{"DATABASE_URL": url}
	args := []string{"recover-password", "--password-stdin"}
	code, output := executeCLIWithInput(t, args, env, newPassword+"\n")
	if code != 1 {
		t.Fatal("recovery created an account before setup")
	}
	assertSafeCLILogs(t, output)
	if err := s.Setup(t.Context(), "reader", oldPassword, "Asia/Tokyo"); err != nil {
		t.Fatal(err)
	}
	session, err := s.Login(t.Context(), "reader", oldPassword)
	if err != nil {
		t.Fatal(err)
	}
	code, output = executeCLIWithInput(t, args, env, newPassword+"\r\n")
	if code != 0 || !strings.Contains(output, "all sessions revoked") {
		t.Fatalf("recovery exit=%d output=%s", code, output)
	}
	assertSafeCLILogs(t, output)
	if _, err := s.Authenticate(t.Context(), session.Token); !errors.Is(err, account.ErrUnauthorized) {
		t.Fatal("CLI recovery retained old session")
	}
	if _, err := s.Login(t.Context(), "reader", oldPassword); !errors.Is(err, account.ErrUnauthorized) {
		t.Fatal("CLI recovery retained old password")
	}
	if _, err := s.Login(t.Context(), "reader", newPassword); err != nil {
		t.Fatalf("CLI recovery password not usable: %v", err)
	}
}
