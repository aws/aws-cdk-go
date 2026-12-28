package awssagemaker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const artifactSourceProperty: sagemaker.CfnArtifactPropsMixin.ArtifactSourceProperty = {
//     sourceTypes: [{
//       sourceIdType: 'sourceIdType',
//       value: 'value',
//     }],
//     sourceUri: 'sourceUri',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-artifact-artifactsource.html
//
type CfnArtifactPropsMixin_ArtifactSourceProperty struct {
	// A list of source types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-artifact-artifactsource.html#cfn-sagemaker-artifact-artifactsource-sourcetypes
	//
	SourceTypes interface{} `field:"optional" json:"sourceTypes" yaml:"sourceTypes"`
	// The URI of the source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-artifact-artifactsource.html#cfn-sagemaker-artifact-artifactsource-sourceuri
	//
	SourceUri *string `field:"optional" json:"sourceUri" yaml:"sourceUri"`
}

