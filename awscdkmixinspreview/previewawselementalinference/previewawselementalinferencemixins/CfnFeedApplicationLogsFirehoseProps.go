package previewawselementalinferencemixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elementalinference_mixins } from '@aws-cdk/mixins-preview/aws-elementalinference';
//   const cfnFeedApplicationLogsFirehoseProps: elementalinference_mixins.CfnFeedApplicationLogsFirehoseProps = {
//     outputFormat: elementalinference_mixins.CfnFeedApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [elementalinference_mixins.CfnFeedApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFeedApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnFeedApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFeedApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

