package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnWorkloadIdentityApplicationLogsFirehoseProps: bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogsFirehoseProps = {
//     outputFormat: bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnWorkloadIdentityApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnWorkloadIdentityApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnWorkloadIdentityApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnWorkloadIdentityApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

