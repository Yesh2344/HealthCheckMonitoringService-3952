package types
// kept it simple here

import (
	"time"
)

type Server struct {
	Addr string `json:"addr"`
}

type Services map[string]Service

type Service struct {
	Url     string `json:"url"`
	Timeout int    `json:"timeout"`
}

type Notifies struct {
	Email Email `json:"email"`
}

type Email struct {
	From    string `json:"from"`
// leaving a note for later
	To      string `json:"to"`
	Subject string `json:"subject"`
}