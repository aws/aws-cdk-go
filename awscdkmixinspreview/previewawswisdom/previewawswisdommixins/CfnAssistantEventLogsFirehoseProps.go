package previewawswisdommixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as wisdom_mixins } from '@aws-cdk/mixins-preview/aws-wisdom';
//   const cfnAssistantEventLogsFirehoseProps: wisdom_mixins.CfnAssistantEventLogsFirehoseProps = {
//     outputFormat: wisdom_mixins.CfnAssistantEventLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [wisdom_mixins.CfnAssistantEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAssistantEventLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnAssistantEventLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAssistantEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

