package previewawssecurityhubmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as securityhub_mixins } from '@aws-cdk/mixins-preview/aws-securityhub';
//   const cfnHubSecurityFindingLogsLogGroupProps: securityhub_mixins.CfnHubSecurityFindingLogsLogGroupProps = {
//     outputFormat: securityhub_mixins.CfnHubSecurityFindingLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [securityhub_mixins.CfnHubSecurityFindingLogsRecordFields.EVENT],
//   };
//
// Experimental.
type CfnHubSecurityFindingLogsLogGroupProps struct {
	// Format for log output, options are plain.
	// Experimental.
	OutputFormat CfnHubSecurityFindingLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnHubSecurityFindingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

