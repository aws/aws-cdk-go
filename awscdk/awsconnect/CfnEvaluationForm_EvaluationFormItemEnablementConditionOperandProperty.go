package awsconnect


// An operand of the enablement condition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var evaluationFormItemEnablementConditionOperandProperty_ EvaluationFormItemEnablementConditionOperandProperty
//
//   evaluationFormItemEnablementConditionOperandProperty := &EvaluationFormItemEnablementConditionOperandProperty{
//   	Condition: &EvaluationFormItemEnablementConditionProperty{
//   		Operands: &[]interface{}{
//   			evaluationFormItemEnablementConditionOperandProperty_,
//   		},
//
//   		// the properties below are optional
//   		Operator: jsii.String("operator"),
//   	},
//   	Expression: &EvaluationFormItemEnablementExpressionProperty{
//   		Comparator: jsii.String("comparator"),
//   		Source: &EvaluationFormItemEnablementSourceProperty{
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			AiMetricsField: jsii.String("aiMetricsField"),
//   			ContactAttributeKey: jsii.String("contactAttributeKey"),
//   			ContactField: jsii.String("contactField"),
//   			EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   			RefId: jsii.String("refId"),
//   			SegmentAttributeKey: jsii.String("segmentAttributeKey"),
//   		},
//   		Values: &[]interface{}{
//   			&EvaluationFormItemEnablementSourceValueProperty{
//   				BooleanValue: jsii.Boolean(false),
//   				NumericValue: jsii.Number(123),
//   				RefId: jsii.String("refId"),
//   				StringValue: jsii.String("stringValue"),
//   				Type: jsii.String("type"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconditionoperand.html
//
type CfnEvaluationForm_EvaluationFormItemEnablementConditionOperandProperty struct {
	// A condition for item enablement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconditionoperand.html#cfn-connect-evaluationform-evaluationformitemenablementconditionoperand-condition
	//
	Condition interface{} `field:"optional" json:"condition" yaml:"condition"`
	// An expression of the enablement condition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementconditionoperand.html#cfn-connect-evaluationform-evaluationformitemenablementconditionoperand-expression
	//
	Expression interface{} `field:"optional" json:"expression" yaml:"expression"`
}

