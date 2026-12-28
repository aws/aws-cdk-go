package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerAlbConnectionLogsLogGroupProps: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbConnectionLogsLogGroupProps = {
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbConnectionLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbConnectionLogsRecordFields.TIME],
//   };
//
// Experimental.
type CfnLoadBalancerAlbConnectionLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnLoadBalancerAlbConnectionLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbConnectionLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

