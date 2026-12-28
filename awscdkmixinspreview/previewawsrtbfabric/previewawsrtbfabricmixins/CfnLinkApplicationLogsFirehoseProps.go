package previewawsrtbfabricmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as rtbfabric_mixins } from '@aws-cdk/mixins-preview/aws-rtbfabric';
//   const cfnLinkApplicationLogsFirehoseProps: rtbfabric_mixins.CfnLinkApplicationLogsFirehoseProps = {
//     outputFormat: rtbfabric_mixins.CfnLinkApplicationLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [rtbfabric_mixins.CfnLinkApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnLinkApplicationLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnLinkApplicationLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLinkApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

