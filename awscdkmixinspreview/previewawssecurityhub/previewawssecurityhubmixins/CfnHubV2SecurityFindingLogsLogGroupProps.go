package previewawssecurityhubmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as securityhub_mixins } from '@aws-cdk/mixins-preview/aws-securityhub';
//   const cfnHubV2SecurityFindingLogsLogGroupProps: securityhub_mixins.CfnHubV2SecurityFindingLogsLogGroupProps = {
//     outputFormat: securityhub_mixins.CfnHubV2SecurityFindingLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [securityhub_mixins.CfnHubV2SecurityFindingLogsRecordFields.EVENT],
//   };
//
// Experimental.
type CfnHubV2SecurityFindingLogsLogGroupProps struct {
	// Format for log output, options are plain.
	// Experimental.
	OutputFormat CfnHubV2SecurityFindingLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnHubV2SecurityFindingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

