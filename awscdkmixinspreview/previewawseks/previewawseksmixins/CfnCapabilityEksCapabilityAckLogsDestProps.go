package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityAckLogsDestProps: eks_mixins.CfnCapabilityEksCapabilityAckLogsDestProps = {
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityAckLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityAckLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityAckLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

