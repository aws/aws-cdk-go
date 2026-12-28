package awssmsvoice

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnProtectConfigurationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_smsvoice as smsvoice } from '@aws-cdk/cfn-property-mixins';
//   const cfnProtectConfigurationMixinProps: smsvoice.CfnProtectConfigurationMixinProps = {
//     countryRuleSet: {
//       mms: [{
//         countryCode: 'countryCode',
//         protectStatus: 'protectStatus',
//       }],
//       sms: [{
//         countryCode: 'countryCode',
//         protectStatus: 'protectStatus',
//       }],
//       voice: [{
//         countryCode: 'countryCode',
//         protectStatus: 'protectStatus',
//       }],
//     },
//     deletionProtectionEnabled: false,
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-protectconfiguration.html
//
type CfnProtectConfigurationMixinProps struct {
	// The set of `CountryRules` you specify to control which countries End User Messaging  can send your messages to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-protectconfiguration.html#cfn-smsvoice-protectconfiguration-countryruleset
	//
	CountryRuleSet interface{} `field:"optional" json:"countryRuleSet" yaml:"countryRuleSet"`
	// The status of deletion protection for the protect configuration.
	//
	// When set to true deletion protection is enabled. By default this is set to false.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-protectconfiguration.html#cfn-smsvoice-protectconfiguration-deletionprotectionenabled
	//
	DeletionProtectionEnabled interface{} `field:"optional" json:"deletionProtectionEnabled" yaml:"deletionProtectionEnabled"`
	// An array of key and value pair tags that are associated with the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-protectconfiguration.html#cfn-smsvoice-protectconfiguration-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

