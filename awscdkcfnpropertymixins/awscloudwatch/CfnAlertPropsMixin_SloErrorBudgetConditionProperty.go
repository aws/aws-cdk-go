package awscloudwatch


// An error-budget condition on the share of the error budget used over the SLO's window, from 0 to 1.
//
// Specify at least one of WarningThreshold and CriticalThreshold. Each is breached at or above its value. A CriticalThreshold of 1 is breached when the SLO misses its target.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   sloErrorBudgetConditionProperty := &SloErrorBudgetConditionProperty{
//   	CriticalThreshold: jsii.Number(123),
//   	WarningThreshold: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloerrorbudgetcondition.html
//
type CfnAlertPropsMixin_SloErrorBudgetConditionProperty struct {
	// The alert is CRITICAL when the used share reaches this value.
	//
	// Greater than 0, at most 1, and greater than WarningThreshold when both are set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloerrorbudgetcondition.html#cfn-cloudwatch-alert-sloerrorbudgetcondition-criticalthreshold
	//
	CriticalThreshold *float64 `field:"optional" json:"criticalThreshold" yaml:"criticalThreshold"`
	// The alert is WARNING when the used share reaches this value.
	//
	// Greater than 0, at most 1.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-sloerrorbudgetcondition.html#cfn-cloudwatch-alert-sloerrorbudgetcondition-warningthreshold
	//
	WarningThreshold *float64 `field:"optional" json:"warningThreshold" yaml:"warningThreshold"`
}

