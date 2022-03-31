package cmdbng

import (
	"strings"
)

const (
	// The ADFS error code received if the refresh token is expired
	ExpiredRefreshTokenErr string = `MSIS9615`
)

// checks for the ExparedRefreshTokenErr code and returns a true
// if the token is expired
func isRefreshTokenExpired(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), ExpiredRefreshTokenErr)
}
