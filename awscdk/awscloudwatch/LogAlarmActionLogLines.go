package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
)

// Matching log lines to include in the notifications of a log alarm.
//
// Example:
//   import logs "github.com/aws/aws-cdk-go/awscdk"
//
//   var logGroup LogGroup
//
//
//   cloudwatch.NewLogAlarm(this, jsii.String("ErrorRateAlarm"), &LogAlarmProps{
//   	Threshold: jsii.Number(5),
//   	ComparisonOperator: cloudwatch.ComparisonOperator_GREATER_THAN_THRESHOLD,
//   	QueryResultsToEvaluate: jsii.Number(3),
//   	QueryResultsToAlarm: jsii.Number(2),
//   	ActionLogLines: &LogAlarmActionLogLines{
//   		Count: jsii.Number(10),
//   	},
//   	QueryString: jsii.String("fields @message | filter @message like /ERROR/"),
//   	AggregationExpression: jsii.String("count(*)"),
//   	LogGroups: &[]ILogGroupRef{
//   		logGroup,
//   	},
//   	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
//   })
//
type LogAlarmActionLogLines struct {
	// The number of matching log lines to include in alarm notifications.
	//
	// Must be between 1 and 50.
	//
	// The included log lines are delivered verbatim to the alarm action targets
	// (e.g. an SNS topic or Lambda), which may reach a wider audience than the
	// source log group. Shape the output with `fields`, apply CloudWatch Logs data
	// protection / masking for sensitive data, and restrict and encrypt the targets.
	Count *float64 `field:"required" json:"count" yaml:"count"`
	// The IAM role that CloudWatch (`cloudwatch.amazonaws.com`) assumes to read the log lines included in notifications.
	//
	// Condition its trust policy on `aws:SourceAccount` and `aws:SourceArn`, as the
	// automatically created role does, to prevent confused-deputy access.
	//
	// The construct adds the log-line read permission to this role, so it must be
	// mutable. A role imported with `Role.fromRoleArn(..., { mutable: false })`
	// discards that addition silently.
	//
	// Typed as `IRole` rather than `IRoleRef & IGrantable` because the role, including the
	// one this construct creates, is exposed as a public property that callers extend, for
	// example with `addManagedPolicy()` or a grant. jsii allows intersection types only as
	// inputs, so exposing it requires the full `IRole`.
	//
	// [disable-awslint:prefer-ref-interface].
	// Default: - a role that CloudWatch can assume to read the log lines is created automatically.
	//
	Role awsiam.IRole `field:"optional" json:"role" yaml:"role"`
}

