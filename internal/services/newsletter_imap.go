package services

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type newsletterIMAP struct {
	reader *bufio.Reader
	writer io.Writer
	tag    int
}

var imapLiteral = regexp.MustCompile(`\{([0-9]+)\}$`)

func imapQuoted(value string) (string, error) {
	if len(value) > 4096 || strings.ContainsAny(value, "\r\n\x00") {
		return "", errors.New("invalid mailbox credential or folder")
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`, nil
}
func imapLine(reader *bufio.Reader) (string, error) {
	var result strings.Builder
	for {
		part, prefix, err := reader.ReadLine()
		if err != nil {
			return "", err
		}
		if result.Len()+len(part) > 64<<10 {
			return "", errors.New("IMAP response line exceeds 64 KB; use a dedicated newsletter folder")
		}
		result.Write(part)
		if !prefix {
			return result.String(), nil
		}
	}
}
func (client *newsletterIMAP) command(command string) ([]string, [][]byte, error) {
	client.tag++
	tag := fmt.Sprintf("F%04d", client.tag)
	if _, err := fmt.Fprintf(client.writer, "%s %s\r\n", tag, command); err != nil {
		return nil, nil, errors.New("mail server write failed")
	}
	lines := []string{}
	literals := [][]byte{}
	total := 0
	for count := 0; count < 512; count++ {
		line, err := imapLine(client.reader)
		if err != nil {
			return nil, nil, errors.New("mail server response could not be read")
		}
		if strings.HasPrefix(line, tag+" ") {
			fields := strings.Fields(line)
			if len(fields) < 2 || strings.ToUpper(fields[1]) != "OK" {
				return nil, nil, errors.New("mail server rejected the request; check credentials, folder, or app-password support")
			}
			return lines, literals, nil
		}
		if strings.HasPrefix(strings.ToUpper(line), "* BYE") {
			return nil, nil, errors.New("mail server closed the session")
		}
		lines = append(lines, line)
		if match := imapLiteral.FindStringSubmatch(line); match != nil {
			size, err := strconv.ParseUint(match[1], 10, 32)
			if err != nil || size > 5<<20 || total+int(size) > 5<<20 {
				return nil, nil, errors.New("email exceeds the 5 MB limit")
			}
			body := make([]byte, int(size))
			if _, err = io.ReadFull(client.reader, body); err != nil {
				return nil, nil, errors.New("email body was incomplete")
			}
			total += int(size)
			literals = append(literals, body)
		}
	}
	return nil, nil, errors.New("mail server returned too many response lines")
}
func (s *DatabaseService) ImportNewsletterMailbox(server, username, password, folder string) (NewsletterImport, error) {
	result := NewsletterImport{Warnings: []string{}}
	host, port, err := net.SplitHostPort(server)
	if err != nil || host == "" || port == "" || len(server) > 500 {
		return result, errors.New("enter an IMAP TLS server as hostname:993")
	}
	if username == "" || password == "" || folder == "" || len(username) > 320 || len(folder) > 100 {
		return result, errors.New("enter username, app password, and folder")
	}
	for _, r := range folder {
		if r < 32 || r > 126 {
			return result, errors.New("use an ASCII mailbox folder name, such as INBOX or Newsletters")
		}
	}
	user, err := imapQuoted(username)
	if err != nil {
		return result, err
	}
	secret, err := imapQuoted(password)
	if err != nil {
		return result, err
	}
	mailbox, err := imapQuoted(folder)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	dialer := tls.Dialer{NetDialer: &net.Dialer{Timeout: 10 * time.Second}, Config: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}}
	conn, err := dialer.DialContext(ctx, "tcp", server)
	if err != nil {
		return result, errors.New("could not connect to the TLS mail server")
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	client := newsletterIMAP{reader: bufio.NewReader(conn), writer: conn}
	greeting, err := imapLine(client.reader)
	if err != nil || (!strings.HasPrefix(strings.ToUpper(greeting), "* OK") && !strings.HasPrefix(strings.ToUpper(greeting), "* PREAUTH")) {
		return result, errors.New("mail server did not send an IMAP greeting")
	}
	if !strings.HasPrefix(strings.ToUpper(greeting), "* PREAUTH") {
		if _, _, err = client.command("LOGIN " + user + " " + secret); err != nil {
			return result, err
		}
	}
	if _, _, err = client.command("EXAMINE " + mailbox); err != nil {
		return result, err
	}
	lines, _, err := client.command("UID SEARCH SINCE " + time.Now().AddDate(0, 0, -30).Format("02-Jan-2006"))
	if err != nil {
		return result, err
	}
	uids := []uint64{}
	for _, line := range lines {
		if strings.HasPrefix(strings.ToUpper(line), "* SEARCH") {
			for _, word := range strings.Fields(line)[2:] {
				value, err := strconv.ParseUint(word, 10, 32)
				if err != nil || value == 0 {
					return result, errors.New("mail server returned an invalid message identifier")
				}
				uids = append(uids, value)
			}
		}
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	if len(uids) > 20 {
		uids = uids[len(uids)-20:]
	}
	messages := []newsletterMessage{}
	total := 0
	for _, uid := range uids {
		_, bodies, err := client.command(fmt.Sprintf("UID FETCH %d (BODY.PEEK[])", uid))
		if err != nil {
			return result, err
		}
		if len(bodies) == 0 {
			continue
		}
		total += len(bodies[0])
		if total > 20<<20 {
			return result, errors.New("mailbox import exceeds 20 MB; use a smaller newsletter folder")
		}
		message, err := parseNewsletter(bodies[0])
		if err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Message %d: %s", uid, err))
			continue
		}
		messages = append(messages, message)
	}
	label := []rune("Newsletters · " + folder)
	if len(label) > 80 {
		label = label[:80]
	}
	imported, err := s.storeNewsletters(newsletterFeedURL(server+"\x00"+username+"\x00"+folder), string(label), messages)
	imported.Warnings = result.Warnings
	return imported, err
}
