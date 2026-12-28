package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeLoadBalancingLogsLogGroupProps: eks_mixins.CfnClusterAutoModeLoadBalancingLogsLogGroupProps = {
//     outputFormat: eks_mixins.CfnClusterAutoModeLoadBalancingLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [eks_mixins.CfnClusterAutoModeLoadBalancingLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeLoadBalancingLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnClusterAutoModeLoadBalancingLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeLoadBalancingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

