package previewawsshieldmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as shield_mixins } from '@aws-cdk/mixins-preview/aws-shield';
//   const cfnProtectionFlowLogsLogGroupProps: shield_mixins.CfnProtectionFlowLogsLogGroupProps = {
//     outputFormat: shield_mixins.CfnProtectionFlowLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [shield_mixins.CfnProtectionFlowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnProtectionFlowLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnProtectionFlowLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnProtectionFlowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

