package awsconnect


// An item enablement configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var evaluationFormItemEnablementConditionProperty_ EvaluationFormItemEnablementConditionProperty
//
//   evaluationFormItemEnablementConfigurationProperty := &EvaluationFormItemEnablementConfigurationProperty{
//   	Action: jsii.String("action"),
//   	Condition: &EvaluationFormItemEnablementConditionProperty{
//   		Operands: &[]interface{}{
//   			&EvaluationFormItemEnablementConditionOperandProperty{
//   				Condition: evaluationFormItemEnablementConditionProperty_,
//   				Expression: &EvaluationFormItemEnablementExpressionProperty{
//   					Comparator: jsii.String("comparator"),
//   					Source: &EvaluationFormItemEnablementSourceProperty{
//   						AiMetricsField: jsii.String("aiMetricsField"),
//   						ContactAttributeKey: jsii.String("contactAttributeKey"),
//   						ContactField: jsii.String("contactField"),
//   						EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   						RefId: jsii.String("refId"),
//   						SegmentAttributeKey: jsii.String("segmentAttributeKey"),
//   						Type: jsii.String("type"),
//   					},
//   					Values: &[]interface{}{
//   						&EvaluationFormItemEnablementSourceValueProperty{
//   							BooleanValue: jsii.Boolean(false),
//   							NumericValue: jsii.Number(123),
//   							RefId: jsii.String("refId"),
//   							StringValue: jsii.String("stringValue"),
//   							Type: jsii.String("type"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		Operator: jsii.String("operator"),
//   	},
//   	DefaultAction: jsii.String("defaultAction"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconfiguration.html
//
type CfnEvaluationFormPropsMixin_EvaluationFormItemEnablementConfigurationProperty struct {
	// An enablement action that if condition is satisfied.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconfiguration.html#cfn-connect-evaluationform-evaluationformitemenablementconfiguration-action
	//
	Action *string `field:"optional" json:"action" yaml:"action"`
	// A condition for item enablement configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconfiguration.html#cfn-connect-evaluationform-evaluationformitemenablementconfiguration-condition
	//
	Condition interface{} `field:"optional" json:"condition" yaml:"condition"`
	// An enablement action that if condition is not satisfied.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconfiguration.html#cfn-connect-evaluationform-evaluationformitemenablementconfiguration-defaultaction
	//
	DefaultAction *string `field:"optional" json:"defaultAction" yaml:"defaultAction"`
}

