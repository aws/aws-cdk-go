package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerAlbHealthCheckLogsLogGroupProps: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsLogGroupProps = {
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbHealthCheckLogsRecordFields.TYPE],
//   };
//
// Experimental.
type CfnLoadBalancerAlbHealthCheckLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnLoadBalancerAlbHealthCheckLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbHealthCheckLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

