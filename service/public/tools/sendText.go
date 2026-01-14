package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gecaoji/service/public/tools/proto"
	"io"
	"net/http"

	"github.com/spf13/viper"
)

func sendDDWebHook(data, url string) error {
	resp, err := http.Post(url, "application/json", bytes.NewBuffer([]byte(data)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if string(body) != `{"errcode":0,"errmsg":"ok"}` {
		return errors.New(string(body))
	}
	return err
}

func SendDDWebHook(url string, ddingMessage *DDMessage) error {
	dding, err := json.Marshal(ddingMessage)
	if err != nil {
		return err
	}
	return sendDDWebHook(string(dding), url)
}

type DDMessage struct {
	// Msgtype 默认text
	Msgtype string `json:"msgtype"`
	Text    Text   `json:"text"`
	At      At     `json:"at"`
}

type Text struct {
	// 发送的内容
	Content string `json:"content"`
}

type At struct {
	// 被@人手机
	AtMobiles []string `json:"atMobiles"`
	// 是否@全部人
	IsAtAll bool `json:"isAtAll"`
}

func SendEmail(emailInfo *EmailInfo) error {
	conn, err := GetGrpcConn(viper.GetString("Service.notification"))
	if err != nil {
		return err
	}
	defer conn.Close()
	client := proto.NewEmailsServiceClient(conn)
	resp, err := client.EmailsPost(context.Background(), &proto.EmailsPostReq{
		Secretkey: viper.GetString("Server.secretkey"),
		Title:     emailInfo.Title,
		Data:      emailInfo.Data,
		Receive:   emailInfo.Receive,
	})
	if err != nil {
		return err
	}
	if resp.Code == 0 {
		return err
	}
	return fmt.Errorf("%s", resp.Message)
}

type EmailInfo struct {
	Title   string //标题
	Data    string //内容
	Receive string //邮件接收人
}
