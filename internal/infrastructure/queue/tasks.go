package queue

const (
	// Queue names
	QueueDefault  = "default"
	QueueCritical = "critical"
	QueueLow      = "low"

	// Task types
	TypeSendRegisterVerificationEmail = "email:send_register_verification"
	TypeSendPasswordResetEmail        = "email:send_password_reset"
	TypeClickBatch                    = "click:batch"
	TypePartitionEnsure               = "click:partition_ensure"
)
