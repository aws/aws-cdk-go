package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnAgentAliasEventLogsFirehoseProps: bedrock_mixins.CfnAgentAliasEventLogsFirehoseProps = {
//     outputFormat: bedrock_mixins.CfnAgentAliasEventLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrock_mixins.CfnAgentAliasEventLogsRecordFields.RESOURCE_ID],
//   };
//
// Experimental.
type CfnAgentAliasEventLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnAgentAliasEventLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

