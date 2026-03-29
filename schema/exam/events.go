package exam

// Published event types for exam-service.
const (
	EventExaminationCreated = "exam.examination.created"
	EventExaminationUpdated = "exam.examination.updated"
	EventExaminationDeleted = "exam.examination.deleted"
	EventTestFormPublished  = "exam.test_form.published"
	EventTestSessionCreated = "exam.test_session.created"
	EventTestSessionStarted = "exam.test_session.started"
	EventTestSessionEnded   = "exam.test_session.ended"
	EventTestPaperCreated   = "exam.test_paper.created"
	EventTestPaperSubmitted = "exam.test_paper.submitted"
	EventTestPaperGraded    = "exam.test_paper.graded"
)

// Aggregate types.
const (
	AggregateExamination      = "Examination"
	AggregateTestForm         = "TestForm"
	AggregateTestAdmin        = "TestAdministration"
	AggregateTestSession      = "TestSession"
	AggregateTestRegistration = "TestRegistration"
	AggregateTestPaper        = "TestPaper"
)
