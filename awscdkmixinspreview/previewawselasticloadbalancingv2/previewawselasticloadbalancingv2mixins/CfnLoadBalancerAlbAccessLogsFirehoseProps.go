package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as elasticloadbalancingv2_mixins } from '@aws-cdk/mixins-preview/aws-elasticloadbalancingv2';
//   const cfnLoadBalancerAlbAccessLogsFirehoseProps: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbAccessLogsFirehoseProps = {
//     outputFormat: elasticloadbalancingv2_mixins.CfnLoadBalancerAlbAccessLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [elasticloadbalancingv2_mixins.CfnLoadBalancerAlbAccessLogsRecordFields.TYPE],
//   };
//
// Experimental.
type CfnLoadBalancerAlbAccessLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnLoadBalancerAlbAccessLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLoadBalancerAlbAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

