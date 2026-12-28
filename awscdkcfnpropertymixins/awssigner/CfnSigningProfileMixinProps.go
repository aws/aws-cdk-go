package awssigner

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnSigningProfilePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_signer as signer } from '@aws-cdk/cfn-property-mixins';
//   const cfnSigningProfileMixinProps: signer.CfnSigningProfileMixinProps = {
//     platformId: 'platformId',
//     profileName: 'profileName',
//     signatureValidityPeriod: {
//       type: 'type',
//       value: 123,
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-signer-signingprofile.html
//
type CfnSigningProfileMixinProps struct {
	// The ID of a platform that is available for use by a signing profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-signer-signingprofile.html#cfn-signer-signingprofile-platformid
	//
	PlatformId *string `field:"optional" json:"platformId" yaml:"platformId"`
	// The name of the signing profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-signer-signingprofile.html#cfn-signer-signingprofile-profilename
	//
	ProfileName *string `field:"optional" json:"profileName" yaml:"profileName"`
	// The validity period override for any signature generated using this signing profile.
	//
	// If unspecified, the default is 135 months.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-signer-signingprofile.html#cfn-signer-signingprofile-signaturevalidityperiod
	//
	SignatureValidityPeriod interface{} `field:"optional" json:"signatureValidityPeriod" yaml:"signatureValidityPeriod"`
	// A list of tags associated with the signing profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-signer-signingprofile.html#cfn-signer-signingprofile-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

