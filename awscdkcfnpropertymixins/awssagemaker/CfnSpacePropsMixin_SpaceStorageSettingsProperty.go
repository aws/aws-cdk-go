package awssagemaker


// The storage settings for a space.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const spaceStorageSettingsProperty: sagemaker.CfnSpacePropsMixin.SpaceStorageSettingsProperty = {
//     ebsStorageSettings: {
//       ebsVolumeSizeInGb: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacestoragesettings.html
//
type CfnSpacePropsMixin_SpaceStorageSettingsProperty struct {
	// A collection of EBS storage settings for a space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacestoragesettings.html#cfn-sagemaker-space-spacestoragesettings-ebsstoragesettings
	//
	EbsStorageSettings interface{} `field:"optional" json:"ebsStorageSettings" yaml:"ebsStorageSettings"`
}

