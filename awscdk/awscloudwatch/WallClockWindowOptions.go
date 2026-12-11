package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Options for a wall clock evaluation window.
//
// Example:
//   var metric Metric
//
//
//   cloudwatch.NewAlarm(this, jsii.String("WallClockAlarm"), &AlarmProps{
//   	Metric: metric.With(&MetricOptions{
//   		Period: awscdk.Duration_Hours(jsii.Number(1)),
//   	}),
//   	Threshold: jsii.Number(100),
//   	EvaluationPeriods: jsii.Number(1),
//   	EvaluationWindow: cloudwatch.EvaluationWindow_WallClockWindow(&WallClockWindowOptions{
//   		TimeZone: awscdk.TimeZone_AMERICA_NEW_YORK(),
//   	}),
//   })
//
type WallClockWindowOptions struct {
	// The time zone that determines where the clock boundaries fall.
	//
	// Use a predefined IANA zone (e.g. `TimeZone.AMERICA_NEW_YORK`), or `TimeZone.of()` for a
	// fixed UTC offset such as `'+05:30'`.
	// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation-window.html#wall-clock-timezone
	//
	// Default: - UTC.
	//
	TimeZone awscdk.TimeZone `field:"optional" json:"timeZone" yaml:"timeZone"`
}

