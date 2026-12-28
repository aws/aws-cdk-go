package previewawsdevopsagentmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as devopsagent_mixins } from '@aws-cdk/mixins-preview/aws-devopsagent';
//   const cfnAgentSpaceApplicationLogsFirehoseProps: devopsagent_mixins.CfnAgentSpaceApplicationLogsFirehoseProps = {
//     outputFormat: devopsagent_mixins.CfnAgentSpaceApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [devopsagent_mixins.CfnAgentSpaceApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentSpaceApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnAgentSpaceApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentSpaceApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

