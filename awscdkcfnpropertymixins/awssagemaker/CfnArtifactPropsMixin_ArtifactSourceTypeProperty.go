package awssagemaker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const artifactSourceTypeProperty: sagemaker.CfnArtifactPropsMixin.ArtifactSourceTypeProperty = {
//     sourceIdType: 'sourceIdType',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-artifact-artifactsourcetype.html
//
type CfnArtifactPropsMixin_ArtifactSourceTypeProperty struct {
	// The type of ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-artifact-artifactsourcetype.html#cfn-sagemaker-artifact-artifactsourcetype-sourceidtype
	//
	SourceIdType *string `field:"optional" json:"sourceIdType" yaml:"sourceIdType"`
	// The ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-artifact-artifactsourcetype.html#cfn-sagemaker-artifact-artifactsourcetype-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

