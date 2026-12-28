package awssupportauthz


// The signing key used by the permit.
//
// Exactly one key type must be provided.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_supportauthz as supportauthz } from '@aws-cdk/cfn-property-mixins';
//   const signingKeyInfoProperty: supportauthz.CfnSupportPermitPropsMixin.SigningKeyInfoProperty = {
//     kmsKey: 'kmsKey',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-signingkeyinfo.html
//
type CfnSupportPermitPropsMixin_SigningKeyInfoProperty struct {
	// The ARN of the KMS key used to sign permit grants.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-supportauthz-supportpermit-signingkeyinfo.html#cfn-supportauthz-supportpermit-signingkeyinfo-kmskey
	//
	KmsKey *string `field:"optional" json:"kmsKey" yaml:"kmsKey"`
}

