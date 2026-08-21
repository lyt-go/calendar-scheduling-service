package inviteadapter

import "errors"

var ErrInvitationDeclined = errors.New("invitation declined by policy")

func Normalize(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(err.Error())
}

func IsBusinessRejection(err error) bool {
	return errors.Is(err, ErrInvitationDeclined)
}
