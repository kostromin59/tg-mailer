package tdclient

import (
	"context"
	"log/slog"
	"path/filepath"
	"strings"

	tdl "github.com/zelenin/go-tdlib/client"
)

type AuthProvider interface {
	AskCode(id string, username string) <-chan string
}

type Client struct {
	id       string
	username string
	phone    string
	apiID    int32
	apiHash  string
	c        *tdl.Client
}

func New(id, username, phone, apiHash string, apiID int32) *Client {
	return &Client{
		id:       id,
		phone:    phone,
		apiID:    apiID,
		apiHash:  apiHash,
		username: username,
	}
}

func (c *Client) Start(ctx context.Context, authProvider AuthProvider) error {
	_, err := tdl.SetLogVerbosityLevel(&tdl.SetLogVerbosityLevelRequest{
		NewVerbosityLevel: 1,
	})
	if err != nil {
		return err
	}

	tdlibParameters := &tdl.SetTdlibParametersRequest{
		UseTestDc:           false,
		DatabaseDirectory:   filepath.Join(".tdlib", c.id),
		FilesDirectory:      filepath.Join(".tdlib", c.id, "files"),
		UseFileDatabase:     true,
		UseChatInfoDatabase: true,
		UseMessageDatabase:  true,
		UseSecretChats:      false,
		ApiId:               c.apiID,
		ApiHash:             c.apiHash,
		SystemLanguageCode:  "en",
		DeviceModel:         "Server",
		SystemVersion:       "1.0.0",
		ApplicationVersion:  "1.0.0",
	}

	authCh := make(chan struct{})
	// authorizer := tdl.BotAuthorizer(tdlibParameters, c.botToken)
	authorizer := tdl.ClientAuthorizer(tdlibParameters)
	go func() {
		defer func() {
			authCh <- struct{}{}
		}()
		for {
			select {
			case <-ctx.Done():
				return

			case state, ok := <-authorizer.State:
				if !ok {
					return
				}

				switch state.AuthorizationStateType() {
				case tdl.TypeAuthorizationStateWaitPhoneNumber:
					authorizer.PhoneNumber <- c.phone
				case tdl.TypeAuthorizationStateWaitCode:
					authorizer.Code <- <-authProvider.AskCode(c.id, c.username)

				// case tdl.TypeAuthorizationStateWaitPassword:
				// 	authorizer.Password <- <-authProvider.AskPassword(c.id, c.username)

				case tdl.TypeAuthorizationStateReady:
					slog.Info("account authorized", slog.String("id", c.id), slog.String("username", c.username))
					return
				}
			}
		}
	}()

	tdlClient, err := tdl.NewClient(authorizer)
	if err != nil {
		return err
	}

	c.c = tdlClient

	<-authCh

	return nil
}

func (c *Client) ID() string {
	return c.id
}

func (c *Client) GetMe() (*tdl.User, error) {
	me, err := c.c.GetMe()
	if err != nil {
		return nil, err
	}

	return me, nil
}

func (c *Client) Listeners() *tdl.Listener {
	return c.c.GetListener()
}

func (c *Client) JoinByLink(link string) (*tdl.Chat, error) {
	chat, err := c.c.JoinChatByInviteLink(&tdl.JoinChatByInviteLinkRequest{InviteLink: link})
	if err != nil {
		if strings.Contains(err.Error(), "USER_ALREADY_PARTICIPANT") {
			chatByInviteLink, err := c.c.CheckChatInviteLink(&tdl.CheckChatInviteLinkRequest{
				InviteLink: link,
			})
			if err != nil {
				return nil, err
			}

			chat, err := c.c.GetChat(&tdl.GetChatRequest{
				ChatId: chatByInviteLink.ChatId,
			})
			if err != nil {
				return nil, err
			}

			return chat, nil
		}

		if strings.Contains(err.Error(), "Wrong invite link") {
			username := strings.ReplaceAll(link, "https://", "")
			username = strings.ReplaceAll(username, "http://", "")
			username = strings.ReplaceAll(username, "t.me/", "")
			username = strings.TrimPrefix(username, "@")
			username = strings.TrimSuffix(username, "/")

			publicChat, err := c.c.SearchPublicChat(&tdl.SearchPublicChatRequest{
				Username: username,
			})
			if err != nil {
				return nil, err
			}

			if _, err := c.c.JoinChat(&tdl.JoinChatRequest{
				ChatId: publicChat.Id,
			}); err != nil {
				if strings.Contains(err.Error(), "USER_ALREADY_PARTICIPANT") {
					return publicChat, nil
				}

				return nil, err
			}

			return publicChat, nil
		}

		return nil, err
	}

	return chat, nil
}

func (c *Client) GetChatByID(id int64) (*tdl.Chat, error) {
	chat, err := c.c.GetChat(&tdl.GetChatRequest{
		ChatId: id,
	})
	if err != nil {
		return nil, err
	}

	return chat, nil
}

func (c *Client) Reply(chatID, messageID, threadID int64, content string) error {
	_, err := c.c.SendMessage(&tdl.SendMessageRequest{
		ChatId:          chatID,
		Options:         &tdl.MessageSendOptions{},
		MessageThreadId: threadID,
		ReplyTo: &tdl.InputMessageReplyToMessage{
			MessageId: messageID,
		},
		InputMessageContent: &tdl.InputMessageText{
			Text: &tdl.FormattedText{
				Text: content,
			},
		},
	})

	return err
}

func (c *Client) GetMessageLink(chatID, messageID int64) (string, error) {
	l, err := c.c.GetMessageLink(&tdl.GetMessageLinkRequest{
		ChatId:          chatID,
		MessageId:       messageID,
		InMessageThread: true,
	})
	if err != nil {
		return "", err
	}

	if l.IsPublic {
		return l.Link, nil
	}

	return "", nil
}
