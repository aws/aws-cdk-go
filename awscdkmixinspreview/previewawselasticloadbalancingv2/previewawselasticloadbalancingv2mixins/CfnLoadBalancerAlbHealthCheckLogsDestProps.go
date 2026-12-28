package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerAlbHealthCheckLogsDestProps: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsDestProps = {
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsRecordFields.TYPE],
//   };
//
// Experimental.
type CfnLoadBalancerAlbHealthCheckLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbHealthCheckLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

