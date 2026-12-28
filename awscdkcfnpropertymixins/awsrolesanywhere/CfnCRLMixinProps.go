package awsrolesanywhere

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnCRLPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rolesanywhere as rolesanywhere } from '@aws-cdk/cfn-property-mixins';
//   const cfnCRLMixinProps: rolesanywhere.CfnCRLMixinProps = {
//     aliasName: 'aliasName',
//     crlData: 'crlData',
//     enabled: false,
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trustAnchorArn: 'trustAnchorArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html
//
type CfnCRLMixinProps struct {
	// The alias name of the CRL.
	//
	// It must be unique among the CRLs in the account and Region, and names starting with aws/ are reserved. While AliasName is set in the template it is sent on every update: if the alias was changed outside CloudFormation and another resource now uses this name, updates fail until the template or that resource changes. To move or swap an alias between resources in one stack, use DependsOn so the resource that releases the alias is updated first, or make the change in two stack updates.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html#cfn-rolesanywhere-crl-aliasname
	//
	AliasName *string `field:"optional" json:"aliasName" yaml:"aliasName"`
	// The x509 v3 specified certificate revocation list (CRL).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html#cfn-rolesanywhere-crl-crldata
	//
	CrlData *string `field:"optional" json:"crlData" yaml:"crlData"`
	// Specifies whether the certificate revocation list (CRL) is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html#cfn-rolesanywhere-crl-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The name of the certificate revocation list (CRL).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html#cfn-rolesanywhere-crl-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A list of tags to attach to the certificate revocation list (CRL).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html#cfn-rolesanywhere-crl-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The ARN of the TrustAnchor the certificate revocation list (CRL) will provide revocation for.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-crl.html#cfn-rolesanywhere-crl-trustanchorarn
	//
	TrustAnchorArn *string `field:"optional" json:"trustAnchorArn" yaml:"trustAnchorArn"`
}

