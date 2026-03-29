package user

// Published event types.
const (
	EventUserCreated         = "user.user.created"
	EventUserUpdated         = "user.user.updated"
	EventUserDeleted         = "user.user.deleted"
	EventOrganizationCreated = "user.organization.created"
	EventOrganizationUpdated = "user.organization.updated"
	EventOrganizationDeleted = "user.organization.deleted"
)

// Aggregate types.
const (
	AggregateUser         = "user"
	AggregateOrganization = "organization"
)
