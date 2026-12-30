package previewawselasticloadbalancingv2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnLoadBalancerAlbConnectionLogsFirehoseProps := &CfnLoadBalancerAlbConnectionLogsFirehoseProps{
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnLoadBalancerAlbConnectionLogsOutputFormat.Firehose_PLAIN,
//   	RecordFields: &[]CfnLoadBalancerAlbConnectionLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnLoadBalancerAlbConnectionLogsRecordFields_TIME,
//   	},
//   }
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

