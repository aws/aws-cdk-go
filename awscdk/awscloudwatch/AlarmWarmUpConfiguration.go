package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// The warm-up configuration for an alarm.
//
// A warm-up period keeps a newly created alarm in `INSUFFICIENT_DATA`, without performing alarm
// actions, until the period ends or enough metric data is available. Warm-up applies once, when the
// alarm is created; changing `warmUpConfiguration` while the alarm is still warming up changes or
// ends the warm-up, and changing it after the warm-up has ended does not start a new one.
//
// Example:
//   var fn Function
//
//
//   cloudwatch.NewAlarm(this, jsii.String("Alarm"), &AlarmProps{
//   	Metric: fn.metricErrors(),
//   	Threshold: jsii.Number(100),
//   	EvaluationPeriods: jsii.Number(2),
//   	WarmUpConfiguration: &AlarmWarmUpConfiguration{
//   		WarmUpPeriod: awscdk.Duration_Minutes(jsii.Number(10)),
//   		OnlyStartEvaluatingAfterWarmUpPeriodEnds: jsii.Boolean(true),
//   	},
//   })
//
// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-warm-up.html
//
type AlarmWarmUpConfiguration struct {
	// The length of the warm-up period, as a whole number of minutes between 1 minute and 2 days.
	WarmUpPeriod awscdk.Duration `field:"required" json:"warmUpPeriod" yaml:"warmUpPeriod"`
	// Whether the alarm must wait for the full warm-up period before it starts evaluating.
	//
	// When false, the alarm starts evaluating as soon as it has enough metric data to fill its
	// evaluation window.
	// Default: false.
	//
	OnlyStartEvaluatingAfterWarmUpPeriodEnds *bool `field:"optional" json:"onlyStartEvaluatingAfterWarmUpPeriodEnds" yaml:"onlyStartEvaluatingAfterWarmUpPeriodEnds"`
}

