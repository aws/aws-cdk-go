package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsSchedulerAuditLogsLogGroupProps: pcs_mixins.CfnClusterPcsSchedulerAuditLogsLogGroupProps = {
//     outputFormat: pcs_mixins.CfnClusterPcsSchedulerAuditLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [pcs_mixins.CfnClusterPcsSchedulerAuditLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsSchedulerAuditLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnClusterPcsSchedulerAuditLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsSchedulerAuditLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

