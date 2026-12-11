package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// The evaluation window an alarm uses to select the range of metric data it evaluates.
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
// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation-window.html
//
type EvaluationWindow interface {
}

// The jsii proxy struct for EvaluationWindow
type jsiiProxy_EvaluationWindow struct {
	_ byte // padding
}

func NewEvaluationWindow_Override(e EvaluationWindow) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_cloudwatch.EvaluationWindow",
		nil, // no parameters
		e,
	)
}

// Evaluate the most recent data points as they arrive (the default behavior).
//
// The evaluated range slides forward continuously with the arrival of new data.
// Omitting the evaluation window has the same effect.
func EvaluationWindow_SlidingWindow() EvaluationWindow {
	_init_.Initialize()

	var returns EvaluationWindow

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.EvaluationWindow",
		"slidingWindow",
		nil, // no parameters
		&returns,
	)

	return returns
}

// Align the evaluated range to fixed clock boundaries that match the alarm's period.
//
// For example the top of the hour, midnight, or the start of the calendar week, in the
// given time zone (UTC by default).
// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation-window.html#wall-clock-window
//
func EvaluationWindow_WallClockWindow(options *WallClockWindowOptions) EvaluationWindow {
	_init_.Initialize()

	if err := validateEvaluationWindow_WallClockWindowParameters(options); err != nil {
		panic(err)
	}
	var returns EvaluationWindow

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.EvaluationWindow",
		"wallClockWindow",
		[]interface{}{options},
		&returns,
	)

	return returns
}

