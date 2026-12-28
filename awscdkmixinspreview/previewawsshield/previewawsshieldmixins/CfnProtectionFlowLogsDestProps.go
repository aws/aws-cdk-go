package previewawsshieldmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as shield_mixins } from '@aws-cdk/mixins-preview/aws-shield';
//   const cfnProtectionFlowLogsDestProps: shield_mixins.CfnProtectionFlowLogsDestProps = {
//     recordFields: [shield_mixins.CfnProtectionFlowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnProtectionFlowLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnProtectionFlowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

