package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsScalingLogsDestProps: pcs_mixins.CfnClusterPcsScalingLogsDestProps = {
//     recordFields: [pcs_mixins.CfnClusterPcsScalingLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsScalingLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsScalingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

