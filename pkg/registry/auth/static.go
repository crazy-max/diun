package auth

import (
	"context"

	"github.com/crazy-max/diun/v4/internal/secret"
	"github.com/pkg/errors"
)

// StaticOptions configures fixed registry credentials, optionally read from files.
type StaticOptions struct {
	Username     string `yaml:"username,omitempty" json:"username,omitempty" validate:"required_without=UsernameFile"`
	UsernameFile string `yaml:"usernameFile,omitempty" json:"usernameFile,omitempty" validate:"omitempty,file"`
	Password     string `yaml:"password,omitempty" json:"password,omitempty" validate:"required_without=PasswordFile"`
	PasswordFile string `yaml:"passwordFile,omitempty" json:"passwordFile,omitempty" validate:"omitempty,file"`
}

// Static supplies fixed credentials. Its value is comparable so clients using
// identical credentials can share work.
type Static Credentials

// NewStatic reads fixed credentials once.
func NewStatic(opts StaticOptions) (Static, error) {
	username, err := secret.GetSecret(opts.Username, opts.UsernameFile)
	if err != nil {
		return Static{}, errors.Wrap(err, "read registry username")
	}
	if username == "" {
		return Static{}, errors.New("registry username is empty")
	}
	password, err := secret.GetSecret(opts.Password, opts.PasswordFile)
	if err != nil {
		return Static{}, errors.Wrap(err, "read registry password")
	}
	if password == "" {
		return Static{}, errors.New("registry password is empty")
	}
	return Static{
		Username: username,
		Password: password,
	}, nil
}

func (s Static) Credentials(context.Context, string) (Credentials, error) {
	return Credentials(s), nil
}
