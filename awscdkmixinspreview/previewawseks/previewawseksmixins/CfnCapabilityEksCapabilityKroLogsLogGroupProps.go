package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityKroLogsLogGroupProps: eks_mixins.CfnCapabilityEksCapabilityKroLogsLogGroupProps = {
//     outputFormat: eks_mixins.CfnCapabilityEksCapabilityKroLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityKroLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityKroLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnCapabilityEksCapabilityKroLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityKroLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

