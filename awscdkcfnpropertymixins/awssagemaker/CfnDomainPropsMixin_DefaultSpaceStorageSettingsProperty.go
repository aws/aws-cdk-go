package awssagemaker


// The default storage settings for a space.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const defaultSpaceStorageSettingsProperty: sagemaker.CfnDomainPropsMixin.DefaultSpaceStorageSettingsProperty = {
//     defaultEbsStorageSettings: {
//       defaultEbsVolumeSizeInGb: 123,
//       maximumEbsVolumeSizeInGb: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacestoragesettings.html
//
type CfnDomainPropsMixin_DefaultSpaceStorageSettingsProperty struct {
	// The default EBS storage settings for a space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-defaultspacestoragesettings.html#cfn-sagemaker-domain-defaultspacestoragesettings-defaultebsstoragesettings
	//
	DefaultEbsStorageSettings interface{} `field:"optional" json:"defaultEbsStorageSettings" yaml:"defaultEbsStorageSettings"`
}

