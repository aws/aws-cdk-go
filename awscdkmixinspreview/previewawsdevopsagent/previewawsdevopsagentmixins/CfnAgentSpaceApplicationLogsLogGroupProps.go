package previewawsdevopsagentmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as devopsagent_mixins } from '@aws-cdk/mixins-preview/aws-devopsagent';
//   const cfnAgentSpaceApplicationLogsLogGroupProps: devopsagent_mixins.CfnAgentSpaceApplicationLogsLogGroupProps = {
//     outputFormat: devopsagent_mixins.CfnAgentSpaceApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [devopsagent_mixins.CfnAgentSpaceApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnAgentSpaceApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnAgentSpaceApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnAgentSpaceApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

