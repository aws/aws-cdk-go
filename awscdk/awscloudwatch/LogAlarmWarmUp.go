package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Warm-up behavior for a log alarm.
//
// During the warm-up period the alarm stays in `INSUFFICIENT_DATA` and does not
// perform alarm actions.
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
type LogAlarmWarmUp struct {
	// The length of the warm-up period.
	//
	// Between 1 minute and 2880 minutes, which is 48 hours. Changing this after the
	// warm-up period has ended does not restart it.
	//
	// A period whose amount is only known at deploy time must be given as
	// `Duration.minutes()`, because a duration built from a token cannot be converted
	// between units.
	WarmUpPeriod awscdk.Duration `field:"required" json:"warmUpPeriod" yaml:"warmUpPeriod"`
	// Whether the alarm waits for the whole warm-up period before it starts evaluating.
	//
	// When true the alarm waits for the full period even if data arrives earlier. When
	// false the alarm ends the warm-up period as soon as it has enough data to fill its
	// evaluation window.
	// Default: false.
	//
	OnlyStartEvaluatingAfterWarmUpPeriodEnds *bool `field:"optional" json:"onlyStartEvaluatingAfterWarmUpPeriodEnds" yaml:"onlyStartEvaluatingAfterWarmUpPeriodEnds"`
}

