package events

// UserEvent is a Keycloak user event as published by the listener ciba-nats of ciba-keycloak.
// Fields without a value are missing in the JSON and stay empty.
type UserEvent struct {
	ID        string            `json:"id"`
	Time      int64             `json:"time"`
	Type      string            `json:"type"`
	RealmID   string            `json:"realmId"`
	RealmName string            `json:"realmName"`
	ClientID  string            `json:"clientId"`
	UserID    string            `json:"userId"`
	SessionID string            `json:"sessionId"`
	IPAddress string            `json:"ipAddress"`
	Error     string            `json:"error"`
	Details   map[string]string `json:"details"`
}
