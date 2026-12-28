package awsrolesanywhere

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnTrustAnchorPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rolesanywhere as rolesanywhere } from '@aws-cdk/cfn-property-mixins';
//   const cfnTrustAnchorMixinProps: rolesanywhere.CfnTrustAnchorMixinProps = {
//     aliasName: 'aliasName',
//     crlDpRevocationEnabled: false,
//     enabled: false,
//     name: 'name',
//     notificationSettings: [{
//       channel: 'channel',
//       enabled: false,
//       event: 'event',
//       threshold: 123,
//     }],
//     source: {
//       sourceData: {
//         acmPcaArn: 'acmPcaArn',
//         x509CertificateData: 'x509CertificateData',
//       },
//       sourceType: 'sourceType',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html
//
type CfnTrustAnchorMixinProps struct {
	// The alias name of the trust anchor.
	//
	// It must be unique among the trust anchors in the account and Region, and names starting with aws/ are reserved. While AliasName is set in the template it is sent on every update: if the alias was changed outside CloudFormation and another resource now uses this name, updates fail until the template or that resource changes. To move or swap an alias between resources in one stack, use DependsOn so the resource that releases the alias is updated first, or make the change in two stack updates.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-aliasname
	//
	AliasName *string `field:"optional" json:"aliasName" yaml:"aliasName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-crldprevocationenabled
	//
	CrlDpRevocationEnabled interface{} `field:"optional" json:"crlDpRevocationEnabled" yaml:"crlDpRevocationEnabled"`
	// Indicates whether the trust anchor is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The name of the trust anchor.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A list of notification settings to be associated to the trust anchor.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-notificationsettings
	//
	NotificationSettings interface{} `field:"optional" json:"notificationSettings" yaml:"notificationSettings"`
	// The trust anchor type and its related certificate data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// The tags to attach to the trust anchor.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html#cfn-rolesanywhere-trustanchor-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

