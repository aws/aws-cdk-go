package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeLoadBalancingLogsFirehoseProps: eks_mixins.CfnClusterAutoModeLoadBalancingLogsFirehoseProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeLoadBalancingLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeLoadBalancingLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeLoadBalancingLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnClusterAutoModeLoadBalancingLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeLoadBalancingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

