package tools

import (
	"fmt"
	"govtech/boilerplate/config/toml"
	"govtech/boilerplate/entity"
	"net/smtp"
)

type EmailTask struct {
	CreatedAt string       `json:"CreatedAt"`
	Payload   EventPayload `json:"Payload"`
	TaskID    string       `json:"TaskID"`
	TaskType  string       `json:"TaskType"`
}

type EventPayload struct {
	Action  string `json:"action"`
	EventId string `json:"event_id"`
	UserId  string `json:"user_id"`
}

func SendEmail(task EmailTask, user *entity.UserEntity) error {
	conf := toml.GetConfig().Email

	from := conf.From

	to := []string{user.Email}
	msg := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"\r\n%s\r\n",
		from, user.Email, task.Payload.Action, task.Payload.Action,
	))

	auth := smtp.PlainAuth("", conf.Username, conf.Password, conf.Host)
	return smtp.SendMail(fmt.Sprintf("%s:%d", conf.Host, conf.Port), auth, from, to, msg)
}
