package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerNlbAccessLogsLogGroupProps: elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsLogGroupProps = {
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsRecordFields.TLS_VERIFY_STATUS],
//   };
//
// Experimental.
type CfnLoadBalancerNlbAccessLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnLoadBalancerNlbAccessLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerNlbAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

