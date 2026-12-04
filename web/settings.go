package web

import (
	"net/http"
	"strings"

	"github.com/bitxeno/atvloadly/internal/app"
	"github.com/gofiber/fiber/v2"
)

// safeUpdateSettings is the update section exposed through GET /api/settings.
// The plaintext token, its sealed blob and any mask are never returned;
// callers only learn whether a token is configured.
type safeUpdateSettings struct {
	CheckInterval  int  `json:"check_interval"`
	ReleaseNotify  bool `json:"release_notify"`
	GitHubTokenSet bool `json:"github_token_set"`
}

// safeSettingsResponse mirrors app.SettingsConfiguration but replaces the
// update section with its safe projection.
type safeSettingsResponse struct {
	Task         any                `json:"task"`
	Update       safeUpdateSettings `json:"update"`
	Notification any                `json:"notification"`
	Network      any                `json:"network"`
	Advanced     any                `json:"advanced"`
}

func safeSettings() safeSettingsResponse {
	s := app.SettingsSnapshot()
	update := safeUpdateSettings{
		CheckInterval:  s.Update.CheckInterval,
		ReleaseNotify:  s.Update.ReleaseNotify,
		GitHubTokenSet: app.GitHubTokenConfigured(),
	}
	return safeSettingsResponse{
		Task:         s.Task,
		Update:       update,
		Notification: s.Notification,
		Network:      s.Network,
		Advanced:     s.Advanced,
	}
}

// updateSettingsRequest accepts the new flat payload and the legacy nested
// update object sent by older frontends. A present but blank github_token
// removes the stored token; an absent one keeps it.
type updateSettingsRequest struct {
	CheckInterval    *int    `json:"check_interval"`
	ReleaseNotify    *bool   `json:"release_notify"`
	GitHubToken      *string `json:"github_token"`
	ClearGitHubToken bool    `json:"clear_github_token"`
	Update           *struct {
		CheckInterval *int    `json:"check_interval"`
		GitHubToken   *string `json:"github_token"`
	} `json:"update"`
}

func saveUpdateSettings(c *fiber.Ctx, reloadTask func() error) error {
	var req updateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusOK).JSON(apiError("Invalid argument. error: " + err.Error()))
	}

	current := app.SettingsSnapshot()
	interval := current.Update.CheckInterval
	if req.CheckInterval != nil {
		interval = *req.CheckInterval
	} else if req.Update != nil && req.Update.CheckInterval != nil {
		interval = *req.Update.CheckInterval
	}
	switch interval {
	case 0, 1, 3, 6, 12, 24:
	default:
		return c.Status(http.StatusOK).JSON(apiError("invalid check interval"))
	}
	app.MutateSettings(func(s *app.SettingsConfiguration) {
		s.Update.CheckInterval = interval
		// An absent release_notify keeps the current choice.
		if req.ReleaseNotify != nil {
			s.Update.ReleaseNotify = *req.ReleaseNotify
		}
	})

	tokenProvided := req.ClearGitHubToken
	tokenValue := ""
	if req.GitHubToken != nil {
		tokenProvided = true
		tokenValue = strings.TrimSpace(*req.GitHubToken)
	} else if req.Update != nil && req.Update.GitHubToken != nil {
		tokenProvided = true
		tokenValue = strings.TrimSpace(*req.Update.GitHubToken)
	}

	if req.ClearGitHubToken {
		app.DeleteGitHubToken()
	} else if tokenProvided {
		// Saving an empty value removes the token.
		if tokenValue == "" {
			app.DeleteGitHubToken()
		} else if err := app.SetGitHubToken(tokenValue); err != nil {
			return c.Status(http.StatusOK).JSON(apiError(err.Error()))
		}
	}
	// An absent github_token keeps the stored token.

	if err := reloadTask(); err != nil {
		return c.Status(http.StatusOK).JSON(apiError(err.Error()))
	}

	app.SaveSettings()
	return c.Status(http.StatusOK).JSON(apiSuccess(true))
}
