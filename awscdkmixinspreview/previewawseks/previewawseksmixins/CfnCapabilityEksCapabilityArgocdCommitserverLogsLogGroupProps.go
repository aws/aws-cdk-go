package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityArgocdCommitserverLogsLogGroupProps: eks_mixins.CfnCapabilityEksCapabilityArgocdCommitserverLogsLogGroupProps = {
//     outputFormat: eks_mixins.CfnCapabilityEksCapabilityArgocdCommitserverLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [eks_mixins.CfnCapabilityEksCapabilityArgocdCommitserverLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnCapabilityEksCapabilityArgocdCommitserverLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnCapabilityEksCapabilityArgocdCommitserverLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnCapabilityEksCapabilityArgocdCommitserverLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

