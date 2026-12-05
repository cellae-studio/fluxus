package services

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestIMAPCommandsQuoteInputsAndBoundLiterals(t *testing.T) {
	for _, value := range []string{"bad\r\nLOGIN attacker", "bad\x00"} {
		if _, err := imapQuoted(value); err == nil {
			t.Fatal("commandinjectionaccepted")
		}
	}
	quoted, err := imapQuoted(`a"b\c`)
	if err != nil || quoted != `"a\"b\\c"` {
		t.Fatalf("quoting %q %v", quoted, err)
	}
	var command bytes.Buffer
	client := newsletterIMAP{reader: bufio.NewReader(strings.NewReader("* 1 FETCH (BODY[] {5}\r\nHello)\r\nF0001 OK Done\r\n")), writer: &command}
	_, bodies, err := client.command("UID FETCH 1 (BODY.PEEK[])")
	if err != nil || len(bodies) != 1 || string(bodies[0]) != "Hello" {
		t.Fatal("literalparse", err)
	}
	if !strings.Contains(command.String(), "BODY.PEEK[]") {
		t.Fatal("messageflagscouldchange")
	}
	client = newsletterIMAP{reader: bufio.NewReader(strings.NewReader("* 1 FETCH (BODY[] {999999999}\r\n")), writer: &command}
	if _, _, err = client.command("UID FETCH 1 (BODY.PEEK[])"); err == nil {
		t.Fatal("oversizedliteralaccepted")
	}
}
