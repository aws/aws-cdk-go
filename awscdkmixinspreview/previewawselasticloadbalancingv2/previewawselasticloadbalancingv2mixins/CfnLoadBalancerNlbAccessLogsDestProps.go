package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerNlbAccessLogsDestProps: elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsDestProps = {
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsRecordFields.TLS_VERIFY_STATUS],
//   };
//
// Experimental.
type CfnLoadBalancerNlbAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerNlbAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

