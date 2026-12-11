package awscloudwatch


// What changes the alert's state.
//
// Specify exactly one of BurnRate and ErrorBudget.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sloAlertConditionProperty := &SloAlertConditionProperty{
//   	BurnRate: &SloBurnRateConditionProperty{
//   		WindowMinutes: jsii.Number(123),
//
//   		// the properties below are optional
//   		CriticalThreshold: jsii.Number(123),
//   		ShortWindowMinutes: jsii.Number(123),
//   		WarningThreshold: jsii.Number(123),
//   	},
//   	ErrorBudget: &SloErrorBudgetConditionProperty{
//   		CriticalThreshold: jsii.Number(123),
//   		WarningThreshold: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloalertcondition.html
//
type CfnAlert_SloAlertConditionProperty struct {
	// A burn-rate condition.
	//
	// With one window, the burn rate over WindowMinutes is compared with the thresholds. With ShortWindowMinutes as well, the lower of the two burn rates is compared, so the alert changes state only when both windows breach. Specify at least one of WarningThreshold and CriticalThreshold. Each is breached at or above its value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloalertcondition.html#cfn-cloudwatch-alert-sloalertcondition-burnrate
	//
	BurnRate interface{} `field:"optional" json:"burnRate" yaml:"burnRate"`
	// An error-budget condition on the share of the error budget used over the SLO's window, from 0 to 1.
	//
	// Specify at least one of WarningThreshold and CriticalThreshold. Each is breached at or above its value. A CriticalThreshold of 1 is breached when the SLO misses its target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloalertcondition.html#cfn-cloudwatch-alert-sloalertcondition-errorbudget
	//
	ErrorBudget interface{} `field:"optional" json:"errorBudget" yaml:"errorBudget"`
}

