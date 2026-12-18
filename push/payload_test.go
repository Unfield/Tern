package push

import (
	"encoding/json"
	"strings"
	"testing"
)

// rich is a message with every field the platforms show.
func rich() Message {
	badge := 4
	return Message{
		Title: "Neue Nachricht", Body: "Von Ada", Tag: "chat", URL: "/chat/1", Data: map[string]int{"room": 1},
		Image: "https://example.com/a.jpg", Icon: "https://example.com/ada.png", Badge: &badge,
		Actions: []Action{
			{Action: "read", Title: "Gelesen"},
			{Action: "reply", Title: "Antworten", Type: "text", Placeholder: "Antwort …"},
		},
		Background: true,
	}
}

func TestPayloadFields(t *testing.T) {
	b, err := json.Marshal(rich().Payload())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"title":"Neue Nachricht","body":"Von Ada","tag":"chat","url":"/chat/1","data":{"room":1},"image":"https://example.com/a.jpg","icon":"https://example.com/ada.png","badge":4,` +
		`"actions":[{"action":"read","title":"Gelesen"},{"action":"reply","title":"Antworten","type":"text","placeholder":"Antwort …"}],"background":true}`
	if string(b) != want {
		t.Fatalf("payload\n got %s\nwant %s", b, want)
	}
	// A data-only message is a background one already: no flag.
	b, _ = json.Marshal(Message{Data: 1, Background: true}.Payload())
	if string(b) != `{"data":1}` {
		t.Fatalf("data-only payload %s", b)
	}
	zero := 0
	b, _ = json.Marshal(Message{Title: "x", Badge: &zero}.Payload())
	if string(b) != `{"title":"x","badge":0}` {
		t.Fatalf("badge 0 must stay: %s", b)
	}
}

func TestAPNsPayloadRich(t *testing.T) {
	b, err := apnsPayload(rich())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"aps":{"alert":{"body":"Von Ada","title":"Neue Nachricht"},"badge":4,"content-available":1,"mutable-content":1,"sound":"default","thread-id":"chat"},` +
		`"tern":{"actions":[{"action":"read","title":"Gelesen"},{"action":"reply","title":"Antworten","type":"text","placeholder":"Antwort …"}],"data":{"room":1},"image":"https://example.com/a.jpg","tag":"chat","url":"/chat/1"}}`
	if string(b) != want {
		t.Fatalf("payload\n got %s\nwant %s", b, want)
	}
	// A category of the app's own, no extension needed.
	b, _ = apnsPayload(Message{Title: "x", Category: "INVITE"})
	if string(b) != `{"aps":{"alert":{"title":"x"},"category":"INVITE","sound":"default"}}` {
		t.Fatalf("category payload %s", b)
	}
	// An image alone needs the extension too.
	b, _ = apnsPayload(Message{Title: "x", Image: "https://e.com/i.png"})
	if !strings.Contains(string(b), `"mutable-content":1`) {
		t.Fatalf("image payload %s", b)
	}
}

func TestFCMMessage(t *testing.T) {
	b, err := fcmMessage("tok", rich())
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Message struct {
			Token        string            `json:"token"`
			Data         map[string]string `json:"data"`
			Notification map[string]string `json:"notification"`
			Android      struct {
				Priority     string         `json:"priority"`
				CollapseKey  string         `json:"collapse_key"`
				Notification map[string]any `json:"notification"`
			} `json:"android"`
		} `json:"message"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	m := got.Message
	// A data message: Tern's host shows it, so FCM gets no notification.
	if m.Token != "tok" || m.Notification != nil || m.Android.Notification != nil {
		t.Fatalf("message %s", b)
	}
	if m.Android.Priority != "high" || m.Android.CollapseKey != "chat" {
		t.Fatalf("android %s", b)
	}
	var p Payload
	if err := json.Unmarshal([]byte(m.Data["tern"]), &p); err != nil || p.Title != "Neue Nachricht" || p.Image != "https://example.com/a.jpg" ||
		p.Badge == nil || *p.Badge != 4 || len(p.Actions) != 2 || p.Actions[1].Type != "text" || !p.Background {
		t.Fatalf("data %q (%v)", m.Data["tern"], err)
	}
	// Data-only: normal priority.
	b, _ = fcmMessage("tok", Message{Data: "sync"})
	if strings.Contains(string(b), `"notification"`) || !strings.Contains(string(b), `"priority":"normal"`) || !strings.Contains(string(b), `"tern":"{\"data\":\"sync\"}"`) {
		t.Fatalf("data-only %s", b)
	}
}

func TestMessageCheck(t *testing.T) {
	neg := -1
	four := make([]Action, MaxActions+1)
	for i := range four {
		four[i] = Action{Action: "a", Title: "A"}
	}
	for _, tc := range []struct {
		name string
		m    Message
		want string
	}{
		{"everything", rich(), ""},
		{"data-only", Message{Data: 1}, ""},
		{"body without title", Message{Body: "b"}, "needs a title"},
		{"image without title", Message{Image: "https://e.com/i.png"}, "needs a title"},
		{"actions without title", Message{Actions: []Action{{Action: "a", Title: "A"}}}, "needs a title"},
		{"negative badge", Message{Title: "t", Badge: &neg}, "0 or more"},
		{"too many actions", Message{Title: "t", Actions: four}, "at most 3"},
		{"action without title", Message{Title: "t", Actions: []Action{{Action: "a"}}}, "needs an Action id and a Title"},
		{"action type", Message{Title: "t", Actions: []Action{{Action: "a", Title: "A", Type: "link"}}}, "use button or text"},
		{"urgency", Message{Title: "t", Urgency: "urgent"}, "urgency"},
	} {
		err := tc.m.check()
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", tc.name, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
}
