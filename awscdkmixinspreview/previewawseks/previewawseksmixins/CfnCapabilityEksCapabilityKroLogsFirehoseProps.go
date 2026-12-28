package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityKroLogsFirehoseProps: eks_mixins.CfnCapabilityEksCapabilityKroLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnCapabilityEksCapabilityKroLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityKroLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityKroLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnCapabilityEksCapabilityKroLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityKroLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

