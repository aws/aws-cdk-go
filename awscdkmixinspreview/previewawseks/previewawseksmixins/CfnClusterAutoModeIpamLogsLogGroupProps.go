package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeIpamLogsLogGroupProps: eks_mixins.CfnClusterAutoModeIpamLogsLogGroupProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeIpamLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeIpamLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeIpamLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnClusterAutoModeIpamLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeIpamLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

