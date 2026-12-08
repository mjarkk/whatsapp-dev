package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/mjarkk/whatsapp-dev/go/lib/delivery"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

// columns lays cells out n per row; a cell may not contain tabs or newlines.
func columns(n int, cells ...string) string {
	buf := &bytes.Buffer{}
	w := tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)
	for i := 0; i < len(cells); i += n {
		fmt.Fprintln(w, strings.Join(cells[i:min(i+n, len(cells))], "\t"))
	}
	w.Flush()

	out := strings.Builder{}
	for _, line := range strings.SplitAfter(buf.String(), "\n") {
		out.WriteString(strings.TrimRight(line, " \n"))
		if strings.HasSuffix(line, "\n") {
			out.WriteString("\n")
		}
	}
	return out.String()
}

func table(labelsAndValues ...string) string {
	return columns(2, labelsAndValues...)
}

func formatTime(unix int64) string {
	return time.Unix(unix, 0).Format("2006-01-02 15:04:05")
}

func accountStatus() ([]string, error) {
	account, err := models.GetAccount()
	if err != nil {
		return nil, err
	}

	status := "not onboarded with Embedded Signup (a plain Cloud API number)"
	switch {
	case account.Disconnected():
		event := account.DisconnectedEvent
		if event == "" {
			event = "PARTNER_REMOVED"
		}
		status = "disconnected (" + event
		if account.DisconnectedReason != "" {
			status += ", " + account.DisconnectedReason
		}
		status += "): sends fail with 133010"
	case account.OnboardedAt != nil:
		status = "onboarded at " + account.OnboardedAt.Format("2006-01-02 15:04:05")
		if !account.ShareHistory {
			status += ", chat history not shared"
		}
	}

	meta := "reachable"
	if state.MetaUnreachable.Get() {
		meta = fmt.Sprintf("unreachable: Graph answers 503, %d webhooks held", webhook.HeldCount())
	}
	return []string{"Account", status, "Meta", meta}, nil
}

func conversationHeader(conversation *models.Conversation) (string, error) {
	open, err := delivery.WindowOpen(conversation)
	if err != nil {
		return "", err
	}
	window := "open"
	if !open {
		window = "closed: free-form messages fail with 131047, templates still go through"
	}
	pairs := []string{
		"Customer", fmt.Sprintf("%s, +%s (user id %s)", conversation.Name(), conversation.PhoneNumber, conversation.UserID),
		"Service window", window,
	}
	if conversation.FailOutgoing {
		pairs = append(pairs, "Outgoing", "every message fails with 131026")
	}
	return table(pairs...), nil
}

func sender(message models.Message) string {
	switch {
	case message.Direction == models.DirectionOut:
		return "customer"
	case message.Source == models.SourceBusinessApp:
		return "business app"
	default:
		return "business"
	}
}

func preview(message models.Message) string {
	text := []rune(strings.ReplaceAll(content(message), "\n", " "))
	if len(text) > 80 {
		return string(text[:79]) + "…"
	}
	return string(text)
}

func content(message models.Message) string {
	switch message.WebhookType() {
	case models.MessageTypeButton:
		return "tapped [" + message.Message + "]"
	case models.MessageTypeImage:
		return strings.TrimSpace("[image] " + message.Message)
	case models.MessageTypeDocument:
		name := "document"
		if message.Filename != nil && *message.Filename != "" {
			name = *message.Filename
		}
		return strings.TrimSpace("[" + name + "] " + message.Message)
	case models.MessageTypeTemplate:
		lines := []string{"[template]"}
		for _, part := range []*string{message.HeaderMessage, &message.Message, message.FooterMessage} {
			if part != nil && *part != "" {
				lines = append(lines, *part)
			}
		}
		return strings.Join(lines, "\n")
	default:
		return message.Message
	}
}

func formatMessages(baseURL string, messages []models.Message) string {
	if len(messages) == 0 {
		return "No messages.\n"
	}

	out := strings.Builder{}
	for _, message := range messages {
		prefix := fmt.Sprintf("%s  %-12s  ", formatTime(message.Timestamp), sender(message))
		indent := strings.Repeat(" ", len(prefix))

		lines := strings.Split(content(message), "\n")
		if message.Direction == models.DirectionIn && message.Source == models.SourceAPI && message.Status != "" {
			status := message.Status
			if message.StatusError != nil {
				status += " " + *message.StatusError
			}
			lines[0] += "  (" + status + ")"
		}
		if message.MediaID != nil {
			lines = append(lines, "media: "+baseURL+"/api/media/"+*message.MediaID)
		} else if message.MediaLink != nil {
			lines = append(lines, "media: "+*message.MediaLink)
		}
		if len(message.Buttons) > 0 {
			buttons := []string{}
			for _, button := range message.Buttons {
				buttons = append(buttons, "["+button.Text+"]")
			}
			lines = append(lines, strings.Join(buttons, " "))
		}

		out.WriteString(prefix + lines[0] + "\n")
		for _, line := range lines[1:] {
			out.WriteString(indent + line + "\n")
		}
	}
	return out.String()
}

func formatTemplate(t models.Template) string {
	language := t.Language
	if language == "" {
		language = "any language"
	}
	status := t.Status
	if t.RejectedReason != "" {
		status += " (" + t.RejectedReason + ")"
	}

	pairs := []string{}
	if t.Header != nil {
		pairs = append(pairs, "  header", *t.Header)
	}
	pairs = append(pairs, "  body", strings.ReplaceAll(t.Body, "\n", " "))
	if t.Footer != nil {
		pairs = append(pairs, "  footer", *t.Footer)
	}
	if len(t.TemplateCustomButtons) > 0 {
		buttons := []string{}
		for _, button := range t.TemplateCustomButtons {
			buttons = append(buttons, "["+button.Text+"]")
		}
		pairs = append(pairs, "  buttons", strings.Join(buttons, " "))
	}
	return fmt.Sprintf("%s  %s  %s  %s\n", t.Name, status, t.Category, language) + table(pairs...)
}

func deliveryRow(d webhook.Delivery) []string {
	customer := ""
	if d.PhoneNumber != "" {
		customer = "+" + d.PhoneNumber
	}
	return []string{fmt.Sprintf("#%d", d.ID), formatTime(d.Time), string(d.Status), d.Kind, customer, d.Error}
}

func indentJSON(raw []byte) string {
	buf := &bytes.Buffer{}
	if json.Indent(buf, raw, "", "  ") != nil {
		return string(raw)
	}
	return buf.String()
}
