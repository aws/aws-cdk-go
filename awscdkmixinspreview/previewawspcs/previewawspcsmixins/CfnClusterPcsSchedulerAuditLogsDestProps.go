package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsSchedulerAuditLogsDestProps: pcs_mixins.CfnClusterPcsSchedulerAuditLogsDestProps = {
//     recordFields: [pcs_mixins.CfnClusterPcsSchedulerAuditLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsSchedulerAuditLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsSchedulerAuditLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

