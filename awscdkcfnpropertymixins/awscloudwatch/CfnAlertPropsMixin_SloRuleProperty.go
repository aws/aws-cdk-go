package awscloudwatch


// A rule on the burn rate or the error budget of a service level objective (SLO) in the same space as the alert.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   sloRuleProperty := &SloRuleProperty{
//   	Condition: &SloAlertConditionProperty{
//   		BurnRate: &SloBurnRateConditionProperty{
//   			CriticalThreshold: jsii.Number(123),
//   			ShortWindowMinutes: jsii.Number(123),
//   			WarningThreshold: jsii.Number(123),
//   			WindowMinutes: jsii.Number(123),
//   		},
//   		ErrorBudget: &SloErrorBudgetConditionProperty{
//   			CriticalThreshold: jsii.Number(123),
//   			WarningThreshold: jsii.Number(123),
//   		},
//   	},
//   	Evaluation: &SloEvaluationProperty{
//   		IntervalSeconds: jsii.Number(123),
//   		PendingDurationSeconds: jsii.Number(123),
//   		RecoveryDurationSeconds: jsii.Number(123),
//   	},
//   	NoData: &NoDataProperty{
//   		TreatAs: jsii.String("treatAs"),
//   	},
//   	SloId: jsii.String("sloId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-slorule.html
//
type CfnAlertPropsMixin_SloRuleProperty struct {
	// What changes the alert's state.
	//
	// Specify exactly one of BurnRate and ErrorBudget.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-slorule.html#cfn-cloudwatch-alert-slorule-condition
	//
	Condition interface{} `field:"optional" json:"condition" yaml:"condition"`
	// How often the alert is evaluated, and how long a change must last before the state changes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-slorule.html#cfn-cloudwatch-alert-slorule-evaluation
	//
	Evaluation interface{} `field:"optional" json:"evaluation" yaml:"evaluation"`
	// How the alert behaves when an evaluation returns no data.
	//
	// If omitted, the alert reports NODATA.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-slorule.html#cfn-cloudwatch-alert-slorule-nodata
	//
	NoData interface{} `field:"optional" json:"noData" yaml:"noData"`
	// The ID of the SLO.
	//
	// It must be in the same space as the alert.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-slorule.html#cfn-cloudwatch-alert-slorule-sloid
	//
	SloId *string `field:"optional" json:"sloId" yaml:"sloId"`
}

