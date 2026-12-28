package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeIpamLogsFirehoseProps: eks_mixins.CfnClusterAutoModeIpamLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeIpamLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeIpamLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeIpamLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterAutoModeIpamLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeIpamLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

