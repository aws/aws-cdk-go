package previewawselementalinferencemixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elementalinference_mixins } from '@aws-cdk/mixins-preview/aws-elementalinference';
//   const cfnFeedApplicationLogsLogGroupProps: elementalinference_mixins.CfnFeedApplicationLogsLogGroupProps = {
//     outputFormat: elementalinference_mixins.CfnFeedApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [elementalinference_mixins.CfnFeedApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFeedApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnFeedApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFeedApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

