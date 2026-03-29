package auth

// Published event types for authen-service.
const (
	EventAccountRegistered      = "auth.account.registered"
	EventAccountActivated       = "auth.account.activated"
	EventAccountLoggedIn        = "auth.account.logged_in"
	EventAccountLocked          = "auth.account.locked"
	EventAccountUnlocked        = "auth.account.unlocked"
	EventPasswordChanged        = "auth.password.changed"
	EventPasswordResetRequested = "auth.password.reset_requested"
	EventMFAEnabled             = "auth.mfa.enabled"
	EventMFADisabled            = "auth.mfa.disabled"
	EventOAuthLinked            = "auth.oauth.linked"
)

// Aggregate types.
const (
	AggregateAccount = "Account"
)
