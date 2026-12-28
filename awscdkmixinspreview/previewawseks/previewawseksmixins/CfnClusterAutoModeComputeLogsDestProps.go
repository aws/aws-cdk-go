package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeComputeLogsDestProps: eks_mixins.CfnClusterAutoModeComputeLogsDestProps = {
//     recordFields: [eks_mixins.CfnClusterAutoModeComputeLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeComputeLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeComputeLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

