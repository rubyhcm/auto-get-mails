package email

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	imap "github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
)

type Email struct {
	From    string
	Subject string
	Date    time.Time
	Body      string
	Folder    string
	MessageID string
}

func FetchUnread(username, password string) ([]Email, error) {
	log.Println("Connecting to Gmail IMAP...")

	c, err := client.DialTLS("imap.gmail.com:993", &tls.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	if err := c.Login(username, password); err != nil {
		c.Logout()
		return nil, fmt.Errorf("failed to login: %w", err)
	}
	log.Println("Logged in to Gmail")

	spamFolder, err := findSpamFolder(c)
	if err != nil {
		log.Printf("Warning: could not find Spam folder: %v", err)
	}

	var allEmails []Email

	inbox, err := fetchFolder(c, "INBOX", "")
	if err != nil {
		c.Logout()
		return nil, fmt.Errorf("failed to fetch INBOX: %w", err)
	}
	allEmails = append(allEmails, inbox...)

	if spamFolder != "" {
		spam, err := fetchFolder(c, spamFolder, "💰 [SPAM] ")
		if err != nil {
			log.Printf("Warning: failed to fetch Spam folder: %v", err)
		} else {
			allEmails = append(allEmails, spam...)
		}
	}

	c.Logout()
	return allEmails, nil
}

func fetchFolder(c *client.Client, folder, subjectPrefix string) ([]Email, error) {
	_, err := c.Select(folder, false)
	if err != nil {
		return nil, fmt.Errorf("failed to select %s: %w", folder, err)
	}

	criteria := imap.NewSearchCriteria()
	criteria.WithoutFlags = []string{"\\Seen"}
	seqNums, err := c.Search(criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search unseen in %s: %w", folder, err)
	}

	if len(seqNums) == 0 {
		log.Printf("No unread emails in %s", folder)
		return nil, nil
	}

	log.Printf("Found %d unread emails in %s", len(seqNums), folder)

	seqset := new(imap.SeqSet)
	seqset.AddNum(seqNums...)

	var bodySection imap.BodySectionName
	items := []imap.FetchItem{
		imap.FetchEnvelope,
		imap.FetchInternalDate,
		imap.FetchFlags,
		bodySection.FetchItem(),
	}

	messages := make(chan *imap.Message, 10)
	done := make(chan error, 1)

	go func() {
		done <- c.Fetch(seqset, items, messages)
	}()

	var emails []Email
	for msg := range messages {
		e := Email{
			Subject:   subjectPrefix + msg.Envelope.Subject,
			Date:      msg.InternalDate,
			Folder:    folder,
			MessageID: strings.Trim(msg.Envelope.MessageId, "<>"),
		}

		if len(msg.Envelope.From) > 0 {
			e.From = msg.Envelope.From[0].PersonalName
			if e.From == "" {
				e.From = msg.Envelope.From[0].MailboxName + "@" + msg.Envelope.From[0].HostName
			}
		}

		body := extractBody(msg, &bodySection)
		e.Body = truncate(body, 300)

		emails = append(emails, e)
	}

	if err := <-done; err != nil {
		return nil, fmt.Errorf("failed to fetch emails from %s: %w", folder, err)
	}

	seqset = new(imap.SeqSet)
	seqset.AddNum(seqNums...)
	item := imap.FormatFlagsOp(imap.AddFlags, false)
	flags := []interface{}{"\\Seen"}
	if err := c.Store(seqset, item, flags, nil); err != nil {
		log.Printf("Warning: failed to mark emails as read in %s: %v", folder, err)
	}

	return emails, nil
}

func findSpamFolder(c *client.Client) (string, error) {
	mailboxes := make(chan *imap.MailboxInfo, 50)
	done := make(chan error, 1)

	go func() {
		done <- c.List("", "*", mailboxes)
	}()

	candidates := []string{}
	for m := range mailboxes {
		name := m.Name
		lower := strings.ToLower(name)
		if strings.Contains(lower, "spam") || strings.Contains(lower, "thư rác") || strings.Contains(lower, "thu rac") {
			candidates = append(candidates, name)
		}
	}

	if err := <-done; err != nil {
		return "", err
	}

	for _, name := range candidates {
		log.Printf("Found Spam folder: %s", name)
		return name, nil
	}

	return "", fmt.Errorf("no Spam folder found")
}

func extractBody(msg *imap.Message, section *imap.BodySectionName) string {
	literal := msg.GetBody(section)
	if literal == nil {
		return ""
	}

	mr, err := mail.CreateReader(literal)
	if err != nil {
		b, _ := io.ReadAll(literal)
		return strings.TrimSpace(string(b))
	}

	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		switch h := p.Header.(type) {
		case *mail.InlineHeader:
			ct, _, _ := h.ContentType()
			if strings.HasPrefix(ct, "text/plain") {
				b, _ := io.ReadAll(p.Body)
				return strings.TrimSpace(string(b))
			}
		}
	}
	return ""
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
