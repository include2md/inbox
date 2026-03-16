package domain

import "time"

type EventContext struct {
	ID    string `json:"id"`
	Actor string `json:"actor"`
}

type EventData struct {
	Before *Message `json:"before"`
	After  Message  `json:"after"`
}

type EventEnvelope struct {
	Context     EventContext `json:"context"`
	DataSchema  string       `json:"dataschema"`
	Data        EventData    `json:"data"`
	Source      string       `json:"source"`
	Time        time.Time    `json:"time"`
	SpecVersion string       `json:"specversion"`
	Type        string       `json:"type"`
	Namespace   string       `json:"namespace"`
}
