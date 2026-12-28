package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnGatewayTracesXRayProps: bedrockagentcore_mixins.CfnGatewayTracesXRayProps = {
//     recordFields: [bedrockagentcore_mixins.CfnGatewayTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnGatewayTracesXRayProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGatewayTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

