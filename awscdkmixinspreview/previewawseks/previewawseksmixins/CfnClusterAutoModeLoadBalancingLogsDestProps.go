package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeLoadBalancingLogsDestProps: eks_mixins.CfnClusterAutoModeLoadBalancingLogsDestProps = {
//     recordFields: [eks_mixins.CfnClusterAutoModeLoadBalancingLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeLoadBalancingLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeLoadBalancingLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

