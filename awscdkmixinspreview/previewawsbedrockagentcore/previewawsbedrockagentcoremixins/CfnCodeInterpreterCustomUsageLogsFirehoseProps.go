package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomUsageLogsFirehoseProps: bedrockagentcore_mixins.CfnCodeInterpreterCustomUsageLogsFirehoseProps = {
//     outputFormat: bedrockagentcore_mixins.CfnCodeInterpreterCustomUsageLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnCodeInterpreterCustomUsageLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCodeInterpreterCustomUsageLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnCodeInterpreterCustomUsageLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCodeInterpreterCustomUsageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

