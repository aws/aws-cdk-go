package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

// Properties for creating a log alarm.
//
// Example:
//   import logs "github.com/aws/aws-cdk-go/awscdk"
//
//   var logGroup LogGroup
//
//
//   cloudwatch.NewLogAlarm(this, jsii.String("ErrorRateAlarm"), &LogAlarmProps{
//   	Threshold: jsii.Number(5),
//   	QueryResultsToEvaluate: jsii.Number(1),
//   	QueryString: jsii.String("fields @message | filter @message like /ERROR/"),
//   	AggregationExpression: jsii.String("count(*)"),
//   	LogGroups: &[]ILogGroupRef{
//   		logGroup,
//   	},
//   	ScheduleRate: awscdk.Duration_Minutes(jsii.Number(5)),
//   	WarmUp: &LogAlarmWarmUp{
//   		WarmUpPeriod: awscdk.Duration_*Minutes(jsii.Number(30)),
//   	},
//   })
//
type LogAlarmProps struct {
	// The aggregation expression applied to the query results.
	//
	// For example `count(*)` or `avg(latency) by host`.
	//
	// Between 1 and 2048 characters.
	AggregationExpression *string `field:"required" json:"aggregationExpression" yaml:"aggregationExpression"`
	// The number of most recent query results to evaluate.
	//
	// This is the "N" of the M-out-of-N evaluation and must be between 1 and 100.
	QueryResultsToEvaluate *float64 `field:"required" json:"queryResultsToEvaluate" yaml:"queryResultsToEvaluate"`
	// The query to run against the log groups.
	//
	// Between 1 and 10000 characters.
	QueryString *string `field:"required" json:"queryString" yaml:"queryString"`
	// How often the scheduled query runs.
	//
	// Must be a whole number of minutes, and at least 1 minute. It is rendered to a
	// `rate(...)` schedule expression in the largest unit that divides it evenly:
	// days, hours, or minutes.
	//
	// The rate must be known at synthesis time. To use a rate that is only known at
	// deploy time, pass a literal rate here and override
	// `ScheduledQueryConfiguration.ScheduleConfiguration.ScheduleExpression` on the
	// underlying `CfnLogAlarm`.
	ScheduleRate awscdk.Duration `field:"required" json:"scheduleRate" yaml:"scheduleRate"`
	// The value against which the aggregated query result is compared.
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// Matching log lines to include in alarm notifications.
	// Default: - no log lines are included in notifications.
	//
	ActionLogLines *LogAlarmActionLogLines `field:"optional" json:"actionLogLines" yaml:"actionLogLines"`
	// Whether the actions for this alarm are enabled.
	// Default: true.
	//
	ActionsEnabled *bool `field:"optional" json:"actionsEnabled" yaml:"actionsEnabled"`
	// Description for the alarm.
	// Default: - No description.
	//
	AlarmDescription *string `field:"optional" json:"alarmDescription" yaml:"alarmDescription"`
	// Name of the alarm.
	//
	// Must be between 1 and 255 characters. Changing the name of an existing
	// alarm replaces it, because the name is the alarm's physical identifier.
	//
	// A literal name also scopes the trust policy of the automatically created log
	// line role to this alarm. With a generated name, that trust policy matches any
	// alarm in the account and region.
	// Default: - Automatically generated name.
	//
	AlarmName *string `field:"optional" json:"alarmName" yaml:"alarmName"`
	// The comparison used to test the aggregated query result against the threshold.
	//
	// Must be one of the static-threshold operators:
	// - GREATER_THAN_OR_EQUAL_TO_THRESHOLD
	// - GREATER_THAN_THRESHOLD
	// - LESS_THAN_THRESHOLD
	// - LESS_THAN_OR_EQUAL_TO_THRESHOLD.
	// Default: ComparisonOperator.GREATER_THAN_OR_EQUAL_TO_THRESHOLD
	//
	ComparisonOperator ComparisonOperator `field:"optional" json:"comparisonOperator" yaml:"comparisonOperator"`
	// The log groups that the query runs against.
	//
	// Between 1 and 50 log groups. Omit this only when `queryString` selects the log
	// groups itself; the service rejects a query at deploy time if neither names them.
	//
	// The query permissions granted to `scheduledQueryRole` follow this property. They
	// are scoped to these log groups when it is set, and to every log group in the
	// account and region when it is not, because a query that selects its own log
	// groups resolves them each time it runs.
	//
	// A query that selects log groups outside this list fails at run time with an
	// access-denied error. The permissions only cover the log groups named here.
	//
	// The permissions are granted on each log group's `logGroupArn`, which must end with
	// `:*`, as the ARNs of `LogGroup` and its imports do.
	//
	// Log groups defined outside the current app can be referenced with
	// `LogGroup.fromLogGroupName()` or `LogGroup.fromLogGroupArn()`. A log group in another
	// account must be referenced by ARN, because only an ARN carries the account. Set up
	// cross-account observability between the monitoring account and the source account
	// before querying across accounts.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-cloudwatch-logalarm.html
	//
	// Default: - no log groups; the query must select its own.
	//
	LogGroups *[]interfacesawslogs.ILogGroupRef `field:"optional" json:"logGroups" yaml:"logGroups"`
	// The number of breaching query results within the evaluation window that put the alarm into ALARM state.
	//
	// This is the "M" of the M-out-of-N evaluation and must not exceed
	// `queryResultsToEvaluate`.
	// Default: - `queryResultsToEvaluate`, so every evaluated result must breach.
	//
	QueryResultsToAlarm *float64 `field:"optional" json:"queryResultsToAlarm" yaml:"queryResultsToAlarm"`
	// The IAM role that CloudWatch's scheduled-query service (`logs.amazonaws.com`) assumes to run the query.
	//
	// Condition its trust policy on `aws:SourceAccount` and `aws:SourceArn`, as the
	// automatically created role does, to prevent confused-deputy access.
	//
	// The construct adds the query permissions to this role, so it must be mutable.
	// A role imported with `Role.fromRoleArn(..., { mutable: false })` discards those
	// additions silently, and the query then fails at runtime; attach the permissions
	// to such a role yourself.
	//
	// Typed as `IRole` rather than `IRoleRef & IGrantable` because the role, including the
	// one this construct creates, is exposed as a public property that callers extend, for
	// example with `addManagedPolicy()` or a grant. jsii allows intersection types only as
	// inputs, so exposing it requires the full `IRole`.
	//
	// [disable-awslint:prefer-ref-interface].
	// Default: - a role that CloudWatch Logs can assume to run the query is created automatically.
	//
	ScheduledQueryRole awsiam.IRole `field:"optional" json:"scheduledQueryRole" yaml:"scheduledQueryRole"`
	// Tags to apply to the scheduled query that backs the alarm.
	//
	// The scheduled query is a separate CloudWatch Logs resource, so these are
	// independent of the tags applied to the alarm itself through `tags`.
	// At most 50 tags.
	// Default: - no tags.
	//
	ScheduledQueryTags *map[string]*string `field:"optional" json:"scheduledQueryTags" yaml:"scheduledQueryTags"`
	// How far into the past the query window ends, relative to each run.
	//
	// Must be between 0 seconds and 2592000 seconds (30 days), and less than
	// `scheduleStartTimeOffset`.
	//
	// An offset whose amount is only known at deploy time must be given as
	// `Duration.seconds()`.
	// Default: - 0 seconds, so each window ends at the run's scheduled time.
	//
	ScheduleEndTimeOffset awscdk.Duration `field:"optional" json:"scheduleEndTimeOffset" yaml:"scheduleEndTimeOffset"`
	// How far into the past the query window starts, relative to each run.
	//
	// Must be between 1 second and 2592000 seconds (30 days).
	//
	// An offset whose amount is only known at deploy time must be given as
	// `Duration.seconds()`.
	// Default: - `scheduleRate`, so consecutive runs evaluate adjacent windows with no gaps
	// or overlap.
	//
	ScheduleStartTimeOffset awscdk.Duration `field:"optional" json:"scheduleStartTimeOffset" yaml:"scheduleStartTimeOffset"`
	// Tags to apply to the alarm.
	//
	// These do not apply to the scheduled query that backs the alarm, which is tagged
	// through `scheduledQueryTags`. At most 50 tags.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// How the alarm treats missing query results.
	// Default: TreatMissingData.MISSING
	//
	TreatMissingData TreatMissingData `field:"optional" json:"treatMissingData" yaml:"treatMissingData"`
	// Delays alarm evaluation after the alarm is created or updated.
	//
	// A warm-up period reduces alarm noise while a new resource or service starts
	// publishing data.
	// Default: - the alarm evaluates as soon as it has data.
	//
	WarmUp *LogAlarmWarmUp `field:"optional" json:"warmUp" yaml:"warmUp"`
}

