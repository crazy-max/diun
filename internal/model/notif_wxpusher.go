package model

import "time"

// NotifWxPusher holds WxPusher personal notification settings.
type NotifWxPusher struct {
	Token        string         `yaml:"token,omitempty" json:"token,omitempty" validate:"required_without=TokenFile"`
	TokenFile    string         `yaml:"tokenFile,omitempty" json:"tokenFile,omitempty" validate:"omitempty,file"`
	Timeout      *time.Duration `yaml:"timeout,omitempty" json:"timeout,omitempty" validate:"required,gt=0"`
	TemplateBody string         `yaml:"templateBody,omitempty" json:"templateBody,omitempty" validate:"required"`
}

// GetDefaults gets the default values.
func (s *NotifWxPusher) GetDefaults() *NotifWxPusher {
	n := &NotifWxPusher{}
	n.SetDefaults()
	return n
}

// SetDefaults omits host and image details unless explicitly requested.
func (s *NotifWxPusher) SetDefaults() {
	s.Timeout = new(10 * time.Second)
	s.TemplateBody = "Diun image event: {{ .Entry.Status }}"
}
