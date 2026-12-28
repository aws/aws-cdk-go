package awsworkspacesweb


// The configuration for in-session inline redaction.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const inlineRedactionConfigurationProperty: workspacesweb.CfnDataProtectionSettingsPropsMixin.InlineRedactionConfigurationProperty = {
//     globalConfidenceLevel: 123,
//     globalEnforcedUrls: ['globalEnforcedUrls'],
//     globalExemptUrls: ['globalExemptUrls'],
//     inlineRedactionPatterns: [{
//       builtInPatternId: 'builtInPatternId',
//       confidenceLevel: 123,
//       customPattern: {
//         keywordRegex: 'keywordRegex',
//         patternDescription: 'patternDescription',
//         patternName: 'patternName',
//         patternRegex: 'patternRegex',
//       },
//       enforcedUrls: ['enforcedUrls'],
//       exemptUrls: ['exemptUrls'],
//       redactionPlaceHolder: {
//         redactionPlaceHolderText: 'redactionPlaceHolderText',
//         redactionPlaceHolderType: 'redactionPlaceHolderType',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-dataprotectionsettings-inlineredactionconfiguration.html
//
type CfnDataProtectionSettingsPropsMixin_InlineRedactionConfigurationProperty struct {
	// The global confidence level for the inline redaction configuration.
	//
	// This indicates the certainty of data type matches in the redaction process. Confidence level 3 means high confidence, and requires a formatted text pattern match in order for content to be redacted. Confidence level 2 means medium confidence, and redaction considers both formatted and unformatted text, and adds keyword associate to the logic. Confidence level 1 means low confidence, and redaction is enforced for both formatted pattern + unformatted pattern without keyword. This is applied to patterns that do not have a pattern-level confidence level. Defaults to confidence level 2.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-dataprotectionsettings-inlineredactionconfiguration.html#cfn-workspacesweb-dataprotectionsettings-inlineredactionconfiguration-globalconfidencelevel
	//
	GlobalConfidenceLevel *float64 `field:"optional" json:"globalConfidenceLevel" yaml:"globalConfidenceLevel"`
	// The global enforced URL configuration for the inline redaction configuration.
	//
	// This is applied to patterns that do not have a pattern-level enforced URL list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-dataprotectionsettings-inlineredactionconfiguration.html#cfn-workspacesweb-dataprotectionsettings-inlineredactionconfiguration-globalenforcedurls
	//
	GlobalEnforcedUrls *[]*string `field:"optional" json:"globalEnforcedUrls" yaml:"globalEnforcedUrls"`
	// The global exempt URL configuration for the inline redaction configuration.
	//
	// This is applied to patterns that do not have a pattern-level exempt URL list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-dataprotectionsettings-inlineredactionconfiguration.html#cfn-workspacesweb-dataprotectionsettings-inlineredactionconfiguration-globalexempturls
	//
	GlobalExemptUrls *[]*string `field:"optional" json:"globalExemptUrls" yaml:"globalExemptUrls"`
	// The inline redaction patterns to be enabled for the inline redaction configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-dataprotectionsettings-inlineredactionconfiguration.html#cfn-workspacesweb-dataprotectionsettings-inlineredactionconfiguration-inlineredactionpatterns
	//
	InlineRedactionPatterns interface{} `field:"optional" json:"inlineRedactionPatterns" yaml:"inlineRedactionPatterns"`
}

