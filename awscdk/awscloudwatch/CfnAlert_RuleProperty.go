package awscloudwatch


// The rule that defines how the alert is evaluated.
//
// Specify exactly one of TelemetryRule and SloRule. An alert cannot change from one to the other: an update that does so fails. To change the kind, give the alert a new logical ID, so that CloudFormation creates a new alert and deletes the old one.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   ruleProperty := &RuleProperty{
//   	SloRule: &SloRuleProperty{
//   		Condition: &SloAlertConditionProperty{
//   			BurnRate: &SloBurnRateConditionProperty{
//   				WindowMinutes: jsii.Number(123),
//
//   				// the properties below are optional
//   				CriticalThreshold: jsii.Number(123),
//   				ShortWindowMinutes: jsii.Number(123),
//   				WarningThreshold: jsii.Number(123),
//   			},
//   			ErrorBudget: &SloErrorBudgetConditionProperty{
//   				CriticalThreshold: jsii.Number(123),
//   				WarningThreshold: jsii.Number(123),
//   			},
//   		},
//   		Evaluation: &SloEvaluationProperty{
//   			IntervalSeconds: jsii.Number(123),
//
//   			// the properties below are optional
//   			PendingDurationSeconds: jsii.Number(123),
//   			RecoveryDurationSeconds: jsii.Number(123),
//   		},
//   		SloId: jsii.String("sloId"),
//
//   		// the properties below are optional
//   		NoData: &NoDataProperty{
//   			TreatAs: jsii.String("treatAs"),
//   		},
//   	},
//   	TelemetryRule: &TelemetryRuleProperty{
//   		Condition: &ConditionProperty{
//   			Comparator: jsii.String("comparator"),
//   			CriticalThreshold: jsii.Number(123),
//   			ThresholdField: jsii.String("thresholdField"),
//   			ThresholdMode: jsii.String("thresholdMode"),
//   			WarningThreshold: jsii.Number(123),
//   		},
//   		Evaluation: &EvaluationProperty{
//   			IntervalSeconds: jsii.Number(123),
//
//   			// the properties below are optional
//   			PendingDurationSeconds: jsii.Number(123),
//   			RecoveryDurationSeconds: jsii.Number(123),
//   		},
//   		Query: &QueryProperty{
//   			Expression: jsii.String("expression"),
//   			Language: jsii.String("language"),
//   		},
//
//   		// the properties below are optional
//   		NoData: &NoDataProperty{
//   			TreatAs: jsii.String("treatAs"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-rule.html
//
type CfnAlert_RuleProperty struct {
	// A rule on the burn rate or the error budget of a service level objective (SLO) in the same space as the alert.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-rule.html#cfn-cloudwatch-alert-rule-slorule
	//
	SloRule interface{} `field:"optional" json:"sloRule" yaml:"sloRule"`
	// A rule that queries telemetry, evaluates the result against a condition, and sets how missing data is handled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-alert-rule.html#cfn-cloudwatch-alert-rule-telemetryrule
	//
	TelemetryRule interface{} `field:"optional" json:"telemetryRule" yaml:"telemetryRule"`
}

