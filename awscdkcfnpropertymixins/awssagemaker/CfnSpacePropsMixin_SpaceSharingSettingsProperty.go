package awssagemaker


// A collection of space sharing settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const spaceSharingSettingsProperty: sagemaker.CfnSpacePropsMixin.SpaceSharingSettingsProperty = {
//     sharingType: 'sharingType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesharingsettings.html
//
type CfnSpacePropsMixin_SpaceSharingSettingsProperty struct {
	// Specifies the sharing type of the space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-spacesharingsettings.html#cfn-sagemaker-space-spacesharingsettings-sharingtype
	//
	SharingType *string `field:"optional" json:"sharingType" yaml:"sharingType"`
}

