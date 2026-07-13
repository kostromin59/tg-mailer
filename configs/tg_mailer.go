package configs

type TGMailer struct {
	TGBot      TGBot
	AuthTGBot  TGBot `envconfig:"AUTH"`
	AuthTGChat int64 `envconfig:"AUTH_CHAT_ID"`
	Postgres   Postgres
	Redis      Redis

	Debug bool `envconfig:"DEBUG" default:"true"`
}
