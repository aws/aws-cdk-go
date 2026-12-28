package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerNlbAccessLogsFirehoseProps: elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsFirehoseProps = {
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerNlbAccessLogsRecordFields.TLS_VERIFY_STATUS],
//   };
//
// Experimental.
type CfnLoadBalancerNlbAccessLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnLoadBalancerNlbAccessLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerNlbAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

