package author

// Published event types for author-service.
const (
	EventRoleCreated       = "author.role.created"
	EventRoleUpdated       = "author.role.updated"
	EventRoleDeleted       = "author.role.deleted"
	EventRoleAssigned      = "author.role.assigned"
	EventRoleRevoked       = "author.role.revoked"
	EventPermissionCreated = "author.permission.created"
	EventPermissionUpdated = "author.permission.updated"
	EventPermissionDeleted = "author.permission.deleted"
	EventPermissionGranted = "author.permission.granted"
	EventPermissionRevoked = "author.permission.revoked"
	EventResourceCreated   = "author.resource.created"
	EventResourceUpdated   = "author.resource.updated"
	EventResourceDeleted   = "author.resource.deleted"
	EventAccessChecked     = "author.access.checked"
)

// Aggregate types.
const (
	AggregateRole       = "Role"
	AggregatePermission = "Permission"
	AggregateResource   = "Resource"
	AggregatePolicy     = "Policy"
)
