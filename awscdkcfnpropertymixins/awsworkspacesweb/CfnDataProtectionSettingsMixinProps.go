package awsworkspacesweb

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDataProtectionSettingsPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const cfnDataProtectionSettingsMixinProps: workspacesweb.CfnDataProtectionSettingsMixinProps = {
//     additionalEncryptionContext: {
//       additionalEncryptionContextKey: 'additionalEncryptionContext',
//     },
//     customerManagedKey: 'customerManagedKey',
//     description: 'description',
//     displayName: 'displayName',
//     inlineRedactionConfiguration: {
//       globalConfidenceLevel: 123,
//       globalEnforcedUrls: ['globalEnforcedUrls'],
//       globalExemptUrls: ['globalExemptUrls'],
//       inlineRedactionPatterns: [{
//         builtInPatternId: 'builtInPatternId',
//         confidenceLevel: 123,
//         customPattern: {
//           keywordRegex: 'keywordRegex',
//           patternDescription: 'patternDescription',
//           patternName: 'patternName',
//           patternRegex: 'patternRegex',
//         },
//         enforcedUrls: ['enforcedUrls'],
//         exemptUrls: ['exemptUrls'],
//         redactionPlaceHolder: {
//           redactionPlaceHolderText: 'redactionPlaceHolderText',
//           redactionPlaceHolderType: 'redactionPlaceHolderType',
//         },
//       }],
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html
//
type CfnDataProtectionSettingsMixinProps struct {
	// The additional encryption context of the data protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html#cfn-workspacesweb-dataprotectionsettings-additionalencryptioncontext
	//
	AdditionalEncryptionContext interface{} `field:"optional" json:"additionalEncryptionContext" yaml:"additionalEncryptionContext"`
	// The customer managed key used to encrypt sensitive information in the data protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html#cfn-workspacesweb-dataprotectionsettings-customermanagedkey
	//
	CustomerManagedKey *string `field:"optional" json:"customerManagedKey" yaml:"customerManagedKey"`
	// The description of the data protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html#cfn-workspacesweb-dataprotectionsettings-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The display name of the data protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html#cfn-workspacesweb-dataprotectionsettings-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The inline redaction configuration for the data protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html#cfn-workspacesweb-dataprotectionsettings-inlineredactionconfiguration
	//
	InlineRedactionConfiguration interface{} `field:"optional" json:"inlineRedactionConfiguration" yaml:"inlineRedactionConfiguration"`
	// The tags of the data protection settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-dataprotectionsettings.html#cfn-workspacesweb-dataprotectionsettings-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

