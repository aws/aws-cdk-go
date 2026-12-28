package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnWorkloadIdentityTracesXRayProps: bedrockagentcore_mixins.CfnWorkloadIdentityTracesXRayProps = {
//     recordFields: [bedrockagentcore_mixins.CfnWorkloadIdentityTracesRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnWorkloadIdentityTracesXRayProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnWorkloadIdentityTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

