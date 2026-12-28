package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnWorkloadIdentityApplicationLogsLogGroupProps: bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogsLogGroupProps = {
//     outputFormat: bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnWorkloadIdentityApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnWorkloadIdentityApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnWorkloadIdentityApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

