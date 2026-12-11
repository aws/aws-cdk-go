package awscloudwatch


// A burn-rate condition.
//
// With one window, the burn rate over WindowMinutes is compared with the thresholds. With ShortWindowMinutes as well, the lower of the two burn rates is compared, so the alert changes state only when both windows breach. Specify at least one of WarningThreshold and CriticalThreshold. Each is breached at or above its value.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sloBurnRateConditionProperty := &SloBurnRateConditionProperty{
//   	WindowMinutes: jsii.Number(123),
//
//   	// the properties below are optional
//   	CriticalThreshold: jsii.Number(123),
//   	ShortWindowMinutes: jsii.Number(123),
//   	WarningThreshold: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloburnratecondition.html
//
type CfnAlert_SloBurnRateConditionProperty struct {
	// The burn-rate window, in minutes.
	//
	// A multiple of 5, from 5 through 10080 (7 days). WindowMinutes x 60 must be at least Evaluation IntervalSeconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloburnratecondition.html#cfn-cloudwatch-alert-sloburnratecondition-windowminutes
	//
	WindowMinutes *float64 `field:"required" json:"windowMinutes" yaml:"windowMinutes"`
	// The alert is CRITICAL when the burn rate reaches this multiple of the sustainable rate.
	//
	// Greater than 0, and greater than WarningThreshold when both are set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloburnratecondition.html#cfn-cloudwatch-alert-sloburnratecondition-criticalthreshold
	//
	CriticalThreshold *float64 `field:"optional" json:"criticalThreshold" yaml:"criticalThreshold"`
	// The short window of a pair, in minutes.
	//
	// A multiple of 5, from 5 through 10080, and shorter than WindowMinutes. Omit for a single window. Recommended pairs: 60/5, 360/30, 1440/60 and 4320/360.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloburnratecondition.html#cfn-cloudwatch-alert-sloburnratecondition-shortwindowminutes
	//
	ShortWindowMinutes *float64 `field:"optional" json:"shortWindowMinutes" yaml:"shortWindowMinutes"`
	// The alert is WARNING when the burn rate reaches this multiple of the sustainable rate.
	//
	// Greater than 0.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloburnratecondition.html#cfn-cloudwatch-alert-sloburnratecondition-warningthreshold
	//
	WarningThreshold *float64 `field:"optional" json:"warningThreshold" yaml:"warningThreshold"`
}

