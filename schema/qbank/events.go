package qbank

import "github.com/google/uuid"

// Published event types for qbank-service.
const (
	// Question events
	EventQuestionCreated     = "qbank.question.created"
	EventQuestionUpdated     = "qbank.question.updated"
	EventQuestionDeleted     = "qbank.question.deleted"
	EventQuestionApproved    = "qbank.question.approved"
	EventQuestionRejected    = "qbank.question.rejected"
	EventQuestionCodeUpdated = "qbank.question.question_code_updated"

	// Question Bank events
	EventQuestionBankCreated = "qbank.question_bank.created"
	EventQuestionBankUpdated = "qbank.question_bank.updated"
	EventQuestionBankDeleted = "qbank.question_bank.deleted"

	// TOS events
	EventTOSCreated  = "qbank.tos.created"
	EventTOSUpdated  = "qbank.tos.updated"
	EventTOSApproved = "qbank.tos.approved"
	EventTOSRejected = "qbank.tos.rejected"
	EventTOSDeleted  = "qbank.tos.deleted"

	// Knowledge Unit events
	EventKnowledgeUnitCreated = "qbank.knowledge_unit.created"
	EventKnowledgeUnitUpdated = "qbank.knowledge_unit.updated"
	EventKnowledgeUnitDeleted = "qbank.knowledge_unit.deleted"

	// Topic events
	EventTopicCreated = "qbank.topic.created"
	EventTopicUpdated = "qbank.topic.updated"
	EventTopicDeleted = "qbank.topic.deleted"

	// Question Pool events
	EventQuestionPoolCreated = "qbank.question_pool.created"
	EventQuestionPoolUpdated = "qbank.question_pool.updated"
	EventQuestionPoolDeleted = "qbank.question_pool.deleted"
)

// Aggregate types.
const (
	AggregateQuestion      = "Question"
	AggregateQuestionBank  = "QuestionBank"
	AggregateTOS           = "TOS"
	AggregateKnowledgeUnit = "KnowledgeUnit"
	AggregateTopic         = "Topic"
	AggregateQuestionPool  = "QuestionPool"
)

// QuestionCodeUpdatedPayload is the canonical payload for EventQuestionCodeUpdated.
// All producers must publish this shape; all consumers must deserialize against it.
// Fields are kept minimal — only the changed identifier plus routing context.
type QuestionCodeUpdatedPayload struct {
	ID             uuid.UUID `json:"id"`
	QuestionCode   string    `json:"questionCode"`
	OrganizationID uuid.UUID `json:"organizationId"`
}
