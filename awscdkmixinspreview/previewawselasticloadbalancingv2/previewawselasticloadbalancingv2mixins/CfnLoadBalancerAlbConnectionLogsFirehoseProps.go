package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerAlbConnectionLogsFirehoseProps: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbConnectionLogsFirehoseProps = {
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbConnectionLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbConnectionLogsRecordFields.TIME],
//   };
//
// Experimental.
type CfnLoadBalancerAlbConnectionLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnLoadBalancerAlbConnectionLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbConnectionLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

