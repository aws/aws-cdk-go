package awsscn


// The DataIntegrationFlow transformation parameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const dataIntegrationFlowTransformationProperty: scn.CfnDataIntegrationFlowPropsMixin.DataIntegrationFlowTransformationProperty = {
//     sqlTransformation: {
//       query: 'query',
//     },
//     transformationType: 'transformationType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowtransformation.html
//
type CfnDataIntegrationFlowPropsMixin_DataIntegrationFlowTransformationProperty struct {
	// The SQL transformation configuration parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowtransformation.html#cfn-scn-dataintegrationflow-dataintegrationflowtransformation-sqltransformation
	//
	SqlTransformation interface{} `field:"optional" json:"sqlTransformation" yaml:"sqlTransformation"`
	// The transformation type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowtransformation.html#cfn-scn-dataintegrationflow-dataintegrationflowtransformation-transformationtype
	//
	TransformationType *string `field:"optional" json:"transformationType" yaml:"transformationType"`
}

