package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsSchedulerAuditLogsFirehoseProps: pcs_mixins.CfnClusterPcsSchedulerAuditLogsFirehoseProps = {
//     outputFormat: pcs_mixins.CfnClusterPcsSchedulerAuditLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [pcs_mixins.CfnClusterPcsSchedulerAuditLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsSchedulerAuditLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterPcsSchedulerAuditLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsSchedulerAuditLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

