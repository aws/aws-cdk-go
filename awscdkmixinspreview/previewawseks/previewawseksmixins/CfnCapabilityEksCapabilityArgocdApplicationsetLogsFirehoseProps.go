package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityArgocdApplicationsetLogsFirehoseProps: eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationsetLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationsetLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityArgocdApplicationsetLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityArgocdApplicationsetLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnCapabilityEksCapabilityArgocdApplicationsetLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityArgocdApplicationsetLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

