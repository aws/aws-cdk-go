package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnGatewayApplicationLogsDestProps: bedrockagentcore_mixins.CfnGatewayApplicationLogsDestProps = {
//     recordFields: [bedrockagentcore_mixins.CfnGatewayApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnGatewayApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGatewayApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

