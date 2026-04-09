package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Exam-Online-Project/go-pkg/schema/auth"
	"github.com/Exam-Online-Project/go-pkg/schema/author"
	"github.com/Exam-Online-Project/go-pkg/schema/exam"
	"github.com/Exam-Online-Project/go-pkg/schema/qbank"
	"github.com/Exam-Online-Project/go-pkg/schema/user"
)

func TestTopicConstants(t *testing.T) {
	assert.Equal(t, "auth-events", TopicAuthEvents)
	assert.Equal(t, "author-events", TopicAuthorEvents)
	assert.Equal(t, "user-events", TopicUserEvents)
	assert.Equal(t, "qbank-events", TopicQBankEvents)
	assert.Equal(t, "exam-events", TopicExamEvents)
}

func TestAuthEventConstants(t *testing.T) {
	assert.Equal(t, "auth.account.registered", auth.EventAccountRegistered)
	assert.Equal(t, "auth.account.activated", auth.EventAccountActivated)
	assert.Equal(t, "auth.account.logged_in", auth.EventAccountLoggedIn)
	assert.Equal(t, "auth.account.locked", auth.EventAccountLocked)
	assert.Equal(t, "auth.account.unlocked", auth.EventAccountUnlocked)
	assert.Equal(t, "auth.password.changed", auth.EventPasswordChanged)
	assert.Equal(t, "auth.password.reset_requested", auth.EventPasswordResetRequested)
	assert.Equal(t, "auth.mfa.enabled", auth.EventMFAEnabled)
	assert.Equal(t, "auth.mfa.disabled", auth.EventMFADisabled)
	assert.Equal(t, "auth.oauth.linked", auth.EventOAuthLinked)
	assert.Equal(t, "Account", auth.AggregateAccount)
}

func TestAuthorEventConstants(t *testing.T) {
	assert.Equal(t, "author.role.created", author.EventRoleCreated)
	assert.Equal(t, "author.role.updated", author.EventRoleUpdated)
	assert.Equal(t, "author.role.deleted", author.EventRoleDeleted)
	assert.Equal(t, "author.role.assigned", author.EventRoleAssigned)
	assert.Equal(t, "author.role.revoked", author.EventRoleRevoked)
	assert.Equal(t, "author.permission.created", author.EventPermissionCreated)
	assert.Equal(t, "author.permission.updated", author.EventPermissionUpdated)
	assert.Equal(t, "author.permission.deleted", author.EventPermissionDeleted)
	assert.Equal(t, "author.permission.granted", author.EventPermissionGranted)
	assert.Equal(t, "author.permission.revoked", author.EventPermissionRevoked)
	assert.Equal(t, "author.resource.created", author.EventResourceCreated)
	assert.Equal(t, "author.resource.updated", author.EventResourceUpdated)
	assert.Equal(t, "author.resource.deleted", author.EventResourceDeleted)
	assert.Equal(t, "author.access.checked", author.EventAccessChecked)
	assert.Equal(t, "Role", author.AggregateRole)
	assert.Equal(t, "Permission", author.AggregatePermission)
	assert.Equal(t, "Resource", author.AggregateResource)
	assert.Equal(t, "Policy", author.AggregatePolicy)
}

func TestUserEventConstants(t *testing.T) {
	assert.Equal(t, "user.user.created", user.EventUserCreated)
	assert.Equal(t, "user.user.updated", user.EventUserUpdated)
	assert.Equal(t, "user.user.deleted", user.EventUserDeleted)
	assert.Equal(t, "user.organization.created", user.EventOrganizationCreated)
	assert.Equal(t, "user.organization.updated", user.EventOrganizationUpdated)
	assert.Equal(t, "user.organization.deleted", user.EventOrganizationDeleted)
	assert.Equal(t, "user", user.AggregateUser)
	assert.Equal(t, "organization", user.AggregateOrganization)
}

func TestQBankEventConstants(t *testing.T) {
	assert.Equal(t, "qbank.question.created", qbank.EventQuestionCreated)
	assert.Equal(t, "qbank.question.updated", qbank.EventQuestionUpdated)
	assert.Equal(t, "qbank.question.deleted", qbank.EventQuestionDeleted)
	assert.Equal(t, "qbank.question.approved", qbank.EventQuestionApproved)
	assert.Equal(t, "qbank.question.rejected", qbank.EventQuestionRejected)
	assert.Equal(t, "qbank.question.question_code_updated", qbank.EventQuestionCodeUpdated)
	assert.Equal(t, "qbank.question_bank.created", qbank.EventQuestionBankCreated)
	assert.Equal(t, "qbank.question_bank.updated", qbank.EventQuestionBankUpdated)
	assert.Equal(t, "qbank.question_bank.deleted", qbank.EventQuestionBankDeleted)
	assert.Equal(t, "qbank.tos.created", qbank.EventTOSCreated)
	assert.Equal(t, "qbank.tos.updated", qbank.EventTOSUpdated)
	assert.Equal(t, "qbank.tos.approved", qbank.EventTOSApproved)
	assert.Equal(t, "qbank.tos.rejected", qbank.EventTOSRejected)
	assert.Equal(t, "qbank.tos.deleted", qbank.EventTOSDeleted)
	assert.Equal(t, "qbank.knowledge_unit.created", qbank.EventKnowledgeUnitCreated)
	assert.Equal(t, "qbank.knowledge_unit.updated", qbank.EventKnowledgeUnitUpdated)
	assert.Equal(t, "qbank.knowledge_unit.deleted", qbank.EventKnowledgeUnitDeleted)
	assert.Equal(t, "qbank.topic.created", qbank.EventTopicCreated)
	assert.Equal(t, "qbank.topic.updated", qbank.EventTopicUpdated)
	assert.Equal(t, "qbank.topic.deleted", qbank.EventTopicDeleted)
	assert.Equal(t, "qbank.question_pool.created", qbank.EventQuestionPoolCreated)
	assert.Equal(t, "qbank.question_pool.updated", qbank.EventQuestionPoolUpdated)
	assert.Equal(t, "qbank.question_pool.deleted", qbank.EventQuestionPoolDeleted)
	assert.Equal(t, "Question", qbank.AggregateQuestion)
	assert.Equal(t, "QuestionBank", qbank.AggregateQuestionBank)
	assert.Equal(t, "TOS", qbank.AggregateTOS)
	assert.Equal(t, "KnowledgeUnit", qbank.AggregateKnowledgeUnit)
	assert.Equal(t, "Topic", qbank.AggregateTopic)
	assert.Equal(t, "QuestionPool", qbank.AggregateQuestionPool)
}

func TestExamEventConstants(t *testing.T) {
	assert.Equal(t, "exam.examination.created", exam.EventExaminationCreated)
	assert.Equal(t, "exam.examination.updated", exam.EventExaminationUpdated)
	assert.Equal(t, "exam.examination.deleted", exam.EventExaminationDeleted)
	assert.Equal(t, "exam.test_form.published", exam.EventTestFormPublished)
	assert.Equal(t, "exam.test_session.created", exam.EventTestSessionCreated)
	assert.Equal(t, "exam.test_session.started", exam.EventTestSessionStarted)
	assert.Equal(t, "exam.test_session.ended", exam.EventTestSessionEnded)
	assert.Equal(t, "exam.test_paper.created", exam.EventTestPaperCreated)
	assert.Equal(t, "exam.test_paper.submitted", exam.EventTestPaperSubmitted)
	assert.Equal(t, "exam.test_paper.graded", exam.EventTestPaperGraded)
	assert.Equal(t, "Examination", exam.AggregateExamination)
	assert.Equal(t, "TestForm", exam.AggregateTestForm)
	assert.Equal(t, "TestAdministration", exam.AggregateTestAdmin)
	assert.Equal(t, "TestSession", exam.AggregateTestSession)
	assert.Equal(t, "TestRegistration", exam.AggregateTestRegistration)
	assert.Equal(t, "TestPaper", exam.AggregateTestPaper)
}
