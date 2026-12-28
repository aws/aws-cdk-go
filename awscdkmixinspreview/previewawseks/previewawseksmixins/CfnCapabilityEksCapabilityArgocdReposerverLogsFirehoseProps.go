package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityArgocdReposerverLogsFirehoseProps: eks_mixins.CfnCapabilityEksCapabilityArgocdReposerverLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityArgocdReposerverLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityArgocdReposerverLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityArgocdReposerverLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

