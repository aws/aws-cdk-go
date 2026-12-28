package awssagemaker


// The collection of ownership settings for a space.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const ownershipSettingsProperty: sagemaker.CfnSpacePropsMixin.OwnershipSettingsProperty = {
//     ownerUserProfileName: 'ownerUserProfileName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-ownershipsettings.html
//
type CfnSpacePropsMixin_OwnershipSettingsProperty struct {
	// The user profile who is the owner of the space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-ownershipsettings.html#cfn-sagemaker-space-ownershipsettings-owneruserprofilename
	//
	OwnerUserProfileName *string `field:"optional" json:"ownerUserProfileName" yaml:"ownerUserProfileName"`
}

