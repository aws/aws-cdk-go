package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnGatewayApplicationLogsLogGroupProps: bedrockagentcore_mixins.CfnGatewayApplicationLogsLogGroupProps = {
//     outputFormat: bedrockagentcore_mixins.CfnGatewayApplicationLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [bedrockagentcore_mixins.CfnGatewayApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnGatewayApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnGatewayApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGatewayApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

