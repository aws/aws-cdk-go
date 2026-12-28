package awscloudwatch


// Properties needed to make an alarm from a metric.
//
// Example:
//   var flow Flow
//   var stack Stack
//
//
//   // Create a CloudWatch alarm on source bitrate
//   alarm := flow.metricSourceBitrate().CreateAlarm(stack, jsii.String("LowBitrate"), &CreateAlarmOptions{
//   	Threshold: jsii.Number(1000000),
//   	EvaluationPeriods: jsii.Number(1),
//   })
//
//   // Monitor unrecovered packets
//   flow.metricSourceNotRecoveredPackets().CreateAlarm(stack, jsii.String("PacketLoss"), &CreateAlarmOptions{
//   	Threshold: jsii.Number(100),
//   	EvaluationPeriods: jsii.Number(2),
//   })
//
//   // Track total packets with custom options
//   totalPackets := flow.metricSourceTotalPackets(&MetricOptions{
//   	Statistic: jsii.String("sum"),
//   	Period: awscdk.Duration_Minutes(jsii.Number(5)),
//   })
//
type CreateAlarmOptions struct {
	// The number of periods over which data is compared to the specified threshold.
	EvaluationPeriods *float64 `field:"required" json:"evaluationPeriods" yaml:"evaluationPeriods"`
	// The value against which the specified statistic is compared.
	Threshold *float64 `field:"required" json:"threshold" yaml:"threshold"`
	// Whether the actions for this alarm are enabled.
	// Default: true.
	//
	ActionsEnabled *bool `field:"optional" json:"actionsEnabled" yaml:"actionsEnabled"`
	// Description for the alarm.
	// Default: No description.
	//
	AlarmDescription *string `field:"optional" json:"alarmDescription" yaml:"alarmDescription"`
	// Name of the alarm.
	// Default: Automatically generated name.
	//
	AlarmName *string `field:"optional" json:"alarmName" yaml:"alarmName"`
	// Comparison to use to check if metric is breaching.
	// Default: GreaterThanOrEqualToThreshold.
	//
	ComparisonOperator ComparisonOperator `field:"optional" json:"comparisonOperator" yaml:"comparisonOperator"`
	// The number of datapoints that must be breaching to trigger the alarm.
	//
	// This is used only if you are setting an "M
	// out of N" alarm. In that case, this value is the M. For more information, see Evaluating an Alarm in the Amazon
	// CloudWatch User Guide.
	// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html#alarm-evaluation
	//
	// Default: - the value of `evaluationPeriods`.
	//
	DatapointsToAlarm *float64 `field:"optional" json:"datapointsToAlarm" yaml:"datapointsToAlarm"`
	// Specifies whether to evaluate the data and potentially change the alarm state if there are too few data points to be statistically significant.
	//
	// Used only for alarms that are based on percentiles.
	// Default: - Not configured.
	//
	EvaluateLowSampleCountPercentile *string `field:"optional" json:"evaluateLowSampleCountPercentile" yaml:"evaluateLowSampleCountPercentile"`
	// The evaluation window the alarm uses to select the range of metric data it evaluates.
	//
	// Use `EvaluationWindow.wallClockWindow()` to align the evaluated range to fixed clock
	// boundaries that match the alarm's period, or `EvaluationWindow.slidingWindow()` for the
	// default behavior of evaluating the most recent data points as they arrive.
	// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation-window.html
	//
	// Default: - The alarm uses a sliding window.
	//
	EvaluationWindow EvaluationWindow `field:"optional" json:"evaluationWindow" yaml:"evaluationWindow"`
	// Sets how this alarm is to handle missing data points.
	// Default: TreatMissingData.Missing
	//
	TreatMissingData TreatMissingData `field:"optional" json:"treatMissingData" yaml:"treatMissingData"`
	// The warm-up configuration for the alarm.
	//
	// A warm-up period keeps a newly created alarm in `INSUFFICIENT_DATA`, without performing alarm
	// actions, until the period ends or enough metric data is available.
	// See: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-warm-up.html
	//
	// Default: - No warm-up period.
	//
	WarmUpConfiguration *AlarmWarmUpConfiguration `field:"optional" json:"warmUpConfiguration" yaml:"warmUpConfiguration"`
}

