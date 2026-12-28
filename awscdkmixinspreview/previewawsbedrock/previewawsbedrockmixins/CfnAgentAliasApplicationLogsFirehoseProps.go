package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrock_mixins } from '@aws-cdk/mixins-preview/aws-bedrock';
//   const cfnAgentAliasApplicationLogsFirehoseProps: bedrock_mixins.CfnAgentAliasApplicationLogsFirehoseProps = {
//     outputFormat: bedrock_mixins.CfnAgentAliasApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrock_mixins.CfnAgentAliasApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentAliasApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnAgentAliasApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentAliasApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

