package email

import (
	"encoding/json"
	"net/url"
	"time"

	"nas-go/api/pkg/applog"
)

// microsoftScopes is exactly read-only mail access plus offline_access (for
// the refresh token) and the identity claims needed to know which address was
// linked. No send/modify capability, ever (hard rule of the e-mail feature).
const microsoftScopes = "https://graph.microsoft.com/Mail.Read offline_access openid email profile"

type deviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Error           string `json:"error"`
}

// StartMicrosoftDeviceCode begins a Device Code Flow link: it asks Microsoft
// for a user code, returns it for display, and polls the token endpoint in a
// goroutine until the user finishes (or the code expires). Starting a new link
// replaces a previous unfinished one.
func (s *Service) StartMicrosoftDeviceCode() (DeviceCodeDto, error) {
	if s.config.MicrosoftClientID == "" {
		return DeviceCodeDto{}, ErrProviderNotConfigured
	}

	form := url.Values{}
	form.Set("client_id", s.config.MicrosoftClientID)
	form.Set("scope", microsoftScopes)

	body, _, err := s.postFormRaw(s.endpoints.MicrosoftDeviceCode, form)
	if err != nil {
		return DeviceCodeDto{}, err
	}

	var response deviceCodeResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return DeviceCodeDto{}, oauthError("microsoft device code", "invalid_response")
	}
	if response.Error != "" || response.DeviceCode == "" {
		return DeviceCodeDto{}, oauthError("microsoft device code", response.Error)
	}

	linkGeneration := s.beginDeviceLink()

	interval := time.Duration(response.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	expiresAt := time.Now().Add(time.Duration(response.ExpiresIn) * time.Second)
	applog.Go("email: microsoft device code poll", func() {
		s.pollMicrosoftToken(linkGeneration, response.DeviceCode, interval, expiresAt)
	})

	return DeviceCodeDto{
		UserCode:        response.UserCode,
		VerificationURI: response.VerificationURI,
		ExpiresIn:       response.ExpiresIn,
	}, nil
}

// MicrosoftDeviceCodeStatus reports the progress of the in-flight (or last)
// device-code link.
func (s *Service) MicrosoftDeviceCodeStatus() DeviceCodeStatusDto {
	s.mu.Lock()
	defer s.mu.Unlock()
	return DeviceCodeStatusDto{Status: s.deviceLink.status}
}

func (s *Service) beginDeviceLink() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deviceLink.generation++
	s.deviceLink.status = DeviceCodePending
	return s.deviceLink.generation
}

func (s *Service) isCurrentDeviceLink(linkGeneration int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deviceLink.generation == linkGeneration
}

func (s *Service) finishDeviceLink(linkGeneration int, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deviceLink.generation != linkGeneration {
		return
	}
	s.deviceLink.status = status
}

func (s *Service) failDeviceLink(linkGeneration int, reason string, err error) {
	applog.ErrorWithStack("email: microsoft device code link failed", err, "reason", reason)
	s.finishDeviceLink(linkGeneration, DeviceCodeError)
}

// pollMicrosoftToken drives the device-code grant to completion (RFC 8628):
// authorization_pending keeps polling, slow_down stretches the interval and
// expired_token gives up. A poll superseded by a newer link stops without
// touching the newer link's status.
func (s *Service) pollMicrosoftToken(linkGeneration int, deviceCode string, interval time.Duration, expiresAt time.Time) {
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
	form.Set("client_id", s.config.MicrosoftClientID)
	form.Set("device_code", deviceCode)

	for s.isCurrentDeviceLink(linkGeneration) {
		if time.Now().After(expiresAt) {
			s.finishDeviceLink(linkGeneration, DeviceCodeExpired)
			return
		}

		response, _, err := s.postForm(s.endpoints.MicrosoftToken, form)
		if err != nil {
			s.failDeviceLink(linkGeneration, "token request", err)
			return
		}

		switch {
		case response.AccessToken != "":
			s.finishMicrosoftLink(linkGeneration, response)
			return
		case response.Error == "authorization_pending":
		case response.Error == "slow_down":
			interval += 5 * time.Second
		case response.Error == "expired_token":
			s.finishDeviceLink(linkGeneration, DeviceCodeExpired)
			return
		default:
			s.failDeviceLink(linkGeneration, "token response", oauthError("microsoft device code", response.Error))
			return
		}

		time.Sleep(interval)
	}
}

func (s *Service) finishMicrosoftLink(linkGeneration int, response tokenResponse) {
	address, err := emailFromIDToken(response.IDToken)
	if err != nil {
		s.failDeviceLink(linkGeneration, "id_token", err)
		return
	}

	if err := s.persistLinkedAccount(ProviderMicrosoft, address, displayNameFromIDToken(response.IDToken), response.toTokenSet("")); err != nil {
		s.failDeviceLink(linkGeneration, "persist account", err)
		return
	}

	s.finishDeviceLink(linkGeneration, DeviceCodeLinked)
}

func (s *Service) refreshMicrosoftTokens(tokens TokenSet) (TokenSet, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", tokens.RefreshToken)
	form.Set("client_id", s.config.MicrosoftClientID)
	form.Set("scope", microsoftScopes)

	response, _, err := s.postForm(s.endpoints.MicrosoftToken, form)
	if err != nil {
		return TokenSet{}, err
	}
	if response.Error != "" || response.AccessToken == "" {
		return TokenSet{}, oauthError("microsoft refresh", response.Error)
	}

	return response.toTokenSet(tokens.RefreshToken), nil
}
