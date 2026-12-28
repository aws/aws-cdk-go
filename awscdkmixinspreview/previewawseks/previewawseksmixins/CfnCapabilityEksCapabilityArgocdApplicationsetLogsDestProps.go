package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityArgocdApplicationsetLogsDestProps: eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationsetLogsDestProps = {
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationsetLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityArgocdApplicationsetLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityArgocdApplicationsetLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

