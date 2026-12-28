package previewawsshieldmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as shield_mixins } from '@aws-cdk/mixins-preview/aws-shield';
//   const cfnProtectionFlowLogsFirehoseProps: shield_mixins.CfnProtectionFlowLogsFirehoseProps = {
//     outputFormat: shield_mixins.CfnProtectionFlowLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [shield_mixins.CfnProtectionFlowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnProtectionFlowLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnProtectionFlowLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnProtectionFlowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

