package previewawsrtbfabricmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as rtbfabric_mixins } from '@aws-cdk/mixins-preview/aws-rtbfabric';
//   const cfnLinkApplicationLogsLogGroupProps: rtbfabric_mixins.CfnLinkApplicationLogsLogGroupProps = {
//     outputFormat: rtbfabric_mixins.CfnLinkApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [rtbfabric_mixins.CfnLinkApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnLinkApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnLinkApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLinkApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

