package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsSchedulerLogsDestProps: pcs_mixins.CfnClusterPcsSchedulerLogsDestProps = {
//     recordFields: [pcs_mixins.CfnClusterPcsSchedulerLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsSchedulerLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsSchedulerLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

