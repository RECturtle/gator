package config

type Config struct {
	CurrentUser string `json:"current_user"`
	DBURL       string `json:"db_url"`
}
