package auth

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/i18n"
	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	confirmTTL     = 24 * time.Hour
	confirmPrefix  = "c~"
	confirmPurpose = "signup"
)

type signupClaim struct {
	Purpose string `json:"p"`
	Email   string `json:"e"`
	Expires int64  `json:"x"`
}

func (s *Service) sendSignupConfirm(w http.ResponseWriter, r *http.Request, email string) error {
	base := strings.TrimRight(s.settings.Get("instance.public_url"), "/")
	// The link must never be built from the request's Host header: whoever sends the request chooses it.
	if base == "" || s.mailer == nil || !s.mailer.Enabled() {
		return httpx.Fail(http.StatusForbidden, "signup_unconfirmable",
			"this server cannot confirm email addresses (it needs mail and a public address set up): ask for an invitation or use single sign-on")
	}
	var exists int
	if err := s.st.R.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return httpx.Fail(http.StatusConflict, "email_taken", "an account with this email already exists")
	}
	raw, err := json.Marshal(signupClaim{Purpose: confirmPurpose, Email: email, Expires: time.Now().Add(confirmTTL).UnixMilli()})
	if err != nil {
		return err
	}
	link := base + "/invite/" + confirmPrefix + base64.RawURLEncoding.EncodeToString([]byte(s.box.Seal(string(raw))))
	first, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	first, _, _ = strings.Cut(first, ";")
	lang, _ := i18n.Resolve(first)
	name := s.settings.Get("instance.name")
	body := i18n.T(lang, "Open this link to finish creating your account on %s:\n%s\n\nThe link works for 24 hours. If you did not ask for it, ignore this message.\n", name, link)
	if err := s.mailer.Send(r.Context(), email, i18n.T(lang, "Confirm your email for %s", name), body); err != nil {
		s.log.Warn("signup confirmation email failed", "err", err)
		return httpx.Fail(http.StatusBadGateway, "confirm_mail_failed", "the confirmation email could not be sent")
	}
	httpx.JSON(w, http.StatusAccepted, map[string]any{"confirm": true})
	return nil
}

func (s *Service) signupClaimEmail(ctx context.Context, token string) (string, error) {
	invalid := httpx.Fail(http.StatusNotFound, "invite_invalid", "this invitation does not exist or was already used")
	sealed, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, confirmPrefix))
	if err != nil {
		return "", invalid
	}
	plain, err := s.box.Unseal(string(sealed))
	if err != nil {
		return "", invalid
	}
	var c signupClaim
	if json.Unmarshal([]byte(plain), &c) != nil || c.Purpose != confirmPurpose || c.Email == "" {
		return "", invalid
	}
	if c.Expires < store.NowMS() {
		return "", httpx.Fail(http.StatusGone, "invite_expired", "this invitation has expired")
	}
	if s.SAMLOnly() || !s.SignupAllowed(c.Email) {
		return "", invalid
	}
	var exists int
	if err := s.st.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = ?", c.Email).Scan(&exists); err != nil {
		return "", err
	}
	if exists > 0 {
		return "", httpx.Fail(http.StatusGone, "invite_used", "this invitation was already used")
	}
	return c.Email, nil
}

func (s *Service) handleGetConfirm(w http.ResponseWriter, r *http.Request, token string) error {
	email, err := s.signupClaimEmail(r.Context(), token)
	if err != nil {
		return err
	}
	name := s.settings.Get("instance.name")
	out := map[string]any{
		"workspace":      map[string]string{"name": name, "icon": ""},
		"inviter":        name,
		"role":           "member",
		"email":          email,
		"account_exists": false,
	}
	httpx.JSON(w, http.StatusOK, out)
	return nil
}

func (s *Service) handleAcceptConfirm(w http.ResponseWriter, r *http.Request, token string) error {
	ctx := r.Context()
	email, err := s.signupClaimEmail(ctx, token)
	if err != nil {
		return err
	}
	var in acceptInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	name, err := cleanName(in.Name)
	if err != nil {
		return err
	}
	if !ValidPassword(in.Password) {
		return errPassword
	}
	var id string
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		id, err = s.createUser(ctx, tx, email, name, in.Password, "member", true)
		return err
	})
	if err != nil {
		return err
	}
	if err := s.StartSession(ctx, w, r, id); err != nil {
		return err
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"workspace_id": ""})
	return nil
}
