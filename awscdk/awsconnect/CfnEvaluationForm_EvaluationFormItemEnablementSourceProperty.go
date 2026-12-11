package awsconnect


// An enablement expression source item.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   evaluationFormItemEnablementSourceProperty := &EvaluationFormItemEnablementSourceProperty{
//   	Type: jsii.String("type"),
//
//   	// the properties below are optional
//   	AiMetricsField: jsii.String("aiMetricsField"),
//   	ContactAttributeKey: jsii.String("contactAttributeKey"),
//   	ContactField: jsii.String("contactField"),
//   	EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   	RefId: jsii.String("refId"),
//   	SegmentAttributeKey: jsii.String("segmentAttributeKey"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html
//
type CfnEvaluationForm_EvaluationFormItemEnablementSourceProperty struct {
	// A type of source item.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// The AI metrics field used by an AI_METRICS enablement source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-aimetricsfield
	//
	AiMetricsField *string `field:"optional" json:"aiMetricsField" yaml:"aiMetricsField"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-contactattributekey
	//
	ContactAttributeKey *string `field:"optional" json:"contactAttributeKey" yaml:"contactAttributeKey"`
	// The contact field used by a CONTACT enablement source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-contactfield
	//
	ContactField *string `field:"optional" json:"contactField" yaml:"contactField"`
	// The evaluation metadata field used by an EVALUATION_METADATA enablement source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-evaluationmetadatafield
	//
	EvaluationMetadataField *string `field:"optional" json:"evaluationMetadataField" yaml:"evaluationMetadataField"`
	// A referenceId of the source item.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-refid
	//
	RefId *string `field:"optional" json:"refId" yaml:"refId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformitemenablementsource.html#cfn-connect-evaluationform-evaluationformitemenablementsource-segmentattributekey
	//
	SegmentAttributeKey *string `field:"optional" json:"segmentAttributeKey" yaml:"segmentAttributeKey"`
}

