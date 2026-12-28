package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerAlbAccessLogsDestProps: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbAccessLogsDestProps = {
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbAccessLogsRecordFields.TYPE],
//   };
//
// Experimental.
type CfnLoadBalancerAlbAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

