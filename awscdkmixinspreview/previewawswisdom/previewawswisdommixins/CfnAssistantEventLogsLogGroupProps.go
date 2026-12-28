package previewawswisdommixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as wisdom_mixins } from '@aws-cdk/mixins-preview/aws-wisdom';
//   const cfnAssistantEventLogsLogGroupProps: wisdom_mixins.CfnAssistantEventLogsLogGroupProps = {
//     outputFormat: wisdom_mixins.CfnAssistantEventLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [wisdom_mixins.CfnAssistantEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAssistantEventLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnAssistantEventLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAssistantEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

