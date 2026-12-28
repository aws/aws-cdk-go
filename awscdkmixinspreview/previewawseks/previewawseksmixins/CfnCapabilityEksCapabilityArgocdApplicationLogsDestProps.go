package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityArgocdApplicationLogsDestProps: eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationLogsDestProps = {
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityArgocdApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityArgocdApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

